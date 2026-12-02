package tasks

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"compass/internal/project"
	"compass/internal/prompts"
	"compass/internal/shell"
	"compass/internal/ui"
)

func init() {
	Register("windows-dev", project.TypeFlutter, FlutterRunWindows)
	Register("android-dev", project.TypeFlutter, FlutterRunAndroid)
	Register("windows-build", project.TypeFlutter, FlutterBuildWindows)
	Register("flutter-portable", project.TypeFlutter, FlutterBuildPortable)
	Register("flutter-installer", project.TypeFlutter, FlutterBuildInstaller)
	Register("android-aab", project.TypeFlutter, FlutterBuildAab)
	Register("android-all", project.TypeFlutter, FlutterBuildAab)
	Register("android-arm64", project.TypeFlutter, FlutterBuildApk)
	Register("clean", project.TypeFlutter, FlutterClean)
	Register("debug-android", project.TypeFlutter, flutterDebugAndroid)
}

// flutterAppMeta devuelve el nombre visible (display_name o name) y la versión
// de pubspec.yaml para nombrar los artefactos de release.
func flutterAppMeta(ctx *project.ProjectContext) (string, string) {
	name, version := readPubspecMeta(ctx)
	if name == "" {
		name = sanitizeAppName(filepath.Base(ctx.ScriptDir))
	}
	return name, version
}

// flutterApplicationId / flutterMainActivity sirven para instalar el APK
// compilado. Flutter no expone el paquete de otro modo, así que se lee
// del gradle de android/app (y como respaldo del AndroidManifest).
func flutterGradleFiles(ctx *project.ProjectContext) []string {
	app := filepath.Join(ctx.ScriptDir, "android", "app")
	return []string{filepath.Join(app, "build.gradle"), filepath.Join(app, "build.gradle.kts")}
}

func flutterApplicationId(ctx *project.ProjectContext) string {
	id := gradleProp(flutterGradleFiles(ctx), "applicationId")
	if id == "" {
		id = gradleProp(flutterGradleFiles(ctx), "namespace")
	}
	if id == "" {
		manifest := filepath.Join(ctx.ScriptDir, "android", "app", "src", "main", "AndroidManifest.xml")
		if data, err := os.ReadFile(manifest); err == nil {
			const key = `package="`
			if i := strings.Index(string(data), key); i >= 0 {
				rest := string(data)[i+len(key):]
				if j := strings.Index(rest, `"`); j > 0 {
					id = rest[:j]
				}
			}
		}
	}
	return id
}

func flutterMainActivity(ctx *project.ProjectContext) string {
	ns := gradleProp(flutterGradleFiles(ctx), "namespace")
	if ns == "" {
		ns = flutterApplicationId(ctx)
	}
	if ns == "" {
		return ""
	}
	return ns + ".MainActivity"
}

// ensurePubget ejecuta 'flutter pub get' si no existe el directorio .dart_tool.
func ensurePubget(ctx *project.ProjectContext) error {
	if dirExists(filepath.Join(ctx.ScriptDir, ".dart_tool")) {
		return nil
	}
	fmt.Println("[INFO] Ejecutando flutter pub get...")
	if err := shell.RunInDirStatus("flutter", ctx.ScriptDir, "pub", "get"); err != nil {
		return err
	}
	fmt.Println("[OK] flutter pub get completado.")
	return nil
}

// cmakeCacheValue extrae el valor de una clave del CMakeCache.txt.
func cmakeCacheValue(cacheFile, key string) string {
	data, err := os.ReadFile(cacheFile)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		k, val, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || !strings.HasPrefix(k, key+":") {
			continue
		}
		return strings.TrimSpace(val)
	}
	return ""
}

// samePath compara rutas de Windows ignorando mayusculas y tipo de separador.
func samePath(a, b string) bool {
	norm := func(p string) string {
		p = strings.ReplaceAll(filepath.Clean(p), "\\", "/")
		return strings.ToLower(strings.TrimSuffix(p, "/"))
	}
	return norm(a) == norm(b)
}

// staleCacheOrigin devuelve la ruta con la que se genero la cache de CMake si
// no corresponde al proyecto actual, o "" si sigue siendo valida.
func staleCacheOrigin(cacheFile, root string) string {
	// CMAKE_CACHEFILE_DIR es el directorio donde se creo la cache: la senal mas
	// fiable, y sirve igual para el build de Windows y para el .cxx de Android.
	if dir := cmakeCacheValue(cacheFile, "CMAKE_CACHEFILE_DIR"); dir != "" {
		if !samePath(dir, filepath.Dir(cacheFile)) {
			return dir
		}
	}
	// El build de Windows compila ademas desde <raiz>/windows.
	if home := cmakeCacheValue(cacheFile, "CMAKE_HOME_DIRECTORY"); home != "" {
		if strings.EqualFold(filepath.Base(filepath.Clean(home)), "windows") &&
			!samePath(home, filepath.Join(root, "windows")) {
			return home
		}
	}
	return ""
}

// ensureFlutterCMakeCache borra las caches de CMake generadas con otra ruta de
// origen (proyecto movido o renombrado). CMake no se recupera solo: aborta con
// "The current CMakeCache.txt directory ... is different than the directory
// ... where CMakeCache.txt was created".
func ensureFlutterCMakeCache(ctx *project.ProjectContext) {
	targets := []struct {
		pattern string
		dir     string
		label   string
	}{
		{filepath.Join("build", "windows", "*", "CMakeCache.txt"), filepath.Join("build", "windows"), "Windows"},
		{filepath.Join("build", ".cxx", "*", "*", "*", "CMakeCache.txt"), filepath.Join("build", ".cxx"), "Android"},
	}
	for _, t := range targets {
		matches, err := filepath.Glob(filepath.Join(ctx.ScriptDir, t.pattern))
		if err != nil {
			continue
		}
		for _, cache := range matches {
			origin := staleCacheOrigin(cache, ctx.ScriptDir)
			if origin == "" {
				continue
			}
			dir := filepath.Join(ctx.ScriptDir, t.dir)
			fmt.Printf("[WARN] Cache de CMake (%s) generada en otra ruta: %s\n", t.label, origin)
			fmt.Printf("[INFO] Borrando %s para regenerarla en la ruta actual...\n", dir)
			if err := shell.RemoveDir(dir); err != nil {
				fmt.Printf("[WARN] No se pudo borrar %s: %v\n", dir, err)
			} else {
				fmt.Println("[OK] Cache de CMake regenerada desde cero.")
			}
			break
		}
	}
}

// FlutterRunWindows lanza 'flutter run -d windows' en una ventana nueva.
func FlutterRunWindows(ctx *project.ProjectContext) error {
	if err := ensurePubget(ctx); err != nil {
		return err
	}
	ensureFlutterCMakeCache(ctx)
	// En dev el servicio Dart puede leer el kit canónico por
	// COMPASS_WHATSAPP_ENGINE; solo se etaja si esa vía no está disponible.
	prepareWhatsappEngineDev(ctx)
	return shell.SpawnNewWindowInteractive("Flutter Desktop (Dev)", ctx.ScriptDir, "flutter run -d windows")
}

// FlutterRunAndroid lanza 'flutter run -d <serial>' en una ventana nueva.
func FlutterRunAndroid(ctx *project.ProjectContext) error {
	if err := requireAndroidDevDevice(ctx); err != nil {
		return err
	}
	if err := ensurePubget(ctx); err != nil {
		return err
	}
	ensureFlutterCMakeCache(ctx)
	serial, err := selectAndroidDevice(ctx)
	if err != nil {
		return err
	}
	return shell.SpawnNewWindowInteractive("Flutter Android (Dev)", ctx.ScriptDir,
		fmt.Sprintf("flutter run -d \"%s\"", serial))
}

// flutterDebugAndroid: Flutter depura con su propio run (no hay logcat propio).
func flutterDebugAndroid(*project.ProjectContext) error {
	fmt.Println("[INFO] Para depurar Flutter: flutter run --debug")
	return nil
}

// flutterReleaseDir devuelve la carpeta del build de escritorio. Flutter solo
// compila para la arquitectura del equipo, asi que se busca cualquier x64/x86/
// arm64 que exista.
func flutterReleaseDir(ctx *project.ProjectContext) string {
	matches, err := filepath.Glob(filepath.Join(ctx.ScriptDir, "build", "windows", "*", "runner", "Release"))
	if err != nil || len(matches) == 0 {
		return ""
	}
	return matches[0]
}

// flutterReleaseExe devuelve el ejecutable de la app dentro del release
// (ignora node.exe, que es el sidecar del motor de WhatsApp). Puede haber un
// exe viejo renombrado por un build anterior con espacios en el nombre, asi que
// se prefiere el mas reciente y, entre iguales, el que no tenga espacios.
func flutterReleaseExe(releaseDir string) string {
	entries, err := os.ReadDir(releaseDir)
	if err != nil {
		return ""
	}
	var best string
	var bestTime time.Time
	bestHasSpace := true
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".exe") {
			continue
		}
		if strings.EqualFold(e.Name(), "node.exe") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		hasSpace := strings.ContainsAny(e.Name(), " \t")
		if best == "" || info.ModTime().After(bestTime) || (hasSpace != bestHasSpace && !hasSpace) {
			best = filepath.Join(releaseDir, e.Name())
			bestTime = info.ModTime()
			bestHasSpace = hasSpace
		}
	}
	return best
}

// flutterBuildRelease compila el release de escritorio y devuelve la carpeta
// generada, sin revelar nada (lo hace el llamador con el artefacto final).
func flutterBuildRelease(ctx *project.ProjectContext) (string, error) {
	if err := ensurePubget(ctx); err != nil {
		return "", err
	}
	ensureFlutterCMakeCache(ctx)
	// Un motor de un build/prueba anterior deja node.exe abierto dentro del
	// Release; Windows no permite sobrescribirlo y CMake falla con Permission
	// denied. Se cierran solo los motores de este proyecto antes de etapar.
	closeProjectWhatsappEngines(ctx.ScriptDir)
	prepareWhatsappEngine(ctx)
	command := "flutter build windows --release"
	fmt.Printf("\n[INFO] Ejecutando: %s\n\n", command)
	ok, err := shell.RunShellStatus(command, ctx.ScriptDir, nil)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("[ERROR] `%s` fallo.", command)
	}
	dir := flutterReleaseDir(ctx)
	if dir == "" {
		return "", fmt.Errorf("[ERROR] No se encontro la carpeta del release.")
	}
	// Un build anterior pudo dejar node.exe en el Release; CMake no borra
	// archivos obsoletos. Se elimina antes de empaquetar portables/instaladores
	// para que el runtime use el Node 20+ del sistema.
	cleanupReleaseWhatsappSidecar(dir)
	return dir, nil
}

// FlutterBuildPortable compila el release y lo empaqueta en un unico .exe
// autocontenido que se extrae a %LOCALAPPDATA% al arrancar.
func FlutterBuildPortable(ctx *project.ProjectContext) error {
	releaseDir, err := flutterBuildRelease(ctx)
	if err != nil {
		return err
	}
	defer cleanupStagedWhatsappResources(ctx)

	exe := flutterReleaseExe(releaseDir)
	if exe == "" {
		return fmt.Errorf("[ERROR] No se encontro el ejecutable del release.")
	}
	name, version := flutterAppMeta(ctx)
	out, err := buildFolderPortable(ctx, releaseDir, filepath.Base(exe), name, version)
	if err != nil {
		return err
	}
	shell.ShowArtifact(out)
	ui.Pause()
	return nil
}

// FlutterBuildInstaller compila el release y genera un Setup Inno Setup 7 con
// la carpeta completa dentro.
func FlutterBuildInstaller(ctx *project.ProjectContext) error {
	releaseDir, err := flutterBuildRelease(ctx)
	if err != nil {
		return err
	}
	defer cleanupStagedWhatsappResources(ctx)

	exe := flutterReleaseExe(releaseDir)
	if exe == "" {
		return fmt.Errorf("[ERROR] No se encontro el ejecutable del release.")
	}
	name, version := flutterAppMeta(ctx)
	out, err := buildFolderInstaller(ctx, releaseDir, filepath.Base(exe), name, version)
	if err != nil {
		return err
	}
	shell.ShowArtifact(out)
	ui.Pause()
	return nil
}

// FlutterBuildWindows compila el release de escritorio y revela el artefacto.
func FlutterBuildWindows(ctx *project.ProjectContext) error {
	fmt.Println("\n[INFO] Compilando aplicación de escritorio (Release)...")
	if err := ensurePubget(ctx); err != nil {
		return err
	}
	ensureFlutterCMakeCache(ctx)
	// Cierra motores huérfanos del proyecto antes de que CMake copie node.exe.
	closeProjectWhatsappEngines(ctx.ScriptDir)
	prepareWhatsappEngine(ctx)

	name, version := flutterAppMeta(ctx)
	rename := ""
	if name != "" {
		if version != "" {
			rename = fmt.Sprintf("%s v%s", name, version)
		} else {
			rename = name
		}
	}
	releaseDir := filepath.Join(ctx.ScriptDir, "build")
	outcome, err := shell.RunBuildAndReveal("flutter build windows --release", ctx.ScriptDir,
		releaseDir, []string{"exe"}, rename)
	if err != nil {
		return err
	}
	// El motor etajado solo hace falta durante el build: CMake ya copio su
	// propia version al release, asi que no se deja duplicado en el proyecto.
	if outcome.Success {
		cleanupStagedWhatsappResources(ctx)
	}
	return nil
}

// apkOutputDir es la carpeta de salida de APKs de Flutter.
func flutterApkOutputDir(ctx *project.ProjectContext) string {
	return filepath.Join(ctx.ScriptDir, "build", "app", "outputs", "flutter-apk")
}

// apkBase construye el nombre base "<name>-v<ver>[-<suffix>]" del APK.
func flutterApkBase(ctx *project.ProjectContext, suffix string) string {
	name, version := flutterAppMeta(ctx)
	base := name
	if version != "" {
		base = fmt.Sprintf("%s-v%s", name, version)
	}
	if suffix != "" {
		base = fmt.Sprintf("%s-%s", base, suffix)
	}
	return base
}

// copyApkToBin copia (no renombra) el APK a bin/ con el nombre final.
func copyApkToBin(ctx *project.ProjectContext, src, base string) (string, error) {
	bin := filepath.Join(ctx.ScriptDir, "bin")
	if err := os.MkdirAll(bin, 0755); err != nil {
		return "", err
	}
	dest := filepath.Join(bin, base+".apk")
	if fileExists(dest) {
		_ = os.Remove(dest)
	}
	if err := copyFile(src, dest); err != nil {
		return "", fmt.Errorf("no se pudo copiar %s a %s: %w", src, dest, err)
	}
	return dest, nil
}

// FlutterBuildApk compila el APK universal release, lo copia a bin/ y lo muestra.
func FlutterBuildApk(ctx *project.ProjectContext) error {
	fmt.Println("\n[INFO] Compilando Android APK universal (Release)...")
	if err := ensurePubget(ctx); err != nil {
		return err
	}
	ensureFlutterCMakeCache(ctx)
	command := "flutter build apk --release"
	fmt.Printf("\n[INFO] Ejecutando: %s\n\n", command)
	ok, err := shell.RunShellStatus(command, ctx.ScriptDir, nil)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("[ERROR] `%s` fallo.", command)
	}
	src := filepath.Join(flutterApkOutputDir(ctx), "app-release.apk")
	if !fileExists(src) {
		src = shell.NewestArtifact(flutterApkOutputDir(ctx), []string{"apk"})
	}
	if src == "" {
		return fmt.Errorf("[ERROR] No se encontro la APK en %s", flutterApkOutputDir(ctx))
	}
	dest, err := copyApkToBin(ctx, src, flutterApkBase(ctx, ""))
	if err != nil {
		return err
	}
	installBuiltApk(ctx, dest)
	shell.ShowArtifact(dest)
	ui.PauseFor(10)
	return nil
}

// FlutterBuildAab compila el AAB release y lo revela.
func FlutterBuildAab(ctx *project.ProjectContext) error {
	fmt.Println("\n[INFO] Compilando Android AAB (Release)...")
	if err := ensurePubget(ctx); err != nil {
		return err
	}
	ensureFlutterCMakeCache(ctx)
	name, version := flutterAppMeta(ctx)
	rename := ""
	if name != "" {
		if version != "" {
			rename = fmt.Sprintf("%s-v%s", name, version)
		} else {
			rename = name
		}
	}
	aabDir := filepath.Join(ctx.ScriptDir, "build", "app", "outputs", "bundle", "release")
	_, err := shell.RunBuildAndReveal("flutter build appbundle --release", ctx.ScriptDir,
		aabDir, []string{"aab"}, rename)
	return err
}

// FlutterClean elimina los artefactos de build de un proyecto Flutter.
func FlutterClean(ctx *project.ProjectContext) error {
	shell.ClearScreen()
	fmt.Println("╔══════════════════════════════════════════════════╗")
	fmt.Println("║      LIMPIAR PROYECTO FLUTTER                    ║")
	fmt.Println("╚══════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Println("Se eliminará:")
	fmt.Println("  - build/")
	fmt.Println("  - .dart_tool/")
	fmt.Println("  - .packages, .flutter-plugins*")
	fmt.Println("  - node_modules/")
	fmt.Println("  - dist/")
	fmt.Println("  - android/.gradle/")
	fmt.Println("  - android/build/")
	fmt.Println("  - android/app/build/")
	fmt.Println("  - *.log")
	fmt.Println()
	fmt.Println("Se conservará:")
	fmt.Println("  - lib/ (código fuente Dart)")
	fmt.Println("  - android/ (configuración, key.properties, assets, jniLibs)")
	fmt.Println("  - ios/, web/, test/")
	fmt.Println("  - pubspec.yaml + pubspec.lock")
	fmt.Println("  - whatsapp_engine/ (motor WhatsApp)")
	fmt.Println("  - resources/whatsapp-engine-bundle/ (bundle WhatsApp compilado)")
	fmt.Println("  - Firmas: key.properties, *.keystore, *.jks")
	fmt.Println()

	confirm, err := prompts.Confirm("¿Estás seguro?", false)
	if err != nil {
		return err
	}
	if !confirm {
		fmt.Println("[INFO] Operación cancelada.")
		ui.Pause()
		return nil
	}

	fmt.Println("[1/6] Ejecutando flutter clean")
	_, _ = shell.RunInDir("flutter", ctx.ScriptDir, "clean")
	fmt.Println("  [OK] flutter clean")

	type rm struct {
		label string
		path  string
	}
	dirs := []rm{
		{"build/", filepath.Join(ctx.ScriptDir, "build")},
		{".dart_tool/", filepath.Join(ctx.ScriptDir, ".dart_tool")},
		{"android/.gradle/", filepath.Join(ctx.ScriptDir, "android", ".gradle")},
		{"android/build/", filepath.Join(ctx.ScriptDir, "android", "build")},
		{"android/app/build/", filepath.Join(ctx.ScriptDir, "android", "app", "build")},
		{"node_modules/", filepath.Join(ctx.ScriptDir, "node_modules")},
	}
	for _, d := range dirs {
		if dirExists(d.path) {
			_ = shell.RemoveDir(d.path)
			fmt.Printf("  [OK] %s eliminado\n", d.label)
		}
	}
	for _, f := range []string{".flutter-plugins", ".flutter-plugins-dependencies", ".packages"} {
		p := filepath.Join(ctx.ScriptDir, f)
		if fileExists(p) {
			_ = os.Remove(p)
		}
	}
	fmt.Println()
	fmt.Println("[OK] Proyecto Flutter limpiado!")
	fmt.Println("Para restaurar dependencias: flutter pub get")
	ui.Pause()
	return nil
}
