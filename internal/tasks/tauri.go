package tasks

// Tauri v2: app de escritorio con Rust en src-tauri/ y un frontend web que se
// compila con el CLI de Tauri. Compass delega en los scripts del proyecto
// (`npm run tauri dev|build`) en vez de reimplementar el empaquetado: el CLI
// resuelve Vite, el bundle por plataforma y los instaladores (MSI/NSIS).

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"compass/internal/project"
	"compass/internal/settings"
	"compass/internal/shell"
	"compass/internal/ui"
)

var (
	reTauriProduct = regexp.MustCompile(`"productName"\s*:\s*"([^"]+)"`)
	reTauriVersion = regexp.MustCompile(`"version"\s*:\s*"([^"]+)"`)
)

func init() {
	Register("windows-dev", project.TypeTauri, TauriDev)
	Register("windows-build", project.TypeTauri, TauriBuild)
	// La card "Win Release" solo se pinta para Go y Go+Wails, pero la tarea se
	// registra igual: en Tauri compilar ya deja los instaladores.
	Register("windows-release", project.TypeTauri, TauriBuild)
	Register("clean", project.TypeTauri, TauriClean)
}

// tauriMeta lee productName y version de src-tauri/tauri.conf.json (con el
// package.json como respaldo de la version).
func tauriMeta(ctx *project.ProjectContext) (string, string) {
	name := filepath.Base(ctx.ScriptDir)
	version := ""
	if data, err := os.ReadFile(filepath.Join(ctx.ScriptDir, "src-tauri", "tauri.conf.json")); err == nil {
		text := string(data)
		if m := reTauriProduct.FindStringSubmatch(text); len(m) == 2 {
			name = m[1]
		}
		if m := reTauriVersion.FindStringSubmatch(text); len(m) == 2 {
			version = m[1]
		}
	}
	if version == "" {
		if data, err := os.ReadFile(filepath.Join(ctx.ScriptDir, "package.json")); err == nil {
			if v, ok := detectVersion(fmtJSON, string(data)); ok {
				version = v
			}
		}
	}
	return name, version
}

// ensureTauriCli comprueba npm y deja node_modules con el CLI de Tauri.
func ensureTauriCli(ctx *project.ProjectContext) error {
	if !commandExists("npm") {
		return fmt.Errorf("[ERROR] No se encontró npm en el PATH.\n" +
			"   Instala Node.js desde https://nodejs.org y vuelve a abrir Compass.")
	}
	if !dirExists(filepath.Join(ctx.ScriptDir, "node_modules")) {
		fmt.Println("[INFO] Instalando dependencias npm (node_modules no existe)...")
		runNpmInstall(ctx.ScriptDir)
	}
	if !fileExists(filepath.Join(ctx.ScriptDir, "node_modules", ".bin", "tauri.cmd")) {
		return fmt.Errorf("[ERROR] Falta el CLI de Tauri en node_modules.\n" +
			"   Instálalo en el proyecto con:\n  npm install -D @tauri-apps/cli")
	}
	return nil
}

// TauriDev lanza `npm run tauri dev` en una ventana nueva (Vite + la app).
func TauriDev(ctx *project.ProjectContext) error {
	if err := ensureTauriCli(ctx); err != nil {
		return err
	}
	shell.ClearScreen()
	fmt.Println("╔══════════════════════════════════════════════════╗")
	fmt.Println("║            TAURI v2 - DEV (ESCRITORIO)           ║")
	fmt.Println("╚══════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Println("[INFO] Comando: npm run tauri dev")
	fmt.Println("[INFO] Vite y la app se ejecutan en esta pestaña.")
	fmt.Println()
	return shell.SpawnNewWindowInteractive("Tauri Dev", ctx.ScriptDir, "npm run tauri dev")
}

// TauriBuild compila la app y sus instaladores, y los copia a bin/ con la
// misma nomenclatura versionada que el resto de tipos.
func TauriBuild(ctx *project.ProjectContext) error {
	if err := ensureTauriCli(ctx); err != nil {
		return err
	}
	fmt.Print("\n[INFO] Compilando la app y sus instaladores (npm run tauri build)...\n\n")
	ok, err := shell.RunShellStatus("npm run tauri build", ctx.ScriptDir, nil)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("[ERROR] Falló `npm run tauri build`.")
	}

	name, version := tauriMeta(ctx)
	bin := filepath.Join(ctx.ScriptDir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		return fmt.Errorf("no se pudo crear el directorio de salida %s: %w", bin, err)
	}
	bundle := filepath.Join(ctx.ScriptDir, "src-tauri", "target", "release", "bundle")
	var artifacts []string
	if exe, found := wailsNewestIn(filepath.Join(bundle, "nsis"), "exe"); found {
		artifacts = append(artifacts, copyArtifact(exe, filepath.Join(bin, wailsDesktopArtifact(name, version, "installer", "exe"))))
	}
	if msi, found := wailsNewestIn(filepath.Join(bundle, "msi"), "msi"); found {
		artifacts = append(artifacts, copyArtifact(msi, filepath.Join(bin, wailsDesktopArtifact(name, version, "installer", "msi"))))
	}

	fmt.Println()
	if len(artifacts) == 0 {
		fmt.Printf("[WARN] La compilación terminó pero no se encontraron instaladores en:\n  %s\n", bundle)
		fmt.Println("       Revisa `bundle.targets` en src-tauri/tauri.conf.json.")
	} else {
		fmt.Println("[OK] Instaladores generados:")
		for _, a := range artifacts {
			fmt.Printf("  - %s\n", a)
		}
	}
	if settings.Load().OpenOutputDir {
		shell.OpenFolder(bin)
	}
	ui.PauseFor(10)
	return nil
}

// TauriClean borra los artefactos de Rust y del frontend. cargo clean se lleva
// todos los target del workspace de una vez.
func TauriClean(ctx *project.ProjectContext) error {
	fmt.Println("[INFO] Ejecutando cargo clean (Tauri)...")
	if commandExists("cargo") {
		if err := shell.RunInDirStatus("cargo", ctx.ScriptDir, "clean"); err != nil {
			fmt.Printf("[WARN] cargo clean: %v\n", err)
		}
	} else {
		fmt.Println("[WARN] No se encontró cargo; se borran solo las carpetas de salida.")
	}
	for _, d := range []string{
		filepath.Join(ctx.ScriptDir, "dist"),
		filepath.Join(ctx.ScriptDir, "src-tauri", "gen"),
		filepath.Join(ctx.ScriptDir, "src-tauri", "target"),
		filepath.Join(ctx.ScriptDir, "target"),
	} {
		if err := shell.RemoveDir(d); err != nil {
			fmt.Printf("[WARN] No se pudo eliminar %s: %v\n", d, err)
		}
	}
	fmt.Println("[OK] Limpieza Tauri completada.")
	ui.Pause()
	return nil
}
