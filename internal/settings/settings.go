// Package settings guarda las opciones globales de Compass (las que no
// dependen de un proyecto concreto) en %LOCALAPPDATA%\compass\settings.json.
//
// Es el equivalente ligero de la configuracion de la app: un fichero pequeno,
// sin dependencias y tolerante a errores (si falta o esta corrupto se usan los
// valores por defecto).
package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Settings son las opciones globales del usuario.
type Settings struct {
	// OpenOutputDir abre el Explorer en la carpeta/artefacto de salida al
	// terminar un build. Por defecto si (comportamiento historico).
	OpenOutputDir bool `json:"open_output_dir"`

	// CloseTabOnBuildEnd cierra la pestana del panel cuando termina una tarea
	// de compilacion (tras la cuenta atras de 10 s). Por defecto NO: la
	// pestana se queda abierta para poder leer la salida con calma.
	CloseTabOnBuildEnd bool `json:"close_tab_on_build_end"`

	// OpenRouterEndpoint es la base de la API de OpenRouter. Por defecto
	// https://openrouter.ai/api/v1 (se le anade /chat/completions).
	OpenRouterEndpoint string `json:"openrouter_endpoint"`

	// OpenRouterModel es el modelo usado para generar mensajes de commit.
	OpenRouterModel string `json:"openrouter_model"`

	// OpenRouterAPIKey es el bearer token de https://openrouter.ai/keys.
	OpenRouterAPIKey string `json:"openrouter_api_key"`

	// AIGitignore activa la generacion de reglas extra de .gitignore con
	// OpenRouter. Apagado (por defecto) se usan solo las plantillas estaticas
	// de cada tipo de proyecto; encendido, la IA propone reglas que pasan por
	// validacion y por el preview antes de escribirse.
	AIGitignore bool `json:"ai_gitignore"`

	// AndroidRequireDevice exige un telefono (o emulador) conectado antes de
	// lanzar una tarea de desarrollo Android. Encendido por defecto: sin
	// dispositivo esas tareas compilaban en balde para acabar fallando al
	// instalar. Se puede desactivar en Opciones.
	AndroidRequireDevice bool `json:"android_require_device"`

	// AndroidScreenshotScale es el porcentaje de la resolucion original que se
	// conserva en las capturas Android (100 = sin reescalar). Las capturas a
	// resolucion nativa pesan varios cientos de KB; reducirlas hace que pegar
	// la imagen en una CLI sea mucho mas barato. Se elige en Opciones.
	AndroidScreenshotScale int `json:"android_screenshot_scale"`

	// AutoCommitIdleMin son los minutos que el arbol debe quedarse quieto
	// antes de que el boton "Auto" del panel Git commitee. 0 o negativo se
	// normaliza al valor por defecto (2).
	AutoCommitIdleMin int `json:"auto_commit_idle_min"`
	// AutoCommitDisabled guarda las carpetas donde el usuario apago el boton
	// "Auto". El commit automatico viene activado por defecto en todo proyecto
	// git del workspace; esta lista es la excepcion explicita que sobrevive a
	// los reinicios.
	AutoCommitDisabled []string `json:"auto_commit_disabled"`
	// SoundPresets elige el preset de sonido de cada evento (build, commit,
	// terminal). Las claves son ids de evento y los valores ids de preset; el
	// paquete sound normaliza ambos y rellena los que falten.
	SoundPresets map[string]string `json:"sound_presets"`

	// TerminalPanelPct es el porcentaje del area central que ocupa el panel
	// de terminales. Lo ajusta el separador arrastrable entre las cards y el
	// terminal; se acota a un rango util para que ninguno de los dos quede
	// inutilizable.
	TerminalPanelPct int `json:"terminal_panel_pct"`

	// VibeDisabled son las CLIs de Vibe Coding que el usuario oculto de la
	// card. Se guarda la lista de deshabilitadas (y no la de habilitadas)
	// para que cualquier CLI nueva aparezca activa sin migrar el fichero.
	VibeDisabled []string `json:"vibe_disabled"`

	// KitD1Path es la raiz de Kit D1 (contiene worker/instances y scripts/).
	// El kit vive dentro de Compass como "Kit-D1/" (subtree); vacio = autodetectar
	// junto al proyecto activo o al exe, con fallback al checkout antiguo
	// "Core Station/Kit D1". El panel permite fijarlo explícitamente.
	KitD1Path string `json:"kit_d1_path"`

	// EyeImages guarda la imagen elegida para cada ojo de los paneles
	// laterales ("left" y "right"). Vacio = imagen predeterminada embebida.
	EyeImages map[string]string `json:"eye_images"`

	// AccentColor sobrescribe el acento principal (#rrggbb): botones,
	// bordes de foco, pestanas activas y realces. Vacio = naranja de fabrica.
	AccentColor string `json:"accent_color"`

	// Fondo de la ventana: imagen copiada a la carpeta de Compass y los
	// ajustes de alcance/intensidad/desenfoque. Path vacio = sin fondo.
	BackgroundPath     string `json:"background_path"`
	BackgroundScope    string `json:"background_scope"`
	BackgroundStrength int    `json:"background_strength"`
	BackgroundBlur     int    `json:"background_blur"`

	// ThemeMode elige entre seguir al sistema operativo o forzar claro/oscuro.
	// La paleta es fija (theme.Palette); el modo solo decide que variante se pinta.
	ThemeMode string `json:"theme_mode"`

	// CardHidden son las claves estables de los modulos que el usuario oculto.
	// Se guarda la lista de ocultas (no la de visibles) para que cualquier
	// modulo nuevo aparezca sin migrar el fichero.
	CardHidden []string `json:"card_hidden"`
	// CardOrder es el orden elegido para las cards. Las claves que no esten en
	// la lista conservan el orden canonico detras de las conocidas.
	CardOrder []string `json:"card_order"`
	// CardSize elige la densidad de la cuadricula: compact, cozy o large.
	CardSize string `json:"card_size"`
	// CardAccents sobrescribe el acento de una card por clave (#rrggbb).
	CardAccents map[string]string `json:"card_accents"`

	// SidebarWidth y RightWidth son los anchos en px de los paneles laterales.
	// Se acotan en Load/SetSettings para que nunca dejen la UI inutilizable.
	SidebarWidth int `json:"sidebar_width"`
	RightWidth   int `json:"right_width"`
}

// Default devuelve los valores de fabrica.
func Default() Settings {
	return Settings{
		OpenOutputDir: true,
		// Desactivado: al terminar un build la pestana se queda abierta.
		CloseTabOnBuildEnd: false,
		// Exigir dispositivo en las tareas de desarrollo Android.
		AndroidRequireDevice: true,
		// Capturas Android a resolucion nativa por defecto.
		AndroidScreenshotScale: 100,
		OpenRouterEndpoint:     "https://openrouter.ai/api/v1",
		// Vacio: GenerateCommit elige el gratuito mas rapido disponible si el
		// usuario no ha seleccionado uno en Opciones.
		OpenRouterModel:   "",
		AutoCommitIdleMin: 2,
		TerminalPanelPct:  60,
		// Por defecto se sigue el tema del sistema; la paleta se elige aparte.
		ThemeMode: "system",
		// Sin fondo por defecto; al elegir una imagen se activa.
		BackgroundScope:    "none",
		BackgroundStrength: 45,
		CardSize:           "cozy",
		SidebarWidth:       252,
		RightWidth:         300,
		// Por defecto todos los eventos se anuncian con voz. Los avisos de
		// terminal comparten frase con el build, pero el preset se puede
		// apagar por separado desde Opciones si se duplican.
		SoundPresets: map[string]string{
			"build_ok":     "voice",
			"build_error":  "voice",
			"commit_ok":    "voice",
			"commit_error": "voice",
			"task_ok":      "voice",
			"task_error":   "voice",
		},
	}
}

func configPath() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		return ""
	}
	return filepath.Join(base, "compass", "settings.json")
}

// Load lee las opciones guardadas. Un fichero ausente o invalido devuelve los
// valores por defecto (nunca es un error).
func Load() Settings {
	s := Default()
	path := configPath()
	if path == "" {
		return s
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return Default()
	}
	def := Default()
	// Los campos antiguos de Ollama/opencode que pueda haber en el fichero se
	// ignoran (no estan en el struct) y desaparecen al siguiente Save.
	if strings.TrimSpace(s.OpenRouterEndpoint) == "" {
		s.OpenRouterEndpoint = def.OpenRouterEndpoint
	}
	if strings.TrimSpace(s.OpenRouterModel) == "" {
		s.OpenRouterModel = def.OpenRouterModel
	}
	// El umbral del auto-commit se acota a un rango util: un valor 0 (fichero
	// antiguo o entrada vacia) no debe commitear al instante.
	// Un porcentaje de captura desconocido (fichero antiguo o edicion manual)
	// cae en resolucion nativa.
	s.AndroidScreenshotScale = NormalizeScreenshotScale(s.AndroidScreenshotScale)
	if s.AutoCommitIdleMin < 1 {
		s.AutoCommitIdleMin = def.AutoCommitIdleMin
	}
	if s.AutoCommitIdleMin > 240 {
		s.AutoCommitIdleMin = 240
	}
	// El reparto cards/terminal se acota: 0 (fichero antiguo) cae en el valor
	// por defecto y los extremos no pueden dejar un panel sin espacio.
	if s.TerminalPanelPct < 25 {
		s.TerminalPanelPct = def.TerminalPanelPct
	}
	if s.TerminalPanelPct > 80 {
		s.TerminalPanelPct = 80
	}
	// Rutas vacias o repetidas en la lista de proyectos con Auto apagado: se
	// limpian para que el arranque no compare entradas invalidas.
	if len(s.AutoCommitDisabled) > 0 {
		seen := map[string]bool{}
		clean := make([]string, 0, len(s.AutoCommitDisabled))
		for _, p := range s.AutoCommitDisabled {
			p = strings.TrimSpace(p)
			if p == "" || seen[strings.ToLower(p)] {
				continue
			}
			seen[strings.ToLower(p)] = true
			clean = append(clean, p)
		}
		s.AutoCommitDisabled = clean
	}
	s.VibeDisabled = NormalizeVibeDisabled(s.VibeDisabled)
	s.AccentColor = NormalizeAccentColor(s.AccentColor)
	s.BackgroundPath = strings.TrimSpace(s.BackgroundPath)
	s.BackgroundScope = NormalizeBackgroundScope(s.BackgroundScope)
	s.BackgroundStrength = ClampBackgroundStrength(s.BackgroundStrength)
	s.BackgroundBlur = ClampBackgroundBlur(s.BackgroundBlur)
	s.ThemeMode = NormalizeThemeMode(s.ThemeMode)
	s.CardSize = NormalizeCardSize(s.CardSize)
	s.CardHidden = NormalizeCardHidden(s.CardHidden)
	s.CardOrder = NormalizeCardOrder(s.CardOrder)
	s.CardAccents = NormalizeCardAccents(s.CardAccents)
	s.EyeImages = NormalizeEyeImages(s.EyeImages)
	s.SidebarWidth = ClampSidebarWidth(s.SidebarWidth)
	s.RightWidth = ClampRightWidth(s.RightWidth)
	return s
}

// NormalizeAccentColor acepta #rrggbb; cualquier otro valor vuelve al acento
// de fabrica (cadena vacia).
func NormalizeAccentColor(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if !IsHexColor(s) {
		return ""
	}
	return s
}

// BackgroundScopes son los alcances del fondo de la ventana.
var BackgroundScopes = []string{"none", "window", "center", "sides"}

// NormalizeBackgroundScope devuelve un alcance valido; cualquier otro valor
// cae en "none" para que un fichero antiguo no muestre un fondo inesperado.
func NormalizeBackgroundScope(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	for _, v := range BackgroundScopes {
		if s == v {
			return s
		}
	}
	return "none"
}

// ClampBackgroundStrength acota la intensidad del fondo a 0..100.
func ClampBackgroundStrength(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

// ClampBackgroundBlur acota el desenfoque a 0..24 px.
func ClampBackgroundBlur(v int) int {
	if v < 0 {
		return 0
	}
	if v > 24 {
		return 24
	}
	return v
}

// ThemeModes son los modos de tema admitidos.
var ThemeModes = []string{"system", "light", "dark"}

// NormalizeThemeMode devuelve un modo valido; cualquier otro valor cae en
// "system" para que un fichero antiguo o editado a mano siga funcionando.
func NormalizeThemeMode(mode string) string {
	mode = strings.ToLower(strings.TrimSpace(mode))
	for _, m := range ThemeModes {
		if mode == m {
			return mode
		}
	}
	return "system"
}

// CardSizes son las densidades admitidas para la cuadricula de cards.
var CardSizes = []string{"compact", "cozy", "large"}

// NormalizeCardSize devuelve una densidad valida; vacio o desconocido cae en
// "cozy", que es el aspecto actual.
func NormalizeCardSize(size string) string {
	size = strings.ToLower(strings.TrimSpace(size))
	for _, s := range CardSizes {
		if size == s {
			return size
		}
	}
	return "cozy"
}

// NormalizeCardHidden limpia las claves de modulos ocultos: minusculas, sin
// espacios y sin duplicados.
func NormalizeCardHidden(keys []string) []string {
	if len(keys) == 0 {
		return nil
	}
	seen := map[string]bool{}
	clean := make([]string, 0, len(keys))
	for _, k := range keys {
		k = strings.ToLower(strings.TrimSpace(k))
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		clean = append(clean, k)
	}
	return clean
}

// NormalizeCardOrder limpia el orden guardado conservando la primera aparicion
// de cada clave.
func NormalizeCardOrder(keys []string) []string {
	if len(keys) == 0 {
		return nil
	}
	seen := map[string]bool{}
	clean := make([]string, 0, len(keys))
	for _, k := range keys {
		k = strings.ToLower(strings.TrimSpace(k))
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		clean = append(clean, k)
	}
	return clean
}

// NormalizeCardAccents descarta claves vacias y valores que no sean #rrggbb.
func NormalizeCardAccents(accents map[string]string) map[string]string {
	if len(accents) == 0 {
		return nil
	}
	clean := make(map[string]string, len(accents))
	for k, v := range accents {
		k = strings.ToLower(strings.TrimSpace(k))
		v = strings.TrimSpace(v)
		if k == "" || !IsHexColor(v) {
			continue
		}
		clean[k] = v
	}
	if len(clean) == 0 {
		return nil
	}
	return clean
}

// EyePanels son los paneles con ojo propio.
var EyePanels = []string{"left", "right"}

// NormalizeEyeImages deja solo los paneles conocidos con una ruta no vacia.
func NormalizeEyeImages(images map[string]string) map[string]string {
	if len(images) == 0 {
		return nil
	}
	clean := make(map[string]string, len(EyePanels))
	for _, panel := range EyePanels {
		if p := strings.TrimSpace(images[panel]); p != "" {
			clean[panel] = p
		}
	}
	if len(clean) == 0 {
		return nil
	}
	return clean
}

// IsHexColor comprueba el formato #rrggbb.
func IsHexColor(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	for _, c := range s[1:] {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// ClampSidebarWidth acota el ancho del sidebar; 0 usa el valor por defecto.
func ClampSidebarWidth(px int) int {
	if px <= 0 {
		return 252
	}
	if px < 200 {
		return 200
	}
	if px > 360 {
		return 360
	}
	return px
}

// ClampRightWidth acota el ancho del panel derecho; 0 usa el valor por defecto.
func ClampRightWidth(px int) int {
	if px <= 0 {
		return 300
	}
	if px < 240 {
		return 240
	}
	if px > 480 {
		return 480
	}
	return px
}

// ScreenshotScales son los porcentajes admitidos para las capturas Android.
// Se exponen para que la GUI y el backend usen la misma lista.
var ScreenshotScales = []int{100, 75, 50, 25}

// NormalizeScreenshotScale devuelve un porcentaje valido; cualquier otro valor
// se interpreta como 100 (sin reescalar).
func NormalizeScreenshotScale(pct int) int {
	for _, v := range ScreenshotScales {
		if pct == v {
			return pct
		}
	}
	return 100
}

// NormalizeVibeDisabled limpia la lista de CLIs de Vibe Coding deshabilitadas:
// recorta espacios, descarta vacios y duplicados (sin distinguir mayusculas).
func NormalizeVibeDisabled(keys []string) []string {
	if len(keys) == 0 {
		return nil
	}
	seen := map[string]bool{}
	clean := make([]string, 0, len(keys))
	for _, k := range keys {
		k = strings.TrimSpace(k)
		if k == "" || seen[strings.ToLower(k)] {
			continue
		}
		seen[strings.ToLower(k)] = true
		clean = append(clean, k)
	}
	return clean
}

// SameVibeDisabled compara dos listas de CLIs deshabilitadas sin importar el
// orden ni las mayusculas. Se usa para reescribir el menu del Explorador solo
// cuando los interruptores cambian de verdad.
func SameVibeDisabled(a, b []string) bool {
	x, y := NormalizeVibeDisabled(a), NormalizeVibeDisabled(b)
	if len(x) != len(y) {
		return false
	}
	seen := make(map[string]bool, len(x))
	for _, k := range x {
		seen[strings.ToLower(k)] = true
	}
	for _, k := range y {
		if !seen[strings.ToLower(k)] {
			return false
		}
	}
	return true
}

// Save persiste las opciones. Un fallo de escritura no es fatal.
func Save(s Settings) {
	path := configPath()
	if path == "" {
		return
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	_ = os.WriteFile(path, append(data, '\n'), 0o644)
}
