// Package theme contiene la paleta unica de Compass y sus roles semanticos.
//
// La UI no usa literales de color: cada control lee un rol de esta tabla, asi
// que cambiar la identidad visual se hace en un solo sitio. El modo claro se
// deriva de esta misma paleta en light.go.
package theme

// Color es un color RGB de 24 bits (0xRRGGBB). -1 representa "sin color".
type Color int32

// Hex devuelve el valor 0xRRGGBB, o -1 si el color no esta definido.
func (c Color) Hex() int32 { return int32(c) }

// RGB separa el color en sus tres componentes.
func (c Color) RGB() (int32, int32, int32) {
	v := int32(c)
	return (v >> 16) & 0xff, (v >> 8) & 0xff, v & 0xff
}

// CardKeys son las claves de los acentos por card, en el orden del arreglo
// Theme.CardHexes. Una clave por MenuItem. El orden es load-bearing: coincide
// posicion a posicion con los 18 hex de la paleta.
var CardKeys = [18]string{
	// DEV
	"run", "android", "reload", "build", "apk", "apk32", "aab", "install", "profile", "test",
	// MNT
	"clean", "debug", "sign", "version",
	// CFG
	"git", "whatsapp", "terminal", "environment",
}

// Theme es el conjunto de colores de la UI.
type Theme struct {
	Name string

	Text       Color
	Muted      Color
	Border     Color
	Brand      Color
	Dev        Color
	Mnt        Color
	Cfg        Color
	HoverBg    Color
	Background Color
	// Panel y Sidebar son las superficies elevadas. Se declaran en la paleta
	// (no se derivan con Mix) para que el diseno mande sobre la mezcla.
	Panel   Color
	Sidebar Color
	Success Color
	Info    Color
	Accent  Color
	// Violet y Teal son acentos secundarios para titulos de seccion, iconos
	// del sidebar y detalles: mantienen el naranja como color principal sin
	// que toda la interfaz caiga en un unico tono.
	Violet Color
	Teal   Color
	// AccentSolid es el relleno vivo del acento y OnAccent el texto que va
	// encima. No se derivan en claro: el boton primario sigue siendo naranja
	// con texto oscuro en ambos modos.
	AccentSolid Color
	OnAccent    Color
	Warning     Color
	Danger      Color

	// CardHexes es el acento propio de cada card (0xRRGGBB), en el orden de
	// CardKeys.
	CardHexes [18]int32
}

// hex convierte un literal 0xRRGGBB en color.
func hex(v int32) Color { return Color(v) }

// Palette es la unica paleta de Compass: fondo azul marino, superficies
// planas y naranja solido como acento principal, con verde, azul, rosa,
// violeta y turquesa para diferenciar las cards y los titulos de seccion.
var Palette = &Theme{
	Name:        "Compass",
	Background:  hex(0x171b29),
	Sidebar:     hex(0x141824),
	Panel:       hex(0x212636),
	Border:      hex(0x2e3448),
	Text:        hex(0xe8ecf6),
	Muted:       hex(0x8b93a8),
	Accent:      hex(0xf2842c),
	AccentSolid: hex(0xf2842c),
	OnAccent:    hex(0x171b29),
	Brand:       hex(0x35b6f3),
	Violet:      hex(0xa78bfa),
	Teal:        hex(0x2dd4bf),
	Success:     hex(0x8fc93f),
	Info:        hex(0x35b6f3),
	Warning:     hex(0xf2b544),
	Danger:      hex(0xf0568a),
	Dev:         hex(0xf2842c),
	Mnt:         hex(0x8fc93f),
	Cfg:         hex(0x35b6f3),
	HoverBg:     hex(0x1d2231),
	CardHexes: [18]int32{
		// DEV
		0xf2842c, 0x8fc93f, 0x35b6f3, 0xf0568a, 0xf2b544,
		0xa78bfa, 0x2dd4bf, 0xf2842c, 0x35b6f3, 0xf0568a,
		// MNT
		0x35b6f3, 0xa78bfa, 0x8fc93f, 0xf2b544,
		// CFG
		0xf0568a, 0x8fc93f, 0x2dd4bf, 0xf2842c,
	},
}

// Default devuelve la paleta activa.
func Default() *Theme { return Palette }

// WithAccent devuelve una copia del tema con el acento principal cambiado.
// AccentSolid conserva el color elegido (es el relleno de los botones), Accent
// se aclara u oscurece hasta leerse sobre el fondo y OnAccent se elige por
// contraste para que el texto del boton siempre sea legible.
func WithAccent(t *Theme, accent Color) *Theme {
        if t == nil {
                return nil
        }
        out := *t
        out.AccentSolid = accent
        out.Accent = ensureContrast(accent, t.Background, 4.5)
        out.OnAccent = readableOn(accent)
        return &out
}

// readableOn devuelve el texto con mas contraste sobre el color indicado.
func readableOn(c Color) Color {
        white := hex(0xffffff)
        dark := hex(0x171b29)
        if contrastRatio(c, white) >= contrastRatio(c, dark) {
                return white
        }
        return dark
}
