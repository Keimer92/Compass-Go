package tasks

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"compass/internal/clipboard"
	"compass/internal/project"
	"compass/internal/settings"
	"compass/internal/shell"
)

// ScreenshotInfo resume la captura tomada de un dispositivo Android.
type ScreenshotInfo struct {
	Device string `json:"device"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Bytes  int    `json:"bytes"`
	Path   string `json:"path"`
}

func init() {
	Register("android-screenshot", project.TypeFlutter, AndroidScreenshot)
	Register("android-screenshot", project.TypeKotlin, AndroidScreenshot)
	Register("android-screenshot", project.TypeGoWails, AndroidScreenshot)
}

// AndroidScreenshot es la variante de terminal: toma la captura, la copia al
// portapapeles y deja una copia en %TEMP% para poder adjuntarla.
func AndroidScreenshot(ctx *project.ProjectContext) error {
	info, err := CaptureAndroidScreenshot(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("[OK] Captura de %s copiada al portapapeles (%dx%d, %s)\n",
		info.Device, info.Width, info.Height, humanBytes(info.Bytes))
	if info.Path != "" {
		fmt.Printf("[OK] Copia guardada en: %s\n", info.Path)
	}
	return nil
}

// CaptureAndroidScreenshot captura la pantalla del primer dispositivo Android
// conectado y la deja en el portapapeles de Windows como imagen. Devuelve los
// metadatos para que la GUI pueda avisar sin releer el archivo.
func CaptureAndroidScreenshot(ctx *project.ProjectContext) (ScreenshotInfo, error) {
	devices, err := connectedAndroidDevices(ctx)
	if err != nil {
		return ScreenshotInfo{}, err
	}
	if len(devices) == 0 {
		return ScreenshotInfo{}, fmt.Errorf("[ERROR] No hay ningún dispositivo Android conectado.\n" +
			"\n" +
			"  Para tomar una captura:\n" +
			"    1. Activa 'Depuración USB' en Opciones de desarrollador\n" +
			"    2. Conéctalo por cable (o usa depuración por Wi-Fi)\n" +
			"    3. Acepta la huella RSA que aparece en pantalla\n" +
			"    4. Desbloquea la pantalla y abre la app en debug\n" +
			"\n" +
			"  Verifica con: adb devices")
	}

	serial := devices[0]
	adb := ctx.AdbPath
	if adb == "" {
		adb = "adb"
	}

	// `exec-out` entrega el PNG sin pasar por la shell, así que Windows no
	// puede convertir los LF en CRLF y corromper la imagen (como pasaba con
	// `shell screencap -p`).
	cmd := shell.HideConsole(exec.Command(adb, "-s", serial, "exec-out", "screencap", "-p"))
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = err.Error()
		}
		return ScreenshotInfo{}, fmt.Errorf("no se pudo capturar la pantalla de %s: %s", serial, detail)
	}
	if len(out) == 0 {
		return ScreenshotInfo{}, fmt.Errorf("adb devolvió una captura vacía de %s", serial)
	}

	img, err := png.Decode(bytes.NewReader(out))
	if err != nil {
		return ScreenshotInfo{}, fmt.Errorf("la captura de %s no es un PNG válido: %w", serial, err)
	}

	// La resolución elegida en Opciones reduce el peso antes de copiar. Se
	// recomprime el PNG una sola vez y ese mismo contenido va al portapapeles y
	// a la copia de %TEMP%.
	if pct := settings.NormalizeScreenshotScale(settings.Load().AndroidScreenshotScale); pct < 100 {
		if scaled := downscaleImage(img, pct); scaled != nil {
			img = scaled
			var buf bytes.Buffer
			if err := png.Encode(&buf, img); err != nil {
				return ScreenshotInfo{}, fmt.Errorf("no se pudo recomprimir la captura: %w", err)
			}
			out = buf.Bytes()
		}
	}

	if err := clipboard.WriteImagePNG(out); err != nil {
		return ScreenshotInfo{}, fmt.Errorf("no se pudo copiar la captura al portapapeles: %w", err)
	}

	b := img.Bounds()
	return ScreenshotInfo{
		Device: serial,
		Width:  b.Dx(),
		Height: b.Dy(),
		Bytes:  len(out),
		Path:   saveScreenshotCopy(ctx, out, serial),
	}, nil
}

// downscaleImage reduce la imagen con un filtro de caja: cada píxel destino es
// la media de la región de origen que le corresponde. Para capturas (colores
// planos y texto) da un resultado limpio y evita el aliasing del vecino más
// cercano, sin añadir dependencias externas.
func downscaleImage(src image.Image, pct int) *image.NRGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	nw := w * pct / 100
	nh := h * pct / 100
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	if nw >= w && nh >= h {
		return nil
	}
	dst := image.NewNRGBA(image.Rect(0, 0, nw, nh))
	for y := 0; y < nh; y++ {
		y0 := b.Min.Y + y*h/nh
		y1 := b.Min.Y + (y+1)*h/nh
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for x := 0; x < nw; x++ {
			x0 := b.Min.X + x*w/nw
			x1 := b.Min.X + (x+1)*w/nw
			if x1 <= x0 {
				x1 = x0 + 1
			}
			var r, g, bl, n uint64
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					cr, cg, cb, _ := src.At(sx, sy).RGBA()
					r += uint64(cr)
					g += uint64(cg)
					bl += uint64(cb)
					n++
				}
			}
			i := dst.PixOffset(x, y)
			dst.Pix[i+0] = byte((r / n) >> 8)
			dst.Pix[i+1] = byte((g / n) >> 8)
			dst.Pix[i+2] = byte((bl / n) >> 8)
			dst.Pix[i+3] = 255
		}
	}
	return dst
}

// saveScreenshotCopy deja una copia en %TEMP%\Compass\screenshots para poder
// adjuntarla o arrastrarla. Un fallo al guardar no invalida la captura: el
// portapapeles ya tiene la imagen, así que se devuelve "" sin error.
func saveScreenshotCopy(ctx *project.ProjectContext, data []byte, serial string) string {
	dir := filepath.Join(os.TempDir(), "Compass", "screenshots")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ""
	}
	app := sanitizeAppName(filepath.Base(ctx.ScriptDir))
	if app == "" {
		app = "captura"
	}
	name := fmt.Sprintf("%s-%s-%s.png", app, safeFileToken(serial), time.Now().Format("20060102-150405"))
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return ""
	}
	return path
}

// safeFileToken reduce un serial (que puede ser "192.168.1.5:5555") a algo
// válido como nombre de archivo.
func safeFileToken(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

// humanBytes pinta un tamaño legible para el aviso de la captura.
func humanBytes(n int) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := int64(n) / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGT"[exp])
}
