package tasks

// globals.go despacha las tareas globales (no dependen de un proyecto): menú
// contextual de Windows, OpenCode y las herramientas de vibe coding. Equivalente
// de src/main.rs::run_global_task.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"compass/internal/context"
)

// RunGlobalTask ejecuta una tarea global por su nombre. Devuelve error si la
// tarea no es global o no está implementada.
func RunGlobalTask(task string) error {
	switch task {
	// ── Menú contextual de Windows ──
	case "context-menu":
		return contextMenuToggle()
	case "context-menu-install":
		return contextMenuInstall()
	case "context-menu-uninstall":
		return contextMenuUninstall()

	// ── Bloque de contexto para agentes de IA ──
	case "context-doc-install":
		return contextDoc(true)
	case "context-doc-uninstall":
		return contextDoc(false)

	// ── OpenCode ──
	// `opencode` (a secas) abre el menu interactivo, igual que en Rust.
	case "opencode":
		return contextMenuToggle()
	case "opencode-install":
		return installOpencode()
	case "opencode-uninstall":
		return uninstallOpencode()

	// ── Herramientas de vibe coding (instalan/desinstalan la cascada) ──
	case "cline-install":
		return installCline()
	case "cline-uninstall":
		return uninstallCline()
	case "kilo-install":
		return installKilo()
	case "kilo-uninstall":
		return uninstallKilo()
	case "antigravity-install":
		return installAntigravity()
	case "antigravity-uninstall":
		return uninstallAntigravity()
	case "vibe-setup":
		// Flujo completo del instalador: detectar/instalar CLIs y montar la
		// cascada (equivale a context_menu::setup).
		return ContextMenuSetup()
	}
	return &globalTaskError{task: task}
}

// IsGlobalTask indica si la tarea es global (no necesita un proyecto).
func IsGlobalTask(task string) bool {
	switch {
	case strings.HasPrefix(task, "context-menu"),
		strings.HasPrefix(task, "context-doc"),
		strings.HasPrefix(task, "opencode"),
		strings.HasPrefix(task, "cline"),
		strings.HasPrefix(task, "kilo"),
		strings.HasPrefix(task, "antigravity"),
		strings.HasPrefix(task, "vibe"):
		return true
	}
	return false
}

// contextDoc instala o quita el bloque "Compass Go" en el AGENTS.md del
// directorio actual. Se invoca con --task desde la raíz de un proyecto.
func contextDoc(install bool) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	changed, err := func() (bool, error) {
		if install {
			return context.Install(dir)
		}
		return context.Remove(dir)
	}()
	if err != nil {
		return err
	}
	if changed {
		if install {
			fmt.Printf("[OK] Bloque Compass Go instalado en %s\n", filepath.Join(dir, "AGENTS.md"))
		} else {
			fmt.Printf("[OK] Bloque Compass Go eliminado de %s\n", filepath.Join(dir, "AGENTS.md"))
		}
	} else {
		fmt.Println("[INFO] El bloque Compass Go ya estaba en el estado solicitado.")
	}
	return nil
}

type globalTaskError struct{ task string }

func (e *globalTaskError) Error() string {
	return "tarea global desconocida: '" + e.task + "'"
}
