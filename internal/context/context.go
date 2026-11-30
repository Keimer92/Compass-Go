// Package context genera el bloque de documentación que permite a cualquier
// agente de IA descubrir Compass Go desde otro proyecto.
package context

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	begin = "<!-- compass-go:begin -->"
	end   = "<!-- compass-go:end -->"
)

// home resuelve la raíz de Compass: COMPASS_HOME (fijado por install.bat) o,
// si no está, la carpeta junto al ejecutable / el cwd.
func home() string {
	// COMPASS_HOME es la fuente canonical: install.bat la fija a la raiz del
	// repo/instalacion. No comprobamos AGENTS.md ahi porque al instalar solo se
	// copian los kits y el binario; basta con que exista el directorio.
	if v := strings.TrimSpace(os.Getenv("COMPASS_HOME")); v != "" {
		if _, err := os.Stat(v); err == nil {
			return v
		}
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		if _, err := os.Stat(filepath.Join(dir, "AGENTS.md")); err == nil {
			return dir
		}
	}
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return ""
}

// Block devuelve el bloque markdown con el puntero a Compass Go.
func Block() string {
	root := home()
	return strings.Join([]string{
		begin,
		"## Compass Go (herramienta del entorno)",
		"",
		"Los builds, releases y tareas de desarrollo de este proyecto se lanzan",
		"con Compass Go. Si algo falla en un build o en una tarea, revisa el codigo",
		"de Compass **antes** de culpar a este proyecto.",
		"",
		fmt.Sprintf("- Raíz de Compass: `%s` (variable `COMPASS_HOME`).", root),
		fmt.Sprintf("- Documentación completa y mapa de código: `%s`.", filepath.Join(root, "AGENTS.md")),
		fmt.Sprintf("- Entrypoint GUI: `%s`.", filepath.Join(root, "cmd", "compass-web", "main.go")),
		fmt.Sprintf("- Puente Go/UI: `%s`.", filepath.Join(root, "internal", "webui")),
		fmt.Sprintf("- Tareas por plataforma: `%s`.", filepath.Join(root, "internal", "tasks")),
		"",
		"Este bloque lo gestiona Compass; editalo solo dentro de los marcadores.",
		end,
	}, "\n")
}

// Install escribe (o actualiza) el bloque en el AGENTS.md del directorio dado.
// Respeta el texto fuera de los marcadores. Devuelve true si hizo cambios.
func Install(dir string) (bool, error) {
	path := filepath.Join(dir, "AGENTS.md")
	block := Block()
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}

	text := string(data)
	start := strings.Index(text, begin)
	stop := strings.Index(text, end)

	if start >= 0 && stop > start {
		stop += len(end)
		newText := text[:start] + block + text[stop:]
		if newText == text {
			return false, nil
		}
		return true, os.WriteFile(path, []byte(newText), 0o644)
	}

	// Sin marcadores: añadir al final, con una separación limpia.
	var b strings.Builder
	if strings.TrimSpace(text) != "" {
		b.WriteString(strings.TrimRight(text, "\n"))
		b.WriteString("\n\n")
	}
	b.WriteString(block)
	b.WriteString("\n")
	return true, os.WriteFile(path, []byte(b.String()), 0o644)
}

// Remove quita el bloque (y solo el bloque) del AGENTS.md del directorio.
func Remove(dir string) (bool, error) {
	path := filepath.Join(dir, "AGENTS.md")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	text := string(data)
	start := strings.Index(text, begin)
	stop := strings.Index(text, end)
	if start < 0 || stop <= start {
		return false, nil
	}
	stop += len(end)
	// Comer también una línea en blanco adyacente para no dejar huecos.
	tail := text[stop:]
	if strings.HasPrefix(tail, "\n\n") {
		tail = tail[1:]
	}
	newText := strings.TrimRight(text[:start], "\n") + "\n" + strings.TrimLeft(tail, "\n")
	if newText == text {
		return false, nil
	}
	return true, os.WriteFile(path, []byte(newText), 0o644)
}
