package theme

import (
	"math"
	"testing"
)

// La paleta unica debe producir una variante clara legible: texto AAA,
// secundario y acentos AA. Es la garantia que permite ofrecer modo claro sin
// revisar colores a mano.
func TestLightContrast(t *testing.T) {
	dark := Palette
	light := Light(dark)
	if light == nil {
		t.Fatal("Light devolvio nil")
	}
	if got := relativeLuminance(light.Background); got < 0.80 {
		t.Errorf("fondo claro con luminancia %.3f, queria >= 0.80", got)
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
		// Tolerancia por el redondeo a 8 bits de ensureContrast.
		if got := contrastRatio(c.fg, light.Background); got < c.min-0.05 {
			t.Errorf("%s con contraste %.2f, queria >= %.2f", c.name, got, c.min)
		}
	}
	if got := contrastRatio(light.Border, light.Background); got < 1.2 {
		t.Errorf("borde con contraste %.2f, queria >= 1.2", got)
	}
}

func TestLightCardsContrast(t *testing.T) {
	light := Light(Palette)
	for i, hexValue := range light.CardHexes {
		if got := contrastRatio(Color(hexValue), light.Background); got < 3.0 {
			t.Errorf("card %s con contraste %.2f, queria >= 3.0", CardKeys[i], got)
		}
	}
}

func TestLightPreservesAccentHue(t *testing.T) {
	dark := Palette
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
			t.Errorf("%s cambio de hue %.1f grados", pair.name, delta)
		}
	}
}

func TestLightDoesNotMutateSource(t *testing.T) {
	before := *Palette
	_ = Light(Palette)
	if *Palette != before {
		t.Error("Light muto la paleta de origen")
	}
}

// La variante clara debe partir del Danger de la paleta, no del rojo de
// reserva: si no, el modo claro ignora la identidad del diseno.
func TestLightUsesPaletteDanger(t *testing.T) {
	light := Light(Palette)
	want := ensureContrast(Palette.Danger, light.Background, 4.5)
	if light.Danger != want {
		t.Errorf("danger claro = %#06x, queria %#06x", light.Danger.Hex(), want.Hex())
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
