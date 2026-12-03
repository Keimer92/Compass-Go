// Command compass-web es la GUI web (Wails v3 + Svelte) de Compass Go.
package main

import (
	"embed"
	"flag"
	"fmt"
	"os"
	"strings"

	"compass/assets"
	"compass/internal/prompts"
	"compass/internal/settings"
	"compass/internal/sound"
	"compass/internal/tasks"
	"compass/internal/theme"
	"compass/internal/webui"
	"compass/internal/windialog"
	"compass/internal/workspace"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var frontendFS embed.FS

func main() {
	// El binario es de subsistema GUI: sin esto, cuando Compass se reinvoca con
	// --task dentro de la ConPTY del terminal embebido no hay consola padre y la
	// salida de la tarea se perderia.
	windialog.AttachParentConsole()

	var task, shortTask, path string
	flag.StringVar(&task, "task", "", "tarea directa")
	flag.StringVar(&shortTask, "t", "", "alias de --task")
	flag.StringVar(&path, "path", "", "ruta del proyecto")
	flag.StringVar(&path, "p", "", "alias de --path")
	pick := flag.Bool("pick", false, "elegir la carpeta con un navegador")
	// --dev sirve la UI desde el servidor de Vite (HMR) en vez del bundle
	// embebido. Lo usa dev.bat; en una compilacion con -tags production Wails
	// ignora la variable y siempre sirve el bundle.
	dev := flag.Bool("dev", false, "sirve el frontend desde Vite (HMR)")
	// --portable lo enciende el toggle del modal Win Release. Apagado (por
	// defecto) el release de escritorio deja solo el instalador.
	portable := flag.Bool("portable", false, "incluye el portable en el release de escritorio")
	flag.Parse()

	tasks.SetIncludePortable(*portable)

	// Se usa 127.0.0.1 y no localhost: en Windows `localhost` puede resolverse
	// primero a ::1 y Vite escucha solo en IPv4 (server.host), con lo que el
	// proxy de Wails no encontraria el servidor.
	if *dev && os.Getenv("FRONTEND_DEVSERVER_URL") == "" {
		os.Setenv("FRONTEND_DEVSERVER_URL", "http://127.0.0.1:5173")
	}

	t := task
	if t == "" {
		t = shortTask
	}

	// Las tareas globales (menu contextual, vibe coding, opencode...) no
	// dependen de un proyecto y se despachan antes de detectar nada.
	if t != "" && tasks.IsGlobalTask(t) {
		// Las tareas context-doc-* operan sobre --path (otro proyecto), así que
		// hay que hacer chdir antes de despacharlas.
		if strings.HasPrefix(t, "context-doc") && path != "" {
			if err := os.Chdir(strings.Trim(path, `"`)); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
		if err := tasks.RunGlobalTask(t); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	// Explorer/pwsh pueden dejar comillas literales en la ruta.
	path = strings.Trim(strings.TrimSpace(path), `"`)

	dir := path
	if dir == "" || *pick {
		cwd, err := os.Getwd()
		if err != nil {
			fail(err)
		}
		if *pick {
			chosen, err := prompts.PickProjectRoot(cwd)
			if err != nil || chosen == "" {
				return
			}
			dir = chosen
		} else {
			dir = cwd
		}
	}

	// Las cards abren este mismo binario con --task dentro de una ConPTY.
	if t != "" {
		if err := webui.RunTaskDirect(t, dir); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	// Si ya hay una ventana abierta, le pasamos la carpeta y salimos: asi el
	// menu contextual apila proyectos en la misma ventana. En desarrollo se
	// omite: si la version instalada esta abierta, se quedaria el foco y no
	// veriamos los cambios de esta compilacion.
	if !*dev && workspace.TryForward(dir) {
		return
	}

	runApp(dir)
}

func runApp(dir string) {
	bridge := webui.NewBridge(dir)
	app := application.New(application.Options{
		Name:        "Compass Go",
		Description: "Compass Go - GUI web",
		// La barra de titulo usa el icono del exe; como go-winres lo embebe con
		// un ID que Wails no busca, se le pasa explicitamente.
		Icon: assets.CompassICO,
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(frontendFS),
		},
		Services: []application.Service{
			application.NewService(bridge),
		},
		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: false,
		},
	})

	// Sin esto, los eventos pty:data / pty:exit no llegan al frontend.
	webui.SetApp(app)

	// Silencia primero (deja de aceptar avisos y purga la locucion en curso)
	// y despues cierra los procesos hijos: al matar una tarea su WaitExit no
	// debe anunciar un falso error justo cuando la ventana desaparece.
	app.OnShutdown(sound.Stop)
	app.OnShutdown(bridge.Shutdown)

	// IPC: otra instancia (menu contextual / segunda invocacion) puede apilar
	// una carpeta en esta ventana en vez de abrir una nueva.
	if stop, err := workspace.Listen(bridge.AddProject); err == nil {
		app.OnShutdown(stop)
	}

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      "main",
		Title:     "Compass Go",
		Width:     1280,
		Height:    800,
		MinWidth:  900,
		MinHeight: 600,
		// Evita el destello del fondo por defecto antes de que el
		// webview pinte: usa la paleta y el modo guardados.
		BackgroundColour: initialWindowBackground(),
		StartState:       application.WindowStateMaximised,
	})

	if err := app.Run(); err != nil {
		fail(err)
	}
}

// initialWindowBackground pinta el fondo nativo con la paleta. Si el modo es
// claro usa la variante clara; en "system" se queda con la oscura y el
// frontend corrige en cuanto conoce la preferencia del sistema.
func initialWindowBackground() application.RGBA {
	th := theme.Palette
	if settings.Load().ThemeMode == "light" {
		if light := theme.Light(th); light != nil {
			th = light
		}
	}
	r, g, b := th.Background.RGB()
	return application.NewRGB(uint8(r), uint8(g), uint8(b))
}

// fail muestra el error en un dialogo nativo (no hay consola propia).
func fail(err error) {
	windialog.Error("Compass Go", err.Error())
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
