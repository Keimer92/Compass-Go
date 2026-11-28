// Package aigitignore pide a OpenRouter reglas extra de .gitignore para un
// proyecto concreto y las valida antes de dejarlas tocar el disco.
//
// La IA solo ve la evidencia que se le envia (arbol de dos niveles, ficheros
// clave y el .gitignore actual), asi que puede inventar rutas o proponer
// patrones que oculten codigo fuente. Todo lo que devuelve pasa por Validate:
// las reglas dudosas se descartan con un motivo y nunca se escriben.
//
// Las plantillas estaticas de internal/tasks siguen siendo la base; esto solo
// anade reglas que la plantilla no cubre (proyectos mixtos, monorepos).
package aigitignore

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"compass/internal/openrouter"
)

// Config son los datos de OpenRouter que ya viven en los ajustes globales.
type Config struct {
	Endpoint string
	APIKey   string
	Model    string
	// Label es el tipo de proyecto legible ("Go + Wails v3", "Tauri", ...).
	Label string
}

// Rejected es una regla propuesta que no paso la validacion.
type Rejected struct {
	Rule   string `json:"rule"`
	Reason string `json:"reason"`
}

// Result es lo que se puede anadir al .gitignore.
type Result struct {
	Rules    []string   `json:"rules"`
	Rejected []Rejected `json:"rejected"`
}

// maxRules acota el ruido: una lista enorme no aporta y es mas dificil de
// revisar en el modal.
const maxRules = 40

// Generate consulta a OpenRouter y devuelve las reglas aceptadas.
//
// existing es el contenido actual del .gitignore ("" si no hay): sirve para no
// repetir reglas y para que el modelo sepa que ya esta cubierto.
func Generate(ctx context.Context, dir string, cfg Config, existing string) (Result, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return Result{}, fmt.Errorf("falta la API key de OpenRouter")
	}
	if strings.TrimSpace(cfg.Model) == "" {
		return Result{}, fmt.Errorf("falta el modelo de OpenRouter")
	}
	prompt := buildPrompt(cfg.Label, Evidence(dir), existing)
	text, err := openrouter.Chat(ctx, cfg.Endpoint, cfg.APIKey, cfg.Model, prompt)
	if err != nil {
		return Result{}, err
	}
	rules := ParseRules(text)
	accepted, rejected := Validate(dir, rules, existing)
	return Result{Rules: accepted, Rejected: rejected}, nil
}

// evidenceSkipTop son carpetas que no aportan nada al modelo (el contenido de
// .git es enorme y no describe el proyecto).
var evidenceSkipTop = map[string]bool{".git": true, ".hg": true, ".svn": true}

// evidenceSkipSub evita expandir carpetas generadas o de dependencias: su
// nombre ya lo dice todo y expandirlas llena el prompt de ruido.
var evidenceSkipSub = map[string]bool{
	"node_modules": true, ".git": true, "dist": true, "build": true, "target": true,
	".gradle": true, ".dart_tool": true, ".next": true, ".nuxt": true, ".venv": true,
	"venv": true, "__pycache__": true, "coverage": true, "bin": true, "obj": true,
	"out": true, ".task": true, ".idea": true, ".vscode": true, "Pods": true,
	"ephemeral": true, ".kotlin": true, ".cxx": true, ".expo": true,
}

const (
	evidenceMaxRoots = 60
	evidenceMaxSubs  = 8
)

// Evidence describe el arbol de la carpeta en dos niveles. Es lo unico que el
// modelo sabe del repositorio, asi que se limita a nombres relativos: nunca
// rutas absolutas ni contenido de ficheros.
func Evidence(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("Repository tree (relative to the repo root, 2 levels):\n")
	roots := 0
	for _, e := range entries {
		name := e.Name()
		if evidenceSkipTop[name] {
			continue
		}
		if roots >= evidenceMaxRoots {
			b.WriteString("- ... (more entries omitted)\n")
			break
		}
		roots++
		if !e.IsDir() {
			b.WriteString("- " + name + "\n")
			continue
		}
		b.WriteString("- " + name + "/\n")
		if evidenceSkipSub[name] {
			continue
		}
		subs, err := os.ReadDir(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		shown := 0
		for _, s := range subs {
			if shown >= evidenceMaxSubs {
				b.WriteString("  - ...\n")
				break
			}
			shown++
			if s.IsDir() {
				b.WriteString("  - " + s.Name() + "/\n")
			} else {
				b.WriteString("  - " + s.Name() + "\n")
			}
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// buildPrompt arma la peticion. Las reglas son deliberadamente estrictas: el
// formato se parsea linea a linea y cualquier prosa se convertiria en una
// regla invalida.
func buildPrompt(label, evidence, existing string) string {
	if strings.TrimSpace(label) == "" {
		label = "unknown"
	}
	if strings.TrimSpace(existing) == "" {
		existing = "(none)"
	}
	if strings.TrimSpace(evidence) == "" {
		evidence = "(could not read the directory)"
	}
	return "You write extra .gitignore rules for one repository.\n\n" +
		"Project type: " + label + "\n\n" +
		evidence + "\n\n" +
		"Current .gitignore:\n" + existing + "\n\n" +
		"Reply with the missing rules only, one per line.\n\n" +
		"Rules:\n" +
		"- Output nothing except the rules: no markdown, no code fences, no numbering, no explanations.\n" +
		"- Only add rules that the current .gitignore does not already contain.\n" +
		"- Never ignore source code, manifests, lockfiles, configuration or tests.\n" +
		"- Never output a bare wildcard such as *, **, **/*, /* or /.\n" +
		"- Never ignore a top-level source directory (src/, app/, lib/, cmd/, internal/, crates/, frontend/, android/, ios/, assets/).\n" +
		"- Prefer concrete paths that appear in the tree: build output, caches, local env files, OS and IDE junk.\n" +
		"- Use forward slashes and paths relative to the repository root.\n" +
		"- At most 25 rules."
}

var (
	// Fences y vinetas de markdown que algunos modelos anaden aunque se les
	// prohiba. Se quitan para no convertirlas en reglas.
	bulletRe = regexp.MustCompile(`^(?:[-*+]\s+|\d+[.)]\s+)(.+)$`)
	// Extensiones de codigo fuente que nunca se aceptan como comodin global
	// (`*.go`, `*.ts`, ...): ocultarian el proyecto entero.
	bareSourceExtRe = regexp.MustCompile(`(?i)^\*\.(` + strings.Join([]string{
		"go", "ts", "tsx", "js", "jsx", "mjs", "cjs", "svelte", "vue", "dart",
		"kt", "kts", "java", "rs", "py", "pyw", "cs", "c", "h", "cc", "cpp",
		"cxx", "hpp", "hh", "swift", "m", "mm", "rb", "php", "html", "htm",
		"css", "scss", "sass", "less", "json", "jsonc", "toml", "yaml", "yml",
		"xml", "md", "sql", "sh", "bat", "ps1", "psd1", "lock", "mod", "sum",
		"csproj", "sln", "xaml", "plist", "pbxproj", "gradle", "properties",
	}, "|") + `)$`)
)

// ParseRules limpia la respuesta del modelo y devuelve reglas candidatas.
func ParseRules(text string) []string {
	var out []string
	seen := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		l := strings.TrimSpace(line)
		if l == "" || strings.HasPrefix(l, "```") || strings.HasPrefix(l, "#") {
			continue
		}
		if m := bulletRe.FindStringSubmatch(l); m != nil {
			l = strings.TrimSpace(m[1])
		}
		l = strings.Trim(strings.TrimSpace(l), "`'\"")
		l = strings.TrimSpace(l)
		if l == "" || l == "#" {
			continue
		}
		// Comentario pegado al final ("dist/  # build output"): git solo
		// reconoce # al principio de linea, asi que se recorta.
		if i := strings.Index(l, "  #"); i > 0 {
			l = strings.TrimSpace(l[:i])
		}
		if !strings.HasPrefix(l, "!") {
			l = strings.ReplaceAll(l, "\\", "/")
		}
		if seen[l] {
			continue
		}
		seen[l] = true
		out = append(out, l)
	}
	return out
}

// bareWildcards ocultarian el repositorio completo.
var bareWildcards = map[string]bool{
	"*": true, "/*": true, "/**": true, "**": true, "**/*": true,
	"**/**": true, "/": true, "**/*/**": true,
}

// sourceDirs son raices de codigo: ignorarlas dejaria el proyecto vacio.
var sourceDirs = map[string]bool{
	"src": true, "source": true, "sources": true, "app": true, "lib": true,
	"libs": true, "cmd": true, "internal": true, "pkg": true, "crates": true,
	"frontend": true, "backend": true, "server": true, "client": true,
	"web": true, "api": true, "core": true, "packages": true, "modules": true,
	"test": true, "tests": true, "docs": true, "assets": true, "public": true,
	"static": true, "resources": true, "templates": true, "migrations": true,
	"scripts": true, "functions": true, "android": true, "ios": true,
	"macos": true, "linux": true, "windows": true, "composeapp": true,
	"shared": true, "common": true, "mobile": true, "desktop": true,
}

// Validate separa las reglas aceptables de las que se descartan, con el motivo
// que se muestra en el modal de preview.
func Validate(dir string, rules []string, existing string) ([]string, []Rejected) {
	present := map[string]bool{}
	for _, line := range strings.Split(existing, "\n") {
		l := strings.TrimSpace(line)
		if l != "" && !strings.HasPrefix(l, "#") {
			present[l] = true
		}
	}
	var accepted []string
	var rejected []Rejected
	for _, rule := range rules {
		if len(accepted) >= maxRules {
			break
		}
		if present[rule] {
			continue // ya cubierta: ni se anade ni se reporta
		}
		if reason := rejectReason(dir, rule); reason != "" {
			rejected = append(rejected, Rejected{Rule: rule, Reason: reason})
			continue
		}
		present[rule] = true
		accepted = append(accepted, rule)
	}
	return accepted, rejected
}

// FilterNew descarta las reglas que ya aparecen en content. Se usa contra la
// plantilla del tipo de proyecto: si el modelo repite "node_modules/" y la
// plantilla ya la trae, no es una regla nueva y no debe anunciarse como tal.
func FilterNew(content string, rules []string) []string {
	present := map[string]bool{}
	for _, line := range strings.Split(content, "\n") {
		l := strings.TrimSpace(line)
		if l != "" && !strings.HasPrefix(l, "#") {
			present[l] = true
		}
	}
	out := make([]string, 0, len(rules))
	for _, rule := range rules {
		if !present[strings.TrimSpace(rule)] {
			out = append(out, rule)
		}
	}
	return out
}

func rejectReason(dir, rule string) string {
	if bareWildcards[rule] {
		return "un comodín global ocultaría todo el repositorio"
	}
	clean := strings.TrimSuffix(strings.TrimPrefix(rule, "/"), "/")
	if clean == "" {
		return "regla vacía"
	}
	if clean == ".git" || strings.HasPrefix(clean, ".git/") || clean == ".gitignore" {
		return "afectaría al propio control de versiones"
	}
	if bareSourceExtRe.MatchString(rule) {
		return "ignoraría archivos de código fuente"
	}
	if !strings.Contains(clean, "/") && !strings.ContainsAny(clean, "*?[") && sourceDirs[strings.ToLower(clean)] {
		return "ignoraría una carpeta de código fuente"
	}
	// Ruta concreta que ya existe: si es fuente, se descarta. Las rutas que
	// aun no existen (target/, dist/) se dejan pasar: las creara el build.
	if !strings.ContainsAny(clean, "*?[") {
		full := filepath.Join(dir, filepath.FromSlash(clean))
		if info, err := os.Stat(full); err == nil {
			if info.IsDir() {
				if containsSource(full, 2) {
					return "la carpeta contiene código fuente"
				}
			} else if isSourceExt(filepath.Ext(full)) {
				return "ignoraría un archivo de código fuente"
			}
		}
	}
	return ""
}

// sourceExts son extensiones de codigo o configuracion que nunca deben quedar
// fuera del control de versiones.
var sourceExts = map[string]bool{
	".go": true, ".ts": true, ".tsx": true, ".js": true, ".jsx": true,
	".mjs": true, ".cjs": true, ".svelte": true, ".vue": true, ".dart": true,
	".kt": true, ".kts": true, ".java": true, ".rs": true, ".py": true,
	".cs": true, ".c": true, ".h": true, ".cc": true, ".cpp": true,
	".hpp": true, ".swift": true, ".m": true, ".rb": true, ".php": true,
	".html": true, ".css": true, ".scss": true, ".json": true, ".toml": true,
	".yaml": true, ".yml": true, ".xml": true, ".md": true, ".sql": true,
	".sh": true, ".bat": true, ".ps1": true, ".lock": true, ".mod": true,
	".sum": true, ".gradle": true, ".csproj": true, ".sln": true, ".plist": true,
}

func isSourceExt(ext string) bool { return sourceExts[strings.ToLower(ext)] }

// containsSource indica si la carpeta tiene codigo fuente en hasta `depth`
// niveles. Se usa para rechazar reglas que ocultarian una carpeta entera
// (p. ej. "backend/" en un proyecto con backend/main.go).
func containsSource(dir string, depth int) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			if evidenceSkipSub[name] {
				continue
			}
			if depth > 1 && containsSource(filepath.Join(dir, name), depth-1) {
				return true
			}
			continue
		}
		if isSourceExt(filepath.Ext(name)) {
			return true
		}
	}
	return false
}
