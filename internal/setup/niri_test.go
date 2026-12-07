package setup

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oarpy/cactus/internal/plan"
	"github.com/oarpy/cactus/internal/theme"
	"github.com/oarpy/cactus/internal/tuna"
	kdl "github.com/sblinch/kdl-go"
)

func niriFor(t *testing.T, sel plan.Selection) string {
	t.Helper()
	e, _ := testEnv(t, sel)
	cfg, err := NiriConfig(e)
	if err != nil {
		t.Fatal(err)
	}
	// Sintaxis KDL válida (Niri usa KDL 1.0).
	if _, err := kdl.Parse(strings.NewReader(cfg)); err != nil {
		t.Fatalf("KDL inválido: %v\n%s", err, cfg)
	}
	return cfg
}

func TestNiriDefaults(t *testing.T) {
	sel := plan.Defaults()
	sel["keyboard"] = []string{"latam"}
	cfg := niriFor(t, sel)
	for _, want := range []string{
		`layout "latam"`,
		`Mod+Return hotkey-overlay-title="Abrir la terminal con tmux" { spawn "ghostty" "-e" "tmux" "new-session" "-A" "-s" "main"; }`,
		`Mod+B hotkey-overlay-title="Abrir el navegador" { spawn "zen-browser"; }`,
		`Mod+F hotkey-overlay-title="Abrir archivos" { spawn "ski"; }`,
		`Mod+Space hotkey-overlay-title="Launcher" { spawn "qs" "-c" "cactus" "ipc" "call" "launcher" "toggle"; }`,
		`Mod+Escape hotkey-overlay-title="Menú de energía" { spawn "/usr/bin/cactus" "power-menu"; }`,
		`Mod+Shift+S hotkey-overlay-title="Capturar la pantalla" { spawn "/usr/bin/cactus" "capture"; }`,
		`Mod+Shift+R hotkey-overlay-title="Grabar la pantalla o detener la grabación" { spawn "/usr/bin/cactus" "capture" "record"; }`,
		`Print hotkey-overlay-title="Capturar la pantalla" { spawn "/usr/bin/cactus" "capture"; }`,
		`Shift+Print hotkey-overlay-title="Copiar la pantalla entera" { spawn "/usr/bin/cactus" "capture" "screen"; }`,
		`Alt+Print hotkey-overlay-title="Capturar la ventana enfocada" { spawn "/usr/bin/cactus" "capture" "window"; }`,
		`Mod+L hotkey-overlay-title="Bloquear la pantalla" { spawn "/usr/bin/cactus" "lock"; }`,
		`Mod+W hotkey-overlay-title="Elegir fondo de pantalla" { spawn "/usr/bin/cactus" "wallpaper" "pick"; }`,
		`spawn-at-startup "/usr/bin/cactus" "wallpaper" "restore"`,
		`Mod+M { maximize-column; }`,
		`Mod+N hotkey-overlay-title="Notificaciones" { spawn "qs" "-c" "cactus" "ipc" "call" "notifications" "toggle"; }`,
		`Mod+T hotkey-overlay-title="Escribirle a Tuna" { spawn "ghostty" "--class=dev.cactus.tuna" "-e" "/usr/bin/cactus" "tuna"; }`,
		`Mod+Shift+T hotkey-overlay-title="Hablarle a Tuna" { spawn "/usr/bin/cactus" "tuna" "voice"; }`,
		`Ctrl+Space repeat=false hotkey-overlay-title="Hablarle a Tuna" { spawn "/usr/bin/cactus" "tuna" "voice"; }`,
		`match app-id=r#"^dev\.cactus\.(tuna|tool)$"#`,
		`open-floating true`,
		`geometry-corner-radius 16`,
		`active-color "#9DD59A"`,
		"always-center-single-column",
		`spawn-at-startup "/usr/bin/cactus" "setup" "--pending"`,
		"Mod+WheelScrollDown       cooldown-ms=150 { focus-workspace-down; }",
		"Mod+WheelScrollUp         cooldown-ms=150 { focus-workspace-up; }",
		"Mod+WheelScrollRight      cooldown-ms=150 { focus-column-right; }",
		"Mod+WheelScrollLeft       cooldown-ms=150 { focus-column-left; }",
		"match app-id=r#\"^(com\\.mitchellh\\.ghostty|foot|footclient|kitty|Alacritty)$\"#\n    open-floating true\n    default-column-width { proportion 0.3; }\n    default-window-height { proportion 0.33; }",
		`Mod+D hotkey-overlay-title="Mostrar u ocultar el dock" { spawn "qs" "-c" "cactus" "ipc" "call" "dock" "toggle"; }`,
	} {
		if !strings.Contains(cfg, want) {
			t.Errorf("falta %q", want)
		}
	}
	if strings.Contains(cfg, "variant") {
		t.Error("latam no lleva variante")
	}
	if strings.Contains(cfg, "polkit-kde") {
		t.Error("el agente de polkit es el de cactushell: polkit-kde-agent no tiene que arrancar")
	}
	if n := strings.Count(cfg, "Mod+L "); n != 1 {
		t.Errorf("Mod+L tiene que estar una sola vez (bloqueo), está %d", n)
	}
	if n := strings.Count(cfg, "Mod+F "); n != 1 {
		t.Errorf("Mod+F tiene que estar una sola vez (archivos), está %d", n)
	}
}

func TestNiriPixelVariantAndYazi(t *testing.T) {
	cfg := niriFor(t, plan.Selection{
		"style": {"pixel-art"}, "keyboard": {"us-intl"}, "terminal": {"ghostty"}, "files": {"yazi"},
	})
	for _, want := range []string{`variant "intl"`, `geometry-corner-radius 0`, `active-color "#A6E36F"`, `spawn "ghostty" "-e" "yazi"`} {
		if !strings.Contains(cfg, want) {
			t.Errorf("falta %q", want)
		}
	}
	if strings.Contains(cfg, "Mod+B") {
		t.Error("sin navegador elegido no debería haber atajo")
	}
}

func TestNiriFootYazi(t *testing.T) {
	cfg := niriFor(t, plan.Selection{"terminal": {"foot"}, "files": {"yazi"}})
	if !strings.Contains(cfg, `spawn "foot" "--app-id=dev.cactus.tuna" "/usr/bin/cactus" "tuna"`) {
		t.Fatal("foot usa --app-id y sin -e")
	}
	if !strings.Contains(cfg, `spawn "foot" "yazi"`) || !strings.Contains(cfg, `spawn "foot" "tmux" "new-session" "-A" "-s" "main"`) {
		t.Fatal("foot abre programas sin -e")
	}
}

func TestNiriIncludeKeepsUserConfig(t *testing.T) {
	e, _ := testEnv(t, plan.Defaults())
	main := filepath.Join(e.ConfigDir, "niri", "config.kdl")
	write(t, main, "binds {\n    Mod+T { spawn \"alacritty\"; }\n}\n")
	if _, err := niriStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	got := read(t, main)
	if !strings.HasPrefix(got, "binds {") || !strings.HasSuffix(got, niriInclude+"\n") {
		t.Fatalf("config.kdl:\n%s", got)
	}
}

func TestNiriCreatesConfig(t *testing.T) {
	e, _ := testEnv(t, plan.Defaults())
	if _, err := niriStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	got := read(t, filepath.Join(e.ConfigDir, "niri", "config.kdl"))
	if !strings.Contains(got, niriInclude) {
		t.Fatal("falta el include")
	}
	if _, err := os.Stat(filepath.Join(e.ConfigDir, "niri", "cactus-outputs.kdl")); err != nil {
		t.Error("cactus.kdl incluye cactus-outputs.kdl: tiene que existir")
	}
	if _, err := os.Stat(filepath.Join(e.ConfigDir, "niri", "cactus.kdl")); err != nil {
		t.Fatal(err)
	}
}

func TestRootScript(t *testing.T) {
	script, notes := RootScript(plan.Selection{"login": {"tuigreet"}}, "sddm")
	if !strings.Contains(script, "/etc/greetd/config.toml") || !strings.Contains(script, "systemctl enable --force greetd.service") {
		t.Fatalf("script:\n%s", script)
	}
	if !strings.Contains(script, "--cmd niri-session") {
		t.Fatal("tuigreet tiene que abrir Niri")
	}
	if len(notes) != 1 || !strings.Contains(notes[0], "sddm") {
		t.Fatalf("notas: %v", notes)
	}
	if s, _ := RootScript(plan.Selection{"login": {"none"}}, ""); strings.Contains(s, "greetd") {
		t.Fatal("sin pantalla de inicio no se toca greetd")
	}
	if _, n := RootScript(plan.Selection{"login": {"tuigreet"}}, "greetd"); len(n) != 0 {
		t.Fatal("si ya es greetd no hay que avisar")
	}
}

// Se asegura de que el chequeo de KDL de arriba detecte errores de verdad.
func TestKDLParserCatchesErrors(t *testing.T) {
	if _, err := kdl.Parse(strings.NewReader("binds {\n    Mod+T { spawn \"foot\"; }\n")); err == nil {
		t.Fatal("una llave sin cerrar debería fallar")
	}
}

func TestTmuxConfig(t *testing.T) {
	e, _ := testEnv(t, plan.Defaults())
	if _, err := tmuxStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	main := filepath.Join(e.ConfigDir, "tmux", "tmux.conf")
	cfg := read(t, filepath.Join(e.ConfigDir, "tmux", "cactus.conf"))
	for _, want := range []string{"set -g prefix C-b", "bind -n M-Enter split-window", "bind q source-file " + main, "Omarchy"} {
		if !strings.Contains(cfg, want) {
			t.Errorf("falta %q", want)
		}
	}
	colors := filepath.Join(e.ConfigDir, "tmux", "cactus-colors.conf")
	if !strings.Contains(cfg, "source-file "+colors) || !strings.Contains(read(t, colors), "bg=#9DD59A") {
		t.Error("los colores tienen que salir del tema (Cactus noche por defecto)")
	}
	if strings.Contains(cfg, "{{") || strings.Contains(cfg, "blue") || strings.Contains(cfg, "fg=green") {
		t.Error("quedó un marcador o el azul de Omarchy")
	}
	if !strings.Contains(read(t, main), "source-file "+filepath.Join(e.ConfigDir, "tmux", "cactus.conf")) {
		t.Fatal("tmux.conf no carga la config de cactus")
	}
}

func TestTmuxUsesLegacyConfig(t *testing.T) {
	e, _ := testEnv(t, plan.Defaults())
	legacy := filepath.Join(e.Home, ".tmux.conf")
	write(t, legacy, "set -g mouse off\n")
	if _, err := tmuxStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	got := read(t, legacy)
	if !strings.HasPrefix(got, "set -g mouse off\n") || !strings.Contains(got, "source-file") {
		t.Fatalf("~/.tmux.conf:\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(e.ConfigDir, "tmux", "tmux.conf")); err == nil {
		t.Fatal("con ~/.tmux.conf no hay que crear otro archivo, tmux no lo leería")
	}
}

func TestRootScriptOllama(t *testing.T) {
	s, _ := RootScript(plan.Selection{"tuna": {"both"}, "login": {"none"}}, "")
	if !strings.Contains(s, "systemctl enable --now ollama.service") {
		t.Fatalf("script:\n%s", s)
	}
	if s, _ := RootScript(plan.Selection{"tuna": {"claude"}, "login": {"none"}}, ""); strings.Contains(s, "ollama") {
		t.Fatal("sin modelo local no hace falta Ollama")
	}
	if s, _ := RootScript(plan.Selection{}, ""); !strings.Contains(s, "create-config /") {
		t.Fatal("la configuración de snapshots va siempre (se fija sola si la raíz es btrfs)")
	}
}

func TestTunaStepKeepsUserConfig(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"tuna": {"local"}})
	if _, err := tunaStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(e.ConfigDir, "cactus", "tuna.toml")
	if !strings.Contains(read(t, p), `provider = "ollama"`) {
		t.Fatal("local tiene que ser ollama")
	}
	if tunaProvider("claude") != "claude-code" || tunaProvider("both") != "auto" {
		t.Fatal("claude usa Claude Code; both es auto")
	}
	write(t, p, "provider = \"claude\"\n")
	tunaStep(context.Background(), e)
	if read(t, p) != "provider = \"claude\"\n" {
		t.Fatal("no hay que pisar tuna.toml")
	}
}

func TestTunaInstallsClaudeCode(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"tuna": {"both"}})
	installed := 0
	e.LookPath = func(string) (string, error) { return "", os.ErrNotExist }
	e.InstallClaudeCode = func(context.Context) error { installed++; return nil }
	acts, err := tunaStep(context.Background(), e)
	if err != nil || installed != 1 {
		t.Fatalf("installed=%d err=%v", installed, err)
	}
	if !strings.Contains(strings.Join(acts, " "), "iniciá sesión") {
		t.Fatalf("hay que avisar que falta el login: %v", acts)
	}
	// Con modelo local solamente no se instala.
	e2, _ := testEnv(t, plan.Selection{"tuna": {"local"}})
	e2.InstallClaudeCode = func(context.Context) error { t.Fatal("no hace falta Claude Code"); return nil }
	tunaStep(context.Background(), e2)
}

func TestVoiceStepDownloadsOnce(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"voice": {"on"}})
	var urls []string
	e.Download = func(_ context.Context, url, dst string) error {
		urls = append(urls, url)
		return os.WriteFile(dst, []byte("x"), 0o644)
	}
	os.MkdirAll(filepath.Join(e.Home, ".local", "share", "cactus", "voice"), 0o755)
	if _, err := voiceStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	if len(urls) != 3 || !strings.HasSuffix(urls[2], ".onnx.json") {
		t.Fatalf("descargas: %v", urls)
	}
	urls = nil
	voiceStep(context.Background(), e)
	if len(urls) != 0 {
		t.Fatal("la segunda vez no tiene que descargar nada")
	}
	off, _ := testEnv(t, plan.Selection{"voice": {"off"}})
	off.Download = func(context.Context, string, string) error { t.Fatal("con la voz apagada no se descarga"); return nil }
	voiceStep(context.Background(), off)
}

func TestWakeWordService(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"voice": {"wake"}})
	var calls []string
	e.SystemctlUser = func(_ context.Context, args ...string) error {
		calls = append(calls, strings.Join(args, " "))
		return nil
	}
	var urls []string
	e.Download = func(_ context.Context, url, dst string) error {
		urls = append(urls, url)
		os.MkdirAll(filepath.Dir(dst), 0o755)
		return os.WriteFile(dst, []byte("x"), 0o644)
	}
	if _, err := voiceStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	if len(urls) != 4 || !strings.HasSuffix(urls[3], "ggml-base.bin") {
		t.Fatalf("con la palabra de activación se baja también el modelo base: %v", urls)
	}
	unit := read(t, filepath.Join(e.ConfigDir, "systemd", "user", WakeUnitName))
	if !strings.Contains(unit, "ExecStart=/usr/bin/cactus tuna listen") || !strings.Contains(unit, "WantedBy=graphical-session.target") {
		t.Fatalf("unidad:\n%s", unit)
	}
	if strings.Join(calls, "|") != "daemon-reload|enable --now "+WakeUnitName {
		t.Fatalf("systemctl: %v", calls)
	}

	// Al cambiar a "solo atajo" se apaga.
	calls = nil
	e.Sel = plan.Selection{"voice": {"on"}}
	voiceStep(context.Background(), e)
	if strings.Join(calls, "|") != "disable --now "+WakeUnitName {
		t.Fatalf("systemctl: %v", calls)
	}
}

// Carga la configuración de tmux (con los colores) en un servidor aparte,
// si tmux está instalado.
func TestTmuxConfigLoads(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux no está instalado")
	}
	e, _ := testEnv(t, plan.Defaults())
	for _, pal := range []string{"cactus-noche", "cactus-dia"} {
		if _, err := writeTmuxColors(context.Background(), e, theme.Palettes[pal]); err != nil {
			t.Fatal(err)
		}
		if _, err := tmuxStep(context.Background(), e); err != nil {
			t.Fatal(err)
		}
		socket := filepath.Join(t.TempDir(), "tmux.sock")
		run := func(args ...string) (string, error) {
			out, err := exec.Command("tmux", append([]string{"-S", socket, "-f", "/dev/null"}, args...)...).CombinedOutput()
			return string(out), err
		}
		if out, err := run("new-session", "-d", "-s", "prueba"); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		out, err := run("source-file", filepath.Join(e.ConfigDir, "tmux", "cactus.conf"))
		run("kill-server")
		if err != nil || strings.TrimSpace(out) != "" {
			t.Fatalf("%s: tmux rechazó la configuración: %v\n%s", pal, err, out)
		}
	}
}

func TestNiriRemovesFirstStartLine(t *testing.T) {
	e, _ := testEnv(t, plan.Defaults())
	main := filepath.Join(e.ConfigDir, "niri", "config.kdl")
	write(t, main, "// Tu configuración de Niri. cactus-continue la completa.\nspawn-at-startup \"sh\" \"-c\" \"test -x $HOME/.local/bin/cactus || exec foot cactus-continue\"\nprefer-no-csd\n")
	if _, err := niriStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	got := read(t, main)
	if strings.Contains(got, "cactus-continue") || !strings.Contains(got, "prefer-no-csd") || !strings.Contains(got, niriInclude) {
		t.Fatalf("config.kdl:\n%s", got)
	}
}

// La voz que se baja es la de tuna.toml; una entrenada no se baja.
func TestVoiceStepUsesConfiguredVoice(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"voice": {"on"}})
	var urls []string
	e.Download = func(_ context.Context, url, dst string) error {
		urls = append(urls, url)
		os.MkdirAll(filepath.Dir(dst), 0o755)
		return os.WriteFile(dst, []byte("x"), 0o644)
	}
	conf := filepath.Join(e.ConfigDir, "cactus", "tuna.toml")
	if err := tuna.SetConfigValue(conf, "voice", "es_MX-ald-medium"); err != nil {
		t.Fatal(err)
	}
	if _, err := voiceStep(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	if len(urls) != 3 || !strings.HasSuffix(urls[1], "/es/es_MX/ald/medium/es_MX-ald-medium.onnx") {
		t.Fatalf("descargas: %v", urls)
	}

	urls = nil
	tuna.SetConfigValue(conf, "voice", "mi-voz")
	acts, _ := voiceStep(context.Background(), e)
	if len(urls) != 0 {
		t.Fatalf("una voz entrenada no se descarga: %v", urls)
	}
	if !strings.Contains(strings.Join(acts, "\n"), "cactus tuna voice set") {
		t.Fatalf("tiene que avisar que la voz no está: %v", acts)
	}

	// Kokoro no se baja como una voz de Piper: se instala al elegirla.
	urls = nil
	tuna.SetConfigValue(conf, "voice", "kokoro-dora")
	acts, _ = voiceStep(context.Background(), e)
	if len(urls) != 0 || !strings.Contains(strings.Join(acts, "\n"), "cactus tuna voice set kokoro-dora") {
		t.Fatalf("Kokoro sin instalar: descargas %v, avisos %v", urls, acts)
	}
}

// La pantalla de cactus: el script de root deja tuigreet de respaldo y
// GreeterScript corre cactus greeter install con el usuario y el teclado.
func TestRootScriptCactusGreeter(t *testing.T) {
	sel := plan.Selection{"login": {"cactus"}, "keyboard": {"latam"}}
	script, notes := RootScript(sel, "sddm")
	if !strings.Contains(script, "systemctl enable --force greetd.service") || !strings.Contains(script, "--cmd niri-session") {
		t.Fatalf("script:\n%s", script)
	}
	if len(notes) != 1 || !strings.Contains(notes[0], "la de cactus") {
		t.Fatalf("notas: %v", notes)
	}
	if got := GreeterScript(sel, "/home/ana/.local/bin/cactus", "ana"); got != `'/home/ana/.local/bin/cactus' greeter install --user 'ana' --keyboard 'latam'` {
		t.Fatalf("GreeterScript: %s", got)
	}
	if GreeterScript(plan.Selection{"login": {"tuigreet"}}, "/x/cactus", "ana") != "" {
		t.Fatal("con tuigreet no se instala la de cactus")
	}
	// En la instalación limpia no hay usuario ni binario: queda tuigreet y
	// cactus-continue la instala en el primer inicio.
	if GreeterScript(sel, "", "") != "" {
		t.Fatal("sin binario no hay nada que correr")
	}
}
