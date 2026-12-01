package clipboard

import (
	"encoding/binary"
	"image"
	"image/color"
	"testing"
)

// TestDIBFromImage verifica el BITMAPINFOHEADER y que los píxeles salgan en
// BGRA y de abajo arriba, que es como Windows interpreta CF_DIB.
func TestDIBFromImage(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.NRGBA{R: 255, G: 0, B: 0, A: 255})     // arriba izq: rojo
	img.Set(1, 0, color.NRGBA{R: 0, G: 255, B: 0, A: 255})     // arriba der: verde
	img.Set(0, 1, color.NRGBA{R: 0, G: 0, B: 255, A: 255})     // abajo izq: azul
	img.Set(1, 1, color.NRGBA{R: 255, G: 255, B: 255, A: 255}) // abajo der: blanco

	dib := dibFromImage(img)
	if len(dib) != 40+2*2*4 {
		t.Fatalf("tamaño del DIB = %d, esperaba %d", len(dib), 40+2*2*4)
	}
	if got := binary.LittleEndian.Uint32(dib[0:]); got != 40 {
		t.Errorf("biSize = %d, esperaba 40", got)
	}
	if got := int32(binary.LittleEndian.Uint32(dib[4:])); got != 2 {
		t.Errorf("biWidth = %d, esperaba 2", got)
	}
	if got := int32(binary.LittleEndian.Uint32(dib[8:])); got != 2 {
		t.Errorf("biHeight = %d, esperaba 2 (abajo arriba)", got)
	}
	if got := binary.LittleEndian.Uint16(dib[12:]); got != 1 {
		t.Errorf("biPlanes = %d, esperaba 1", got)
	}
	if got := binary.LittleEndian.Uint16(dib[14:]); got != 32 {
		t.Errorf("biBitCount = %d, esperaba 32", got)
	}
	if got := binary.LittleEndian.Uint32(dib[16:]); got != 0 {
		t.Errorf("biCompression = %d, esperaba 0 (BI_RGB)", got)
	}
	if got := binary.LittleEndian.Uint32(dib[20:]); got != 16 {
		t.Errorf("biSizeImage = %d, esperaba 16", got)
	}

	// La primera fila de píxeles del DIB es la fila de ABAJO (azul, blanco).
	first := dib[40:48]
	if first[0] != 255 || first[1] != 0 || first[2] != 0 {
		t.Errorf("primer píxel = %v, esperaba BGRA azul (255,0,0,255)", first)
	}
	if first[3] != 255 {
		t.Errorf("alfa = %d, esperaba 255", first[3])
	}
	second := dib[44:48]
	if second[0] != 255 || second[1] != 255 || second[2] != 255 {
		t.Errorf("segundo píxel = %v, esperaba blanco", second)
	}

	// La segunda fila es la de ARRIBA (rojo, verde).
	top := dib[48:56]
	if top[0] != 0 || top[1] != 0 || top[2] != 255 {
		t.Errorf("píxel superior izq = %v, esperaba BGRA rojo (0,0,255,255)", top)
	}
}

func TestDIBFromImageEmpty(t *testing.T) {
	if dib := dibFromImage(image.NewNRGBA(image.Rect(0, 0, 0, 0))); dib != nil {
		t.Errorf("una imagen vacía debe devolver nil, no %d bytes", len(dib))
	}
}
