package tasks

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"compass/internal/project"
	"compass/internal/shell"
)

// adbCommandTimeout ejecuta adb con un limite de tiempo. Sin el, un `adb pair`
// o `adb connect` a una IP inalcanzable puede quedarse minutos sin responder y
// la UI parece congelada.
func adbCommandTimeout(ctx *project.ProjectContext, timeout time.Duration, args ...string) (string, error) {
	adb := ctx.AdbPath
	if adb == "" {
		adb = "adb"
	}
	c, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	out, err := shell.HideConsole(exec.CommandContext(c, adb, args...)).CombinedOutput()
	if c.Err() == context.DeadlineExceeded {
		return string(out), fmt.Errorf("adb tardó demasiado en responder")
	}
	return string(out), err
}

// AndroidDevice es un destino adb tal como lo ve el servidor: sirve igual un
// telefono por USB, uno emparejado por Wi-Fi o un emulador encendido.
type AndroidDevice struct {
	Serial    string `json:"serial"`
	State     string `json:"state"`
	Model     string `json:"model"`
	Product   string `json:"product"`
	Transport string `json:"transport"` // usb | wifi | emulator
}

// AndroidWifiResult devuelve la direccion alcanzable tras pasar un telefono a
// modo TCP/IP. Address queda vacia si no se pudo leer la IP del telefono.
type AndroidWifiResult struct {
	Address string `json:"address"`
	Message string `json:"message"`
}

var (
	pairCodePattern = regexp.MustCompile(`^\d{4,8}$`)
	hostPattern     = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
)

// ListAndroidDevices parsea `adb devices -l`. Incluye estados distintos de
// "device" (unauthorized/offline) para que la UI pueda explicar el problema en
// vez de esconder el telefono.
func ListAndroidDevices(ctx *project.ProjectContext) ([]AndroidDevice, error) {
	out, err := adbCommandTimeout(ctx, 10*time.Second, "devices", "-l")
	if err != nil {
		return nil, fmt.Errorf("[ERROR] No se pudo ejecutar adb (%v).\n"+
			"       Verifica que platform-tools esté instalado y que el servidor\n"+
			"       adb funcione: adb kill-server && adb start-server\n"+
			"       adb usado: %s", err, ctx.AdbPath)
	}
	return parseAndroidDevices(out), nil
}

func parseAndroidDevices(out string) []AndroidDevice {
	devices := make([]AndroidDevice, 0)
	seen := map[string]bool{}
	for _, line := range strings.Split(out, "\n")[1:] {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) < 2 {
			continue
		}
		serial, state := fields[0], fields[1]
		if serial == "" || serial == "*" || seen[serial] {
			continue
		}
		d := AndroidDevice{Serial: serial, State: state, Transport: deviceTransport(serial)}
		for _, f := range fields[2:] {
			if v, ok := strings.CutPrefix(f, "model:"); ok {
				d.Model = strings.ReplaceAll(v, "_", " ")
			} else if v, ok := strings.CutPrefix(f, "product:"); ok {
				d.Product = v
			}
		}
		seen[serial] = true
		devices = append(devices, d)
	}
	return devices
}

func deviceTransport(serial string) string {
	switch {
	case strings.HasPrefix(serial, "emulator-"):
		return "emulator"
	case strings.Contains(serial, ":"), strings.Contains(serial, "_adb-tls-connect"), strings.Contains(serial, "._adb-tls"):
		// adb 37 (Android 11+) usa como serial el nombre mDNS del servicio,
		// p.ej. adb-XXXX._adb-tls-connect._tcp, sin IP:puerto.
		return "wifi"
	default:
		return "usb"
	}
}

// PairAndroidWifi empareja con la depuracion inalambrica de Android 11+:
// `adb pair HOST:PUERTO CODIGO`. El puerto de emparejamiento es el que muestra
// el dialogo del telefono, distinto del puerto de conexion.
func PairAndroidWifi(ctx *project.ProjectContext, host string, port int, code string) (string, error) {
	host = strings.TrimSpace(host)
	code = strings.TrimSpace(code)
	if !hostPattern.MatchString(host) {
		return "", fmt.Errorf("[ERROR] Dirección IP o host no válido: %q", host)
	}
	if port < 1 || port > 65535 {
		return "", fmt.Errorf("[ERROR] Puerto de emparejamiento no válido: %d", port)
	}
	if !pairCodePattern.MatchString(code) {
		return "", fmt.Errorf("[ERROR] El código de emparejamiento debe tener entre 4 y 8 dígitos")
	}
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	// Los puertos de Android cambian cada vez que se abre el diálogo. Un puerto
	// viejo (o el de conexión) hace que adb pair muera con "protocol fault",
	// así que se comprueba contra mDNS justo antes de intentarlo.
	refresh := ""
	if services, err := DiscoverAndroidWifi(ctx); err == nil {
		resolved, hint := resolvePairAddress(addr, services)
		if resolved == "" {
			return "", fmt.Errorf("[ERROR] No se pudo emparejar.\n%s", hint)
		}
		if hint != "" {
			refresh = hint + "\n"
		}
		addr = resolved
	}
	// adb pair también puede fallar con exit 0: manda el texto de salida.
	out, _ := adbCommandTimeout(ctx, 25*time.Second, "pair", addr, code)
	if !strings.Contains(out, "Successfully paired") {
		hint := ""
		switch {
		case isConnectionRefused(out):
			hint = "\n       El puerto de emparejamiento solo está abierto mientras el teléfono\n" +
				"       muestra 'Emparejar dispositivo con código'. Vuelve a abrir esa\n" +
				"       pantalla, pulsa 'Buscar en la red' en Compass y repite con el\n" +
				"       código nuevo que aparece."
		case isPairingProtocolFault(out):
			hint = pairingFaultHint()
		}
		return out, fmt.Errorf("[ERROR] No se pudo emparejar con %s.\n%s%s", addr, strings.TrimSpace(out), hint)
	}
	return refresh + out, nil
}

// resolvePairAddress contrasta la dirección escrita con los servicios mDNS
// recién descubiertos. Devuelve la dirección correcta y un aviso, o una cadena
// vacía y el motivo cuando el puerto introducido es de conexión.
func resolvePairAddress(addr string, services []AndroidMdnsService) (string, string) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return addr, ""
	}
	var pairing string
	connectionPort := false
	for _, s := range services {
		sHost, sPort, err := net.SplitHostPort(s.Address)
		if err != nil || !strings.EqualFold(sHost, host) {
			continue
		}
		switch s.Type {
		case "pairing":
			pairing = s.Address
		case "connect":
			if sPort == port {
				connectionPort = true
			}
		}
	}
	if connectionPort {
		if pairing != "" {
			return pairing, "[INFO] El puerto introducido era de CONEXIÓN; se usa el puerto de emparejamiento detectado: " + pairing + "."
		}
		return "", "Ese puerto es de CONEXIÓN, no de emparejamiento. No se detectó el servicio de emparejamiento: abre «Emparejar dispositivo con código» y usa la IP y el puerto que aparecen en ese diálogo (son distintos de los de la pantalla principal)."
	}
	if pairing != "" && pairing != addr {
		return pairing, "[INFO] El puerto de emparejamiento había cambiado: se usa " + pairing + "."
	}
	return addr, ""
}

// isPairingProtocolFault detecta el error típico de emparejar con un puerto
// caducado: adb conecta, pero el teléfono cierra el canal al enviar el código.
func isPairingProtocolFault(out string) bool {
	o := strings.ToLower(out)
	return strings.Contains(o, "protocol fault") ||
		strings.Contains(o, "couldn't read status") ||
		strings.Contains(o, "failed to pair")
}

func pairingFaultHint() string {
	return "\n       El teléfono cerró el emparejamiento: usa el puerto del diálogo\n" +
		"       «Emparejar dispositivo con código» (no el de la pantalla principal),\n" +
		"       deja esa ventana abierta y desbloqueada y escribe el código nuevo.\n" +
		"       Activa también Depuración USB; si sigue fallando, desactiva VPN y\n" +
		"       MAC aleatoria en el Wi-Fi, pulsa «Reiniciar adb» y actualiza\n" +
		"       platform-tools a la última versión."
}

// RestartAdbServer limpia el estado del servidor adb. Tras reiniciar, los
// puertos de emparejamiento anunciados por mDNS cambian.
func RestartAdbServer(ctx *project.ProjectContext) (string, error) {
	_, _ = adbCommandTimeout(ctx, 10*time.Second, "kill-server")
	out, err := adbCommandTimeout(ctx, 10*time.Second, "start-server")
	if err != nil && !strings.Contains(strings.ToLower(out), "daemon started successfully") {
		return out, fmt.Errorf("[ERROR] No se pudo reiniciar el servidor adb.\n%s", strings.TrimSpace(out))
	}
	return "Servidor adb reiniciado. Vuelve a pulsar «Buscar en la red»: los puertos han cambiado.", nil
}

// isConnectionRefused detecta el rechazo TCP de un puerto ya cerrado.
func isConnectionRefused(out string) bool {
	o := strings.ToLower(out)
	return strings.Contains(o, "actively refused") ||
		strings.Contains(o, "connection refused") ||
		strings.Contains(o, "10061")
}

// ConnectAndroidWifi conecta con un telefono ya emparejado o con uno que
// exponga adb por TCP (por ejemplo tras `adb tcpip 5555`).
func ConnectAndroidWifi(ctx *project.ProjectContext, address string) (string, error) {
	address = strings.TrimSpace(address)
	if err := validateAndroidAddress(address); err != nil {
		return "", err
	}
	out, err := adbCommandTimeout(ctx, 15*time.Second, "connect", address)
	// adb connect suele devolver exit 0 aunque falle, así que el texto manda.
	if strings.Contains(out, "failed to connect") || strings.Contains(out, "cannot connect") ||
		(err != nil && !strings.Contains(out, "connected to")) {
		hint := wifiAddressHint(ctx, address)
		return out, fmt.Errorf("[ERROR] No se pudo conectar con %s.\n%s%s", address, strings.TrimSpace(out), hint)
	}
	// No basta con que adb diga "connected to": se comprueba en `adb devices`.
	ok, state := connectedWifiDevice(ctx)
	if ok {
		if state != "device" {
			return out, fmt.Errorf("[ERROR] El teléfono Wi-Fi aparece como '%s'.\n"+
				"       Desbloquéalo y acepta el aviso de depuración inalámbrica.", state)
		}
		return out, nil
	}
	return out, fmt.Errorf("[ERROR] adb aceptó %s pero no aparece en 'adb devices'.\n"+
		"       Comprueba que usas el puerto de CONEXIÓN (no el de emparejamiento),\n"+
		"       que el teléfono está desbloqueado y que ambos siguen en la misma Wi-Fi.\n"+
		"       Salida de adb: %s%s", address, strings.TrimSpace(out), wifiAddressHint(ctx, address))
}

// wifiAddressHint consulta mDNS para distinguir los dos puertos que anuncia
// Android 11+ y decir al usuario cuál va en cada campo del panel.
func wifiAddressHint(ctx *project.ProjectContext, address string) string {
	services, err := DiscoverAndroidWifi(ctx)
	if err != nil || len(services) == 0 {
		return "\n       No hay servicios adb por mDNS. En el teléfono desactiva y activa\n" +
			"       'Depuración inalámbrica' y vuelve a pulsar 'Buscar en la red'."
	}
	return wifiAddressHintFromServices(address, services)
}

func wifiAddressHintFromServices(address string, services []AndroidMdnsService) string {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		host = ""
	}
	var pairingAddress string
	for _, s := range services {
		if s.Type == "pairing" {
			pairingHost, _, splitErr := net.SplitHostPort(s.Address)
			if splitErr == nil && strings.EqualFold(pairingHost, host) {
				pairingAddress = s.Address
			}
			if s.Address == address {
				return "\n       Ese es el puerto de EMPAREJAMIENTO, no el de conexión. Empareja\n" +
					"       con el código del teléfono y usa el puerto de conexión para conectar."
			}
		}
	}

	var b strings.Builder
	for _, s := range services {
		if s.Type == "connect" && s.Address == address {
			b.WriteString("\n       Android anuncia el puerto, pero eso no confirma que este PC esté\n" +
				"       emparejado. Si aún no lo emparejaste, abre en el teléfono\n" +
				"       'Emparejar dispositivo con código' y usa esa sección en Compass.")
			if pairingAddress != "" {
				b.WriteString("\n       Puerto de emparejamiento detectado ahora: " + pairingAddress + ".")
			} else {
				b.WriteString("\n       El diálogo de emparejamiento no está abierto: ábrelo y pulsa\n" +
					"       'Buscar en la red' para detectar su puerto y luego introduce el código.")
			}
			return b.String()
		}
	}
	for _, s := range services {
		if s.Type == "connect" {
			b.WriteString("\n       Puerto de conexión detectado ahora: " + s.Address + " (úsalo en 'Conectar').")
		}
	}
	if b.Len() == 0 {
		return "\n       Comprueba que el puerto sea el de conexión, que el teléfono esté\n" +
			"       desbloqueado y que ambos sigan en la misma red Wi-Fi."
	}
	return b.String()
}

// connectedWifiDevice comprueba que haya un dispositivo inalámbrico en
// `adb devices`. No se compara con la IP:PUERTO: adb 37 registra las
// conexiones de depuración inalámbrica con el serial mDNS del servicio
// (adb-XXXX._adb-tls-connect._tcp), no con la dirección usada en `adb connect`.
func connectedWifiDevice(ctx *project.ProjectContext) (bool, string) {
	for i := 0; i < 4; i++ {
		devices, err := ListAndroidDevices(ctx)
		if err == nil {
			for _, d := range devices {
				if deviceTransport(d.Serial) == "wifi" {
					return true, d.State
				}
			}
		}
		if i < 3 {
			time.Sleep(400 * time.Millisecond)
		}
	}
	return false, ""
}

// DisconnectAndroidWifi corta la conexion TCP sin tocar los dispositivos USB.
func DisconnectAndroidWifi(ctx *project.ProjectContext, target string) (string, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return "", fmt.Errorf("[ERROR] Falta la dirección o el dispositivo a desconectar")
	}
	address := target
	// adb 37 expone conexiones inalámbricas con el serial mDNS y acepta ese
	// mismo serial en `adb disconnect`; desconectar por su IP:PUERTO falla.
	if strings.Contains(target, "_adb-tls") {
		if !isMdnsConnectSerial(target) {
			return "", fmt.Errorf("[ERROR] Identificador de conexión inalámbrica no válido: %q", target)
		}
	} else if err := validateAndroidAddress(address); err != nil {
		return "", err
	}
	out, err := adbCommandTimeout(ctx, 10*time.Second, "disconnect", address)
	if err != nil {
		if strings.Contains(strings.ToLower(out), "no such device") {
			return "El dispositivo ya no estaba conectado.", nil
		}
		return out, fmt.Errorf("[ERROR] No se pudo desconectar %s.\n%s", address, strings.TrimSpace(out))
	}
	return out, nil
}

// EnableAndroidWifi pasa un telefono conectado por USB a modo TCP/IP con el
// puerto indicado (5555 por defecto) y trata de devolver su IP en la red Wi-Fi.
// Tras esto el telefono sigue visible por USB hasta que se desconecta el cable.
func EnableAndroidWifi(ctx *project.ProjectContext, serial string, port int) (AndroidWifiResult, error) {
	serial = strings.TrimSpace(serial)
	if serial == "" {
		return AndroidWifiResult{}, fmt.Errorf("[ERROR] Falta el dispositivo USB de origen")
	}
	if port < 1 || port > 65535 {
		port = 5555
	}
	out, err := adbCommandTimeout(ctx, 10*time.Second, "-s", serial, "tcpip", strconv.Itoa(port))
	if err != nil {
		return AndroidWifiResult{}, fmt.Errorf("[ERROR] No se pudo activar TCP/IP en %s.\n%s", serial, strings.TrimSpace(out))
	}
	res := AndroidWifiResult{Message: strings.TrimSpace(out)}
	if ip := deviceWifiIP(ctx, serial); ip != "" {
		res.Address = net.JoinHostPort(ip, strconv.Itoa(port))
		res.Message = fmt.Sprintf("Modo Wi-Fi activo en %s", res.Address)
	}
	return res, nil
}

// deviceWifiIP intenta leer la IPv4 de la interfaz inalambrica del telefono.
func deviceWifiIP(ctx *project.ProjectContext, serial string) string {
	if out, err := adbCommandTimeout(ctx, 8*time.Second, "-s", serial, "shell", "ip", "route"); err == nil {
		if ip := parseRouteSource(out); ip != "" {
			return ip
		}
	}
	if out, err := adbCommandTimeout(ctx, 8*time.Second, "-s", serial, "shell", "ip", "-f", "inet", "addr", "show", "wlan0"); err == nil {
		if ip := parseInetAddr(out); ip != "" {
			return ip
		}
	}
	return ""
}

func parseRouteSource(out string) string {
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		for i, f := range fields {
			if f == "src" && i+1 < len(fields) && net.ParseIP(fields[i+1]) != nil {
				return fields[i+1]
			}
		}
	}
	return ""
}

func parseInetAddr(out string) string {
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		for i, f := range fields {
			if f == "inet" && i+1 < len(fields) {
				if ip, _, err := net.ParseCIDR(fields[i+1]); err == nil {
					return ip.String()
				}
			}
		}
	}
	return ""
}

// AndroidMdnsService es un servicio de depuracion inalambrica anunciado por el
// telefono. Type distingue el puerto de emparejamiento del de conexion.
type AndroidMdnsService struct {
	Name    string `json:"name"`
	Type    string `json:"type"` // pairing | connect
	Address string `json:"address"`
}

func isMdnsConnectSerial(serial string) bool {
	serial = strings.ToLower(strings.TrimSpace(serial))
	return strings.HasPrefix(serial, "adb-") &&
		strings.HasSuffix(serial, "_adb-tls-connect._tcp")
}

// DiscoverAndroidWifi usa mDNS (el mismo mecanismo que Android Studio) para
// encontrar telefonos con depuracion inalambrica sin escribir la IP a mano.
// Devuelve los servicios de emparejamiento y de conexion por separado.
func DiscoverAndroidWifi(ctx *project.ProjectContext) ([]AndroidMdnsService, error) {
	out, err := adbCommandTimeout(ctx, 10*time.Second, "mdns", "services")
	if err != nil {
		return nil, fmt.Errorf("[ERROR] No se pudo buscar por mDNS.\n" +
			"       Comprueba que adb tenga mDNS activo: adb mdns check\n" +
			"       y que el teléfono y el PC estén en la misma red Wi-Fi.")
	}
	return parseAndroidMdns(out), nil
}

func parseAndroidMdns(out string) []AndroidMdnsService {
	services := make([]AndroidMdnsService, 0)
	seen := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) < 3 {
			continue
		}
		kind := ""
		switch {
		case strings.Contains(fields[1], "_adb-tls-pairing._tcp"):
			kind = "pairing"
		case strings.Contains(fields[1], "_adb-tls-connect._tcp"):
			kind = "connect"
		default:
			continue
		}
		address := fields[len(fields)-1]
		if validateAndroidAddress(address) != nil {
			continue
		}
		key := kind + "|" + address
		if seen[key] {
			continue
		}
		seen[key] = true
		services = append(services, AndroidMdnsService{Name: fields[0], Type: kind, Address: address})
	}
	return services
}

// validateAndroidAddress exige HOST:PUERTO con un puerto valido.
func validateAndroidAddress(address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("[ERROR] Usa el formato IP:PUERTO, por ejemplo 192.168.1.42:5555")
	}
	if !hostPattern.MatchString(host) {
		return fmt.Errorf("[ERROR] Dirección IP o host no válido: %q", host)
	}
	p, err := strconv.Atoi(port)
	if err != nil || p < 1 || p > 65535 {
		return fmt.Errorf("[ERROR] Puerto no válido: %q", port)
	}
	return nil
}
