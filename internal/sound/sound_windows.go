//go:build windows

// Package sound emite los avisos de Compass.
//
// Los eventos se anuncian con locuciones en espanol incluidas en el binario
// ("Tarea terminada", "Commit realizado"...). Se reproducen con PlaySound en
// modo memoria, asi que no dependen de voces instaladas ni de ficheros
// externos, y Stop puede purgarlas al instante: al cerrar Compass no queda
// ningun audio sonando. El preset "tones" conserva los pitidos historicos.
package sound

import (
	"embed"
	"strings"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"compass/internal/settings"
)

// Event identifica un aviso sonoro de Compass.
type Event string

const (
	// EventBuildOK suena cuando un build termina sin errores.
	EventBuildOK Event = "build_ok"
	// EventBuildError suena cuando un build falla.
	EventBuildError Event = "build_error"
	// EventCommitOK suena al crear un commit (manual o automatico).
	EventCommitOK Event = "commit_ok"
	// EventCommitError suena cuando un commit no se puede crear.
	EventCommitError Event = "commit_error"
	// EventTaskOK suena cuando un proceso del terminal termina bien.
	EventTaskOK Event = "task_ok"
	// EventTaskError suena cuando un proceso del terminal termina con error.
	EventTaskError Event = "task_error"
)

// EventInfo describe un evento para la UI de Opciones.
type EventInfo struct {
	ID            string `json:"id"`
	Label         string `json:"label"`
	Description   string `json:"description"`
	Phrase        string `json:"phrase"`
	DefaultPreset string `json:"default_preset"`
}

// PresetInfo describe un conjunto de sonidos para la UI de Opciones.
type PresetInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// eventList es el orden en el que la UI muestra los eventos.
var eventList = []EventInfo{
	{string(EventBuildOK), "Build completado", "Al terminar un build sin errores", "Build completado", "voice"},
	{string(EventBuildError), "Build fallido", "Cuando un build termina con error", "El build ha fallado", "voice"},
	{string(EventCommitOK), "Commit creado", "Al crear un commit, manual o automatico", "Commit realizado", "voice"},
	{string(EventCommitError), "Commit fallido", "Cuando un commit no se puede crear", "No se pudo crear el commit", "voice"},
	{string(EventTaskOK), "Tarea completada", "Cuando un proceso del terminal termina bien", "Tarea terminada", "voice"},
	{string(EventTaskError), "Tarea fallida", "Cuando un proceso del terminal termina con error", "La tarea ha fallado", "voice"},
}

// presetList es el orden en el que la UI muestra los presets.
var presetList = []PresetInfo{
	{"voice", "Voz", "Voz femenina en espanol, ritmo natural"},
	{"voice_fast", "Voz rapida", "La misma voz, mas rapida y energica"},
	{"voice_calm", "Voz calmada", "Voz masculina, pausada y suave"},
	{"tones", "Tonos", "Los pitidos clasicos de Compass"},
	{"none", "Silencio", "Sin sonido"},
}

//go:embed wav/*.wav
var wavFS embed.FS

// wavs guarda cada locucion por "<evento>_<preset>". Los datos viven en el
// binario: PlaySound los reproduce desde memoria sin copiarlos.
var wavs = func() map[string][]byte {
	out := make(map[string][]byte, 18)
	entries, err := wavFS.ReadDir("wav")
	if err != nil {
		return out
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".wav") {
			continue
		}
		data, err := wavFS.ReadFile("wav/" + entry.Name())
		if err != nil {
			continue
		}
		out[strings.TrimSuffix(entry.Name(), ".wav")] = data
	}
	return out
}()

// tone es una nota de la secuencia. gapMs es la pausa posterior.
type tone struct {
	freq  uint32
	ms    uint32
	gapMs uint32
}

// tonesByEvent guarda la secuencia clasica de cada evento.
var tonesByEvent = map[Event][]tone{
	EventBuildOK:     {{880, 110, 20}, {1175, 110, 20}, {1568, 180, 0}},
	EventBuildError:  {{440, 160, 30}, {311, 260, 0}},
	EventCommitOK:    {{988, 90, 20}, {1319, 140, 0}},
	EventCommitError: {{392, 120, 25}, {294, 200, 0}},
	EventTaskOK:      {{1047, 80, 20}, {1319, 80, 20}, {1568, 120, 0}},
	EventTaskError:   {{330, 150, 25}, {262, 200, 0}},
}

var (
	winmm         = windows.NewLazySystemDLL("winmm.dll")
	procPlaySound = winmm.NewProc("PlaySoundW")
	kernel32      = windows.NewLazySystemDLL("kernel32.dll")
	procBeep      = kernel32.NewProc("Beep")
	closing       atomic.Bool
)

const (
	sndAsync     = 0x0001
	sndNoDefault = 0x0002
	sndMemory    = 0x0004
	sndPurge     = 0x0040
)

// playWav reproduce una locucion desde memoria. Con wait=true bloquea hasta
// que termina, para que un proceso hijo no muera a mitad de la frase.
func playWav(data []byte, wait bool) {
	if len(data) == 0 {
		return
	}
	flags := uintptr(sndMemory | sndNoDefault)
	if !wait {
		flags |= sndAsync
	}
	_, _, _ = procPlaySound.Call(uintptr(unsafe.Pointer(&data[0])), 0, flags)
}

func beep(freq, ms uint32) {
	// Beep es sincrono: bloquea hasta que termina el tono.
	_, _, _ = procBeep.Call(uintptr(freq), uintptr(ms))
}

func playTones(tones []tone) {
	for _, t := range tones {
		if closing.Load() {
			return
		}
		beep(t.freq, t.ms)
		if t.gapMs > 0 {
			time.Sleep(time.Duration(t.gapMs) * time.Millisecond)
		}
	}
}

// Events devuelve los eventos disponibles en el orden de la UI.
func Events() []EventInfo {
	out := make([]EventInfo, len(eventList))
	copy(out, eventList)
	return out
}

// Presets devuelve los presets disponibles en el orden de la UI.
func Presets() []PresetInfo {
	out := make([]PresetInfo, len(presetList))
	copy(out, presetList)
	return out
}

func validPreset(id string) bool {
	for _, p := range presetList {
		if p.ID == id {
			return true
		}
	}
	return false
}

// Normalize completa un mapa evento->preset con los valores por defecto y
// descarta ids desconocidos. Se usa al leer y al guardar las opciones.
func Normalize(m map[string]string) map[string]string {
	out := make(map[string]string, len(eventList))
	for _, ev := range eventList {
		p := strings.TrimSpace(m[ev.ID])
		if !validPreset(p) {
			p = ev.DefaultPreset
		}
		out[ev.ID] = p
	}
	return out
}

// presetFor resuelve el preset guardado para un evento.
func presetFor(e Event) string {
	m := settings.Load().SoundPresets
	for _, ev := range eventList {
		if ev.ID != string(e) {
			continue
		}
		p := strings.TrimSpace(m[ev.ID])
		if validPreset(p) {
			return p
		}
		return ev.DefaultPreset
	}
	return "voice"
}

func wavFor(e Event, preset string) []byte {
	return wavs[string(e)+"_"+preset]
}

// Play reproduce el aviso configurado para el evento. Es asincrono: no
// bloquea el hilo que lo llama (UI, commit, terminal).
func Play(e Event) {
	if closing.Load() {
		return
	}
	preset := presetFor(e)
	if preset == "none" {
		return
	}
	if preset == "tones" {
		go playTones(tonesByEvent[e])
		return
	}
	if data := wavFor(e, preset); len(data) > 0 {
		playWav(data, false)
		return
	}
	// Sin locucion para esa combinacion: se cae a los tonos clasicos.
	go playTones(tonesByEvent[e])
}

// PlayWait reproduce el aviso y espera a que termine. Lo usan los procesos
// hijos que lanzan un build y salen enseguida: sin esperar, la voz se cortaria
// a mitad de la frase.
func PlayWait(e Event) {
	if closing.Load() {
		return
	}
	preset := presetFor(e)
	if preset == "none" {
		return
	}
	if preset == "tones" {
		playTones(tonesByEvent[e])
		return
	}
	if data := wavFor(e, preset); len(data) > 0 {
		playWav(data, true)
		return
	}
	playTones(tonesByEvent[e])
}

// Preview reproduce un evento con un preset concreto sin tocar lo guardado.
// Lo usa el boton de escucha de Opciones.
func Preview(e Event, preset string) {
	if closing.Load() {
		return
	}
	if !validPreset(preset) {
		preset = "voice"
	}
	if preset == "none" {
		return
	}
	if preset == "tones" {
		go playTones(tonesByEvent[e])
		return
	}
	if data := wavFor(e, preset); len(data) > 0 {
		playWav(data, false)
		return
	}
	go playTones(tonesByEvent[e])
}

// Stop purga cualquier audio en curso y deja de aceptar avisos nuevos. Se
// llama al cerrar la ventana para que no queden sonidos sonando.
func Stop() {
	closing.Store(true)
	_, _, _ = procPlaySound.Call(0, 0, sndPurge)
}

// Success anuncia que el build termino bien.
func Success() { PlayWait(EventBuildOK) }

// Failure anuncia que el build fallo.
func Failure() { PlayWait(EventBuildError) }
