package setup

import (
	"context"
	"fmt"
	"math"
	"path/filepath"
	"strings"

	"github.com/oarpy/cactus/internal/desktop"
	"github.com/oarpy/cactus/internal/greeter"
	"github.com/oarpy/cactus/internal/i18n"
	"github.com/oarpy/cactus/internal/theme"
)

// themePath es ~/.config/cactus/theme.toml.
func (e Env) themePath() string { return filepath.Join(e.ConfigDir, "cactus", "theme.toml") }

// wallpapers arma el manejo de fondos con las carpetas del usuario.
func (e Env) wallpapers() desktop.Wallpapers {
	return desktop.Wallpapers{
		Dir:        filepath.Join(e.Home, "Pictures", "Wallpapers"),
		BuiltinDir: filepath.Join(e.DataDir, "cactus", "wallpapers"),
		State:      filepath.Join(e.ConfigDir, "cactus", "wallpaper"),
	}
}

// ResolvePalette devuelve la paleta del tema; la de "Del fondo" sale de los
// colores del fondo actual (si no hay fondo, la del estilo).
func ResolvePalette(e Env, s theme.Settings) theme.Palette {
	if s.Palette != theme.FromWallpaper {
		return theme.Resolve(e.themePath(), s)
	}
	if seed, err := theme.SeedFromImage(e.wallpapers().Current()); err == nil {
		return theme.FromColor(seed)
	}
	return theme.DefaultPalette(s.Style)
}

// themeStep aplica el tema de theme.toml (lo elige el panel de control;
// la primera vez sale del estilo del instalador): la paleta para la shell,
// el fondo propio, la terminal, las apps GTK y las luces.
func themeStep(ctx context.Context, e Env) ([]string, error) {
	var out []string
	path := e.themePath()
	s, ok := theme.LoadSettings(path)
	if !ok {
		if st := e.chosen("style"); len(st) > 0 {
			s.Style = theme.Style(st[0])
			s.Palette = theme.DefaultPalette(s.Style).Name
		}
		if err := s.Save(path); err != nil {
			return nil, err
		}
		out = append(out, i18n.Tf("Tema guardado en %s", e.rel(path)))
	}
	pal := ResolvePalette(e, s)
	if err := theme.SaveResolved(path, pal); err != nil {
		return out, err
	}
	out = append(out, i18n.Tf("Paleta %s", i18n.T(pal.Label)))

	// Fondo: la primera vez, uno propio de cactus; después, si el elegido
	// es propio, sigue a la paleta (salvo con "Del fondo", que sale de él).
	w := e.wallpapers()
	if w.Current() == "" {
		design := desktop.Designs[0]
		if s.Style == theme.PixelArt {
			design = desktop.Designs[1]
		}
		bg := w.BuiltinPath(design, pal)
		if err := desktop.Generate(design, pal.Shell, bg); err != nil {
			return out, err
		}
		if err := w.Choose(bg); err != nil {
			return out, err
		}
		out = append(out, i18n.Tf("Fondo de pantalla: %s", i18n.T(design.Label)))
	} else if s.Palette != theme.FromWallpaper {
		changed, err := w.FollowPalette(pal)
		if err != nil {
			return out, err
		}
		if changed {
			out = append(out, i18n.T("Fondo de pantalla con los colores de la paleta"))
		}
	}

	if term := e.chosen("terminal"); s.ApplyTerminal && len(term) > 0 {
		acts, err := terminalColors(e, term[0], pal)
		out = append(out, acts...)
		if err != nil {
			return out, err
		}
	}
	// tmux y las terminales abiertas van con la terminal: siguen el tema si
	// "Terminal" está marcado.
	if s.ApplyTerminal && e.LiveTerminals != nil {
		if n := e.LiveTerminals(pal); n > 0 {
			out = append(out, i18n.N(n, "Colores nuevos en %d terminal abierta", "Colores nuevos en %d terminales abiertas"))
		}
	}
	if s.ApplyTerminal {
		changed, err := writeTmuxColors(ctx, e, pal)
		if err != nil {
			return out, err
		}
		if changed {
			out = append(out, i18n.Tf("Colores de tmux en %s", e.rel(tmuxColorsPath(e))))
		}
	}
	if s.ApplyApps && e.Gsettings != nil {
		scheme := "prefer-dark"
		if pal.Light {
			scheme = "prefer-light"
		}
		// Las apps GTK (y los navegadores, a través del portal) siguen el
		// modo oscuro o claro y el color de acento.
		if err := e.Gsettings(ctx, "set", "org.gnome.desktop.interface", "color-scheme", scheme); err == nil {
			if pal.Light {
				out = append(out, i18n.T("Apps en modo claro"))
			} else {
				out = append(out, i18n.T("Apps en modo oscuro"))
			}
		}
		if err := e.Gsettings(ctx, "set", "org.gnome.desktop.interface", "accent-color", GnomeAccent(pal.Shell.Accent)); err == nil {
			out = append(out, i18n.Tf("Color de acento de las apps: %s", GnomeAccent(pal.Shell.Accent)))
		}
	}
	if s.ApplyRGB && e.Cactus != nil {
		// Solo cambia las luces si están en "Seguir el tema".
		if err := e.Cactus(ctx, "rgb", "restore"); err != nil {
			out = append(out, i18n.Tf("No se pudieron actualizar las luces: %v", err))
		}
	}
	return out, nil
}

// GnomeAccent elige el color de acento de GNOME más parecido.
func GnomeAccent(hex string) string {
	c, err := theme.ParseHex(hex)
	if err != nil {
		return "green"
	}
	h, sat, _ := c.HSL()
	if sat < 0.15 {
		return "slate"
	}
	accents := []struct {
		name string
		hue  float64
	}{{"red", 355}, {"orange", 28}, {"yellow", 48}, {"green", 125}, {"teal", 180}, {"blue", 213}, {"purple", 275}, {"pink", 330}}
	best, dist := "green", 361.0
	for _, a := range accents {
		d := math.Abs(h - a.hue)
		if d > 180 {
			d = 360 - d
		}
		if d < dist {
			best, dist = a.name, d
		}
	}
	return best
}

// ApplyTheme aplica el tema guardado: el paso de tema y Niri (bordes y
// colores de las ventanas). Lo usa `cactus theme set`.
func ApplyTheme(ctx context.Context, e Env) []Report {
	var out []Report
	for _, s := range []Step{{Name: i18n.M("Tema"), Run: themeStep}, {Name: "Niri", Run: niriStep}, {Name: i18n.M("Pantalla de inicio"), Run: greeterThemeStep}} {
		acts, err := s.Run(ctx, e)
		out = append(out, Report{Step: s.Name, Actions: acts, Err: err})
	}
	return out
}

// greeterThemeStep pasa el tema a la pantalla de inicio de cactus, si está
// marcado "Pantalla de inicio" (apply_greeter) y se puede sin contraseña.
func greeterThemeStep(_ context.Context, e Env) ([]string, error) {
	s, _ := theme.LoadSettings(e.themePath())
	if !s.ApplyGreeter {
		return nil, nil
	}
	state, err := greeter.SyncTheme(e.greeterRoot, filepath.Dir(e.themePath()))
	switch {
	case err != nil:
		return nil, err
	case state == greeter.ThemeNeedsAuth:
		return []string{i18n.T("La pantalla de inicio todavía no puede seguir al tema: autorizala una vez (cactus greeter update)")}, nil
	case state == greeter.ThemeNone:
		return nil, nil
	}
	return []string{i18n.T("La pantalla de inicio sigue al tema")}, nil
}

func hex(c string) string { return strings.TrimPrefix(c, "#") }

// TerminalFont es la tipografía de todas las terminales (el paquete
// ttf-jetbrains-mono-nerd de la base): JetBrains Mono, como en el diseño,
// con los íconos de Nerd Fonts.
const TerminalFont = "JetBrainsMono Nerd Font"

// Tamaño e interlineado de la terminal de Oasis vivo, el diseño de cactus:
// 13 px (10 puntos) con un interlineado de 1,7 veces el tamaño de la letra.
const (
	TerminalFontSize   = 10
	TerminalLineHeight = 1.7
	// JetBrains Mono ya trae 1,32 de interlineado (ascendente 1020 +
	// descendente 300 sobre 1000).
	fontLineHeight = 1.32
)

// extraLineHeight es lo que hay que sumarle al interlineado de la letra:
// en porcentaje (Ghostty, kitty) y en píxeles a 96 ppp (Alacritty).
func extraLineHeight() (percent, pixels int) {
	percent = int(math.Round((TerminalLineHeight/fontLineHeight - 1) * 100))
	pixels = int(math.Round(TerminalFontSize * 96.0 / 72.0 * (TerminalLineHeight - fontLineHeight)))
	return
}

// terminalColors escribe la tipografía y los colores en un archivo propio
// de cactus y lo incluye desde la configuración de la terminal.
func terminalColors(e Env, term string, p theme.Palette) ([]string, error) {
	dir := filepath.Join(e.ConfigDir, term)
	var (
		file, content, mainCfg, include string
		prepend                         bool
	)
	extraPct, extraPx := extraLineHeight()
	switch term {
	case "ghostty":
		file = filepath.Join(dir, "cactus.conf")
		var b strings.Builder
		fmt.Fprintf(&b, "font-family = %s\nfont-size = %d\nadjust-cell-height = %d%%\n", TerminalFont, TerminalFontSize, extraPct)
		fmt.Fprintf(&b, "background = %s\nforeground = %s\ncursor-color = %s\nselection-background = %s\n", p.Background, p.Foreground, p.Cursor, p.Selection)
		for i, c := range p.ANSI {
			fmt.Fprintf(&b, "palette = %d=%s\n", i, c)
		}
		content = b.String()
		mainCfg, include = filepath.Join(dir, "config"), "config-file = cactus.conf"
	case "kitty":
		file = filepath.Join(dir, "cactus.conf")
		var b strings.Builder
		// Cerrar la ventana sin preguntar (kitty avisa si hay algo corriendo).
		b.WriteString("confirm_os_window_close 0\n")
		// Estela animada del cursor (como smear-cursor de Neovim).
		b.WriteString("cursor_trail 250\ncursor_trail_decay 0.05 0.25\ncursor_trail_start_threshold 1\n")
		fmt.Fprintf(&b, "font_family %s\nfont_size %d\nmodify_font cell_height %d%%\n", TerminalFont, TerminalFontSize, 100+extraPct)
		fmt.Fprintf(&b, "background %s\nforeground %s\ncursor %s\nselection_background %s\n", p.Background, p.Foreground, p.Cursor, p.Selection)
		for i, c := range p.ANSI {
			fmt.Fprintf(&b, "color%d %s\n", i, c)
		}
		content = b.String()
		mainCfg, include = filepath.Join(dir, "kitty.conf"), "include cactus.conf"
	case "foot":
		file = filepath.Join(dir, "cactus.ini")
		var b strings.Builder
		// line-height va en puntos, como el tamaño.
		fmt.Fprintf(&b, "[main]\nfont=%s:size=%d\nline-height=%g\n\n", TerminalFont, TerminalFontSize, TerminalFontSize*TerminalLineHeight)
		fmt.Fprintf(&b, "[colors]\nbackground=%s\nforeground=%s\ncursor=%s %s\nselection-background=%s\n", hex(p.Background), hex(p.Foreground), hex(p.Background), hex(p.Cursor), hex(p.Selection))
		for i, c := range p.ANSI[:8] {
			fmt.Fprintf(&b, "regular%d=%s\n", i, hex(c))
		}
		for i, c := range p.ANSI[8:] {
			fmt.Fprintf(&b, "bright%d=%s\n", i, hex(c))
		}
		content = b.String()
		// include va en la sección principal: tiene que estar antes de
		// cualquier [sección], por eso se agrega al principio.
		mainCfg, include, prepend = filepath.Join(dir, "foot.ini"), "include="+file, true
	case "alacritty":
		file = filepath.Join(dir, "cactus.toml")
		names := []string{"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white"}
		var b strings.Builder
		fmt.Fprintf(&b, "[font]\nsize = %d.0\n\n[font.normal]\nfamily = %q\n\n[font.offset]\nx = 0\ny = %d\n\n", TerminalFontSize, TerminalFont, extraPx)
		fmt.Fprintf(&b, "[colors.primary]\nbackground = %q\nforeground = %q\n\n[colors.cursor]\ncursor = %q\n\n[colors.selection]\nbackground = %q\n\n[colors.normal]\n", p.Background, p.Foreground, p.Cursor, p.Selection)
		for i, n := range names {
			fmt.Fprintf(&b, "%s = %q\n", n, p.ANSI[i])
		}
		b.WriteString("\n[colors.bright]\n")
		for i, n := range names {
			fmt.Fprintf(&b, "%s = %q\n", n, p.ANSI[i+8])
		}
		content = b.String()
		mainCfg = filepath.Join(dir, "alacritty.toml")
	default:
		return []string{i18n.Tf("La terminal %s no tiene colores de cactus todavía", term)}, nil
	}

	changed, err := writeFile(file, content)
	if err != nil {
		return nil, err
	}
	out := done(changed, i18n.Tf("Tipografía y colores de %s en %s", term, e.rel(file)), i18n.Tf("La tipografía y los colores de %s ya estaban al día", term))

	if term == "alacritty" {
		// En TOML no se puede agregar una línea suelta sin romper el
		// archivo: solo se crea si no existe.
		created, err := createIfMissing(mainCfg, fmt.Sprintf("[general]\nimport = [%q]\n", file))
		if err != nil {
			return out, err
		}
		if !created && !fileContains(mainCfg, "cactus.toml") {
			out = append(out, i18n.Tf("Ya tenés %s: agregá %s a general.import para usar los colores", e.rel(mainCfg), e.rel(file)))
		}
		return out, nil
	}

	added, err := ensureLine(mainCfg, include, prepend)
	if err != nil {
		return out, err
	}
	if added {
		out = append(out, i18n.Tf("Incluido desde %s", e.rel(mainCfg)))
	}
	return out, nil
}
