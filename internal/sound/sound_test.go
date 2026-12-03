package sound

import "testing"

func TestNormalizeFillsDefaultsAndDropsUnknown(t *testing.T) {
	got := Normalize(map[string]string{
		"build_ok":     "voice_fast",
		"build_error":  "desconocido",
		"commit_ok":    "  tones  ",
		"evento_falso": "voice",
	})
	if got["build_ok"] != "voice_fast" {
		t.Fatalf("build_ok deberia conservar voice_fast, got %q", got["build_ok"])
	}
	if got["build_error"] != "voice" {
		t.Fatalf("un preset desconocido deberia caer en voice, got %q", got["build_error"])
	}
	if got["commit_ok"] != "tones" {
		t.Fatalf("commit_ok deberia recortar espacios, got %q", got["commit_ok"])
	}
	if _, ok := got["evento_falso"]; ok {
		t.Fatalf("Normalize no deberia conservar eventos desconocidos")
	}
	if got["task_ok"] != "voice" || got["task_error"] != "voice" {
		t.Fatalf("los eventos de terminal deberian anunciarse con voz por defecto")
	}
	if len(got) != len(Events()) {
		t.Fatalf("Normalize deberia devolver un preset por evento, got %d", len(got))
	}
}

func TestCatalogHasPresetsForEveryEvent(t *testing.T) {
	valid := map[string]bool{}
	for _, p := range Presets() {
		valid[p.ID] = true
	}
	for _, ev := range Events() {
		if !valid[ev.DefaultPreset] {
			t.Fatalf("el evento %s apunta a un preset inexistente %q", ev.ID, ev.DefaultPreset)
		}
		if ev.Phrase == "" {
			t.Fatalf("el evento %s no tiene frase de voz", ev.ID)
		}
	}
}
