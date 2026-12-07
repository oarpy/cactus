package setup

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/tuna"
	"github.com/oarpy/cactus/internal/voice"
)

// voiceFiles son los modelos que necesita la voz de Tuna: whisper y la voz
// de Piper elegida en tuna.toml, si es del catálogo (una entrenada o un
// .onnx propio ya están en disco). Con la palabra de activación se suma un
// modelo más chico y rápido para detectarla.
func voiceFiles(home, voiceName string, wake bool) [][2]string {
	d := voice.Dir(home)
	files := [][2]string{{voice.WhisperModelURL, filepath.Join(d, voice.WhisperModelName)}}
	files = append(files, VoiceDownloads(home, voiceName)...)
	if wake {
		files = append(files, [2]string{voice.WakeModelURL, filepath.Join(d, voice.WakeModelName)})
	}
	return files
}

// VoiceDownloads son el .onnx y el .onnx.json de una voz de Piper del
// catálogo (nada si no es del catálogo o es de Kokoro, que se instala con
// voice.KokoroSetup).
func VoiceDownloads(home, name string) [][2]string {
	if name == "" {
		name = voice.DefaultVoice
	}
	v, ok := voice.FindVoice(name)
	if !ok || v.Kokoro() {
		return nil
	}
	onnx := voice.VoicePath(home, v.ID)
	return [][2]string{{v.URL(), onnx}, {v.URL() + ".json", onnx + ".json"}}
}

// DownloadVoice baja una voz del catálogo si falta y dice qué bajó.
func DownloadVoice(ctx context.Context, home, name string) ([]string, error) {
	var out []string
	for _, f := range VoiceDownloads(home, name) {
		if _, err := os.Stat(f[1]); err == nil {
			continue
		}
		if err := Download(ctx, f[0], f[1]); err != nil {
			return out, i18n.Errorf("no se pudo descargar %s: %w", filepath.Base(f[1]), err)
		}
		out = append(out, f[1])
	}
	return out, nil
}

// WakeUnitName es el servicio de systemd del usuario que escucha "Tuna".
const WakeUnitName = "cactus-tuna-listen.service"

// WakeUnit es la unidad de systemd que arranca la escucha junto con la
// sesión gráfica (Niri).
func WakeUnit(cactusBin string) string {
	return `# Generado por cactus. Se prende y apaga con: cactus tuna wake on|off
[Unit]
Description=Tuna escucha su nombre
PartOf=graphical-session.target
After=graphical-session.target pipewire.service

[Service]
ExecStart=` + cactusBin + ` tuna listen
Restart=on-failure
RestartSec=5

[Install]
WantedBy=graphical-session.target
`
}

// EnableWake escribe la unidad y la habilita (o la deshabilita).
func EnableWake(ctx context.Context, e Env, on bool) (string, error) {
	path := filepath.Join(e.ConfigDir, "systemd", "user", WakeUnitName)
	if !on {
		if _, err := os.Stat(path); err != nil {
			return wakeAlreadyOff(), nil
		}
		if err := e.SystemctlUser(ctx, "disable", "--now", WakeUnitName); err != nil {
			return "", err
		}
		return i18n.T("Tuna ya no escucha su nombre"), nil
	}
	if _, err := writeFile(path, WakeUnit(e.CactusBin)); err != nil {
		return "", err
	}
	if err := e.SystemctlUser(ctx, "daemon-reload"); err != nil {
		return "", err
	}
	if err := e.SystemctlUser(ctx, "enable", "--now", WakeUnitName); err != nil {
		return "", err
	}
	return i18n.T("Tuna escucha su nombre: decí \"Tuna\" y tu pedido"), nil
}

// wakeAlreadyOff es lo que dice EnableWake si no había nada que apagar
// (voiceStep no lo muestra).
func wakeAlreadyOff() string { return i18n.T("La palabra de activación ya estaba apagada") }

// voiceStep descarga los modelos de voz que falten y prende o apaga la
// palabra de activación según lo elegido.
func voiceStep(ctx context.Context, e Env) ([]string, error) {
	wake := has(e.chosen("voice"), "wake")
	if !wake && !has(e.chosen("voice"), "on") {
		if e.SystemctlUser != nil {
			if msg, err := EnableWake(ctx, e, false); err == nil && msg != wakeAlreadyOff() {
				return []string{i18n.T("La voz de Tuna está desactivada"), msg}, nil
			}
		}
		return []string{i18n.T("La voz de Tuna está desactivada")}, nil
	}
	download := e.Download
	if download == nil {
		download = Download
	}
	cfg := tuna.LoadConfig(filepath.Join(e.ConfigDir, "cactus", "tuna.toml"))
	var out []string
	for _, f := range voiceFiles(e.Home, cfg.Voice, wake) {
		if _, err := os.Stat(f[1]); err == nil {
			continue
		}
		if err := download(ctx, f[0], f[1]); err != nil {
			return out, i18n.Errorf("no se pudo descargar %s: %w", filepath.Base(f[1]), err)
		}
		out = append(out, i18n.Tf("Descargado %s", e.rel(f[1])))
	}
	if len(out) == 0 {
		out = []string{i18n.T("Los modelos de voz ya estaban descargados")}
	}
	if vc := cfg.VoiceConfig(e.Home); vc.KokoroVoice != "" {
		if !voice.KokoroReady(e.Home) {
			out = append(out, i18n.Tf("Aviso: la voz de tuna.toml (%s) es de Kokoro y no está instalado; instalalo con cactus tuna voice set %s", cfg.Voice, cfg.Voice))
		}
	} else if p := vc.PiperVoice; !fileExists(p) {
		out = append(out, i18n.Tf("Aviso: la voz de tuna.toml (%s) no está en %s; elegí otra con cactus tuna voice set", cfg.Voice, e.rel(p)))
	}
	if e.SystemctlUser != nil {
		msg, err := EnableWake(ctx, e, wake)
		if err != nil {
			return out, i18n.Errorf("palabra de activación: %w", err)
		}
		if wake || msg != wakeAlreadyOff() {
			out = append(out, msg)
		}
	}
	return out, nil
}

// Download baja un archivo a un .part y lo renombra al terminar, así una
// descarga cortada no deja un modelo roto.
func Download(ctx context.Context, url, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return i18n.Errorf("respuesta %s", resp.Status)
	}
	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	fmt.Print(i18n.Tf("  Descargando %s (%d MB)…\n", filepath.Base(dst), resp.ContentLength>>20))
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
