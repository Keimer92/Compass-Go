# Plan de mejoras de Compass Go

Documento vivo con las mejoras acordadas, ordenadas por impacto y esfuerzo.
Cada punto indica objetivo, alcance, archivos clave y criterio de aceptación.
Las casillas se marcan al completar el trabajo.

## Fase 1 — Navegación y control

### 1.1 Paleta de comandos (Ctrl+Shift+P)
- **Objetivo**: saltar a cualquier proyecto, card, pestaña, panel o acción desde
  un solo buscador, sin usar el ratón.
- **Alcance**: componente `CommandPalette.svelte`; comandos construidos en
  `App.svelte` (proyectos, cards del menú, pestañas visibles, paneles del
  explorador, modales y modos de tema); búsqueda difusa por subsecuencia;
  navegación con flechas, Enter y Esc.
- **Atajo**: `Ctrl+Shift+P` en cualquier parte; `Ctrl+K` salvo con el foco dentro
  de la terminal (para no robar el `Ctrl+K` del shell).
- **Criterio**: escribir «git» y abrir la card o el panel Git en menos de dos
  teclas; nunca se dispara desde la terminal con `Ctrl+K`.
- **Estado**: hecho.

### 1.2 Renombrar pestañas
- **Objetivo**: poner un nombre propio a cada terminal (p. ej. «build»,
  «logs», «claude»).
- **Alcance**: doble clic en la etiqueta abre un input en línea; Enter/blur
  confirma, Esc cancela; el nombre vive en la pestaña de la sesión.
- **Criterio**: renombrar y cambiar de pestaña conserva el nombre; cerrar y
  reabrir la terminal vuelve al nombre de la tarea.
- **Estado**: hecho.

### 1.3 Buscar en la terminal
- **Objetivo**: encontrar texto en la salida sin desplazarse a mano.
- **Alcance**: `@xterm/addon-search`; barra flotante dentro de `.term-stage`
  (`Ctrl+F`), resaltado de coincidencias, Enter/Shift+Enter para siguiente y
  anterior, Esc para cerrar.
- **Criterio**: buscar en un build largo resalta y navega sin romper el scroll.
- **Estado**: hecho.

### 1.4 Recordar orden de pestañas
- **Objetivo**: al reabrir Compass, las pestañas restauradas mantienen el orden
  en que se dejaron.
- **Alcance**: persistir el orden por proyecto usando el id de sesión del
  backend; aplicarlo en `restoreTerminals`.
- **Criterio**: mover pestañas, reiniciar y comprobar que el orden se conserva.
- **Estado**: hecho.

## Fase 2 — Flujo diario

### 2.1 Aviso con la app en segundo plano
- **Objetivo**: enterarse del fin de un build o commit sin mirar la ventana.
- **Alcance**: si la ventana no tiene el foco, `NotifyAttention` hace parpadear
  el icono en la barra de tareas (Wails `Flash`) hasta que se activa; se dispara
  al terminar una tarea o un commit, junto al sonido existente.
- **Criterio**: con Compass minimizado, terminar un build hace parpadear el
  icono y cesa al volver a la ventana.
- **Estado**: hecho.

### 2.2 Split de terminal
- **Objetivo**: dos terminales lado a lado en el mismo panel.
- **Alcance**: modelo de paneles dentro de `.terminal-panel`; divisoria
  arrastrable; reutilizar los hosts xterm existentes.
- **Criterio**: ver un build y sus logs a la vez sin abrir otra ventana.
- **Estado**: pendiente.

### 2.3 Historial de tareas
- **Objetivo**: consultar las últimas ejecuciones (hora, duración, resultado) y
  repetir la última con un clic.
- **Alcance**: registro en memoria + persistencia ligera; nueva sección en el
  panel derecho o modal.
- **Criterio**: relanzar el último build desde el historial.
- **Estado**: pendiente.

## Fase 3 — Git

### 3.1 Diff visual con stage por hunks
- **Objetivo**: revisar y preparar cambios sin salir de Compass.
- **Alcance**: vista de diff unificada en `Git.svelte`/`History.svelte`; stage y
  unstage por archivo y por bloque; respetar el generador de commit con IA.
- **Criterio**: preparar solo un hunk y commitearlo.
- **Estado**: pendiente.

## Fase 4 — Android

### 4.1 Logcat en el panel
- **Objetivo**: ver el log del dispositivo junto a capturas y Wi-Fi.
- **Alcance**: streaming de `adb logcat` filtrable por nivel y etiqueta.
- **Criterio**: abrir Logcat con un dispositivo conectado y ver líneas en vivo.
- **Estado**: pendiente.

## Fase 5 — IA y mantenimiento

### 5.1 Descripción de PR y changelog con IA
- **Objetivo**: reutilizar OpenRouter para redactar la descripción de un PR y el
  changelog de la versión.
- **Alcance**: reutilizar `internal/openrouter` y el validador existente.
- **Estado**: pendiente.

### 5.2 Estado de cuotas de las CLIs
- **Objetivo**: mostrar cuota o estado de cuenta de CodeBuddy y compañía en la
  card de Vibe Coding.
- **Alcance**: leer el estado que exponga `workbuddy-switch` sin bloquear la UI.
- **Estado**: pendiente.

### 5.3 Chequeo de actualizaciones
- **Objetivo**: avisar de versiones nuevas de Compass y de las CLIs instaladas.
- **Estado**: pendiente.

## Notas
- Prioridad acordada: paleta de comandos y diff con stage son las de mayor
  retorno; el resto se aborda en el orden de las fases.
- No se añaden más opciones de tema ni animaciones decorativas por ahora: el
  pulido visual ya es alto y el esfuerzo rinde más en navegación y Git.
