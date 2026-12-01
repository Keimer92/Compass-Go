package clipboard

import (
	"encoding/binary"
	"image"
)

// dibFromImage convierte img en un Device Independent Bitmap de 32 bpp
// (BITMAPINFOHEADER + pixeles BGRA, filas de abajo arriba), que es el formato
// que Windows espera en el portapapeles como CF_DIB.
//
// El canal alfa se fuerza a 255: las capturas de pantalla son opacas y hay
// aplicaciones que, con alfa 0, pegan la imagen invisible.
func dibFromImage(img image.Image) []byte {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil
	}
	stride := w * 4
	out := make([]byte, 40+stride*h)

	// BITMAPINFOHEADER
	binary.LittleEndian.PutUint32(out[0:], 40)                // biSize
	binary.LittleEndian.PutUint32(out[4:], uint32(int32(w)))  // biWidth
	binary.LittleEndian.PutUint32(out[8:], uint32(int32(h)))  // biHeight (positivo = abajo arriba)
	binary.LittleEndian.PutUint16(out[12:], 1)                // biPlanes
	binary.LittleEndian.PutUint16(out[14:], 32)               // biBitCount
	binary.LittleEndian.PutUint32(out[16:], 0)                // biCompression = BI_RGB
	binary.LittleEndian.PutUint32(out[20:], uint32(stride*h)) // biSizeImage

	for y := 0; y < h; y++ {
		row := out[40+y*stride:]
		sy := b.Min.Y + (h - 1 - y) // la primera fila del DIB es la de abajo
		for x := 0; x < w; x++ {
			r, g, bl, _ := img.At(b.Min.X+x, sy).RGBA()
			i := x * 4
			row[i+0] = byte(bl >> 8)
			row[i+1] = byte(g >> 8)
			row[i+2] = byte(r >> 8)
			row[i+3] = 255
		}
	}
	return out
}
