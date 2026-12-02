// Utilidades de color para los acentos personalizados de los módulos. El
// backend ya entrega la variante clara con contraste garantizado; esto solo
// corrige los colores que elige el usuario para una card concreta.

type RGB = { r: number; g: number; b: number }

function parseHex(hex: string): RGB | null {
  const value = hex.replace('#', '')
  if (value.length !== 6 || !/^[0-9a-fA-F]{6}$/.test(value)) return null
  return {
    r: parseInt(value.slice(0, 2), 16),
    g: parseInt(value.slice(2, 4), 16),
    b: parseInt(value.slice(4, 6), 16),
  }
}

function toHex({ r, g, b }: RGB): string {
  const part = (v: number) => Math.round(Math.max(0, Math.min(255, v))).toString(16).padStart(2, '0')
  return `#${part(r)}${part(g)}${part(b)}`
}

function linear(v: number): number {
  const c = v / 255
  return c <= 0.03928 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4)
}

function luminance({ r, g, b }: RGB): number {
  return 0.2126 * linear(r) + 0.7152 * linear(g) + 0.0722 * linear(b)
}

function contrast(a: RGB, b: RGB): number {
  const la = luminance(a)
  const lb = luminance(b)
  const [hi, lo] = la >= lb ? [la, lb] : [lb, la]
  return (hi + 0.05) / (lo + 0.05)
}

function rgbToHsl({ r, g, b }: RGB): { h: number; s: number; l: number } {
  const rf = r / 255
  const gf = g / 255
  const bf = b / 255
  const max = Math.max(rf, gf, bf)
  const min = Math.min(rf, gf, bf)
  const l = (max + min) / 2
  if (max === min) return { h: 0, s: 0, l }
  const d = max - min
  const s = l > 0.5 ? d / (2 - max - min) : d / (max + min)
  let h: number
  if (max === rf) h = (gf - bf) / d + (gf < bf ? 6 : 0)
  else if (max === gf) h = (bf - rf) / d + 2
  else h = (rf - gf) / d + 4
  return { h: h * 60, s, l }
}

function hslToRgb(h: number, s: number, l: number): RGB {
  h = ((h % 360) + 360) % 360
  if (s === 0) {
    const v = l * 255
    return { r: v, g: v, b: v }
  }
  const q = l < 0.5 ? l * (1 + s) : l + s - l * s
  const p = 2 * l - q
  const hue = (t: number) => {
    if (t < 0) t += 1
    if (t > 1) t -= 1
    if (t < 1 / 6) return p + (q - p) * 6 * t
    if (t < 1 / 2) return q
    if (t < 2 / 3) return p + (q - p) * (2 / 3 - t) * 6
    return p
  }
  const hk = h / 360
  return {
    r: hue(hk + 1 / 3) * 255,
    g: hue(hk) * 255,
    b: hue(hk - 1 / 3) * 255,
  }
}

// ensureContrast conserva hue y saturación y mueve la luminosidad hasta que el
// color alcance el contraste mínimo contra el fondo. Si el color ya cumple, se
// devuelve tal cual.
export function ensureContrast(fg: string, bg: string, min: number): string {
  const fgRgb = parseHex(fg)
  const bgRgb = parseHex(bg)
  if (!fgRgb || !bgRgb) return fg
  if (contrast(fgRgb, bgRgb) >= min) return fg

  const { h, s, l } = rgbToHsl(fgRgb)
  const lightBg = luminance(bgRgb) > 0.5
  let lo = lightBg ? 0 : l
  let hi = lightBg ? l : 1
  let best = fgRgb
  for (let i = 0; i < 24; i++) {
    const mid = (lo + hi) / 2
    const candidate = hslToRgb(h, s, mid)
    if (contrast(candidate, bgRgb) >= min) {
      best = candidate
      if (lightBg) lo = mid
      else hi = mid
    } else if (lightBg) {
      hi = mid
    } else {
      lo = mid
    }
  }
  if (contrast(best, bgRgb) < min) return lightBg ? '#000000' : '#ffffff'
  return toHex(best)
}
