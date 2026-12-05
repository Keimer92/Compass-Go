import { Call, Events } from '@wailsio/runtime'

export interface ProjectInfo { path: string; name: string; type: string }
export interface MenuItemInfo {
  id: string
  // Clave estable del módulo (persistencia de orden, visibilidad y acento).
  key: string
  label: string
  description: string
  icon: string
  color: string
  section: string
  platform: 'windows' | 'android' | 'general'
}
export interface WorkspaceInfo { projects: ProjectInfo[]; active: number }
export interface ProjectRepo {
  path: string
  isRepo: boolean
  isGitHub: boolean
  webUrl: string
  remoteUrl: string
}
export const projectRepos = () => call<ProjectRepo[]>(M('ProjectRepos'))
// Core kits que consume cada proyecto (insignias de su tarjeta).
export interface ProjectKitInfo { path: string; whatsapp: boolean; d1: boolean }
export const projectKits = () => call<ProjectKitInfo[]>(M('ProjectKits'))

const call = <T>(method: string, ...args: any[]): Promise<T> =>
  Call.ByName(method, ...args) as unknown as Promise<T>

const M = (name: string) => `compass/internal/webui.Bridge.${name}`

export const getWorkspace = () => call<WorkspaceInfo>(M('GetWorkspace'))
export const selectProject = (i: number) => call<WorkspaceInfo>(M('SelectProject'), i)
export const removeProject = (i: number) => call<WorkspaceInfo>(M('RemoveProject'), i)
export const pickProject = () => call<WorkspaceInfo>(M('PickProject'))
export const getMenu = () => call<MenuItemInfo[]>(M('GetMenu'))
export const runTask = (id: string) => call<string>(M('RunTask'), id)
export interface Subcard { task: string; label: string; description: string; icon: string }
export const subcards = (id: string) => call<Subcard[]>(M('Subcards'), id)
export const getExePath = () => call<string>(M('ExePath'))
export const taskScript = (task: string) => call<string>(M('TaskScript'), task)
// Toggle "Incluir portable" del modal Win Release. Viaja al proceso de la
// tarea como `--portable`; por defecto el release deja solo el instalador.
export const setReleasePortable = (on: boolean) => call<void>(M('SetReleasePortable'), on)
export const getDebug = () => call<Record<string, any>>(M('GetDebug'))

export interface PtyData { id: string; data: string }
export const onPtyData = (cb: (d: PtyData) => void) => Events.On('pty:data', (e: any) => cb(e.data))
export const onPtyExit = (cb: (d: any) => void) => Events.On('pty:exit', (e: any) => cb(e.data))
export const onWorkspaceChanged = (cb: () => void) => Events.On('workspace:changed', () => cb())
export const openTerminal = (id: string, label: string, script: string, rows: number, cols: number) =>
  call<string>(M('OpenTerminal'), id, label, script, rows, cols)
export const writeTerminal = (id: string, data: string) => call<void>(M('WriteTerminal'), id, data)
export const resizeTerminal = (id: string, cols: number, rows: number) =>
  call<void>(M('ResizeTerminal'), id, cols, rows)
export const closeTerminal = (id: string) => call<void>(M('CloseTerminal'), id)
export interface TerminalInfo { id: string; label: string; project: string; exited: boolean; output: string }
export const listTerminals = () => call<TerminalInfo[]>(M('ListTerminals'))
export const focusWindow = () => call<void>(M('FocusWindow'))

export type ThemeMode = 'system' | 'light' | 'dark'

export interface ThemeColors {
  bg: string
  panel: string
  sidebar: string
  text: string
  muted: string
  border: string
  brand: string
  accent: string
  // accent_solid es el relleno vivo del acento (botones) y no se oscurece en
  // modo claro; on_accent es el texto que va encima.
  accent_solid: string
  on_accent: string
  success: string
  info: string
  warning: string
  danger: string
  violet: string
  teal: string
  dev: string
  mnt: string
  cfg: string
  hover_bg: string
  cards: Record<string, string>
}

export interface ThemeInfo {
  name: string
  mode: ThemeMode
  dark: ThemeColors
  light: ThemeColors
}

export const getTheme = () => call<ThemeInfo>(M('GetTheme'))
export const setThemeMode = (mode: ThemeMode) => call<ThemeInfo>(M('SetThemeMode'), mode)
// Acento global sin guardar: el modal de Interfaz lo previsualiza al mover el color.
export const themePreview = (accent: string) => call<ThemeInfo>(M('ThemePreview'), accent)
// Pinta el fondo nativo de la ventana al cambiar de modo.
export const setWindowBackground = (hex: string) => call<void>(M('SetWindowBackground'), hex)
// Hace parpadear el icono en la barra de tareas si la ventana no tiene foco.
export const notifyAttention = () => call<void>(M('NotifyAttention'))

export interface Settings {
  open_output_dir: boolean
  close_tab_on_build_end: boolean
  openrouter_endpoint: string
  openrouter_model: string
  openrouter_api_key: string
  // Reglas extra de .gitignore generadas con OpenRouter (opt-in).
  ai_gitignore: boolean
  // Exige un teléfono o emulador conectado antes de las tareas de desarrollo
  // Android (activado por defecto).
  android_require_device: boolean
  // Porcentaje de la resolución original que conservan las capturas Android
  // (100 = sin reescalar). 100, 75, 50 o 25.
  android_screenshot_scale: number
  auto_commit_idle_min: number
  sound_presets: Record<string, string>
  terminal_panel_pct: number
  vibe_disabled: string[]
  // Acento global #rrggbb; vacío = naranja de fábrica.
  accent_color: string
  // Fondo de la ventana: ruta copiada a Compass, alcance e intensidad.
  background_path: string
  background_scope: 'none' | 'window' | 'center' | 'sides'
  background_strength: number
  background_blur: number
  // Modo de tema (system/light/dark) y personalización de la interfaz.
  theme_mode: ThemeMode
  card_hidden: string[]
  card_order: string[]
  card_size: 'compact' | 'cozy' | 'large'
  card_accents: Record<string, string>
  sidebar_width: number
  right_width: number
}

export interface ModuleInfo {
  key: string
  label: string
  description: string
  icon: string
  section: string
  hidden: boolean
}

export const getModules = () => call<ModuleInfo[]>(M('GetModules'))

export const getSettings = () => call<Settings>(M('GetSettings'))
export const setSettings = (s: Settings) => call<void>(M('SetSettings'), s)

// Bloque de contexto para agentes de IA (AGENTS.md del proyecto activo).
export const contextDocInstall = () => call<string>(M('ContextDoc'), true)
export const contextDocUninstall = () => call<string>(M('ContextDoc'), false)

export interface SoundEventInfo {
  id: string
  label: string
  description: string
  phrase: string
  default_preset: string
}
export interface SoundPresetInfo { id: string; name: string; description: string }
export interface SoundCatalog { events: SoundEventInfo[]; presets: SoundPresetInfo[] }

export const getSoundCatalog = () => call<SoundCatalog>(M('GetSoundCatalog'))
export const previewSound = (event: string, preset: string) =>
  call<void>(M('PreviewSound'), event, preset)

export interface VibeToolInfo {
  key: string
  title: string
  path: string
  found: boolean
  enabled: boolean
}
export const getVibeTools = () => call<VibeToolInfo[]>(M('GetVibeTools'))

export interface ModelOption { id: string; name: string; context: number }
export const listModels = () => call<ModelOption[]>(M('ListModels'))
export interface ModelSpeedResult {
  id: string
  name: string
  ms: number
  ok: boolean
  error: string
}
export const testModelSpeeds = (models: ModelOption[], endpoint: string, apiKey: string) =>
  call<ModelSpeedResult[]>(M('TestModelSpeeds'), models, endpoint, apiKey)
export const openRouterKeyConfigured = () => call<boolean>(M('OpenRouterKeyConfigured'))

export interface Change { code: string; path: string; status: string }
export interface FileNode { name: string; path: string; rel: string; isDir: boolean; children?: FileNode[] }

export const gitStatus = () => call<Change[]>(M('GitStatus'))
export const listDir = (dir: string) => call<FileNode[]>(M('ListDir'), dir)
export const fileDelete = (path: string) => call<void>(M('FileDelete'), path)
export const fileRename = (path: string, name: string) => call<string>(M('FileRename'), path, name)
export const fileCopy = (paths: string[], dest: string) => call<void>(M('FileCopy'), paths, dest)

export interface CleanupTarget { label: string; path: string; size: string; deps: boolean }
export interface CleanupPurgeItem { label: string; path: string; freed: number; error: string }
export interface CleanupPurgeResult { freed: number; freed_label: string; items: CleanupPurgeItem[]; errors: string[] }
export const listCleanupCandidates = () => call<CleanupTarget[]>(M('ListCleanupCandidates'))
export const purgeCleanupCandidates = (paths: string[]) => call<CleanupPurgeResult>(M('PurgeCleanupCandidates'), paths)
export const fileMove = (paths: string[], dest: string) => call<void>(M('FileMove'), paths, dest)
export const generateCommit = (dir: string) => call<string>(M('GenerateCommit'), dir)
export const cancelCommit = (dir: string) => call<void>(M('CancelCommit'), dir)
export const commit = (dir: string, message: string) => call<string>(M('Commit'), dir, message)

// .gitignore con IA: el preview no toca el disco; Aplicar escribe el contenido
// revisado y deja una copia en .gitignore.bak.
export interface GitignoreRejected { rule: string; reason: string }
export interface GitignorePreview {
  existing: string
  proposed: string
  added: string[]
  rejected: GitignoreRejected[]
  model: string
}
export const previewGitignoreAI = () => call<GitignorePreview>(M('PreviewGitignoreAI'))
export const applyGitignoreAI = (content: string) => call<void>(M('ApplyGitignoreAI'), content)
export const cancelGitignoreAI = () => call<void>(M('CancelGitignoreAI'))
// Escribe la plantilla del tipo de proyecto sin IA (sustituye al antiguo
// "Add gitignore" del menú contextual del Explorador).
export const ensureGitignore = () => call<string>(M('EnsureGitignore'))

export interface CommitEntry { hash: string; short: string; author: string; date: string; subject: string }
export const gitLog = () => call<CommitEntry[]>(M('GitLog'))
export const gitBranch = () => call<string>(M('GitBranch'))

export interface GitInfo {
  isRepo: boolean
  hasCommits: boolean
  branch: string
  upstream: string
  remoteUrl: string
  webUrl: string
  isGitHub: boolean
  ahead: number
  behind: number
  changes: number
}
export const gitInfo = () => call<GitInfo>(M('GitInfo'))
export const gitPush = () => call<string>(M('GitPush'))
export const gitPull = () => call<string>(M('GitPull'))
export const gitSetRemote = (url: string) => call<string>(M('GitSetRemote'), url)
export const gitInitRepo = () => call<string>(M('GitInitRepo'))

export interface RemoteStatus {
  state: 'ok' | 'empty' | 'missing' | 'unverifiable' | 'auth' | 'unreachable' | 'none' | 'error'
  detail: string
  url: string
}
export interface GhInfo {
  available: boolean
  account: string
}
// Sin url comprueba 'origin'; con url, el candidato del asistente.
export const gitRemoteStatus = (url = '') => call<RemoteStatus>(M('GitRemoteStatus'), url)
export const gitGhInfo = () => call<GhInfo>(M('GitGhInfo'))
export const gitCreateRemote = (name: string, isPrivate: boolean) =>
  call<string>(M('GitCreateRemote'), name, isPrivate)
export const openExternal = (url: string) => call<void>(M('OpenExternal'), url)

export interface AutoCommitState {
  enabled: boolean
  idleMin: number
  pending: boolean
  idleSec: number
  busy: boolean
  lastMsg: string
  lastError: string
}
export const setAutoCommit = (enabled: boolean) => call<void>(M('SetAutoCommit'), enabled)
export const autoCommitStatus = () => call<AutoCommitState>(M('AutoCommitStatus'))
export const setAutoCommitFor = (dir: string, enabled: boolean) =>
  call<void>(M('SetAutoCommitFor'), dir, enabled)
export const autoCommitStatusFor = (dir: string) => call<AutoCommitState>(M('AutoCommitStatusFor'), dir)
export const onAutoCommit = (
  cb: (d: { dir: string; message: string; out: string; ok: boolean; error: string }) => void
) => Events.On('git:auto', (e: any) => cb(e.data))
// Cambio en el arbol de trabajo detectado por fsnotify (al instante).
export interface GitChangedEvent { dir: string; changes: number; conflict: boolean }
export const onGitChanged = (cb: (d: GitChangedEvent) => void) =>
  Events.On('git:changed', (e: any) => cb(e.data))

// Avance de un push: lo emite Go mientras `git push --progress` escribe en
// stderr. `uploaded`/`total` van en bytes (0 si no se pudo calcular el total).
export interface PushProgress {
  dir: string
  stage: 'counting' | 'compressing' | 'writing' | 'resolving' | 'done'
  percent: number
  uploaded: number
  total: number
  speed: number
}
export const onPushProgress = (cb: (p: PushProgress) => void) =>
  Events.On('git:pushprogress', (e: any) => cb(e.data))

export interface CommitFile { path: string; status: string; added: number; removed: number; binary: boolean }
export interface CommitDetail {
  hash: string
  short: string
  author: string
  date: string
  subject: string
  body: string
  files: CommitFile[]
}
export const commitDetail = (hash: string) => call<CommitDetail>(M('CommitDetail'), hash)

// Cuenta de GitHub usada por git (Git Credential Manager). Compass no guarda
// tokens: solo lanza las mismas acciones que `git credential-manager github`.
export const githubAccounts = () => call<string[]>(M('GitHubAccounts'))
export const githubLogin = (username: string) => call<string>(M('GitHubLogin'), username)
export const githubLogout = (account: string) => call<string>(M('GitHubLogout'), account)

// Kit D1: estado del kit global y acciones lanzadas en la ConPTY.
export interface KitD1Instance {
  name: string
  workerName: string
  workerUrl: string
  namespace: string
  keyPrefix: string
  hasPackage: boolean
  hasSchema: boolean
  hasKeys: boolean
  scripts: string[]
  databaseName: string
  databaseId: string
}
// Base D1 de Cloudflare con las métricas de 24 h que muestra el dashboard.
export interface KitD1Database {
  name: string
  id: string
  createdAt: string
  fileSize: number
  instance: string
  worker: string
  missing: boolean
  analytics: boolean
  readQueries: number
  writeQueries: number
  rowsRead: number
  rowsWritten: number
}
export interface KitD1Databases {
  account: string
  databases: KitD1Database[]
  error: string
}
// Clave de conexión de una instancia (el contenido de un archivo .key).
export interface KitD1Key {
  instance: string
  worker: string
  workerUrl: string
  databaseName: string
  key: string
  // 'keys-file' | 'kv' | 'generated' | ''
  source: string
  extra: number
  keyFile: string
  note: string
  error: string
}
export interface KitD1Consumer {
  name: string
  path: string
  version: string
  local: boolean
  engine: 'go' | 'flutter'
}
export interface KitD1Info {
  path: string
  exists: boolean
  goVersion: string
  gitBranch: string
  gitDirty: boolean
  lastTag: string
  instances: KitD1Instance[]
  consumers: KitD1Consumer[]
  error: string
}
export interface KitD1ActionDef {
  id: string
  label: string
  description: string
  needsInstance: boolean
  dangerous: boolean
  group: string
}
export const kitD1Info = () => call<KitD1Info>(M('KitD1Info'))
export const kitD1Whoami = () => call<string>(M('KitD1Whoami'))
export const kitD1Databases = () => call<KitD1Databases>(M('KitD1Databases'))
export const kitD1Actions = () => call<KitD1ActionDef[]>(M('KitD1Actions'))
export const kitD1Keys = () => call<KitD1Key[]>(M('KitD1Keys'))
export const kitD1GenerateKey = (instance: string) =>
  call<KitD1Key>(M('KitD1GenerateKey'), instance)
export const kitD1GenerateAllKeys = () => call<KitD1Key[]>(M('KitD1GenerateAllKeys'))
export const kitD1SetPath = (path: string) => call<KitD1Info>(M('KitD1SetPath'), path)
export const kitD1PickPath = () => call<KitD1Info>(M('KitD1PickPath'))

// Fondo de la ventana: imagen copiada a la carpeta de Compass.
export interface BackgroundInfo {
  src: string
  path: string
  scope: 'none' | 'window' | 'center' | 'sides'
  strength: number
  blur: number
  error?: string
}
export const backgroundImage = () => call<BackgroundInfo>(M('BackgroundImage'))
export const pickBackground = () => call<BackgroundInfo>(M('PickBackground'))
export const resetBackground = () => call<BackgroundInfo>(M('ResetBackground'))

// Ojos de los paneles laterales: imagen embebida o archivo elegido por panel.
export interface EyeImageInfo {
  panel: 'left' | 'right'
  src: string
  path: string
  default: boolean
  error?: string
}
export const eyeImage = (panel: 'left' | 'right') => call<EyeImageInfo>(M('EyeImage'), panel)
export const pickEyeImage = (panel: 'left' | 'right') =>
  call<EyeImageInfo>(M('PickEyeImage'), panel)
export const resetEyeImage = (panel: 'left' | 'right') =>
  call<EyeImageInfo>(M('ResetEyeImage'), panel)
export const kitD1Script = (action: string, instance: string, arg: string) =>
  call<string>(M('KitD1Script'), action, instance, arg)
export const gitSync = () => call<string>(M('GitSync'))

// Versionador: la card "Version" abre un modal GUI en vez de una ConPTY.
export interface VersionFileInfo {
  path: string
  current: string
  missing: boolean
  code: number
  hasCode: boolean
}
export interface VersionPlanInfo {
  type: string
  files: VersionFileInfo[]
  omitted: string[]
}
export interface VersionResult {
  version: string
  files: number
  added: number
  notes: string[]
  changelog: string
}
export const versionInfo = () => call<VersionPlanInfo>(M('VersionInfo'))
export const applyVersion = (version: string) => call<VersionResult>(M('ApplyVersion'), version)

// Captura de pantalla Android: la card "Captura" no abre ConPTY, deja la imagen
// en el portapapeles de Windows.
export interface ScreenshotInfo {
  device: string
  width: number
  height: number
  bytes: number
  path: string
}
export const takeAndroidScreenshot = () => call<ScreenshotInfo>(M('TakeAndroidScreenshot'))

// Desarrollo Android por Wi-Fi: adb trata igual un telefono USB y uno TCP,
// asi que instalar, capturas y tareas de desarrollo funcionan sin cambios.
export interface AndroidDevice {
  serial: string
  state: string
  model: string
  product: string
  transport: 'usb' | 'wifi' | 'emulator'
}
export interface AndroidWifiResult {
  address: string
  message: string
}
export interface AndroidMdnsService {
  name: string
  type: 'pairing' | 'connect'
  address: string
}
export const androidDevices = async () => {
  const devices = await call<AndroidDevice[] | null>(M('AndroidDevices'))
  return Array.isArray(devices) ? devices : []
}
export const androidWifiDiscover = async () => {
  const services = await call<AndroidMdnsService[] | null>(M('AndroidWifiDiscover'))
  return Array.isArray(services) ? services : []
}
export const androidWifiPair = (host: string, port: number, code: string) =>
  call<string>(M('AndroidWifiPair'), host, port, code)
export const androidWifiConnect = (address: string) => call<string>(M('AndroidWifiConnect'), address)
export const androidWifiDisconnect = (address: string) => call<string>(M('AndroidWifiDisconnect'), address)
export const androidWifiEnable = (serial: string) => call<AndroidWifiResult>(M('AndroidWifiEnable'), serial)
export const androidAdbRestart = () => call<string>(M('AndroidAdbRestart'))
