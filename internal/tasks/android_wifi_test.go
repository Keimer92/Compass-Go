package tasks

import (
	"strings"
	"testing"
)

const adbDevicesSample = `List of devices attached
R5CT30ABCDE            device product:beyond1lte model:SM_G973F device:beyond1 transport_id:1
192.168.1.42:5555      device product:beyond1lte model:SM_G973F device:beyond1 transport_id:2
emulator-5554          device product:sdk_gphone64_x86_64 model:sdk_gphone64_x86_64 transport_id:3
10.0.0.7:41234         unauthorized
offline-one            offline
`

func TestParseAndroidDevices(t *testing.T) {
	got := parseAndroidDevices(adbDevicesSample)
	if len(got) != 5 {
		t.Fatalf("esperaba 5 dispositivos, obtuve %d", len(got))
	}
	cases := []struct {
		serial, transport, model, state string
	}{
		{"R5CT30ABCDE", "usb", "SM G973F", "device"},
		{"192.168.1.42:5555", "wifi", "SM G973F", "device"},
		{"emulator-5554", "emulator", "sdk gphone64 x86 64", "device"},
		{"10.0.0.7:41234", "wifi", "", "unauthorized"},
		{"offline-one", "usb", "", "offline"},
	}
	for i, c := range cases {
		d := got[i]
		if d.Serial != c.serial || d.Transport != c.transport || d.Model != c.model || d.State != c.state {
			t.Errorf("fila %d = %+v, esperaba %+v", i, d, c)
		}
	}
}

// adb 37 usa el nombre mDNS como serial de la depuración inalámbrica. Debe
// contar como Wi-Fi para el panel, el banner y la verificación de conexión.
func TestMdnsSerialIsWifi(t *testing.T) {
	serial := "adb-RF8X4016KJM-RmNmMM._adb-tls-connect._tcp"
	if got := deviceTransport(serial); got != "wifi" {
		t.Fatalf("deviceTransport = %q, quiere wifi", got)
	}
	out := "List of devices attached\n" +
		serial + " device product:a15ub model:SM_A155M device:a15 transport_id:7\n"
	devices := parseAndroidDevices(out)
	if len(devices) != 1 || devices[0].Transport != "wifi" || devices[0].State != "device" {
		t.Fatalf("dispositivo mDNS mal interpretado: %+v", devices)
	}
}

func TestParseAndroidDevicesIgnoresHeaderAndBlanks(t *testing.T) {
	if got := parseAndroidDevices("List of devices attached\n\n"); len(got) != 0 {
		t.Fatalf("esperaba lista vacia, obtuve %+v", got)
	}
}

func TestValidateAndroidAddress(t *testing.T) {
	valid := []string{"192.168.1.42:5555", "phone.local:37000"}
	for _, a := range valid {
		if err := validateAndroidAddress(a); err != nil {
			t.Errorf("%q deberia ser valida: %v", a, err)
		}
	}
	invalid := []string{"", "192.168.1.42", "192.168.1.42:0", "192.168.1.42:70000", "host con espacios:5555", ":5555"}
	for _, a := range invalid {
		if err := validateAndroidAddress(a); err == nil {
			t.Errorf("%q deberia ser rechazada", a)
		}
	}
}

func TestParseAndroidMdns(t *testing.T) {
	out := "List of discovered mdns services\n" +
		"adb-R5CT30ABCDE-xyz\t_adb-tls-pairing._tcp\t192.168.1.42:37000\n" +
		"adb-R5CT30ABCDE-xyz\t_adb-tls-connect._tcp\t192.168.1.42:5555\n" +
		"otro\t_http._tcp\t192.168.1.10:80\n" +
		"adb-duplicado\t_adb-tls-connect._tcp\t192.168.1.42:5555\n"
	got := parseAndroidMdns(out)
	if len(got) != 2 {
		t.Fatalf("esperaba 2 servicios adb, obtuve %d: %+v", len(got), got)
	}
	if got[0].Type != "pairing" || got[0].Address != "192.168.1.42:37000" {
		t.Errorf("servicio 0 = %+v", got[0])
	}
	if got[1].Type != "connect" || got[1].Address != "192.168.1.42:5555" {
		t.Errorf("servicio 1 = %+v", got[1])
	}
}

func TestParseAndroidMdnsEmpty(t *testing.T) {
	got := parseAndroidMdns("List of discovered mdns services\n")
	if got == nil || len(got) != 0 {
		t.Fatalf("esperaba vacio, obtuve %+v", got)
	}
}

func TestIsMdnsConnectSerial(t *testing.T) {
	if !isMdnsConnectSerial("adb-RF8X4016KJM-RmNmMM._adb-tls-connect._tcp") {
		t.Fatal("no reconoció el serial mDNS de conexión")
	}
	for _, serial := range []string{
		"adb-RF8X4016KJM-RmNmMM._adb-tls-pairing._tcp",
		"192.168.1.42:5555",
		"-adb._adb-tls-connect._tcp",
	} {
		if isMdnsConnectSerial(serial) {
			t.Errorf("reconoció serial inválido %q", serial)
		}
	}
}

func TestResolvePairAddressCorrigeOCalificaElPuerto(t *testing.T) {
	services := []AndroidMdnsService{
		{Type: "pairing", Address: "192.168.100.5:37299"},
		{Type: "connect", Address: "192.168.100.5:37300"},
	}
	// Si se escribió el puerto de conexión por error, se corrige al pairing
	// anunciado para ese mismo teléfono.
	if addr, hint := resolvePairAddress("192.168.100.5:37300", services); addr != "192.168.100.5:37299" || !strings.Contains(hint, "CONEXIÓN") {
		t.Fatalf("puerto de conexión corregido = %q / %q", addr, hint)
	}
	if addr, hint := resolvePairAddress("192.168.100.5:37300", services[1:]); addr != "" || !strings.Contains(hint, "No se detectó el servicio") {
		t.Fatalf("sin servicio de pairing = %q / %q", addr, hint)
	}
	// Si el diálogo se reabrió, Compass usa el puerto nuevo.
	if addr, hint := resolvePairAddress("192.168.100.5:37201", services); addr != "192.168.100.5:37299" || hint == "" {
		t.Fatalf("puerto caducado = %q / %q", addr, hint)
	}
	// Sin anuncio mDNS se respeta lo que escribió el usuario.
	if addr, hint := resolvePairAddress("192.168.100.5:37201", nil); addr != "192.168.100.5:37201" || hint != "" {
		t.Fatalf("sin mDNS = %q / %q", addr, hint)
	}
}

func TestIsPairingProtocolFault(t *testing.T) {
	out := "error: protocol fault (couldn't read status message): No error"
	if !isPairingProtocolFault(out) {
		t.Fatal("no se detectó el protocol fault")
	}
	if isPairingProtocolFault("Successfully paired to 192.168.100.5") {
		t.Fatal("un emparejamiento correcto no es un fault")
	}
}

func TestWifiAddressHintDoesNotAssumeMdnsMeansPaired(t *testing.T) {
	address := "192.168.100.5:45719"
	services := []AndroidMdnsService{
		{Type: "connect", Address: address},
		{Type: "pairing", Address: "192.168.100.5:40123"},
	}
	hint := wifiAddressHintFromServices(address, services)
	if !strings.Contains(hint, "no confirma que este PC esté") ||
		!strings.Contains(hint, "192.168.100.5:40123") {
		t.Fatalf("no explica el emparejamiento requerido: %q", hint)
	}
}

func TestWifiAddressHintExplainsMissingPairDialog(t *testing.T) {
	address := "192.168.100.5:45719"
	hint := wifiAddressHintFromServices(address, []AndroidMdnsService{
		{Type: "connect", Address: address},
	})
	if !strings.Contains(hint, "El diálogo de emparejamiento no está abierto") {
		t.Fatalf("no explica cómo detectar el puerto de emparejamiento: %q", hint)
	}
}

func TestParseRouteSource(t *testing.T) {
	out := "192.168.1.0/24 dev wlan0 proto kernel scope link src 192.168.1.42 metric 600"
	if ip := parseRouteSource(out); ip != "192.168.1.42" {
		t.Fatalf("ip = %q", ip)
	}
	if ip := parseRouteSource("nada util"); ip != "" {
		t.Fatalf("esperaba vacio, obtuve %q", ip)
	}
}

func TestParseInetAddr(t *testing.T) {
	out := "    inet 192.168.1.42/24 brd 192.168.1.255 scope global wlan0"
	if ip := parseInetAddr(out); ip != "192.168.1.42" {
		t.Fatalf("ip = %q", ip)
	}
}
