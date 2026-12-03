package webui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"compass/internal/settings"
)

// Auto-commit por inactividad.
//
// El boton "Auto" de cada tarjeta de proyecto enciende un vigilante que mira
// `git status --porcelain` cada autoTickEvery. Viene ENCENDIDO por defecto en
// todo proyecto git del workspace; el usuario solo guarda las excepciones que
// apaga (settings.AutoCommitDisabled). La deteccion normal es instantanea
// (watch.go escucha el sistema de archivos); este sondeo es la red de
// seguridad por si se pierde un evento. Mientras la firma del estado no
// cambie, corre un reloj; cuando pasan los minutos configurados en Opciones
// (settings.AutoCommitIdleMin, 2 por defecto) sin ningun cambio nuevo, genera
// el mensaje (OpenRouter si hay API key; si no, un mensaje generico) y
// commitea. Nunca hace push: subir sigue siendo manual.
const autoTickEvery = 15 * time.Second

// autoIdle lee el umbral actual. Se consulta en cada pasada para que cambiar
// los minutos en Opciones surta efecto sin apagar y encender el boton.
func autoIdle() time.Duration {
	m := settings.Load().AutoCommitIdleMin
	if m < 1 {
		m = 2
	}
	return time.Duration(m) * time.Minute
}

// AutoCommitState describe el vigilante del proyecto activo para la UI.
type AutoCommitState struct {
	Enabled   bool   `json:"enabled"`
	IdleMin   int    `json:"idleMin"`
	Pending   bool   `json:"pending"` // hay cambios esperando el commit
	IdleSec   int    `json:"idleSec"` // segundos desde el ultimo cambio detectado
	Busy      bool   `json:"busy"`    // generando mensaje o commiteando
	LastMsg   string `json:"lastMsg"` // asunto del ultimo commit automatico
	LastError string `json:"lastError"`
}

// autoTrack es el estado del vigilante de UN proyecto.
type autoTrack struct {
	dir       string
	idle      time.Duration
	sig       string // ultima firma de `git status --porcelain`
	changedAt time.Time
	pending   bool
	busy      bool
	lastMsg   string
	lastErr   string
}

// SetAutoCommit activa o desactiva el commit automatico del proyecto activo.
func (b *Bridge) SetAutoCommit(enabled bool) error {
	return b.SetAutoCommitFor(b.projectDir(), enabled)
}

// SetAutoCommitFor activa o desactiva el commit automatico de un proyecto
// cualquiera del workspace: el toggle vive en la tarjeta de cada proyecto, no
// en el panel del proyecto activo.
//
// Al activarlo se siembra la firma actual, para que el reloj empiece a contar
// desde ese momento: cambios viejos no se commitean de golpe al pulsar Auto.
// El boton viene activado por defecto; apagarlo guarda una excepcion por
// proyecto en settings.AutoCommitDisabled para que el reinicio la respete.
func (b *Bridge) SetAutoCommitFor(dir string, enabled bool) error {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return errors.New("no hay proyecto activo")
	}
	if enabled {
		// Solo se pueden vigilar proyectos del workspace; si no, un toggle
		// dejaría un commit automático corriendo en una carpeta ajena.
		known := false
		b.mu.Lock()
		for _, p := range b.ws.Projects {
			if p != nil && commitKey(p.Path) == commitKey(dir) {
				dir = p.Path
				known = true
				break
			}
		}
		b.mu.Unlock()
		if !known {
			return errors.New("el directorio no está en el workspace")
		}
		out, err := runGit(dir, "rev-parse", "--is-inside-work-tree")
		if err != nil || strings.TrimSpace(out) != "true" {
			return errors.New("esta carpeta no es un repositorio git")
		}
	}

	persistAuto(dir, enabled)
	if !enabled {
		b.autoMu.Lock()
		delete(b.autoRuns, commitKey(dir))
		b.autoMu.Unlock()
		return nil
	}
	b.armAuto(dir)
	return nil
}

// armAuto arranca el vigilante de dir si no estaba ya corriendo, sin tocar la
// persistencia. Lo usan SetAutoCommit y resumeAuto.
func (b *Bridge) armAuto(dir string) {
	if dir == "" {
		return
	}
	key := commitKey(dir)
	b.autoMu.Lock()
	if b.autoRuns == nil {
		b.autoRuns = map[string]*autoTrack{}
	}
	if _, ok := b.autoRuns[key]; ok {
		b.autoMu.Unlock()
		return
	}
	sig, _, _ := autoSig(dir)
	b.autoRuns[key] = &autoTrack{
		dir:       dir,
		idle:      autoIdle(),
		sig:       sig,
		changedAt: time.Now(),
		pending:   strings.TrimSpace(sig) != "",
	}
	b.autoMu.Unlock()

	// El panel Git tambien se actualiza al instante para los proyectos con
	// Auto: el vigilante de archivos y el auto-commit comparten la firma.
	b.ensureWatch(dir)
	b.autoOnce.Do(func() { go b.autoLoop() })
}

// resumeAuto arma el vigilante de todos los proyectos git del workspace salvo
// los que el usuario apago explicitamente. Se llama al arrancar y al cambiar
// de proyecto: el modo Auto viene activado por defecto y debe sobrevivir a los
// reinicios sin que el usuario tenga que encenderlo proyecto por proyecto.
//
// Solo se consideran proyectos que siguen en el workspace: quitar un proyecto
// de la barra lateral no debe dejar un commit automatico corriendo en segundo
// plano para siempre. El llamador debe tener tomado b.mu.
func (b *Bridge) resumeAuto() {
	disabled := map[string]bool{}
	for _, dir := range settings.Load().AutoCommitDisabled {
		if strings.TrimSpace(dir) != "" {
			disabled[commitKey(dir)] = true
		}
	}
	for _, p := range b.ws.Projects {
		if p == nil || disabled[commitKey(p.Path)] {
			continue
		}
		if st, err := os.Stat(p.Path); err != nil || !st.IsDir() {
			continue
		}
		if out, err := runGit(p.Path, "rev-parse", "--is-inside-work-tree"); err != nil || strings.TrimSpace(out) != "true" {
			continue
		}
		b.armAuto(p.Path)
	}
}

// persistAuto guarda la excepcion: apagar Auto anade dir a la lista de
// proyectos desactivados; encenderlo lo quita. El resto del workspace sigue
// con Auto activado por defecto.
func persistAuto(dir string, enabled bool) {
	key := commitKey(dir)
	s := settings.Load()
	next := make([]string, 0, len(s.AutoCommitDisabled)+1)
	for _, p := range s.AutoCommitDisabled {
		if commitKey(p) != key {
			next = append(next, p)
		}
	}
	if !enabled {
		next = append(next, dir)
	}
	s.AutoCommitDisabled = next
	settings.Save(s)
}

// stopAuto apaga el vigilante de dir cuando el proyecto sale del workspace:
// nadie debe commitear en segundo plano. No toca la preferencia guardada, para
// que un proyecto reabierto conserve la eleccion del usuario.
func (b *Bridge) stopAuto(dir string) {
	b.autoMu.Lock()
	delete(b.autoRuns, commitKey(dir))
	b.autoMu.Unlock()
}

// AutoCommitStatus devuelve el estado del vigilante del proyecto activo.
func (b *Bridge) AutoCommitStatus() AutoCommitState {
	return b.AutoCommitStatusFor(b.projectDir())
}

// AutoCommitStatusFor devuelve el estado del vigilante de un proyecto, aunque
// no sea el activo. Lo consulta la barra lateral para pintar cada tarjeta.
func (b *Bridge) AutoCommitStatusFor(dir string) AutoCommitState {
	st := AutoCommitState{IdleMin: int(autoIdle() / time.Minute)}
	if strings.TrimSpace(dir) == "" {
		return st
	}
	b.autoMu.Lock()
	defer b.autoMu.Unlock()
	r := b.autoRuns[commitKey(dir)]
	if r == nil {
		return st
	}
	st.Enabled = true
	st.IdleMin = int(autoIdle() / time.Minute)
	st.Pending = r.pending
	st.Busy = r.busy
	st.LastMsg = r.lastMsg
	st.LastError = r.lastErr
	if r.pending && !r.changedAt.IsZero() {
		st.IdleSec = int(time.Since(r.changedAt).Seconds())
	}
	return st
}

func (b *Bridge) autoLoop() {
	t := time.NewTicker(autoTickEvery)
	defer t.Stop()
	for range t.C {
		b.autoTick()
	}
}

func (b *Bridge) autoTick() {
	b.autoMu.Lock()
	runs := make([]*autoTrack, 0, len(b.autoRuns))
	for _, r := range b.autoRuns {
		runs = append(runs, r)
	}
	b.autoMu.Unlock()
	for _, r := range runs {
		b.autoStep(r)
	}
}

func (b *Bridge) autoStep(r *autoTrack) {
	sig, conflict, changed := b.autoStepLocked(r)
	// El vigilante de archivos (watch.go) suele adelantarse; esto cubre el
	// caso de un evento perdido: la UI se entera igual en el siguiente tick.
	if changed {
		Emit("git:changed", map[string]any{
			"dir":      r.dir,
			"changes":  countSig(sig),
			"conflict": conflict,
		})
	}
}

// autoStepLocked hace una pasada del vigilante y devuelve la firma y si el
// arbol cambio respecto a la ultima vez. Debe llamarse sin autoMu tomado.
func (b *Bridge) autoStepLocked(r *autoTrack) (sig string, conflict, changed bool) {
	sig, conflict, err := autoSig(r.dir)
	idle := autoIdle()

	b.autoMu.Lock()
	defer b.autoMu.Unlock()
	// El umbral se refresca en cada pasada: cambiarlo en Opciones aplica al
	// siguiente tick sin reiniciar el vigilante.
	r.idle = idle
	if r.busy {
		return "", false, false
	}
	if err != nil && strings.TrimSpace(sig) == "" {
		r.lastErr = "git status: " + err.Error()
		return "", false, false
	}
	if strings.TrimSpace(sig) == "" {
		changed = r.sig != ""
		r.sig = ""
		r.changedAt = time.Time{}
		r.pending = false
		r.lastErr = ""
		return "", false, changed
	}
	// Cualquier cambio nuevo reinicia el reloj: el commit solo ocurre cuando
	// el arbol lleva un rato quieto, no a mitad de una edicion. La firma
	// incluye tamano y mtime de cada archivo, asi que volver a guardar un
	// archivo ya modificado tambien cuenta como actividad.
	if sig != r.sig {
		r.sig = sig
		r.changedAt = time.Now()
		r.pending = true
		r.lastErr = ""
		return sig, conflict, true
	}
	if r.changedAt.IsZero() {
		r.changedAt = time.Now()
		return "", false, false
	}
	if time.Since(r.changedAt) < r.idle {
		return "", false, false
	}
	if conflict {
		// Un arbol en conflicto no se commitea solo: se espera a que lo
		// resuelva el usuario y se reinicia el reloj para no repetir el aviso.
		r.lastErr = "hay conflictos sin resolver"
		r.changedAt = time.Now()
		return "", false, false
	}
	r.busy = true
	go b.autoCommit(r)
	return "", false, false
}

func (b *Bridge) autoCommit(r *autoTrack) {
	defer func() {
		b.autoMu.Lock()
		r.busy = false
		b.autoMu.Unlock()
	}()

	msg, err := b.GenerateCommit(r.dir)
	if err != nil || strings.TrimSpace(msg) == "" {
		// Sin OpenRouter configurado el commit sigue siendo util: se usa un
		// asunto generico con la fecha.
		msg = "chore: auto-commit " + time.Now().Format("2006-01-02 15:04")
	}
	out, cerr := b.Commit(r.dir, msg)

	b.autoMu.Lock()
	if cerr != nil {
		r.lastErr = cerr.Error()
		r.changedAt = time.Now()
	} else {
		r.lastErr = ""
		r.lastMsg = firstLine(msg)
		r.sig = ""
		r.changedAt = time.Time{}
		r.pending = false
	}
	b.autoMu.Unlock()

	// Un solo evento por intento: la UI muestra el toast de exito o de fallo
	// con el mismo nombre, sin necesidad de un segundo evento de error.
	Emit("git:auto", map[string]any{
		"dir": r.dir, "ok": cerr == nil,
		"message": firstLine(msg), "out": out, "error": r.lastErr,
	})
	// Tras un commit el arbol queda limpio y r.sig se reinicia: el vigilante ya
	// no ve diferencia y no emitiria git:changed, asi que el explorador seguia
	// mostrando los archivos commiteados hasta cambiar de pestaña. Se avisa aqui
	// (despues de git:auto, para que el aviso de cambios no duplique el toast).
	if cerr == nil {
		Emit("git:changed", map[string]any{
			"dir": r.dir, "changes": 0, "conflict": false,
		})
	}
}

// autoSig resume el estado del arbol para detectar actividad: codigos de
// `git status` MAS tamano y mtime de cada archivo cambiado. Solo los codigos no
// bastan: volver a editar un archivo ya modificado no cambia su "M" y el reloj
// seguia corriendo aunque el usuario estuviera escribiendo.
//
// Se usa `-z` para que git no entrecomille rutas con acentos o espacios; en
// ese formato un renombrado ocupa dos campos (ruta nueva y ruta original).
func autoSig(dir string) (sig string, conflict bool, err error) {
	raw, err := runGit(dir, "status", "--porcelain=v1", "-z", "-uall")
	if err != nil && strings.TrimSpace(raw) == "" {
		return "", false, err
	}
	var sb strings.Builder
	fields := strings.Split(raw, "\x00")
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		if len(f) < 4 {
			continue
		}
		code, path := f[:2], f[3:]
		if code[0] == 'R' || code[0] == 'C' {
			i++ // el siguiente campo es la ruta original
		}
		if isConflict(code) {
			conflict = true
		}
		sb.WriteString(code)
		sb.WriteByte(' ')
		sb.WriteString(path)
		if fi, statErr := os.Stat(filepath.Join(dir, path)); statErr == nil {
			fmt.Fprintf(&sb, "|%d|%d", fi.Size(), fi.ModTime().UnixNano())
		} else {
			// Borrados (o rutas que ya no existen): la firma es estable.
			sb.WriteString("|gone")
		}
		sb.WriteByte('\n')
	}
	return sb.String(), conflict, nil
}

// isConflict detecta los codigos de conflicto de `git status --porcelain`.
func isConflict(code string) bool {
	switch code {
	case "UU", "AA", "DD", "AU", "UA", "DU", "UD":
		return true
	}
	return false
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return strings.TrimSpace(s)
}
