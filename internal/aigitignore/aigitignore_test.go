package aigitignore

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseRulesLimpiaMarkdownYDuplicados(t *testing.T) {
	text := "```gitignore\n" +
		"# comentario\n" +
		"- node_modules/\n" +
		"* dist/\n" +
		"2. `coverage/`\n" +
		"node_modules/\n" +
		"src\\main.go\n" +
		"\n" +
		"*.log  # logs locales\n" +
		"```\n"
	got := ParseRules(text)
	want := []string{"node_modules/", "dist/", "coverage/", "src/main.go", "*.log"}
	if len(got) != len(want) {
		t.Fatalf("reglas = %#v, esperaba %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("regla %d = %q, esperaba %q", i, got[i], want[i])
		}
	}
}

func TestValidateAceptaArtefactosYRechazaFuentes(t *testing.T) {
	dir := t.TempDir()
	rules := []string{
		"node_modules/", "dist/", "*.log", "src-tauri/target/", ".env",
		"*", "**/*", "*.go", "src/", "cmd/", "internal/", ".gitignore",
	}
	accepted, rejected := Validate(dir, rules, "")
	wantAccepted := []string{"node_modules/", "dist/", "*.log", "src-tauri/target/", ".env"}
	if len(accepted) != len(wantAccepted) {
		t.Fatalf("aceptadas = %#v, esperaba %#v", accepted, wantAccepted)
	}
	for i := range wantAccepted {
		if accepted[i] != wantAccepted[i] {
			t.Fatalf("aceptada %d = %q, esperaba %q", i, accepted[i], wantAccepted[i])
		}
	}
	if len(rejected) != 7 {
		t.Fatalf("rechazadas = %#v, esperaba 7", rejected)
	}
	for _, r := range rejected {
		if strings.TrimSpace(r.Reason) == "" {
			t.Errorf("la regla %q se rechazo sin motivo", r.Rule)
		}
	}
}

func TestValidateDescartaCarpetaConCodigoExistente(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "backend"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "backend", "main.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	accepted, rejected := Validate(dir, []string{"backend/"}, "")
	if len(accepted) != 0 {
		t.Fatalf("no debia aceptar backend/: %#v", accepted)
	}
	if len(rejected) != 1 || !strings.Contains(rejected[0].Reason, "código fuente") {
		t.Fatalf("motivo inesperado: %#v", rejected)
	}
}

func TestValidateAceptaCarpetaDeSalidaExistente(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "build"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "build", "app.exe"), []byte("bin"), 0o644); err != nil {
		t.Fatal(err)
	}
	accepted, rejected := Validate(dir, []string{"build/"}, "")
	if len(accepted) != 1 || len(rejected) != 0 {
		t.Fatalf("build/ debia aceptarse: accepted=%#v rejected=%#v", accepted, rejected)
	}
}

func TestValidateOmiteReglasYaPresentes(t *testing.T) {
	existing := "# mio\nnode_modules/\n*.log\n"
	accepted, rejected := Validate(t.TempDir(), []string{"node_modules/", "*.log", "dist/"}, existing)
	if len(accepted) != 1 || accepted[0] != "dist/" {
		t.Fatalf("aceptadas = %#v", accepted)
	}
	if len(rejected) != 0 {
		t.Fatalf("las repetidas no se reportan: %#v", rejected)
	}
}

func TestFilterNewQuitaReglasDeLaPlantilla(t *testing.T) {
	content := "# plantilla\nnode_modules/\ndist/\n"
	got := FilterNew(content, []string{"node_modules/", "dist/", "coverage/"})
	if len(got) != 1 || got[0] != "coverage/" {
		t.Fatalf("FilterNew = %#v, esperaba solo coverage/", got)
	}
}

func TestEvidenceDescribeDosNivelesSinGit(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "src-tauri", "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	ev := Evidence(dir)
	for _, want := range []string{"- src-tauri/", "  - src/", "- package.json"} {
		if !strings.Contains(ev, want) {
			t.Errorf("evidencia sin %q:\n%s", want, ev)
		}
	}
	if strings.Contains(ev, ".git") {
		t.Errorf("la evidencia no debe listar .git:\n%s", ev)
	}
}

func TestGenerateUsaOpenRouterYValida(t *testing.T) {
	var gotPrompt string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if len(req.Messages) > 0 {
			gotPrompt = req.Messages[0].Content
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"content":"node_modules/\n*.go\nbuild/"}}]}`)
	}))
	defer srv.Close()

	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "build"), 0o755); err != nil {
		t.Fatal(err)
	}
	res, err := Generate(context.Background(), dir, Config{
		Endpoint: srv.URL,
		APIKey:   "sk-test",
		Model:    "test/model",
		Label:    "Go + Wails v3",
	}, "node_modules/\n")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(res.Rules) != 1 || res.Rules[0] != "build/" {
		t.Fatalf("reglas = %#v", res.Rules)
	}
	if len(res.Rejected) != 1 || res.Rejected[0].Rule != "*.go" {
		t.Fatalf("rechazos = %#v", res.Rejected)
	}
	if !strings.Contains(gotPrompt, "Project type: Go + Wails v3") {
		t.Errorf("el prompt no lleva el tipo de proyecto:\n%s", gotPrompt)
	}
	if !strings.Contains(gotPrompt, "node_modules/") {
		t.Errorf("el prompt no lleva el .gitignore actual:\n%s", gotPrompt)
	}
}

func TestGenerateExigeClaveYModelo(t *testing.T) {
	if _, err := Generate(context.Background(), t.TempDir(), Config{Model: "m"}, ""); err == nil {
		t.Fatal("esperaba error sin API key")
	}
	if _, err := Generate(context.Background(), t.TempDir(), Config{APIKey: "k"}, ""); err == nil {
		t.Fatal("esperaba error sin modelo")
	}
}
