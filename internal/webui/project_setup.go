package webui

import (
	"fmt"
	"strings"

	"compass/internal/context"
	"compass/internal/project"
	"compass/internal/tasks"
)

// projectSetupChange describe lo que tuvo que añadir el arranque automático.
type projectSetupChange struct {
	Context   bool
	Gitignore bool
}

// ensureProjectSetup deja un proyecto soportado con las dos piezas que Compass
// espera encontrar en él: el bloque de contexto IA en AGENTS.md y la plantilla
// estática de .gitignore del tipo de proyecto. Ambas operaciones son
// idempotentes y conservan el contenido que ya tuviera el usuario. Los
// directorios que Compass no clasifica se dejan intactos.
func ensureProjectSetup(dir string) (projectSetupChange, error) {
	var out projectSetupChange
	if strings.TrimSpace(dir) == "" {
		return out, nil
	}
	pt, ok := project.ClassifyDir(dir)
	if !ok {
		return out, nil
	}

	changed, err := context.Install(dir)
	if err != nil {
		return out, fmt.Errorf("contexto IA: %w", err)
	}
	out.Context = changed

	changed, err = tasks.EnsureGitignore(dir, pt)
	if err != nil {
		return out, fmt.Errorf("plantilla .gitignore: %w", err)
	}
	out.Gitignore = changed
	return out, nil
}

// setupProjectAsync aplica ensureProjectSetup fuera del hilo de la UI. Es
// best-effort: si el directorio no se puede escribir, el proyecto sigue
// abriéndose con normalidad. El .gitignore cambia el estado de git, así que se
// avisa al panel para que no muestre una lista obsoleta.
func (b *Bridge) setupProjectAsync(dir string) {
	if strings.TrimSpace(dir) == "" {
		return
	}
	go func() {
		res, err := ensureProjectSetup(dir)
		if err != nil || !res.Gitignore {
			return
		}
		sig, conflict, _ := autoSig(dir)
		Emit("git:changed", map[string]any{
			"dir": dir, "changes": countSig(sig), "conflict": conflict,
		})
	}()
}
