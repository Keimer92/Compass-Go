package tasks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"compass/internal/project"
)

// withAndroidRequireDevice deja settings.json en un LOCALAPPDATA temporal con
// la comprobacion de dispositivo en el valor pedido.
func withAndroidRequireDevice(t *testing.T, enabled bool) {
	t.Helper()
	base := t.TempDir()
	t.Setenv("LOCALAPPDATA", base)
	dir := filepath.Join(base, "compass")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	value := "false"
	if enabled {
		value = "true"
	}
	if err := os.WriteFile(filepath.Join(dir, "settings.json"),
		[]byte(`{"android_require_device":`+value+`}`), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Con la opcion apagada no se consulta adb: la tarea compila igual.
func TestRequireAndroidDevDeviceSeSaltaSiEstaDesactivado(t *testing.T) {
	withAndroidRequireDevice(t, false)
	ctx := &project.ProjectContext{AdbPath: filepath.Join(t.TempDir(), "adb-inexistente.exe")}
	if err := requireAndroidDevDevice(ctx); err != nil {
		t.Fatalf("con la comprobacion desactivada no debe mirar adb: %v", err)
	}
}

// Con la opcion encendida y sin adb disponible, la tarea se corta antes de
// compilar con un mensaje accionable.
func TestRequireAndroidDevDeviceFallaSinAdb(t *testing.T) {
	withAndroidRequireDevice(t, true)
	ctx := &project.ProjectContext{AdbPath: filepath.Join(t.TempDir(), "adb-inexistente.exe")}
	err := requireAndroidDevDevice(ctx)
	if err == nil {
		t.Fatal("sin adb deberia fallar")
	}
	if !strings.Contains(err.Error(), "adb") {
		t.Fatalf("el error deberia nombrar adb: %v", err)
	}
}
