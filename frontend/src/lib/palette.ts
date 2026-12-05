// Un comando de la paleta (Ctrl+Shift+P). `run` se ejecuta después de cerrar
// el diálogo para que la acción no compita con el desmontaje del componente.
export interface PaletteCommand {
  id: string
  title: string
  subtitle?: string
  group: string
  icon?: string
  hint?: string
  run: () => void
}
