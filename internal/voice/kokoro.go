package voice

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
)

// Kokoro es el otro motor de voz de Tuna, además de Piper. Usa el modelo
// Kokoro-82M (Apache 2.0) con kokoro-onnx: onnxruntime en el procesador,
// sin PyTorch ni placa de video. En una prueba con las mismas frases,
// whisper entendió todo lo que dijo y tardó ~0,4 s por frase (más el
// arranque de Python); el español sale de espeak-ng (lo trae
// espeakng-loader), con acento neutro, no rioplatense.
const (
	EngineKokoro = "kokoro"

	// KokoroOnnxVersion es la versión de kokoro-onnx que se instala.
	KokoroOnnxVersion = "0.6.1"
	kokoroPython      = "3.12"
	kokoroRelease     = "https://github.com/thewh1teagle/kokoro-onnx/releases/download/model-files-v1.0/"
)

// kokoroFiles son el modelo y las voces, con su sha256.
var kokoroFiles = []struct{ Name, SHA256 string }{
	{"kokoro-v1.0.onnx", "7d5df8ecf7d4b1878015a32686053fd0eebe2bc377234608764cc0ef3636a6c5"},
	{"voices-v1.0.bin", "bca610b8308e8d99f32e6fe4197e7ec01679264efed0cac9140fe9c29f1fbf7d"},
}

// KokoroDir es donde vive Kokoro: el entorno de Python y los modelos.
func KokoroDir(home string) string { return filepath.Join(Dir(home), "kokoro") }

func kokoroPythonBin(home string) string {
	return filepath.Join(KokoroDir(home), "env", "bin", "python")
}
func kokoroMark(home string) string   { return filepath.Join(KokoroDir(home), ".cactus-ready") }
func kokoroModel(home string) string  { return filepath.Join(KokoroDir(home), kokoroFiles[0].Name) }
func kokoroVoices(home string) string { return filepath.Join(KokoroDir(home), kokoroFiles[1].Name) }

// kokoroReady es lo que anota la marca del entorno: si cambia la versión,
// se vuelve a instalar.
func kokoroReady() string { return "kokoro-onnx " + KokoroOnnxVersion }

// KokoroReady dice si Kokoro está instalado: el entorno de la versión
// actual y los dos archivos del modelo.
func KokoroReady(home string) bool {
	b, err := os.ReadFile(kokoroMark(home))
	if err != nil || strings.TrimSpace(string(b)) != kokoroReady() {
		return false
	}
	for _, f := range []string{kokoroPythonBin(home), kokoroModel(home), kokoroVoices(home)} {
		if _, err := os.Stat(f); err != nil {
			return false
		}
	}
	return true
}

// KokoroSetup instala Kokoro como el usuario (con uv, sin root).
type KokoroSetup struct {
	Home     string
	Out      io.Writer
	Exec     func(ctx context.Context, dir string, name string, args ...string) error
	Download func(ctx context.Context, url, dst string) error
}

// Install arma el entorno y baja el modelo (~350 MB) si falta algo.
func (k KokoroSetup) Install(ctx context.Context) error {
	if KokoroReady(k.Home) {
		return nil
	}
	dir := KokoroDir(k.Home)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	fmt.Fprintln(k.Out, i18n.T("Instalando Kokoro: un entorno de Python con kokoro-onnx y el modelo (unos 500 MB la primera vez)"))
	env := filepath.Join(dir, "env")
	if err := k.Exec(ctx, dir, "uv", "venv", "--allow-existing", "--python", kokoroPython, env); err != nil {
		return fmt.Errorf("uv venv: %w", err)
	}
	if err := k.Exec(ctx, dir, "uv", "pip", "install", "--python", kokoroPythonBin(k.Home), "kokoro-onnx=="+KokoroOnnxVersion); err != nil {
		return fmt.Errorf("uv pip install kokoro-onnx: %w", err)
	}
	for _, f := range kokoroFiles {
		dst := filepath.Join(dir, f.Name)
		if checkSHA256(dst, f.SHA256) == nil {
			continue
		}
		if err := k.Download(ctx, kokoroRelease+f.Name, dst); err != nil {
			return i18n.Errorf("no se pudo descargar %s: %w", f.Name, err)
		}
		if err := checkSHA256(dst, f.SHA256); err != nil {
			return err
		}
	}
	return os.WriteFile(kokoroMark(k.Home), []byte(kokoroReady()+"\n"), 0o644)
}

// kokoroScript lee el texto de stdin y escribe un WAV de 16 bits.
// Argumentos: modelo, voces, voz, velocidad y archivo de salida.
const kokoroScript = `import sys, wave
import numpy as np
from kokoro_onnx import Kokoro
model, voices, name, speed, out = sys.argv[1:6]
samples, rate = Kokoro(model, voices).create(sys.stdin.read(), voice=name, speed=float(speed), lang="es")
pcm = (np.clip(samples, -1, 1) * 32767).astype("<i2")
with wave.open(out, "wb") as w:
    w.setnchannels(1)
    w.setsampwidth(2)
    w.setframerate(rate)
    w.writeframes(pcm.tobytes())
`

// kokoroSpeed lleva la velocidad de tuna.toml al rango que acepta
// Kokoro (0,5 a 2; 0 es la normal).
func kokoroSpeed(s float64) string {
	switch {
	case s <= 0:
		s = 1
	case s < 0.5:
		s = 0.5
	case s > 2:
		s = 2
	}
	return fmtFloat(s)
}

// kokoroArgs arma `python -I -c kokoroScript …`. -I: sin la carpeta
// actual en sys.path, para que un numpy.py o wave.py de donde se corre
// cactus no se importe en lugar del de verdad.
func kokoroArgs(home string, cfg Config, out string) []string {
	return []string{"-I", "-c", kokoroScript, kokoroModel(home), kokoroVoices(home), cfg.KokoroVoice, kokoroSpeed(cfg.Style.Speed), out}
}

// speakKokoro escribe en out el WAV de text con Kokoro.
func speakKokoro(ctx context.Context, cfg Config, text, out string) error {
	home := cfg.Home
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	if !KokoroReady(home) {
		return i18n.Errorf("Kokoro no está instalado: corré cactus tuna voice set %s", cfg.Voice)
	}
	cmd := exec.CommandContext(ctx, kokoroPythonBin(home), kokoroArgs(home, cfg, out)...)
	cmd.Stdin = strings.NewReader(text)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return i18n.Errorf("kokoro falló: %v: %s", err, lastLine(stderr.String()))
	}
	return nil
}

// lastLine es la última línea con texto (el error, al final de un
// traceback de Python).
func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}
