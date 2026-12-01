package tasks

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseChangelogCommitGroupsConventionalTypes(t *testing.T) {
	cases := []struct {
		subject string
		group   string
		scope   string
		desc    string
	}{
		{"feat(git): añade push inteligente", "Añadido", "git", "añade push inteligente"},
		{"fix: corrige el scrollback", "Corregido", "", "corrige el scrollback"},
		{"fix(ui)!: rompe la API del panel", "Corregido", "ui", "rompe la API del panel"},
		{"perf: evita el parser de scrollback", "Rendimiento", "", "evita el parser de scrollback"},
		{"chore(deps): sube wails", "Mantenimiento", "deps", "sube wails"},
		{"mensaje sin convencion", "Otros", "", "mensaje sin convencion"},
	}
	for _, c := range cases {
		got := parseChangelogCommit("abc1234", c.subject)
		if got.group != c.group || got.scope != c.scope || got.desc != c.desc {
			t.Errorf("%q => %+v, esperaba group=%q scope=%q desc=%q", c.subject, got, c.group, c.scope, c.desc)
		}
		if got.hash != "abc1234" {
			t.Errorf("%q perdio el hash: %q", c.subject, got.hash)
		}
	}
}

func TestChangelogDescShortensLongSubjects(t *testing.T) {
	cases := []struct {
		name    string
		subject string
		want    string
	}{
		{
			name:    "corto sin tocar",
			subject: "feat(git): añade push inteligente",
			want:    "añade push inteligente",
		},
		{
			name:    "cuerpo pegado tras el asunto",
			subject: "feat(webui): add live system monitoring panel - App.svelte replaces the mascot with System - System.svelte displays CPU, RAM, GPU and disk usage every 2 s",
			want:    "add live system monitoring panel",
		},
		{
			name:    "saltos de linea colapsados",
			subject: "fix(ui): corrige el panel\n- limpia el estado\n- evita el parpadeo",
			want:    "corrige el panel - limpia el estado - evita el parpadeo",
		},
		{
			name:    "codigos ANSI de la consola",
			subject: "\x1b[0m feat(whatsapp): integra el motor canonico",
			want:    "integra el motor canonico",
		},
	}
	for _, c := range cases {
		if got := parseChangelogCommit("abc", c.subject).desc; got != c.want {
			t.Errorf("%s: %q => %q, esperaba %q", c.name, c.subject, got, c.want)
		}
	}

	long := "feat(tasks): " + strings.Repeat("palabra ", 40)
	got := changelogDesc(long)
	if len([]rune(got)) > changelogMaxDesc+1 {
		t.Errorf("no se recorto: %d runas", len([]rune(got)))
	}
	if !strings.HasSuffix(got, "…") {
		t.Errorf("falta el sufijo de recorte: %q", got)
	}
	if strings.HasSuffix(got, " …") {
		t.Errorf("dejo un espacio antes del recorte: %q", got)
	}
}

func TestIsAutoCommit(t *testing.T) {
	if !isAutoCommit(parseChangelogCommit("abc", "chore: auto-commit 2026-11-30 18:02")) {
		t.Error("el commit del auto-commit (ingles) deberia filtrarse")
	}
	if !isAutoCommit(parseChangelogCommit("abc", "chore: cambios automaticos 2026-11-30 18:02")) {
		t.Error("el commit del auto-commit (formato antiguo) deberia filtrarse")
	}
	if isAutoCommit(parseChangelogCommit("abc", "chore(deps): sube wails")) {
		t.Error("un chore normal no deberia filtrarse")
	}
	if isAutoCommit(parseChangelogCommit("abc", "cambios manuales en el instalador")) {
		t.Error("un commit que empieza por 'cambios' pero no es automatico no deberia filtrarse")
	}
}

func TestChangelogSectionOrdersGroupsAndKeepsEmptyState(t *testing.T) {
	commits := []changelogCommit{
		{group: "Corregido", desc: "arregla algo", hash: "bbb2222"},
		{group: "Añadido", scope: "git", desc: "añade algo", hash: "aaa1111"},
	}
	section := changelogSection("1.2.3", "2026-11-30", commits)

	if !strings.HasPrefix(section, "## [1.2.3] - 2026-11-30\n") {
		t.Fatalf("encabezado inesperado:\n%s", section)
	}
	added := strings.Index(section, "### ✨ Añadido")
	fixed := strings.Index(section, "### 🐛 Corregido")
	if added < 0 || fixed < 0 || added > fixed {
		t.Errorf("los grupos no salen en el orden esperado:\n%s", section)
	}
	if !strings.Contains(section, "- **git** · añade algo (`aaa1111`)") {
		t.Errorf("falta el bullet con scope:\n%s", section)
	}
	if !strings.Contains(section, "- arregla algo (`bbb2222`)") {
		t.Errorf("falta el bullet sin scope:\n%s", section)
	}

	empty := changelogSection("1.0.0", "2026-11-30", nil)
	if !strings.Contains(empty, "Sin commits desde la version anterior") {
		t.Errorf("seccion vacia sin aviso:\n%s", empty)
	}
}

func TestChangelogGroupsHaveEmoji(t *testing.T) {
	seen := make(map[string]bool, len(changelogGroups))
	for _, g := range changelogGroups {
		if strings.TrimSpace(g.emoji) == "" {
			t.Errorf("el grupo %q no tiene emoji", g.title)
		}
		if seen[g.emoji] {
			t.Errorf("emoji repetido %q en el grupo %q", g.emoji, g.title)
		}
		seen[g.emoji] = true
		if changelogEmoji(g.title) != g.emoji {
			t.Errorf("changelogEmoji(%q) = %q", g.title, changelogEmoji(g.title))
		}
	}
	if changelogEmoji("Inexistente") != "" {
		t.Error("un grupo desconocido no deberia tener emoji")
	}
}

func TestMergeChangelogCreatesHeaderAndPrepends(t *testing.T) {
	section := changelogSection("1.1.0", "2026-11-30", nil)
	header := changelogHeaderFor("GymPro")

	fresh := mergeChangelog("", "1.1.0", section, header)
	if !strings.HasPrefix(fresh, "# 📓 Changelog") {
		t.Errorf("el archivo nuevo debe empezar por el encabezado:\n%s", fresh)
	}
	if !strings.Contains(fresh, "**GymPro**") {
		t.Errorf("falta el nombre del proyecto en la cabecera:\n%s", fresh)
	}
	if !strings.Contains(fresh, "## [1.1.0]") {
		t.Errorf("falta la seccion nueva:\n%s", fresh)
	}

	older := "# 📓 Changelog\n\n## [1.0.0] - 2026-01-01\n\n### ✨ Añadido\n\n- algo\n"
	merged := mergeChangelog(older, "1.1.0", section, header)
	if strings.Index(merged, "## [1.1.0]") > strings.Index(merged, "## [1.0.0]") {
		t.Errorf("la version nueva debe ir antes de la anterior:\n%s", merged)
	}
	if strings.Count(merged, "# 📓 Changelog") != 1 {
		t.Errorf("el encabezado se duplico:\n%s", merged)
	}
}

func TestMergeChangelogReplacesSameVersion(t *testing.T) {
	existing := "# Changelog\n\n## [2.0.0] - 2026-01-01\n\n- viejo\n\n## [1.0.0] - 2025-01-01\n\n- antiguo\n"
	section := changelogSection("2.0.0", "2026-11-30", []changelogCommit{{group: "Añadido", desc: "nuevo", hash: "abc"}})

	merged := mergeChangelog(existing, "2.0.0", section, changelogHeaderFor("Demo"))
	if strings.Count(merged, "## [2.0.0]") != 1 {
		t.Fatalf("la version se duplico:\n%s", merged)
	}
	if strings.Contains(merged, "- viejo") {
		t.Errorf("la seccion vieja no se reemplazo:\n%s", merged)
	}
	if !strings.Contains(merged, "- nuevo (`abc`)") {
		t.Errorf("falta el contenido nuevo:\n%s", merged)
	}
	if !strings.Contains(merged, "## [1.0.0]") {
		t.Errorf("se perdio la version anterior:\n%s", merged)
	}
}

func TestWriteChangelogUsesCommitsSincePreviousVersion(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no disponible")
	}
	root := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	runGit("init", "-q")
	runGit("config", "user.email", "test@example.com")
	runGit("config", "user.name", "Test")

	write("version.txt", "1.0.0")
	runGit("add", ".")
	runGit("commit", "-q", "-m", "chore: initial commit")

	write("feature.go", "package main")
	runGit("add", ".")
	runGit("commit", "-q", "-m", "feat(git): añade push inteligente")

	// Versionado anterior: a partir de aqui empieza la ventana del changelog.
	write("version.txt", "1.1.0")
	runGit("add", ".")
	runGit("commit", "-q", "-m", "chore(release): 1.1.0")

	write("bug.go", "package main")
	runGit("add", ".")
	runGit("commit", "-q", "-m", "fix(ui): corrige el panel")

	old := changelogNow
	changelogNow = func() time.Time { return time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC) }
	defer func() { changelogNow = old }()

	res, err := writeChangelog(root, "1.2.0", []string{filepath.Join(root, "version.txt")})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Created || res.Entries != 1 {
		t.Fatalf("resultado inesperado: %+v", res)
	}

	data, err := os.ReadFile(filepath.Join(root, ChangelogFile))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{
		"## [1.2.0] - 2026-11-30",
		"### 🐛 Corregido",
		"- **ui** · corrige el panel",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("falta %q en el changelog:\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"push inteligente", "initial commit", "chore(release)"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("se colo un commit fuera de la ventana (%q):\n%s", unwanted, text)
		}
	}

	// El commit del changelog marca el corte aunque no toque version.txt: la
	// siguiente version no debe repetir "corrige el panel".
	runGit("add", ChangelogFile)
	runGit("commit", "-q", "-m", "docs: changelog 1.2.0")

	write("docs.md", "# docs")
	runGit("add", ".")
	runGit("commit", "-q", "-m", "docs(readme): documenta el versionado")

	second, err := writeChangelog(root, "1.3.0", []string{filepath.Join(root, "version.txt")})
	if err != nil {
		t.Fatal(err)
	}
	if second.Entries != 1 || second.Unchanged {
		t.Fatalf("resultado inesperado en el segundo changelog: %+v", second)
	}
	data, err = os.ReadFile(filepath.Join(root, ChangelogFile))
	if err != nil {
		t.Fatal(err)
	}
	text = string(data)
	if strings.Count(text, "## [1.2.0]") != 1 || !strings.Contains(text, "## [1.3.0]") {
		t.Errorf("secciones mal insertadas:\n%s", text)
	}
	head := text[:strings.Index(text, "## [1.2.0]")]
	if strings.Contains(head, "corrige el panel") {
		t.Errorf("la version nueva repitio commits de la anterior:\n%s", head)
	}
	if !strings.Contains(head, "documenta el versionado") {
		t.Errorf("falta el commit nuevo:\n%s", head)
	}
}

func TestWriteChangelogWithoutGitStillCreatesSection(t *testing.T) {
	root := t.TempDir()
	res, err := writeChangelog(root, "0.1.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Created || res.Entries != 0 {
		t.Fatalf("resultado inesperado: %+v", res)
	}
	data, err := os.ReadFile(res.Path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "## [0.1.0]") {
		t.Errorf("falta la seccion:\n%s", data)
	}

	// Repetir con el mismo contenido no debe reescribir nada.
	again, err := writeChangelog(root, "0.1.0", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !again.Unchanged {
		t.Errorf("el segundo versionado no deberia cambiar el archivo: %+v", again)
	}
}
