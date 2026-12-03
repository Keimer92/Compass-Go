package webui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"compass/internal/settings"
)

// BackgroundInfo describe el fondo activo y sus ajustes.
type BackgroundInfo struct {
	Src      string `json:"src"`
	Path     string `json:"path"`
	Scope    string `json:"scope"`
	Strength int    `json:"strength"`
	Blur     int    `json:"blur"`
	Error    string `json:"error,omitempty"`
}

// backgroundDir es la carpeta propia de Compass para el fondo. Igual que los
// ojos, se copia la imagen para no depender del archivo original.
func backgroundDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		return ""
	}
	return filepath.Join(base, "compass", "backgrounds")
}

func insideBackgroundDir(path string) bool {
	dir := backgroundDir()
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

// storeBackground copia la imagen a la carpeta de Compass y devuelve la ruta.
func storeBackground(src string) (string, error) {
	data, mimeType, err := readEye(src)
	if err != nil {
		return "", err
	}
	dir := backgroundDir()
	if dir == "" {
		return src, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("no se pudo crear la carpeta del fondo")
	}
	dest := filepath.Join(dir, "wallpaper"+eyeExt(src, mimeType))
	for _, ext := range eyeExts {
		if old := filepath.Join(dir, "wallpaper"+ext); old != dest {
			_ = os.Remove(old)
		}
	}
	if err := os.WriteFile(dest, data, 0o644); err != nil {
		return "", fmt.Errorf("no se pudo guardar la copia del fondo")
	}
	return dest, nil
}

// BackgroundImage devuelve el fondo activo y sus ajustes.
func (b *Bridge) BackgroundImage() BackgroundInfo {
	s := settings.Load()
	info := BackgroundInfo{
		Scope:    settings.NormalizeBackgroundScope(s.BackgroundScope),
		Strength: settings.ClampBackgroundStrength(s.BackgroundStrength),
		Blur:     settings.ClampBackgroundBlur(s.BackgroundBlur),
	}
	path := strings.TrimSpace(s.BackgroundPath)
	if path != "" && !insideBackgroundDir(path) {
		// Migra fondos guardados por versiones anteriores con la ruta
		// original: mover o borrar ese archivo ya no rompe la app.
		if stored, err := storeBackground(path); err == nil && stored != path {
			s.BackgroundPath = stored
			settings.Save(s)
			path = stored
		}
	}
	if path != "" {
		info.Path = path
		if src, err := eyeDataURL(path); err == nil {
			info.Src = src
			return info
		}
		info.Error = "No se pudo leer la imagen de fondo guardada."
	}
	return info
}

// PickBackground abre el selector, copia la imagen y la activa en toda la
// ventana si aun no habia un alcance elegido.
func (b *Bridge) PickBackground() BackgroundInfo {
	if app == nil {
		return b.BackgroundImage()
	}
	path, err := app.Dialog.OpenFile().
		SetTitle("Elegir imagen de fondo").
		CanChooseFiles(true).
		CanChooseDirectories(false).
		AddFilter("Imágenes", "*.png;*.jpg;*.jpeg;*.webp;*.gif;*.bmp;*.svg").
		PromptForSingleSelection()
	if err != nil || strings.TrimSpace(path) == "" {
		return b.BackgroundImage()
	}
	stored, err := storeBackground(path)
	if err != nil {
		info := b.BackgroundImage()
		info.Error = err.Error()
		return info
	}
	s := settings.Load()
	s.BackgroundPath = stored
	if settings.NormalizeBackgroundScope(s.BackgroundScope) == "none" {
		s.BackgroundScope = "window"
	}
	if s.BackgroundStrength <= 0 {
		s.BackgroundStrength = 45
	}
	settings.Save(s)
	return b.BackgroundImage()
}

// ResetBackground quita el fondo y borra la copia guardada.
func (b *Bridge) ResetBackground() BackgroundInfo {
	s := settings.Load()
	if path := strings.TrimSpace(s.BackgroundPath); path != "" && insideBackgroundDir(path) {
		_ = os.Remove(path)
	}
	s.BackgroundPath = ""
	s.BackgroundScope = "none"
	settings.Save(s)
	return b.BackgroundImage()
}
