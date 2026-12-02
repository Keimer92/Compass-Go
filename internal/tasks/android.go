package tasks

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"compass/internal/project"
	"compass/internal/prompts"
	"compass/internal/settings"
	"compass/internal/shell"
)

// Device es un dispositivo Android físico conectado.
type Device struct {
	Serial string
}

func (d Device) label() string {
	kind := map[string]string{"usb": "USB", "wifi": "Wi-Fi", "emulator": "Emulador"}[deviceTransport(d.Serial)]
	if kind == "" {
		kind = "Físico"
	}
	return kind + ": " + d.Serial
}

// adbCommand ejecuta adb con los argumentos dados en dir (si es "" usa el cwd).
func adbCommand(ctx *project.ProjectContext, args ...string) (string, error) {
	adb := ctx.AdbPath
	if adb == "" {
		adb = "adb"
	}
	out, err := shell.HideConsole(exec.Command(adb, args...)).CombinedOutput()
	return string(out), err
}

// listPhysicalDevices lista los destinos listos. Ordena por preferencia:
// USB primero, después Wi-Fi (depuración inalámbrica). Los emuladores se
// dejan para el guardia de desarrollo, no para instalar APK en un teléfono.
func listPhysicalDevices(ctx *project.ProjectContext) ([]Device, error) {
	list, err := ListAndroidDevices(ctx)
	if err != nil {
		return nil, err
	}
	var usb, wifi []Device
	for _, d := range list {
		if d.State != "device" {
			continue
		}
		switch deviceTransport(d.Serial) {
		case "usb":
			usb = append(usb, Device{Serial: d.Serial})
		case "wifi":
			wifi = append(wifi, Device{Serial: d.Serial})
		}
	}
	return append(usb, wifi...), nil
}

// waitForDeviceBoot espera a que el teléfono termine de arrancar
// (sys.boot_completed == 1). Equivalente de utils/android.rs::wait_for_device_boot.
func waitForDeviceBoot(ctx *project.ProjectContext, serial string) error {
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		out, err := adbCommandTimeout(ctx, 8*time.Second, "-s", serial, "shell", "getprop", "sys.boot_completed")
		if err == nil && strings.TrimSpace(out) == "1" {
			fmt.Printf("[OK] Dispositivo listo: %s\n", serial)
			return nil
		}
		// Un telefono Wi-Fi que se desconecto deja de existir para adb. No
		// tiene sentido esperar 30 s: se corta con una pista accionable.
		if strings.Contains(out, "device not found") || strings.Contains(out, "no devices/emulators") {
			return fmt.Errorf("[ERROR] adb ya no ve a %s.\n"+
				"       Si es un teléfono por Wi-Fi, vuelve a conectarlo desde el panel Android.", serial)
		}
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("[ERROR] Timeout esperando a que el dispositivo %s termine de arrancar", serial)
}

// connectedAndroidDevices lista los destinos adb listos (fisicos y emuladores).
// El guardia de desarrollo no debe bloquear a quien trabaja con un AVD.
func connectedAndroidDevices(ctx *project.ProjectContext) ([]string, error) {
	list, err := ListAndroidDevices(ctx)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, d := range list {
		if d.State == "device" {
			out = append(out, d.Serial)
		}
	}
	return out, nil
}

// requireAndroidDevDevice corta las tareas de desarrollo Android cuando no hay
// ningún dispositivo conectado: compilar para luego no poder instalar solo hace
// perder tiempo. Se puede desactivar en Opciones (android_require_device).
func requireAndroidDevDevice(ctx *project.ProjectContext) error {
	if !settings.Load().AndroidRequireDevice {
		return nil
	}
	devices, err := connectedAndroidDevices(ctx)
	if err != nil {
		return err
	}
	if len(devices) == 0 {
		return fmt.Errorf("[ERROR] No hay ningún dispositivo Android conectado.\n" +
			"\n" +
			"  Las tareas de desarrollo compilan e instalan en el teléfono, así que\n" +
			"  necesitan uno conectado (o un emulador encendido).\n" +
			"\n" +
			"  Para conectarlo:\n" +
			"    1. Activa 'Depuración USB' en Opciones de desarrollador\n" +
			"    2. Conéctalo por cable (o usa depuración por Wi-Fi)\n" +
			"    3. Acepta la huella RSA que aparece en pantalla\n" +
			"    4. Desbloquea la pantalla: solo aparece desbloqueado\n" +
			"\n" +
			"  Si usas Wi-Fi, abre el panel 'Android' del sidebar para emparejar\n" +
			"  o conectar el teléfono; adb lo trata igual que uno por USB.\n" +
			"\n" +
			"  Verifica con: adb devices\n" +
			"  Para compilar sin teléfono, desactiva en Opciones\n" +
			"  'Exigir un dispositivo Android para las tareas de desarrollo'.")
	}
	return nil
}

// selectAndroidDevice elige el dispositivo físico: auto-selecciona si hay uno,
// pregunta si hay varios, o da error accionable si no hay ninguno.
func selectAndroidDevice(ctx *project.ProjectContext) (string, error) {
	if ctx.AdbPath == "" {
		return "", fmt.Errorf("[ERROR] No se encontró adb.\n" +
			"       Instala platform-tools y define ANDROID_HOME:\n" +
			"         sdkmanager \"platform-tools\"\n" +
			"       Y revisa que el teléfono tenga depuración USB activada.")
	}
	phys, err := listPhysicalDevices(ctx)
	if err != nil {
		return "", err
	}
	switch len(phys) {
	case 0:
		return "", fmt.Errorf("[ERROR] No se detectó ningún dispositivo Android.\n" +
			"\n" +
			"  Para conectarlo:\n" +
			"    1. Activa 'Depuración USB' en Opciones de desarrollador del teléfono\n" +
			"    2. Conéctalo por cable (o usa depuración por Wi-Fi)\n" +
			"    3. Acepta la huella RSA que aparece en pantalla\n" +
			"    4. Desbloquea la pantalla: el dispositivo sólo aparece cuando\n" +
			"       está desbloqueado y en modo depuración\n\n" +
			"  Verifica con: adb devices -l")
	}
	// USB manda; si no lo hay se usa Wi-Fi. Solo se pregunta cuando hay
	// varios dispositivos dentro del transporte preferido.
	preferred := deviceTransport(phys[0].Serial)
	var group []Device
	for _, d := range phys {
		if deviceTransport(d.Serial) == preferred {
			group = append(group, d)
		}
	}
	chosen := group[0]
	if len(group) > 1 {
		labels := make([]string, len(group))
		for i, d := range group {
			labels[i] = d.label()
		}
		idx, err := prompts.Select("Varios dispositivos "+strings.ToUpper(preferred)+". Selecciona uno:", labels)
		if err != nil {
			return "", err
		}
		chosen = group[idx]
	}
	fmt.Printf("[OK] Dispositivo %s elegido: %s\n", strings.ToUpper(preferred), chosen.Serial)
	if err := waitForDeviceBoot(ctx, chosen.Serial); err != nil {
		return "", err
	}
	return chosen.Serial, nil
}

// installApk instala un APK ya compilado en el dispositivo y abre la app.
// Equivalente de utils/android.rs::install_apk (maneja choque de firmas).
func installApk(ctx *project.ProjectContext, apk, pkg, activity string) error {
	serial, err := selectAndroidDevice(ctx)
	if err != nil {
		return err
	}
	combined, err := adbCommand(ctx, "-s", serial, "install", "-r", apk)
	if err != nil {
		return fmt.Errorf("adb install falló: %w", err)
	}
	installed := strings.Contains(combined, "Success")
	if !installed && (strings.Contains(combined, "INSTALL_FAILED_UPDATE_INCOMPATIBLE") ||
		strings.Contains(combined, "signatures do not match") ||
		strings.Contains(combined, "INSTALL_FAILED_VERSION_DOWNGRADE")) {
		fmt.Println("[WARN] La app ya instalada esta firmada con otra clave (debug).")
		if pkg != "" {
			ok, _ := prompts.Confirm("¿Desinstalar la version anterior e instalar la release?", true)
			if ok {
				_, _ = adbCommand(ctx, "-s", serial, "uninstall", pkg)
				combined, _ = adbCommand(ctx, "-s", serial, "install", "-r", apk)
				installed = strings.Contains(combined, "Success")
				if !installed {
					fmt.Println("[ERROR] La instalacion fallo:")
					fmt.Println(strings.TrimSpace(combined))
				}
			}
		}
	} else if !installed {
		fmt.Println("[ERROR] La instalacion fallo:")
		fmt.Println(strings.TrimSpace(combined))
	}

	if installed {
		fmt.Printf("[OK] APK instalado en %s\n", serial)
		if pkg != "" && activity != "" {
			component := pkg + "/" + activity
			_, _ = adbCommand(ctx, "-s", serial, "shell", "am", "start", "-n", component)
			fmt.Println("[OK] Abriendo aplicacion...")
		}
	}
	return nil
}

// gradleProp lee una propiedad sencilla de build.gradle / build.gradle.kts.
func gradleProp(paths []string, key string) string {
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			t := strings.TrimSpace(line)
			if !strings.HasPrefix(t, key) {
				continue
			}
			v := strings.TrimSpace(strings.TrimPrefix(t, key))
			v = strings.TrimPrefix(v, "=")
			v = strings.Trim(v, "\"' ")
			if i := strings.IndexAny(v, " \t"); i >= 0 {
				v = v[:i]
			}
			if v != "" {
				return v
			}
		}
	}
	return ""
}

// androidAppIdentity devuelve el paquete y la actividad a abrir según el tipo
// de proyecto, para poder instalar el APK desde un punto común.
func androidAppIdentity(ctx *project.ProjectContext) (string, string) {
	switch ctx.ProjectType {
	case project.TypeFlutter:
		return flutterApplicationId(ctx), flutterMainActivity(ctx)
	case project.TypeKotlin:
		ns := extractNamespace(ctx)
		activity := extractMainActivityPackage(ctx)
		if activity != "" {
			activity += ".MainActivity"
		} else if ns != "" {
			activity = ns + ".MainActivity"
		}
		return ns, activity
	case project.TypeGoWails:
		return wailsApplicationID(ctx), wailsMainActivity(ctx)
	}
	return "", ""
}

// installBuiltApk instala el APK recién compilado si hay un teléfono listo.
// Se usa en todas las tareas Android (debug y release) y en todas las
// plataformas soportadas. Nunca aborta el build por un fallo de instalación.
func installBuiltApk(ctx *project.ProjectContext, apk string) {
	if apk == "" || !fileExists(apk) {
		return
	}
	pkg, activity := androidAppIdentity(ctx)
	installApkIfDevice(ctx, apk, pkg, activity)
}

// installApkIfDevice instala el APK sólo si hay un dispositivo conectado.
// Nunca aborta el build: si falla, avisa y sigue. Equivalente de
// utils/android.rs::install_apk_if_device.
func installApkIfDevice(ctx *project.ProjectContext, apk, pkg, activity string) {
	devices, err := listPhysicalDevices(ctx)
	if err != nil || len(devices) == 0 {
		fmt.Println()
		fmt.Println("[INFO] No hay ningun dispositivo Android conectado: no se instala.")
		fmt.Printf("[OK] APK disponible en: %s\n", apk)
		return
	}
	fmt.Printf("[INFO] Dispositivo Android detectado: %s\n", devices[0].Serial)
	if err := installApk(ctx, apk, pkg, activity); err != nil {
		fmt.Println()
		fmt.Printf("[WARN] No se pudo instalar en el dispositivo:\n       %s\n", err)
	}
	fmt.Printf("[OK] APK disponible en: %s\n", apk)
}

// ensureGradle comprueba que exista gradlew.bat en la raíz del proyecto.
func ensureGradle(ctx *project.ProjectContext) error {
	gradlew := filepath.Join(ctx.ScriptDir, "gradlew.bat")
	if !fileExists(gradlew) {
		return fmt.Errorf("No se encontró el wrapper de Gradle en la raíz del proyecto.\n"+
			"   Se esperaba `%s`.", gradlew)
	}
	return nil
}
