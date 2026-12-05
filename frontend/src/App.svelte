<script lang="ts">
  import { onMount, tick } from 'svelte'
  import { flip } from 'svelte/animate'
  import { cubicOut } from 'svelte/easing'
  import { Terminal } from '@xterm/xterm'
  import { FitAddon } from '@xterm/addon-fit'
  import { SearchAddon } from '@xterm/addon-search'
  import {
    getWorkspace, selectProject, removeProject, getMenu, runTask,
    onPtyData, onPtyExit, openTerminal, writeTerminal, resizeTerminal, taskScript,
    closeTerminal, focusWindow, getDebug, getTheme, setThemeMode, setWindowBackground, themePreview, notifyAttention,
    getSettings, setSettings, backgroundImage,
    subcards, onWorkspaceChanged, pickProject as pickProjectDialog, listTerminals,
    listCleanupCandidates, purgeCleanupCandidates, getSoundCatalog, previewSound,
    getVibeTools, setReleasePortable, projectRepos, projectKits, onAutoCommit, onGitChanged,
    autoCommitStatusFor, setAutoCommitFor, openExternal,
    contextDocInstall, takeAndroidScreenshot, androidDevices,
    androidWifiConnect, androidWifiDiscover, ensureGitignore,
  } from './lib/bridge'
  import { notifyRepoChanged } from './lib/repoChanged'
  import { svg } from './lib/icons'
  import Card from './components/Card.svelte'
  import Explorer from './components/Explorer.svelte'
  import Git from './components/Git.svelte'
  import History from './components/History.svelte'
  import GitSettings from './components/GitSettings.svelte'
  import KitD1Panel from './components/KitD1Panel.svelte'
  import InterfacePanel from './components/InterfacePanel.svelte'
  import CommandPalette from './components/CommandPalette.svelte'
  import type { PaletteCommand } from './lib/palette'
  import AndroidPanel from './components/AndroidPanel.svelte'
  import Version from './components/Version.svelte'
  import ToastHost from './components/ToastHost.svelte'
  import EyeImage from './components/EyeImage.svelte'
  import { terminalTheme } from './lib/theme'
  import { ensureContrast } from './lib/color'
  import { loadGitInfo } from './lib/gitCache'
  import { warmExplorer, warmLog } from './lib/panelCache'
  import { pushToast } from './lib/toast.svelte'
  import { initTaskProgress } from './lib/gitTaskStore.svelte'
  import type { ProjectInfo, ProjectRepo, ProjectKitInfo, MenuItemInfo, WorkspaceInfo, ThemeInfo, ThemeColors, ThemeMode, Settings, AutoCommitState, Subcard, TerminalInfo, CleanupTarget, CleanupPurgeResult, SoundCatalog, SoundEventInfo, VibeToolInfo, AndroidDevice, BackgroundInfo } from './lib/bridge'

  interface Tab {
    key: number
    label: string
    ptyId: string | null
    exited: boolean
    project: string
    // autoClose: la pestana pertenece a una CLI interactiva (CodeBuddy,
    // Claude Code, opencode...). Al morir el proceso se cierra sola, igual que
    // una terminal de Windows al salir su comando. Las tareas (builds, tests)
    // no lo llevan: su salida se queda para leerla.
    autoClose?: boolean
  }

  let workspace = $state<WorkspaceInfo>({ projects: [], active: 0 })
  // Insignias de repo y estado de auto-commit por proyecto: las cards viven
  // acá, así que el estado no se pierde al cambiar de pestaña lateral.
  let repoBadges = $state<Record<string, ProjectRepo>>({})
  let kitBadges = $state<Record<string, ProjectKitInfo>>({})
  let autoStates = $state<Record<string, AutoCommitState>>({})
  const changeToastAt = new Map<string, number>()
  let autoPoll: ReturnType<typeof setInterval> | undefined

  // Rutas de Windows: comparar sin distinguir mayusculas ni el tipo de barra.
  function samePath(a: string, b: string) {
    if (!a || !b) return false
    return a.replace(/\\/g, '/').toLowerCase() === b.replace(/\\/g, '/').toLowerCase()
  }

  async function loadRepoBadges() {
    try {
      const list = await projectRepos()
      for (const r of list) repoBadges[r.path] = r
    } catch {
      // Sin workspace no hay insignias; no interrumpe el arranque.
    }
  }

  // Insignias de core kits (WhatsApp / Kit D1) por proyecto. La deteccion vive
  // en Go; aqui solo se cachea el resultado para no repetirla en cada repintado.
  async function loadKitBadges() {
    try {
      const list = await projectKits()
      for (const k of list) kitBadges[k.path] = k
    } catch {
      // Sin workspace no hay insignias; no interrumpe el arranque.
    }
  }

  async function loadAutoStates() {
    await Promise.all(workspace.projects.map(async (p) => {
      try { autoStates[p.path] = await autoCommitStatusFor(p.path) } catch { /* proyecto cerrado */ }
    }))
  }

  async function toggleAutoFor(dir: string) {
    const current = autoStates[dir]
    if (!current || current.busy) return
    current.busy = true
    try {
      await setAutoCommitFor(dir, !current.enabled)
      await loadAutoStates()
    } catch (e) {
      pushToast({
        kind: 'error',
        title: 'No se pudo cambiar el auto-commit',
        detail: e instanceof Error ? e.message : String(e)
      })
      await loadAutoStates()
    }
  }

  let menu = $state<MenuItemInfo[]>([])
  // Numero de la ultima peticion de menu: si dos cambios de proyecto se
  // solapan, solo la respuesta mas reciente puede pintar las cards.
  let menuSeq = 0
  let tabs = $state<Tab[]>([])
  let activeKey = $state<number | null>(null)
  // Renombrado en línea de una pestaña: clave en edición y borrador.
  let renamingKey = $state<number | null>(null)
  let renameDraft = $state('')
  // Buscador dentro de la terminal (Ctrl+F).
  let searchOpen = $state(false)
  let searchQuery = $state('')
  let searchInfo = $state<{ index: number; count: number }>({ index: -1, count: 0 })
  let searchInputEl: HTMLInputElement | null = null
  // Estado del ojo del panel derecho: reposo, trabajando (hay una tarea
  // corriendo) y destellos de exito/error al terminar un proceso. El destello
  // manda sobre el resto; el movimiento elegido a clic se conserva.
  let moodFlash = $state<'success' | 'error' | null>(null)
  let moodTimer: ReturnType<typeof setTimeout> | undefined
  let running = $derived(tabs.some((t) => !t.exited && !!t.ptyId))
  let mood = $derived<'idle' | 'working' | 'success' | 'error'>(
    moodFlash ?? (running ? 'working' : 'idle')
  )
  function flashMood(next: 'success' | 'error') {
    moodFlash = next
    clearTimeout(moodTimer)
    moodTimer = setTimeout(() => (moodFlash = null), 2600)
  }
  let rightTab = $state<'explorer' | 'git' | 'log'>('explorer')
  let optionsOpen = $state(false)
  let gitSettingsOpen = $state(false)
  let kitD1Open = $state(false)
  let ifaceOpen = $state(false)
  let androidOpen = $state(false)
  // Banner de teléfonos por Wi-Fi: se consulta al arrancar y se refresca en
  // segundo plano para reflejar conectados/desconectados sin abrir el modal.
  let wifiDevices = $state<AndroidDevice[]>([])
  let wifiPoll: ReturnType<typeof setInterval> | undefined
  async function pollWifiDevices() {
    try {
      const list = await androidDevices()
      wifiDevices = list.filter((d) => d.transport === 'wifi' && d.state === 'device')
    } catch {
      wifiDevices = []
    }
  }
  // Reconexión silenciosa: el emparejamiento ya está guardado en el teléfono,
  // así que basta con volver a usar el puerto de conexión que anuncia mDNS.
  let wifiReconnectAt = 0
  let wifiReconnecting = false
  async function autoReconnectWifi() {
    if (wifiReconnecting || Date.now() - wifiReconnectAt < 20_000) return
    wifiReconnecting = true
    wifiReconnectAt = Date.now()
    try {
      const list = await androidDevices()
      if (list.some((d) => d.transport === 'wifi' && d.state === 'device')) return
      const services = await androidWifiDiscover()
      const target = services.find((s) => s.type === 'connect')?.address
      if (!target) return
      await androidWifiConnect(target)
      await pollWifiDevices()
    } catch {
      // Intento en segundo plano: el panel permite conectar a mano.
    } finally {
      wifiReconnecting = false
    }
  }
  // La card "Version" abre un modal GUI (lista de archivos + versión nueva) en
  // vez de una pestaña ConPTY con un prompt de texto.
  let versionOpen = $state(false)
  // Paleta de comandos (Ctrl+Shift+P): buscador único de proyectos, cards,
  // pestañas, paneles y acciones.
  let paletteOpen = $state(false)
  let lastError = $state('')
  let theme = $state<ThemeInfo | null>(null)
  let background = $state<BackgroundInfo | null>(null)
  let themeMode = $state<ThemeMode>('system')
  let prefersDark = $state(true)
  let schemeQuery: MediaQueryList | null = null
  let effectiveMode = $derived<'light' | 'dark'>(
    themeMode === 'system' ? (prefersDark ? 'dark' : 'light') : themeMode
  )
  let variant = $derived<ThemeColors | null>(
    theme ? (effectiveMode === 'light' ? theme.light : theme.dark) : null
  )
  let settings = $state<Settings>({
    open_output_dir: true,
    close_tab_on_build_end: false,
    openrouter_endpoint: 'https://openrouter.ai/api/v1',
    openrouter_model: '',
    openrouter_api_key: '',
    android_require_device: true,
    android_screenshot_scale: 100,
    auto_commit_idle_min: 2,
    sound_presets: {},
    terminal_panel_pct: 60,
    vibe_disabled: [],
    accent_color: '',
    background_path: '',
    background_scope: 'none',
    background_strength: 45,
    background_blur: 0,
    theme_mode: 'system',
    card_hidden: [],
    card_order: [],
    card_size: 'cozy',
    card_accents: {},
    sidebar_width: 252,
    right_width: 300,
  })
  // Reparto cards/terminal en % del area central. Se cambia arrastrando el
  // separador y se guarda en settings; al no depender del numero de cards, el
  // terminal conserva su alto al cambiar de proyecto (sin SIGWINCH).
  let termPct = $state(60)
  let splitDrag = $state(false)
  // Catalogo de eventos/presets de sonido para la seccion "Sonidos" de Opciones.
  let soundCatalog = $state<SoundCatalog | null>(null)
  // CLIs de Vibe Coding con su interruptor para la seccion "Vibe Coding" de
  // Opciones. La card solo muestra las que quedan habilitadas.
  let vibeTools = $state<VibeToolInfo[]>([])
  // CLIs que se muestran en la barra lateral: habilitadas en Opciones e
  // instaladas (una card que solo mostrara un aviso no aporta nada).
  let vibeSide = $derived(vibeTools.filter((t) => t.found && t.enabled))
  let subMenu = $state<{ title: string; items: Subcard[]; portable?: boolean } | null>(null)
  // Toggle "Incluir portable" del modal Win Release. Arranca apagado cada vez
  // que se abre el modal: por defecto el release deja solo el instalador.
  let releasePortable = $state(false)
  // Con el toggle apagado, la card "Portable (un exe)" de Flutter no se
  // ofrece: ahi el portable es una eleccion explicita, no un extra.
  let subItems = $derived(
    subMenu && subMenu.portable && !releasePortable
      ? subMenu.items.filter((s) => s.task !== 'flutter-portable')
      : subMenu?.items ?? []
  )

  // Modal "Elegir que borrar" de la card Clean. cleanupSelected usa el path
  // absoluto devuelto por Go como clave; Go vuelve a validarlo antes de borrar.
  let cleanupOpen = $state(false)
  let cleanupItems = $state<CleanupTarget[]>([])
  let cleanupSelected = $state<Record<string, boolean>>({})
  let cleanupBusy = $state(false)
  let cleanupResult = $state<CleanupPurgeResult | null>(null)

  let seq = 0
  // Etiqueta por carga de pagina: las sesiones restauradas conservan su id
  // antiguo, y las nuevas se crean con este prefijo para no colisionar con
  // ellas aunque `seq` se reinicie.
  const sessionTag = Math.random().toString(36).slice(2, 8)
  const terms = new Map<number, { term: Terminal; fit: FitAddon; search: SearchAddon }>()
  const mounted = new Set<number>()
  // Ultimo tamano enviado a cada ConPTY. Al cambiar de proyecto se evita
  // reenviar el mismo resize: un SIGWINCH innecesario hace que las TUI
  // (Codebuddy, vim...) redibujen y pierdan el scroll o corten el contenido.
  const lastPtySize = new Map<number, string>()
  // Ultima posicion de lectura de cada pestana, medida en lineas desde el
  // final (no como linea absoluta): mientras la pestana esta oculta su PTY
  // sigue escribiendo y `baseY` crece, asi que una linea absoluta apuntaria a
  // otro contenido y la consola "saltaria" al volver al proyecto.
  const scrollMemo = new Map<number, { fromBottom: number; bottom: boolean }>()
  // Ultima pestana activa de cada proyecto. Al volver a un proyecto se
  // reabre esa (y no siempre la primera), que es lo que el usuario dejo
  // seleccionado antes de cambiar.
  const lastTabByProject = new Map<string, number>()
  // Mientras se activa una pestana se ignoran los `onScroll`: son producto del
  // re-sync de xterm, no del usuario.
  let activating = false
  // Contenedor del terminal: un ResizeObserver reajusta xterm cuando el panel
  // cambia de alto/ancho (al cambiar de proyecto cambian las cards y el alto
  // disponible, y la ultima fila -el input del chat- quedaba cortada abajo).
  let termStageEl: HTMLElement | null = null
  let fitRaf = 0
  // El viewport de cada xterm cambia de ancho util cuando aparece o desaparece
  // su barra de scroll, sin que cambie el tamano del stage. Observarlo evita
  // que la ultima columna quede tapada al crecer el scrollback.
  const vpRo = new ResizeObserver(() => scheduleFit())

  const activeTab = () => tabs.find((t) => t.key === activeKey) ?? null

  // Solo se muestran las pestanas del proyecto activo; las de los demas
  // siguen vivas en `tabs` (y sus xterm montados) pero ocultas.
  let projectPath = $derived(workspace.projects[workspace.active]?.path ?? '')
  let visibleTabs = $derived(tabs.filter((t) => t.project === projectPath))

  // Precalienta el estado de git del proyecto activo: cuando el usuario abre
  // la pestaña Git ya hay datos cacheados y no ve el estado de "cargando".
  $effect(() => {
    const p = projectPath
    if (!p) return
    loadGitInfo(p).catch(() => {})
    warmExplorer(p).catch(() => {})
    warmLog(p).catch(() => {})
  })
  // Cards de Config (Terminal, Entorno) que antes vivian en la pestaña CFG y
  // ahora se lanzan desde la sección "Herramientas" del modal de Opciones.
  // Git ya no es una card: todo vive en la pestaña Git del panel derecho.
  let cfgTools = $derived(menu.filter((m) => m.section === 'CFG'))

  // applyTheme solo pinta (CSS vars + terminales); no toca el tema guardado.
  // Asi se puede llamar en hover para previsualizar sin persistir nada.
  function applyTheme(t: ThemeColors, mode: 'light' | 'dark') {
    const root = document.documentElement
    root.dataset.mode = mode
    root.style.colorScheme = mode
    const css = root.style
    css.setProperty('--bg', t.bg)
    css.setProperty('--panel', t.panel)
    css.setProperty('--sidebar', t.sidebar)
    css.setProperty('--text', t.text)
    css.setProperty('--muted', t.muted)
    css.setProperty('--border', t.border)
    css.setProperty('--brand', t.brand)
    css.setProperty('--accent', t.accent)
    css.setProperty('--accent-solid', t.accent_solid)
    css.setProperty('--on-accent', t.on_accent)
    css.setProperty('--green', t.success)
    css.setProperty('--yellow', t.warning)
    css.setProperty('--red', t.danger)
    css.setProperty('--success', t.success)
    css.setProperty('--info', t.info)
    css.setProperty('--warning', t.warning)
    css.setProperty('--danger', t.danger)
    css.setProperty('--violet', t.violet)
    css.setProperty('--teal', t.teal)
    css.setProperty('--dev', t.dev)
    css.setProperty('--mnt', t.mnt)
    css.setProperty('--cfg', t.cfg)
    css.setProperty('--hover-bg', t.hover_bg)
    for (const entry of terms.values()) {
      entry.term.options.theme = terminalTheme(t, mode)
    }
    applyBackground(t)
  }

  function hexToRgba(hex: string, alpha: number): string {
    const v = hex.replace('#', '')
    if (v.length !== 6) return hex
    const r = parseInt(v.slice(0, 2), 16)
    const g = parseInt(v.slice(2, 4), 16)
    const b = parseInt(v.slice(4, 6), 16)
    return `rgba(${r}, ${g}, ${b}, ${Math.max(0, Math.min(1, alpha)).toFixed(3)})`
  }

  // El fondo vive en una capa fija detrás de todo. La intensidad decide cuanto
  // se ve la imagen y cuanto dejan pasar las superficies; el alcance elige que
  // columnas se vuelven translucidas (el resto se queda opaco por CSS).
  function applyBackground(t: ThemeColors) {
    const root = document.documentElement
    const css = root.style
    css.setProperty('--bg-solid', t.bg)
    css.setProperty('--panel-solid', t.panel)
    css.setProperty('--sidebar-solid', t.sidebar)

    const scope = settings.background_scope
    const src = background?.src ?? ''
    const active = src !== '' && scope !== 'none'
    root.dataset.bgScope = active ? scope : 'none'
    if (!active) {
      css.setProperty('--app-bg-image', 'none')
      css.setProperty('--app-bg-opacity', '0')
      css.setProperty('--app-bg-blur', '0px')
      return
    }
    const s = Math.min(1, Math.max(0, settings.background_strength / 100))
    css.setProperty('--app-bg-image', `url("${src}")`)
    css.setProperty('--app-bg-opacity', s.toFixed(2))
    css.setProperty('--app-bg-blur', `${settings.background_blur}px`)
    css.setProperty('--bg', hexToRgba(t.bg, 1 - 0.55 * s))
    css.setProperty('--panel', hexToRgba(t.panel, 1 - 0.35 * s))
    css.setProperty('--sidebar', hexToRgba(t.sidebar, 1 - 0.42 * s))
  }

  // Colores efectivos: la paleta unica en la variante que toca.
  const shownColors = (): ThemeColors | null => variant

  async function pickThemeMode(mode: ThemeMode) {
    theme = await setThemeMode(mode)
    themeMode = theme.mode
    const colors = effectiveMode === 'light' ? theme.light : theme.dark
    applyTheme(colors, effectiveMode)
    void setWindowBackground(colors.bg)
  }

  // Al cambiar el modo o la preferencia del SO se repinta todo con la misma
  // paleta en su variante clara u oscura.
  $effect(() => {
    if (variant) applyTheme(variant, effectiveMode)
  })

  async function installContextDoc() {
    try {
      const result = await contextDocInstall()
      const ok = result.startsWith('[OK]')
      pushToast({
        kind: ok ? 'success' : 'info',
        title: ok ? 'Contexto IA instalado' : 'Contexto IA',
        detail: result.replace(/^\[(OK|INFO|ERROR)\]\s*/, '')
      })
    } catch (e) {
      pushToast({
        kind: 'error',
        title: 'No se pudo instalar el contexto IA',
        detail: e instanceof Error ? e.message : String(e)
      })
    }
  }

  // Escribe la plantilla estatica del tipo de proyecto en el .gitignore del
  // proyecto activo. Antes vivia en el panel Git; ahora se lanza desde Opciones.
  async function writeGitignoreTemplate() {
    try {
      const result = await ensureGitignore()
      pushToast({
        kind: 'success',
        title: 'Plantilla .gitignore',
        detail: result || 'Plantilla escrita en el proyecto activo.'
      })
      notifyRepoChanged()
    } catch (e) {
      pushToast({
        kind: 'error',
        title: 'No se pudo escribir el .gitignore',
        detail: e instanceof Error ? e.message : String(e)
      })
    }
  }

  async function openOptions() {
    optionsOpen = true
    // Se relee lo guardado para no mostrar un estado obsoleto de otra sesion.
    try {
      settings = await getSettings()
    } catch {
      /* se mantiene lo que ya habia */
    }
    try {
      soundCatalog = await getSoundCatalog()
    } catch {
      /* la seccion Sonidos no se muestra */
    }
    await loadVibeTools()
  }

  function toggleVibeTool(key: string, enabled: boolean) {
    vibeTools = vibeTools.map((t) => (t.key === key ? { ...t, enabled } : t))
  }

  // Carga el catalogo de CLIs para las cards de la barra lateral. Se repite al
  // guardar Opciones y al arrancar; si falla, la seccion no se muestra.
  async function loadVibeTools() {
    try {
      vibeTools = await getVibeTools()
    } catch {
      /* sin catalogo no se pinta la seccion */
    }
  }

  // Lanza una CLI en una pestana del proyecto activo. Cada clic abre una
  // instancia nueva: se pueden tener varias sesiones del mismo CLI a la vez.
  async function launchVibe(tool: VibeToolInfo) {
    try {
      const t = await runTask('vibe-run-' + tool.key)
      if (!t) {
        lastError = `Sin tarea para ${tool.title}`
        return
      }
      lastError = ''
      await runNamedTask(tool.title, t, true, true)
    } catch (e) {
      lastError = 'ERROR: ' + (e as Error).message
    }
  }

  // Acciones de mantenimiento de Vibe Coding, que antes vivian en el submenu
  // de su card: se lanzan como cualquier tarea, en una pestana del proyecto.
  async function runVibeTask(task: string, label: string) {
    optionsOpen = false
    try {
      const t = await runTask(task)
      if (!t) {
        lastError = `Sin tarea para ${label}`
        return
      }
      lastError = ''
      await runNamedTask(label, t)
    } catch (e) {
      lastError = 'ERROR: ' + (e as Error).message
    }
  }

  // Preset elegido para un evento (si aun no hay valor guardado, el de fabrica).
  function presetFor(ev: SoundEventInfo): string {
    return settings.sound_presets?.[ev.id] || ev.default_preset
  }

  function setPreset(ev: SoundEventInfo, preset: string) {
    settings.sound_presets = { ...settings.sound_presets, [ev.id]: preset }
  }

  function previewEvent(ev: SoundEventInfo) {
    previewSound(ev.id, presetFor(ev)).catch(() => {})
  }

  async function saveSettings() {
    // El modal solo edita las opciones generales; se parte de lo guardado para
    // no pisar los ajustes de Git que ahora vive en la pestana Git.
    try {
      const cur = await getSettings()
      await setSettings({
        ...cur,
        open_output_dir: settings.open_output_dir,
        close_tab_on_build_end: settings.close_tab_on_build_end,
        android_require_device: settings.android_require_device,
        android_screenshot_scale: settings.android_screenshot_scale,
        sound_presets: settings.sound_presets,
        // Si el catalogo no llego (backend antiguo o fallo), se conserva la
        // lista guardada en vez de habilitar todo por accidente.
        vibe_disabled: vibeTools.length
          ? vibeTools.filter((t) => !t.enabled).map((t) => t.key)
          : cur.vibe_disabled,
      })
      optionsOpen = false
      // La barra lateral refleja los interruptores al instante.
      await loadVibeTools()
    } catch (e) {
      lastError = (e as Error).message
    }
  }

  // Lanza una card de Config desde el modal de Opciones: se cierra Opciones
  // primero para que no se solapen los dos modales, y se reutiliza openTask
  // (que ya decide entre modal de subcards y pestaña ConPTY).
  async function launchCfgTool(item: MenuItemInfo) {
    optionsOpen = false
    await openTask(item)
  }

  // Color efectivo de una card: el acento propio si existe (ajustado para
  // leerse sobre el fondo) o el tono de fabrica de esa clave. Lo comparten el
  // render de las cards y el selector de color del panel Interfaz.
  const cardColor = (key: string) => {
    const colors = shownColors()
    const base = colors?.cards?.[key] ?? colors?.accent ?? '#f2842c'
    const custom = settings.card_accents?.[key]
    if (!custom) return base
    return ensureContrast(custom, colors?.bg ?? '#171b29', 3.2)
  }

  const cardAccent = (item: MenuItemInfo) => cardColor(item.key)

  function b64ToBytes(b64: string): Uint8Array {
    const bin = atob(b64)
    const out = new Uint8Array(bin.length)
    for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i)
    return out
  }
  function bytesToB64(bytes: Uint8Array): string {
    let bin = ''
    for (const b of bytes) bin += String.fromCharCode(b)
    return btoa(bin)
  }
  // Tamaño legible para el aviso de la captura (KB/MB).
  function formatBytes(n: number): string {
    if (n < 1024) return `${n} B`
    if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
    return `${(n / (1024 * 1024)).toFixed(1)} MB`
  }
  // Color del punto de cada proyecto: sale de la paleta activa, asi en modo
  // claro los seis tonos siguen teniendo contraste sobre el fondo.
  function projectDot(i: number) {
    const c = shownColors()
    const palette = c
      ? [c.brand, c.accent, c.success, c.warning, c.danger, c.info]
      : ['#35b6f3', '#f2842c', '#8fc93f', '#f2b544', '#f0568a', '#35b6f3']
    return palette[i % palette.length]
  }

  onMount(() => {
    // Modo Sistema: reacciona en vivo al cambio de tema de Windows.
    schemeQuery = window.matchMedia('(prefers-color-scheme: dark)')
    prefersDark = schemeQuery.matches
    const onScheme = (e: MediaQueryListEvent) => {
      prefersDark = e.matches
    }
    schemeQuery.addEventListener('change', onScheme)

    onPtyData((d) => {
      const tab = tabs.find((t) => t.ptyId === d.id)
      const entry = tab && terms.get(tab.key)
      if (entry) entry.term.write(b64ToBytes(d.data))
    })
    onPtyExit((d) => {
      const tab = tabs.find((t) => t.ptyId === d.id)
      const entry = tab && terms.get(tab.key)
      if (entry) {
        // Una TUI que muere sin desactivar el mouse deja la rueda capturada:
        // al cerrar el proceso se restauran los modos para poder hacer scroll.
        entry.term.write('\x1b[?1000l\x1b[?1002l\x1b[?1003l\x1b[?1005l\x1b[?1006l')
        // Las CLI se cierran solas: no tiene sentido dejar el aviso de fin.
        if (!tab?.autoClose) entry.term.writeln('\r\n\x1b[2m─ proceso terminado ─\x1b[0m')
      }
      if (tab) {
        tab.exited = true
        tab.ptyId = null
      }
      // El ojo celebra o se lamenta. Un codigo negativo es un cierre
      // forzado (cerrar la pestana): no es un fallo de la tarea. Las CLI que
      // se cierran solas no avisan: el cambio de cuenta las mata a proposito.
      if (typeof d.code === 'number' && !tab?.autoClose) {
        if (d.code === 0) {
          flashMood('success')
          // Las terminales manuales no son tareas: no merecen un toast.
          if (tab && tab.label !== 'Terminal') {
            pushToast({ kind: 'success', title: tab.label, detail: 'Tarea completada sin errores' })
            void notifyAttention()
          }
        } else if (d.code > 0) {
          flashMood('error')
          if (tab && tab.label !== 'Terminal') {
            pushToast({ kind: 'error', title: tab.label, detail: `Terminó con código ${d.code}` })
            void notifyAttention()
          }
        }
      }
      // El comando/tarea pudo tocar el repo (git, builds, generacion de
      // codigo): que el explorador vuelva a leer el estado.
      notifyRepoChanged()
      // Las CLI interactivas cierran su pestana al salir, como una terminal de
      // Windows al terminar su comando. Las tareas no: su salida se conserva.
      if (tab?.autoClose) {
        const key = tab.key
        const pty = d.id
        // La pausa minima deja pintar la ultima salida y evita desmontar xterm
        // mientras aun llegan bytes del tap.
        setTimeout(() => {
          if (!tabs.some((t) => t.key === key)) return
          void closeTerminal(pty).finally(() => void closeTab(key))
        }, 500)
      }
    })
    // El alto/ancho del terminal cambia al cargar las cards de otro proyecto,
    // al plegar el panel derecho o al redimensionar la ventana. El observer
    // reajusta xterm y la ConPTY para que no quede la ultima fila ni la
    // ultima columna ocultas.
    const ro = new ResizeObserver(() => scheduleFit())
    if (termStageEl) ro.observe(termStageEl)
    // Cambios hechos fuera de Compass (otra terminal, IDE, Explorer): al volver
    // a la ventana se refresca el estado git del explorador.
    window.addEventListener('focus', notifyRepoChanged)
    document.addEventListener('visibilitychange', () => {
      if (document.visibilityState === 'visible') notifyRepoChanged()
    })
    loadTheme()
    // Catalogo de CLIs para la seccion Vibe Coding de la barra lateral.
    loadVibeTools()
    // El reparto elegido con el separador se restaura al arrancar.
    getSettings().then((s) => { termPct = s.terminal_panel_pct }).catch(() => {})
    initTaskProgress()
    onAutoCommit((d) => {
      changeToastAt.set(d.dir, Date.now())
      pushToast({
        kind: d.ok ? 'success' : 'error',
        title: d.ok ? 'Commit automático' : 'Commit automático fallido',
        detail: d.ok ? d.message : (d.error || 'No se pudo commitear')
      })
      void notifyAttention()
    })
    onGitChanged((d) => {
      if (!samePath(d.dir, projectPath)) return
      // El vigilante de Go ya vio el cambio: refresca Explorador y panel Git
      // al instante. Sin esto el Explorador solo se enteraba al enfocar la
      // ventana o cambiar de pestaña.
      notifyRepoChanged()
      const now = Date.now()
      if (now - (changeToastAt.get(d.dir) ?? 0) < 30_000) return
      changeToastAt.set(d.dir, now)
      pushToast({
        kind: 'info',
        title: 'Cambios detectados',
        detail: `${d.changes} archivo(s)${d.conflict ? ' · hay conflictos' : ''}`
      })
    })
    onWorkspaceChanged(() => {
      refresh()
      loadRepoBadges()
      loadKitBadges()
      loadAutoStates()
      notifyRepoChanged()
    })
    // Las ConPTY sobreviven a la recarga: se reconstruyen sus pestanas con la
    // salida reciente. Se hace despues de refresh() porque hay que conocer el
    // proyecto activo para decidir cual queda seleccionada.
    refresh().then(restoreTerminals).catch(() => {})
    loadRepoBadges()
    loadKitBadges()
    loadAutoStates()
    autoPoll = setInterval(loadAutoStates, 15_000)
    void pollWifiDevices()
    void autoReconnectWifi()
    wifiPoll = setInterval(pollWifiDevices, 8_000)
    return () => {
      schemeQuery?.removeEventListener('change', onScheme)
      ro.disconnect()
      vpRo.disconnect()
      if (fitRaf) cancelAnimationFrame(fitRaf)
      if (autoPoll) clearInterval(autoPoll)
      if (wifiPoll) clearInterval(wifiPoll)
    }
  })

  // restoreTerminals reengancha la UI a las sesiones que ya estaban vivas.
  //
  // En modo desarrollo (dev.bat) Vite recarga el WebView al guardar un
  // .svelte; antes se cerraban todas las ConPTY al montar y los builds en
  // curso morian en cada guardado. Ahora el backend las conserva y aqui se
  // repintan: mismo id, misma salida, mismo proceso.
  async function restoreTerminals() {
    let list: TerminalInfo[] = []
    try {
      list = await listTerminals()
    } catch {
      return
    }
    if (!list.length) return
    // Para saber si una sesion restaurada es una CLI interactiva (y debe
    // cerrarse al salir) hace falta el catalogo, que puede no haber llegado.
    if (!vibeTools.length) await loadVibeTools()
    const isCliLabel = (label: string) =>
      vibeTools.some((t) => label === t.title || label.startsWith(t.title + ' · '))

    for (const s of list) {
      if (tabs.some((t) => t.ptyId === s.id)) continue
      // Una CLI que ya habia terminado no se resucita como pestana muerta:
      // se descarta la sesion y se sigue, igual que al cerrarse sola.
      if (s.exited && isCliLabel(s.label || '')) {
        void closeTerminal(s.id)
        continue
      }
      const key = ++seq
      // ptyId se fija DESPUES de pintar el bufer: si se fijara antes, un
      // chunk que llegue mientras se monta el xterm se escribiria antes que
      // la salida historica y el orden quedaria invertido.
      tabs.push({ key, label: s.label || 'Terminal', ptyId: null, exited: s.exited, project: s.project, autoClose: isCliLabel(s.label || '') })
      mountTerm(key)
      await attachTerm(key)
      const entry = terms.get(key)
      if (entry && s.output) entry.term.write(b64ToBytes(s.output))
      if (s.exited) {
        if (entry) entry.term.writeln('\r\n\x1b[2m─ proceso terminado ─\x1b[0m')
      } else {
        tabs.find((t) => t.key === key)!.ptyId = s.id
      }
    }

    // Reponer el orden en que el usuario dejó las pestañas de cada proyecto.
    applyStoredTabOrder()

    const first = tabForProject(projectPath)
    if (first) await activate(first.key)
  }

  // applyInterfaceSettings aplica lo que no son colores: densidad y anchos de
  // los paneles laterales. Los colores los pinta applyTheme.
  function applyInterfaceSettings(s: Settings) {
    document.documentElement.dataset.density = s.card_size
    document.documentElement.style.setProperty('--sidebar-w', `${s.sidebar_width}px`)
    document.documentElement.style.setProperty('--right-w', `${s.right_width}px`)
  }

  async function loadTheme() {
    try {
      const loaded = await getTheme()
      theme = loaded
      themeMode = loaded.mode
      const mode = themeMode === 'system' ? (prefersDark ? 'dark' : 'light') : themeMode
      applyTheme(mode === 'light' ? loaded.light : loaded.dark, mode)
      settings = await getSettings()
      applyInterfaceSettings(settings)
      background = await backgroundImage()
    } catch (e) {
      lastError = 'ERROR cargando tema: ' + (e as Error).message
    }
  }

  async function refresh() {
    workspace = await getWorkspace()
    const seq = ++menuSeq
    const m = await getMenu()
    if (seq === menuSeq) menu = m
  }

  // El ocultar/ordenar las cards lo resuelve el backend (GetMenu), asi que la
  // vista previa del modal tiene que volver a pedir el menu para que el cambio
  // se vea al instante, sin esperar a cambiar de proyecto.
  async function reloadMenu() {
    const seq = ++menuSeq
    try {
      const m = await getMenu()
      if (seq === menuSeq) menu = m
    } catch {
      /* se mantiene el menu actual */
    }
  }

  // Boton "+" de la barra lateral: selector nativo de carpetas. El backend
  // emite workspace:changed, que ya refresca workspace y menu.
  async function addProject() {
    try {
      workspace = await pickProjectDialog()
      // El menu y la primera terminal no bloquean el repintado del proyecto.
      // El dialogo ya cambio el proyecto en el backend, asi que getMenu
      // devuelve las cards correctas.
      const seq = ++menuSeq
      const menuP = getMenu()
      const first = tabForProject(workspace.projects[workspace.active]?.path ?? '')
      if (first) await activate(first.key)
      else activeKey = null
      const next = await menuP
      if (seq === menuSeq) menu = next
    } catch (e) {
      lastError = 'ERROR al abrir el proyecto: ' + (e as Error).message
    }
  }

  async function pickProject(i: number) {
    // No se cierran las pestañas: cada proyecto conserva sus terminales
    // abiertos y se puede volver a ellas al cambiar de proyecto.
    //
    // El proyecto Y su pestaña se cambian en el mismo frame. Si solo se
    // adelanta el proyecto y se espera a que el backend responda, durante esa
    // ventana `projectPath` ya es el nuevo pero `activeKey` apunta al
    // anterior: no hay pestañas visibles, desaparecen la barra de pestañas y
    // el terminal, y luego vuelven a pintarse (el "doble render" al cambiar
    // de proyecto).
    if (i !== workspace.active) workspace = { ...workspace, active: i }
    const first = tabForProject(workspace.projects[i]?.path ?? '')
    if (first) activating = true
    activeKey = first ? first.key : null
    workspace = await selectProject(i)
    // El menu se pide DESPUES de confirmar el proyecto: getMenu lo construye
    // con el proyecto activo del backend, y pedirlo antes devolvia las cards
    // del proyecto anterior (se veian las de A al entrar en B).
    const seq = ++menuSeq
    const menuP = getMenu()
    // El backend confirma el proyecto activo; la pestaña se revalida por si
    // cambio el indice.
    const confirmed = tabForProject(workspace.projects[workspace.active]?.path ?? '')
    if (confirmed) await activate(confirmed.key)
    else {
      activeKey = null
      activating = false
    }
    const next = await menuP
    if (seq === menuSeq) menu = next
  }

  async function dropProject(i: number) {
    const removed = workspace.projects[i]?.path
    const wasActive = i === workspace.active
    workspace = await removeProject(i)
    // Solo se cierran las terminales del proyecto eliminado.
    if (removed) {
      for (const t of tabs.filter((t) => t.project === removed)) await closeTab(t.key)
    }
    if (wasActive) menu = await getMenu()
  }

  // mountTerm crea el xterm de una pestana y lo engancha a su host.
  function mountTerm(key: number): Terminal {
    const term = new Terminal({
      fontFamily: 'Cascadia Mono, Consolas, monospace',
      fontSize: 13,
      cursorBlink: true,
      theme: variant ? terminalTheme(variant, effectiveMode) : { background: 'rgba(0, 0, 0, 0)', foreground: '#e8ecf6' },
      allowProposedApi: true,
      scrollback: 5000,
    })
    const fit = new FitAddon()
    term.loadAddon(fit)
    const search = new SearchAddon()
    term.loadAddon(search)
    search.onDidChangeResults((e) => {
      // Solo la pestaña visible manda sobre el contador del buscador.
      if (activeKey === key) searchInfo = { index: e.resultIndex, count: e.resultCount }
    })
    terms.set(key, { term, fit, search })
    term.onScroll(() => {
      // Solo se memoriza lo que hace el usuario en la pestana visible: el
      // reajuste interno de xterm al mostrar un host oculto (o al activar una
      // pestana) no debe pisar la posicion de lectura guardada.
      if (activating || activeKey !== key) return
      const b = term.buffer.active
      scrollMemo.set(key, { fromBottom: b.baseY - b.viewportY, bottom: b.viewportY >= b.baseY })
    })
    term.onData((data) => {
      const tab = tabs.find((t) => t.key === key)
      if (tab?.ptyId) writeTerminal(tab.ptyId, bytesToB64(new TextEncoder().encode(data)))
    })
    // Copiar: Ctrl+Shift+C copia siempre; Ctrl+C copia solo si hay seleccion
    // (si no, envia ^C). NO interceptamos Ctrl+V: xterm.js ya escucha el
    // evento `paste` nativo del navegador y lo inyecta en el PTY. Llamar
    // ademas a term.paste() desde aqui pegaba el texto DOS veces.
    term.attachCustomKeyEventHandler((e) => {
      if (e.type !== 'keydown') return true
      const mod = e.ctrlKey || e.metaKey
      const k = e.key.toLowerCase()
      // Ctrl+F abre el buscador de la terminal visible.
      if (mod && !e.shiftKey && k === 'f') {
        openSearch()
        return false
      }
      if (mod && k === 'c') {
        const sel = term.getSelection()
        if (sel) {
          navigator.clipboard.writeText(sel).catch(() => {})
          return false
        }
        if (e.shiftKey) return false
      }
      // PageUp/PageDown mueven el scrollback en el buffer normal. En el buffer
      // alterno (vim, less, htop) la secuencia debe llegar a la aplicacion.
      if (!mod && !e.altKey && term.buffer.active.type === 'normal') {
        if (e.key === 'PageUp') {
          term.scrollPages(-1)
          return false
        }
        if (e.key === 'PageDown') {
          term.scrollPages(1)
          return false
        }
      }
      return true
    })
    // Las CLI con TUI (por ejemplo el chat de Codebuddy) activan mouse
    // tracking: la rueda se envia a la aplicacion y el historial de xterm
    // queda inmovil. En el buffer normal con scrollback la desplazamos
    // nosotros; en el buffer alterno (vim, less, htop) se respeta la app.
    term.attachCustomWheelEventHandler((ev) => {
      const buf = term.buffer.active
      if (buf.type !== 'normal' || buf.baseY === 0 || term.modes.mouseTrackingMode === 'none') {
        return true
      }
      let lines = ev.deltaY
      if (ev.deltaMode === 0) lines = ev.deltaY / 24
      else if (ev.deltaMode === 2) lines = ev.deltaY * term.rows
      const n = lines > 0 ? Math.max(1, Math.round(lines)) : Math.min(-1, Math.round(lines))
      if (n) term.scrollLines(n)
      ev.preventDefault()
      return false
    })
    return term
  }

  // attachTerm pinta el xterm en su host una vez que el DOM existe.
  async function attachTerm(key: number) {
    await tick()
    const el = document.getElementById(`term-${key}`)
    const entry = terms.get(key)
    if (!el || !entry || mounted.has(key)) return
    entry.term.open(el)
    const vp = el.querySelector('.xterm-viewport')
    if (vp) vpRo.observe(vp)
    // Clic derecho sobre la terminal: copia la seleccion. Se detiene la
    // propagacion para que el menu contextual de Wails no lo intercepte.
    el.addEventListener('contextmenu', (ev) => {
      ev.preventDefault()
      ev.stopPropagation()
      const sel = entry.term.getSelection()
      if (sel) {
        navigator.clipboard.writeText(sel).catch(() => {})
        entry.term.clearSelection()
      }
    }, { capture: true })
    mounted.add(key)
    fitTerm(key)
  }

  // fitTerm ajusta el xterm al host sin proponer nunca un tamano que no quepa.
  // FitAddon mide el host y resta una barra de scroll supuesta (15 px cuando no
  // la puede medir), asi que su ancho se queda corto. El ancho util real es el
  // del viewport, que ya descuenta la barra de 10 px del CSS global. Se usa
  // entero: reservar una celda extra dejaba una franja muerta a la derecha y
  // las TUI (el chat de Codebuddy, por ejemplo) truncaban su marco y su texto
  // una columna antes del borde. Antes se llamaba a `fit()` y luego se
  // recortaban columnas: eso redimensionaba DOS veces en cada cambio de
  // pestaña, y cada reflow desplazaba el contenido. Ahora se calcula el tamano
  // final y solo se llama a `resize()` si de verdad cambia, de modo que cambiar
  // de proyecto no toca la geometria del terminal.
  function fitTerm(key: number) {
    const entry = terms.get(key)
    if (!entry) return
    const el = document.getElementById(`term-${key}`)
    const screen = el?.querySelector('.xterm-screen') as HTMLElement | null
    const viewport = el?.querySelector('.xterm-viewport') as HTMLElement | null
    if (!screen || !viewport || !entry.term.cols) return
    const dims = entry.fit.proposeDimensions()
    if (!dims) return
    // Ancho de celda tal como lo pinta el renderer (ya redondeado al DPR).
    const cell = screen.offsetWidth / entry.term.cols
    const usable = viewport.clientWidth
    if (!cell || !usable) return
    const cols = Math.max(2, Math.floor(usable / cell))
    const rows = Math.max(1, dims.rows)
    if (cols === entry.term.cols && rows === entry.term.rows) return
    // Guarda la posicion del historial: `resize()` refluye y xterm puede saltar
    // al final. Se mide en lineas desde el final porque el reflow cambia el
    // numero absoluto de linea.
    const before = entry.term.buffer.active
    const wasAtBottom = before.viewportY >= before.baseY
    const fromBottom = before.baseY - before.viewportY
    entry.term.resize(cols, rows)
    if (wasAtBottom) {
      entry.term.scrollToBottom()
    } else {
      const b = entry.term.buffer.active
      entry.term.scrollToLine(Math.max(0, b.baseY - fromBottom))
    }
  }

  function resizePty(tab: Tab, entry: { term: Terminal }) {
    if (!tab.ptyId) return
    const sig = `${entry.term.cols}x${entry.term.rows}`
    if (lastPtySize.get(tab.key) === sig) return
    lastPtySize.set(tab.key, sig)
    resizeTerminal(tab.ptyId, entry.term.cols, entry.term.rows)
  }

  // Reajusta solo la pestaña activa al nuevo tamaño del panel. Si otro
  // proyecto no tiene pestañas y oculta `.term-tabs`, las terminales ocultas
  // de otros proyectos no se redimensionan ni reciben SIGWINCH al ir y volver.
  function scheduleFit() {
    if (fitRaf) return
    fitRaf = requestAnimationFrame(() => {
      fitRaf = 0
      // Durante el arrastre del separador se ignora: el fit se hace al soltar.
      if (splitDrag) return
      if (activeKey == null || !mounted.has(activeKey)) return
      const entry = terms.get(activeKey)
      if (!entry) return
      fitTerm(activeKey)
      const tab = tabs.find((t) => t.key === activeKey)
      if (tab) resizePty(tab, entry)
    })
  }

  // Pestana a mostrar al entrar en un proyecto: la ultima que estuvo activa
  // alli y siga existiendo; si no, la primera del proyecto.
  function tabForProject(path: string): Tab | undefined {
    const remembered = lastTabByProject.get(path)
    if (remembered != null) {
      const t = tabs.find((x) => x.key === remembered && x.project === path)
      if (t) return t
    }
    return tabs.find((t) => t.project === path)
  }

  async function activate(key: number) {
    // La posicion se lee ANTES de tocar `activeKey`: al mostrar el host oculto
    // xterm puede re-sincronizar su viewport y disparar `onScroll`, que
    // sobrescribiria la posicion buena con la saltada.
    const memo = scrollMemo.get(key)
    activating = true
    activeKey = key
    // Se recuerda por proyecto: al volver se reabre esta pestana y no la
    // primera, aunque se haya cambiado de proyecto con otra activa.
    const current = tabs.find((t) => t.key === key)
    if (current) lastTabByProject.set(current.project, key)
    await tick()
    const entry = terms.get(key)
    if (!entry) {
      activating = false
      return
    }
    // Si la ventana o el separador cambiaron mientras la pestaña estaba oculta,
    // se ajusta ahora (no-op si el tamaño no cambió).
    if (mounted.has(key)) {
      fitTerm(key)
      if (current) resizePty(current, entry)
    }
    const buf = entry.term.buffer.active
    const wasAtBottom = memo ? memo.bottom : buf.viewportY >= buf.baseY
    const fromBottom = memo ? memo.fromBottom : buf.baseY - buf.viewportY
    entry.term.focus()
    if (!wasAtBottom) {
      // Se reaplica la distancia al final, no una linea absoluta: la salida
      // que llego mientras la pestana estaba oculta no debe mover la vista.
      const restore = () => {
        const b = entry.term.buffer.active
        entry.term.scrollToLine(Math.max(0, b.baseY - fromBottom))
      }
      restore()
      // Segundo intento en el frame siguiente: xterm puede re-sincronizar el
      // viewport al mostrar el host oculto.
      requestAnimationFrame(() => {
        restore()
        activating = false
      })
    } else {
      activating = false
    }
  }

  // Separador cards/terminal. Mientras se arrastra NO se reajusta el xterm:
  // cada pixel cambiaria el PTY y la TUI se redibujaria sin parar. Al soltar
  // se hace un unico fit (y se guarda el reparto para la proxima sesion).
  function splitDown(e: PointerEvent) {
    const handle = e.currentTarget as HTMLElement
    const area = handle.parentElement
    if (!area) return
    e.preventDefault()
    handle.setPointerCapture(e.pointerId)
    splitDrag = true
    const move = (ev: PointerEvent) => {
      const r = area.getBoundingClientRect()
      if (!r.height) return
      const pct = ((r.bottom - ev.clientY) / r.height) * 100
      termPct = Math.min(80, Math.max(25, Math.round(pct)))
    }
    const up = () => {
      window.removeEventListener('pointermove', move)
      window.removeEventListener('pointerup', up)
      splitDrag = false
      scheduleFit()
      persistSplit()
    }
    window.addEventListener('pointermove', move)
    window.addEventListener('pointerup', up)
  }

  function splitKey(e: KeyboardEvent) {
    const step = e.shiftKey ? 10 : 3
    if (e.key === 'ArrowUp') termPct = Math.min(80, termPct + step)
    else if (e.key === 'ArrowDown') termPct = Math.max(25, termPct - step)
    else if (e.key === 'Home') termPct = 60
    else return
    e.preventDefault()
    scheduleFit()
    persistSplit()
  }

  async function persistSplit() {
    try {
      const cur = await getSettings()
      await setSettings({ ...cur, terminal_panel_pct: termPct })
    } catch {
      /* el reparto queda solo en esta sesion */
    }
  }

  // Vista previa del panel de Interfaz: aplica densidad y anchos en vivo sin
  // escribir en disco; el guardado real ocurre al confirmar el modal.
  let accentSeq = 0
  function previewInterface(patch: Partial<Settings>) {
    settings = { ...settings, ...patch }
    applyInterfaceSettings(settings)
    if (
      variant &&
      (patch.background_scope !== undefined ||
        patch.background_strength !== undefined ||
        patch.background_blur !== undefined)
    ) {
      applyBackground(variant)
    }
    if (patch.accent_color !== undefined) {
      const seq = ++accentSeq
      void themePreview(patch.accent_color).then((info) => {
        if (seq === accentSeq) theme = info
      })
    }
  }

  // Al cerrar Interfaz se relee lo guardado: asi "Cancelar" revierte la vista
  // previa y "Guardar" confirma exactamente lo que quedo en disco.
  async function closeInterface() {
    ifaceOpen = false
    try {
      settings = await getSettings()
      applyInterfaceSettings(settings)
      background = await backgroundImage()
      // Guardar o cancelar debe dejar el acento que hay en disco.
      accentSeq++
      theme = await getTheme()
      // Revertir la vista previa de ocultar/ordenar: se relee del disco.
      await reloadMenu()
    } catch {
      /* se mantiene la vista actual */
    }
  }

  async function startPty(tab: Tab, task: string) {
    const entry = terms.get(tab.key)
    if (!entry) return
    entry.term.clear()
    fitTerm(tab.key)
    const script = await taskScript(task)
    // El id se fija ANTES de abrir: la salida de la tarea puede llegar antes
    // de que la promesa resuelva y hay que poder casarla ya.
    const id = `tab-${sessionTag}-${tab.key}`
    tab.ptyId = id
    tab.exited = false
    const openRows = entry.term.rows
    const openCols = entry.term.cols
    const opened = await openTerminal(id, tab.label, script, openRows, openCols)
    if (!opened) {
      tab.ptyId = null
      tab.exited = true
      lastError = 'ERROR: no se pudo abrir la ConPTY'
      return
    }
    lastError = ''
    // Registra el tamaño con el que nació la ConPTY; si el layout cambió
    // mientras abría, resizePty sincroniza la diferencia ahora.
    lastPtySize.set(tab.key, `${openCols}x${openRows}`)
    fitTerm(tab.key)
    resizePty(tab, entry)
    entry.term.focus()
    reclaimFocus()
  }

  // runKitD1 abre una pestana de terminal con un script ya armado por el
  // backend (KitD1Script), sin pasar por taskScript (que solo conoce tareas del
  // menu). Cada accion del panel Kit D1 crea su propia pestana. La pestana se
  // asocia al proyecto activo: visibleTabs solo muestra las de ese proyecto,
  // asi que con project='' la accion corria oculta y parecia no hacer nada.
  async function runKitD1(label: string, script: string) {
    kitD1Open = false
    const key = ++seq
    const tab: Tab = { key, label, ptyId: null, exited: false, project: projectPath }
    tabs.push(tab)
    mountTerm(key)
    await tick()
    await attachTerm(key)
    await activate(key)
    await startPtyWithScript(tab, script)
  }

  async function startPtyWithScript(tab: Tab, script: string) {
    const entry = terms.get(tab.key)
    if (!entry) return
    entry.term.clear()
    fitTerm(tab.key)
    const id = `tab-${sessionTag}-${tab.key}`
    tab.ptyId = id
    tab.exited = false
    const openRows = entry.term.rows
    const openCols = entry.term.cols
    const opened = await openTerminal(id, tab.label, script, openRows, openCols)
    if (!opened) {
      tab.ptyId = null
      tab.exited = true
      lastError = 'ERROR: no se pudo abrir la ConPTY'
      return
    }
    lastError = ''
    lastPtySize.set(tab.key, `${openCols}x${openRows}`)
    fitTerm(tab.key)
    resizePty(tab, entry)
    entry.term.focus()
    reclaimFocus()
  }

  // La app que se lanza en modo dev (o cualquier ventana hija) puede robar el
  // foco al abrirse. Solo reafirmamos el foco si REALMENTE se perdio: llamar a
  // Focus() con la ventana ya enfocada provoca un parpadeo del WebView.
  function reclaimFocus() {
    for (const ms of [150, 600, 1500, 3000, 6000]) {
      setTimeout(() => {
        if (!document.hasFocus()) focusWindow().catch(() => {})
      }, ms)
    }
  }

  async function openTask(item: MenuItemInfo) {
    // No se usa un mensaje "Abriendo..." transitorio: hacia aparecer y
    // desaparecer el banner y desplazaba el layout en cada clic (parpadeo).
    try {
      // Release / Git / Entorno abren un modal con subcards (como en la GUI Gio).
      const subs = await subcards(item.id)
      if (subs?.length) {
        // El release de escritorio trae el toggle del portable; se reinicia a
        // apagado en cada apertura (el backend tambien, via SetReleasePortable).
        const isRelease = subs.some(
          (s) => s.task.startsWith('windows-release') || s.task === 'flutter-portable'
        )
        subMenu = { title: item.label, items: subs, portable: isRelease }
        if (isRelease) {
          releasePortable = false
          setReleasePortable(false).catch(() => {})
        }
        return
      }
      const task = await runTask(item.id)
      if (!task) {
        const dbg = await getDebug()
        lastError = `Sin tarea para ${item.label} (ctx=${dbg.ctxDir || 'nil'}, tipo=${dbg.type || '?'})`
        return
      }
      lastError = ''
      // "Version" tiene panel propio: se resuelve en un modal GUI, no en una
      // ConPTY pidiendo el número por texto.
      if (task === 'version') {
        versionOpen = true
        return
      }
      // "Captura" no abre terminal: toma el screenshot y lo deja en el
      // portapapeles de Windows, listo para pegar en cualquier CLI.
      if (task === 'android-screenshot') {
        try {
          const shot = await takeAndroidScreenshot()
          pushToast({
            kind: 'success',
            title: 'Captura copiada al portapapeles',
            detail: `${shot.width}×${shot.height} · ${shot.device} · ${formatBytes(shot.bytes)}`,
          })
        } catch (e) {
          pushToast({
            kind: 'error',
            title: 'No se pudo tomar la captura',
            detail: (e as Error).message,
          })
        }
        return
      }
      await runNamedTask(item.label, task)
    } catch (e) {
      lastError = 'ERROR: ' + (e as Error).message
    }
  }

  function togglePortable(e: Event) {
    // Se lee del input y no del estado: el orden entre `bind:checked` y
    // `onchange` no esta garantizado en todos los navegadores.
    releasePortable = (e.currentTarget as HTMLInputElement).checked
    setReleasePortable(releasePortable).catch((err) => {
      lastError = 'ERROR: ' + (err as Error).message
    })
  }

  async function pickSubcard(sub: Subcard) {
    subMenu = null
    // "Elegir que borrar" se resuelve en un modal GUI, no en una ConPTY.
    if (sub.task === 'clean-do-choose') {
      await openCleanupModal()
      return
    }
    await runNamedTask(sub.label, sub.task)
  }

  async function openCleanupModal() {
    cleanupResult = null
    cleanupBusy = true
    try {
      cleanupItems = await listCleanupCandidates()
      // Nada marcado por defecto: el usuario elige explicitamente que borrar.
      cleanupSelected = {}
      lastError = ''
      cleanupOpen = true
    } catch (e) {
      lastError = 'ERROR al listar destinos: ' + (e as Error).message
    } finally {
      cleanupBusy = false
    }
  }

  function toggleCleanup(path: string) {
    cleanupSelected = { ...cleanupSelected, [path]: !cleanupSelected[path] }
  }

  function selectedCount() {
    return cleanupItems.filter((i) => cleanupSelected[i.path]).length
  }

  async function confirmCleanup() {
    if (cleanupBusy) return
    const paths = cleanupItems.filter((i) => cleanupSelected[i.path]).map((i) => i.path)
    if (!paths.length) return
    cleanupBusy = true
    try {
      cleanupResult = await purgeCleanupCandidates(paths)
      lastError = ''
      // Refrescar: los directorios borrados desaparecen de la lista.
      cleanupItems = await listCleanupCandidates()
      const live = new Set(cleanupItems.map((i) => i.path))
      cleanupSelected = Object.fromEntries(
        Object.entries(cleanupSelected).filter(([p]) => live.has(p)),
      )
      notifyRepoChanged()
    } catch (e) {
      lastError = 'ERROR al borrar: ' + (e as Error).message
    } finally {
      cleanupBusy = false
    }
  }

  // Etiqueta unica dentro del proyecto: dos instancias del mismo CLI no pueden
  // llamarse igual o no se distinguen en la barra de pestañas.
  function uniqueTabLabel(base: string, project: string): string {
    const taken = new Set(tabs.filter((t) => t.project === project).map((t) => t.label))
    if (!taken.has(base)) return base
    for (let n = 2; ; n++) {
      const candidate = `${base} · ${n}`
      if (!taken.has(candidate)) return candidate
    }
  }

  // fresh = true crea siempre una pestaña nueva (CLIs interactivas); con false
  // se reutiliza la pestaña de la card para tareas de build, que no tiene
  // sentido lanzar dos veces.
  async function runNamedTask(label: string, task: string, fresh = false, autoClose = false) {
    // Reutiliza la pestana de esa card solo si es del MISMO proyecto; asi dos
    // proyectos con una card "Windows" no comparten terminal.
    const project = workspace.projects[workspace.active]?.path ?? ''
    if (!fresh) {
      const existing = tabs.find((t) => t.label === label && t.project === project)
      if (existing) {
        if (existing.ptyId) {
          await activate(existing.key)
          return
        }
        await activate(existing.key)
        await startPty(existing, task)
        return
      }
    }

    const key = ++seq
    const tabLabel = fresh ? uniqueTabLabel(label, project) : label
    tabs.push({ key, label: tabLabel, ptyId: null, exited: false, project, autoClose })
    mountTerm(key)
    await attachTerm(key)
    await activate(key)
    await startPty(tabs.find((t) => t.key === key)!, task)
  }

  async function closeTab(key: number) {
    const tab = tabs.find((t) => t.key === key)
    if (tab?.ptyId) await closeTerminal(tab.ptyId)
    const entry = terms.get(key)
    if (entry) {
      const vp = document.getElementById(`term-${key}`)?.querySelector('.xterm-viewport')
      if (vp) vpRo.unobserve(vp)
      entry.term.dispose()
      terms.delete(key)
    }
    mounted.delete(key)
    lastPtySize.delete(key)
    scrollMemo.delete(key)
    tabs = tabs.filter((t) => t.key !== key)
    // Si la pestana cerrada era la recordada del proyecto, se olvida para que
    // al volver se elija otra en vez de un key inexistente.
    if (tab && lastTabByProject.get(tab.project) === key) lastTabByProject.delete(tab.project)
    if (activeKey === key) {
      // Siguiente pestaña del MISMO proyecto (no salta a otro proyecto).
      const sameProject = tabs.filter((t) => t.project === tab?.project)
      const next = sameProject.find((t) => t.key > key) ?? sameProject[sameProject.length - 1] ?? null
      activeKey = next ? next.key : null
      if (next) await activate(next.key)
    }
  }

  async function closeAllTabs() {
    for (const t of [...tabs]) await closeTab(t.key)
    activeKey = null
  }

  // ── Reordenar pestañas arrastrando ────────────────────────────────────────
  // Arrastre de pestañas con puntero (no DnD nativo): el resto se reordena en
  // vivo y `animate:flip` interpola las posiciones, como en un navegador.
  // dragKey marca la pestaña que se mueve; suppressClick evita activarla al
  // soltar después de un arrastre.
  let dragKey = $state<number | null>(null)
  let tabsEl: HTMLDivElement | null = null
  let dragStartX = 0
  let dragMoved = false
  let suppressClick = false

  function tabPointerDown(e: PointerEvent, key: number) {
    if (e.button !== 0) return
    if ((e.target as HTMLElement).closest('.term-close')) return
    suppressClick = false
    dragKey = key
    dragStartX = e.clientX
    dragMoved = false
    window.addEventListener('pointermove', tabPointerMove)
    window.addEventListener('pointerup', tabPointerUp)
    window.addEventListener('pointercancel', tabPointerUp)
  }

  function tabPointerMove(e: PointerEvent) {
    if (dragKey === null) return
    if (!dragMoved) {
      if (Math.abs(e.clientX - dragStartX) < 4) return
      dragMoved = true
    }
    const el = tabsEl?.querySelector<HTMLElement>(`[data-key="${dragKey}"]`)
    if (!el || !tabsEl) return
    // offsetLeft/offsetWidth ignoran la transformación de flip en curso, así
    // que se decide con la posición de layout, no con la animada.
    const relX = e.clientX - tabsEl.getBoundingClientRect().left + tabsEl.scrollLeft
    const left = el.offsetLeft
    const right = left + el.offsetWidth
    if (relX < left) stepTab(-1)
    else if (relX > right) stepTab(1)
  }

  function stepTab(dir: -1 | 1) {
    if (dragKey === null) return
    const order = visibleTabs.map((t) => t.key)
    const from = order.indexOf(dragKey)
    const to = from + dir
    if (from < 0 || to < 0 || to >= order.length) return
    reorderTabs(dragKey, order[to])
  }

  function tabPointerUp() {
    window.removeEventListener('pointermove', tabPointerMove)
    window.removeEventListener('pointerup', tabPointerUp)
    window.removeEventListener('pointercancel', tabPointerUp)
    // Tras un arrastre el click que sigue no debe activar la pestaña. Se
    // limpia en el próximo pointerdown para no tragarse un click legítimo si
    // el arrastre terminó fuera de cualquier pestaña (no habría click).
    if (dragMoved) suppressClick = true
    dragMoved = false
    dragKey = null
  }

  function tabClick(key: number) {
    if (suppressClick) {
      suppressClick = false
      return
    }
    activate(key)
  }

  // Mueve la pestaña arrastrada al hueco de la destino. Solo se reordenan las
  // del proyecto visible; las de otros proyectos conservan su sitio.
  // Orden de pestañas por proyecto, guardado en localStorage con el id de
  // sesión del PTY (estable entre reinicios). Las pestañas sin id (recién
  // abiertas, aún sin arrancar) se guardan con una clave temporal y las nuevas
  // caen al final al restaurar.
  const TAB_ORDER_KEY = 'compass.tabOrder'
  function loadTabOrder(): Record<string, string[]> {
    try {
      const raw = localStorage.getItem(TAB_ORDER_KEY)
      return raw ? (JSON.parse(raw) as Record<string, string[]>) : {}
    } catch {
      return {}
    }
  }
  function saveTabOrder(path: string, ids: string[]) {
    if (!path) return
    try {
      const all = loadTabOrder()
      all[path] = ids
      localStorage.setItem(TAB_ORDER_KEY, JSON.stringify(all))
    } catch {
      /* sin persistencia: el orden sigue en memoria */
    }
  }

  function reorderTabs(fromKey: number, toKey: number) {
    const order = visibleTabs.map((t) => t.key)
    const from = order.indexOf(fromKey)
    const to = order.indexOf(toKey)
    if (from < 0 || to < 0) return
    order.splice(to, 0, order.splice(from, 1)[0])
    const byKey = new Map(tabs.map((t) => [t.key, t]))
    tabs = tabs.map((t) => (order.includes(t.key) ? byKey.get(order[i++])! : t))
    // Se persiste el orden visible del proyecto activo usando el id del PTY.
    saveTabOrder(
      projectPath,
      order.map((k) => byKey.get(k)?.ptyId ?? `k${k}`)
    )
  }

  // Reordena en su sitio las pestañas de cada proyecto según el orden guardado.
  function applyStoredTabOrder() {
    const all = loadTabOrder()
    for (const path of Object.keys(all)) {
      const ids = all[path] ?? []
      if (!ids.length) continue
      const idx = new Map(ids.map((id, i) => [id, i]))
      const current = tabs.filter((t) => t.project === path)
      if (current.length < 2) continue
      const sorted = [...current].sort((a, b) => {
        const ia = a.ptyId ? idx.get(a.ptyId) ?? Infinity : Infinity
        const ib = b.ptyId ? idx.get(b.ptyId) ?? Infinity : Infinity
        return ia - ib
      })
      let n = 0
      tabs = tabs.map((t) => (t.project === path ? sorted[n++] : t))
    }
  }

  // Renombrado en línea de una pestaña. El nombre vive en la pestaña de la
  // sesión; al cerrar y reabrir la terminal vuelve a la etiqueta de la tarea.
  function startRename(tab: Tab) {
    renamingKey = tab.key
    renameDraft = tab.label
  }

  // Enfoca y selecciona el texto al entrar en modo renombrado.
  function autofocus(node: HTMLInputElement) {
    node.focus()
    node.select()
  }

  function commitRename() {
    if (renamingKey === null) return
    const key = renamingKey
    const label = renameDraft.trim()
    renamingKey = null
    if (label) tabs = tabs.map((t) => (t.key === key ? { ...t, label } : t))
  }

  function cancelRename() {
    renamingKey = null
  }

  // Colores de las coincidencias: `#rrggbb` obligatorio para el addon, así que
  // se toman de la paleta activa (warning para coincidencias, acento para la
  // activa) en vez de literales.
  function searchDecorations() {
    return {
      matchBackground: variant?.warning ?? '#f2b544',
      matchBorder: variant?.warning ?? '#f2b544',
      matchOverviewRuler: variant?.warning ?? '#f2b544',
      activeMatchBackground: variant?.accentSolid ?? '#f2842c',
      activeMatchBorder: variant?.accentSolid ?? '#f2842c',
      activeMatchColorOverviewRuler: variant?.accentSolid ?? '#f2842c',
    }
  }

  function openSearch() {
    if (activeKey === null) return
    searchOpen = true
    tick().then(() => searchInputEl?.focus())
  }

  function closeSearch() {
    searchOpen = false
    searchInfo = { index: -1, count: 0 }
    const entry = activeKey !== null ? terms.get(activeKey) : null
    entry?.search.clearDecorations()
    entry?.term.focus()
  }

  function runSearch(dir: 1 | -1) {
    if (activeKey === null) return
    const entry = terms.get(activeKey)
    if (!entry) return
    if (!searchQuery) {
      entry.search.clearDecorations()
      searchInfo = { index: -1, count: 0 }
      return
    }
    const opts = { decorations: searchDecorations(), incremental: dir === 1 }
    if (dir === 1) entry.search.findNext(searchQuery, opts)
    else entry.search.findPrevious(searchQuery, opts)
  }

  // Al cambiar de pestaña con el buscador abierto, se busca en la nueva.
  $effect(() => {
    const key = activeKey
    if (!searchOpen || key === null) return
    void tick().then(() => {
      if (activeKey === key) runSearch(1)
    })
  })

  // Comandos de la paleta: se recalculan cuando cambian proyectos, cards,
  // pestañas o el modo de tema. `run` se ejecuta tras cerrar el diálogo.
  const paletteCommands = $derived.by(() => {
    const cmds: PaletteCommand[] = []

    workspace.projects.forEach((p, i) => {
      cmds.push({
        id: `project:${p.path}`,
        group: 'Proyectos',
        title: p.name,
        subtitle: p.type,
        icon: 'project',
        hint: i === workspace.active ? 'Activo' : 'Cambiar',
        run: () => {
          if (i !== workspace.active) void pickProject(i)
        },
      })
    })

    for (const item of menu) {
      cmds.push({
        id: `card:${item.id}`,
        group: 'Cards',
        title: item.label,
        subtitle: item.description,
        icon: item.icon,
        hint: item.platform,
        run: () => void openTask(item),
      })
    }

    for (const t of visibleTabs) {
      cmds.push({
        id: `tab:${t.key}`,
        group: 'Pestañas',
        title: t.label,
        subtitle: t.project,
        icon: 'terminal',
        hint: t.key === activeKey ? 'Activa' : 'Ir',
        run: () => void activate(t.key),
      })
    }

    for (const tool of vibeSide) {
      cmds.push({
        id: `vibe:${tool.key}`,
        group: 'Vibe Coding',
        title: tool.title,
        subtitle: 'Abrir en el proyecto activo',
        icon: 'vibe',
        run: () => void launchVibe(tool),
      })
    }

    const panels: [typeof rightTab, string, string][] = [
      ['explorer', 'Explorador', 'folder'],
      ['git', 'Git', 'git'],
      ['log', 'Historial', 'version'],
    ]
    for (const [id, title, icon] of panels) {
      cmds.push({
        id: `panel:${id}`,
        group: 'Paneles',
        title,
        subtitle: 'Panel derecho',
        icon,
        run: () => {
          rightTab = id
        },
      })
    }

    const actions: { id: string; title: string; icon: string; run: () => void }[] = [
      { id: 'search', title: 'Buscar en la terminal', icon: 'debug', run: openSearch },
      { id: 'iface', title: 'Interfaz', icon: 'environment', run: () => (ifaceOpen = true) },
      { id: 'options', title: 'Opciones', icon: 'environment', run: () => void openOptions() },
      { id: 'gitcfg', title: 'Ajustes de Git', icon: 'git', run: () => (gitSettingsOpen = true) },
      { id: 'android', title: 'Android', icon: 'android', run: () => (androidOpen = true) },
      { id: 'kitd1', title: 'Kit D1', icon: 'compass', run: () => (kitD1Open = true) },
      { id: 'version', title: 'Versionado y changelog', icon: 'version', run: () => (versionOpen = true) },
    ]
    for (const a of actions) {
      cmds.push({ id: `action:${a.id}`, group: 'Acciones', title: a.title, icon: a.icon, run: a.run })
    }

    const themes: [ThemeMode, string][] = [
      ['system', 'Tema: seguir al sistema'],
      ['light', 'Tema: claro'],
      ['dark', 'Tema: oscuro'],
    ]
    for (const [mode, title] of themes) {
      cmds.push({
        id: `theme:${mode}`,
        group: 'Tema',
        title,
        icon: 'compass',
        hint: themeMode === mode ? 'Activo' : undefined,
        run: () => void pickThemeMode(mode),
      })
    }

    return cmds
  })

  // Atajo global. Ctrl+Shift+P funciona siempre; Ctrl+K se deja al shell
  // cuando el foco está dentro de una terminal para no romper su binding.
  function focusInTerminal(): boolean {
    const el = document.activeElement as HTMLElement | null
    return !!el?.closest('.xterm')
  }

  function globalKeydown(e: KeyboardEvent) {
    if (!(e.ctrlKey || e.metaKey)) return
    const key = e.key.toLowerCase()
    const openPalette =
      (e.shiftKey && key === 'p') || (!e.shiftKey && key === 'k' && !focusInTerminal())
    if (!openPalette) return
    e.preventDefault()
    paletteOpen = !paletteOpen
  }
</script>

<svelte:window onkeydown={globalKeydown} />

<div class="app">
  <div class="app-bg" aria-hidden="true"></div>
  <aside class="sidebar">
    <EyeImage {mood} panel="left" />
    {#if workspace.projects.length}
      <div class="project-name">{workspace.projects[workspace.active]?.name}</div>
      <div class="project-type">{workspace.projects[workspace.active]?.type}</div>
    {/if}
    <div class="section-title">
      <span>PROYECTOS</span>
      <button
        class="add-project"
        onclick={addProject}
        title="Añadir proyecto"
        aria-label="Añadir proyecto"
      >{@html svg('plus', 13)}</button>
    </div>
    <div class="projects">
      {#each workspace.projects as p, i}
        <div class:active={i === workspace.active} class="project">
          <button
            class="project-hit"
            onclick={() => pickProject(i)}
            title={p.path}
            aria-label={`Abrir ${p.name}`}
            aria-current={i === workspace.active ? 'true' : undefined}
          ></button>
          <div class="project-top">
            <span class="dot" style="background:{projectDot(i)}"></span>
            <span class="pname">{p.name}</span>
          </div>
          <button class="project-close" onclick={() => dropProject(i)} aria-label="Cerrar proyecto" title="Cerrar proyecto">×</button>
          <div class="project-chips">
            {#if kitBadges[p.path]?.whatsapp}
              <span
                class="project-kit wa"
                title="Consume el motor de WhatsApp (Kit Whatsapp)"
                aria-label="Usa Kit Whatsapp"
              >WA</span>
            {/if}
            {#if kitBadges[p.path]?.d1}
              <span
                class="project-kit d1"
                title="Consume Kit D1 (módulo syncengine o D1 de Flutter)"
                aria-label="Usa Kit D1"
              >D1</span>
            {/if}
            <button
              class="project-repo"
              class:github={repoBadges[p.path]?.isGitHub}
              title={repoBadges[p.path]?.webUrl ? `Abrir ${repoBadges[p.path].webUrl}` : (repoBadges[p.path]?.remoteUrl || 'Solo local, sin repositorio remoto')}
              aria-label="Estado del repositorio"
              onclick={(e) => {
                e.stopPropagation()
                if (repoBadges[p.path]?.webUrl) openExternal(repoBadges[p.path].webUrl).catch(() => {})
              }}
            >{repoBadges[p.path]?.isGitHub ? 'GitHub' : repoBadges[p.path]?.isRepo ? 'Remoto' : 'Local'}</button>
            <button
              class="project-auto"
              class:on={autoStates[p.path]?.enabled}
              disabled={autoStates[p.path]?.busy}
              aria-pressed={!!autoStates[p.path]?.enabled}
              title={autoStates[p.path]?.enabled ? 'Auto-commit activo: desactivar' : 'Activar auto-commit al estar inactivo'}
              aria-label="Auto-commit"
              onclick={(e) => { e.stopPropagation(); toggleAutoFor(p.path) }}
            >Auto</button>
          </div>
        </div>
      {/each}
    </div>
    {#if vibeSide.length}
      <div class="section-title"><span>VIBE CODING</span></div>
      <div class="vibe-grid">
        {#each vibeSide as tool (tool.key)}
          <button
            class="vibe-card"
            onclick={() => launchVibe(tool)}
            aria-label={`Abrir ${tool.title} en el proyecto activo`}
          >
            <span class="vibe-name">{tool.title}</span>
            <span class="vibe-tip" role="tooltip">
              <span class="vibe-tip-title">{tool.title}</span>
              <span class="vibe-tip-path">{tool.path}</span>
              <span class="vibe-tip-hint">Clic para abrir otra instancia en el proyecto activo</span>
            </span>
          </button>
        {/each}
      </div>
    {/if}
    <div class="sidebar-foot">
      <button class="theme-btn" onclick={() => (ifaceOpen = true)}>
        <span>▦</span><span class="theme-btn-text">Interfaz</span>
      </button>
      <button class="theme-btn" onclick={openOptions}>
        <span>⚙</span><span class="theme-btn-text">Opciones</span>
      </button>
      <button class="theme-btn" onclick={() => (gitSettingsOpen = true)}>
        <span>⎇</span><span class="theme-btn-text">Ajustes de Git</span>
      </button>
      <button class="theme-btn" onclick={() => (androidOpen = true)}>
        <span>⌁</span><span class="theme-btn-text">Android</span>
      </button>
      <button class="theme-btn" onclick={() => (kitD1Open = true)}>
        <span>◫</span><span class="theme-btn-text">Kit D1</span>
      </button>
    </div>
  </aside>

  <main class="main">
    {#if lastError}<div class="debug-line">{lastError}</div>{/if}
    {#if wifiDevices.length}
      <button class="wifi-banner" onclick={() => (androidOpen = true)}
              title="Abrir el panel Android para gestionar la conexión">
        <span class="wifi-dot"></span>
        <span>
          <b>Android por Wi-Fi conectado</b>
          <small>{wifiDevices.map((d) => d.serial).join(' · ')}</small>
        </span>
        <span class="wifi-open">Gestionar →</span>
      </button>
    {/if}
    <section class="content">
      <div class="cards-area" class:dragging={splitDrag} style={`--term-pct: ${termPct}%`}>
        <div class="cards">
          {#each menu.filter((m) => m.section !== 'CFG') as item}
            <Card {item} accent={cardAccent(item)} onOpen={() => openTask(item)} />
          {/each}
        </div>

        <button
          type="button"
          class="term-splitter"
          class:dragging={splitDrag}
          aria-label={`Ajustar el alto del terminal (${termPct}%). Flechas arriba/abajo, Inicio para 60%`}
          title="Arrastra para ajustar el alto del terminal"
          onpointerdown={splitDown}
          onkeydown={splitKey}
        ></button>

        <div class="terminal-panel">
          {#if visibleTabs.length}
            <div class="term-tabs" bind:this={tabsEl}>
              {#each visibleTabs as tab (tab.key)}
                <div
                  class="term-tab"
                  class:active={tab.key === activeKey}
                  class:dragging={dragKey === tab.key}
                  role="tab"
                  tabindex="0"
                  data-key={tab.key}
                  title={`${tab.project} · arrastra para reordenar`}
                  aria-selected={tab.key === activeKey}
                  onclick={() => tabClick(tab.key)}
                  onkeydown={(e) => e.key === 'Enter' && activate(tab.key)}
                  onpointerdown={(e) => tabPointerDown(e, tab.key)}
                  ondblclick={(e) => {
                    e.stopPropagation()
                    startRename(tab)
                  }}
                  animate:flip={{ duration: 190, easing: cubicOut }}
                >
                  <span class="term-dot" class:dead={tab.exited}></span>
                  {#if renamingKey === tab.key}
                    <input
                      class="term-rename"
                      use:autofocus
                      bind:value={renameDraft}
                      onkeydown={(e) => {
                        if (e.key === 'Enter') {
                          e.preventDefault()
                          commitRename()
                        } else if (e.key === 'Escape') {
                          e.preventDefault()
                          cancelRename()
                        }
                      }}
                      onblur={commitRename}
                      onclick={(e) => e.stopPropagation()}
                      onpointerdown={(e) => e.stopPropagation()}
                    />
                  {:else}
                    <span class="term-label">{tab.label}</span>
                  {/if}
                  <button
                    class="term-close"
                    title="Cerrar pestaña"
                    onclick={(e) => {
                      e.stopPropagation()
                      closeTab(tab.key)
                    }}>×</button>
                </div>
              {/each}
            </div>
          {/if}
          <div class="term-stage" bind:this={termStageEl}>
            {#if searchOpen && activeKey !== null}
              <div class="term-search" onpointerdown={(e) => e.stopPropagation()}>
                <input
                  bind:this={searchInputEl}
                  bind:value={searchQuery}
                  class="term-search-input"
                  type="text"
                  placeholder="Buscar en la terminal"
                  aria-label="Buscar en la terminal"
                  spellcheck="false"
                  oninput={() => runSearch(1)}
                  onkeydown={(e) => {
                    if (e.key === 'Enter') {
                      e.preventDefault()
                      runSearch(e.shiftKey ? -1 : 1)
                    } else if (e.key === 'Escape') {
                      e.preventDefault()
                      closeSearch()
                    }
                  }}
                />
                <span class="term-search-count" aria-live="polite">
                  {searchQuery
                    ? searchInfo.count
                      ? `${searchInfo.index + 1}/${searchInfo.count}`
                      : '0'
                    : ''}
                </span>
                <button class="term-search-btn" title="Anterior (Shift+Enter)" aria-label="Anterior"
                        onclick={() => runSearch(-1)}>↑</button>
                <button class="term-search-btn" title="Siguiente (Enter)" aria-label="Siguiente"
                        onclick={() => runSearch(1)}>↓</button>
                <button class="term-search-btn" title="Cerrar (Esc)" aria-label="Cerrar búsqueda"
                        onclick={closeSearch}>×</button>
              </div>
            {/if}
            {#each tabs as tab (tab.key)}
              <div class="term-host" class:hidden={tab.key !== activeKey} id={`term-${tab.key}`}></div>
            {/each}
            {#if activeKey == null}
              <div class="term-empty">
                <p class="muted">Abre una card para lanzar su tarea en una pestaña ConPTY.</p>
              </div>
            {/if}
          </div>
        </div>
      </div>

      <aside class="right">
        <EyeImage {mood} panel="right" />
        <div class="right-tabs">
          <button class:active={rightTab === 'explorer'} onclick={() => (rightTab = 'explorer')}>Explorador</button>
          <button class:active={rightTab === 'git'} onclick={() => (rightTab = 'git')}>Git</button>
          <button class:active={rightTab === 'log'} onclick={() => (rightTab = 'log')}>Historial</button>
        </div>
        <div class="right-body">
          {#if rightTab === 'explorer'}
            {#key workspace.active}
              <Explorer projectPath={projectPath} />
            {/key}
          {:else if rightTab === 'git'}
            {#key workspace.active}
              <Git projectPath={projectPath} />
            {/key}
          {:else if rightTab === 'log'}
            {#key workspace.active}
              <History projectPath={projectPath} />
            {/key}
          {/if}
        </div>
      </aside>
    </section>
  </main>
</div>

<ToastHost />

{#if subMenu}
  <div class="modal-backdrop" onclick={() => (subMenu = null)} role="presentation">
    <div class="modal wide" onclick={(e) => e.stopPropagation()} role="dialog" aria-label={subMenu.title}>
      <div class="modal-head"><span>{subMenu.title}</span><button onclick={() => (subMenu = null)}>×</button></div>
      {#if subMenu.portable}
        <label class="sub-opt">
          <span class="sub-opt-text">
            <span class="sub-opt-title">Incluir portable</span>
            <span class="sub-opt-desc">
              Añade el .exe portable (se ejecuta sin instalar) a los artefactos.
            </span>
          </span>
          <input
            type="checkbox"
            class="sub-switch"
            bind:checked={releasePortable}
            onchange={togglePortable}
          />
        </label>
      {/if}
      <div class="sub-grid">
        {#each subItems as sub}
          <button class="sub-card" onclick={() => pickSubcard(sub)} title={`${sub.label} — ${sub.description}`}>
            <span class="sub-icon">{@html svg(sub.icon, 18)}</span>
            <span class="sub-text">
              <span class="sub-label">{sub.label}</span>
              <span class="sub-desc">{sub.description}</span>
            </span>
          </button>
        {/each}
      </div>
    </div>
  </div>
{/if}

{#if cleanupOpen}
  <div class="modal-backdrop" onclick={() => (cleanupOpen = false)} role="presentation">
    <div class="modal wide" onclick={(e) => e.stopPropagation()} role="dialog" aria-label="Elegir qué borrar">
      <div class="modal-head"><span>Elegir qué borrar</span><button onclick={() => (cleanupOpen = false)}>×</button></div>
      {#if cleanupBusy && !cleanupItems.length}
        <p class="cleanup-empty">Calculando tamaños…</p>
      {:else if !cleanupItems.length}
        <p class="cleanup-empty">No hay nada que borrar: no existe ningún directorio de build.</p>
      {:else}
        <p class="cleanup-hint">Marca lo que quieras eliminar. Los elementos <b>deps</b> tardan en reinstalarse.</p>
        <div class="cleanup-list">
          {#each cleanupItems as item (item.path)}
            <label class="cleanup-row">
              <input type="checkbox" checked={!!cleanupSelected[item.path]} onchange={() => toggleCleanup(item.path)} />
              <span class="cleanup-label">{item.label}</span>
              <span class="cleanup-size">{item.size}</span>
              {#if item.deps}<span class="cleanup-badge">deps</span>{/if}
            </label>
          {/each}
        </div>
      {/if}
      {#if cleanupResult}
        <div class="cleanup-result">
          <div>Liberado: <b>{cleanupResult.freed_label}</b></div>
          {#if cleanupResult.errors.length}
            <ul class="cleanup-errors">
              {#each cleanupResult.errors as err}<li>{err}</li>{/each}
            </ul>
          {/if}
        </div>
      {/if}
      <div class="modal-actions">
        <button onclick={() => (cleanupOpen = false)}>Cerrar</button>
        <button class="btn-primary" disabled={cleanupBusy || selectedCount() === 0} onclick={confirmCleanup}>
          {cleanupBusy ? 'Borrando…' : `Borrar (${selectedCount()})`}
        </button>
      </div>
    </div>
  </div>
{/if}

{#if ifaceOpen}
  <InterfacePanel onClose={closeInterface} onPreview={previewInterface}
                  cardColor={cardColor}
                  mode={themeMode} onmode={pickThemeMode}
                  onbackground={(info) => {
                    background = info
                    if (variant) applyBackground(variant)
                  }} />
{/if}

{#if androidOpen}
  <AndroidPanel onClose={() => (androidOpen = false)} />
{/if}

{#if gitSettingsOpen}
  <GitSettings onClose={() => (gitSettingsOpen = false)} />
{/if}

{#if kitD1Open}
  <KitD1Panel onClose={() => (kitD1Open = false)} onRun={runKitD1} />
{/if}

{#if versionOpen}
  <Version onClose={() => (versionOpen = false)} />
{/if}

{#if optionsOpen}
  <div class="modal-backdrop" onclick={() => (optionsOpen = false)} role="presentation">
    <div class="modal options" onclick={(e) => e.stopPropagation()} role="dialog" aria-label="Opciones">
      <div class="modal-head"><span>Opciones</span><button onclick={() => (optionsOpen = false)}>×</button></div>

      <div class="opt-grid">
        {#if cfgTools.length}
          <section class="opt-card" style="--opt-accent: var(--accent)">
            <h3 class="opt-card-title">Herramientas</h3>
            <div class="opt-tools">
              {#each cfgTools as tool}
                <button class="opt-tool" onclick={() => launchCfgTool(tool)} title={tool.description}>
                  <span class="opt-tool-ico">{@html svg(tool.icon, 17)}</span>
                  <span class="opt-tool-text">
                    <span class="opt-tool-label">{tool.label}</span>
                    <span class="opt-tool-desc">{tool.description}</span>
                  </span>
                  <span class="opt-tool-arrow">›</span>
                </button>
              {/each}
            </div>
          </section>
        {/if}

        <section class="opt-card" style="--opt-accent: var(--brand)">
          <h3 class="opt-card-title">General</h3>
          <label class="opt-check">
            <input type="checkbox" bind:checked={settings.open_output_dir} />
            <span>Abrir la carpeta de salida al terminar un build</span>
          </label>
          <label class="opt-check">
            <input type="checkbox" bind:checked={settings.close_tab_on_build_end} />
            <span>Cerrar la pestaña del terminal al terminar un build</span>
          </label>
          <label class="opt-check">
            <input type="checkbox" bind:checked={settings.android_require_device} />
            <span>Exigir un dispositivo Android para las tareas de desarrollo</span>
          </label>
          <p class="opt-hint">
            Con esto activo, las tareas de desarrollo Android comprueban que haya un
            teléfono o emulador conectado antes de compilar; si no lo hay, se cancelan
            en vez de compilar en balde.
          </p>
          <label class="opt-row">
            <span class="opt-label">Resolución de las capturas Android</span>
            <select class="opt-input" bind:value={settings.android_screenshot_scale}>
              <option value={100}>Original (100 %)</option>
              <option value={75}>75 %</option>
              <option value={50}>50 %</option>
              <option value={25}>25 %</option>
            </select>
          </label>
          <p class="opt-hint">
            La card Captura reduce la imagen a este porcentaje antes de copiarla al
            portapapeles. Menos resolución pesa menos al pegarla en una CLI; 50 %
            suele ser suficiente para leer texto.
          </p>
        </section>

        <section class="opt-card" style="--opt-accent: var(--teal)">
          <h3 class="opt-card-title">Proyecto</h3>
          <p class="opt-hint">
            Acciones que escriben en el proyecto activo. No hace falta pulsar Guardar.
          </p>
          <div class="opt-tools">
            <button
              class="opt-tool"
              onclick={installContextDoc}
              title="Añade a AGENTS.md el bloque que dice a los agentes de IA dónde está Compass Go"
            >
              <span class="opt-tool-ico">{@html svg('compass', 17)}</span>
              <span class="opt-tool-text">
                <span class="opt-tool-label">Instalar contexto IA</span>
                <span class="opt-tool-desc">Añade a AGENTS.md la guía de Compass Go</span>
              </span>
              <span class="opt-tool-arrow">›</span>
            </button>
            <button
              class="opt-tool"
              onclick={writeGitignoreTemplate}
              title="Escribe la plantilla de .gitignore del tipo de proyecto activo"
            >
              <span class="opt-tool-ico">{@html svg('file', 17)}</span>
              <span class="opt-tool-text">
                <span class="opt-tool-label">Plantilla .gitignore</span>
                <span class="opt-tool-desc">Escribe las reglas base del tipo de proyecto</span>
              </span>
              <span class="opt-tool-arrow">›</span>
            </button>
          </div>
        </section>

        {#if vibeTools.length}
          <section class="opt-card opt-vibe" style="--opt-accent: var(--violet)">
            <h3 class="opt-card-title">Vibe Coding</h3>
            <p class="opt-hint">
              Elige qué CLIs aparecen en la card y en el menú contextual de Windows.
            </p>
            <div class="vibe-list">
              {#each vibeTools as tool}
                <label class="vibe-row">
                  <span class="vibe-text">
                    <span class="sound-label">{tool.title}</span>
                    <span class="sound-desc">{tool.found ? tool.path : 'No instalada'}</span>
                  </span>
                  <input
                    type="checkbox"
                    checked={tool.enabled}
                    onchange={(e) => toggleVibeTool(tool.key, e.currentTarget.checked)}
                    aria-label={`Mostrar ${tool.title} en la card Vibe Coding`}
                  />
                </label>
              {/each}
            </div>
            <div class="vibe-actions">
              <button
                class="opt-tool"
                onclick={() => runVibeTask('vibe-setup', 'Instalar CLIs')}
                title="Detecta e instala las CLIs de Vibe Coding que falten"
              >
                <span class="opt-tool-ico">{@html svg('install', 17)}</span>
                <span class="opt-tool-text">
                  <span class="opt-tool-label">Instalar faltantes</span>
                  <span class="opt-tool-desc">Detecta e instala las CLIs que falten</span>
                </span>
                <span class="opt-tool-arrow">›</span>
              </button>
            </div>
          </section>
        {/if}

        {#if soundCatalog}
          <section class="opt-card opt-sounds" style="--opt-accent: var(--red)">
            <h3 class="opt-card-title">Sonidos</h3>
            <p class="opt-hint">
              Elige cómo anunciar cada evento. La voz dice la frase entre comillas; usa ▶ para escucharla antes de guardar.
            </p>
            <div class="sound-list">
              {#each soundCatalog.events as ev}
                <div class="sound-row">
                  <div class="sound-text">
                    <span class="sound-label">{ev.label}</span>
                    <span class="sound-desc">{ev.description}</span>
                    {#if ev.phrase}<span class="sound-phrase">«{ev.phrase}»</span>{/if}
                  </div>
                  <select
                    class="opt-input sound-select"
                    value={presetFor(ev)}
                    onchange={(e) => setPreset(ev, e.currentTarget.value)}
                    aria-label={`Sonido para ${ev.label}`}
                  >
                    {#each soundCatalog.presets as p}
                      <option value={p.id} title={p.description}>{p.name}</option>
                    {/each}
                  </select>
                  <button
                    type="button"
                    class="sound-preview"
                    onclick={() => previewEvent(ev)}
                    title="Escuchar"
                    aria-label={`Escuchar ${ev.label}`}
                  >▶</button>
                </div>
              {/each}
            </div>
          </section>
        {/if}
      </div>

      <div class="modal-actions">
        <button class="btn-primary" onclick={saveSettings}>Guardar</button>
      </div>
    </div>
  </div>
{/if}

{#if paletteOpen}
  <CommandPalette open={paletteOpen} commands={paletteCommands} onClose={() => (paletteOpen = false)} />
{/if}
