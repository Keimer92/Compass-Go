package settings

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestNormalizeThemeMode(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"", "system"}, {" Light ", "light"}, {"DARK", "dark"},
		{"system", "system"}, {"otro", "system"},
	} {
		if got := NormalizeThemeMode(tc.in); got != tc.want {
			t.Errorf("NormalizeThemeMode(%q) = %q, queria %q", tc.in, got, tc.want)
		}
	}
}

func TestNormalizeCardSize(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"", "cozy"}, {" COMPACT ", "compact"}, {"large", "large"}, {"otro", "cozy"},
	} {
		if got := NormalizeCardSize(tc.in); got != tc.want {
			t.Errorf("NormalizeCardSize(%q) = %q, queria %q", tc.in, got, tc.want)
		}
	}
}

func TestNormalizeCardLists(t *testing.T) {
	hidden := NormalizeCardHidden([]string{" Run ", "run", "", "BUILD"})
	if !reflect.DeepEqual(hidden, []string{"run", "build"}) {
		t.Errorf("NormalizeCardHidden = %#v", hidden)
	}
	order := NormalizeCardOrder([]string{"build", " RUN ", "build", ""})
	if !reflect.DeepEqual(order, []string{"build", "run"}) {
		t.Errorf("NormalizeCardOrder = %#v", order)
	}
}

func TestNormalizeCardAccents(t *testing.T) {
	got := NormalizeCardAccents(map[string]string{
		"run": "#AABBCC", " build ": "#123456", "bad": "rojo", "": "#ffffff",
	})
	want := map[string]string{"run": "#AABBCC", "build": "#123456"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("NormalizeCardAccents = %#v, queria %#v", got, want)
	}
}

func TestIsHexColor(t *testing.T) {
	if !IsHexColor("#a1B2c3") {
		t.Error("un hex valido fue rechazado")
	}
	for _, bad := range []string{"a1b2c3", "#12345", "#1234567", "#gggggg"} {
		if IsHexColor(bad) {
			t.Errorf("IsHexColor(%q) deberia ser false", bad)
		}
	}
}

func TestClampPanelWidths(t *testing.T) {
	for _, tc := range []struct{ in, want int }{
		{0, 252}, {100, 200}, {252, 252}, {999, 360},
	} {
		if got := ClampSidebarWidth(tc.in); got != tc.want {
			t.Errorf("ClampSidebarWidth(%d) = %d, queria %d", tc.in, got, tc.want)
		}
	}
	for _, tc := range []struct{ in, want int }{
		{0, 300}, {100, 240}, {300, 300}, {999, 480},
	} {
		if got := ClampRightWidth(tc.in); got != tc.want {
			t.Errorf("ClampRightWidth(%d) = %d, queria %d", tc.in, got, tc.want)
		}
	}
}

func TestLoadNormalizesInterfaceFields(t *testing.T) {
	base := t.TempDir()
	t.Setenv("LOCALAPPDATA", base)
	dir := filepath.Join(base, "compass")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	raw := `{"theme_mode":"OTRO","card_size":"","card_hidden":["Run","run"],
		"card_order":["Build","build"],"card_accents":{"run":"rojo"},
		"sidebar_width":10,"right_width":9999}`
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	s := Load()
	if s.ThemeMode != "system" || s.CardSize != "cozy" {
		t.Errorf("modo/densidad = %q/%q", s.ThemeMode, s.CardSize)
	}
	if !reflect.DeepEqual(s.CardHidden, []string{"run"}) {
		t.Errorf("CardHidden = %#v", s.CardHidden)
	}
	if !reflect.DeepEqual(s.CardOrder, []string{"build"}) {
		t.Errorf("CardOrder = %#v", s.CardOrder)
	}
	if len(s.CardAccents) != 0 {
		t.Errorf("CardAccents = %#v, queria vacio", s.CardAccents)
	}
	if s.SidebarWidth != 200 || s.RightWidth != 480 {
		t.Errorf("anchos = %d/%d, queria 200/480", s.SidebarWidth, s.RightWidth)
	}
}

func TestInterfaceDefaults(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	s := Load()
	if s.ThemeMode != "system" || s.CardSize != "cozy" {
		t.Errorf("defaults = %q/%q", s.ThemeMode, s.CardSize)
	}
	if s.SidebarWidth != 252 || s.RightWidth != 300 {
		t.Errorf("anchos por defecto = %d/%d", s.SidebarWidth, s.RightWidth)
	}
}
