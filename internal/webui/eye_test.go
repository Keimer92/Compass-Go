package webui

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"compass/internal/settings"
)

// 1x1 PNG transparente.
const tinyPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="

func TestEyeImageDefaultsPerPanel(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	b := &Bridge{}

	left := b.EyeImage("left")
	right := b.EyeImage("right")
	if !left.Default || !right.Default {
		t.Fatalf("sin imagen guardada ambos paneles deben usar la predeterminada: %+v %+v", left, right)
	}
	if !strings.HasPrefix(left.Src, "data:image/svg+xml;base64,") {
		t.Fatalf("src inesperado en el panel izquierdo: %.40s", left.Src)
	}
	if left.Src == right.Src {
		t.Fatal("cada panel debe tener su propia imagen predeterminada")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(left.Src, "data:image/svg+xml;base64,"))
	if err != nil {
		t.Fatalf("base64 invalido: %v", err)
	}
	if !strings.Contains(string(raw), "Rinnegan") {
		t.Fatal("el panel izquierdo deberia usar el Rinnegan")
	}
}

func TestEyeImageCustomIsCopiedPerPanelAndResets(t *testing.T) {
	local := t.TempDir()
	t.Setenv("LOCALAPPDATA", local)
	dir := t.TempDir()
	png, err := base64.StdEncoding.DecodeString(tinyPNG)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "mi-ojo.png")
	if err := os.WriteFile(path, png, 0o644); err != nil {
		t.Fatal(err)
	}

	s := settings.Load()
	s.EyeImages = map[string]string{"left": path}
	settings.Save(s)

	b := &Bridge{}
	left := b.EyeImage("left")
	if left.Default {
		t.Fatalf("el panel izquierdo deberia usar la imagen elegida: %+v", left)
	}
	if left.Path == path || !insideEyeDir(left.Path) {
		t.Fatalf("la imagen deberia copiarse a la carpeta de Compass, got %q", left.Path)
	}
	if !strings.HasPrefix(left.Src, "data:image/png;base64,") {
		t.Fatalf("src inesperado: %.40s", left.Src)
	}
	if right := b.EyeImage("right"); !right.Default {
		t.Fatal("cambiar el ojo izquierdo no debe tocar el derecho")
	}

	reset := b.ResetEyeImage("left")
	if !reset.Default || reset.Path != "" {
		t.Fatalf("reset debe volver a la imagen embebida: %+v", reset)
	}
	if settings.Load().EyeImages != nil {
		t.Fatal("reset debe borrar la entrada guardada")
	}
	if _, err := os.Stat(left.Path); !os.IsNotExist(err) {
		t.Errorf("reset deberia borrar la copia guardada: %v", err)
	}
}

// La copia debe sobrevivir a que el usuario mueva o borre el original.
func TestEyeImageCopySurvivesOriginalDeletion(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	dir := t.TempDir()
	png, err := base64.StdEncoding.DecodeString(tinyPNG)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "original.png")
	if err := os.WriteFile(path, png, 0o644); err != nil {
		t.Fatal(err)
	}

	s := settings.Load()
	s.EyeImages = map[string]string{"right": path}
	settings.Save(s)

	b := &Bridge{}
	if got := b.EyeImage("right"); got.Default {
		t.Fatalf("la primera lectura deberia migrar la copia: %+v", got)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	got := b.EyeImage("right")
	if got.Default || got.Src == "" || got.Error != "" {
		t.Fatalf("la copia deberia seguir disponible tras borrar el original: %+v", got)
	}
}

func TestEyeImageUnreadableFallsBackWithError(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	dir := t.TempDir()
	path := filepath.Join(dir, "nota.txt")
	if err := os.WriteFile(path, []byte("no soy una imagen"), 0o644); err != nil {
		t.Fatal(err)
	}

	s := settings.Load()
	s.EyeImages = map[string]string{"right": path}
	settings.Save(s)

	got := (&Bridge{}).EyeImage("right")
	if !got.Default || got.Error == "" {
		t.Fatalf("un archivo invalido debe caer en la predeterminada con aviso: %+v", got)
	}
}
