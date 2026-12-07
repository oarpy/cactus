package tuna

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func writeDesktop(t *testing.T, dir, id, body string) {
	t.Helper()
	os.MkdirAll(dir, 0o755)
	if err := os.WriteFile(filepath.Join(dir, id+".desktop"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func testApps(t *testing.T) []App {
	user, sys := t.TempDir(), t.TempDir()
	writeDesktop(t, sys, "android-studio", "[Desktop Entry]\nType=Application\nName=Android Studio\nExec=/opt/android-studio/bin/studio %f\n")
	writeDesktop(t, user, "android-studio", "[Desktop Entry]\nType=Application\nName=Android Studio\nExec=env _JAVA_OPTIONS=-Dawt.toolkit.name=WLToolkit /opt/android-studio/bin/studio %f\n")
	writeDesktop(t, sys, "firefox", "[Desktop Entry]\nType=Application\nName=Firefox\nGenericName=Navegador web\nKeywords=web;browser;internet;\nExec=firefox %u\n")
	writeDesktop(t, sys, "org.gnome.Nautilus", "[Desktop Entry]\nType=Application\nName=Archivos\nKeywords=folder;files;\nExec=nautilus --new-window %U\n")
	writeDesktop(t, sys, "oculta", "[Desktop Entry]\nType=Application\nName=Oculta\nNoDisplay=true\nExec=oculta\n")
	writeDesktop(t, sys, "htop", "[Desktop Entry]\nType=Application\nName=htop\nTerminal=true\nExec=htop\n")
	writeDesktop(t, sys, "gimp", "[Desktop Entry]\nType=Application\nName=GIMP\nExec=gimp %U\n[Desktop Action new]\nName=Nueva ventana\nExec=gimp --new\n")
	return LoadApps([]string{user, sys})
}

func TestLoadApps(t *testing.T) {
	apps := testApps(t)
	byID := map[string]App{}
	for _, a := range apps {
		byID[a.ID] = a
	}
	if _, ok := byID["oculta"]; ok {
		t.Error("NoDisplay no debería aparecer")
	}
	if got := byID["android-studio"].Exec; got[0] != "env" {
		t.Errorf("el .desktop del usuario tiene que ganar: %v", got)
	}
	if got := byID["gimp"].Exec; !slices.Equal(got, []string{"gimp"}) {
		t.Errorf("Exec de gimp: %v (no tiene que leer las acciones)", got)
	}
}

func TestExecArgs(t *testing.T) {
	got := execArgs(`sh -c "echo hola %%; ls" %F --flag=%u`)
	want := []string{"sh", "-c", "echo hola %; ls", "--flag=%u"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q", got)
	}
}

func TestFindApps(t *testing.T) {
	apps := testApps(t)
	for q, want := range map[string]string{
		"android studio": "Android Studio",
		"Android-Studio": "Android Studio",
		"firefox":        "Firefox",
		"navegador":      "Firefox",
		"files":          "Archivos",
		"nautilus":       "Archivos",
	} {
		got := FindApps(apps, q)
		if len(got) == 0 || got[0].Name != want {
			t.Errorf("%q → %v", q, got)
		}
	}
	if len(FindApps(apps, "photoshop")) != 0 {
		t.Error("no debería encontrar photoshop")
	}
}

type fakeSys struct {
	apps    []App
	spawned [][]string
	shells  []string
	root    []bool
	media   []string
}

func (f *fakeSys) env() Env {
	return Env{
		Apps:  func() []App { return f.apps },
		Spawn: func(a []string) error { f.spawned = append(f.spawned, a); return nil },
		Shell: func(_ context.Context, c string, r bool) (string, int, error) {
			f.shells = append(f.shells, c)
			f.root = append(f.root, r)
			return "ok", 0, nil
		},
		Info: func(_ context.Context, kind string) (string, error) { return "dato " + kind, nil },
		Media: func(_ context.Context, args []string) error {
			f.media = append(f.media, strings.Join(args, " "))
			return nil
		},
	}
}

func runTool(t *testing.T, tools []Tool, name, input string) (string, error) {
	t.Helper()
	for _, tl := range tools {
		if tl.Name == name {
			return tl.Run(context.Background(), json.RawMessage(input))
		}
	}
	t.Fatalf("no existe %s", name)
	return "", nil
}

func TestOpenAppTool(t *testing.T) {
	f := &fakeSys{apps: testApps(t)}
	tools := Tools(f.env())
	out, err := runTool(t, tools, "open_app", `{"name":"android studio"}`)
	if err != nil || !strings.Contains(out, "Android Studio") {
		t.Fatalf("%q %v", out, err)
	}
	if len(f.spawned) != 1 || f.spawned[0][0] != "env" {
		t.Fatalf("spawn: %v", f.spawned)
	}
	if _, err := runTool(t, tools, "open_app", `{"name":"htop"}`); err == nil {
		t.Fatal("las apps de terminal no se abren con open_app")
	}
	if _, err := runTool(t, tools, "open_app", `{"name":"photoshop"}`); err == nil {
		t.Fatal("una app que no existe es un error")
	}
}

func TestRunCommandTool(t *testing.T) {
	f := &fakeSys{}
	tools := Tools(f.env())
	if _, err := runTool(t, tools, "run_command", `{"command":"sudo pacman -S foo"}`); err == nil {
		t.Fatal("sudo tiene que rechazarse")
	}
	out, err := runTool(t, tools, "run_command", `{"command":"pacman -S foo","as_root":true}`)
	if err != nil || !strings.Contains(out, "código de salida: 0") {
		t.Fatalf("%q %v", out, err)
	}
	if !f.root[0] {
		t.Fatal("as_root no llegó")
	}
}

func TestSystemShell(t *testing.T) {
	env := SystemEnv(t.TempDir())
	out, code, err := env.Shell(context.Background(), "echo hola; exit 3", false)
	if err != nil || code != 3 || strings.TrimSpace(out) != "hola" {
		t.Fatalf("%q %d %v", out, code, err)
	}
}

func testAgent(t *testing.T, f *fakeSys) *Agent {
	return &Agent{System: SystemPrompt(Context{Terminal: "ghostty"}), Tools: Tools(f.env()), LogPath: filepath.Join(t.TempDir(), "tuna.log")}
}

// Ollama: el modelo pide abrir una app y después responde.
func TestOllamaLoop(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model     string          `json:"model"`
			Messages  []ollamaMessage `json:"messages"`
			Tools     []any           `json:"tools"`
			KeepAlive json.RawMessage `json:"keep_alive"`
			Think     *bool           `json:"think"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		calls++
		// El modelo queda en la GPU (-1 como número: Ollama no acepta "-1")
		// y no "piensa" antes de responder.
		if string(req.KeepAlive) != "-1" || req.Think == nil || *req.Think {
			t.Errorf("keep_alive %s, think %v", req.KeepAlive, req.Think)
		}
		if calls == 1 {
			if req.Messages[0].Role != "system" || len(req.Tools) != 4 {
				t.Errorf("primer pedido: %+v", req)
			}
			io.WriteString(w, `{"message":{"role":"assistant","content":"","tool_calls":[{"function":{"name":"open_app","arguments":{"name":"android studio"}}}]}}`)
			return
		}
		last := req.Messages[len(req.Messages)-1]
		if last.Role != "tool" || !strings.Contains(last.Content, "Abrí Android Studio") {
			t.Errorf("resultado de la herramienta: %+v", last)
		}
		io.WriteString(w, `{"message":{"role":"assistant","content":"<think>listo</think>\nDale, ahí te lo abrí."}}`)
	}))
	defer srv.Close()

	f := &fakeSys{apps: testApps(t)}
	a := testAgent(t, f)
	s := NewOllamaSession(a, LoadConfig(filepath.Join(t.TempDir(), "no")).withOllama(srv.URL))
	reply, err := s.Send(context.Background(), "Che, abrime Android Studio")
	if err != nil || reply != "Dale, ahí te lo abrí." {
		t.Fatalf("%q %v", reply, err)
	}
	if len(f.spawned) != 1 {
		t.Fatal("no abrió la app")
	}
	log, _ := os.ReadFile(a.LogPath)
	if !strings.Contains(string(log), `"tool":"open_app"`) {
		t.Fatalf("registro: %s", log)
	}
}

func TestConfig(t *testing.T) {
	p := filepath.Join(t.TempDir(), "tuna.toml")
	os.WriteFile(p, []byte(DefaultConfigFile("claude-code")), 0o644)
	c := LoadConfig(p)
	if c.Provider != "claude-code" || c.ClaudeModel != "" || c.OllamaModel != DefaultOllamaModel {
		t.Fatalf("%+v", c)
	}
	if c.OllamaKeepAlive != "-1" || c.OllamaThink || !c.OllamaPreload {
		t.Fatalf("opciones de Ollama del archivo nuevo: %+v", c)
	}
	d := LoadConfig(filepath.Join(t.TempDir(), "no"))
	if d.Provider != "auto" || d.OllamaKeepAlive != "-1" || d.OllamaThink || !d.OllamaPreload {
		t.Fatalf("por defecto: %+v", d)
	}
	os.WriteFile(p, []byte("ollama_keep_alive = \"30m\"\nollama_think = true\nollama_preload = false\n"), 0o644)
	c = LoadConfig(p)
	if c.OllamaKeepAlive != "30m" || !c.OllamaThink || c.OllamaPreload {
		t.Fatalf("%+v", c)
	}
}

func (c Config) withOllama(url string) Config {
	c.OllamaURL = url
	return c
}

func TestKeepAliveValue(t *testing.T) {
	for in, want := range map[string]string{"": "-1", "-1": "-1", "0": "0", "3600": "3600", "30m": `"30m"`, "2h": `"2h"`} {
		b, _ := json.Marshal(keepAliveValue(in))
		if string(b) != want {
			t.Errorf("%q → %s, se esperaba %s", in, b, want)
		}
	}
}

// WarmOllama espera a que Ollama arranque y le pide cargar el modelo.
func TestWarmOllama(t *testing.T) {
	var got map[string]any
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/generate" {
			t.Errorf("ruta %s", r.URL.Path)
		}
		json.NewDecoder(r.Body).Decode(&got)
		io.WriteString(w, `{"done":true}`)
	}))
	// Ollama todavía no escucha: el primer intento falla y se reintenta.
	addr := srv.Listener.Addr().String()
	srv.Listener.Close()
	cfg := LoadConfig(filepath.Join(t.TempDir(), "no")).withOllama("http://" + addr)
	go func() {
		time.Sleep(500 * time.Millisecond)
		l, err := net.Listen("tcp", addr)
		if err != nil {
			t.Error(err)
			return
		}
		srv.Listener = l
		srv.Start()
	}()
	defer func() {
		if srv.Listener != nil {
			srv.Close()
		}
	}()
	if err := WarmOllama(context.Background(), cfg, 10*time.Second); err != nil {
		t.Fatal(err)
	}
	if got["model"] != DefaultOllamaModel || got["keep_alive"] != float64(-1) || len(got) != 2 {
		t.Fatalf("pedido: %v", got)
	}

	// Sin Ollama, se rinde al pasar el tiempo de espera.
	cfg.OllamaURL = "http://127.0.0.1:1"
	if err := WarmOllama(context.Background(), cfg, 0); err == nil {
		t.Fatal("sin Ollama tiene que fallar")
	}
}

func TestSystemPromptRules(t *testing.T) {
	p := SystemPrompt(Context{Distro: "CachyOS"})
	for _, want := range []string{"Tuna", "Wayland", "Nunca uses sudo", "as_root", "CachyOS"} {
		if !strings.Contains(p, want) {
			t.Errorf("falta %q", want)
		}
	}
}

func TestShellArgsSnapshots(t *testing.T) {
	if got := shellArgs("ls", false); strings.Join(got, " ") != "bash -c ls" {
		t.Fatalf("sin root: %q", got)
	}
	got := shellArgs("systemctl enable --now bluetooth", true)
	if got[0] != "pkexec" || got[1] != "bash" || got[4] != "cactus-snapshot" || got[5] != "systemctl enable --now bluetooth" || !strings.HasPrefix(got[6], "Tuna: ") {
		t.Fatalf("con root va entre snapshots: %q", got)
	}
	if got := shellArgs("pacman -S --needed foo", true); strings.Join(got, " ") != "pkexec bash -c pacman -S --needed foo" {
		t.Fatalf("pacman ya tiene snap-pac: %q", got)
	}
}

func TestVoiceConfig(t *testing.T) {
	p := filepath.Join(t.TempDir(), "tuna.toml")
	os.WriteFile(p, []byte(DefaultConfigFile("auto")), 0o644)
	c := LoadConfig(p)
	if c.Voice != "" || c.VoiceSpeed != 1 || c.VoiceNoiseScale != 0 {
		t.Fatalf("por defecto: %+v", c)
	}
	vc := c.VoiceConfig("/home/ana")
	if vc.PiperVoice != "/home/ana/.local/share/cactus/voice/es_AR-daniela-high.onnx" || vc.Style.Speaker != "" {
		t.Fatalf("voz por defecto: %+v", vc)
	}

	for k, v := range map[string]string{"voice": "es_ES-sharvard-medium", "voice_speed": "1.15", "voice_noise_w": "0.9"} {
		if err := SetConfigValue(p, k, v); err != nil {
			t.Fatal(err)
		}
	}
	text, _ := os.ReadFile(p)
	if !strings.Contains(string(text), `voice = "es_ES-sharvard-medium"`) || !strings.Contains(string(text), "voice_speed = 1.15\n") ||
		strings.Count(string(text), "voice_speed =") != 1 || !strings.Contains(string(text), "# Velocidad") {
		t.Fatalf("tuna.toml:\n%s", text)
	}
	c = LoadConfig(p)
	vc = c.VoiceConfig("/home/ana")
	// Sharvard tiene dos locutores: sin elegir, va el hombre (0).
	if c.VoiceSpeed != 1.15 || c.VoiceNoiseW != 0.9 || vc.Style.Speaker != "0" || !strings.HasSuffix(vc.PiperVoice, "/es_ES-sharvard-medium.onnx") {
		t.Fatalf("%+v %+v", c, vc)
	}
	SetConfigValue(p, "voice_speaker", "1")
	if LoadConfig(p).VoiceConfig("/h").Style.Speaker != "1" {
		t.Fatal("el locutor elegido gana")
	}
	SetConfigValue(p, "voice", "kokoro-alex")
	if vc := LoadConfig(p).VoiceConfig("/h"); vc.KokoroVoice != "em_alex" || vc.Voice != "kokoro-alex" || vc.Home != "/h" || vc.Style.Speed != 1.15 {
		t.Fatalf("voz de Kokoro: %+v", vc)
	}
	SetConfigValue(p, "voice", "es_ES-sharvard-medium")
	if c.Provider != "auto" || c.OllamaModel != DefaultOllamaModel {
		t.Fatalf("no tiene que tocar lo demás: %+v", c)
	}
}

// Un tuna.toml de antes (sin la sección de voz) la recibe explicada.
func TestSetConfigValueOldFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "tuna.toml")
	os.WriteFile(p, []byte("# mío\nprovider = \"ollama\"\n"), 0o644)
	if err := SetConfigValue(p, "voice", "mi-voz"); err != nil {
		t.Fatal(err)
	}
	text, _ := os.ReadFile(p)
	if !strings.HasPrefix(string(text), "# mío\nprovider = \"ollama\"\n") || strings.Count(string(text), "\nvoice = ") != 1 || !strings.Contains(string(text), `voice = "mi-voz"`) {
		t.Fatalf("tuna.toml:\n%s", text)
	}
	if c := LoadConfig(p); c.Provider != "ollama" || c.Voice != "mi-voz" || c.VoiceSpeed != 1 {
		t.Fatalf("%+v", c)
	}
}
