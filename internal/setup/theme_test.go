package setup

import (
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/oarpy/cactus/internal/catalog"
	"github.com/oarpy/cactus/internal/desktop"
	"github.com/oarpy/cactus/internal/plan"
	"github.com/oarpy/cactus/internal/theme"
)

func init() {
	// Fondos chicos: las pruebas no necesitan 4K.
	desktop.WallpaperSize = image.Pt(96, 54)
}

func TestThemeStepFlow(t *testing.T) {
	e, _ := testEnv(t, plan.Selection{"style": {"pixel-art"}, "terminal": {"kitty"}})
	var gs, cactus []string
	e.Gsettings = func(_ context.Context, args ...string) error {
		gs = append(gs, strings.Join(args, " "))
		return nil
	}
	e.Cactus = func(_ context.Context, args ...string) error {
		cactus = append(cactus, strings.Join(args, " "))
		return nil
	}
	var live []string
	e.LiveTerminals = func(p theme.Palette) int {
		live = append(live, p.Name)
		return 2
	}
	var reloads int
	e.Tmux = func(_ context.Context, args ...string) error {
		if strings.Join(args, " ") != "source-file "+tmuxColorsPath(e) {
			t.Errorf("tmux %v", args)
		}
		reloads++
		return nil
	}
	ctx := context.Background()

	// Primera vez: el estilo del instalador y su paleta, con un fondo propio.
	if _, err := themeStep(ctx, e); err != nil {
		t.Fatal(err)
	}
	s, ok := theme.LoadSettings(e.themePath())
	if !ok || s.Style != theme.PixelArt || s.Palette != "cactus-pixel" {
		t.Fatalf("%+v", s)
	}
	w := e.wallpapers()
	if !strings.HasSuffix(w.Current(), "cactus-desierto-cactus-pixel.png") {
		t.Fatalf("fondo: %q", w.Current())
	}
	if !strings.Contains(read(t, filepath.Join(e.ConfigDir, "kitty", "cactus.conf")), "confirm_os_window_close 0") {
		t.Fatal("kitty tiene que cerrar sin preguntar")
	}
	if !strings.Contains(read(t, filepath.Join(e.ConfigDir, "kitty", "cactus.conf")), "cursor_trail 250\ncursor_trail_decay 0.05 0.25\ncursor_trail_start_threshold 1") {
		t.Fatal("kitty tiene que animar la estela del cursor")
	}
	if !strings.Contains(read(t, filepath.Join(e.ConfigDir, "kitty", "cactus.conf")), "#1F1D36") {
		t.Fatal("colores de kitty")
	}
	if strings.Join(gs, ",") != "set org.gnome.desktop.interface color-scheme prefer-dark,set org.gnome.desktop.interface accent-color green" {
		t.Fatalf("gsettings: %v", gs)
	}
	if strings.Join(cactus, ",") != "rgb restore" {
		t.Fatalf("cactus: %v", cactus)
	}
	if strings.Join(live, ",") != "cactus-pixel" {
		t.Fatalf("terminales abiertas: %v", live)
	}
	if !strings.Contains(read(t, tmuxColorsPath(e)), "fg=#14121E,bg=#A6E36F") || reloads != 1 {
		t.Fatalf("tmux: %d recargas\n%s", reloads, read(t, tmuxColorsPath(e)))
	}

	// Cambio de paleta desde el panel: el fondo propio la sigue, y Niri
	// usa el acento nuevo.
	s.Palette = "cactus-dia"
	s.ApplyApps, s.ApplyRGB = true, false
	s.Save(e.themePath())
	gs, cactus = nil, nil
	if _, err := themeStep(ctx, e); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(w.Current(), "cactus-desierto-cactus-dia.png") {
		t.Fatalf("fondo: %q", w.Current())
	}
	if gs[0] != "set org.gnome.desktop.interface color-scheme prefer-light" || len(cactus) != 0 {
		t.Fatalf("gsettings %v, cactus %v", gs, cactus)
	}
	if !strings.Contains(read(t, tmuxColorsPath(e)), "Cactus día") || reloads != 2 {
		t.Fatalf("tmux con la paleta nueva: %d recargas", reloads)
	}
	// Sin cambios no recarga.
	themeStep(ctx, e)
	if reloads != 2 {
		t.Fatal("recargó sin cambios")
	}

	// Con "Terminal" desmarcado, tmux queda como estaba.
	s.ApplyTerminal = false
	s.Palette = "oasis"
	s.Save(e.themePath())
	before := len(live)
	themeStep(ctx, e)
	if !strings.Contains(read(t, tmuxColorsPath(e)), "Cactus día") || len(live) != before {
		t.Fatal("ni tmux ni las terminales abiertas tenían que cambiar")
	}
	s.ApplyTerminal = true
	s.Palette = "cactus-dia"
	s.Save(e.themePath())
	cfg, err := NiriConfig(e)
	if err != nil || !strings.Contains(cfg, `active-color "#3B6939"`) {
		t.Fatalf("Niri: %v", err)
	}

	// Del fondo: con una imagen propia anaranjada, la paleta sale de ella y
	// el fondo no cambia.
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for i := range img.Pix {
		img.Pix[i] = []uint8{210, 100, 40, 255}[i%4]
	}
	img.Set(0, 0, color.RGBA{0, 0, 0, 255})
	photo := filepath.Join(e.Home, "Pictures", "Wallpapers", "atardecer.png")
	os.MkdirAll(filepath.Dir(photo), 0o755)
	f, _ := os.Create(photo)
	png.Encode(f, img)
	f.Close()
	w.Choose(photo)
	s.Palette = theme.FromWallpaper
	s.Save(e.themePath())
	if _, err := themeStep(ctx, e); err != nil {
		t.Fatal(err)
	}
	_, pal := theme.Current(e.themePath())
	if pal.Name != theme.FromWallpaper || GnomeAccent(pal.Shell.Accent) != "orange" || w.Current() != photo {
		t.Fatalf("paleta %s %s, fondo %s", pal.Name, pal.Shell.Accent, w.Current())
	}
}

func TestGnomeAccent(t *testing.T) {
	for hex, want := range map[string]string{"#9DD59A": "green", "#8FD3E8": "teal", "#FFB1C8": "pink", "#F2C48D": "orange", "#808080": "slate", "#A6E36F": "green"} {
		if got := GnomeAccent(hex); got != want {
			t.Errorf("%s: %s, quería %s", hex, got, want)
		}
	}
}

// Todas las terminales usan la tipografía del diseño, que viene en la base.
func TestTerminalFont(t *testing.T) {
	if !slices.ContainsFunc(catalog.Base, func(p catalog.Package) bool { return p.Name == "ttf-jetbrains-mono-nerd" }) {
		t.Fatal("la tipografía de las terminales no está en la base")
	}
	e, _ := testEnv(t, plan.Selection{})
	files := map[string]string{"ghostty": "cactus.conf", "kitty": "cactus.conf", "foot": "cactus.ini", "alacritty": "cactus.toml"}
	for term, name := range files {
		if _, err := terminalColors(e, term, theme.Palettes["cactus-noche"]); err != nil {
			t.Fatal(term, err)
		}
		b, err := os.ReadFile(filepath.Join(e.ConfigDir, term, name))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), TerminalFont) {
			t.Errorf("%s no usa %s:\n%s", term, TerminalFont, b)
		}
		want := map[string][]string{
			"ghostty":   {"font-size = 10", "adjust-cell-height = 29%"},
			"kitty":     {"font_size 10", "modify_font cell_height 129%"},
			"foot":      {":size=10", "line-height=17"},
			"alacritty": {"size = 10.0", "y = 5"},
		}[term]
		for _, w := range want {
			if !strings.Contains(string(b), w) {
				t.Errorf("%s: falta %q (tamaño e interlineado del diseño):\n%s", term, w, b)
			}
		}
	}
}
