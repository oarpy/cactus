package voice

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestVoicePath(t *testing.T) {
	home := "/home/ana"
	cases := map[string]string{
		"":                  "/home/ana/.local/share/cactus/voice/es_AR-daniela-high.onnx",
		"es_MX-ald-medium":  "/home/ana/.local/share/cactus/voice/es_MX-ald-medium.onnx",
		"mi-voz":            "/home/ana/.local/share/cactus/voice/mi-voz.onnx",
		"/opt/voces/x.onnx": "/opt/voces/x.onnx",
		"~/voces/otra.onnx": "/home/ana/voces/otra.onnx",
		"relativa/voz.onnx": "relativa/voz.onnx",
		"suelta.onnx":       "suelta.onnx",
	}
	for in, want := range cases {
		if got := VoicePath(home, in); got != want {
			t.Errorf("%q: %s, quiero %s", in, got, want)
		}
	}
}

func TestVoiceCatalog(t *testing.T) {
	if _, ok := FindVoice(DefaultVoice); !ok {
		t.Fatal("la voz por defecto tiene que estar en el catálogo")
	}
	kokoro := 0
	for _, v := range Voices {
		if v.Kokoro() {
			kokoro++
			if !strings.HasPrefix(v.ID, "kokoro-") || !strings.HasPrefix(v.Model, "e") || v.Path != "" {
				t.Errorf("voz de Kokoro mal armada: %+v", v)
			}
		} else if !strings.HasPrefix(v.ID, "es_") || !strings.HasSuffix(v.URL(), "/"+v.ID+".onnx") || !strings.Contains(v.URL(), "/"+v.Path) {
			t.Errorf("voz mal armada: %+v → %s", v, v.URL())
		}
		// Los nombres de voces entrenadas no pueden pisar las del catálogo.
		if CheckName(v.ID) == nil {
			t.Errorf("%s pasa como nombre de voz propia", v.ID)
		}
	}
	if kokoro != 3 {
		t.Errorf("tiene que haber tres voces de Kokoro, hay %d", kokoro)
	}
}

func TestCheckName(t *testing.T) {
	for _, ok := range []string{"mi-voz", "abuela_2", "x"} {
		if err := CheckName(ok); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "../etc", "a/b", "Mayus", "-guion", "con espacio", strings.Repeat("a", 41)} {
		if CheckName(bad) == nil {
			t.Errorf("%q no tendría que pasar", bad)
		}
	}
}

func TestPiperArgs(t *testing.T) {
	cfg := Config{PiperVoice: "/v/x.onnx"}
	if got := strings.Join(piperArgs(cfg, "/t.wav"), " "); got != "--model /v/x.onnx --output_file /t.wav" {
		t.Fatalf("sin estilo no se pasa nada más: %s", got)
	}
	cfg.Style = Style{Speaker: "0", Speed: 1.25, NoiseScale: 0.7, NoiseW: 0.9}
	got := strings.Join(piperArgs(cfg, "/t.wav"), " ")
	for _, want := range []string{"--speaker 0", "--length_scale 0.800", "--noise_scale 0.700", "--noise_w 0.900"} {
		if !strings.Contains(got, want) {
			t.Errorf("falta %q en %s", want, got)
		}
	}
}

func TestSpeakWithStyle(t *testing.T) {
	dir, logFile := fakeBins(t)
	cfg := Config{PiperVoice: filepath.Join(dir, "voz.onnx"), Style: Style{Speed: 2}}
	os.WriteFile(cfg.PiperVoice, []byte("x"), 0o644)
	if err := Speak(context.Background(), cfg, "hola"); err != nil {
		t.Fatal(err)
	}
	log, _ := os.ReadFile(logFile)
	if !strings.Contains(string(log), "--length_scale 0.500") {
		t.Fatalf("no pasó la velocidad:\n%s", log)
	}
}

func TestInstalled(t *testing.T) {
	home := t.TempDir()
	d := Dir(home)
	os.MkdirAll(d, 0o755)
	for _, f := range []string{"mi-voz.onnx", "mi-voz.onnx.json", "es_MX-ald-medium.onnx", "es_MX-ald-medium.onnx.json", "a-medias.onnx", "ggml-small.bin"} {
		os.WriteFile(filepath.Join(d, f), []byte("x"), 0o644)
	}
	if got := Installed(home); !slices.Equal(got, []string{"es_MX-ald-medium", "mi-voz"}) {
		t.Fatalf("instaladas: %v (sin su .json no cuenta)", got)
	}
}

func TestPhrases(t *testing.T) {
	p := Phrases()
	if len(p) < 100 {
		t.Fatalf("hacen falta más de cien frases, hay %d", len(p))
	}
	seen := map[string]bool{}
	for _, f := range p {
		if seen[f] {
			t.Errorf("repetida: %s", f)
		}
		seen[f] = true
		// El separador de metadata.csv no puede aparecer en el texto.
		if strings.Contains(f, "|") || len(f) > 120 {
			t.Errorf("frase no apta: %s", f)
		}
	}
	if MinClips > len(p) {
		t.Fatal("el mínimo no puede ser más que las frases")
	}
}

// fakeTake arma una toma con voz (o muda).
func fakeTake(seconds float64, amp int16) []byte {
	n := int(seconds * TrainRate)
	b := make([]byte, n*2)
	for i := 0; i < n; i++ {
		v := amp
		if i%2 == 1 {
			v = -amp
		}
		b[2*i], b[2*i+1] = byte(uint16(v)), byte(uint16(v)>>8)
	}
	return b
}

func TestCheckTake(t *testing.T) {
	if w := checkTake(fakeTake(0.2, 8000)); !strings.Contains(w, "corta") {
		t.Errorf("corta: %q", w)
	}
	if w := checkTake(fakeTake(2, 100)); !strings.Contains(w, "no se escucha") {
		t.Errorf("muda: %q", w)
	}
	if w := checkTake(fakeTake(2, 32767)); !strings.Contains(w, "Satura") {
		t.Errorf("saturada: %q", w)
	}
	if w := checkTake(fakeTake(2, 8000)); w != "" {
		t.Errorf("buena: %q", w)
	}
}

func TestRecorderResumesAndSaves(t *testing.T) {
	ds := Dataset{Dir: t.TempDir()}
	phrases := []string{"Primera frase.", "Segunda frase.", "Tercera frase."}
	// La primera ya estaba grabada de antes.
	if err := ds.Save(0, phrases[0], fakeTake(1, 8000)); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	takes := 0
	r := &Recorder{
		Dataset: ds, Phrases: phrases, Out: &out,
		// Segunda: grabar, cortar, repetir, grabar, cortar, guardar.
		// Tercera: saltear. Al final, EOF.
		In: strings.NewReader("\n\nr\n\n\ns\n"),
		Record: func(_ context.Context, stop <-chan struct{}) ([]byte, error) {
			<-stop
			takes++
			return fakeTake(1, 8000), nil
		},
		Play: func(context.Context, []byte) error { return nil },
	}
	if err := r.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if takes != 2 {
		t.Fatalf("tomas: %d", takes)
	}
	got, _ := os.ReadFile(ds.Metadata())
	if string(got) != "0001.wav|Primera frase.\n0002.wav|Segunda frase.\n" {
		t.Fatalf("metadata.csv:\n%s", got)
	}
	n, dur, err := ds.Check()
	if err != nil || n != 2 || dur.Round(time.Second) != 2*time.Second {
		t.Fatalf("check: %d %v %v", n, dur, err)
	}
	if strings.Contains(out.String(), "Primera frase.") {
		t.Fatal("no tiene que volver a mostrar la que ya estaba")
	}
	// Volver a grabar una frase no la duplica en metadata.csv.
	ds.Save(1, phrases[1], fakeTake(1, 8000))
	if got2, _ := os.ReadFile(ds.Metadata()); string(got2) != string(got) {
		t.Fatalf("duplicada:\n%s", got2)
	}
}

func TestDatasetCheckMissingAudio(t *testing.T) {
	ds := Dataset{Dir: t.TempDir()}
	os.WriteFile(ds.Metadata(), []byte("0001.wav|Hola.\n"), 0o644)
	if _, _, err := ds.Check(); err == nil {
		t.Fatal("tiene que avisar que falta el audio")
	}
}

func TestKokoroArgs(t *testing.T) {
	cfg := Config{KokoroVoice: "ef_dora", Style: Style{Speed: 1.15}}
	args := kokoroArgs("/home/ana", cfg, "/tmp/x.wav")
	want := []string{"-I", "-c", kokoroScript, "/home/ana/.local/share/cactus/voice/kokoro/kokoro-v1.0.onnx",
		"/home/ana/.local/share/cactus/voice/kokoro/voices-v1.0.bin", "ef_dora", "1.150", "/tmp/x.wav"}
	if !slices.Equal(args, want) {
		t.Fatalf("argumentos: %q", args[2:])
	}
	for in, want := range map[float64]string{0: "1.000", 0.2: "0.500", 1: "1.000", 3: "2.000"} {
		if got := kokoroSpeed(in); got != want {
			t.Errorf("velocidad %g: %s, quiero %s", in, got, want)
		}
	}
	if !strings.Contains(kokoroScript, `lang="es"`) || !strings.Contains(kokoroScript, "sys.stdin.read()") {
		t.Fatal("el script tiene que leer el texto de stdin y hablar en español")
	}
}

func TestKokoroSetupInstall(t *testing.T) {
	home := t.TempDir()
	old := kokoroFiles
	defer func() { kokoroFiles = old }()
	kokoroFiles = []struct{ Name, SHA256 string }{
		{"kokoro-v1.0.onnx", "2d711642b726b04401627ca9fbac32f5c8530fb1903cc4db02258717921a4881"}, // "x"
		{"voices-v1.0.bin", "2d711642b726b04401627ca9fbac32f5c8530fb1903cc4db02258717921a4881"},
	}
	var cmds, urls []string
	k := KokoroSetup{Home: home, Out: io.Discard,
		Exec: func(_ context.Context, _ string, name string, args ...string) error {
			cmds = append(cmds, name+" "+strings.Join(args, " "))
			if len(args) > 0 && args[0] == "venv" {
				os.MkdirAll(filepath.Dir(kokoroPythonBin(home)), 0o755)
				return os.WriteFile(kokoroPythonBin(home), nil, 0o755)
			}
			return nil
		},
		Download: func(_ context.Context, url, dst string) error {
			urls = append(urls, url)
			return os.WriteFile(dst, []byte("x"), 0o644)
		},
	}
	if KokoroReady(home) {
		t.Fatal("no está instalado todavía")
	}
	if err := k.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(cmds) != 2 || !strings.Contains(cmds[1], "kokoro-onnx=="+KokoroOnnxVersion) || len(urls) != 2 ||
		!strings.HasPrefix(urls[0], kokoroRelease) || !KokoroReady(home) {
		t.Fatalf("comandos %q, descargas %q", cmds, urls)
	}
	cmds, urls = nil, nil
	if err := k.Install(context.Background()); err != nil || len(cmds)+len(urls) != 0 {
		t.Fatalf("instalado no hace nada: %v %q %q", err, cmds, urls)
	}

	// Una descarga que no coincide con la suma no queda.
	os.Remove(kokoroMark(home))
	os.WriteFile(kokoroModel(home), []byte("roto"), 0o644)
	k.Download = func(_ context.Context, _, dst string) error { return os.WriteFile(dst, []byte("otro"), 0o644) }
	if err := k.Install(context.Background()); err == nil || KokoroReady(home) {
		t.Fatal("un modelo con otra suma tiene que fallar")
	}
	if _, err := os.Stat(kokoroModel(home)); err == nil {
		t.Fatal("el modelo roto tiene que borrarse")
	}
}

func TestSpeakKokoroNotInstalled(t *testing.T) {
	cfg := Config{Home: t.TempDir(), KokoroVoice: "ef_dora", Voice: "kokoro-dora"}
	err := speakKokoro(context.Background(), cfg, "hola", filepath.Join(cfg.Home, "x.wav"))
	if err == nil || !strings.Contains(err.Error(), "cactus tuna voice set kokoro-dora") {
		t.Fatalf("sin Kokoro tiene que decir cómo instalarlo: %v", err)
	}
	// Sin Kokoro ni la voz de Piper por defecto, Speak devuelve el error.
	if err := Speak(context.Background(), cfg, "hola"); err == nil || !strings.Contains(err.Error(), "Kokoro") {
		t.Fatalf("Speak: %v", err)
	}
}
