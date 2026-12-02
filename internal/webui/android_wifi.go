package webui

import (
	"errors"

	"compass/internal/tasks"
)

// AndroidDevices lista los destinos adb visibles (USB, Wi-Fi y emuladores).
func (b *Bridge) AndroidDevices() ([]tasks.AndroidDevice, error) {
	b.mu.Lock()
	ctx := b.ctx
	b.mu.Unlock()
	if ctx == nil {
		return nil, errors.New("no hay proyecto activo")
	}
	return tasks.ListAndroidDevices(ctx)
}

// AndroidWifiPair empareja con la depuracion inalambrica (Android 11+).
func (b *Bridge) AndroidWifiPair(host string, port int, code string) (string, error) {
	b.mu.Lock()
	ctx := b.ctx
	b.mu.Unlock()
	if ctx == nil {
		return "", errors.New("no hay proyecto activo")
	}
	return tasks.PairAndroidWifi(ctx, host, port, code)
}

// AndroidWifiDiscover busca telefonos con depuracion inalambrica por mDNS.
func (b *Bridge) AndroidWifiDiscover() ([]tasks.AndroidMdnsService, error) {
	b.mu.Lock()
	ctx := b.ctx
	b.mu.Unlock()
	if ctx == nil {
		return nil, errors.New("no hay proyecto activo")
	}
	return tasks.DiscoverAndroidWifi(ctx)
}

// AndroidWifiConnect conecta con un telefono ya emparejado.
func (b *Bridge) AndroidWifiConnect(address string) (string, error) {
	b.mu.Lock()
	ctx := b.ctx
	b.mu.Unlock()
	if ctx == nil {
		return "", errors.New("no hay proyecto activo")
	}
	return tasks.ConnectAndroidWifi(ctx, address)
}

// AndroidWifiDisconnect corta la conexion Wi-Fi indicada.
func (b *Bridge) AndroidWifiDisconnect(address string) (string, error) {
	b.mu.Lock()
	ctx := b.ctx
	b.mu.Unlock()
	if ctx == nil {
		return "", errors.New("no hay proyecto activo")
	}
	return tasks.DisconnectAndroidWifi(ctx, address)
}

// AndroidWifiEnable pasa un telefono USB a modo TCP/IP y devuelve su IP.
func (b *Bridge) AndroidWifiEnable(serial string) (tasks.AndroidWifiResult, error) {
	b.mu.Lock()
	ctx := b.ctx
	b.mu.Unlock()
	if ctx == nil {
		return tasks.AndroidWifiResult{}, errors.New("no hay proyecto activo")
	}
	return tasks.EnableAndroidWifi(ctx, serial, 5555)
}
