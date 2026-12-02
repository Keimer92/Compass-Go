package theme

import (
	"math"
	"testing"
)

// Cada paleta oscura debe producir una variante clara legible: texto AAA,
// secundario y acentos AA. Es la garantia que permite ofrecer modo claro con
// las 19 paletas sin revisarlas a mano.
func TestLightContrastAllThemes(t *testing.T) {
	for _, dark := range Themes {
		light := Light(dark)
		if light == nil {
			t.Fatalf("%s: Light devolvio nil", dark.Name)
		}
		if got := relativeLuminance(light.Background); got < 0.80 {
			t.Errorf("%s: fondo claro con luminancia %.3f, queria >= 0.80", dark.Name, got)
		}
		checks := []struct {
			name string
			fg   Color
			min  float64
		}{
			{"texto", light.Text, 7.0},
			{"muted", light.Muted, 4.5},
			{"accent", light.Accent, 4.5},
			{"brand", light.Brand, 4.5},
			{"success", light.Success, 4.5},
			{"info", light.Info, 4.5},
			{"warning", light.Warning, 4.5},
			{"danger", light.Danger, 4.5},
		}
		for _, c := range checks {
			if got := contrastRatio(c.fg, light.Background); got < c.min {
				t.Errorf("%s: %s con contraste %.2f, queria >= %.2f", dark.Name, c.name, got, c.min)
			}
		}
		if got := contrastRatio(light.Border, light.Background); got < 1.2 {
			t.Errorf("%s: borde con contraste %.2f, queria >= 1.2", dark.Name, got)
		}
	}
}

func TestLightCardsContrast(t *testing.T) {
	for _, dark := range Themes {
		light := Light(dark)
		for i, hexValue := range light.CardHexes {
			if got := contrastRatio(Color(hexValue), light.Background); got < 3.0 {
				t.Errorf("%s: card %s con contraste %.2f, queria >= 3.0",
					dark.Name, CardKeys[i], got)
			}
		}
	}
}

func TestLightPreservesAccentHue(t *testing.T) {
	for _, dark := range Themes {
		light := Light(dark)
		for _, pair := range []struct {
			name string
			a, b Color
		}{
			{"accent", dark.Accent, light.Accent},
			{"brand", dark.Brand, light.Brand},
		} {
			ha, sa, _ := rgbToHSL(pair.a)
			hb, sb, _ := rgbToHSL(pair.b)
			if sa < 0.05 || sb < 0.05 {
				continue // un gris no tiene hue estable
			}
			delta := math.Abs(ha - hb)
			if delta > 180 {
				delta = 360 - delta
			}
			if delta > 2 {
				t.Errorf("%s: %s cambio de hue %.1f grados", dark.Name, pair.name, delta)
			}
		}
	}
}

func TestLightDoesNotMutateSource(t *testing.T) {
	for _, dark := range Themes {
		before := *dark
		_ = Light(dark)
		if *dark != before {
			t.Errorf("%s: Light muto el tema de origen", dark.Name)
		}
	}
}

func TestContrastRatioBounds(t *testing.T) {
	black := hex(0x000000)
	white := hex(0xffffff)
	if got := contrastRatio(black, white); math.Abs(got-21) > 0.01 {
		t.Errorf("contraste blanco/negro = %.2f, queria 21", got)
	}
	if got := contrastRatio(black, black); math.Abs(got-1) > 0.001 {
		t.Errorf("contraste mismo color = %.2f, queria 1", got)
	}
}
