package voice

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
)

// Config dice dónde están los modelos y en qué idioma se habla.
type Config struct {
	WhisperModel string // archivo ggml de whisper.cpp para los pedidos
	WakeModel    string // modelo más chico y rápido para detectar "Tuna"
	PiperVoice   string // archivo .onnx de Piper (con su .onnx.json al lado)
	KokoroVoice  string // voz de Kokoro (ef_dora…); si está, habla Kokoro y no Piper
	Voice        string // nombre de la voz en tuna.toml, para los mensajes
	Home         string // carpeta del usuario, donde está Kokoro
	Style        Style  // velocidad, entonación y locutor
	Language     string // "es"
}

// Modelos que descarga cactus setup.
const (
	WhisperModelName = "ggml-small.bin"
	WhisperModelURL  = "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-small.bin"
	WakeModelName    = "ggml-base.bin"
	WakeModelURL     = "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base.bin"
)

// Dir es donde se guardan los modelos de voz.
func Dir(home string) string { return filepath.Join(home, ".local", "share", "cactus", "voice") }

// DefaultConfig usa los modelos que descarga cactus setup y la voz de
// Piper por defecto, sin ajustes.
func DefaultConfig(home string) Config {
	d := Dir(home)
	return Config{
		WhisperModel: filepath.Join(d, WhisperModelName),
		WakeModel:    filepath.Join(d, WakeModelName),
		PiperVoice:   VoicePath(home, DefaultVoice),
		Voice:        DefaultVoice,
		Home:         home,
		Language:     "es",
	}
}

// ErrNoSpeech indica que no se escuchó a nadie hablar.
var ErrNoSpeech error = textError(i18n.M("no escuché nada"))

// textError es un error fijo que se traduce al mostrarse (no al arrancar,
// que congelaría el idioma); como es un valor comparable, errors.Is sigue
// funcionando.
type textError string

func (e textError) Error() string { return i18n.T(string(e)) }

// Record graba del micrófono hasta que el usuario termina de hablar.
// Devuelve audio s16le mono a 16 kHz.
func Record(ctx context.Context) ([]byte, error) { return RecordLevels(ctx, nil) }

// Level pasa el volumen de un cuadro (raíz cuadrática media de s16le) a un
// número de 0 a 1 para dibujar la onda: escala logarítmica entre el ruido
// de fondo y una voz fuerte.
func Level(r float64) float64 {
	if r <= 100 {
		return 0
	}
	return math.Min(1, math.Log10(r/100)/math.Log10(80))
}

// RecordLevels es Record y además llama a onLevel (si no es nil) con el
// volumen de cada cuadro, de 0 a 1 (la onda del notch).
func RecordLevels(ctx context.Context, onLevel func(float64)) ([]byte, error) {
	if out, err := exec.CommandContext(ctx, "pactl", "list", "short", "sources").Output(); err == nil && !hasMicrophone(string(out)) {
		return nil, ErrNoMicrophone
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(ctx, "parecord", "--raw", "--format=s16le", "--rate=16000", "--channels=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, i18n.Errorf("no se pudo grabar (¿está instalado libpulse?): %w", err)
	}
	pcm, err := listen(out, NewVAD(), onLevel)
	cancel()
	_ = cmd.Wait()
	return pcm, micError(err, stderr.String())
}

// ErrNoMicrophone: no hay ninguna entrada de audio, solo los "monitor" de
// las salidas.
var ErrNoMicrophone error = textError(i18n.M("no hay ningún micrófono conectado"))

// hasMicrophone dice si en `pactl list short sources` hay alguna entrada que
// no sea el monitor de una salida (lo que suena, no un micrófono).
func hasMicrophone(sources string) bool {
	for _, line := range strings.Split(sources, "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && !strings.HasSuffix(f[1], ".monitor") {
			return true
		}
	}
	return false
}

// micError explica un corte de la grabación: el motivo de parecord si lo
// dijo (su última línea), y si no, que el micrófono no mandó audio. En vez
// de un "EOF" que no le dice nada a nadie.
func micError(err error, stderr string) error {
	if err == nil || errors.Is(err, ErrNoSpeech) || !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return err
	}
	lines := strings.Split(strings.TrimSpace(stderr), "\n")
	if msg := strings.TrimSpace(lines[len(lines)-1]); msg != "" {
		return i18n.Errorf("no se pudo usar el micrófono: %s", msg)
	}
	return i18n.New("el micrófono no mandó audio: revisá que esté conectado y elegido como entrada en Sonido")
}

// listen lee cuadros hasta que el VAD dice basta.
func listen(r io.Reader, v *VAD, onLevel func(float64)) ([]byte, error) {
	var pcm bytes.Buffer
	frame := make([]byte, frameLen*2)
	for {
		if _, err := io.ReadFull(r, frame); err != nil {
			if v.HeardSpeech() {
				return pcm.Bytes(), nil
			}
			return nil, i18n.Errorf("se cortó la grabación: %w", err)
		}
		pcm.Write(frame)
		if onLevel != nil {
			onLevel(Level(rms(frame)))
		}
		switch v.Feed(frame) {
		case Done, TooLong:
			return pcm.Bytes(), nil
		case NoSpeech:
			return nil, ErrNoSpeech
		}
	}
}

// findBin devuelve el primer programa de la lista que esté instalado.
func findBin(names ...string) (string, error) {
	for _, n := range names {
		if p, err := exec.LookPath(n); err == nil {
			return p, nil
		}
	}
	return "", i18n.Errorf("no está instalado ninguno de: %s", strings.Join(names, ", "))
}

// Transcribe pasa el audio a texto con whisper.cpp y el modelo de pedidos.
func Transcribe(ctx context.Context, cfg Config, pcm []byte) (string, error) {
	return TranscribeWith(ctx, cfg, cfg.WhisperModel, "", pcm)
}

// TranscribeWith usa el modelo dado. prompt orienta a whisper sobre
// palabras que probablemente aparezcan (por ejemplo "Tuna").
func TranscribeWith(ctx context.Context, cfg Config, model, prompt string, pcm []byte) (string, error) {
	bin, err := findBin("whisper-cli", "whisper-cpp")
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(model); err != nil {
		return "", i18n.Errorf("falta el modelo de whisper en %s: corré cactus setup", model)
	}
	f, err := os.CreateTemp("", "cactus-voz-*.wav")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	if err := WriteWAV(f, pcm, SampleRate); err != nil {
		f.Close()
		return "", err
	}
	f.Close()

	out, err := exec.CommandContext(ctx, bin, whisperArgs(cfg.Language, model, prompt, f.Name())...).Output()
	if err != nil {
		return "", i18n.Errorf("whisper falló: %w", err)
	}
	return cleanTranscript(string(out)), nil
}

func whisperArgs(lang, model, prompt, wav string) []string {
	if lang == "" {
		lang = "es"
	}
	args := []string{"-m", model, "-f", wav, "-l", lang, "--no-timestamps", "--no-prints"}
	if prompt != "" {
		args = append(args, "--prompt", prompt)
	}
	return args
}

var bracketed = regexp.MustCompile(`\[[^\]]*\]|\([^)]*\)`)

// cleanTranscript junta las líneas y saca marcas como [música] o (risas).
func cleanTranscript(s string) string {
	s = bracketed.ReplaceAllString(s, " ")
	return strings.Join(strings.Fields(s), " ")
}

// Speak lee un texto en voz alta con Piper (o Kokoro, si la voz es de
// Kokoro) y lo reproduce con PipeWire.
func Speak(ctx context.Context, cfg Config, text string) error {
	text = speakable(text)
	if text == "" {
		return nil
	}
	f, err := os.CreateTemp("", "cactus-tuna-*.wav")
	if err != nil {
		return err
	}
	f.Close()
	defer os.Remove(f.Name())
	if cfg.KokoroVoice != "" {
		err := speakKokoro(ctx, cfg, text, f.Name())
		if err == nil {
			return exec.CommandContext(ctx, "pw-play", f.Name()).Run()
		}
		// Sin Kokoro (se borró o no se instaló), mejor la voz de Piper por
		// defecto que una Tuna muda.
		fallback := VoicePath(cfg.Home, DefaultVoice)
		if _, statErr := os.Stat(fallback); cfg.Home == "" || statErr != nil {
			return err
		}
		fmt.Fprintln(os.Stderr, i18n.Tf("%v; hablo con %s", err, DefaultVoice))
		cfg.KokoroVoice, cfg.PiperVoice, cfg.Style = "", fallback, Style{Speed: cfg.Style.Speed}
	}

	bin, err := findPiper()
	if err != nil {
		return err
	}
	if _, err := os.Stat(cfg.PiperVoice); err != nil {
		return i18n.Errorf("falta la voz de Piper en %s: corré cactus setup o elegí otra con cactus tuna voice set", cfg.PiperVoice)
	}
	cmd := exec.CommandContext(ctx, bin, piperArgs(cfg, f.Name())...)
	cmd.Stdin = strings.NewReader(text)
	if out, err := cmd.CombinedOutput(); err != nil {
		msg := strings.TrimSpace(string(out))
		if strings.Contains(msg, "single codepoint") || strings.Contains(msg, "one codepoint") {
			return i18n.New("esta voz necesita Piper 1.5 o más y tenés el 1.2: corré cactus tuna voice install-piper")
		}
		return i18n.Errorf("piper falló: %v: %s", err, msg)
	}
	return exec.CommandContext(ctx, "pw-play", f.Name()).Run()
}

// PlayWAV reproduce un WAV en memoria (por ejemplo el pitido).
func PlayWAV(ctx context.Context, wav []byte) error {
	f, err := os.CreateTemp("", "cactus-sonido-*.wav")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(wav); err != nil {
		f.Close()
		return err
	}
	f.Close()
	return exec.CommandContext(ctx, "pw-play", f.Name()).Run()
}

// Microphone abre el micrófono como flujo continuo s16le mono a 16 kHz.
func Microphone(ctx context.Context) (io.ReadCloser, error) {
	cmd := exec.CommandContext(ctx, "parecord", "--raw", "--format=s16le", "--rate=16000", "--channels=1")
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, i18n.Errorf("no se pudo abrir el micrófono: %w", err)
	}
	return &procReader{ReadCloser: out, cmd: cmd}, nil
}

type procReader struct {
	io.ReadCloser
	cmd *exec.Cmd
}

func (p *procReader) Close() error {
	_ = p.cmd.Process.Kill()
	_ = p.ReadCloser.Close()
	_ = p.cmd.Wait()
	return nil
}

// findPiper busca Piper. En Arch "piper" puede ser otro programa (el de
// configurar mouses), así que solo se acepta si entiende --model.
func findPiper() (string, error) {
	if p, err := exec.LookPath("piper-tts"); err == nil {
		return p, nil
	}
	if p, err := exec.LookPath("piper"); err == nil {
		help, _ := exec.Command(p, "--help").CombinedOutput()
		if strings.Contains(string(help), "--model") {
			return p, nil
		}
	}
	return "", i18n.New("Piper no está instalado (paquete piper-tts-whl: corré cactus install)")
}

var (
	mdLink  = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	mdMarks = strings.NewReplacer("**", "", "__", "", "`", "", "#", "", "*", "", "> ", "")
)

// speakable saca el formato que no se puede leer en voz alta.
func speakable(s string) string {
	s = mdLink.ReplaceAllString(s, "$1")
	s = mdMarks.Replace(s)
	var b strings.Builder
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(l), "-•"))
		if l == "" {
			continue
		}
		if b.Len() > 0 {
			if strings.ContainsAny(b.String()[b.Len()-1:], ".!?:;,") {
				b.WriteString(" ")
			} else {
				b.WriteString(". ")
			}
		}
		b.WriteString(l)
	}
	return b.String()
}
