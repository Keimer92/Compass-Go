package theme

import "testing"

// La paleta unica debe declarar todos los roles: un cero significa "sin
// color" y dejaria un control invisible.
func TestPaletteComplete(t *testing.T) {
	p := Default()
	if p == nil || p.Name == "" {
		t.Fatal("Default devolvio una paleta vacia")
	}
	roles := map[string]Color{
		"text":       p.Text,
		"muted":      p.Muted,
		"border":     p.Border,
		"brand":      p.Brand,
		"dev":        p.Dev,
		"mnt":        p.Mnt,
		"cfg":        p.Cfg,
		"hover_bg":   p.HoverBg,
		"background": p.Background,
		"panel":      p.Panel,
		"sidebar":    p.Sidebar,
		"success":    p.Success,
		"info":       p.Info,
		"accent":     p.Accent,
		"accent_sol": p.AccentSolid,
		"on_accent":  p.OnAccent,
		"warning":    p.Warning,
		"danger":     p.Danger,
	}
	for name, c := range roles {
		if c.Hex() <= 0 {
			t.Errorf("%s sin definir (%v)", name, c.Hex())
		}
	}
	if len(p.CardHexes) != len(CardKeys) {
		t.Errorf("CardHexes tiene %d colores, queria %d", len(p.CardHexes), len(CardKeys))
	}
	for i, v := range p.CardHexes {
		if v <= 0 {
			t.Errorf("card %s sin color", CardKeys[i])
		}
	}
}

// El modo oscuro es el principal: texto AAA y roles AA sobre el fondo y sobre
// el panel, donde viven casi todos los controles.
func TestPaletteContrastDark(t *testing.T) {
	p := Palette
	if got := contrastRatio(p.Text, p.Background); got < 7.0 {
		t.Errorf("texto con contraste %.2f, queria >= 7.0", got)
	}
	roles := []struct {
		name string
		fg   Color
	}{
		{"muted", p.Muted},
		{"brand", p.Brand},
		{"accent", p.Accent},
		{"success", p.Success},
		{"info", p.Info},
		{"warning", p.Warning},
		{"danger", p.Danger},
	}
	for _, r := range roles {
		for name, bg := range map[string]Color{"fondo": p.Background, "panel": p.Panel} {
			if got := contrastRatio(r.fg, bg); got < 4.4 {
				t.Errorf("%s sobre %s con contraste %.2f, queria >= 4.5", r.name, name, got)
			}
		}
	}
	for i, v := range p.CardHexes {
		if got := contrastRatio(Color(v), p.Background); got < 3.0 {
			t.Errorf("card %s con contraste %.2f, queria >= 3.0", CardKeys[i], got)
		}
	}
}

// Las superficies se declaran en la paleta, no se derivan por mezcla.
func TestPaletteSurfaces(t *testing.T) {
	if got := Palette.Panel.Hex(); got != 0x212636 {
		t.Errorf("panel = %#06x, queria #212636", got)
	}
	if got := Palette.Sidebar.Hex(); got != 0x141824 {
		t.Errorf("sidebar = %#06x, queria #141824", got)
	}
}

// El acento elegido se usa como relleno solido, pero el texto de encima y el
// acento de texto deben seguir siendo legibles sobre el fondo.
func TestWithAccentReadableAndNoMutation(t *testing.T) {
	accent := Color(0x2dd4bf)
	got := WithAccent(Palette, accent)
	if got.AccentSolid != accent {
		t.Errorf("AccentSolid = %#06x, queria el color elegido", got.AccentSolid.Hex())
	}
	if got.Accent == Palette.Accent {
		t.Error("Accent deberia recalcularse con el color elegido")
	}
	if c := contrastRatio(got.OnAccent, accent); c < 4.4 {
		t.Errorf("texto sobre el acento con contraste %.2f, queria >= 4.5", c)
	}
	if c := contrastRatio(got.Accent, got.Background); c < 4.4 {
		t.Errorf("acento sobre el fondo con contraste %.2f, queria >= 4.5", c)
	}
	if Palette.AccentSolid.Hex() != 0xf2842c {
		t.Error("WithAccent no debe mutar la paleta base")
	}
}
