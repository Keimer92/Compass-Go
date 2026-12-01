package tasks

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"compass/internal/project"
)

// nsisValue escapa un valor para el project.nsi que genera el propio Wails.
// Los instaladores genericos ya no usan NSIS, pero este parche sigue vivo
// porque `wails3 task package` todavia empaqueta con makensis.
func nsisValue(s string) string {
	s = strings.ReplaceAll(s, "$", "$$")
	s = strings.ReplaceAll(s, `"`, "''")
	return s
}

// whatsappInstallerPayload describe los archivos del motor que deben viajar
// dentro del instalador generico.
type whatsappInstallerPayload struct {
	NodeExe   string
	BundleDir string
}

// whatsappInstallerInfo devuelve el payload del motor si el proyecto lo usa y
// los archivos estan disponibles. En caso contrario devuelve nil.
func whatsappInstallerInfo(ctx *project.ProjectContext) *whatsappInstallerPayload {
	if !projectUsesWhatsappEngine(ctx) {
		return nil
	}
	node, bundle := whatsappPayloadPaths(ctx)
	if !whatsappPayloadValid(bundle) {
		return nil
	}
	return &whatsappInstallerPayload{NodeExe: node, BundleDir: bundle}
}

// renderAppInstallerScript genera el .iss del instalador de un solo exe.
// Separado de buildAppInstaller para comprobar los bloques del kit sin invocar
// ISCC.
func renderAppInstallerScript(appName, version, exePath, iconPath, outFile, regKey, wizard, small string, wa *whatsappInstallerPayload) string {
	exe := filepath.Base(exePath)
	files := ""
	if iconPath != "" {
		files += `Source: "` + innoValue(iconPath) + `"; DestDir: "{app}"; DestName: "app.ico"; Flags: ignoreversion` + "\n"
	}
	files += `Source: "` + innoValue(exePath) + `"; DestDir: "{app}"; DestName: "` + innoValue(exe) + `"; Flags: ignoreversion` + "\n"
	uninstall := ""
	if wa != nil && wa.BundleDir != "" {
		if wa.NodeExe != "" {
			files += `Source: "` + innoValue(wa.NodeExe) + `"; DestDir: "{app}\resources"; DestName: "node.exe"; Flags: ignoreversion` + "\n"
		}
		files += `Source: "` + innoValue(filepath.Join(wa.BundleDir, "*")) + `"; DestDir: "{app}\resources\whatsapp-engine-bundle"; Flags: ignoreversion recursesubdirs createallsubdirs` + "\n"
		uninstall += `Type: files; Name: "{app}\resources\node.exe"` + "\n" +
			`Type: filesandordirs; Name: "{app}\resources\whatsapp-engine-bundle"` + "\n" +
			`Type: dirifempty; Name: "{app}\resources"` + "\n"
	}
	return renderInnoScript(innoScriptOptions{
		appName: appName, version: version, exeName: exe,
		outFile: outFile, regKey: regKey, iconPath: iconPath,
		wizard: wizard, small: small, files: files, uninstall: uninstall,
	})
}

// buildAppInstaller genera "<Nombre> v<ver> [arch] Setup.exe" junto al
// ejecutable del proyecto, con tres accesos directos marcados y la opcion de
// ejecutar ahora. wa puede ser nil si el proyecto no usa el motor de WhatsApp.
func buildAppInstaller(appName, version, label, exePath, iconPath string, wa *whatsappInstallerPayload) (string, error) {
	if appName == "" {
		appName = sanitizeAppName(strings.TrimSuffix(filepath.Base(exePath), filepath.Ext(exePath)))
	}
	if appName == "" {
		appName = "App"
	}
	regKey := sanitizeAppName(appName)
	if regKey == "" {
		regKey = "App"
	}
	iconPath = validIcon(iconPath)

	iscc := locateISCC()
	if iscc == "" {
		return "", fmt.Errorf("Inno Setup 7 (`ISCC.exe`) no encontrado; instala Inno Setup 7 para generar el instalador")
	}

	dir := filepath.Dir(exePath)
	outFile := filepath.Join(dir, artifactBase(appName, version, label)+" Setup.exe")
	tmp, err := os.MkdirTemp("", "compass-inno-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	wizard, small := prepareWizardImages(iconPath, appName, tmp)
	script := renderAppInstallerScript(appName, version, exePath, iconPath, outFile, regKey, wizard, small, wa)
	scriptPath := filepath.Join(tmp, "app.iss")
	if err := os.WriteFile(scriptPath, []byte(script), 0o644); err != nil {
		return "", err
	}

	fmt.Printf("\n[INFO] Generando instalador: %s\n", filepath.Base(outFile))
	if err := runInnoCompiler(iscc, scriptPath, tmp); err != nil {
		return "", err
	}
	if !fileExists(outFile) {
		return "", fmt.Errorf("ISCC no pudo generar el instalador de %s", appName)
	}
	return outFile, nil
}

// validIcon descarta rutas de icono que no existen para no pasarle a Inno un
// Source inexistente (la compilacion fallaria).
func validIcon(iconPath string) string {
	if iconPath != "" && fileExists(iconPath) {
		return iconPath
	}
	return ""
}

// findProjectIcon busca un .ico del propio proyecto para la marca del instalador.
func findProjectIcon(ctx *project.ProjectContext) string {
	for _, rel := range []string{
		"build/windows/icon.ico",
		"assets/icon/Icon.ico",
		"assets/icon.ico",
		"resources/icon.ico",
		"icon.ico",
	} {
		p := filepath.Join(ctx.ScriptDir, filepath.FromSlash(rel))
		if fileExists(p) {
			return p
		}
	}
	return ""
}

// withAppInstaller devuelve [exe] o [exe, instalador]. Si Inno Setup falta o
// falla, avisa y sigue con el portable: el release no se aborta por no poder
// empaquetar.
func withAppInstaller(ctx *project.ProjectContext, appName, version, label, exePath string) []string {
	installer, err := buildAppInstaller(appName, version, label, exePath, findProjectIcon(ctx), whatsappInstallerInfo(ctx))
	if err != nil {
		fmt.Printf("\n[WARN] No se genero el instalador: %v\n", err)
		return []string{exePath}
	}
	return []string{exePath, installer}
}
