package webui

import (
	"fmt"
	"sort"
	"strings"

	"compass/internal/menu"
	"compass/internal/project"
	"compass/internal/settings"
	"compass/internal/tasks"
)

// menuItems es el orden canónico de cards (mismo que la TUI/GUI anterior).
var menuItems = []menu.MenuItem{
	menu.WindowsDev, menu.AndroidDev, menu.AndroidHmr, menu.WindowsBuild,
	menu.AndroidBuildArm64, menu.AndroidBuildArmv7, menu.AndroidBuildAll,
	menu.InstallDebug, menu.FlutterProfile, menu.Tests,
	menu.Clean, menu.DebugAndroid, menu.Signing, menu.VersionItem,
	menu.Git, menu.ConfigureTerminal, menu.Environment,
	menu.VibeCoding, menu.ScreenshotAndroid,
}

var allMenuItems = menuItems

// hiddenMenuItems son cards retiradas del menu. Se deja el item en menuItems
// (y en el enum de menu) para no desplazar los indices que usan los temas y los
// IDs de pestaña, pero no se muestra nunca.
var hiddenMenuItems = map[menu.MenuItem]bool{
	menu.FlutterProfile: true, // modo --profile de Flutter retirado
	// Git se gestiona entero en la pestana Git del panel derecho (estado,
	// init, remoto, commits): ya no tiene card ni subcards en el menu.
	menu.Git: true,
	// Vibe Coding deja de ser una card con submenu: cada CLI habilitada e
	// instalada es su propia card (ver GetMenu). El item se conserva para no
	// desplazar los indices del enum.
	menu.VibeCoding: true,
}

// menuItem devuelve la card del indice. WindowsDev vale 0, asi que el valor
// cero NO puede usarse como centinela de "no existe".
func menuItem(i int) (menu.MenuItem, bool) {
	if i < 0 || i >= len(menuItems) {
		return 0, false
	}
	return menuItems[i], true
}

// Subcard es una opcion de un submenu nativo (Release / Git / Entorno).
type Subcard struct {
	Task        string `json:"task"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

// Subcards devuelve las subcards de una card, o nil si la card ejecuta su
// tarea directamente. Replica el comportamiento de la GUI Gio, que abria un
// dialogo nativo para estos cuatro casos.
func (b *Bridge) Subcards(taskID string) []Subcard {
	b.mu.Lock()
	ctx := b.ctx
	b.mu.Unlock()
	if ctx == nil {
		return nil
	}
	idx := 0
	if _, err := fmt.Sscanf(taskID, "%d", &idx); err != nil {
		return nil
	}
	item, ok := menuItem(idx)
	if !ok {
		return nil
	}
	switch item {
	case menu.WindowsBuild:
		if ctx.ProjectType == project.TypeGo || ctx.ProjectType == project.TypeGoWails {
			return []Subcard{
				{"windows-release-x64", "Windows x64", "64 bits · uso general", "run"},
				{"windows-release-all", "Todos", "Compila x86 + x64 + ARM64", "test"},
				{"windows-release-x86", "Windows x86", "32 bits · PCs y VM antiguas", "build"},
				{"windows-release-arm64", "Windows ARM64", "Snapdragon X · bajo consumo", "install"},
			}
		}
		if ctx.ProjectType == project.TypeFlutter {
			return []Subcard{
				{"windows-build", "Windows " + tasks.HostArchLabel(), "Build del release · equipo actual", "run"},
				{"flutter-portable", "Portable (un exe)", "Todo dentro · extrae al ejecutar", "install"},
				{"flutter-installer", "Instalador", "Setup.exe con todo dentro", "build"},
			}
		}
	case menu.AndroidBuildArm64, menu.AndroidBuildAll:
		return []Subcard{
			{"android-release-arm64", "Android arm64", "arm64-v8a · móviles modernos", "android"},
			{"android-release-armv7", "Android armv7", "armeabi-v7a · equipos antiguos", "apk32"},
			{"android-release-universal", "Android universal", "Una APK con todas las ABIs", "apk"},
			{"android-release-all", "Todos", "Compila las tres APK en serie", "aab"},
		}
	case menu.Clean:
		// Mismas acciones que el submenu de la TUI, pero como cards.
		opts := tasks.CleanupOptions()
		out := make([]Subcard, 0, len(opts))
		for _, o := range opts {
			out = append(out, Subcard{
				Task:        "clean-do-" + o.Key,
				Label:       o.Label,
				Description: o.Description,
				Icon:        o.ColorKey,
			})
		}
		return out
	case menu.Signing:
		// Mismas acciones que el submenu de la TUI, pero como cards.
		opts := tasks.SigningOptions()
		out := make([]Subcard, 0, len(opts))
		for _, o := range opts {
			out = append(out, Subcard{
				Task:        "signing-do-" + o.Key,
				Label:       o.Label,
				Description: o.Description,
				Icon:        o.ColorKey,
			})
		}
		return out
	case menu.Environment:
		return []Subcard{
			{"env-do-backup", "Backup completo", "Variables, inventario y archivos", "environment"},
			{"env-do-inventory", "Solo inventario", "Herramientas y versiones, sin copiar", "version"},
			{"env-do-restore", "Restaurar entorno", "Variables, rutas y rollback", "clean"},
			{"env-do-validate", "Validar backup", "Diff sin modificar nada", "debug"},
			{"env-do-open", "Abrir respaldos", "Carpeta de respaldos de Compass", "git"},
		}
	}
	return nil
}

// disabledVibeSet convierte la lista guardada de CLIs deshabilitadas en un
// conjunto con claves en minusculas para comparar sin depender de mayusculas.
func disabledVibeSet(keys []string) map[string]bool {
	if len(keys) == 0 {
		return nil
	}
	set := make(map[string]bool, len(keys))
	for _, k := range keys {
		set[strings.ToLower(strings.TrimSpace(k))] = true
	}
	return set
}

// VibeToolOption describe una CLI de Vibe Coding para el modal de Opciones:
// si esta instalada y si el usuario la tiene habilitada en la card.
type VibeToolOption struct {
	Key     string `json:"key"`
	Title   string `json:"title"`
	Path    string `json:"path"`
	Found   bool   `json:"found"`
	Enabled bool   `json:"enabled"`
}

// GetVibeTools devuelve el catalogo completo de CLIs (incluidas las ocultas)
// para que Opciones pueda listarlas con su interruptor. El menu solo muestra
// las habilitadas e instaladas.
func (b *Bridge) GetVibeTools() []VibeToolOption {
	disabled := disabledVibeSet(settings.Load().VibeDisabled)
	tools := tasks.VibeTools()
	out := make([]VibeToolOption, 0, len(tools))
	for _, t := range tools {
		out = append(out, VibeToolOption{
			Key:     t.Key,
			Title:   t.Title,
			Path:    t.Path,
			Found:   t.Found,
			Enabled: !disabled[strings.ToLower(t.Key)],
		})
	}
	return out
}

// taskFor mapea una card a su tarea CLI segun el tipo de proyecto.
func taskFor(item menu.MenuItem, pt project.ProjectType) string {
	switch item {
	case menu.WindowsDev:
		return "windows-dev"
	case menu.AndroidDev:
		return "android-dev"
	case menu.AndroidHmr:
		// Python recarga Uvicorn (android-hmr) y Go puro usa Air (go-hmr).
		// En el resto de tipos la card no se muestra (Label devuelve "").
		switch pt {
		case project.TypePython:
			return "android-hmr"
		case project.TypeGo:
			return "go-hmr"
		}
		return ""
	case menu.WindowsBuild:
		switch pt {
		case project.TypeGo, project.TypeGoWails:
			return "windows-release"
		default:
			return "windows-build"
		}
	case menu.AndroidBuildArm64:
		return "android-release"
	case menu.AndroidBuildAll:
		return "android-aab"
	case menu.InstallDebug:
		return "android-install-debug"
	case menu.Tests:
		switch pt {
		case project.TypePython:
			return "python-test"
		case project.TypeGo:
			return "go-test"
		}
	case menu.Clean:
		return "clean"
	case menu.DebugAndroid:
		return "debug-android"
	case menu.Signing:
		return "signing"
	case menu.VersionItem:
		return "version"
	case menu.Git:
		return "git"
	case menu.ConfigureTerminal:
		return "terminal"
	case menu.Environment:
		return "environment"
	case menu.VibeCoding:
		return "vibe"
	case menu.ScreenshotAndroid:
		return "android-screenshot"
	}
	return ""
}

// cardAvailable aplica los filtros que deciden si una card tiene sentido para
// el proyecto activo. Se usa tanto para GetMenu como para GetModules.
func cardAvailable(item menu.MenuItem, ctx *project.ProjectContext) bool {
	if ctx == nil || hiddenMenuItems[item] {
		return false
	}
	if item.Label(ctx.ProjectType) == "" {
		return false
	}
	// Las cards de Android solo tienen sentido si el proyecto trae el
	// modulo Android generado (build/android, android/ o gradlew).
	if item.IsAndroid(ctx.ProjectType) && !ctx.HasAndroidProject {
		return false
	}
	// En Go+Wails, Win Dev / Win Release lanzan `wails3 task ...`: sin
	// Taskfile.yml el CLI aborta con "No Taskfile found".
	if item.NeedsWailsTasks() && ctx.ProjectType == project.TypeGoWails && !ctx.HasTaskfile {
		return false
	}
	// Solo se muestran cards con una tarea real para este tipo de proyecto.
	return tasks.Available(taskFor(item, ctx.ProjectType), ctx.ProjectType)
}

// menuItemInfo arma el DTO de una card con la etiqueta resuelta para un tipo
// de proyecto. Lo comparten el menu real y el catalogo de personalizacion.
func menuItemInfo(i int, item menu.MenuItem, label, desc, platform string) MenuItemInfo {
	return MenuItemInfo{
		ID:          fmt.Sprintf("%d", i),
		Key:         item.ColorKey(),
		Label:       label,
		Description: desc,
		Icon:        item.Icon(),
		Color:       item.ColorKey(),
		Section:     item.Section(),
		Platform:    platform,
	}
}

// buildMenu arma las cards disponibles en el orden canonico, sin preferencias.
func buildMenu(ctx *project.ProjectContext) []MenuItemInfo {
	out := []MenuItemInfo{}
	if ctx == nil {
		return out
	}
	for i, item := range allMenuItems {
		if !cardAvailable(item, ctx) {
			continue
		}
		out = append(out, menuItemInfo(i, item,
			item.Label(ctx.ProjectType),
			item.Description(ctx.ProjectType),
			item.Platform(ctx.ProjectType),
		))
	}
	return out
}

// buildModuleCatalog devuelve todas las cards configurables cuando no hay un
// proyecto activo. Sin esto, abrir Interfaz antes de abrir un proyecto dejaba
// la lista de modulos vacia y no habia donde elegir acentos. La etiqueta se
// resuelve con el primer tipo de proyecto que la defina; las preferencias
// (acento, orden, ocultar) se guardan por clave y se aplican al abrir uno.
func buildModuleCatalog() []MenuItemInfo {
	types := []project.ProjectType{
		project.TypeFlutter,
		project.TypeKotlin,
		project.TypeGoWails,
		project.TypeGo,
		project.TypePython,
	}
	out := []MenuItemInfo{}
	for i, item := range allMenuItems {
		if hiddenMenuItems[item] {
			continue
		}
		label, desc, platform := "", "", ""
		for _, pt := range types {
			if l := item.Label(pt); l != "" {
				label, desc, platform = l, item.Description(pt), item.Platform(pt)
				break
			}
		}
		if label == "" {
			continue
		}
		out = append(out, menuItemInfo(i, item, label, desc, platform))
	}
	return out
}

// applyModulePrefs oculta las cards desactivadas y ordena segun card_order.
// Las claves conocidas van primero en el orden guardado; las nuevas o
// desconocidas conservan el orden canonico detras, sin migracion.
func applyModulePrefs(items []MenuItemInfo, s settings.Settings, includeHidden bool) []MenuItemInfo {
	hidden := make(map[string]bool, len(s.CardHidden))
	for _, k := range s.CardHidden {
		hidden[strings.ToLower(k)] = true
	}
	order := make(map[string]int, len(s.CardOrder))
	for i, k := range s.CardOrder {
		order[strings.ToLower(k)] = i
	}

	out := make([]MenuItemInfo, 0, len(items))
	for _, it := range items {
		if !includeHidden && hidden[strings.ToLower(it.Key)] {
			continue
		}
		out = append(out, it)
	}
	sort.SliceStable(out, func(i, j int) bool {
		oi, iok := order[strings.ToLower(out[i].Key)]
		oj, jok := order[strings.ToLower(out[j].Key)]
		if iok && jok {
			return oi < oj
		}
		if iok != jok {
			return iok
		}
		return false
	})
	return out
}

// mergeModules une dos listas por clave conservando el orden de base y
// agregando al final las claves que solo esten en extra.
func mergeModules(base, extra []MenuItemInfo) []MenuItemInfo {
	seen := make(map[string]bool, len(base)+len(extra))
	out := make([]MenuItemInfo, 0, len(base)+len(extra))
	for _, it := range base {
		k := strings.ToLower(it.Key)
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, it)
	}
	for _, it := range extra {
		k := strings.ToLower(it.Key)
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, it)
	}
	return out
}

// ModuleInfo es una card del catalogo de interfaz, incluida su visibilidad.
type ModuleInfo struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Section     string `json:"section"`
	Hidden      bool   `json:"hidden"`
}

// GetModules devuelve el catalogo completo de cards para que la UI de
// personalizacion pueda ocultarlas, reordenarlas y darles acento. La
// personalizacion es global por clave: la lista no se limita a las cards del
// proyecto activo, asi que ocultar una card vale para todos los proyectos.
func (b *Bridge) GetModules() []ModuleInfo {
	b.mu.Lock()
	ctx := b.ctx
	b.mu.Unlock()
	s := settings.Load()
	hidden := make(map[string]bool, len(s.CardHidden))
	for _, k := range s.CardHidden {
		hidden[strings.ToLower(k)] = true
	}
	// Catalogo completo + lo que el proyecto activo aporte de mas (por si
	// algun tipo define una card que el catalogo generico no conoce).
	base := buildModuleCatalog()
	if ctx != nil {
		base = mergeModules(base, buildMenu(ctx))
	}
	items := applyModulePrefs(base, s, true)
	out := make([]ModuleInfo, 0, len(items))
	for _, it := range items {
		out = append(out, ModuleInfo{
			Key:         it.Key,
			Label:       it.Label,
			Description: it.Description,
			Icon:        it.Icon,
			Section:     it.Section,
			Hidden:      hidden[strings.ToLower(it.Key)],
		})
	}
	return out
}
