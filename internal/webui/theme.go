package webui

import (
	"fmt"
	"strconv"
	"strings"

	"compass/internal/settings"
	"compass/internal/theme"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// ThemeColors es una variante de un tema lista para pintar en el navegador.
// Incluye todos los roles semanticos que usa la UI, no solo los 8 historicos.
type ThemeColors struct {
	Bg      string            `json:"bg"`
	Panel   string            `json:"panel"`
	Sidebar string            `json:"sidebar"`
	Text    string            `json:"text"`
	Muted   string            `json:"muted"`
	Border  string            `json:"border"`
	Brand   string            `json:"brand"`
	Accent  string            `json:"accent"`
	Success string            `json:"success"`
	Info    string            `json:"info"`
	Warning string            `json:"warning"`
	Danger  string            `json:"danger"`
	Dev     string            `json:"dev"`
	Mnt     string            `json:"mnt"`
	Cfg     string            `json:"cfg"`
	HoverBg string            `json:"hover_bg"`
	Cards   map[string]string `json:"cards"`
}

// ThemeInfo lleva las dos variantes de una paleta. El frontend elige dark o
// light segun el modo efectivo (system resuelto con prefers-color-scheme).
type ThemeInfo struct {
	Name  string      `json:"name"`
	Mode  string      `json:"mode"`
	Dark  ThemeColors `json:"dark"`
	Light ThemeColors `json:"light"`
}

func cssColor(c theme.Color) string {
	v := c.Hex()
	if v < 0 {
		return ""
	}
	return fmt.Sprintf("#%06x", v)
}

func themeColors(t *theme.Theme) ThemeColors {
	cards := make(map[string]string, len(theme.CardKeys))
	for i, k := range theme.CardKeys {
		cards[k] = fmt.Sprintf("#%06x", t.CardHexes[i])
	}
	danger := t.Danger
	if danger == 0 {
		danger = theme.DefaultDanger
	}
	return ThemeColors{
		Bg:      cssColor(t.Background),
		Panel:   cssColor(theme.Mix(t.Background, t.Border, 0.12)),
		Sidebar: cssColor(theme.Mix(t.Background, t.Border, 0.06)),
		Text:    cssColor(t.Text),
		Muted:   cssColor(t.Muted),
		Border:  cssColor(t.Border),
		Brand:   cssColor(t.Brand),
		Accent:  cssColor(t.Accent),
		Success: cssColor(t.Success),
		Info:    cssColor(t.Info),
		Warning: cssColor(t.Warning),
		Danger:  cssColor(danger),
		Dev:     cssColor(t.Dev),
		Mnt:     cssColor(t.Mnt),
		Cfg:     cssColor(t.Cfg),
		HoverBg: cssColor(t.HoverBg),
		Cards:   cards,
	}
}

func themeInfo(t *theme.Theme, mode string) ThemeInfo {
	return ThemeInfo{
		Name:  t.Name,
		Mode:  settings.NormalizeThemeMode(mode),
		Dark:  themeColors(t),
		Light: themeColors(theme.Light(t)),
	}
}

// GetThemes devuelve todas las paletas con sus variantes oscura y clara.
func (b *Bridge) GetThemes() []ThemeInfo {
	mode := settings.Load().ThemeMode
	out := make([]ThemeInfo, 0, len(theme.Themes))
	for _, t := range theme.Themes {
		out = append(out, themeInfo(t, mode))
	}
	return out
}

// GetTheme devuelve la paleta activa (persistida) con el modo actual.
func (b *Bridge) GetTheme() ThemeInfo {
	return themeInfo(theme.Load(), settings.Load().ThemeMode)
}

// SetTheme activa y persiste una paleta por nombre. Devuelve el tema aplicado.
func (b *Bridge) SetTheme(name string) ThemeInfo {
	t, ok := theme.ByName(name)
	if !ok {
		return themeInfo(theme.Load(), settings.Load().ThemeMode)
	}
	theme.Save(t)
	return themeInfo(t, settings.Load().ThemeMode)
}

// SetThemeMode cambia entre seguir al sistema o forzar claro/oscuro. La paleta
// guardada no se toca.
func (b *Bridge) SetThemeMode(mode string) ThemeInfo {
	s := settings.Load()
	s.ThemeMode = settings.NormalizeThemeMode(mode)
	settings.Save(s)
	return themeInfo(theme.Load(), s.ThemeMode)
}

// SetWindowBackground pinta el fondo nativo de la ventana para que el primer
// frame no destelle con el color anterior. El frontend lo llama solo al
// confirmar un tema, nunca en la previsualizacion por hover.
func (b *Bridge) SetWindowBackground(hexColor string) {
	if app == nil {
		return
	}
	r, g, bl, ok := parseHexColor(hexColor)
	if !ok {
		return
	}
	w, ok := app.Window.Get("main")
	if !ok || w == nil {
		return
	}
	w.SetBackgroundColour(application.NewRGB(r, g, bl))
}

func parseHexColor(s string) (uint8, uint8, uint8, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 {
		return 0, 0, 0, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return uint8(v >> 16), uint8(v >> 8), uint8(v), true
}
