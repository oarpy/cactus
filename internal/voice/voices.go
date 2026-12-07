package voice

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/oarpy/cactus/internal/i18n"
)

// Voice es una voz que cactus sabe descargar: de Piper, o de Kokoro si
// Engine es EngineKokoro.
type Voice struct {
	ID      string // nombre del archivo sin .onnx (en Kokoro, solo el nombre)
	Label   string
	Desc    string
	Path    string // ruta dentro de rhasspy/piper-voices
	Speaker string // locutor por defecto en voces con varios ("": el del modelo)
	Engine  string // "" (Piper) o EngineKokoro
	Model   string // en Kokoro, el nombre de la voz dentro de voices-v1.0.bin
}

// Kokoro dice si la voz es de Kokoro.
func (v Voice) Kokoro() bool { return v.Engine == EngineKokoro }

// DefaultVoice es la voz de Tuna si tuna.toml no dice otra.
const DefaultVoice = "es_AR-daniela-high"

const voicesBase = "https://huggingface.co/rhasspy/piper-voices/resolve/main/"

// Voices son las voces en español de Piper. Las "medium" nuevas
// (davefx, ald, sharvard) piden Piper 1.5 o más.
var Voices = []Voice{
	{ID: "es_AR-daniela-high", Label: "Daniela", Desc: "Mujer, rioplatense, calidad alta", Path: "es/es_AR/daniela/high/"},
	{ID: "es_ES-davefx-medium", Label: "Dave", Desc: "Hombre, español de España", Path: "es/es_ES/davefx/medium/"},
	{ID: "es_MX-ald-medium", Label: "Ald", Desc: "Hombre, mexicano", Path: "es/es_MX/ald/medium/"},
	{ID: "es_MX-claude-high", Label: "Claude", Desc: "Mujer, mexicana, calidad alta", Path: "es/es_MX/claude/high/"},
	{ID: "es_ES-sharvard-medium", Label: "Sharvard (hombre)", Desc: "Hombre, español de España; misma voz que Sharvard (mujer) con otro locutor", Path: "es/es_ES/sharvard/medium/", Speaker: "0"},
	{ID: "es_ES-carlfm-x_low", Label: "Carl", Desc: "Hombre, español de España, calidad baja (liviana)", Path: "es/es_ES/carlfm/x_low/"},
	{ID: "kokoro-dora", Label: "Dora", Desc: "Mujer, español neutro, muy clara (Kokoro)", Engine: EngineKokoro, Model: "ef_dora"},
	{ID: "kokoro-alex", Label: "Alex", Desc: "Hombre, español neutro, muy clara (Kokoro)", Engine: EngineKokoro, Model: "em_alex"},
	{ID: "kokoro-santa", Label: "Santa", Desc: "Hombre, voz grave de Papá Noel, español neutro (Kokoro)", Engine: EngineKokoro, Model: "em_santa"},
}

// FindVoice busca una voz del catálogo por ID.
func FindVoice(id string) (Voice, bool) {
	for _, v := range Voices {
		if v.ID == id {
			return v, true
		}
	}
	return Voice{}, false
}

// URL es de donde se baja el .onnx (el .onnx.json va al lado).
func (v Voice) URL() string { return voicesBase + v.Path + v.ID + ".onnx" }

// VoicePath dice dónde está el .onnx de una voz: un nombre (del catálogo
// o entrenada con cactus) vive en Dir; una ruta se usa tal cual.
func VoicePath(home, name string) string {
	if name == "" {
		name = DefaultVoice
	}
	if strings.HasPrefix(name, "~/") {
		return filepath.Join(home, name[2:])
	}
	if strings.ContainsRune(name, '/') || strings.HasSuffix(name, ".onnx") {
		return name
	}
	return filepath.Join(Dir(home), name+".onnx")
}

// Installed devuelve los nombres de las voces que hay en Dir (las del
// catálogo descargadas y las entrenadas), ordenados.
func Installed(home string) []string {
	m, _ := filepath.Glob(filepath.Join(Dir(home), "*.onnx"))
	var out []string
	for _, f := range m {
		if _, err := os.Stat(f + ".json"); err == nil {
			out = append(out, strings.TrimSuffix(filepath.Base(f), ".onnx"))
		}
	}
	sort.Strings(out)
	return out
}

// Style ajusta cómo habla la voz. Los ceros dejan lo que trae el modelo.
type Style struct {
	Speaker    string  // id del locutor en voces con varios; "": el del modelo
	Speed      float64 // 1 normal, 1.2 un 20 % más rápido (length_scale = 1/Speed)
	NoiseScale float64 // variación de la entonación (Piper: noise_scale)
	NoiseW     float64 // variación del ritmo entre sonidos (Piper: noise_w)
}

// piperArgs arma los argumentos de Piper. Sirven para la 1.2 (C++) y la
// 1.8 (Python), que acepta los mismos nombres con guion bajo.
func piperArgs(cfg Config, out string) []string {
	args := []string{"--model", cfg.PiperVoice, "--output_file", out}
	s := cfg.Style
	if s.Speaker != "" {
		args = append(args, "--speaker", s.Speaker)
	}
	if s.Speed > 0 && s.Speed != 1 {
		args = append(args, "--length_scale", fmtFloat(1/s.Speed))
	}
	if s.NoiseScale > 0 {
		args = append(args, "--noise_scale", fmtFloat(s.NoiseScale))
	}
	if s.NoiseW > 0 {
		args = append(args, "--noise_w", fmtFloat(s.NoiseW))
	}
	return args
}

func fmtFloat(f float64) string { return strconv.FormatFloat(f, 'f', 3, 64) }

var voiceName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,39}$`)

// CheckName revisa el nombre de una voz entrenada: minúsculas, números,
// guiones; así no pisa una del catálogo ni sale de su carpeta.
func CheckName(name string) error {
	if !voiceName.MatchString(name) {
		return i18n.Errorf("el nombre %q no sirve: usá minúsculas, números, - o _ (hasta 40)", name)
	}
	if _, ok := FindVoice(name); ok {
		return i18n.Errorf("%s es una voz del catálogo: elegí otro nombre", name)
	}
	return nil
}
