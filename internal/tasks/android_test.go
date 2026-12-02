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
func TestGradlePropKotlinDslYClasico(t *testing.T) {
	dir := t.TempDir()
	gradle := filepath.Join(dir, "build.gradle.kts")
	body := `plugins { id("com.android.application") }
android {
    namespace = "com.ejemplo.app"
    defaultConfig {
        applicationId = "com.ejemplo.app"
    }
}
`
	if err := os.WriteFile(gradle, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := gradleProp([]string{gradle}, "applicationId"); got != "com.ejemplo.app" {
		t.Fatalf("applicationId = %q", got)
	}
	if got := gradleProp([]string{gradle}, "namespace"); got != "com.ejemplo.app" {
		t.Fatalf("namespace = %q", got)
	}
	groovy := filepath.Join(dir, "build.gradle")
	if err := os.WriteFile(groovy, []byte("applicationId 'otro.paquete'\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := gradleProp([]string{filepath.Join(dir, "no-existe"), groovy}, "applicationId"); got != "otro.paquete" {
		t.Fatalf("applicationId clásico = %q", got)
	}
}

func TestFlutterAppIdentityDesdeGradle(t *testing.T) {
	root := t.TempDir()
	app := filepath.Join(root, "android", "app")
	if err := os.MkdirAll(app, 0o755); err != nil {
		t.Fatal(err)
	}
	body := `android {
    namespace 'com.ejemplo.flutter'
    defaultConfig { applicationId "com.ejemplo.flutter" }
}`
	if err := os.WriteFile(filepath.Join(app, "build.gradle"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx := &project.ProjectContext{ScriptDir: root, ProjectType: project.TypeFlutter}
	pkg, activity := androidAppIdentity(ctx)
	if pkg != "com.ejemplo.flutter" || activity != "com.ejemplo.flutter.MainActivity" {
		t.Fatalf("identidad Flutter = %q / %q", pkg, activity)
	}
}

func TestKotlinAppIdentityDesdeGradle(t *testing.T) {
	root := t.TempDir()
	module := filepath.Join(root, "composeApp")
	src := filepath.Join(module, "src", "main", "java", "com", "ejemplo", "kotlinapp")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	body := `plugins { id("com.android.application") }
android {
    namespace = "com.ejemplo.kotlinapp"
}
`
	if err := os.WriteFile(filepath.Join(module, "build.gradle.kts"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "MainActivity.kt"),
		[]byte("package com.ejemplo.kotlinapp\nclass MainActivity : ComponentActivity()\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx := &project.ProjectContext{ScriptDir: root, ProjectType: project.TypeKotlin}
	pkg, activity := androidAppIdentity(ctx)
	if pkg != "com.ejemplo.kotlinapp" || activity != "com.ejemplo.kotlinapp.MainActivity" {
		t.Fatalf("identidad Kotlin = %q / %q", pkg, activity)
	}
}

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
