package webui

import (
	"testing"

	"compass/internal/settings"
	"compass/internal/theme"
)

func TestThemeInfoHasBothVariants(t *testing.T) {
	info := themeInfo(theme.Default(), "system")
	if info.Name == "" || info.Mode != "system" {
		t.Fatalf("ThemeInfo incompleto: %+v", info)
	}
	if info.Dark.Bg == "" || info.Light.Bg == "" {
		t.Error("faltan las variantes dark/light")
	}
	if info.Dark.Bg == info.Light.Bg {
		t.Error("dark y light comparten el mismo fondo")
	}
	if len(info.Dark.Cards) != len(theme.CardKeys) || len(info.Light.Cards) != len(theme.CardKeys) {
		t.Errorf("cards dark=%d light=%d, queria %d",
			len(info.Dark.Cards), len(info.Light.Cards), len(theme.CardKeys))
	}
	for _, v := range []ThemeColors{info.Dark, info.Light} {
		for name, value := range map[string]string{
			"text": v.Text, "muted": v.Muted, "accent": v.Accent,
			"accent_solid": v.AccentSolid, "on_accent": v.OnAccent,
			"success": v.Success, "info": v.Info, "warning": v.Warning,
			"danger": v.Danger, "dev": v.Dev, "mnt": v.Mnt, "cfg": v.Cfg,
		} {
			if value == "" {
				t.Errorf("color semantico %q vacio", name)
			}
		}
	}
}

// GetTheme ya no elige entre paletas: siempre devuelve la unica.
func TestGetThemeSinglePalette(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	b := &Bridge{}
	info := b.GetTheme()
	if info.Name != "Compass" {
		t.Errorf("Name = %q, queria Compass", info.Name)
	}
	if info.Dark.Bg != "#171b29" || info.Dark.Panel != "#212636" {
		t.Errorf("paleta oscura inesperada: bg=%s panel=%s", info.Dark.Bg, info.Dark.Panel)
	}
}

func TestSetThemeModeNormalizes(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	b := &Bridge{}
	for _, tc := range []struct{ in, want string }{
		{"light", "light"},
		{" DARK ", "dark"},
		{"system", "system"},
		{"no-existe", "system"},
	} {
		if got := b.SetThemeMode(tc.in); got.Mode != tc.want {
			t.Errorf("SetThemeMode(%q).Mode = %q, queria %q", tc.in, got.Mode, tc.want)
		}
		if got := settings.Load().ThemeMode; got != tc.want {
			t.Errorf("settings.ThemeMode = %q, queria %q", got, tc.want)
		}
	}
}

func TestParseHexColor(t *testing.T) {
	r, g, b, ok := parseHexColor("#1a2b3c")
	if !ok || r != 0x1a || g != 0x2b || b != 0x3c {
		t.Fatalf("parseHexColor = %d,%d,%d,%v", r, g, b, ok)
	}
	for _, bad := range []string{"", "#123", "#zzzzzz", "1a2b3"} {
		if _, _, _, ok := parseHexColor(bad); ok {
			t.Errorf("parseHexColor(%q) deberia fallar", bad)
		}
	}
}

// La previsualizacion del acento no escribe en disco ni afecta a GetTheme.
func TestThemePreviewDoesNotSave(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	b := &Bridge{}
	info := b.ThemePreview("#2dd4bf")
	if info.Dark.AccentSolid != "#2dd4bf" || info.Light.AccentSolid != "#2dd4bf" {
		t.Fatalf("el preview no aplico el acento: dark=%s light=%s",
			info.Dark.AccentSolid, info.Light.AccentSolid)
	}
	if got := settings.Load().AccentColor; got != "" {
		t.Errorf("el preview guardo el acento: %q", got)
	}
	if got := b.GetTheme().Dark.AccentSolid; got == "#2dd4bf" {
		t.Error("GetTheme no deberia usar el acento del preview")
	}
}

func TestAccentColorPersistsAndNormalizes(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	s := settings.Load()
	s.AccentColor = "#2DD4BF"
	settings.Save(s)
	if got := (&Bridge{}).GetTheme().Dark.AccentSolid; got != "#2dd4bf" {
		t.Errorf("GetTheme no uso el acento guardado: %s", got)
	}

	s = settings.Load()
	s.AccentColor = "no-es-color"
	settings.Save(s)
	if got := settings.Load().AccentColor; got != "" {
		t.Errorf("un acento invalido deberia caer en el de fabrica, got %q", got)
	}
}
