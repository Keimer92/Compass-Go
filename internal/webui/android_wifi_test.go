package webui

import (
	"path/filepath"
	"testing"

	"compass/internal/project"
)

// TestAndroidCtxWithoutProject: el panel Android no debe quedar inactivo solo
// porque no haya un proyecto abierto: emparejar/conectar son globales a adb.
func TestAndroidCtxWithoutProject(t *testing.T) {
	sdk := t.TempDir()
	t.Setenv("ANDROID_HOME", sdk)
	t.Setenv("ANDROID_SDK_ROOT", sdk)

	b := &Bridge{}
	ctx := b.androidCtx()
	if ctx == nil {
		t.Fatal("androidCtx devolvió nil sin proyecto activo")
	}
	want := filepath.Join(sdk, "platform-tools", "adb.exe")
	if ctx.AdbPath != want {
		t.Fatalf("AdbPath = %q, quiere %q", ctx.AdbPath, want)
	}
}

func TestAndroidCtxPrefersActiveProject(t *testing.T) {
	active := &project.ProjectContext{AdbPath: "adb-activo"}
	b := &Bridge{ctx: active}
	if got := b.androidCtx(); got != active {
		t.Fatalf("androidCtx no devolvió el contexto activo: %+v", got)
	}
}

func TestGlobalAdbPathFallsBackToPath(t *testing.T) {
	t.Setenv("ANDROID_HOME", "")
	t.Setenv("ANDROID_SDK_ROOT", "")
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	if got := project.GlobalAdbPath(); got != "adb" {
		t.Fatalf("GlobalAdbPath = %q, quiere adb", got)
	}
}
