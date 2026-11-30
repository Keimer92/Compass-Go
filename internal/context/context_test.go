package context

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallAndRemovePreserveUserText(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "AGENTS.md")
	original := "# Mi proyecto\n\nTexto del usuario.\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}

	changed, err := Install(dir)
	if err != nil || !changed {
		t.Fatalf("Install: changed=%v err=%v", changed, err)
	}
	data, _ := os.ReadFile(path)
	got := string(data)
	if !strings.Contains(got, original) {
		t.Error("Install borró texto del usuario")
	}
	if !strings.Contains(got, begin) || !strings.Contains(got, "AGENTS.md") {
		t.Error("falta el bloque de Compass")
	}

	// Segunda llamada: no debe duplicar.
	changed, err = Install(dir)
	if err != nil || changed {
		t.Fatalf("Install idempotente: changed=%v err=%v", changed, err)
	}
	data, _ = os.ReadFile(path)
	if strings.Count(string(data), begin) != 1 {
		t.Error("el bloque se duplicó")
	}

	changed, err = Remove(dir)
	if err != nil || !changed {
		t.Fatalf("Remove: changed=%v err=%v", changed, err)
	}
	data, _ = os.ReadFile(path)
	got = string(data)
	if strings.Contains(got, begin) || strings.Contains(got, "Compass Go (herramienta") {
		t.Error("Remove no quitó el bloque")
	}
	if !strings.Contains(got, "Texto del usuario.") {
		t.Error("Remove borró texto del usuario")
	}
}
