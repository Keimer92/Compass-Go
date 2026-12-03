package webui

import (
	"embed"
	"encoding/base64"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"compass/internal/settings"
)

// Los ojos predeterminados viajan dentro del binario: la UI los pinta como
// cualquier otra imagen y el usuario puede sustituirlos por un archivo suyo.
//
//go:embed eyes/*.svg
var eyeAssets embed.FS

// maxEyeBytes evita cargar en memoria un archivo enorme por accidente.
const maxEyeBytes = 8 << 20

// EyeImageInfo describe la imagen que debe pintar un panel.
type EyeImageInfo struct {
	Panel string `json:"panel"`
	Src   string `json:"src"`
	Path  string `json:"path"`
	// Default es true cuando se esta usando la imagen embebida.
	Default bool `json:"default"`
	// Error explica por que no se pudo aplicar la imagen elegida.
	Error string `json:"error,omitempty"`
}

func eyePanel(panel string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(panel)) {
	case "left":
		return "left", true
	case "right":
		return "right", true
	}
	return "right", false
}

func defaultEyeSrc(panel string) string {
	name := "sharingan.svg"
	if panel == "left" {
		name = "rinnegan.svg"
	}
	data, err := eyeAssets.ReadFile("eyes/" + name)
	if err != nil {
		return ""
	}
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(data)
}

// eyeExts son las extensiones que se conservan al copiar la imagen.
var eyeExts = []string{".png", ".jpg", ".jpeg", ".webp", ".gif", ".bmp", ".svg"}

// eyeDir es la carpeta propia de Compass para las imagenes elegidas. Copiarlas
// aqui evita que mover o borrar el archivo original deje el panel sin imagen.
func eyeDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		return ""
	}
	return filepath.Join(base, "compass", "eyes")
}

func insideEyeDir(path string) bool {
	dir := eyeDir()
	if dir == "" || strings.TrimSpace(path) == "" {
		return false
	}
	d, err1 := filepath.Abs(dir)
	p, err2 := filepath.Abs(path)
	if err1 != nil || err2 != nil {
		return false
	}
	d = strings.ToLower(d)
	p = strings.ToLower(p)
	return p == d || strings.HasPrefix(p, d+string(os.PathSeparator))
}

// readEye valida el archivo y devuelve sus bytes con el MIME real.
func readEye(path string) ([]byte, string, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, "", fmt.Errorf("no se pudo abrir la imagen")
	}
	if st.IsDir() {
		return nil, "", fmt.Errorf("la ruta es una carpeta, no una imagen")
	}
	if st.Size() > maxEyeBytes {
		return nil, "", fmt.Errorf("la imagen supera los 8 MB")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("no se pudo leer la imagen")
	}
	mimeType := mime.TypeByExtension(strings.ToLower(filepath.Ext(path)))
	if !strings.HasPrefix(mimeType, "image/") {
		mimeType = http.DetectContentType(data)
	}
	if !strings.HasPrefix(mimeType, "image/") {
		return nil, "", fmt.Errorf("el archivo no es una imagen compatible")
	}
	return data, mimeType, nil
}

func eyeDataURLFrom(data []byte, mimeType string) string {
	return "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data)
}

// eyeDataURL convierte una imagen del disco en un data URL para el webview.
// Asi el frontend no necesita acceso al sistema de archivos.
func eyeDataURL(path string) (string, error) {
	data, mimeType, err := readEye(path)
	if err != nil {
		return "", err
	}
	return eyeDataURLFrom(data, mimeType), nil
}

func eyeExt(path, mimeType string) string {
	ext := strings.ToLower(filepath.Ext(path))
	for _, known := range eyeExts {
		if ext == known {
			return ext
		}
	}
	switch mimeType {
	case "image/png":
		return ".png"
	case "image/jpeg":
		return ".jpg"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	case "image/bmp":
		return ".bmp"
	case "image/svg+xml":
		return ".svg"
	}
	return ".png"
}

// storeEye copia la imagen a la carpeta de Compass y devuelve la ruta nueva.
// Si no hay carpeta de datos disponible, conserva la ruta original.
func storeEye(panel, src string) (string, error) {
	data, mimeType, err := readEye(src)
	if err != nil {
		return "", err
	}
	dir := eyeDir()
	if dir == "" {
		return src, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("no se pudo crear la carpeta de imagenes")
	}
	dest := filepath.Join(dir, panel+eyeExt(src, mimeType))
	// Una eleccion anterior con otra extension no debe quedarse huerfana.
	for _, ext := range eyeExts {
		if old := filepath.Join(dir, panel+ext); old != dest {
			_ = os.Remove(old)
		}
	}
	if err := os.WriteFile(dest, data, 0o644); err != nil {
		return "", fmt.Errorf("no se pudo guardar la copia de la imagen")
	}
	return dest, nil
}

// EyeImage devuelve la imagen activa del panel ("left" o "right").
func (b *Bridge) EyeImage(panel string) EyeImageInfo {
	key, ok := eyePanel(panel)
	info := EyeImageInfo{Panel: key}
	if !ok {
		info.Src = defaultEyeSrc(key)
		info.Default = true
		return info
	}
	saved := strings.TrimSpace(settings.Load().EyeImages[key])
	if saved != "" && !insideEyeDir(saved) {
		// Instalaciones anteriores guardaban la ruta original: se migra la
		// copia para que el panel sobreviva a mover o borrar el archivo.
		if stored, err := storeEye(key, saved); err == nil && stored != saved {
			s := settings.Load()
			if s.EyeImages == nil {
				s.EyeImages = map[string]string{}
			}
			s.EyeImages[key] = stored
			settings.Save(s)
			saved = stored
		}
	}
	if saved != "" {
		info.Path = saved
		if src, err := eyeDataURL(saved); err == nil {
			info.Src = src
			return info
		}
		info.Error = "No se pudo leer la imagen guardada; se muestra la predeterminada."
	}
	info.Src = defaultEyeSrc(key)
	info.Default = true
	return info
}

// PickEyeImage abre el selector nativo y guarda una copia solo para ese panel.
// Cancelar deja la imagen actual intacta.
func (b *Bridge) PickEyeImage(panel string) EyeImageInfo {
	key, _ := eyePanel(panel)
	if app == nil {
		return b.EyeImage(key)
	}
	title := "Elegir imagen del ojo derecho"
	if key == "left" {
		title = "Elegir imagen del ojo izquierdo"
	}
	path, err := app.Dialog.OpenFile().
		SetTitle(title).
		CanChooseFiles(true).
		CanChooseDirectories(false).
		AddFilter("Imágenes", "*.png;*.jpg;*.jpeg;*.webp;*.gif;*.bmp;*.svg").
		PromptForSingleSelection()
	if err != nil || strings.TrimSpace(path) == "" {
		return b.EyeImage(key)
	}
	stored, err := storeEye(key, path)
	if err != nil {
		info := b.EyeImage(key)
		info.Error = err.Error()
		return info
	}
	s := settings.Load()
	if s.EyeImages == nil {
		s.EyeImages = map[string]string{}
	}
	s.EyeImages[key] = stored
	settings.Save(s)
	return b.EyeImage(key)
}

// ResetEyeImage vuelve a la imagen predeterminada del panel y borra la copia.
func (b *Bridge) ResetEyeImage(panel string) EyeImageInfo {
	key, _ := eyePanel(panel)
	s := settings.Load()
	if s.EyeImages != nil {
		if saved, ok := s.EyeImages[key]; ok {
			if insideEyeDir(saved) {
				_ = os.Remove(saved)
			}
			delete(s.EyeImages, key)
			settings.Save(s)
		}
	}
	return b.EyeImage(key)
}
