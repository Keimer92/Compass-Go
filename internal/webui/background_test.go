package webui

import (
        "encoding/base64"
        "os"
        "path/filepath"
        "strings"
        "testing"

        "compass/internal/settings"
)

func TestBackgroundDefaults(t *testing.T) {
        t.Setenv("LOCALAPPDATA", t.TempDir())
        info := (&Bridge{}).BackgroundImage()
        if info.Src != "" || info.Path != "" || info.Scope != "none" {
                t.Fatalf("sin fondo guardado deberia estar vacio: %+v", info)
        }
        if info.Strength != 45 {
                t.Fatalf("intensidad por defecto = %d, queria 45", info.Strength)
        }
}

func TestBackgroundIsCopiedAndSurvivesOriginalDeletion(t *testing.T) {
        t.Setenv("LOCALAPPDATA", t.TempDir())
        dir := t.TempDir()
        png, err := base64.StdEncoding.DecodeString(tinyPNG)
        if err != nil {
                t.Fatal(err)
        }
        original := filepath.Join(dir, "fondo.png")
        if err := os.WriteFile(original, png, 0o644); err != nil {
                t.Fatal(err)
        }

        s := settings.Load()
        s.BackgroundPath = original
        s.BackgroundScope = "window"
        s.BackgroundStrength = 70
        settings.Save(s)

        b := &Bridge{}
        info := b.BackgroundImage()
        if info.Path == original || !insideBackgroundDir(info.Path) {
                t.Fatalf("el fondo deberia copiarse a la carpeta de Compass: %q", info.Path)
        }
        if !strings.HasPrefix(info.Src, "data:image/png;base64,") {
                t.Fatalf("src inesperado: %.40s", info.Src)
        }
        if info.Scope != "window" || info.Strength != 70 {
                t.Fatalf("ajustes perdidos: %+v", info)
        }

        if err := os.Remove(original); err != nil {
                t.Fatal(err)
        }
        if again := b.BackgroundImage(); again.Src == "" || again.Default() {
                t.Fatalf("la copia deberia seguir disponible: %+v", again)
        }
}

func TestResetBackgroundRemovesCopy(t *testing.T) {
        t.Setenv("LOCALAPPDATA", t.TempDir())
        dir := t.TempDir()
        png, _ := base64.StdEncoding.DecodeString(tinyPNG)
        original := filepath.Join(dir, "fondo.png")
        if err := os.WriteFile(original, png, 0o644); err != nil {
                t.Fatal(err)
        }
        s := settings.Load()
        s.BackgroundPath = original
        s.BackgroundScope = "sides"
        settings.Save(s)

        b := &Bridge{}
        info := b.BackgroundImage()
        if info.Src == "" {
                t.Fatal("el fondo deberia haberse copiado")
        }
        reset := b.ResetBackground()
        if reset.Src != "" || reset.Path != "" || reset.Scope != "none" {
                t.Fatalf("reset incompleto: %+v", reset)
        }
        if _, err := os.Stat(info.Path); !os.IsNotExist(err) {
                t.Errorf("reset deberia borrar la copia: %v", err)
        }
        if settings.Load().BackgroundPath != "" {
                t.Error("reset deberia limpiar background_path")
        }
}

func TestNormalizeBackgroundSettings(t *testing.T) {
        if got := settings.NormalizeBackgroundScope(" WINDOW "); got != "window" {
                t.Errorf("scope = %q", got)
        }
        if got := settings.NormalizeBackgroundScope("otro"); got != "none" {
                t.Errorf("scope invalido = %q", got)
        }
        if got := settings.ClampBackgroundStrength(180); got != 100 {
                t.Errorf("strength = %d", got)
        }
        if got := settings.ClampBackgroundBlur(-4); got != 0 {
                t.Errorf("blur = %d", got)
        }
}
