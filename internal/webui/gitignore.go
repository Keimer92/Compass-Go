package webui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"compass/internal/aigitignore"
	"compass/internal/project"
	"compass/internal/settings"
	"compass/internal/tasks"
)

// GitignorePreview es lo que el modal muestra antes de escribir nada: el
// .gitignore actual, el propuesto, las reglas nuevas y las que se descartaron
// por seguridad.
type GitignorePreview struct {
	Existing string                 `json:"existing"`
	Proposed string                 `json:"proposed"`
	Added    []string               `json:"added"`
	Rejected []aigitignore.Rejected `json:"rejected"`
	Model    string                 `json:"model"`
}

// PreviewGitignoreAI pide a OpenRouter reglas extra para el proyecto activo y
// devuelve el resultado SIN tocar el disco. El usuario decide en el modal si
// lo aplica.
//
// La plantilla estatica del tipo de proyecto siempre es la base: la IA solo
// puede anadir reglas, nunca quitar las que ya existen ni las del fichero.
func (b *Bridge) PreviewGitignoreAI() (GitignorePreview, error) {
	dir := b.projectDir()
	if strings.TrimSpace(dir) == "" {
		return GitignorePreview{}, errors.New("no hay proyecto activo")
	}
	cfg := settings.Load()
	if !cfg.AIGitignore {
		return GitignorePreview{}, errors.New("la generación de .gitignore con IA está desactivada: actívala en Ajustes de Git")
	}
	if strings.TrimSpace(cfg.OpenRouterAPIKey) == "" {
		return GitignorePreview{}, errors.New("falta la API key de OpenRouter: añádela en Ajustes de Git")
	}
	model := strings.TrimSpace(cfg.OpenRouterModel)
	if model == "" {
		// Igual que el commit: sin modelo elegido se usa el gratuito mas rapido.
		if opts := b.ListModels(); len(opts) > 0 {
			model = opts[0].ID
		}
	}
	if model == "" {
		return GitignorePreview{}, errors.New("falta el modelo de OpenRouter: elige uno en Ajustes de Git")
	}

	pt, ok := project.ClassifyDir(dir)
	if !ok {
		pt = project.TypeGo
	}
	existing := readProjectGitignore(dir)

	ctx, cancel := context.WithCancel(context.Background())
	key := commitKey(dir)
	b.gitignoreMu.Lock()
	if b.gitignoreRuns == nil {
		b.gitignoreRuns = map[string]*commitRun{}
	}
	if prev := b.gitignoreRuns[key]; prev != nil {
		prev.cancel() // una generacion anterior del MISMO proyecto que quedo colgada
	}
	b.gitignoreSeq++
	run := &commitRun{id: b.gitignoreSeq, cancel: cancel}
	b.gitignoreRuns[key] = run
	b.gitignoreMu.Unlock()
	defer func() {
		cancel()
		b.gitignoreMu.Lock()
		if cur := b.gitignoreRuns[key]; cur != nil && cur.id == run.id {
			delete(b.gitignoreRuns, key)
		}
		b.gitignoreMu.Unlock()
	}()

	res, err := aigitignore.Generate(ctx, dir, aigitignore.Config{
		Endpoint: cfg.OpenRouterEndpoint,
		APIKey:   cfg.OpenRouterAPIKey,
		Model:    model,
		Label:    pt.Label(),
	}, existing)
	if err != nil {
		if ctx.Err() != nil {
			return GitignorePreview{}, errors.New("generación cancelada")
		}
		return GitignorePreview{}, err
	}
	// La plantilla tambien cuenta: repetir una regla que ya esta en ella no es
	// una regla nueva, aunque el .gitignore del proyecto no exista aun.
	base := existing
	if strings.TrimSpace(base) == "" {
		base = tasks.GitignoreForType(pt)
	}
	rules := aigitignore.FilterNew(base, res.Rules)
	return buildGitignorePreview(pt, existing, rules, res.Rejected, model), nil
}

// buildGitignorePreview compone el .gitignore propuesto: la base es el fichero
// actual o, si no hay, la plantilla del tipo; encima se anaden las reglas de la
// IA en su propio bloque. Es puro para poder probarlo sin red.
func buildGitignorePreview(pt project.ProjectType, existing string, rules []string, rejected []aigitignore.Rejected, model string) GitignorePreview {
	base := existing
	if strings.TrimSpace(base) == "" {
		base = tasks.GitignoreForType(pt)
	}
	proposed := tasks.MergeGitignoreRules(base, rules, tasks.AIMergeMarker)
	if rejected == nil {
		rejected = []aigitignore.Rejected{}
	}
	if rules == nil {
		rules = []string{}
	}
	return GitignorePreview{
		Existing: existing,
		Proposed: proposed,
		Added:    rules,
		Rejected: rejected,
		Model:    model,
	}
}

// ensureInitGitignore prepara el .gitignore antes del primer `git add` de un
// repo nuevo. Best-effort: si no se puede escribir, el init sigue igual.
func ensureInitGitignore(dir string) {
	pt, ok := project.ClassifyDir(dir)
	if !ok {
		pt = project.TypeGo
	}
	_, _ = tasks.EnsureGitignore(dir, pt)
}

// EnsureGitignore escribe la plantilla del tipo de proyecto en el .gitignore
// activo, sin IA. Sustituye a la antigua accion del menu contextual: la card
// Git es ahora el unico sitio donde se gestiona el .gitignore.
func (b *Bridge) EnsureGitignore() (string, error) {
	dir := b.projectDir()
	if strings.TrimSpace(dir) == "" {
		return "", errors.New("no hay proyecto activo")
	}
	pt, ok := project.ClassifyDir(dir)
	if !ok {
		pt = project.TypeGo
	}
	changed, err := tasks.EnsureGitignore(dir, pt)
	if err != nil {
		return "", err
	}
	if !changed {
		return "El .gitignore ya está al día.", nil
	}
	// El Explorador lista los cambios de git: sin este aviso seguiria mostrando
	// el estado anterior hasta cambiar de pestaña.
	sig, conflict, _ := autoSig(dir)
	Emit("git:changed", map[string]any{
		"dir": dir, "changes": countSig(sig), "conflict": conflict,
	})
	return "Se actualizó el .gitignore con la plantilla del proyecto.", nil
}

// ApplyGitignoreAI escribe el contenido revisado en el .gitignore del proyecto
// activo. Antes guarda una copia en .gitignore.bak: la operacion es reversible
// aunque el preview se acepte por error.
func (b *Bridge) ApplyGitignoreAI(content string) error {
	dir := b.projectDir()
	if strings.TrimSpace(dir) == "" {
		return errors.New("no hay proyecto activo")
	}
	if strings.TrimSpace(content) == "" {
		return errors.New("el .gitignore propuesto está vacío")
	}
	if len(content) > 512*1024 {
		return errors.New("el .gitignore propuesto es demasiado grande")
	}
	path := filepath.Join(dir, ".gitignore")
	if data, err := os.ReadFile(path); err == nil {
		_ = os.WriteFile(path+".bak", data, 0o644)
	}
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("no se pudo escribir el .gitignore: %w", err)
	}
	// El Explorador lista los cambios de git: sin este aviso seguiria mostrando
	// el estado anterior hasta cambiar de pestaña.
	sig, conflict, _ := autoSig(dir)
	Emit("git:changed", map[string]any{
		"dir": dir, "changes": countSig(sig), "conflict": conflict,
	})
	return nil
}

// CancelGitignoreAI aborta la generacion en curso del proyecto activo. La
// llamada a PreviewGitignoreAI de ESE proyecto termina con "generación
// cancelada"; las de otros proyectos siguen intactas.
func (b *Bridge) CancelGitignoreAI() {
	key := commitKey(b.projectDir())
	b.gitignoreMu.Lock()
	run := b.gitignoreRuns[key]
	b.gitignoreMu.Unlock()
	if run != nil {
		run.cancel()
	}
}

// readProjectGitignore devuelve el contenido actual del .gitignore ("" si no
// existe o no se puede leer).
func readProjectGitignore(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		return ""
	}
	return string(data)
}
