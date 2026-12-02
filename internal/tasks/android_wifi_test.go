package tasks

import "testing"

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
