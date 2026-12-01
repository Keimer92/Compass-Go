package tasks

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"compass/internal/shell"
)

// ChangelogFile es el archivo que el versionador mantiene en la raiz del
// proyecto: una seccion por version, con los commits desde la version anterior.
const ChangelogFile = "CHANGELOG.md"

const changelogHeader = `# 📓 Changelog

Todos los cambios notables de **@PROJECT@** se documentan en este archivo.

El formato sigue [Keep a Changelog](https://keepachangelog.com/es/1.1.0/) y el
versionado [SemVer](https://semver.org/lang/es/).
`

// changelogGroupDef es un grupo del changelog: titulo, emoji y los tipos de
// Conventional Commit que caen en el.
type changelogGroupDef struct {
	title string
	emoji string
}

// changelogGroups fija el orden de los grupos; los tipos desconocidos van a
// "Otros". Los titulos son los de Keep a Changelog en espanol.
var changelogGroups = []changelogGroupDef{
	{"Añadido", "✨"},
	{"Corregido", "🐛"},
	{"Cambiado", "♻️"},
	{"Rendimiento", "⚡"},
	{"Documentación", "📝"},
	{"Tests", "✅"},
	{"Compilación", "📦"},
	{"Integración continua", "🤖"},
	{"Estilo", "💅"},
	{"Mantenimiento", "🔧"},
	{"Revertido", "⏪"},
	{"Otros", "🔀"},
}

// changelogOrder son los titulos en orden, para recorrer el mapa de grupos.
var changelogOrder = func() []string {
	out := make([]string, len(changelogGroups))
	for i, g := range changelogGroups {
		out[i] = g.title
	}
	return out
}()

// changelogEmoji devuelve el emoji de un grupo (cadena vacia si no existe).
func changelogEmoji(title string) string {
	for _, g := range changelogGroups {
		if g.title == title {
			return g.emoji
		}
	}
	return ""
}

// reConventional separa `feat(scope)!: descripcion` en tipo, scope y texto.
var reConventional = regexp.MustCompile(`^([A-Za-z]+)(?:\(([^)]+)\))?!?:\s*(.+)$`)

// reANSI limpia los codigos de color que algunos commits arrastran de la
// consola donde se escribieron.
var reANSI = regexp.MustCompile("\x1b\\[[0-9;]*[A-Za-z]")

// changelogNow permite fijar la fecha en los tests.
var changelogNow = time.Now

type changelogCommit struct {
	group string
	scope string
	desc  string
	hash  string
}

// ChangelogResult describe lo que se hizo con el CHANGELOG.md del proyecto.
type ChangelogResult struct {
	Path      string
	Entries   int
	Created   bool
	Unchanged bool
}

// writeChangelog crea o actualiza CHANGELOG.md con la seccion de version.
// versionFiles son los archivos que acaba de reescribir el versionador: el
// ultimo commit que los toco marca donde empieza "la version anterior".
func writeChangelog(root, version string, versionFiles []string) (ChangelogResult, error) {
	path := filepath.Join(root, ChangelogFile)
	data, readErr := os.ReadFile(path)
	missing := readErr != nil && os.IsNotExist(readErr)
	if readErr != nil && !missing {
		return ChangelogResult{}, readErr
	}
	existing := string(data)

	// El propio CHANGELOG cuenta como marcador de version: si el commit del
	// versionado anterior no incluyo los archivos de version (auto-commit
	// desactivado), el changelog ya commiteado evita repetir sus commits.
	bases := make([]string, 0, len(versionFiles)+1)
	bases = append(bases, versionFiles...)
	bases = append(bases, path)
	commits := collectChangelogCommits(root, bases)
	section := changelogSection(version, changelogNow().Format("2006-01-02"), commits)
	merged := mergeChangelog(existing, version, section, changelogHeaderFor(filepath.Base(root)))

	res := ChangelogResult{Path: path, Entries: len(commits), Created: missing}
	if merged == existing {
		res.Unchanged = true
		return res, nil
	}
	if err := os.WriteFile(path, []byte(merged), 0644); err != nil {
		return res, fmt.Errorf("no se pudo escribir %s: %w", path, err)
	}
	return res, nil
}

// changelogHeaderFor pinta la cabecera con el nombre del proyecto.
func changelogHeaderFor(project string) string {
	project = strings.TrimSpace(project)
	if project == "" || project == "." || project == string(filepath.Separator) {
		project = "este proyecto"
	}
	return strings.ReplaceAll(changelogHeader, "@PROJECT@", project)
}

// changelogSection pinta el bloque de una version.
func changelogSection(version, date string, commits []changelogCommit) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## [%s] - %s\n\n", version, date)
	if len(commits) == 0 {
		b.WriteString("_Sin commits desde la version anterior._\n\n")
		return b.String()
	}
	groups := make(map[string][]changelogCommit, len(changelogOrder))
	for _, c := range commits {
		groups[c.group] = append(groups[c.group], c)
	}
	for _, title := range changelogOrder {
		items := groups[title]
		if len(items) == 0 {
			continue
		}
		fmt.Fprintf(&b, "### %s %s\n\n", changelogEmoji(title), title)
		for _, c := range items {
			b.WriteString(changelogBullet(c))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	return b.String()
}

func changelogBullet(c changelogCommit) string {
	if c.scope != "" {
		return fmt.Sprintf("- **%s** · %s (`%s`)", c.scope, c.desc, c.hash)
	}
	return fmt.Sprintf("- %s (`%s`)", c.desc, c.hash)
}

// mergeChangelog inserta la seccion nueva justo antes de la version mas
// reciente. Si esa version ya existia (se versiona dos veces el mismo numero),
// la seccion se reemplaza en lugar de duplicarse. header solo se usa al crear
// el archivo; un changelog existente conserva su cabecera.
func mergeChangelog(existing, version, section, header string) string {
	text := strings.ReplaceAll(existing, "\r\n", "\n")
	var out string
	start := versionSectionIndex(text, version)
	switch {
	case strings.TrimSpace(text) == "":
		out = header + "\n" + section
	case start >= 0:
		end := len(text)
		for _, idx := range sectionIndexes(text) {
			if idx > start {
				end = idx
				break
			}
		}
		out = text[:start] + section + text[end:]
	default:
		indexes := sectionIndexes(text)
		if len(indexes) == 0 {
			out = strings.TrimRight(text, "\n") + "\n\n" + section
		} else {
			out = text[:indexes[0]] + section + text[indexes[0]:]
		}
	}
	// Un unico salto final: asi reescribir la misma version no altera el archivo.
	return strings.TrimRight(out, "\n") + "\n"
}

// sectionIndexes devuelve el offset de cada linea que abre una seccion `## `.
func sectionIndexes(text string) []int {
	var out []int
	pos := 0
	for _, line := range strings.SplitAfter(text, "\n") {
		if strings.HasPrefix(line, "## ") {
			out = append(out, pos)
		}
		pos += len(line)
	}
	return out
}

func versionSectionIndex(text, version string) int {
	for _, idx := range sectionIndexes(text) {
		line := text[idx:]
		if i := strings.IndexByte(line, '\n'); i >= 0 {
			line = line[:i]
		}
		line = strings.TrimRight(line, " \t")
		for _, prefix := range []string{"## [" + version + "]", "## " + version} {
			if line == prefix || strings.HasPrefix(line, prefix+" ") {
				return idx
			}
		}
	}
	return -1
}

// collectChangelogCommits lee los commits desde el ultimo cambio de los
// archivos de version (es decir, desde el versionado anterior).
func collectChangelogCommits(root string, versionFiles []string) []changelogCommit {
	args := []string{"log", "--no-merges", "--pretty=format:%h%x09%s"}
	if base := lastVersionCommit(root, versionFiles); base != "" {
		args = append(args, base+"..HEAD")
	}
	out, err := shell.RunProgramCapture("git", args, root, nil)
	if err != nil && len(out) == 0 {
		return nil
	}
	var commits []changelogCommit
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		hash, subject, ok := strings.Cut(line, "\t")
		if !ok || strings.TrimSpace(subject) == "" {
			continue
		}
		c := parseChangelogCommit(hash, subject)
		if isAutoCommit(c) {
			continue
		}
		commits = append(commits, c)
	}
	return commits
}

func parseChangelogCommit(hash, subject string) changelogCommit {
	// Los mensajes con cuerpo pegado llegan con saltos de linea: se aplanan
	// antes de separar el prefijo convencional.
	flat := reANSI.ReplaceAllString(subject, "")
	flat = strings.Join(strings.Fields(flat), " ")
	c := changelogCommit{group: "Otros", desc: flat, hash: hash}
	m := reConventional.FindStringSubmatch(flat)
	if m == nil {
		c.desc = changelogDesc(flat)
		return c
	}
	c.group = changelogGroup(m[1])
	c.scope = m[2]
	c.desc = changelogDesc(m[3])
	return c
}

// isAutoCommit reconoce los commits que escribe el auto-commit de Compass: no
// describen nada y solo llenarian el changelog de ruido.
func isAutoCommit(c changelogCommit) bool {
	desc := strings.ToLower(c.desc)
	// "cambios automaticos" es el formato antiguo (en español); se sigue
	// filtrando para no ensuciar el historial de repos ya existentes.
	return strings.HasPrefix(desc, "auto-commit ") ||
		strings.HasPrefix(desc, "cambios automaticos ")
}

// changelogDesc deja una descripcion de una sola linea. Los commits escritos
// con `-m "asunto" -m "cuerpo"` sin linea en blanco llegan como un unico
// parrafo gigante; se corta en el primer " - " (el separador que usan los
// mensajes generados) y se limita la longitud para que la viñeta no ocupe
// media pantalla.
func changelogDesc(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if i := strings.Index(s, " - "); i > 0 && len(s) > 90 {
		s = s[:i]
	}
	r := []rune(s)
	if len(r) <= changelogMaxDesc {
		return s
	}
	r = r[:changelogMaxDesc]
	for i := len(r) - 1; i > changelogMaxDesc/3; i-- {
		if r[i] == ' ' {
			r = r[:i]
			break
		}
	}
	return strings.TrimRight(string(r), " ,.;:") + "…"
}

const changelogMaxDesc = 110

func changelogGroup(kind string) string {
	switch strings.ToLower(kind) {
	case "feat", "feature":
		return "Añadido"
	case "fix", "bugfix":
		return "Corregido"
	case "perf":
		return "Rendimiento"
	case "refactor":
		return "Cambiado"
	case "docs", "doc":
		return "Documentación"
	case "test", "tests":
		return "Tests"
	case "build":
		return "Compilación"
	case "ci":
		return "Integración continua"
	case "style":
		return "Estilo"
	case "chore":
		return "Mantenimiento"
	case "revert":
		return "Revertido"
	}
	return "Otros"
}

// lastVersionCommit devuelve el hash del ultimo commit que toco algun archivo
// de version. Cadena vacia si no hay historial o git no esta disponible.
func lastVersionCommit(root string, versionFiles []string) string {
	args := []string{"log", "-1", "--format=%H", "--"}
	paths := 0
	for _, f := range versionFiles {
		rel, err := filepath.Rel(root, f)
		if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
			continue
		}
		args = append(args, filepath.ToSlash(rel))
		paths++
	}
	if paths == 0 {
		return ""
	}
	out, err := shell.RunProgramCapture("git", args, root, nil)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// paths devuelve las rutas absolutas de los archivos del plan.
func (p *versionPlan) paths() []string {
	out := make([]string, len(p.files))
	for i, f := range p.files {
		out[i] = f.path
	}
	return out
}

// changelogNote resume para la GUI lo ocurrido con el CHANGELOG.
func changelogNote(res ChangelogResult, err error) string {
	if err != nil {
		return "CHANGELOG.md no se pudo actualizar: " + err.Error()
	}
	switch {
	case res.Unchanged:
		return fmt.Sprintf("CHANGELOG.md sin cambios (%d commits)", res.Entries)
	case res.Created:
		return fmt.Sprintf("CHANGELOG.md creado · %d commits", res.Entries)
	default:
		return fmt.Sprintf("CHANGELOG.md actualizado · %d commits", res.Entries)
	}
}
