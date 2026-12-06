package voice

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// sine es s16le mono a TrainRate: una senoidal de amplitud amp que dura d.
func sine(amp float64, d time.Duration) []byte {
	n := int(d.Seconds() * TrainRate)
	var b bytes.Buffer
	for i := 0; i < n; i++ {
		s := amp * math.Sin(2*math.Pi*220*float64(i)/TrainRate)
		binary.Write(&b, binary.LittleEndian, int16(math.Max(-32768, math.Min(32767, s))))
	}
	return b.Bytes()
}

func TestAuditClean(t *testing.T) {
	ds := Dataset{Dir: t.TempDir()}
	for i := 0; i < 3; i++ {
		ds.Save(i, "hola", sine(8000, 4*time.Minute))
	}
	a, err := ds.Audit()
	if err != nil {
		t.Fatal(err)
	}
	if a.Clips != 3 || a.Dur != 12*time.Minute || a.Unread != 0 {
		t.Fatalf("audit: %+v", a)
	}
	if w := a.Warnings(); len(w) != 0 {
		t.Fatalf("no tenía que avisar nada: %v", w)
	}
}

func TestAuditProblems(t *testing.T) {
	ds := Dataset{Dir: t.TempDir()}
	ds.Save(0, "bien", sine(8000, 2*time.Second))
	ds.Save(1, "satura", sine(40000, 2*time.Second))
	ds.Save(2, "muda", sine(300, 2*time.Second))
	ds.Save(3, "bien", sine(9000, 2*time.Second))
	// Un archivo que no es WAV PCM de 16 bits no se revisa, pero cuenta.
	os.WriteFile(filepath.Join(ds.Wavs(), "x.wav"), []byte("no es un wav"), 0o644)
	f, _ := os.OpenFile(ds.Metadata(), os.O_APPEND|os.O_WRONLY, 0o644)
	f.WriteString("x.wav|otro\n")
	f.Close()

	a, err := ds.Audit()
	if err != nil {
		t.Fatal(err)
	}
	if a.Clips != 5 || a.Unread != 1 || a.Dur != 8*time.Second {
		t.Fatalf("audit: %+v", a)
	}
	if len(a.Clipped) != 1 || a.Clipped[0] != "0002.wav" || len(a.Quiet) != 1 || a.Quiet[0] != "0003.wav" {
		t.Fatalf("saturadas %v, mudas %v", a.Clipped, a.Quiet)
	}
	if a.Spread < auditMaxSpread {
		t.Fatalf("el volumen cambia mucho: %.1f dB", a.Spread)
	}
	w := strings.Join(a.Warnings(), "\n")
	for _, want := range []string{"menos de 10 minutos", "saturan (0002.wav)", "casi no se escuchan (0003.wav)", "volumen cambia mucho"} {
		if !strings.Contains(w, want) {
			t.Errorf("falta %q en:\n%s", want, w)
		}
	}
}

// Lee WAV con otros bloques antes de data, estéreo y a otra frecuencia
// (los de --dataset no siempre son como los que graba cactus).
func TestAnalyzeWAVChunks(t *testing.T) {
	pcm := sine(8000, time.Second) // mono a 22050: como estéreo a 11025 dura lo mismo
	var b bytes.Buffer
	b.WriteString("RIFF")
	binary.Write(&b, binary.LittleEndian, uint32(0))
	b.WriteString("WAVE")
	b.WriteString("LIST")
	binary.Write(&b, binary.LittleEndian, uint32(3))
	b.WriteString("abc\x00") // bloque impar + relleno
	b.WriteString("fmt ")
	binary.Write(&b, binary.LittleEndian, uint32(16))
	binary.Write(&b, binary.LittleEndian, []uint16{1, 2})
	binary.Write(&b, binary.LittleEndian, []uint32{11025, 11025 * 4})
	binary.Write(&b, binary.LittleEndian, []uint16{4, 16})
	b.WriteString("data")
	binary.Write(&b, binary.LittleEndian, uint32(len(pcm)))
	b.Write(pcm)
	path := filepath.Join(t.TempDir(), "a.wav")
	os.WriteFile(path, b.Bytes(), 0o644)
	st, err := analyzeWAV(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.dur != time.Second || st.peak < 7900 || st.clipped != 0 {
		t.Fatalf("stats: %+v", st)
	}
}
