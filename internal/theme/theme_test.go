package theme

import "testing"

func TestSaveAndLoadRoundTrip(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	want, ok := ByName("dracula")
	if !ok {
		t.Fatal("la paleta Dracula no existe")
	}
	Save(want)
	if got := Load(); got.Name != want.Name {
		t.Errorf("Load = %q, queria %q", got.Name, want.Name)
	}
}

func TestLoadFallsBackToDefault(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	if got := Load(); got.Name != Default().Name {
		t.Errorf("Load sin fichero = %q, queria %q", got.Name, Default().Name)
	}
}

func TestByNameIgnoresCaseAndSpaces(t *testing.T) {
	if _, ok := ByName("  DRACULA "); !ok {
		t.Error("ByName deberia ignorar mayusculas y espacios")
	}
	if _, ok := ByName("no-existe"); ok {
		t.Error("ByName acepto una paleta inexistente")
	}
}

func TestNextPrevWrap(t *testing.T) {
	first := Themes[0].Name
	last := Themes[len(Themes)-1].Name
	if got := Prev(first); got.Name != last {
		t.Errorf("Prev(%q) = %q, queria %q", first, got.Name, last)
	}
	if got := Next(last); got.Name != first {
		t.Errorf("Next(%q) = %q, queria %q", last, got.Name, first)
	}
}

func TestMixBounds(t *testing.T) {
	a := hex(0x000000)
	b := hex(0xffffff)
	if got := Mix(a, b, -1); got != a {
		t.Errorf("Mix con t<0 = %v, queria %v", got, a)
	}
	if got := Mix(a, b, 2); got != b {
		t.Errorf("Mix con t>1 = %v, queria %v", got, b)
	}
}
