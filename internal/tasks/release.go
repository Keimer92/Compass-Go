package tasks

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"compass/internal/menu"
	"compass/internal/project"
	"compass/internal/prompts"
	"compass/internal/settings"
	"compass/internal/shell"
	"compass/internal/sound"
	"compass/internal/ui"
)

func init() {
	// Solo las apps producen release; los corekits no se publican.
	for _, pt := range appTypes() {
		Register("windows-release", pt, ReleaseWindows)
		Register("android-release", pt, ReleaseAndroid)
		// Variantes por arquitectura: la GUI las ofrece como subcards clicables
		// en vez de dibujar el submenú de tcell dentro de la ConPTY.
		Register("windows-release-x64", pt, func(ctx *project.ProjectContext) error {
			return ReleaseWindowsArch(ctx, archKeyX64)
		})
		Register("windows-release-x86", pt, func(ctx *project.ProjectContext) error {
			return ReleaseWindowsArch(ctx, archKeyX86)
		})
		Register("windows-release-arm64", pt, func(ctx *project.ProjectContext) error {
			return ReleaseWindowsArch(ctx, archKeyArm64)
		})
		Register("windows-release-all", pt, func(ctx *project.ProjectContext) error {
			return ReleaseWindowsArch(ctx, archKeyAll)
		})
		Register("android-release-arm64", pt, func(ctx *project.ProjectContext) error {
			return ReleaseAndroidArch(ctx, archKeyArm64)
		})
		Register("android-release-armv7", pt, func(ctx *project.ProjectContext) error {
			return ReleaseAndroidArch(ctx, archKeyArmv7)
		})
		Register("android-release-universal", pt, func(ctx *project.ProjectContext) error {
			return ReleaseAndroidArch(ctx, archKeyUniversal)
		})
		Register("android-release-all", pt, func(ctx *project.ProjectContext) error {
			return ReleaseAndroidArch(ctx, archKeyAll)
		})
	}
}

const (
	releaseTitleWindows = "RELEASE · WINDOWS"
	releaseTitleAndroid = "RELEASE · ANDROID"

	iconDesktop   = "\U0001f5a5"
	iconAndroid   = "\U0001f4f1"
	iconUniversal = "\U0001f4e6"
	iconAll       = "\u2705"
	iconInstall   = "\U0001f4e5" // 📥 instalador
)

// Claves de arquitectura compartidas por ambos submenús.
const (
	archKeyX86       = "x86"
	archKeyX64       = "x64"
	archKeyArm64     = "arm64"
	archKeyArmv7     = "armv7"
	archKeyUniversal = "universal"
	archKeyAll       = "all"
	// Solo Flutter: no hay build por arquitectura, se ofrecen artefactos.
	archKeyPortable  = "portable"
	archKeyInstaller = "installer"
)

// revealMode decide qué se resalta al terminar un lote.
type revealMode int

const (
	revealLastArtifact revealMode = iota
	revealBinFolder
)

func windowsSupported(pt project.ProjectType) bool {
	switch pt {
	case project.TypeGo, project.TypeGoWails, project.TypeFlutter:
		return true
	}
	return false
}

func androidSupported(pt project.ProjectType) bool {
	switch pt {
	case project.TypeFlutter, project.TypeKotlin, project.TypeGoWails:
		return true
	}
	return false
}

// windowsLabel es el sufijo del artefacto (x64 es la entrega normal: sin sufijo).
func windowsLabel(key string) string {
	switch key {
	case archKeyX86:
		return "x86"
	case archKeyArm64:
		return "arm64"
	default:
		return ""
	}
}

func goArchOf(key string) (GoArch, bool) {
	switch key {
	case archKeyX86:
		return GoX86, true
	case archKeyX64:
		return GoX64, true
	case archKeyArm64:
		return GoArm64, true
	}
	return 0, false
}

func desktopArchOf(key string) (desktopArch, bool) {
	switch key {
	case archKeyX86:
		return archX86, true
	case archKeyX64:
		return archX64, true
	case archKeyArm64:
		return archArm64, true
	}
	return 0, false
}

// ── Opciones del release de escritorio ──────────────────────────────────────

// includePortable decide si el release deja tambien el portable (el .exe suelto
// que se ejecuta sin instalar). Por defecto NO se genera: el toggle del modal
// "Win Release" de la GUI lo enciende y viaja al proceso de la tarea como
// --portable. El instalador se genera siempre que la plataforma lo soporte.
var includePortable bool

// SetIncludePortable fija la opcion para este proceso (una sola tarea).
func SetIncludePortable(on bool) { includePortable = on }

// portableEnabled informa si hay que dejar el portable.
func portableEnabled() bool { return includePortable }

// dropPortable quita el portable de la lista de artefactos y lo borra del disco.
// Si es el unico artefacto se conserva: quedarse sin nada seria peor que
// ignorar el toggle (p. ej. ISCC no disponible y solo se pudo compilar el exe).
func dropPortable(artifacts []string, portable string) []string {
	if portable == "" || len(artifacts) < 2 {
		return artifacts
	}
	out := make([]string, 0, len(artifacts))
	for _, a := range artifacts {
		if filepath.Clean(a) == filepath.Clean(portable) {
			if err := os.Remove(a); err != nil && !os.IsNotExist(err) {
				fmt.Printf("[WARN] No se pudo borrar el portable %s: %v\n", a, err)
			}
			continue
		}
		out = append(out, a)
	}
	if len(out) == 0 {
		return artifacts
	}
	return out
}

// ── Entradas de los submenús ────────────────────────────────────────────────

type releaseEntry struct {
	key  string
	card menu.SubItem
}

// windowsEntries son las cards del release de escritorio.
func windowsEntries(ctx *project.ProjectContext) []releaseEntry {
	if !windowsSupported(ctx.ProjectType) {
		return nil
	}
	// Flutter solo compila para la arquitectura del equipo, asi que no hay
	// menu de arquitecturas: se ofrecen los artefactos.
	if ctx.ProjectType == project.TypeFlutter {
		return []releaseEntry{
			{archKeyX64, menu.SubItem{
				Icon: iconDesktop, Label: "Windows " + HostArchLabel(),
				Description: "Build del release · equipo actual", ColorKey: "run",
			}},
			{archKeyPortable, menu.SubItem{
				Icon: iconUniversal, Label: "Portable (un exe)",
				Description: "Todo dentro · extrae al ejecutar", ColorKey: "install",
			}},
			{archKeyInstaller, menu.SubItem{
				Icon: iconInstall, Label: "Instalador",
				Description: "Setup.exe con todo dentro", ColorKey: "build",
			}},
		}
	}
	return []releaseEntry{
		{archKeyX64, menu.SubItem{
			Icon: iconDesktop, Label: "Windows x64",
			Description: "64 bits · uso general", ColorKey: "run",
		}},
		{archKeyAll, menu.SubItem{
			Icon: iconAll, Label: "Todos",
			Description: "Compila x86 + x64 + ARM64", ColorKey: "test",
		}},
		{archKeyX86, menu.SubItem{
			Icon: iconDesktop, Label: "Windows x86",
			Description: "32 bits · PCs y VMs antiguas", ColorKey: "build",
		}},
		{archKeyArm64, menu.SubItem{
			Icon: iconDesktop, Label: "Windows ARM64",
			Description: "Snapdragon X · bajo consumo", ColorKey: "install",
		}},
	}
}

// androidEntries son las cards del release de Android.
//
// Kotlin sin jniLibs no tiene APK por ABI: las tres serían idénticas, así que
// sólo se ofrece la universal.
func androidEntries(ctx *project.ProjectContext) []releaseEntry {
	if !androidSupported(ctx.ProjectType) {
		return nil
	}

	if ctx.ProjectType == project.TypeKotlin && !hasNativeLibs(kotlinAndroidDir(ctx)) {
		return []releaseEntry{
			{archKeyUniversal, menu.SubItem{
				Icon: iconUniversal, Label: "Android universal",
				Description: "Sin libs nativas · sirve para todas las ABIs", ColorKey: "apk",
			}},
		}
	}

	return []releaseEntry{
		{archKeyArm64, menu.SubItem{
			Icon: iconAndroid, Label: "Android arm64",
			Description: "arm64-v8a · moviles modernos", ColorKey: "android",
		}},
		{archKeyArmv7, menu.SubItem{
			Icon: iconAndroid, Label: "Android armv7",
			Description: "armeabi-v7a · equipos antiguos", ColorKey: "apk32",
		}},
		{archKeyUniversal, menu.SubItem{
			Icon: iconUniversal, Label: "Android universal",
			Description: "Una APK con todas las ABIs", ColorKey: "apk",
		}},
		{archKeyAll, menu.SubItem{
			Icon: iconAll, Label: "Todos",
			Description: "Compila las tres APK en serie", ColorKey: "aab",
		}},
	}
}

// ── Puntos de entrada ───────────────────────────────────────────────────────

// ReleaseWindows abre el submenú de release de escritorio. Flutter/Kotlin/
// Python delegan en su build de escritorio de siempre (sólo host).
func ReleaseWindows(ctx *project.ProjectContext) error {
	switch ctx.ProjectType {
	case project.TypeGo, project.TypeGoWails:
		reveal := revealLastArtifact
		if ctx.ProjectType == project.TypeGoWails {
			reveal = revealBinFolder
		}
		return runReleaseMenu(ctx, releaseTitleWindows, windowsEntries(ctx), reveal,
			func(key string) ([]string, error) { return windowsArtifacts(ctx, key) })
	case project.TypeFlutter:
		return runReleaseMenu(ctx, releaseTitleWindows, windowsEntries(ctx), revealLastArtifact,
			func(key string) ([]string, error) { return windowsArtifacts(ctx, key) })
	case project.TypeKotlin:
		return KotlinBuildWindows(ctx)
	case project.TypePython:
		return PythonBuild(ctx)
	}
	return nil
}

// ReleaseAndroid abre el submenú de release de Android (APK por ABI).
func ReleaseAndroid(ctx *project.ProjectContext) error {
	if !androidSupported(ctx.ProjectType) {
		shell.ClearScreen()
		fmt.Println("[INFO] Los builds de Android no aplican a este tipo de proyecto.")
		ui.Pause()
		return nil
	}

	reveal := revealLastArtifact
	if ctx.ProjectType == project.TypeGoWails {
		reveal = revealBinFolder
	}

	return runReleaseMenu(ctx, releaseTitleAndroid, androidEntries(ctx), reveal,
		func(key string) ([]string, error) { return androidArtifacts(ctx, key) })
}

// ReleaseWindowsArch ejecuta una arquitectura concreta sin mostrar el submenú
// de tcell. Lo usa la GUI para ofrecer las subcards como botones nativos.
func ReleaseWindowsArch(ctx *project.ProjectContext, arch string) error {
	reveal := revealLastArtifact
	if ctx.ProjectType == project.TypeGoWails {
		reveal = revealBinFolder
	}
	artifacts, err := windowsArtifacts(ctx, arch)
	if err != nil {
		sound.Failure()
		fmt.Println()
		fmt.Println(err)
		fmt.Println()
		ui.Pause()
		return nil
	}
	finishRelease(ctx, artifacts, reveal)
	return nil
}

// ReleaseAndroidArch ejecuta una variante de Android sin el submenú de tcell.
func ReleaseAndroidArch(ctx *project.ProjectContext, arch string) error {
	reveal := revealLastArtifact
	if ctx.ProjectType == project.TypeGoWails {
		reveal = revealBinFolder
	}
	artifacts, err := androidArtifacts(ctx, arch)
	if err != nil {
		sound.Failure()
		fmt.Println()
		fmt.Println(err)
		fmt.Println()
		ui.Pause()
		return nil
	}
	finishRelease(ctx, artifacts, reveal)
	return nil
}

// runReleaseMenu elige la variante por consola y ejecuta el build. La GUI no
// pasa por aqui: usa las subcards (windows-release-*, android-release-*).
func runReleaseMenu(
	ctx *project.ProjectContext,
	title string,
	entries []releaseEntry,
	reveal revealMode,
	exec func(string) ([]string, error),
) error {
	labels := make([]string, len(entries))
	for i, e := range entries {
		labels[i] = e.card.Label + " · " + e.card.Description
	}
	idx, err := prompts.Select(title, labels)
	if err != nil || idx < 0 || idx >= len(entries) {
		return err
	}

	artifacts, err := exec(entries[idx].key)
	if err != nil {
		sound.Failure()
		fmt.Println()
		fmt.Println(err)
		fmt.Println()
		ui.Pause()
		return nil
	}
	finishRelease(ctx, artifacts, reveal)
	return nil
}

// finishRelease lista lo generado, revela el resultado y espera una sola vez.
func finishRelease(ctx *project.ProjectContext, artifacts []string, reveal revealMode) {
	if len(artifacts) > 0 {
		fmt.Println()
		fmt.Println("[OK] Artefactos generados:")
		for _, a := range artifacts {
			fmt.Printf("  - %s\n", a)
		}
		switch reveal {
		case revealLastArtifact:
			if settings.Load().OpenOutputDir {
				shell.ShowArtifact(artifacts[len(artifacts)-1])
			}
		case revealBinFolder:
			if settings.Load().OpenOutputDir {
				shell.OpenFolder(releaseBinDir(ctx))
			}
		}
	}
	ui.PauseFor(10)
}

func releaseBinDir(ctx *project.ProjectContext) string {
	if ctx.ProjectType == project.TypeGoWails {
		return wailsBinDir(ctx)
	}
	return filepath.Join(ctx.ScriptDir, "bin")
}

// ── Despacho por arquitectura ───────────────────────────────────────────────

func singleArtifact(artifact string, err error) ([]string, error) {
	if err != nil {
		return nil, err
	}
	return []string{artifact}, nil
}

func windowsArtifacts(ctx *project.ProjectContext, key string) ([]string, error) {
	// Etapa el motor de WhatsApp canónico (no-op si el proyecto no lo usa).
	stageWhatsappEngine(ctx)

	if key == archKeyAll {
		var artifacts []string
		for _, a := range []string{archKeyX86, archKeyX64, archKeyArm64} {
			got, err := windowsArtifacts(ctx, a)
			if err != nil {
				return nil, err
			}
			artifacts = append(artifacts, got...)
		}
		return artifacts, nil
	}

	// Cada arquitectura vuelve a etapar el motor al entrar, así que podemos
	// borrar el resources/ suelto al terminar esta arquitectura: el portable
	// (un único exe) y el instalador ya llevan dentro su propia copia.
	if projectUsesWhatsappEngine(ctx) {
		defer cleanupStagedWhatsappResources(ctx)
	}

	switch ctx.ProjectType {
	case project.TypeFlutter:
		return flutterArtifacts(ctx, key)
	case project.TypeGo:
		target, ok := goArchOf(key)
		if !ok {
			return nil, fmt.Errorf("[ERROR] Arquitectura sin GOARCH.")
		}
		exe, err := GoBuildArch(ctx, target)
		if err != nil {
			return nil, err
		}
		name := strings.TrimSuffix(executableName(ctx.ScriptDir), ".exe")
		// El instalador se genera desde el exe real. El portable se envuelve
		// aparte en un unico .exe si el proyecto usa el motor de WhatsApp.
		artifacts := withAppInstaller(ctx, name, "", target.label(), exe)
		if projectUsesWhatsappEngine(ctx) && len(artifacts) > 0 {
			// El instalador ya se genero desde el exe real; el portable con el
			// kit lo reemplaza en su mismo nombre para dejar un solo exe.
			wrapped, err := buildWhatsappPortable(ctx, exe, name, "", target.goarch(), exe)
			if err != nil {
				fmt.Printf("[WARN] No se pudo generar el portable unico de WhatsApp: %v\n", err)
			} else if wrapped != "" {
				artifacts[0] = wrapped
			}
		}
		if !portableEnabled() && len(artifacts) > 0 {
			artifacts = dropPortable(artifacts, artifacts[0])
		}
		return artifacts, nil
	case project.TypeGoWails:
		target, ok := desktopArchOf(key)
		if !ok {
			return nil, fmt.Errorf("[ERROR] Arquitectura sin equivalente.")
		}
		// x86 solo se compila como portable (`wails3 task build ARCH=386`);
		// sin portable no hay nada que entregar en esa arquitectura.
		if target == archX86 && !portableEnabled() {
			fmt.Println("[WARN] Windows x86 solo se distribuye como portable: se omite. Activa «Incluir portable» para generarlo.")
			return nil, nil
		}
		artifacts, err := wailsBuildDesktopArch(ctx, target)
		if err != nil {
			return nil, err
		}
		// El primer artefacto es el portable; lo reemplazamos por el portable
		// con el kit dentro, conservando su nombre para dejar un solo exe.
		if projectUsesWhatsappEngine(ctx) && len(artifacts) > 0 {
			_, version := wailsReleaseMeta(ctx)
			goarch := "amd64"
			if target == archX86 {
				goarch = "386"
			} else if target == archArm64 {
				goarch = "arm64"
			}
			portable := artifacts[0]
			wrapped, err := buildWhatsappPortable(ctx, portable, wailsAppName(ctx), version, goarch, portable)
			if err != nil {
				fmt.Printf("[WARN] No se pudo generar el portable unico de WhatsApp: %v\n", err)
			} else if wrapped != "" {
				artifacts[0] = wrapped
			}
		}
		if !portableEnabled() && len(artifacts) > 0 {
			artifacts = dropPortable(artifacts, artifacts[0])
		}
		return artifacts, nil
	default:
		return nil, fmt.Errorf("[ERROR] %s no compila escritorio por arquitectura.", ctx.ProjectType.Label())
	}
}

// flutterArtifacts compila el release de escritorio y, segun la card elegida,
// devuelve el exe, el portable de un unico exe o el instalador. Flutter no tiene
// builds por arquitectura: siempre es la del equipo.
func flutterArtifacts(ctx *project.ProjectContext, key string) ([]string, error) {
	releaseDir, err := flutterBuildRelease(ctx)
	if err != nil {
		return nil, err
	}
	exe := flutterReleaseExe(releaseDir)
	if exe == "" {
		return nil, fmt.Errorf("[ERROR] No se encontro el ejecutable del release.")
	}
	name, version := flutterAppMeta(ctx)
	switch key {
	case archKeyPortable:
		out, err := buildFolderPortable(ctx, releaseDir, filepath.Base(exe), name, version)
		if err != nil {
			return nil, err
		}
		return []string{out}, nil
	case archKeyInstaller:
		out, err := buildFolderInstaller(ctx, releaseDir, filepath.Base(exe), name, version)
		if err != nil {
			return nil, err
		}
		return []string{out}, nil
	default:
		return []string{exe}, nil
	}
}

// androidArtifacts compila y, si hay un teléfono listo, instala el APK
// resultante. Cubre los menús de release por arquitectura de las tres
// plataformas Android soportadas (Flutter, Kotlin y Go+Wails).
func androidArtifacts(ctx *project.ProjectContext, key string) ([]string, error) {
	artifacts, err := androidArtifactsBuild(ctx, key)
	if err != nil {
		return nil, err
	}
	// Con varios splits se instala solo el universal: un split aislado no
	// sirve para cualquier teléfono.
	if apk := universalApk(artifacts); apk != "" {
		installBuiltApk(ctx, apk)
	}
	return artifacts, nil
}

// universalApk elige la APK instalable de una lista de artefactos. El orden
// no es fiable: Flutter genera la universal primero y Wails/Kotlin al final.
// Por eso se descartan los splits por ABI por su nombre.
func universalApk(artifacts []string) string {
	var apks []string
	for _, a := range artifacts {
		if strings.HasSuffix(strings.ToLower(a), ".apk") {
			apks = append(apks, a)
		}
	}
	if len(apks) == 0 {
		return ""
	}
	abiNames := []string{"arm64", "armv7", "armeabi", "x86"}
	for _, a := range apks {
		lower := strings.ToLower(a)
		split := false
		for _, abi := range abiNames {
			if strings.Contains(lower, abi) {
				split = true
				break
			}
		}
		if !split {
			return a
		}
	}
	// Solo hay splits (el usuario eligió una ABI concreta): instalar esa.
	return apks[len(apks)-1]
}

func androidArtifactsBuild(ctx *project.ProjectContext, key string) ([]string, error) {
	if key == archKeyAll {
		switch ctx.ProjectType {
		case project.TypeFlutter:
			return flutterBuildApksAll(ctx)
		case project.TypeKotlin:
			if hasNativeLibs(kotlinAndroidDir(ctx)) {
				return kotlinBuildApksAll(ctx)
			}
			return singleArtifact(kotlinBuildApkUniversal(ctx))
		case project.TypeGoWails:
			apks, err := wailsBuildReleaseApks(ctx)
			if err != nil {
				return nil, err
			}
			return apks, nil
		default:
			return nil, fmt.Errorf("[ERROR] %s no compila APK.", ctx.ProjectType.Label())
		}
	}

	switch ctx.ProjectType {
	case project.TypeFlutter:
		switch key {
		case archKeyArm64:
			return singleArtifact(flutterBuildApkArch(ctx, "android-arm64", "arm64"))
		case archKeyArmv7:
			return singleArtifact(flutterBuildApkArch(ctx, "android-arm", "armv7"))
		case archKeyUniversal:
			return singleArtifact(flutterBuildApkUniversal(ctx))
		}
	case project.TypeKotlin:
		switch key {
		case archKeyArm64:
			return singleArtifact(kotlinBuildApkArch(ctx, "arm64-v8a", "arm64"))
		case archKeyArmv7:
			return singleArtifact(kotlinBuildApkArch(ctx, "armeabi-v7a", "armv7"))
		case archKeyUniversal:
			return singleArtifact(kotlinBuildApkUniversal(ctx))
		}
	case project.TypeGoWails:
		switch key {
		case archKeyArm64:
			return singleArtifact(wailsBuildApkArch(ctx, abiArm64))
		case archKeyArmv7:
			return singleArtifact(wailsBuildApkArch(ctx, abiArmv7))
		case archKeyUniversal:
			apk, err := wailsBuildApkUniversal(ctx)
			if err != nil {
				return nil, err
			}
			return []string{apk}, nil
		}
	}

	return nil, fmt.Errorf("[ERROR] %s no compila APK %s.", ctx.ProjectType.Label(), key)
}

// ── Builds por arquitectura que faltaban en los módulos ─────────────────────

// artifactBase compone "<name>[ v<version>][ <label>]".
func artifactBase(name, version, label string) string {
	base := name
	if version != "" {
		base += " v" + version
	}
	if label != "" {
		base += " " + label
	}
	return base
}

// runFlutterApk ejecuta `flutter build apk --release <args>`.
func runFlutterApk(ctx *project.ProjectContext, args string) error {
	command := strings.TrimSpace("flutter build apk --release " + args)
	fmt.Printf("\n[INFO] Ejecutando: %s\n\n", command)
	ok, err := shell.RunShellStatus(command, ctx.ScriptDir, nil)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("[ERROR] `%s` fallo.", command)
	}
	return nil
}

// flutterApkFromOutput resuelve la APK esperada o la más reciente de la carpeta.
func flutterApkFromOutput(ctx *project.ProjectContext, file string) (string, error) {
	dir := flutterApkOutputDir(ctx)
	path := filepath.Join(dir, file)
	if fileExists(path) {
		return path, nil
	}
	best := shell.NewestArtifact(dir, []string{"apk"})
	if best == "" {
		return "", fmt.Errorf("[ERROR] No se encontro la APK en %s", dir)
	}
	return best, nil
}

// flutterBuildApkArch compila el APK release de una arquitectura.
func flutterBuildApkArch(ctx *project.ProjectContext, platform, label string) (string, error) {
	if err := ensurePubget(ctx); err != nil {
		return "", err
	}
	if err := runFlutterApk(ctx, "--target-platform "+platform); err != nil {
		return "", err
	}
	apk, err := flutterApkFromOutput(ctx, "app-release.apk")
	if err != nil {
		return "", err
	}
	return copyApkToBin(ctx, apk, flutterApkBase(ctx, label))
}

// flutterBuildApkUniversal compila una APK con todas las ABIs.
func flutterBuildApkUniversal(ctx *project.ProjectContext) (string, error) {
	if err := ensurePubget(ctx); err != nil {
		return "", err
	}
	if err := runFlutterApk(ctx, ""); err != nil {
		return "", err
	}
	apk, err := flutterApkFromOutput(ctx, "app-release.apk")
	if err != nil {
		return "", err
	}
	return copyApkToBin(ctx, apk, flutterApkBase(ctx, ""))
}

// flutterBuildApksAll genera tres APK: universal primero (se copia **antes** de
// los splits, porque el build siguiente reescribe `app-release.apk`) y luego
// arm64/armv7.
func flutterBuildApksAll(ctx *project.ProjectContext) ([]string, error) {
	if err := ensurePubget(ctx); err != nil {
		return nil, err
	}

	var artifacts []string

	if err := runFlutterApk(ctx, ""); err != nil {
		return nil, err
	}
	universal, err := flutterApkFromOutput(ctx, "app-release.apk")
	if err != nil {
		return nil, err
	}
	copied, err := copyApkToBin(ctx, universal, flutterApkBase(ctx, ""))
	if err != nil {
		return nil, err
	}
	artifacts = append(artifacts, copied)

	if err := runFlutterApk(ctx, "--split-per-abi"); err != nil {
		return nil, err
	}
	for _, split := range []struct{ file, label string }{
		{"app-arm64-v8a-release.apk", "arm64"},
		{"app-armeabi-v7a-release.apk", "armv7"},
	} {
		apk, err := flutterApkFromOutput(ctx, split.file)
		if err != nil {
			return nil, err
		}
		copied, err := copyApkToBin(ctx, apk, flutterApkBase(ctx, split.label))
		if err != nil {
			return nil, err
		}
		artifacts = append(artifacts, copied)
	}

	return artifacts, nil
}

// hasNativeLibs indica si el módulo Kotlin trae librerías nativas (.so).
func hasNativeLibs(moduleDir string) bool {
	var walk func(dir string) bool
	walk = func(dir string) bool {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return false
		}
		for _, e := range entries {
			p := filepath.Join(dir, e.Name())
			if e.IsDir() {
				if walk(p) {
					return true
				}
			} else if strings.EqualFold(filepath.Ext(p), ".so") {
				return true
			}
		}
		return false
	}
	return walk(filepath.Join(moduleDir, "src", "main", "jniLibs"))
}

// writeAbiInitScript fija la ABI del build antes de que AGP lea el DSL.
//
// El `afterEvaluate` se registra desde `beforeProject` para quedar delante del
// de AGP; con `projectsEvaluated` ya sería tarde. abi vacío = splits.
func writeAbiInitScript(abi string) (string, error) {
	var b strings.Builder
	b.WriteString("// Generado por Compass: ABIs del build release.\n")
	b.WriteString("gradle.beforeProject { p ->\n")
	b.WriteString("    p.afterEvaluate {\n")
	b.WriteString("        def android = p.extensions.findByName('android')\n")
	b.WriteString("        if (android == null) { return }\n")
	if abi != "" {
		b.WriteString("        android.splits.abi.enable = false\n")
		b.WriteString("        android.defaultConfig.ndk.abiFilters.clear()\n")
		fmt.Fprintf(&b, "        android.defaultConfig.ndk.abiFilters.add('%s')\n", abi)
	} else {
		b.WriteString("        android.splits.abi.enable = true\n")
		b.WriteString("        android.splits.abi.reset()\n")
		b.WriteString("        android.splits.abi.include 'arm64-v8a', 'armeabi-v7a'\n")
		b.WriteString("        android.splits.abi.universalApk = true\n")
	}
	b.WriteString("    }\n}\n")

	f, err := os.CreateTemp("", "compass-kotlin-abis-*.gradle")
	if err != nil {
		return "", fmt.Errorf("no se pudo escribir el init script: %w", err)
	}
	path := f.Name()
	if _, err := f.WriteString(b.String()); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	return path, nil
}

// kotlinAssembleRelease ejecuta :assembleRelease con el init script opcional.
func kotlinAssembleRelease(ctx *project.ProjectContext, init string) (bool, error) {
	module := gradleModule(ctx)
	var command string
	if init != "" {
		command = gradlewCmd(fmt.Sprintf("--init-script %s %s:assembleRelease", shell.PsQuote(init), module))
	} else {
		command = gradlewCmd(fmt.Sprintf("%s:assembleRelease", module))
	}
	fmt.Println()
	fmt.Println("[INFO] Ejecutando: " + command)
	fmt.Println()
	return shell.RunShellStatus(command, ctx.ScriptDir, kotlinSigningEnv(ctx))
}

// kotlinNewestMatching busca la APK más reciente cuyo nombre contenga fragment.
func kotlinNewestMatching(dir, fragment string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	best := ""
	var bestTime time.Time
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".apk") {
			continue
		}
		if !strings.Contains(strings.ToLower(e.Name()), fragment) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if best == "" || info.ModTime().After(bestTime) {
			best = filepath.Join(dir, e.Name())
			bestTime = info.ModTime()
		}
	}
	return best
}

// kotlinBuildApkArch compila el APK release de una ABI.
func kotlinBuildApkArch(ctx *project.ProjectContext, abi, label string) (string, error) {
	fmt.Printf("\n[INFO] Compilando Android APK %s (Release)...\n\n", abi)
	if err := ensureGradle(ctx); err != nil {
		return "", err
	}

	init, err := writeAbiInitScript(abi)
	if err != nil {
		return "", err
	}
	built, err := kotlinAssembleRelease(ctx, init)
	_ = os.Remove(init)
	if err != nil {
		return "", err
	}
	if !built {
		return "", fmt.Errorf("[ERROR] Gradle fallo en `assembleRelease` (%s).", abi)
	}

	dir := kotlinApkOutputDir(ctx)
	src := filepath.Join(dir, "app-release.apk")
	if !fileExists(src) {
		src = shell.NewestArtifact(dir, []string{"apk"})
	}
	if src == "" {
		return "", fmt.Errorf("[ERROR] No se encontro la APK en %s", dir)
	}
	return shell.RenameArtifact(src, kotlinApkBase(ctx, label)), nil
}

// kotlinBuildApkUniversal compila una APK sin splits; se instala si hay teléfono.
func kotlinBuildApkUniversal(ctx *project.ProjectContext) (string, error) {
	fmt.Println("\n[INFO] Compilando Android APK universal (Release)...")
	if err := ensureGradle(ctx); err != nil {
		return "", err
	}
	built, err := kotlinAssembleRelease(ctx, "")
	if err != nil {
		return "", err
	}
	if !built {
		return "", fmt.Errorf("[ERROR] Gradle fallo en `assembleRelease`.")
	}

	dir := kotlinApkOutputDir(ctx)
	src := filepath.Join(dir, "app-release.apk")
	if !fileExists(src) {
		src = shell.NewestArtifact(dir, []string{"apk"})
	}
	if src == "" {
		return "", fmt.Errorf("[ERROR] No se encontro la APK en %s", dir)
	}
	apk := shell.RenameArtifact(src, kotlinApkBase(ctx, ""))
	return apk, nil
}

// kotlinBuildApksAll genera arm64 + armv7 + universal en una sola pasada.
func kotlinBuildApksAll(ctx *project.ProjectContext) ([]string, error) {
	fmt.Println("\n[INFO] Compilando Android APK arm64 + armv7 + universal (Release)...")
	if err := ensureGradle(ctx); err != nil {
		return nil, err
	}

	init, err := writeAbiInitScript("")
	if err != nil {
		return nil, err
	}
	built, err := kotlinAssembleRelease(ctx, init)
	_ = os.Remove(init)
	if err != nil {
		return nil, err
	}
	if !built {
		return nil, fmt.Errorf("[ERROR] Gradle fallo en `assembleRelease` (splits).")
	}

	dir := kotlinApkOutputDir(ctx)
	var artifacts []string
	for _, split := range []struct{ fragment, label string }{
		{"arm64-v8a", "arm64"},
		{"armeabi-v7a", "armv7"},
	} {
		src := kotlinNewestMatching(dir, split.fragment)
		if src == "" {
			return nil, fmt.Errorf("[ERROR] Gradle no dejo la APK %s en %s", split.fragment, dir)
		}
		artifacts = append(artifacts, shell.RenameArtifact(src, kotlinApkBase(ctx, split.label)))
	}

	universal := kotlinNewestMatching(dir, "universal")
	if universal == "" {
		return nil, fmt.Errorf("[ERROR] Gradle no dejo la APK universal en %s", dir)
	}
	universal = shell.RenameArtifact(universal, kotlinApkBase(ctx, ""))
	artifacts = append(artifacts, universal)

	return artifacts, nil
}
