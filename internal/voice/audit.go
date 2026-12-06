package voice

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/oarpy/cactus/internal/i18n"
)

// Revisión de las grabaciones antes de entrenar: lo que más arruina una voz
// afinada es tener poco audio, frases saturadas, frases que casi no se
// escuchan y volúmenes muy distintos entre frases.

// Audit es el resultado de revisar un dataset.
type Audit struct {
	Clips   int
	Dur     time.Duration
	Clipped []string // frases saturadas
	Quiet   []string // frases que casi no se escuchan
	Spread  float64  // desvío del volumen entre frases, en dB
	Unread  int      // archivos que no son WAV PCM de 16 bits (no se revisan)
}

// Umbrales de la revisión.
const (
	// AuditMinDur es lo mínimo de audio para que la voz no salga rara.
	AuditMinDur = 10 * time.Minute
	// auditMaxSpread es el desvío de volumen entre frases (dB) a partir del
	// que se avisa.
	auditMaxSpread = 6.0
)

// Audit revisa cada WAV del dataset. Lee solo WAV PCM de 16 bits (lo que
// graban record e import); los demás cuentan en Unread.
func (d Dataset) Audit() (Audit, error) {
	entries, err := d.Entries()
	if err != nil {
		return Audit{}, err
	}
	files := make([]string, 0, len(entries))
	for f := range entries {
		files = append(files, f)
	}
	sort.Strings(files)
	var a Audit
	var levels []float64
	for _, f := range files {
		a.Clips++
		st, err := analyzeWAV(filepath.Join(d.Wavs(), f))
		if err != nil {
			a.Unread++
			continue
		}
		a.Dur += st.dur
		switch {
		case st.peak < 1000:
			a.Quiet = append(a.Quiet, f)
		case st.clipped > st.samples/1000:
			a.Clipped = append(a.Clipped, f)
		}
		if st.rms > 0 {
			levels = append(levels, 20*math.Log10(st.rms))
		}
	}
	a.Spread = stddev(levels)
	return a, nil
}

// Warnings son los avisos de la revisión, listos para mostrar. Vacío si
// todo está bien.
func (a Audit) Warnings() []string {
	var out []string
	if a.Dur > 0 && a.Dur < AuditMinDur {
		out = append(out, i18n.Tf("Hay %s de audio: con menos de 10 minutos la voz suele salir rara; con 20 o más sale bastante mejor.", a.Dur.Round(time.Second)))
	}
	if n := len(a.Clipped); n > 0 {
		out = append(out, i18n.Tf("%d de %d frases saturan (%s): volvé a grabarlas más lejos del micrófono o con menos ganancia, o sacalas de metadata.csv.", n, a.Clips, examples(a.Clipped)))
	}
	if n := len(a.Quiet); n > 0 {
		out = append(out, i18n.Tf("%d de %d frases casi no se escuchan (%s): volvé a grabarlas o sacalas de metadata.csv.", n, a.Clips, examples(a.Quiet)))
	}
	if a.Spread > auditMaxSpread {
		out = append(out, i18n.Tf("El volumen cambia mucho de una frase a otra (%.0f dB): grabá todas a la misma distancia del micrófono.", a.Spread))
	}
	return out
}

// examples nombra hasta tres archivos.
func examples(files []string) string {
	if len(files) > 3 {
		return strings.Join(files[:3], ", ") + "…"
	}
	return strings.Join(files, ", ")
}

func stddev(xs []float64) float64 {
	if len(xs) < 2 {
		return 0
	}
	var sum float64
	for _, x := range xs {
		sum += x
	}
	mean := sum / float64(len(xs))
	var v float64
	for _, x := range xs {
		v += (x - mean) * (x - mean)
	}
	return math.Sqrt(v / float64(len(xs)))
}

type wavStats struct {
	samples, clipped int
	peak             int
	rms              float64
	dur              time.Duration
}

var errNotPCM16 = errors.New("no es WAV PCM de 16 bits")

// analyzeWAV lee un WAV PCM de 16 bits (cualquier cantidad de canales) y
// mide pico, muestras saturadas, volumen (RMS) y duración.
func analyzeWAV(path string) (wavStats, error) {
	f, err := os.Open(path)
	if err != nil {
		return wavStats{}, err
	}
	defer f.Close()
	var hdr [12]byte
	if _, err := io.ReadFull(f, hdr[:]); err != nil || string(hdr[0:4]) != "RIFF" || string(hdr[8:12]) != "WAVE" {
		return wavStats{}, errNotPCM16
	}
	var rate, channels int
	for {
		var ch [8]byte
		if _, err := io.ReadFull(f, ch[:]); err != nil {
			return wavStats{}, errNotPCM16
		}
		size := int64(binary.LittleEndian.Uint32(ch[4:]))
		switch string(ch[0:4]) {
		case "fmt ":
			b := make([]byte, size)
			if _, err := io.ReadFull(f, b); err != nil || size < 16 {
				return wavStats{}, errNotPCM16
			}
			if binary.LittleEndian.Uint16(b[0:]) != 1 || binary.LittleEndian.Uint16(b[14:]) != 16 {
				return wavStats{}, errNotPCM16
			}
			channels = int(binary.LittleEndian.Uint16(b[2:]))
			rate = int(binary.LittleEndian.Uint32(b[4:]))
			if size%2 == 1 {
				f.Seek(1, io.SeekCurrent)
			}
		case "data":
			if rate == 0 || channels == 0 {
				return wavStats{}, errNotPCM16
			}
			return pcmStats(io.LimitReader(f, size), rate, channels)
		default:
			if _, err := f.Seek(size+size%2, io.SeekCurrent); err != nil {
				return wavStats{}, errNotPCM16
			}
		}
	}
}

func pcmStats(r io.Reader, rate, channels int) (wavStats, error) {
	var st wavStats
	var sum float64
	buf := make([]byte, 64*1024)
	for {
		n, err := io.ReadFull(r, buf)
		for i := 0; i+1 < n; i += 2 {
			s := int(int16(binary.LittleEndian.Uint16(buf[i:])))
			if s < 0 {
				s = -s
			}
			if s > st.peak {
				st.peak = s
			}
			if s >= 32000 {
				st.clipped++
			}
			sum += float64(s) * float64(s)
			st.samples++
		}
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			break
		}
		if err != nil {
			return wavStats{}, err
		}
	}
	if st.samples > 0 {
		st.rms = math.Sqrt(sum / float64(st.samples))
	}
	st.dur = time.Duration(st.samples/channels) * time.Second / time.Duration(rate)
	return st, nil
}
