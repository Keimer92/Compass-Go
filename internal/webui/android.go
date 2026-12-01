package webui

import (
	"errors"

	"compass/internal/tasks"
)

// TakeAndroidScreenshot captura la pantalla del dispositivo Android conectado y
// la deja en el portapapeles de Windows como imagen. La card "Captura" no abre
// una pestaña de terminal: el resultado se muestra como aviso en la GUI.
func (b *Bridge) TakeAndroidScreenshot() (tasks.ScreenshotInfo, error) {
	b.mu.Lock()
	ctx := b.ctx
	b.mu.Unlock()
	if ctx == nil {
		return tasks.ScreenshotInfo{}, errors.New("no hay proyecto activo")
	}
	return tasks.CaptureAndroidScreenshot(ctx)
}
