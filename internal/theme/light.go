package theme

import "math"

// DefaultDanger es el rojo de reserva: solo se usa si una paleta no define
// Danger (queda en cero). La variante clara lo oscurece hasta que sea legible
// sobre el fondo claro.
const DefaultDanger Color = 0xf38ba8

// Light devuelve la variante clara de un tema oscuro sin mutar el original.
//
// Conserva el hue de acentos y semanticos (solo ajusta la luminosidad) y
// deriva las superficies a partir del hue del fondo original, de modo que cada
// paleta mantiene su identidad. Los umbrales de contraste son los de WCAG:
// texto 7:1, secundario y acentos 4.5:1, graficos 3.2:1.
func Light(t *Theme) *Theme {
	if t == nil {
		return nil
	}
	bgH, bgS, _ := rgbToHSL(t.Background)
	tint := clamp(bgS*0.30, 0, 0.10)

	bg := hslToRGB(bgH, tint, 0.972)
	// En claro el panel es casi blanco y la barra lateral un gris algo mas
	// oscuro que el fondo, para que las cards sigan separandose.
	panel := hslToRGB(bgH, tint, 0.995)
	sidebar := hslToRGB(bgH, tint, 0.945)
	border := hslToRGB(bgH, clamp(bgS*0.30, 0, 0.14), 0.860)
	hover := hslToRGB(bgH, tint, 0.930)

	danger := t.Danger
	if danger == 0 {
		danger = DefaultDanger
	}

	out := &Theme{
		Name:        t.Name,
		Background:  bg,
		Panel:       panel,
		Sidebar:     sidebar,
		Border:      border,
		HoverBg:     hover,
		Text:        ensureContrast(hslToRGB(bgH, 0.16, 0.20), bg, 7.0),
		Muted:       ensureContrast(hslToRGB(bgH, 0.10, 0.46), bg, 4.5),
		Brand:       ensureContrast(t.Brand, bg, 4.5),
		Accent:      ensureContrast(t.Accent, bg, 4.5),
		AccentSolid: t.AccentSolid,
		OnAccent:    t.OnAccent,
		Violet:      ensureContrast(t.Violet, bg, 4.5),
		Teal:        ensureContrast(t.Teal, bg, 4.5),
		Dev:         ensureContrast(t.Dev, bg, 4.5),
		Mnt:         ensureContrast(t.Mnt, bg, 4.5),
		Cfg:         ensureContrast(t.Cfg, bg, 4.5),
		Success:     ensureContrast(t.Success, bg, 4.5),
		Info:        ensureContrast(t.Info, bg, 4.5),
		Warning:     ensureContrast(t.Warning, bg, 4.5),
		Danger:      ensureContrast(danger, bg, 4.5),
	}

	// Los acentos de card son graficos (iconos): 3.2:1 basta. Se copian para
	// no compartir memoria con el tema de origen.
	for i, hexValue := range t.CardHexes {
		out.CardHexes[i] = int32(ensureContrast(Color(hexValue), bg, 3.2))
	}
	return out
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// rgbToHSL convierte un color a hue [0,360), saturacion y luminosidad [0,1].
func rgbToHSL(c Color) (h, s, l float64) {
	r, g, b := c.RGB()
	rf, gf, bf := float64(r)/255, float64(g)/255, float64(b)/255
	max := math.Max(rf, math.Max(gf, bf))
	min := math.Min(rf, math.Min(gf, bf))
	l = (max + min) / 2
	if max == min {
		return 0, 0, l
	}
	d := max - min
	if l > 0.5 {
		s = d / (2 - max - min)
	} else {
		s = d / (max + min)
	}
	switch max {
	case rf:
		h = (gf - bf) / d
		if gf < bf {
			h += 6
		}
	case gf:
		h = (bf-rf)/d + 2
	default:
		h = (rf-gf)/d + 4
	}
	h *= 60
	return h, s, l
}

// hslToRGB convierte HSL a un color RGB de 24 bits.
func hslToRGB(h, s, l float64) Color {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	l = clamp(l, 0, 1)
	s = clamp(s, 0, 1)
	if s == 0 {
		v := uint8(math.Round(l * 255))
		return Color(uint32(v)<<16 | uint32(v)<<8 | uint32(v))
	}
	q := l * (1 + s)
	if l >= 0.5 {
		q = l + s - l*s
	}
	p := 2*l - q
	hue := func(t float64) float64 {
		if t < 0 {
			t++
		}
		if t > 1 {
			t--
		}
		switch {
		case t < 1.0/6:
			return p + (q-p)*6*t
		case t < 0.5:
			return q
		case t < 2.0/3:
			return p + (q-p)*(2.0/3-t)*6
		default:
			return p
		}
	}
	hk := h / 360
	r := uint8(math.Round(hue(hk+1.0/3) * 255))
	g := uint8(math.Round(hue(hk) * 255))
	b := uint8(math.Round(hue(hk-1.0/3) * 255))
	return Color(uint32(r)<<16 | uint32(g)<<8 | uint32(b))
}

func linearChannel(v int32) float64 {
	c := float64(v) / 255
	if c <= 0.03928 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// relativeLuminance calcula la luminancia relativa WCAG 2.x de un color.
func relativeLuminance(c Color) float64 {
	r, g, b := c.RGB()
	return 0.2126*linearChannel(r) + 0.7152*linearChannel(g) + 0.0722*linearChannel(b)
}

// contrastRatio devuelve el contraste WCAG entre dos colores.
func contrastRatio(a, b Color) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// ensureContrast conserva hue y saturacion y mueve solo la luminosidad hasta
// alcanzar el contraste minimo contra bg. Si no es posible, cae a negro o
// blanco, que siempre maximizan el contraste.
func ensureContrast(fg, bg Color, min float64) Color {
	if contrastRatio(fg, bg) >= min {
		return fg
	}
	h, s, l := rgbToHSL(fg)
	lightBg := relativeLuminance(bg) > 0.5

	lo, hi := 0.0, l
	if !lightBg {
		lo, hi = l, 1.0
	}
	best := fg
	for i := 0; i < 24; i++ {
		mid := (lo + hi) / 2
		candidate := hslToRGB(h, s, mid)
		if contrastRatio(candidate, bg) >= min {
			best = candidate
			if lightBg {
				lo = mid
			} else {
				hi = mid
			}
		} else if lightBg {
			hi = mid
		} else {
			lo = mid
		}
	}
	if contrastRatio(best, bg) < min {
		if lightBg {
			return hex(0x000000)
		}
		return hex(0xffffff)
	}
	return best
}
