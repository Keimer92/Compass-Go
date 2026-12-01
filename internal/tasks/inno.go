package tasks

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"compass/internal/shell"
)

// Plantilla Inno compartida por los instaladores genericos (exe unico y carpeta
// completa). Las secciones variables se sustituyen desde Go antes de invocar ISCC.
//
//go:embed assets/app-installer.iss
var appInstallerTemplate string

//go:embed assets/make_wizard_images.ps1
var innoWizardScript string

// innoValue escapa un valor para una cadena entre comillas de Inno Setup: una
// comilla literal se duplica. A diferencia de NSIS, '$' y '{' no se escapan.
func innoValue(s string) string {
	return strings.ReplaceAll(s, `"`, `""`)
}

// locateISCC devuelve la ruta de ISCC.exe (o "ISCC" si esta en el PATH) y ""
// si Inno Setup no esta instalado.
func locateISCC() string {
	if commandExists("ISCC") {
		return "ISCC"
	}
	roots := []string{
		os.Getenv("ProgramFiles"),
		os.Getenv("ProgramFiles(x86)"),
		os.Getenv("ProgramW6432"),
	}
	for _, root := range roots {
		if root == "" {
			continue
		}
		// Preferir la version 7; admitir versiones anteriores solo como fallback
		// porque la sintaxis de la plantilla es compatible con Inno 6.
		for _, name := range []string{"Inno Setup 7", "Inno Setup 6"} {
			cand := filepath.Join(root, name, "ISCC.exe")
			if fileExists(cand) {
				return cand
			}
		}
		matches, _ := filepath.Glob(filepath.Join(root, "Inno Setup*", "ISCC.exe"))
		if len(matches) > 0 {
			return matches[0]
		}
	}
	return ""
}

// isccEnv inyecta la carpeta de ISCC en el PATH del compilador. ISCC resuelve
// sus propias DLLs desde su directorio, pero Some helpers externos las buscan
// en el PATH.
func isccEnv(iscc string) map[string]string {
	if !filepath.IsAbs(iscc) {
		return nil
	}
	return map[string]string{"PATH": filepath.Dir(iscc) + ";" + os.Getenv("PATH")}
}

// runInnoCompiler compila el .iss con Inno Setup. /Qp evita cuadros de dialogo
// interactivos sin ocultar los errores de compilacion en la consola.
func runInnoCompiler(iscc, scriptPath, dir string) error {
	ok, err := shell.RunProgram(iscc, []string{"/Qp", scriptPath}, dir, isccEnv(iscc))
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("ISCC no pudo generar el instalador")
	}
	return nil
}

// prepareWizardImages genera las imagenes del asistente (164x314 y 55x55)
// desde el icono del proyecto. Si PowerShell o el icono faltan, Inno usa las
// suyas: el instalador se genera igual.
func prepareWizardImages(iconPath, appName, dir string) (string, string) {
	if iconPath == "" || !fileExists(iconPath) {
		return "", ""
	}
	scriptPath := filepath.Join(dir, "make_wizard_images.ps1")
	if err := os.WriteFile(scriptPath, []byte(innoWizardScript), 0o644); err != nil {
		fmt.Printf("[WARN] No se pudo escribir el generador de imagenes: %v\n", err)
		return "", ""
	}
	wizard := filepath.Join(dir, "installer_wizard.bmp")
	small := filepath.Join(dir, "installer_small.bmp")
	ok, err := shell.RunProgram("powershell", []string{
		"-NoLogo", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", scriptPath,
		"-Icon", iconPath, "-AppName", appName,
		"-OutWizard", wizard, "-OutSmall", small,
	}, dir, nil)
	if err != nil || !ok || !fileExists(wizard) || !fileExists(small) {
		fmt.Println("[WARN] No se generaron las imagenes del asistente; Inno usara las suyas.")
		return "", ""
	}
	return wizard, small
}

type innoScriptOptions struct {
	appName, version, exeName, outFile, regKey string
	iconPath, wizard, small                    string
	files, uninstall                           string
}

// innoIconBlocks genera las directivas de marca y los accesos. Si el proyecto
// no trae .ico, el icono del propio exe es el que usa Inno.
func innoIconBlocks(iconPath, wizard, small, appName, exeName string) (setupIcon, uninstIcon, wizardImages, startIcon, desktopIcon string) {
	// Los bloques se inyectan como valor de reemplazo: NewReplacer no vuelve a
	// procesarlos, asi que aqui se interpolan el nombre y el exe directamente.
	name, exe := innoValue(appName), innoValue(exeName)
	if iconPath != "" {
		setupIcon = "SetupIconFile=" + innoValue(iconPath)
		uninstIcon = `UninstallDisplayIcon={app}\app.ico`
		startIcon = `Name: "{group}\` + name + `"; Filename: "{app}\` + exe + `"; IconFilename: "{app}\app.ico"; Comment: "Abrir ` + name + `"; Tasks: startmenuicon`
		desktopIcon = `Name: "{autodesktop}\` + name + `"; Filename: "{app}\` + exe + `"; IconFilename: "{app}\app.ico"; Tasks: desktopicon`
	} else {
		uninstIcon = `UninstallDisplayIcon={app}\` + exe + `,0`
		startIcon = `Name: "{group}\` + name + `"; Filename: "{app}\` + exe + `"; Comment: "Abrir ` + name + `"; Tasks: startmenuicon`
		desktopIcon = `Name: "{autodesktop}\` + name + `"; Filename: "{app}\` + exe + `"; Tasks: desktopicon`
	}
	if wizard != "" && small != "" {
		wizardImages = "WizardImageFile=" + innoValue(wizard) + "\nWizardSmallImageFile=" + innoValue(small)
	}
	return setupIcon, uninstIcon, wizardImages, startIcon, desktopIcon
}

// renderInnoScript sustituye los marcadores de la plantilla compartida. Los
// bloques de archivos llegan ya renderizados porque dependen del tipo de
// release (exe unico o carpeta completa).
func renderInnoScript(o innoScriptOptions) string {
	setupIcon, uninstIcon, wizardImages, startIcon, desktopIcon := innoIconBlocks(o.iconPath, o.wizard, o.small, o.appName, o.exeName)
	base := filepath.Base(o.outFile)
	if ext := filepath.Ext(base); strings.EqualFold(ext, ".exe") {
		base = strings.TrimSuffix(base, ext)
	}
	return strings.NewReplacer(
		"@APPNAME@", innoValue(o.appName),
		"@APPVER@", innoValue(o.version),
		"@APPVERNUM@", innoNumericVersion(o.version),
		"@APPEXE@", innoValue(o.exeName),
		"@OUTFILEBASE@", innoValue(base),
		"@OUTFILEDIR@", innoValue(filepath.Dir(o.outFile)),
		"@REGKEY@", innoValue(o.regKey),
		"@SETUPICON@", setupIcon,
		"@UNINSTICON@", uninstIcon,
		"@WIZARDIMAGES@", wizardImages,
		"@STARTMENU_ICON@", startIcon,
		"@DESKTOP_ICON@", desktopIcon,
		"@PAYLOAD_FILES@", o.files,
		"@PAYLOAD_UNINSTALL@", o.uninstall,
	).Replace(appInstallerTemplate)
}

// innoNumericVersion convierte "1.2.3" o "1.2.3-beta.1" en "1.2.3.0", que es
// lo que exigen las directivas VersionInfo* de Inno Setup.
func innoNumericVersion(v string) string {
	parts := strings.Split(strings.SplitN(v, "-", 2)[0], ".")
	num := make([]string, 4)
	for i := range num {
		digits := ""
		if i < len(parts) {
			for _, r := range parts[i] {
				if r < '0' || r > '9' {
					break
				}
				digits += string(r)
			}
		}
		if digits == "" {
			digits = "0"
		}
		num[i] = digits
	}
	return strings.Join(num, ".")
}
