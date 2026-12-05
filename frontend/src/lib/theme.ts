import type { ITheme } from '@xterm/xterm'
import type { ThemeColors } from './bridge'

// hexToRgba convierte #rrggbb en rgba(). xterm no entiende color-mix, así que
// la selección y el cursor necesitan valores concretos.
export function hexToRgba(hex: string, alpha: number): string {
  const value = hex.replace('#', '')
  if (value.length !== 6) return `rgba(0, 0, 0, ${alpha})`
  const r = parseInt(value.slice(0, 2), 16)
  const g = parseInt(value.slice(2, 4), 16)
  const b = parseInt(value.slice(4, 6), 16)
  return `rgba(${r}, ${g}, ${b}, ${alpha})`
}

// terminalTheme arma la paleta ANSI completa a partir de los roles del tema.
// Solo se actualizaba background/foreground, así que la salida de las CLIs
// seguía usando los colores por defecto de xterm y no casaba con la UI.
export function terminalTheme(t: ThemeColors, mode: 'light' | 'dark'): ITheme {
  return {
    // Transparente para que se vea la superficie del panel (y, si hay fondo
    // de ventana, la imagen) en vez de un rectangulo opaco encima.
    background: 'rgba(0, 0, 0, 0)',
    foreground: t.text,
    cursor: t.accent,
    cursorAccent: t.panel,
    selectionBackground: hexToRgba(t.accent, mode === 'light' ? 0.22 : 0.3),
    selectionForeground: t.text,
    black: t.bg,
    red: t.danger,
    green: t.success,
    yellow: t.warning,
    blue: t.brand,
    magenta: t.accent,
    cyan: t.info,
    white: t.text,
    brightBlack: t.muted,
    brightRed: t.danger,
    brightGreen: t.success,
    brightYellow: t.warning,
    brightBlue: t.brand,
    brightMagenta: t.accent,
    brightCyan: t.info,
    brightWhite: t.text,
  }
}
