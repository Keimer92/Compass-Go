package webui

// NotifyAttention llama la atencion del usuario cuando la ventana no esta
// enfocada: hace parpadear el icono en la barra de tareas hasta que se activa.
// Si la ventana ya tiene el foco no hace nada, porque el aviso en pantalla
// (toast + sonido) ya es suficiente.
func (b *Bridge) NotifyAttention() {
	if app == nil {
		return
	}
	w, ok := app.Window.Get("main")
	if !ok || w == nil || w.IsFocused() {
		return
	}
	w.Flash(true)
}
