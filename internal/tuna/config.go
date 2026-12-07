package tuna

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/voice"
)

// Config es ~/.config/cactus/tuna.toml.
type Config struct {
	Provider    string // claude-code | ollama | auto
	ClaudeModel string // "" = el modelo por defecto de la cuenta
	OllamaModel string
	OllamaURL   string
	// OllamaKeepAlive es cuánto queda el modelo cargado en la GPU después de
	// responder: "-1" para siempre, "0" lo saca enseguida, o una duración
	// ("30m", "2h") o una cantidad de segundos.
	OllamaKeepAlive string
	// OllamaThink deja que los modelos que "piensan" (qwen3, deepseek-r1…)
	// razonen antes de responder: contestan mejor pero tardan mucho más.
	OllamaThink bool
	// OllamaPreload carga el modelo en la GPU al iniciar la sesión (cactus
	// tuna warm), para que el primer pedido no tenga que esperarlo.
	OllamaPreload bool
	// Memory le da a Tuna (con Claude Code) la memoria de Engram, la misma de
	// los agentes de código, si engram está instalado.
	Memory bool

	// Voz (Piper). Voice es un nombre de voz o la ruta a un .onnx; los
	// ceros dejan lo que trae el modelo.
	Voice           string
	VoiceSpeaker    string
	VoiceSpeed      float64
	VoiceNoiseScale float64
	VoiceNoiseW     float64
}

// DefaultOllamaKeepAlive deja el modelo cargado hasta que se reinicie Ollama.
const DefaultOllamaKeepAlive = "-1"

// DefaultConfigFile es el contenido inicial de tuna.toml para un proveedor.
func DefaultConfigFile(provider string) string {
	return `# Configuración de Tuna. La crea cactus setup; podés cambiarla.

# claude-code: usa Claude con tu suscripción, a través de Claude Code.
# ollama: usa un modelo local.
# auto: usa Claude Code y, si no está disponible (sin sesión, sin conexión o
#       sin límite del plan), el modelo local.
provider = "` + provider + `"

# Modelo de Claude Code (por ejemplo "sonnet" u "opus"). Vacío: el de tu cuenta.
claude_model = ""

ollama_model = "` + DefaultOllamaModel + `"
ollama_url = "` + DefaultOllamaURL + `"

# Cuánto queda el modelo local cargado en la GPU después de responder, para
# no tener que cargarlo de nuevo en cada pedido. "-1": siempre (hasta que se
# reinicie Ollama); "0": se saca enseguida; o un tiempo como "30m" o "2h".
ollama_keep_alive = "` + DefaultOllamaKeepAlive + `"

# Cargar el modelo local en la GPU al iniciar la sesión, así el primer pedido
# no lo espera. Solo se usa con provider = "ollama" (con "auto" responde
# Claude y el modelo local ocuparía la memoria de la GPU sin usarse).
ollama_preload = true

# Dejar que el modelo local "piense" antes de responder (qwen3, deepseek-r1…):
# responde mejor los pedidos difíciles, pero tarda mucho más.
ollama_think = false

# Memoria entre conversaciones con Engram (la misma de los agentes de código),
# si está instalado. Solo con Claude Code y nunca con la pantalla bloqueada.
memory = true
` + voiceSection
}

// voiceSection explica las claves de la voz. Se agrega al final de un
// tuna.toml viejo la primera vez que se cambia la voz.
const voiceSection = `
# Voz de Tuna (Piper o Kokoro). Las voces se listan con: cactus tuna voice list
# Un nombre (del catálogo, como kokoro-dora, o entrenado con cactus tuna voice
# train) o la ruta a un .onnx de Piper, con su .onnx.json al lado.
voice = ""
# Locutor, en voces de Piper que traen varios. Vacío: el de la voz.
voice_speaker = ""
# Velocidad: 1 normal, 1.15 un poco más rápido, 0.9 más pausado.
voice_speed = 1.0
# Entonación (0.3 pareja, 0.8 más expresiva) y ritmo entre sonidos
# (0.3 parejo, 1.0 más suelto). 0: lo que trae la voz. Solo en Piper.
voice_noise_scale = 0
voice_noise_w = 0
`

// LoadConfig lee tuna.toml. Lo que falte toma el valor por defecto.
func LoadConfig(path string) Config {
	c := Config{
		Provider: "auto", OllamaModel: DefaultOllamaModel, OllamaURL: DefaultOllamaURL,
		OllamaKeepAlive: DefaultOllamaKeepAlive, OllamaPreload: true, Memory: true, VoiceSpeed: 1,
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return c
	}
	num := func(v string, dst *float64) {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0 && f < 10 {
			*dst = f
		}
	}
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		if !ok {
			continue
		}
		v = strings.Trim(strings.TrimSpace(v), `"`)
		if v == "" {
			continue
		}
		switch strings.TrimSpace(k) {
		case "provider":
			c.Provider = v
		case "claude_model":
			c.ClaudeModel = v
		case "ollama_model":
			c.OllamaModel = v
		case "ollama_url":
			c.OllamaURL = v
		case "ollama_keep_alive":
			c.OllamaKeepAlive = v
		case "ollama_think":
			c.OllamaThink = v == "true"
		case "ollama_preload":
			c.OllamaPreload = v != "false"
		case "memory":
			c.Memory = v != "false"
		case "voice":
			c.Voice = v
		case "voice_speaker":
			c.VoiceSpeaker = v
		case "voice_speed":
			num(v, &c.VoiceSpeed)
		case "voice_noise_scale":
			num(v, &c.VoiceNoiseScale)
		case "voice_noise_w":
			num(v, &c.VoiceNoiseW)
		}
	}
	if c.VoiceSpeed == 0 {
		c.VoiceSpeed = 1
	}
	return c
}

// SetConfigValue cambia una clave de tuna.toml sin tocar el resto (ni los
// comentarios). Si falta y es de la voz, suma la sección explicada.
func SetConfigValue(path, key, value string) error {
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	text := string(b)
	if os.IsNotExist(err) {
		text = DefaultConfigFile("auto")
	}
	if !hasKey(text, key) && strings.HasPrefix(key, "voice") && !hasKey(text, "voice") {
		text = strings.TrimRight(text, "\n") + "\n" + voiceSection
	}
	line := key + " = " + strconv.Quote(value)
	if _, err := strconv.ParseFloat(value, 64); err == nil {
		line = key + " = " + value
	}
	lines := strings.Split(text, "\n")
	done := false
	for i, l := range lines {
		if k, _, ok := strings.Cut(strings.TrimSpace(l), "="); ok && !strings.HasPrefix(strings.TrimSpace(l), "#") && strings.TrimSpace(k) == key {
			lines[i] = line
			done = true
			break
		}
	}
	text = strings.Join(lines, "\n")
	if !done {
		text = strings.TrimRight(text, "\n") + "\n" + line + "\n"
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		return i18n.Errorf("no se pudo guardar %s: %w", path, err)
	}
	return nil
}

func hasKey(text, key string) bool {
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimSpace(l)
		if k, _, ok := strings.Cut(l, "="); ok && !strings.HasPrefix(l, "#") && strings.TrimSpace(k) == key {
			return true
		}
	}
	return false
}

// VoiceConfig arma la configuración de voz con lo elegido en tuna.toml.
// Si no se eligió locutor, usa el que el catálogo recomienda para esa voz.
func (c Config) VoiceConfig(home string) voice.Config {
	cfg := voice.DefaultConfig(home)
	name := c.Voice
	if name == "" {
		name = voice.DefaultVoice
	}
	cfg.PiperVoice = voice.VoicePath(home, name)
	cfg.Voice = name
	cfg.Style = voice.Style{Speaker: c.VoiceSpeaker, Speed: c.VoiceSpeed, NoiseScale: c.VoiceNoiseScale, NoiseW: c.VoiceNoiseW}
	if v, ok := voice.FindVoice(name); ok {
		if v.Kokoro() {
			cfg.KokoroVoice = v.Model
		} else if cfg.Style.Speaker == "" {
			cfg.Style.Speaker = v.Speaker
		}
	}
	return cfg
}
