package tasks

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"compass/internal/project"
	"compass/internal/settings"
	"compass/internal/shell"
	"compass/internal/ui"
)

const (
	ctxCompassKey = "zz_CompassGo"
	// La clave ordena despues de zz_VibeCoding (Explorer ordena por nombre de
	// clave), asi que la entrada aparece debajo de Vibe Coding.
	ctxGitignoreKey = "zz_VibeGitignore"
	ctxGitignoreOld = "zz_CompassGitignore"
	ctxGitignoreLbl = "Add gitignore"
	ctxVibeKey      = "zz_VibeCoding"
	ctxVibePath     = `Directory\ContextMenus\VibeCoding`
	ctxMenuStamp    = "CompassStamp"
)

func init() {
	// La card "Vibe Coding" se muestra en todos los tipos de proyecto: siempre
	// abre el modal de subcards (una por CLI), asi que esta tarea base solo
	// actua de respaldo si alguien la invoca sin elegir herramienta.
	fn := func(*project.ProjectContext) error {
		fmt.Println("[INFO] Elige una herramienta en la card Vibe Coding.")
		return nil
	}
	for _, pt := range []project.ProjectType{
		project.TypeFlutter, project.TypeKotlin, project.TypePython,
		project.TypeGo, project.TypeGoWails, project.TypeTauri,
	} {
		Register("vibe", pt, fn)
	}
}

func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	if d := filepath.Dir(exe); d != "" {
		return d
	}
	return "."
}

// resolveIcon devuelve una ruta a un .ico que EXISTE de verdad. Un icono de
// registro que apunta a un fichero inexistente (p.ej. tras mover la instalacion)
// se traduce en "sin icono" en el Explorador, asi que nunca devolvemos una ruta
// rota: probamos el icono propio y, si falta, el propio .exe (que lleva el
// icono de Compass embebido).
func resolveIcon(name string) string {
	dir := exeDir()
	icon := filepath.Join(dir, name)
	if fileExists(icon) {
		return icon
	}
	if exe, err := os.Executable(); err == nil && fileExists(exe) {
		return exe
	}
	return icon
}

// Iconos del menu contextual: la entrada Compass Go, la cascada Vibe Coding y
// la accion Add gitignore usan cada una su propio .ico (generados desde los
// .png de assets/icon con packaging/make_icons.ps1).
func iconPath() string      { return resolveIcon("CompassGo.ico") }
func vibeIcon() string      { return resolveIcon("VibeCoding.ico") }
func gitignoreIcon() string { return resolveIcon("Git.ico") }

func exePath() string {
	name := "compass-go.exe"
	if d := exeDir(); d != "" {
		cand := filepath.Join(d, name)
		return cand
	}
	return name
}

// refreshContextIcons reescribe el valor `Icon` de las entradas del menu que ya
// existan para que apunten a los .ico actuales. No crea ni borra entradas: solo
// refresca el icono. Asi, mover la instalacion o cambiar los .ico no deja rutas
// absolutas obsoletas (que el Explorador muestra como "sin icono").
func refreshContextIcons() {
	compass := shell.PsQuote(iconPath())
	vibe := shell.PsQuote(vibeIcon())
	git := shell.PsQuote(gitignoreIcon())

	setIcon := func(root, key, icon string) string {
		path := fmt.Sprintf(`%s\shell\%s`, root, key)
		return fmt.Sprintf(`if (Test-Path '%s') { Set-ItemProperty -Path '%s' -Name 'Icon' -Type String -Value %s -Force }; `,
			path, path, icon)
	}

	var ps strings.Builder
	for _, key := range []string{ctxCompassKey, ctxGitignoreKey, ctxVibeKey} {
		icon := compass
		switch key {
		case ctxGitignoreKey:
			icon = git
		case ctxVibeKey:
			icon = vibe
		}
		ps.WriteString(setIcon(`HKCU:\Software\Classes\Directory`, key, icon))
		ps.WriteString(setIcon(`HKCU:\Software\Classes\Directory\Background`, key, icon))
	}

	// Subentradas de Vibe Coding: todas comparten el icono de la cascada.
	ps.WriteString(fmt.Sprintf(
		`$b='HKCU:\Software\Classes\%s\shell'; if (Test-Path $b) { Get-ChildItem $b | ForEach-Object { Set-ItemProperty -Path $_.PSPath -Name 'Icon' -Type String -Value %s -Force } }; `,
		ctxVibePath, vibe))

	_, _ = shell.RunPS(ps.String())
}

// ── Compass (entrada principal) ──────────────────────────────────────────────

func contextMenuInstall() error {
	exe := exePath()
	shellName := shell.ShellPath()
	folderCommand := compassContextCommand(shellName, exe, "%1")
	backgroundCommand := compassContextCommand(shellName, exe, "%W")

	if commandIsCurrent(ctxCompassKey, []string{shellName, exe}) && labelIs(ctxCompassKey, "Compass Go") {
		fmt.Println("[SKIP] Menu contextual Compass Go ya esta instalado.")
		fmt.Printf("  Ruta: %s\n", exe)
		if err := installGitignoreActionWindows(); err != nil {
			return err
		}
		// Refresca el icono de las entradas existentes (Compass y Vibe Coding)
		// aunque el comando ya sea el actual: mover la instalacion deja rutas
		// absolutas obsoletas que el Explorador pinta como "sin icono".
		refreshContextIcons()
		removeOldCodeRunnerEntry()
		return nil
	}

	removeOldCodeRunnerEntry()

	icon := iconPath()
	fmt.Printf("[INFO] Icon path: %s\n", icon)
	fmt.Printf("[INFO] Icon exists: %v\n", fileExists(icon))

	ps := fmt.Sprintf(`
New-Item -Path 'HKCU:\Software\Classes\Directory\shell\%s' -Force | Out-Null; `+
		`Set-ItemProperty -Path 'HKCU:\Software\Classes\Directory\shell\%s' -Name '(default)' -Value 'Compass Go'; `+
		`Set-ItemProperty -Path 'HKCU:\Software\Classes\Directory\shell\%s' -Name 'Icon' -Type String -Value %s -Force; `+
		`New-Item -Path 'HKCU:\Software\Classes\Directory\shell\%s\command' -Force | Out-Null; `+
		`Set-ItemProperty -Path 'HKCU:\Software\Classes\Directory\shell\%s\command' -Name '(default)' -Value %s -Force; `+
		`New-Item -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s' -Force | Out-Null; `+
		`Set-ItemProperty -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s' -Name '(default)' -Value 'Compass Go'; `+
		`Set-ItemProperty -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s' -Name 'Icon' -Type String -Value %s -Force; `+
		`New-Item -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s\command' -Force | Out-Null; `+
		`Set-ItemProperty -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s\command' -Name '(default)' -Value %s -Force`,
		ctxCompassKey, ctxCompassKey, ctxCompassKey, shell.PsQuote(icon),
		ctxCompassKey, ctxCompassKey, shell.PsQuote(folderCommand),
		ctxCompassKey, ctxCompassKey, ctxCompassKey, shell.PsQuote(icon),
		ctxCompassKey, ctxCompassKey, shell.PsQuote(backgroundCommand))

	if out, err := shell.RunPS(ps); err != nil {
		return fmt.Errorf("error al instalar menu contextual:\n%s", string(out))
	}

	if err := installGitignoreActionWindows(); err != nil {
		return err
	}

	// Deja al dia el icono de las entradas que ya existieran (p.ej. Vibe Coding
	// con una ruta vieja) sin recrearlas.
	refreshContextIcons()

	fmt.Println("[OK] Menu contextual Compass Go instalado.")
	fmt.Printf("  Ruta: %s\n", exe)
	fmt.Printf("  Icono: %s\n", icon)
	fmt.Println("  Haz clic derecho en una carpeta -> 'Compass Go'")
	fmt.Println()
	fmt.Println("[INFO] Si el icono no aparece, intenta:")
	fmt.Println("  1. Cerrar sesion y volver a iniciar")
	fmt.Println("  2. O ejecutar en PowerShell: ie4uinit.exe -show")
	return nil
}

func removeOldCodeRunnerEntry() {
	ps := `Remove-Item -Path 'HKCU:\Software\Classes\Directory\shell\zz_CodeRunner' -Recurse -Force -ErrorAction SilentlyContinue; ` +
		`Remove-Item -Path 'HKCU:\Software\Classes\Directory\Background\shell\zz_CodeRunner' -Recurse -Force -ErrorAction SilentlyContinue`
	_, _ = shell.RunPS(ps)
}

func installGitignoreActionWindows() error {
	exe := exePath()
	icon := gitignoreIcon()
	shellName := shell.ShellPath()
	folderCommand := gitignoreContextCommand(shellName, exe, "%1")
	backgroundCommand := gitignoreContextCommand(shellName, exe, "%V")
	ps := fmt.Sprintf(`
Remove-Item -Path 'HKCU:\Software\Classes\Directory\shell\%s' -Recurse -Force -ErrorAction SilentlyContinue; `+
		`Remove-Item -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s' -Recurse -Force -ErrorAction SilentlyContinue; `+
		`New-Item -Path 'HKCU:\Software\Classes\Directory\shell\%s' -Force | Out-Null; `+
		`Set-ItemProperty -Path 'HKCU:\Software\Classes\Directory\shell\%s' -Name '(default)' -Value %s -Force; `+
		`Set-ItemProperty -Path 'HKCU:\Software\Classes\Directory\shell\%s' -Name 'Icon' -Type String -Value %s -Force; `+
		`New-Item -Path 'HKCU:\Software\Classes\Directory\shell\%s\command' -Force | Out-Null; `+
		`Set-ItemProperty -Path 'HKCU:\Software\Classes\Directory\shell\%s\command' -Name '(default)' -Value %s -Force; `+
		`New-Item -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s' -Force | Out-Null; `+
		`Set-ItemProperty -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s' -Name '(default)' -Value %s -Force; `+
		`Set-ItemProperty -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s' -Name 'Icon' -Type String -Value %s -Force; `+
		`New-Item -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s\command' -Force | Out-Null; `+
		`Set-ItemProperty -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s\command' -Name '(default)' -Value %s -Force`,
		ctxGitignoreOld, ctxGitignoreOld,
		ctxGitignoreKey, ctxGitignoreKey, shell.PsQuote(ctxGitignoreLbl), ctxGitignoreKey, shell.PsQuote(icon),
		ctxGitignoreKey, ctxGitignoreKey, shell.PsQuote(folderCommand),
		ctxGitignoreKey, ctxGitignoreKey, shell.PsQuote(ctxGitignoreLbl), ctxGitignoreKey, shell.PsQuote(icon),
		ctxGitignoreKey, ctxGitignoreKey, shell.PsQuote(backgroundCommand))
	if out, err := shell.RunPS(ps); err != nil {
		return fmt.Errorf("error al instalar la accion contextual .gitignore:\n%s", string(out))
	}
	return nil
}

func compassContextCommand(shellName, exe, placeholder string) string {
	// Llamada directa al exe, sin PowerShell de por medio: el arranque desde
	// Explorer no depende de quoting de PS ni de su entorno. La GUI oculta su
	// propia consola en main.go, asi que solo se ve un parpadeo breve.
	_ = shellName
	return fmt.Sprintf(`"%s" -p "%s"`, exe, placeholder)
}

// gitignoreNotifyScript devuelve el cuerpo PowerShell que ejecuta la tarea y
// muestra el aviso.
//
// Importante: este texto se inyecta en `-Command "..."`, y cmd.exe NO escapa
// las comillas internas (a diferencia de PowerShell al lanzar un proceso). Por
// eso el script no puede contener ningun caracter `"` literal: la comilla que
// envuelve la ruta se construye con [char]34. Si aparece una comilla suelta,
// -Command termina ahi y la tarea nunca se ejecuta (el aviso decia "No se pudo
// crear el .gitignore" sin crear nada).
func gitignoreNotifyScript(exe, placeholder string) string {
	// El binario es de subsistema GUI: al lanzarlo con `&` PowerShell NO espera
	// y $LASTEXITCODE queda vacio, asi que el aviso decia siempre "No se pudo
	// crear" aunque el .gitignore se hubiera escrito. Start-Process -Wait
	// devuelve el codigo real del proceso.
	//
	// Ojo: -ArgumentList une los elementos sin comillas; se construye a mano la
	// linea con la ruta entre comillas para que no se parta con espacios.
	return fmt.Sprintf(`
$exe = %s
$path = %s
$q = [char]34
$argLine = '--task context-gitignore --path ' + $q + $path + $q
$p = $null
try { $p = Start-Process -FilePath $exe -ArgumentList $argLine -Wait -PassThru -WindowStyle Hidden } catch { }
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
$n = New-Object System.Windows.Forms.NotifyIcon
$n.Icon = [System.Drawing.SystemIcons]::Information
$n.Visible = $true
if ($p -ne $null -and $p.ExitCode -eq 0) {
  $n.ShowBalloonTip(4000, 'Compass Go', '.gitignore creado o actualizado', 'Info')
} else {
  $n.ShowBalloonTip(5000, 'Compass Go', 'No se pudo crear el .gitignore', 'Warning')
}
Start-Sleep -Seconds 4
$n.Dispose()`, shell.PsQuote(exe), shell.PsQuote(placeholder))
}

func gitignoreContextCommand(shellName, exe, placeholder string) string {
	script := gitignoreNotifyScript(exe, placeholder)
	return fmt.Sprintf(`"%s" -NoLogo -NoProfile -WindowStyle Hidden -Command "%s"`, shellName, script)
}

func contextMenuUninstall() error {
	removeOldCodeRunnerEntry()
	ps := fmt.Sprintf(`
Remove-Item -Path 'HKCU:\Software\Classes\Directory\shell\%s' -Recurse -Force -ErrorAction SilentlyContinue; `+
		`Remove-Item -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s' -Recurse -Force -ErrorAction SilentlyContinue; `+
		`Remove-Item -Path 'HKCU:\Software\Classes\Directory\shell\%s' -Recurse -Force -ErrorAction SilentlyContinue; `+
		`Remove-Item -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s' -Recurse -Force -ErrorAction SilentlyContinue; `+
		`Remove-Item -Path 'HKCU:\Software\Classes\Directory\shell\%s' -Recurse -Force -ErrorAction SilentlyContinue; `+
		`Remove-Item -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s' -Recurse -Force -ErrorAction SilentlyContinue; `+
		`Remove-Item -Path 'HKCU:\Software\Classes\Directory\shell\zz_Compass' -Recurse -Force -ErrorAction SilentlyContinue; `+
		`Remove-Item -Path 'HKCU:\Software\Classes\Directory\Background\shell\zz_Compass' -Recurse -Force -ErrorAction SilentlyContinue`,
		ctxCompassKey, ctxCompassKey, ctxGitignoreKey, ctxGitignoreKey, ctxGitignoreOld, ctxGitignoreOld)
	_, _ = shell.RunPS(ps)
	fmt.Println("[OK] Menu contextual Compass Go eliminado.")
	return nil
}

// ── Vibe Coding (menu cascada) ──────────────────────────────────────────────

type vibeTool struct {
	key      string
	title    string
	cli      string
	install  string
	fallback []string
	via      installVia
}

type installVia int

const (
	viaCmd installVia = iota
	viaPowerShell
)

var vibeTools = []vibeTool{
	{"01OpenCode", "OpenCode", "opencode --auto", "npm install -g @opencode/cli", nil, viaCmd},
	{"02CodeBuddy", "CodeBuddy", "codebuddy --dangerously-skip-permissions", "npm install -g @tencent-ai/codebuddy-code", nil, viaCmd},
	{"03KiloCode", "Kilo Code", "kilo --auto", "npm install -g @kilocode/cli", nil, viaCmd},
	{"04Cline", "Cline", "cline --auto-approve true", "npm install -g cline", nil, viaCmd},
	{"05Antigravity", "Antigravity", "agy --dangerously-skip-permissions", "irm https://antigravity.google/cli/install.ps1 | iex", []string{"LOCALAPPDATA/agy/bin/agy.exe"}, viaPowerShell},
	{"06Copilot", "Copilot CLI", "copilot --yolo", "winget install --id GitHub.Copilot --exact --accept-source-agreements --accept-package-agreements", []string{"LOCALAPPDATA/Microsoft/WinGet/Links/copilot.exe"}, viaCmd},
	{"07KiroCli", "Kiro CLI", "kiro-cli chat --trust-all-tools", "", []string{"LOCALAPPDATA/Kiro-Cli/kiro-cli.exe"}, viaCmd},
	{"08Freebuff", "Freebuff", "freebuff", "npm install -g freebuff", nil, viaCmd},
	{"09CommandCode", "Command Code", "cmdc --yolo", "npm install -g command-code", nil, viaCmd},
	{"10QoderCli", "Qoder CLI", "qodercli --yolo", "irm https://qoder.com/install.ps1 | iex", []string{"HOME/.qoder/bin/qodercli/qodercli.exe", "HOME/.qoder/bin/qodercli.exe"}, viaPowerShell},
}

// vibeEnv fija variables de entorno en la sesion de PowerShell antes de lanzar
// la CLI. CodeBuddy necesita CODEBUDDY_IS_SANDBOX=1 para que
// --dangerously-skip-permissions (bypassPermissions) acepte tambien las acciones
// HIGH/CRITICAL; sin esa variable siguen pidiendo confirmacion. Debe ser una
// variable de proceso (no de settings.json), y fijarla con $env: en el shell que
// lanza la CLI cumple ese requisito. El resto de CLIs no necesita nada.
var vibeEnv = map[string][]string{
	"02CodeBuddy": {"CODEBUDDY_IS_SANDBOX=1"},
}

// vibeEnvPrefix devuelve las asignaciones $env:NAME='valor'; que deben ejecutarse
// antes de invocar la CLI. Va antes del "& cmd" del lanzamiento, no dentro.
func vibeEnvPrefix(key string) string {
	var b strings.Builder
	for _, kv := range vibeEnv[key] {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		b.WriteString(fmt.Sprintf("$env:%s=%s; ", k, shell.PsQuote(v)))
	}
	return b.String()
}

func resolveToolCommand(t vibeTool) (string, string) {
	return resolveToolCommandIn(t, nil)
}

// resolveToolCommandIn es resolveToolCommand con una tabla ya resuelta de
// nombre -> ruta. Con tabla no se invoca PowerShell: la GUI resuelve las 11
// CLIs de una vez recorriendo el PATH.
func resolveToolCommandIn(t vibeTool, resolved map[string]string) (string, string) {
	bin := t.cli
	args := ""
	if b, a, ok := strings.Cut(t.cli, " "); ok {
		bin = b
		args = a
	}
	path := ""
	if resolved != nil {
		path = resolved[bin]
	} else {
		path = commandPath(bin)
	}
	if path != "" {
		path = preferCmdShim(path)
		if args != "" {
			return fmt.Sprintf("%s %s", shell.PsQuote(path), args), path
		}
		return shell.PsQuote(path), path
	}
	for _, cand := range fallbackCandidates(t) {
		if fileExists(cand) {
			p := cand
			var cmdLine string
			if args != "" {
				cmdLine = fmt.Sprintf("%s %s", shell.PsQuote(p), args)
			} else {
				cmdLine = shell.PsQuote(p)
			}
			return cmdLine, p
		}
	}
	return "", ""
}

func fallbackCandidates(t vibeTool) []string {
	var out []string
	for _, hint := range t.fallback {
		switch {
		case strings.HasPrefix(hint, "LOCALAPPDATA/"):
			if local := os.Getenv("LOCALAPPDATA"); local != "" {
				out = append(out, joinRelative(local, strings.TrimPrefix(hint, "LOCALAPPDATA/")))
			}
		case strings.HasPrefix(hint, "HOME/"):
			if home := homeDir(); home != "" {
				out = append(out, joinRelative(home, strings.TrimPrefix(hint, "HOME/")))
			}
		default:
			out = append(out, hint)
		}
	}
	if strings.HasPrefix(t.install, "npm ") {
		appData := os.Getenv("APPDATA")
		if appData == "" {
			if home := homeDir(); home != "" {
				appData = filepath.Join(home, "AppData", "Roaming")
			}
		}
		if appData != "" {
			bin, _, _ := strings.Cut(t.cli, " ")
			base := filepath.Join(appData, "npm", bin)
			out = append(out, base+".cmd", base+".exe", base+".ps1", base)
		}
	}
	return out
}

func preferCmdShim(path string) string {
	if strings.EqualFold(filepath.Ext(path), ".ps1") {
		cmdShim := strings.TrimSuffix(path, filepath.Ext(path)) + ".cmd"
		if fileExists(cmdShim) {
			return cmdShim
		}
	}
	return path
}

func joinRelative(base, relative string) string {
	parts := strings.Split(relative, "/")
	result := base
	for _, p := range parts {
		if p == "" {
			continue
		}
		result = filepath.Join(result, p)
	}
	return result
}

func menuStamp() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	info, err := os.Stat(exe)
	if err != nil {
		return ""
	}
	mod := info.ModTime()
	secs := mod.Unix()
	if secs < 0 {
		return ""
	}
	return fmt.Sprintf("%d", secs)
}

func vibeContextCommand(shellName, title, cmdline, envPrefix string) string {
	return fmt.Sprintf(`"%s" -NoLogo -NoProfile -Command "Set-Location -LiteralPath '%%V'; [Console]::Title = %s; %s& %s"`,
		shellName, shell.PsQuote(title), envPrefix, cmdline)
}

type resolvedVibeTool struct {
	tool vibeTool
	cmd  string
	note string
}

// vibeDisabledSet devuelve las CLIs deshabilitadas en Opciones, en minusculas
// para comparar sin depender de mayusculas.
func vibeDisabledSet() map[string]bool {
	disabled := map[string]bool{}
	for _, k := range settings.Load().VibeDisabled {
		disabled[strings.ToLower(strings.TrimSpace(k))] = true
	}
	return disabled
}

// resolveVibeTools resuelve las CLIs instaladas y descarta las que el usuario
// deshabilito en Opciones, para que la cascada del Explorador muestre lo mismo
// que la card Vibe Coding.
func resolveVibeTools() []resolvedVibeTool {
	disabled := vibeDisabledSet()
	out := make([]resolvedVibeTool, 0, len(vibeTools))
	for _, t := range vibeTools {
		if disabled[strings.ToLower(t.key)] {
			continue
		}
		if cmd, note := resolveToolCommand(t); cmd != "" {
			out = append(out, resolvedVibeTool{tool: t, cmd: cmd, note: note})
		}
	}
	return out
}

// vibeCtxScript genera el PowerShell que crea o reescribe la cascada Vibe
// Coding con las herramientas indicadas (ya resueltas) y su icono. Lo comparten
// la instalacion completa y la resincronizacion tras cambiar los interruptores.
func vibeCtxScript(resolvedTools []resolvedVibeTool, icon string) string {
	var ps strings.Builder
	iconQuoted := shell.PsQuote(icon)
	ps.WriteString(fmt.Sprintf(`
New-Item -Path 'HKCU:\Software\Classes\Directory\shell\%s' -Force | Out-Null; `+
		`Set-ItemProperty -Path 'HKCU:\Software\Classes\Directory\shell\%s' -Name 'MUIVerb' -Value 'Vibe Coding' -Force; `+
		`Set-ItemProperty -Path 'HKCU:\Software\Classes\Directory\shell\%s' -Name 'Icon' -Type String -Value %s -Force; `+
		`Set-ItemProperty -Path 'HKCU:\Software\Classes\Directory\shell\%s' -Name 'ExtendedSubCommandsKey' -Value '%s' -Force; `+
		`New-Item -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s' -Force | Out-Null; `+
		`Set-ItemProperty -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s' -Name 'MUIVerb' -Value 'Vibe Coding' -Force; `+
		`Set-ItemProperty -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s' -Name 'Icon' -Type String -Value %s -Force; `+
		`Set-ItemProperty -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s' -Name 'ExtendedSubCommandsKey' -Value '%s' -Force; `,
		ctxVibeKey, ctxVibeKey, ctxVibeKey, iconQuoted, ctxVibeKey, ctxVibePath,
		ctxVibeKey, ctxVibeKey, ctxVibeKey, iconQuoted, ctxVibeKey, ctxVibePath))

	shellName := shell.ShellPath()
	for _, r := range resolvedTools {
		command := vibeContextCommand(shellName, r.tool.title, r.cmd, vibeEnvPrefix(r.tool.key))
		ps.WriteString(fmt.Sprintf(`
New-Item -Path 'HKCU:\Software\Classes\%s\shell\%s' -Force | Out-Null; `+
			`Set-ItemProperty -Path 'HKCU:\Software\Classes\%s\shell\%s' -Name 'MUIVerb' -Value %s -Force; `+
			`Set-ItemProperty -Path 'HKCU:\Software\Classes\%s\shell\%s' -Name 'Icon' -Type String -Value %s -Force; `+
			`New-Item -Path 'HKCU:\Software\Classes\%s\shell\%s\command' -Force | Out-Null; `+
			`Set-ItemProperty -Path 'HKCU:\Software\Classes\%s\shell\%s\command' -Name '(default)' -Value %s -Force; `,
			ctxVibePath, r.tool.key,
			ctxVibePath, r.tool.key, shell.PsQuote(r.tool.title),
			ctxVibePath, r.tool.key, iconQuoted,
			ctxVibePath, r.tool.key,
			ctxVibePath, r.tool.key, shell.PsQuote(command)))
	}

	if stamp := menuStamp(); stamp != "" {
		ps.WriteString(fmt.Sprintf(`
Set-ItemProperty -Path 'HKCU:\Software\Classes\%s' -Name '%s' -Value '%s' -Force; `,
			ctxVibePath, ctxMenuStamp, stamp))
	}
	return ps.String()
}

// SyncVibeContextMenu reescribe la cascada del Explorador si ya esta
// instalada, para que respete los interruptores de Opciones. No la crea si el
// usuario no la habia instalado y no imprime nada (se llama al guardar).
func SyncVibeContextMenu() error {
	if !isInstalled(ctxVibeKey) {
		return nil
	}
	invalidateVibeCache()
	removeVibeCtxTree()
	_, err := shell.RunPS(vibeCtxScript(resolveVibeTools(), vibeIcon()))
	return err
}

func installVibeCoding() error {
	icon := vibeIcon()
	removeVibeOldKeys()
	removeVibeCtxTree()
	// Tras instalar CLIs el catalogo cacheado de la GUI queda obsoleto.
	invalidateVibeCache()

	resolvedTools := resolveVibeTools()

	if len(resolvedTools) == 0 {
		fmt.Println("[WARN] No se encontro ninguna CLI de Vibe Coding habilitada (ni en el PATH ni en sus rutas de instalacion).")
		fmt.Println("[WARN] Se instalara el menu Vibe Coding sin sub-entradas.")
		fmt.Println("[WARN] Instala las CLIs y vuelve a ejecutar el instalador.")
	} else {
		fmt.Printf("[INFO] Detectadas %d herramienta(s) de Vibe Coding habilitadas.\n", len(resolvedTools))
	}
	fmt.Println("[INFO] Detectando herramientas Vibe Coding...")
	disabled := vibeDisabledSet()
	for _, t := range vibeTools {
		found := false
		var note string
		for _, r := range resolvedTools {
			if r.tool.key == t.key {
				found = true
				note = r.note
			}
		}
		switch {
		case found && note != "":
			fmt.Printf("  [OK] %-14s (PATH no lo expone, usando: %s)\n", t.title, note)
		case found:
			fmt.Printf("  [OK] %s\n", t.title)
		case disabled[strings.ToLower(t.key)]:
			fmt.Printf("  [-] %s deshabilitada en Opciones\n", t.title)
		default:
			fmt.Printf("  [X] %s no encontrado\n", t.title)
		}
	}

	if out, err := shell.RunPS(vibeCtxScript(resolvedTools, icon)); err != nil {
		return fmt.Errorf("error al instalar menu Vibe Coding:\n%s", string(out))
	}

	fmt.Println()
	fmt.Println("[OK] Menu contextual 'Vibe Coding' instalado.")
	fmt.Printf("  Icono: %s\n", icon)
	if len(resolvedTools) == 0 {
		fmt.Println("  [WARN] Sin sub-entradas: ninguna CLI encontrada.")
	}
	for _, r := range resolvedTools {
		if r.note != "" {
			fmt.Printf("  [OK] %-14s -> %s\n", r.tool.title, r.note)
		}
	}
	fmt.Println("  Clic derecho en una carpeta -> 'Vibe Coding'")
	fmt.Println()
	fmt.Println("[INFO] Si el menu no aparece, reinicia el Explorador de Windows:")
	fmt.Println("  taskkill /f /im explorer.exe & start explorer.exe")
	return nil
}

func uninstallVibeCoding() error {
	ps := fmt.Sprintf(`
Remove-Item -Path 'HKCU:\Software\Classes\Directory\shell\%s' -Recurse -Force -ErrorAction SilentlyContinue; `+
		`Remove-Item -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s' -Recurse -Force -ErrorAction SilentlyContinue; `+
		`Remove-Item -Path 'HKCU:\Software\Classes\%s' -Recurse -Force -ErrorAction SilentlyContinue`,
		ctxVibeKey, ctxVibeKey, ctxVibePath)
	_, _ = shell.RunPS(ps)
	fmt.Println("[OK] Menu contextual 'Vibe Coding' eliminado.")
	return nil
}

func installOpencode() error {
	if err := ConfigureOpencode(true); err != nil {
		return err
	}
	return installVibeCoding()
}

func uninstallOpencode() error { return uninstallVibeCoding() }

func installCline() error         { return installVibeCoding() }
func uninstallCline() error       { return uninstallVibeCoding() }
func installKilo() error          { return installVibeCoding() }
func uninstallKilo() error        { return uninstallVibeCoding() }
func installAntigravity() error   { return installVibeCoding() }
func uninstallAntigravity() error { return uninstallVibeCoding() }

// ── Catalogo para la GUI ────────────────────────────────────────────────────

// vibeCacheTTL es lo que se reutiliza el catalogo resuelto. Resolverlo cuesta
// una llamada a PowerShell; sin cache el modal de la card tardaba ~0.7 s.
const vibeCacheTTL = 10 * time.Second

var (
	vibeCacheMu sync.Mutex
	vibeCache   []VibeToolInfo
	vibeCacheAt time.Time
)

// commandPaths resuelve varios ejecutables (nombre -> ruta) recorriendo el PATH
// con exec.LookPath, que es instantaneo. Lo que no aparezca ahi lo cubre la
// lista de rutas de respaldo de cada herramienta (fallbackCandidates), no
// PowerShell: resolverlo con una llamada a PS congelaba el modal ~1 s.
func commandPaths(names []string) map[string]string {
	out := make(map[string]string, len(names))
	for _, n := range names {
		if p, err := exec.LookPath(n); err == nil {
			out[n] = p
		}
	}
	return out
}

// invalidateVibeCache olvida el catalogo resuelto (tras instalar una CLI).
func invalidateVibeCache() {
	vibeCacheMu.Lock()
	vibeCache = nil
	vibeCacheAt = time.Time{}
	vibeCacheMu.Unlock()
}

// VibeToolInfo describe una CLI de Vibe Coding y su estado de deteccion.
type VibeToolInfo struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	// Path es el ejecutable resuelto (vacio si no esta instalada).
	Path  string `json:"path"`
	Found bool   `json:"found"`

	// cmd es la linea PowerShell lista para lanzar (con sus flags por
	// defecto). No se serializa: el frontend no la necesita.
	cmd string
}

// VibeTools devuelve el catalogo completo con el estado de cada CLI. Lo usa la
// card "Vibe Coding" del GUI para pintar una subcard por herramienta; no toca
// el registro de Windows. El resultado se cachea unos segundos porque resolver
// las 11 rutas cuesta una llamada a PowerShell.
func VibeTools() []VibeToolInfo {
	vibeCacheMu.Lock()
	if vibeCache != nil && time.Since(vibeCacheAt) < vibeCacheTTL {
		cached := vibeCache
		vibeCacheMu.Unlock()
		return cached
	}
	vibeCacheMu.Unlock()

	names := make([]string, 0, len(vibeTools))
	for _, t := range vibeTools {
		bin, _, _ := strings.Cut(t.cli, " ")
		names = append(names, bin)
	}
	resolved := commandPaths(names)

	out := make([]VibeToolInfo, 0, len(vibeTools))
	for _, t := range vibeTools {
		cmd, path := resolveToolCommandIn(t, resolved)
		out = append(out, VibeToolInfo{
			Key:   t.key,
			Title: t.title,
			Path:  path,
			Found: cmd != "",
			cmd:   cmd,
		})
	}

	vibeCacheMu.Lock()
	vibeCache = out
	vibeCacheAt = time.Now()
	vibeCacheMu.Unlock()
	return out
}

// VibeCommand devuelve la linea PowerShell completa que lanza la CLI indicada
// (con sus flags y variables de entorno por defecto) o "" si no esta instalada.
// Se ejecuta dentro de la ConPTY del proyecto, que ya arranca con el cwd en la
// carpeta correcta. Incluye el "&" de invocacion y el prefijo $env: necesario.
func VibeCommand(key string) string {
	for _, tool := range VibeTools() {
		if tool.Key == key {
			if tool.cmd == "" {
				return ""
			}
			return vibeEnvPrefix(tool.Key) + "& " + tool.cmd
		}
	}
	return ""
}

// ── Deteccion e instalacion de herramientas ─────────────────────────────────

func ensureToolsInstalled() error {
	var faltantes []vibeTool
	for _, t := range vibeTools {
		if cmd, _ := resolveToolCommand(t); cmd == "" {
			faltantes = append(faltantes, t)
		}
	}
	var instalables []vibeTool
	for _, t := range faltantes {
		if t.install != "" {
			instalables = append(instalables, t)
		}
	}

	if len(faltantes) == 0 {
		fmt.Printf("[OK] Las %d herramientas de Vibe Coding estan instaladas.\n", len(vibeTools))
		return nil
	}

	fmt.Println()
	fmt.Printf("[INFO] Herramientas de Vibe Coding no encontradas: %d\n", len(faltantes))
	for _, t := range faltantes {
		detalle := t.install
		if detalle == "" {
			detalle = "instalador grafico, no se instala desde la terminal"
		}
		fmt.Printf("       - %s  (%s)\n", t.title, detalle)
	}
	if len(instalables) > 0 {
		fmt.Println()
		fmt.Printf("[INFO] Se preguntara por %d de ellas.\n", len(instalables))
	}
	fmt.Println()

	for _, t := range faltantes {
		fmt.Printf("[?] %s no esta instalado.\n", t.title)
		if t.install == "" {
			fmt.Println("    No se instala desde la terminal: usa su instalador.")
			continue
		}
		fmt.Printf("    Comando oficial: %s\n", t.install)
		fmt.Println("    (npm global, instalador nativo o winget, segun la herramienta)")
		respuesta := ui.AskText("    ¿Instalarlo ahora?", "n")
		if !esSi(respuesta) {
			fmt.Printf("    [SKIP] No se instala %s.\n", t.title)
			continue
		}
		fmt.Printf("    Instalando %s...\n", t.title)
		if err := instalar(t); err != nil {
			fmt.Printf("    [ERROR] No se pudo instalar %s: %v\n", t.title, err)
			continue
		}
		if cmd, _ := resolveToolCommand(t); cmd != "" {
			fmt.Printf("    [OK] %s instalado.\n", t.title)
		} else {
			fmt.Printf("    [WARN] %s se instalo pero su ejecutable no aparece.\n", t.title)
			fmt.Println("         Si es Antigravity, abre una terminal nueva: el PATH se")
			fmt.Println("         actualiza al iniciar sesion.")
		}
	}
	return nil
}

func instalar(t vibeTool) error {
	switch t.via {
	case viaCmd:
		script := strings.Replace(t.install, "npm ", "npm.cmd ", 1)
		return shell.RunPSInDirStatus(script, ".")
	default:
		return shell.RunPSInDirStatus(t.install, ".")
	}
}

func esSi(respuesta string) bool {
	switch strings.ToLower(strings.TrimSpace(respuesta)) {
	case "s", "si", "sí", "y", "yes":
		return true
	default:
		return false
	}
}

// ── Toggle interactivo ──────────────────────────────────────────────────────

type menuChoice int

const (
	mcToggleCompass menuChoice = iota
	mcToggleVibe
	mcInstallAll
	mcUninstallAll
	mcBack
)

func contextMenuToggle() error {
	for {
		shell.ClearScreen()
		title := "MENU CONTEXTUAL DE WINDOWS"
		fmt.Println("╔══════════════════════════════════════════════════╗")
		fmt.Printf("║     %s\n", title)
		fmt.Println("╚══════════════════════════════════════════════════╝")
		fmt.Println()

		crInstalled := isInstalled(ctxCompassKey)
		vcInstalled := isInstalled(ctxVibeKey)

		options := []struct {
			label string
			act   menuChoice
		}{}
		crLabel := "  Compass"
		if crInstalled {
			crLabel = "✔ Compass"
		}
		vcLabel := "  Vibe Coding"
		if vcInstalled {
			vcLabel = "✔ Vibe Coding"
		}
		options = append(options, struct {
			label string
			act   menuChoice
		}{fmt.Sprintf("1. %s  [%s]", crLabel, toggleWord(crInstalled)), mcToggleCompass})
		options = append(options, struct {
			label string
			act   menuChoice
		}{fmt.Sprintf("2. %s  [%s]", vcLabel, toggleWord(vcInstalled)), mcToggleVibe})
		options = append(options, struct {
			label string
			act   menuChoice
		}{"3. Instalar todos", mcInstallAll})
		options = append(options, struct {
			label string
			act   menuChoice
		}{"4. Desinstalar todos", mcUninstallAll})
		back := len(options) + 1
		options = append(options, struct {
			label string
			act   menuChoice
		}{fmt.Sprintf("%d. Volver", back), mcBack})

		opts := make([]string, len(options))
		for i, o := range options {
			opts[i] = o.label
		}
		idx, err := selectIdx("SELECCIONA UNA OPCION", opts)
		if err != nil {
			continue
		}
		act := options[idx].act
		switch act {
		case mcToggleCompass:
			if crInstalled {
				_ = contextMenuUninstall()
			} else {
				_ = contextMenuInstall()
			}
			ui.Pause()
		case mcToggleVibe:
			if vcInstalled {
				_ = uninstallVibeCoding()
			} else {
				_ = installVibeCoding()
			}
			ui.Pause()
		case mcInstallAll:
			_ = contextMenuInstall()
			_ = installVibeCoding()
			ui.Pause()
		case mcUninstallAll:
			_ = contextMenuUninstall()
			_ = uninstallVibeCoding()
			ui.Pause()
		case mcBack:
			return nil
		}
	}
}

func toggleWord(installed bool) string {
	if installed {
		return "Desinstalar"
	}
	return "Instalar"
}

// ── Helpers de registro ─────────────────────────────────────────────────────

func isInstalled(name string) bool {
	var ps string
	if name == ctxVibeKey {
		ps = fmt.Sprintf("Test-Path 'HKCU:\\Software\\Classes\\Directory\\shell\\%s'", name)
	} else {
		ps = fmt.Sprintf("Test-Path 'HKCU:\\Software\\Classes\\Directory\\shell\\%s\\command'", name)
	}
	out, err := shell.RunPS(ps)
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) == "True"
}

func commandIsCurrent(name string, needles []string) bool {
	var checks []string
	for _, n := range needles {
		checks = append(checks, fmt.Sprintf("$v.Contains(%s)", shell.PsQuote(n)))
	}
	ps := fmt.Sprintf(`
$v = (Get-ItemProperty -Path 'HKCU:\Software\Classes\Directory\shell\%s\command' -ErrorAction SilentlyContinue).'(default)'; `+
		`if ($null -eq $v) { 'false' } else { %s }`, name, strings.Join(checks, " -and "))
	out, err := shell.RunPS(ps)
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) == "True"
}

func labelIs(name, expected string) bool {
	ps := fmt.Sprintf(`
$v = (Get-ItemProperty -Path 'HKCU:\Software\Classes\Directory\shell\%s' -ErrorAction SilentlyContinue); `+
		`if ($null -eq $v) { 'false' } else { if ($v.MUIVerb) { $v.MUIVerb } else { $v.'(default)' } }`, name)
	out, err := shell.RunPS(ps)
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) == expected
}

func removeVibeOldKeys() {
	old := []string{"zz_OpenCode", "zz_pCline", "zz_pKilo"}
	var ps strings.Builder
	for _, k := range old {
		ps.WriteString(fmt.Sprintf(`
Remove-Item -Path 'HKCU:\Software\Classes\Directory\shell\%s' -Recurse -Force -ErrorAction SilentlyContinue; `+
			`Remove-Item -Path 'HKCU:\Software\Classes\Directory\Background\shell\%s' -Recurse -Force -ErrorAction SilentlyContinue; `, k, k))
	}
	if ps.Len() > 0 {
		_, _ = shell.RunPS(ps.String())
	}
}

func removeVibeCtxTree() {
	ps := fmt.Sprintf(`
Remove-Item -Path 'HKCU:\Software\Classes\%s' -Recurse -Force -ErrorAction SilentlyContinue`, ctxVibePath)
	_, _ = shell.RunPS(ps)
}

// ContextMenuSetup flujo completo del instalador: pregunta por las que falten y
// monta el menu.
func ContextMenuSetup() error {
	if err := ensureToolsInstalled(); err != nil {
		return err
	}
	fmt.Println()
	if err := ConfigureOpencode(true); err != nil {
		return err
	}
	fmt.Println()
	return installVibeCoding()
}
