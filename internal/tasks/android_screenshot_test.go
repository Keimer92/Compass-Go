package tasks

import (
	"image"
	"image/color"
	"testing"
)

func TestSafeFileToken(t *testing.T) {
	cases := map[string]string{
		"192.168.1.5:5555": "192-168-1-5-5555",
		"R58M123ABC":       "R58M123ABC",
		"emulator-5554":    "emulator-5554",
		"a b/c":            "a-b-c",
	}
	for in, want := range cases {
		if got := safeFileToken(in); got != want {
			t.Errorf("safeFileToken(%q) = %q, esperaba %q", in, got, want)
		}
	}
}

func TestHumanBytes(t *testing.T) {
	cases := map[int]string{
		512:           "512 B",
		1024:          "1.0 KB",
		1536:          "1.5 KB",
		1048576:       "1.0 MB",
		2_500_000:     "2.4 MB",
		1_073_741_824: "1.0 GB",
	}
	for in, want := range cases {
		if got := humanBytes(in); got != want {
			t.Errorf("humanBytes(%d) = %q, esperaba %q", in, got, want)
		}
	}
}

func TestDownscaleImageAveragesBlocks(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	fill := func(x0, y0 int, c color.NRGBA) {
		for y := y0; y < y0+2; y++ {
			for x := x0; x < x0+2; x++ {
				img.Set(x, y, c)
			}
		}
	}
	fill(0, 0, color.NRGBA{R: 255, A: 255}) // cuadrante superior izq: rojo
	fill(2, 0, color.NRGBA{G: 255, A: 255}) // superior der: verde
	fill(0, 2, color.NRGBA{B: 255, A: 255}) // inferior izq: azul
	fill(2, 2, color.NRGBA{R: 255, G: 255, B: 255, A: 255})

	got := downscaleImage(img, 50)
	if got == nil {
		t.Fatal("downscaleImage devolvio nil")
	}
	if b := got.Bounds(); b.Dx() != 2 || b.Dy() != 2 {
		t.Fatalf("tamaño = %dx%d, esperaba 2x2", b.Dx(), b.Dy())
	}
	checks := []struct {
		x, y int
		want color.NRGBA
	}{
		{0, 0, color.NRGBA{R: 255, A: 255}},
		{1, 0, color.NRGBA{G: 255, A: 255}},
		{0, 1, color.NRGBA{B: 255, A: 255}},
		{1, 1, color.NRGBA{R: 255, G: 255, B: 255, A: 255}},
	}
	for _, c := range checks {
		gotColor := color.NRGBAModel.Convert(got.At(c.x, c.y)).(color.NRGBA)
		if gotColor != c.want {
			t.Errorf("pixel (%d,%d) = %v, esperaba %v", c.x, c.y, gotColor, c.want)
		}
	}
}

func TestDownscaleImageAtFullSizeIsNoop(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	if got := downscaleImage(img, 100); got != nil {
		t.Errorf("al 100%% no deberia reescalar, got %v", got.Bounds())
	}
}
