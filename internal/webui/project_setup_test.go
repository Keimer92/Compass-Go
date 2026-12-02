package webui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureProjectSetupInstallsContextAndGitignore(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pubspec.yaml"), []byte("name: demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := ensureProjectSetup(dir)
	if err != nil || !res.Context || !res.Gitignore {
		t.Fatalf("ensureProjectSetup = %+v, %v; esperaba ambos cambios", res, err)
	}
	agents, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(agents), "compass-go:begin") || !strings.Contains(string(agents), "Compass Go") {
		t.Error("AGENTS.md no contiene el bloque de contexto IA")
	}
	ignore, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ignore), ".dart_tool/") {
		t.Error(".gitignore no contiene la plantilla de Flutter")
	}

	// Segunda llamada: nada que añadir y ningún archivo reescrito.
	beforeAgents, _ := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	beforeIgnore, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	res, err = ensureProjectSetup(dir)
	if err != nil || res.Context || res.Gitignore {
		t.Fatalf("ensureProjectSetup idempotente = %+v, %v; esperaba sin cambios", res, err)
	}
	afterAgents, _ := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	afterIgnore, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if string(beforeAgents) != string(afterAgents) || string(beforeIgnore) != string(afterIgnore) {
		t.Error("la segunda llamada modificó archivos que ya estaban al día")
	}
}

func TestEnsureProjectSetupPreservesExistingContent(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module demo\n\ngo 1.23\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	const userDoc = "# Mi proyecto\n\nInstrucciones del equipo.\n"
	if err := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte(userDoc), 0o644); err != nil {
		t.Fatal(err)
	}
	const userIgnore = "# Reglas propias\nmi-archivo.txt\n"
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(userIgnore), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := ensureProjectSetup(dir); err != nil {
		t.Fatal(err)
	}
	agents, _ := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if !strings.Contains(string(agents), userDoc) {
		t.Error("se perdió el texto del usuario en AGENTS.md")
	}
	ignore, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if !strings.Contains(string(ignore), userIgnore) || !strings.Contains(string(ignore), "*.exe") {
		t.Error("la plantilla borró reglas propias o no añadió las del tipo Go")
	}
}

func TestEnsureProjectSetupSkipsUnsupportedDir(t *testing.T) {
	dir := t.TempDir()
	res, err := ensureProjectSetup(dir)
	if err != nil || res.Context || res.Gitignore {
		t.Fatalf("ensureProjectSetup = %+v, %v; esperaba no hacer nada", res, err)
	}
	for _, name := range []string{"AGENTS.md", ".gitignore"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("se creó %s en un directorio no soportado", name)
		}
	}
}
