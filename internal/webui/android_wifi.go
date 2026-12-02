package webui

import (
	"compass/internal/project"
	"compass/internal/tasks"
)

// androidCtx devuelve el contexto adb para el panel Android. Emparejar,
// conectar y listar dispositivos son operaciones globales: no deben exigir un
// proyecto abierto. Si no hay contexto activo se fabrica uno mínimo solo con
// la ruta de adb, que es lo único que usan estas tareas.
func (b *Bridge) androidCtx() *project.ProjectContext {
	b.mu.Lock()
	ctx := b.ctx
	b.mu.Unlock()
	if ctx != nil {
		return ctx
	}
	return &project.ProjectContext{AdbPath: project.GlobalAdbPath()}
}

// AndroidDevices lista los destinos adb visibles (USB, Wi-Fi y emuladores).
func (b *Bridge) AndroidDevices() ([]tasks.AndroidDevice, error) {
	return tasks.ListAndroidDevices(b.androidCtx())
}

// AndroidWifiPair empareja con la depuracion inalambrica (Android 11+).
func (b *Bridge) AndroidWifiPair(host string, port int, code string) (string, error) {
	return tasks.PairAndroidWifi(b.androidCtx(), host, port, code)
}

// AndroidWifiDiscover busca telefonos con depuracion inalambrica por mDNS.
func (b *Bridge) AndroidWifiDiscover() ([]tasks.AndroidMdnsService, error) {
	return tasks.DiscoverAndroidWifi(b.androidCtx())
}

// AndroidWifiConnect conecta con un telefono ya emparejado.
func (b *Bridge) AndroidWifiConnect(address string) (string, error) {
	return tasks.ConnectAndroidWifi(b.androidCtx(), address)
}

// AndroidWifiDisconnect corta la conexion Wi-Fi indicada.
func (b *Bridge) AndroidWifiDisconnect(address string) (string, error) {
	return tasks.DisconnectAndroidWifi(b.androidCtx(), address)
}

// AndroidWifiEnable pasa un telefono USB a modo TCP/IP y devuelve su IP.
func (b *Bridge) AndroidWifiEnable(serial string) (tasks.AndroidWifiResult, error) {
	return tasks.EnableAndroidWifi(b.androidCtx(), serial, 5555)
}

// AndroidAdbRestart reinicia el servidor adb cuando los puertos quedan en
// estado inconsistente (fallos de protocolo al emparejar).
func (b *Bridge) AndroidAdbRestart() (string, error) {
	return tasks.RestartAdbServer(b.androidCtx())
}
