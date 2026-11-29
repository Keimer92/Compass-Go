package webui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"compass/internal/aigitignore"
	"compass/internal/project"
	"compass/internal/tasks"
)

// Un repo nuevo debe tener .gitignore antes del primer `git add`: si no, git
// intenta indexar build/android/.gradle (locks transitorios de Gradle) y falla.
func TestEnsureInitGitignoreEscribePlantillaAntesDelPrimerAdd(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module ejemplo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ensureInitGitignore(dir)
	data, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatalf("no se creo el .gitignore: %v", err)
	}
	for _, rule := range []string{"\n.gradle/\n", "\n.task/\n"} {
		if !strings.Contains(string(data), rule) {
			t.Errorf("el .gitignore inicial no incluye %q:\n%s", strings.TrimSpace(rule), data)
		}
	}
}

// Sin .gitignore previo la base es la plantilla del tipo y las reglas de la IA
// se anaden despues, en su propio bloque.
func TestBuildGitignorePreviewUsaPlantillaComoBase(t *testing.T) {
	p := buildGitignorePreview(project.TypeGo, "", []string{"src-tauri/target/"}, nil, "test/model")
	if !strings.Contains(p.Proposed, "\nnode_modules/\n") {
		t.Errorf("el propuesto no incluye la plantilla:\n%s", p.Proposed)
	}
	if !strings.Contains(p.Proposed, tasks.AIMergeMarker) {
		t.Errorf("falta el marcador de la IA:\n%s", p.Proposed)
	}
	if !strings.Contains(p.Proposed, "\nsrc-tauri/target/\n") {
		t.Errorf("falta la regla de la IA:\n%s", p.Proposed)
	}
	if len(p.Added) != 1 || p.Added[0] != "src-tauri/target/" {
		t.Errorf("Added = %#v", p.Added)
	}
	if p.Rejected == nil {
		t.Error("Rejected debe ser una lista vacia, no nil (el JSON seria null)")
	}
}

// El fichero existente manda: no se reescribe ni se duplican reglas.
func TestBuildGitignorePreviewConservaElExistente(t *testing.T) {
	existing := "# mio\nnode_modules/\n*.log\n"
	p := buildGitignorePreview(project.TypeGo, existing, []string{"node_modules/", "*.log", "coverage/"}, nil, "m")
	if !strings.HasPrefix(p.Proposed, existing) {
		t.Errorf("se perdio el contenido original:\n%s", p.Proposed)
	}
	if strings.Count(p.Proposed, "\nnode_modules/\n") != 1 {
		t.Errorf("node_modules/ duplicado:\n%s", p.Proposed)
	}
	if !strings.Contains(p.Proposed, "\ncoverage/\n") {
		t.Errorf("falta coverage/:\n%s", p.Proposed)
	}
}

// Sin reglas nuevas el propuesto es identico al existente: el boton Aplicar
// puede seguir pulsandose sin efectos raros.
func TestBuildGitignorePreviewSinReglas(t *testing.T) {
	existing := "# mio\n*.log\n"
	p := buildGitignorePreview(project.TypeGo, existing, nil, []aigitignore.Rejected{{Rule: "*", Reason: "todo"}}, "m")
	if p.Proposed != existing {
		t.Errorf("propuesto = %q, esperaba %q", p.Proposed, existing)
	}
	if len(p.Rejected) != 1 || p.Rejected[0].Rule != "*" {
		t.Errorf("Rejected = %#v", p.Rejected)
	}
}
