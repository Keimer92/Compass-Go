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

// eyeDataURL convierte una imagen del disco en un data URL para el webview.
// Asi el frontend no necesita acceso al sistema de archivos.
func eyeDataURL(path string) (string, error) {
	st, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("no se pudo abrir la imagen")
	}
	if st.IsDir() {
		return "", fmt.Errorf("la ruta es una carpeta, no una imagen")
	}
	if st.Size() > maxEyeBytes {
		return "", fmt.Errorf("la imagen supera los 8 MB")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("no se pudo leer la imagen")
	}
	mimeType := mime.TypeByExtension(strings.ToLower(filepath.Ext(path)))
	if !strings.HasPrefix(mimeType, "image/") {
		mimeType = http.DetectContentType(data)
	}
	if !strings.HasPrefix(mimeType, "image/") {
		return "", fmt.Errorf("el archivo no es una imagen compatible")
	}
	return "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data), nil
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

// PickEyeImage abre el selector nativo y guarda la imagen solo para ese panel.
// Cancelar deja la imagen actual intacta.
func (b *Bridge) PickEyeImage(panel string) EyeImageInfo {
	key, _ := eyePanel(panel)
	if app == nil {
		return b.EyeImage(key)
	}
	title := "Elegir imagen del ojo derecho (recomendado 276x176)"
	if key == "left" {
		title = "Elegir imagen del ojo izquierdo (recomendado 276x176)"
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
	if _, err := eyeDataURL(path); err != nil {
		info := b.EyeImage(key)
		info.Error = err.Error()
		return info
	}
	s := settings.Load()
	if s.EyeImages == nil {
		s.EyeImages = map[string]string{}
	}
	s.EyeImages[key] = path
	settings.Save(s)
	return b.EyeImage(key)
}

// ResetEyeImage vuelve a la imagen predeterminada del panel.
func (b *Bridge) ResetEyeImage(panel string) EyeImageInfo {
	key, _ := eyePanel(panel)
	s := settings.Load()
	if s.EyeImages != nil {
		if _, ok := s.EyeImages[key]; ok {
			delete(s.EyeImages, key)
			settings.Save(s)
		}
	}
	return b.EyeImage(key)
}
