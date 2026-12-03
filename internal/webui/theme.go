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
	Bg      string `json:"bg"`
	Panel   string `json:"panel"`
	Sidebar string `json:"sidebar"`
	Text    string `json:"text"`
	Muted   string `json:"muted"`
	Border  string `json:"border"`
	Brand   string `json:"brand"`
	Accent  string `json:"accent"`
	// AccentSolid es el relleno vivo del acento (botones): no se oscurece en
	// modo claro. OnAccent es el texto que va encima y se mantiene oscuro.
	AccentSolid string            `json:"accent_solid"`
	OnAccent    string            `json:"on_accent"`
	Success     string            `json:"success"`
	Info        string            `json:"info"`
	Warning     string            `json:"warning"`
	Danger      string            `json:"danger"`
	Violet      string            `json:"violet"`
	Teal        string            `json:"teal"`
	Dev         string            `json:"dev"`
	Mnt         string            `json:"mnt"`
	Cfg         string            `json:"cfg"`
	HoverBg     string            `json:"hover_bg"`
	Cards       map[string]string `json:"cards"`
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
		Bg:          cssColor(t.Background),
		Panel:       cssColor(t.Panel),
		Sidebar:     cssColor(t.Sidebar),
		Text:        cssColor(t.Text),
		Muted:       cssColor(t.Muted),
		Border:      cssColor(t.Border),
		Brand:       cssColor(t.Brand),
		Accent:      cssColor(t.Accent),
		AccentSolid: cssColor(t.AccentSolid),
		OnAccent:    cssColor(t.OnAccent),
		Success:     cssColor(t.Success),
		Info:        cssColor(t.Info),
		Warning:     cssColor(t.Warning),
		Danger:      cssColor(danger),
		Violet:      cssColor(t.Violet),
		Teal:        cssColor(t.Teal),
		Dev:         cssColor(t.Dev),
		Mnt:         cssColor(t.Mnt),
		Cfg:         cssColor(t.Cfg),
		HoverBg:     cssColor(t.HoverBg),
		Cards:       cards,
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

// themeWithAccent aplica el acento global (#rrggbb) sobre la paleta base.
// Un valor vacio o invalido deja la paleta tal cual.
func themeWithAccent(t *theme.Theme, accentHex string) *theme.Theme {
	r, g, bl, ok := parseHexColor(accentHex)
	if !ok {
		return t
	}
	return theme.WithAccent(t, theme.Color(uint32(r)<<16|uint32(g)<<8|uint32(bl)))
}

// GetTheme devuelve la paleta activa con el modo y el acento guardados.
func (b *Bridge) GetTheme() ThemeInfo {
	s := settings.Load()
	return themeInfo(themeWithAccent(theme.Palette, s.AccentColor), s.ThemeMode)
}

// ThemePreview calcula la paleta con un acento sin guardarlo: el modal de
// Interfaz lo usa para previsualizar el color antes de confirmar.
func (b *Bridge) ThemePreview(accentHex string) ThemeInfo {
	return themeInfo(themeWithAccent(theme.Palette, accentHex), settings.Load().ThemeMode)
}

// SetThemeMode cambia entre seguir al sistema o forzar claro/oscuro.
func (b *Bridge) SetThemeMode(mode string) ThemeInfo {
	s := settings.Load()
	s.ThemeMode = settings.NormalizeThemeMode(mode)
	settings.Save(s)
	return themeInfo(themeWithAccent(theme.Palette, s.AccentColor), s.ThemeMode)
}

// SetWindowBackground pinta el fondo nativo de la ventana para que el primer
// frame no destelle con el color anterior. El frontend lo llama al cambiar de
// modo, nunca en la previsualizacion.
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
