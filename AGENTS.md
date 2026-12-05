# Compass Go — Guía para agentes y desarrolladores

## ¿Qué es?

`Compass Go` es el **port a Go** de *Compass* (originalmente en Rust): una
**GUI de escritorio para Windows** (Wails v3 + Svelte 5) que automatiza tareas
de desarrollo, compilación y configuración para proyectos **Flutter (Dart)**,
**Kotlin Multiplatform (Compose)**, **Go + Wails v3**, **Tauri v2**, **Go puro**,
**Python** y los **corekits** compartidos (**motor de WhatsApp** y
**Cloudflare D1**). Detecta el tipo de proyecto y adapta comandos, rutas y
menús.

Además del menú, es un **contenedor de terminal propio**: cada card abre una
pestaña **ConPTY** (PowerShell) dentro de la misma ventana de Compass en lugar
de lanzar consolas externas, y la salida se pinta con **xterm.js** en el
frontend. También registra en Windows el **menú contextual Compass** y la
cascada **Vibe Coding**.

El producto se distribuye como `compass-go.exe` (construido desde
`cmd/compass-web`) y con un instalador Inno Setup 7 autónomo
(`dist/CompassGo-Setup.exe`).

## Contrato de versionado (obligatorio para todo proyecto derivado)

> Esta sección es la referencia que debe leer **cualquier agente de IA** que
> tome Compass Go como base para crear o mantener otro proyecto. El contrato no
> es una recomendación: es un requisito de compatibilidad.

**Todo programa que se desarrolle tomando Compass Go como referencia debe usar
este mismo sistema de versionado.** Si Compass no puede versionarlo sin tocar
código, el proyecto está mal montado.

1. **Marcador de versión obligatorio por tipo de proyecto.** El archivo de la
   tabla de [Regla para proyectos nuevos](#regla-para-proyectos-nuevos-según-compass-go)
   debe existir con un valor literal actualizable por regex. Nada de versiones
   calculadas en tiempo de build, en variables de entorno ni en un `git tag`
   como única fuente: la versión vive **en el archivo** y se edita en sitio.
2. **El `CHANGELOG.md` lo escribe Compass, no el agente.** Va en la raíz del
   proyecto, con una sección `## [x.y.z] - YYYY-MM-DD` por versión y los commits
   desde el versionado anterior agrupados por tipo (`### ✨ Añadido`,
   `### 🐛 Corregido`, …). No se inventa otro formato,
   no se versiona a mano y no se añade un generador propio (changesets,
   semantic-release, `standard-version`, etc.): chocaría con la sección que
   inserta Compass.
3. **Un solo camino de versionado.** El bump se hace con la card **Version** de
   Compass o con `compass-go --task version`. Cualquier otro mecanismo (scripts
   `version.sh`, plugins de Gradle, `npm version`) queda descartado como fuente
   de verdad porque deja los archivos sincronizados a medias.
4. **Conventional Commits en el idioma del proyecto.** El changelog agrupa por
   `feat`, `fix`, `perf`, `refactor`, `docs`, `test`, `build`, `ci`, `style`,
   `chore` y `revert`. Un asunto sin prefijo cae en `Otros`, así que un proyecto
   derivado que no siga la convención produce un changelog pobre.
5. **El agente no reescribe el historial del changelog.** Si una sección ya
   existe, se deja tal cual; si hay que corregirla, se edita el texto a mano o
   se vuelve a versionar el mismo número (Compass reemplaza esa sección).

Cómo verificarlo antes de dar un proyecto por terminado:

- `compass-go --task version` (o la card Version) lista al menos un archivo con
  versión y aplica el cambio sin errores.
- Tras el bump aparece `CHANGELOG.md` con la sección nueva y la fecha.
- Un segundo bump no duplica secciones ni repite commits.

## Requisitos

| Requisito | Para qué | Cómo |
|-----------|----------|------|
| **Go** (toolchain reciente; `go.mod` declara `go 1.26.0`) | compilar | https://go.dev/dl/ |
| **Windows** | toda la shell/registro/ConPTY es específica de Windows | — |
| **PowerShell** | menú contextual y varias tareas lo invocan | viene con Windows |
| **go-winres** *(opcional)* | embeber icono + versión + manifest en el `.exe` | `go install github.com/tc-hib/go-winres@latest` |
| **Inno Setup 7** (necesario para `install.bat` / `dist.bat` y los instaladores generados) | empaquetar con `ISCC.exe` | https://jrsoftware.org/isinfo.php |

Si `go-winres` no está instalado, `install.bat` / `dist.bat` compilan igualmente
pero **sin** los recursos de Windows embebidos (el icono del `.exe` será el
genérico).

## Estructura del repositorio

```
Compass Go/
├─ CHANGELOG.md               # historial de versiones (lo mantiene el versionador)
├─ cmd/compass-web/main.go    # entrypoint GUI (Wails v3): flags, dispatch --task, IPC
├─ cmd/compass-web/frontend/dist/  # bundle Svelte embebido con //go:embed
├─ frontend/                  # proyecto Svelte 5 + Vite + TS (fuente de la UI)
│  └─ src/
│     ├─ App.svelte           # layout: sidebar, cards, pestañas ConPTY, paneles
│     ├─ components/          # Card, Explorer (git status + árbol), Git (panel VSCode), History
│     └─ lib/bridge.ts        # Call.ByName + suscripción a eventos pty:*/workspace:changed
├─ internal/
│  ├─ webui/                  # puente Go↔JS: Bridge, terminal, menú, temas, git
│  ├─ menu/                   # modelo de las cards (MenuItem, Label, Icon, Section, SubItem)
│  ├─ container/              # contenedor ConPTY: sesión, scrollback, parser vt10x
│  ├─ tasks/                  # ejecutores por plataforma + menús contextuales Windows + global tasks
│  │  ├─ assets/              # plantillas de instalador (.iss) y PowerShell del asistente
│  │  └─ inno.go              # ISCC, iconos, imágenes del asistente y render compartido
│  ├─ theme/                  # paleta única + variante clara
│  ├─ settings/               # opciones globales persistidas (settings.json)
│  ├─ sound/                  # aviso sonoro de fin de build (Beep de kernel32)
│  ├─ project/                # detección de tipo de proyecto
│  ├─ shell/                  # envoltorio PowerShell / cmd
│  ├─ workspace/              # lista de proyectos abiertos + IPC multi-proyecto
│  ├─ lock/                   # instancia única por proyecto (LockFileEx, Windows)
│  ├─ window/                 # trae al frente la ventana de otra instancia abierta
│  ├─ console/                # Ctrl-C handler y bloqueo de cierre (Windows)
│  ├─ prompts/  ui/           # prompts y helpers de UI
├─ assets/icon/               # CompassGo.ico, VibeCoding.ico, Git.ico (mismos nombres, contenido reemplazable)
├─ packaging/                 # plantilla del instalador Inno 7 + generadores de iconos
│  ├─ installer.iss           #   asistente Inno 7 (icono, tres tareas, ejecutar al final)
│  ├─ make_icons.ps1          #   convierte un .png en .ico multi-tamano (16..256)
│  └─ make_wizard_images.ps1  #   imágenes del asistente 164x314 y 55x55 desde el .ico
├─ dist/                      # GENERADO por dist.bat (payload/ + CompassGo-Setup.exe); desechable
├─ dev.bat                    # Vite en 2º plano (HMR de UI) + dev-run.ps1 (Go)
├─ dev-run.ps1                # compila/arranca el backend y reinicia al guardar Go (R/Q)
├─ frontend/dev-vite.bat      # arranca Vite con salida a %LOCALAPPDATA%\compass\vite-dev.log
├─ dev-reset.ps1              # cierra la sesión de desarrollo anterior al relanzar dev.bat
├─ install.bat                # dist.bat + instalación silenciosa con el Setup
├─ dist.bat                   # compilar (frontend + Go) y empaquetar el instalador en dist/
├─ uninstall.bat              # desinstalar de la máquina (usa Uninstall.exe si existe)
├─ go-winres.json             # metadatos del .exe (nombre "Compass Go")
├─ Kit-Whatsapp/              # motor de WhatsApp canónico (engine.js, bundle.mjs)
│  ├─ whatsapp-engine-bundle/ #   bundle de ncc para Go/Wails
│  └─ single/                 #   bundle autocontenido para Flutter
├─ Kit-D1/                    # stack de sincronización Cloudflare D1 (subtree)
│  ├─ go/syncengine/          #   módulo Go reutilizable
│  ├─ protocol/fixtures/      #   fixture canónico del contrato wire
│  └─ worker/instances/       #   instancias del Worker por proyecto
├─ PLAN_SVELTE.md             # estado y plan de la migración a la GUI web
└─ PLAN.md                    # plan de migración original
```

Módulo Go: `compass` (imports `compass/internal/...`).

## Scripts `.bat` (Windows) — uso

Hay **cuatro scripts**, separados por velocidad de uso: `dev.bat` compila y
abre la app en modo desarrollo con HMR (Vite); `install.bat` compila y
genera el instalador, y lo ejecuta en silencio para instalar todo en la
máquina (el ciclo corto de desarrollo); `dist.bat` compila y empaqueta el
instalador autónomo en `dist\` (solo para distribuir); `uninstall.bat`
desinstala.

### 1. `install.bat` — compilar + instalar (tipo: *install*)

Llama a `dist.bat --fast` (compila con `go-winres` + `go build` y genera
`dist\CompassGo-Setup.exe` con compresión `zip` sin solid) y después ejecuta ese
Setup con `/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP- /NOCANCEL` (ruta
absoluta) para que el instalador Inno haga la instalación real sin abrir
**ninguna** ventana: binario, iconos, corekits, PATH del usuario, menú
contextual, accesos directos y (best-effort) anclaje a la barra de tareas.
`/S` no sirve: Inno sigue mostrando la ventana de progreso —sin barra de
título, por eso no se podía mover— y los diálogos de error. Al terminar,
`install.bat` define
`COMPASS_WHATSAPP_ENGINE` y configura **Vibe Coding** la primera vez.

```bat
install.bat              # compilar + instalar (sin node.exe; usa Node 20+ del sistema)
install.bat --force      # rehace también la cascada Vibe Coding
install.bat --vibe       # reconfigura Vibe Coding (detecta CLIs que falten)
install.bat --with-node  # vuelve a empaquetar node.exe (sidecar)
```

- **No cierra `compass-go.exe`**: si hay una instancia en ejecución, `install.bat`
  aborta con un aviso para que la cierres tú mismo. Así no se matan las pestañas
  ni las CLIs abiertas dentro de Compass. La comprobación se hace dos veces (al
  empezar y justo antes de instalar, porque `dist.bat` tarda minutos y puedes
  abrir Compass mientras compila).
- **Purga los kits antes de instalar**: `packaging\installer.iss` declara
  `[InstallDelete]`/`[UninstallDelete]` con `filesandordirs` sobre
  `{app}\Kit-D1` y `{app}\Kit-Whatsapp`. Inno sobrescribe pero no borra lo que
  ya no viene en el payload, así que sin esta purga los archivos retirados del
  repo quedarían para siempre en la instalación.
- Al terminar hace `pause` para que el resumen quede a la vista.
- Borra el `dist\CompassGo-Setup.exe` anterior antes de compilar: si el
  empaquetado falla, no se instala un Setup viejo.
- **Requiere Inno Setup 7** (si falta `ISCC.exe`, `install.bat` aborta; se
  instala desde https://jrsoftware.org/isinfo.php).
- En modo silencioso no se ejecuta la app al terminar y el anclaje a la barra
  de tareas suele quedar bloqueado por Windows; ancla a mano desde el menú
  Inicio.
- **Caché de iconos**: al final ejecuta `packaging\refresh_icons.ps1` con
  `-IconPath %BINDIR%\CompassGo.ico` y `-StampPath
  %LOCALAPPDATA%\compass\icon-stamp.txt`. Siempre hace un refresco suave
  (`SHChangeNotify` + `ie4uinit -show`) y guarda el SHA-256 del `.ico` en el
  stamp solo para diagnóstico. **Nunca reinicia Explorer ni borra
  `iconcache_*.db`/`thumbcache_*.db`**: el reinicio interrumpía al usuario a
  mitad de una instalación. Evita que el acceso del escritorio, del menú Inicio
  o el anclado a la barra de tareas siga pintando el icono viejo después de
  cambiar la imagen.
- El menú contextual queda en `HKCU\...\shell\zz_CompassGo`; Vibe Coding en
  `zz_VibeCoding`. La antigua entrada "Add gitignore" (`zz_VibeGitignore`,
  `zz_CompassGitignore`) se elimina en cada instalación: el `.gitignore` se
  gestiona desde la GUI.
- Requiere ejecutarlo **desde la raíz del proyecto** (necesita `go.mod`).

### 2. `dist.bat` — generar el instalador en `dist\` (tipo: *package*)

Compila a `dist\payload\compass-go.exe` (con iconos), copia la plantilla
`packaging\installer.iss` a `dist\installer.iss`, genera las imágenes del
asistente con `packaging\make_wizard_images.ps1` y compila con `ISCC.exe` para
producir `dist\CompassGo-Setup.exe`. `dist\` es solo un área de trabajo
temporal: al terminar ISCC se borran el `.iss`, los `.bmp` y `payload\`, de modo
que `dist\` queda **únicamente** con `CompassGo-Setup.exe` (el instalador lo
lleva todo dentro). Con `--no-installer` sí se conserva `dist\payload` (es el
único artefacto).

Al copiar `Kit-Whatsapp/` al payload se excluyen los artefactos de build del motor
(`node_modules`, `out`, `examples`) y, **por defecto, también `node.exe`**: el
runtime usa el **Node 20+ instalado en el sistema** (PATH) y el bundle ya viaja
compilado. El payload baja a ~13 MB / ~35 archivos y la instalación silenciosa
ronda los 5 s. El instalador además borra esos artefactos y cualquier `node.exe`
de instalaciones anteriores antes de extraer.

Con `--with-node` se vuelve a incluir el sidecar `node.exe` (~70 MB, payload
~83 MB), copiado del Node 20+ que haya en el PATH (el repo ya no guarda uno).
Es la opción para distribuir a terceros que no tengan Node instalado; si no hay
Node en el PATH, `dist.bat` avisa y deja el payload sin sidecar.
En ambos modos los proyectos consumidores resuelven Node en cascada —sidecar si
existe → `node` del PATH— y exigen **Node >= 20** (lo impone Baileys).

El asistente usa Inno Setup 7 (`WizardStyle=modern`) con la marca de Compass Go
(icono del Setup, del desinstalador y de ambos accesos, más imágenes del
asistente generadas del mismo `.ico`) y ofrece, además de la instalación base,
tres tareas **marcadas por defecto**: acceso en el menú Inicio, acceso en el
escritorio y anclaje a la barra de tareas (best-effort: Windows 10 1903+ puede
bloquearlo), además de la casilla **Ejecutar Compass Go** al terminar.

```bat
dist.bat                 # compila + genera dist\CompassGo-Setup.exe (LZMA, sin node.exe)
dist.bat --fast          # compresión zip sin solid: instalador mayor pero mucho más rápido
dist.bat --no-installer  # solo prepara dist\payload (sin Inno)
dist.bat --with-node     # incluye node.exe (sidecar) en el payload
```

- `--fast` (`zip` sin solid) tarda ~40 s y produce ~57 MB; sin él, `lzma2` sólido
  tarda ~3 min y produce ~38 MB. `install.bat` usa siempre `--fast`; para
  distribuir, compila sin el flag.
- El anclaje a la barra de tareas se intenta con
  `Shell.Application.InvokeVerb` desde PowerShell, no con `ExecShell`: si
  Windows no expone el verbo, `ExecShell` cae en el verbo `open` y abriría la
  app durante la instalación.

- Si falta Inno Setup 7, avisa y deja `dist\payload` listo (no es un error para
  `dist.bat`; `install.bat` sí aborta en ese caso).
- Si `ISCC.exe` falla, `dist.bat` termina con código 1 y conserva
  `dist\installer.iss` para diagnosticar.
- Para recompilar el instalador a mano: copiar `packaging\installer.iss` a
  `dist\`, generar las imágenes con
  `powershell -File packaging\make_wizard_images.ps1 -Icon assets\icon\CompassGo.ico -OutWizard dist\installer_wizard.bmp -OutSmall dist\installer_small.bmp`
  y ejecutar desde `dist\` con
  `ISCC.exe /DAppIcon=payload\CompassGo.ico /DWizardImage=installer_wizard.bmp /DWizardSmallImage=installer_small.bmp installer.iss`.
- Requiere ejecutarlo **desde la raíz del proyecto** (necesita `go.mod`).

### 3. `uninstall.bat` — desinstalar de la máquina (tipo: *uninstall*)

Quita los menús contextuales (Compass + `.gitignore` + cascada Vibe Coding)
vía el propio binario (`--task context-menu-uninstall` / `opencode-uninstall`);
si existe `%LOCALAPPDATA%\Programs\Keimer\unins000.exe` ejecuta además el
desinstalador de Inno (`/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP- /NOCANCEL`),
que borra accesos directos, PATH, entradas de
registro y la carpeta de instalación. Después limpia a mano lo que quede
(binario, iconos, corekits, restos en `%USERPROFILE%\.cargo\bin`) y elimina
`COMPASS_WHATSAPP_ENGINE`.

```bat
uninstall.bat
```

- **No** desinstala las CLIs de Vibe Coding que hayas instalado (opencode,
  cline, …); solo limpia las entradas de registro de Compass.
- Refresca la caché de iconos del Explorador con
  `packaging\refresh_icons.ps1` (refresco suave; borra el stamp del icono para
  que la próxima instalación sepa que cambió, sin reiniciar Explorer).

> Nota: `install.bat` / `dist.bat` / `uninstall.bat` son para **desarrollo /
> uso en tu propia máquina**. Para **distribuir** a terceros usa el instalador
> instalador Inno que genera `dist.bat` (`dist\CompassGo-Setup.exe`), que no
> requiere Go ni scripts sueltos.

## Uso del binario (CLI)

```bat
compass-go.exe                      # detecta el proyecto y abre la ventana
compass-go.exe -p "C:\ruta\proyecto"  # abre la ventana sobre una carpeta concreta
compass-go.exe -t windows-dev       # ejecuta una tarea directamente (sin ventana)
compass-go.exe --task context-menu-install
```

> `--pick` y `--trace` pertenecían a la TUI retirada; hoy no están soportados
> por `cmd/compass-web`.

Flags:

| Flag | Alias | Descripción |
|------|-------|-------------|
| `--task` | `-t` | Ejecuta una tarea global directamente (ver abajo) |
| `--path` | `-p` | Ruta del proyecto (autodetecta si se omite) |
| `--pick` | — | Navegador de carpeta para elegir proyecto |
| `--trace`| — | Log de eventos de la TUI |

### Tareas globales (`--task`)

Se ejecutan **antes** de la detección de proyecto y no dependen de un
proyecto concreto:

| Tarea | Qué hace |
|-------|----------|
| `context-menu` | Menú interactivo para instalar/desinstalar menús |
| `context-menu-install` | Registra `zz_CompassGo` (también limpia las claves antiguas `zz_Compass`, `zz_VibeGitignore` y `zz_CompassGitignore`) |
| `context-menu-uninstall` | Quita las claves de Compass (incluye las antiguas `zz_Compass` / `zz_VibeGitignore` / `zz_CompassGitignore`) |
| `context-gitignore` | **Retirada**: el `.gitignore` se gestiona desde Opciones › Proyecto (plantilla base) y desde la card Git (`PreviewGitignoreAI` / `ApplyGitignoreAI`) |
| `vibe-setup` | Configura la cascada Vibe Coding (pregunta por las CLIs que falten) |
| `opencode` | Menú interactivo de OpenCode (Compass ya no toca su configuración) |
| `opencode-install` / `opencode-uninstall` | Alta/baja de la entrada Vibe Coding de OpenCode |
| `cline-install` / `cline-uninstall` | Ídem para Cline |
| `kilo-install` / `kilo-uninstall` | Ídem para Kilo Code |
| `antigravity-install` / `antigravity-uninstall` | Ídem para Antigravity |

### Opciones globales y aviso sonoro

- **Aviso sonoro de fin de build (siempre activo)**: al terminar cualquier
  compilación release (`windows-release`, `android-release`, `android-aab`,
  `windows-build`, …) suena una triada ascendente; si el build falla suenan dos
  tonos graves. Se emite desde `shell.PauseFor` (éxito) y
  `shell.RunBuildAndRevealWithEnv` / `runReleaseMenu` (fallo), usando `Beep` de
  `kernel32` (`internal/sound`), sin WAV ni PowerShell. No se puede desactivar.
- **Cerrar la pestaña al terminar un build (opcional, desactivado por
  defecto)**: en el modal **Opciones** (`Ctrl+O`) hay una casilla que activa la
  cuenta atrás de 10 s y el cierre automático de la pestaña del terminal. Por
  defecto está **desactivada**: `shell.PauseFor` solo imprime "Build completado.
  La pestaña permanece abierta." y no emite `ExitCloseTab`, así que la salida
  queda visible para leerla.
- **Abrir carpeta de salida (opcional)**: en el menú principal, `Ctrl+O` abre
  el modal **Opciones** con la casilla "Abrir la carpeta de salida al terminar
  un build". Se guarda al instante en
  `%LOCALAPPDATA%\compass\settings.json` (`internal/settings`) y afecta a
  `shell.ShowArtifact`, `revealArtifact`, `finishRelease` y al build de
  escritorio de Wails. Desactivada, el artefacto se lista pero el Explorer no
  se abre.

## Subcards con modal GUI y ruta de backups

- **Limpieza selectiva en modal (sin terminal)**: la subcard "Elegir qué borrar"
  de la card Clean (`clean-do-choose`) **no** abre una pestaña ConPTY: abre un
  modal en `frontend/src/App.svelte`. El puente expone
  `Bridge.ListCleanupCandidates()` y `Bridge.PurgeCleanupCandidates(paths)`,
  respaldados por `ListCleanupTargets` / `PurgeCleanupTargets`
  (`internal/tasks/cleanup.go`). La GUI lista los directorios existentes con
  tamaño y marca `deps`, marca los que quiere borrar y confirma; el resultado
  (espacio liberado/errores) se muestra dentro del modal y la lista se refresca.
  **Seguridad**: `ResolveCleanupTargets` valida cada path recibido contra la
  lista dinámica `selectableTargets(ctx)` del proyecto activo (normaliza con
  `filepath.Clean` y compara sin distinción de mayúsculas, propio de Windows);
  un path ajeno/relativo/con `..` rechaza toda la operación (todo-o-nada) y
  nunca se borra un string que venga del frontend. El borrado real comparte
  `purgeWithError` con el CLI. La versión por consola (`chooseAndPurge`) sigue
  disponible vía `--task clean-do-choose`.
- **Destino de backups en Documents**: `defaultBackupRoot`
  (`internal/tasks/environment.go`) apunta por defecto a
  `%USERPROFILE%\Documents\Compass Go\Entorno de Desarrollo` (helper
  `documentsDir()` en `internal/tasks/helpers.go`, con fallback a `$HOME` y, si
  faltan ambos, al antiguo `%LOCALAPPDATA%\compass\env-backup\Backup`). Afecta
  de forma coherente a Backup, Restaurar/Validar y Abrir respaldos. Los scripts
  `.ps1` siguen materializándose en `%LOCALAPPDATA%\compass\env-backup` (área
  de trabajo, no destino). No se migran backups antiguos automáticamente.

### Toggle "Incluir portable" del release de Windows

- **Apagado por defecto**: el modal **Win Release** muestra un interruptor
  encima de las cards cuando el submenú trae release de escritorio
  (`windows-release-*` o `flutter-portable`). Cada vez que se abre se reinicia a
  apagado; encendido, el release deja además el `.exe` portable.
- **Viaja como `--portable`**: la tarea corre en otro proceso
  (`compass-web.exe --task …`), así que `App.svelte` guarda el estado con
  `Bridge.SetReleasePortable(bool)` y `Bridge.TaskScript` añade `'--portable'`
  solo a las tareas `windows-release*`. `main.go` lo lee con
  `flag.Bool("portable", …)` y llama a `tasks.SetIncludePortable`.
- **Qué hace cada tipo**: en Go y Go+Wails, `dropPortable`
  (`internal/tasks/release.go`) quita el `.exe` de la lista de artefactos y lo
  borra de `bin/`, dejando el instalador Inno; si no hay instalador (ISCC falló
  o la variante solo produce el exe) se conserva el exe para no terminar sin
  nada. En Go+Wails **x86** solo existe el portable (`wails3 task build
  ARCH=386`), así que con el toggle apagado esa arquitectura se omite con un
  aviso (afecta a "Todos"). En Flutter el portable es una card aparte
  (`flutter-portable`) y se oculta del modal mientras el toggle está apagado.
- **Consola**: `compass-web.exe --task windows-release-x64` sin `--portable`
  tampoco genera el portable; el flag es la única forma de activarlo.

## Versionador (card Version) y archivos de versión por tipo de proyecto

La card **Version** (`menu.VersionItem`) ya **no abre una pestaña ConPTY**: abre
un modal GUI (`frontend/src/components/Version.svelte`) que lista los archivos
de versión del proyecto, su valor actual y aplica la versión nueva. El puente
expone `Bridge.VersionInfo()` y `Bridge.ApplyVersion(version)`, respaldados por
`tasks.VersionInfo` / `tasks.VersionApply` (`internal/tasks/version.go`).

- **Plan y aplicación separados**: `planVersion(ctx)` valida el proyecto
  (todo-o-nada, sin escribir) y `versionPlan.Apply(newVer)` escribe. La tarea de
  terminal (`VersionBump`, `--task version`) usa exactamente el mismo par, así
  que la GUI y la consola nunca divergen.
- **Validación**: `X.Y.Z` con sufijo opcional (`-pre`, `+build`) en ambos
  caminos (`tasks.ValidVersion`). En Flutter el build number (`+N`) se
  incrementa solo si no se indica uno explícito.
- **Fuente obligatoria vs opcional**: si falta un archivo `srcRequired` el
  versionado aborta; los `srcOptional` que no existen o no tienen marcador se
  omiten y se muestran como "se omiten" en el modal. Un proyecto nunca se queda
  a medias: si algo falla, no se escribe ningún archivo.

### Regla para proyectos nuevos (según Compass Go)

Todo proyecto nuevo **debe** traer, como mínimo, la fuente obligatoria de su
tipo con un marcador de versión literal y actualizable por regex. Los demás
archivos son opcionales: si existen y tienen marcador, se sincronizan. Es el
punto 1 del [Contrato de versionado](#contrato-de-versionado-obligatorio-para-todo-proyecto-derivado)
y aplica también a proyectos existentes que empiecen a usar Compass: si el
marcador no está, se añade al adoptarlo.

El `CHANGELOG.md` no hay que escribirlo a mano ni incluirlo en la plantilla del
proyecto: lo crea el versionador en el primer bump y lo mantiene desde ahí. Si
un proyecto lo tiene escrito a mano con otro formato, se respeta el encabezado
existente y las secciones se insertan antes de la más reciente.

| Tipo | Fuente obligatoria (mínimo) | Marcador esperado |
|---|---|---|
| Flutter | `pubspec.yaml` | `version: 1.2.3+45` (raíz, sin comillas) |
| Go puro | `main.go` (o `version.go`) | `const version = "1.2.3"` |
| Go + Wails v3 | `build/config.yml` y `frontend/package.json` | `info.version: "1.2.3"` y `"version": "1.2.3"` |
| Kotlin | `build.gradle(.kts)` de la raíz o del módulo | `versionName "1.2.3"` + `versionCode N`, o `version = "1.2.3"` |
| Tauri v2 | `package.json` | `"version": "1.2.3"` |
| Python | `pyproject.toml` | `version = "1.2.3"` bajo `[project]` o `[tool.poetry]` |
| Kit WhatsApp (Node) | `package.json` (raíz del kit) | `"version": "1.2.3"` |
| Kit D1 (Node + Go) | `package.json` (raíz del kit) | `"version": "1.2.3"` |

Detalle por tipo (lo que sincroniza además de la fuente obligatoria):

- **Flutter**: `pubspec.yaml` (obligatoria) + `android/app/build.gradle(.kts)`
  (solo si tiene `versionName` **y** `versionCode` literales),
  `ios/Runner/Info.plist`, `ios/Flutter/Info.plist`, `macos/Runner/Info.plist`,
  `windows/runner/Runner.rc` (fallback `VERSION_AS_STRING` /
  `VERSION_AS_NUMBER`; Flutter los sobreescribe en build).
- **Go puro**: un único archivo, `main.go` si existe o `version.go` si no. Si no
  hay `const version`, se inserta después de los imports con un `package`
  deducido de `go.mod` (`applyGoVersion`), sin dejar código inválido.
- **Go + Wails v3**: `go-winres.json`, `frontend/package.json`,
  `build/config.yml`, `build/windows/nsis/project.nsi`,
  `build/windows/info.json`, `build/android/app/build.gradle`,
  `build/ios/Info.plist`, `build/ios/Info.dev.plist`, `build/darwin/Info.plist`,
  `build/darwin/Info.dev.plist`, `build/linux/nfpm/nfpm.yaml`.
  **`main.go` solo se versiona si ya tiene `const version`**; si no, se omite a
  propósito (la versión canónica en Wails vive en `config.yml`/`package.json` y
  un const que nadie lee solo ensucia el código). Esto evita que un `main.go`
  sin const aborte el versionado de todo el proyecto.
- **Kotlin**: `build.gradle(.kts)` en raíz, `app/` y `composeApp/`. Android usa
  `versionName` + `versionCode` literales (sin `versionCode` el archivo se omite,
  no se puede mantener el entero sincronizado). Si el archivo no tiene
  `versionName` pero sí la `version = "x.y.z"` del proyecto Gradle (KMP, desktop,
  librerías), se versiona esa línea con `fmtGradleProject` y no se toca ningún
  `versionCode` ni la versión de los plugins.
- **Python**: solo `pyproject.toml`; con versión dinámica (`dynamic = [...]`) el
  versionador aborta pidiendo actualizarla en el sistema de build.
- **Tauri v2** (`TypeTauri`): `package.json` (obligatoria) +
  `src-tauri/tauri.conf.json`, `src-tauri/Cargo.toml` y cada
  `crates/*/Cargo.toml` (o `src-tauri/crates/*/Cargo.toml`) que exista. El
  `Cargo.lock` lo refresca cargo en el siguiente build. Se detecta por
  `src-tauri/tauri.conf.json` + `src-tauri/Cargo.toml` (un `Cargo.toml` suelto
  no basta). Las tareas delegan en el CLI del proyecto: `npm run tauri dev`,
  `npm run tauri build` (copia los instaladores MSI/NSIS a `bin/` con la
  nomenclatura versionada) y `clean` (`cargo clean` + `dist/`, `src-tauri/gen`,
  `src-tauri/target`, `target`).
- **Kit WhatsApp** (`TypeWhatsappKit`) y **Kit D1** (`TypeKitD1`): se versionan
  por el `package.json` de la raíz del kit (`fmtJSON`, obligatorio). Kit D1 no
  tenía ninguno: se añadió uno mínimo (`private: true`) para que el versionador
  funcione; su código sigue siendo Go + scripts `.mjs` y el tag del módulo
  (`Kit-D1/go/syncengine/vX.Y.Z`) se publica aparte. No se tocan
  `node_modules/` ni los `package.json` de `worker/instances/`.

Notas de implementación que no se deben romper:

- `Runner.rc` se **lee** con `reRCStrVal` (grupo 1 = valor) y se **escribe** con
  `reRCStr` (grupo 1 = prefijo, grupo 2 = cierre). Usar el regex de reemplazo
  para leer devuelve basura (`#define VERSION_AS_STRING "`).
- `info.json` de Wails v3 puede traer solo `file_version` + `ProductVersion` (sin
  `product_version`); basta uno de los tres para considerarlo versionable.
- `build/config.yml` tiene dos claves `version`: la de Wails (`version: '3'`,
  comillas simples, no coincide) y la de la app (`version: "x.y.z"`). Los regex
  solo aceptan comillas dobles, así que se actualiza la correcta.
- La GUI refresca el panel Git con `notifyRepoChanged()` al terminar.

### CHANGELOG.md automático

Cada versionado —GUI (`ApplyVersion`) y terminal (`VersionBump`)— crea o
actualiza `CHANGELOG.md` en la raíz del proyecto (`internal/tasks/changelog.go`).
Va después de escribir la versión: si el changelog falla, la versión ya quedó
aplicada y el error solo aparece como nota/aviso, nunca revierte el bump.

- **Ventana de commits**: `git log <corte>..HEAD`, sin merges. El corte es el
  último commit que tocó los archivos de versión **o** el propio
  `CHANGELOG.md`, así que una sección contiene exactamente lo cambiado desde el
  versionado anterior aunque el auto-commit estuviera desactivado. Si no hay
  historial (o no es un repo git) la sección sale con
  `_Sin commits desde la version anterior._`.
- **Formato Keep a Changelog en español, con emoji por grupo**: cabecera
  `# 📓 Changelog` + párrafo con el nombre del proyecto, secciones
  `## [x.y.z] - YYYY-MM-DD` y grupos `### ✨ Añadido`, `### 🐛 Corregido`,
  `### ♻️ Cambiado`, `### ⚡ Rendimiento`, `### 📝 Documentación`,
  `### ✅ Tests`, `### 📦 Compilación`, `### 🤖 Integración continua`,
  `### 💅 Estilo`, `### 🔧 Mantenimiento`, `### ⏪ Revertido`, `### 🔀 Otros`,
  en ese orden fijo (`changelogGroups`). Los emoji deben ser únicos; hay un test
  (`TestChangelogGroupsHaveEmoji`) que lo verifica.
- **Conventional Commits**: `feat`, `fix`, `perf`, `refactor`, `docs`, `test`,
  `build`, `ci`, `style`, `chore` y `revert` se mapean a su grupo; el `(scope)`
  se pinta en negrita (`- **scope** · texto (\`hash\`)`) y se conserva el hash
  corto. Un asunto sin prefijo cae en `Otros` con el texto tal cual.
- **Inserción**: la sección nueva va antes de la versión más reciente, nunca se
  duplica el encabezado `# Changelog`. Si se versiona dos veces el mismo número,
  la sección existente se reemplaza. El archivo siempre termina en un único
  salto de línea, así que reversionar el mismo contenido no reescribe el archivo
  (`ChangelogResult.Unchanged`).
- **Una línea por commit**: se aplanan los saltos de línea, se corta el cuerpo
  que quedó pegado al asunto tras ` - ` y se limita la viñeta a 110 caracteres
  con `…` (`changelogDesc`). También se limpian los códigos ANSI que arrastran
  algunos mensajes escritos en consola.
- **Sin ruido del auto-commit**: los commits `chore: auto-commit …` (y el
  formato antiguo `chore: cambios automaticos …`) se filtran (`isAutoCommit`)
  porque no describen ningún cambio.
- La GUI muestra el resultado en el modal (`VersionResult.Changelog`) y la
  terminal imprime `[OK] CHANGELOG.md actualizado · N commits`.
- **Sin IA a propósito**: el changelog se construye desde `git log`, no desde
  OpenRouter. Es determinista (el mismo repo produce el mismo texto), funciona
  sin API key y sin red, no cuesta tokens y no puede inventar cambios que no
  existen. La IA ya interviene antes, al generar los mensajes de commit
  (`feat(...)`, `fix(...)`), que es lo que da la clasificación por tipo. Si
  algún día se añade un "mejorar redacción con IA", debe ser **opcional y
  posterior al texto determinista**, nunca la única vía.

Compass Go ya tiene su propio `CHANGELOG.md` en la raíz, sembrado con la 1.1.0
y todo el historial anterior; desde ahí lo actualiza el versionador en cada
bump. Los commits posteriores a ese sembrado entran en la sección de la
siguiente versión.

## Panel Git lateral (tipo VSCode)

- **Git vive en el panel derecho, no en una card**: la card Git y sus subcards
  (`git-do-*`) se retiraron; `menu.Git` queda en `hiddenMenuItems` para no mover
  los índices de las demás cards. La pestaña "Git" reemplaza a la antigua
  pestaña "Commit": el generador de commit con IA queda siempre desplegado y,
  si la carpeta aún no es un repo, ofrece **Inicializar repositorio** (rama
  `main` + primer commit). Toda la configuración (commit automático, modelo de
  OpenRouter y su API key) vive en el modal **Ajustes de
  Git**, que se abre desde un botón del pie del sidebar justo debajo de
  "Opciones" (`GitSettings.svelte`). Las pestañas del panel derecho son ahora
  **Explorador / Git / Historial**. No hay barra superior (topbar): el título lo
  aporta el sidebar y los botones "Interfaz" y "Opciones" viven en un pie
  (`sidebar-foot`) al final del sidebar, de modo que cards y terminal ganan esos
  52 px de alto. El modal "Opciones" conserva "Herramientas" (cards de Config:
  Terminal, Entorno) y "General".
- **Paleta única y variante clara** (`internal/theme/theme.go`,
  `internal/theme/light.go`, `internal/webui/theme.go`): ya no hay catálogo de
  paletas ni fichero de tema persistido. `theme.Palette` declara todos los roles
  (fondo, sidebar, panel, borde, texto, muted, accent, brand, success, info,
  warning, danger, dev/mnt/cfg) y los 18 acentos de card. El frontend recibe
  `ThemeInfo{Name, Mode, Dark, Light}`. `Light(t)` **deriva** la variante clara:
  fondo casi blanco teñido, panel blanco y sidebar gris claro, con textos y
  acentos pasados por `ensureContrast` (WCAG: texto 7:1, secundarios y acentos
  4.5:1, cards 3.2:1). `AccentSolid`/`OnAccent` no se oscurecen en claro, así
  que los botones primarios siguen siendo naranja con texto oscuro.
  `SetThemeMode` normaliza `system|light|dark`; `system` lo resuelve el
  frontend con `matchMedia`. El modo se elige en el panel **Interfaz**; no hay
  botón "Tema" ni selector de paletas.
  - **Acento global**: `settings.AccentColor` (`#rrggbb`, vacío = naranja)
    sobrescribe botones, bordes de foco, pestañas activas y realces.
    `theme.WithAccent` conserva el color elegido en `AccentSolid`, ajusta
    `Accent` con `ensureContrast` sobre el fondo y elige `OnAccent` (claro u
    oscuro) por contraste. `GetTheme` y `SetThemeMode` lo aplican al leer;
    `ThemePreview` calcula la paleta sin guardar para el modal de Interfaz, y
    al cerrar (guardar o cancelar) `App.svelte` relee `GetTheme`.
- **Interfaz personalizable** (`frontend/src/components/InterfacePanel.svelte`):
  el botón "Interfaz" del pie abre modo de color, **acento global** (ribbon de
  presets: Naranja, Mint, Pink, Cyan, Púrpura y Escarlata; sin color picker),
  densidad (`compact|cozy|large`), ancho de barra lateral
  (200–360) y panel derecho (240–480), y la lista de módulos con visibilidad,
  orden y acento propio (este último pisa al global solo en su card). También
  elige el **fondo de la ventana** (`background_path`, `background_scope`,
  `background_strength`, `background_blur`): la imagen se copia a
  `%LOCALAPPDATA%/compass/backgrounds/wallpaper.<ext>` (`internal/webui/background.go`),
  se pinta en `.app-bg` (capa fija `z-index:-1`, `filter: blur()`) y el alcance
  `window|center|sides|none` vuelve opacas las columnas que no participan con
  `html[data-bg-scope]` y los tokens `*-solid`. El **orden y la visibilidad son
  universales**: `GetModules` devuelve el catálogo completo (todos los tipos de
  proyecto, no solo el activo) para poder ocultar cualquier card una sola vez, y
  `applyModulePrefs` en `internal/webui/menu.go` los aplica a `GetMenu` usando
  `MenuItem.ColorKey()` como clave estable —nunca el `ID` numérico, que sigue
  mandando en `RunTask`/`Subcards`—, así que el cambio vale para todos los
  proyectos. Al cerrar Interfaz (guardar o cancelar) `App.svelte` vuelve a
  pedir `GetMenu`, porque el filtrado vive en el backend. La muestra de color
  de cada fila pinta el tono real que usa la card (`cardColor` en `App.svelte`),
  no un naranja fijo. Las claves nuevas desconocidas se añaden al final, sin
  migración. Los anchos de ambos paneles se cambian **solo** desde este modal:
  no hay asas de arrastre en la barra lateral ni en el panel derecho, así que la
  única fuente de verdad es `sidebar_width`/`right_width` en settings.
- **Tokens de diseño** (`frontend/src/style.css`): una sola paleta (azul marino
  con acento naranja). Roles base: `--bg --sidebar --panel --border
  --border-strong --text --muted --brand --accent --accent-solid --on-accent
  --green --yellow --red`; semánticos (`--success --info --warning --danger
  --dev --mnt --cfg`), superficies (`--surface-0..3`), geometría/densidad,
  `--overlay`, `--focus-ring` e `--inset-hi`. Los botones primarios usan
  `--accent-solid` con `--on-accent`; nunca `--accent` sobre `--text`, que no
  pasa contraste.
- **Modales glass**: `.modal-backdrop` y `.modal` (más `.wiz`/`.wiz-backdrop`
  de Git y `.modal.commit`/`.modal.kitd1`) usan fondo translúcido
  (`color-mix` con `--panel`/`--bg`), `backdrop-filter: blur(...) saturate(...)`,
  borde con mezcla de `--text` y un brillo interior de 1 px. Los componentes con
  modal propio repiten la receta en su `<style>` scoped para no perderla por
  especificidad. La excepción es el modal **Interfaz**: su velo
  (`.iface-backdrop`) va sin `backdrop-filter` y con solo un tinte del 18 %,
  porque ahí se ajustan la transparencia y el desenfoque del fondo y hay que ver
  el efecto real detrás del modal. `applyTheme` en `App.svelte` repinta las variables al arrancar
  y al cambiar de modo; los derivados usan `color-mix`, por lo que siguen la
  paleta sin recalcularse. Los componentes deben leer estos tokens en vez de hex
  fijos; xterm recibe su paleta ANSI completa desde `lib/theme.ts`. El fondo del
  terminal es **transparente** (`rgba(0,0,0,0)` y `.xterm*` sin fondo): el color
  lo pone `.terminal-panel` con `--panel`, así que la imagen de fondo de la
  ventana se ve también a través de la terminal.
- **Rama `main` por defecto**: los repos que crea Compass (GUI `GitInitRepo` y
  CLI `createRepo`) nacen en `main`, sin depender del `init.defaultBranch` del
  equipo. Un repo que ya existía con `master` se respeta: solo se renombra a
  `main` cuando el primer push estrena un remoto **vacío** (no hay ninguna rama
  en `origin`), porque ahí el nombre lo elige el primer push. Si el remoto ya
  tiene ramas, manda el suyo y no se toca la historia local.
- **Primer commit corto**: `GitInitRepo` (GUI) y `createRepo` (CLI) usan
  `gitmsg.InitialCommit` (`chore: initial commit`) en vez de "First Commit", y
  `GitInitRepo` devuelve un aviso de una línea («Repositorio inicializado en
  main · primer commit con N archivos») en lugar de la salida cruda de
  `git commit`, que incluía un `create mode` por archivo y llenaba el panel.
  `GenerateCommit` en un repo sin commits devuelve ese mismo mensaje sin llamar
  a OpenRouter: resumir "todo el proyecto es nuevo" producía un párrafo enorme.
- **`.gitignore` antes del primer `add`**: `GitInitRepo` (GUI) y `createRepo`
  (CLI) llaman a `EnsureGitignore` **antes** del `git add` inicial. Si no, el
  primer commit indexa caches como `.task/`, `bin/` o `build/android/.gradle`, y
  `git add` puede fallar con `short read while indexing …checksums.lock` porque
  Gradle mantiene esos locks abiertos. Por eso `.gradle/` (sin barra inicial,
  cubre cualquier profundidad) está en `commonIgnoreRules` para todos los tipos.
- **Panel de Kit D1**: el botón "Kit D1" del pie del sidebar abre el panel de
  administración del kit. Está documentado completo en la sección
  [Core Kits → Kit D1](#kit-d1), junto al motor de WhatsApp.
- **Fecha y hora en el Historial**: `GitLog` y `CommitDetail` usan
  `--date=format:%Y-%m-%d %H:%M`, así que cada commit muestra el día y la hora
  exacta (sin segundos ni zona horaria, que solo alargaban la fila). El formato
  está fijado en `internal/webui/git.go` y cubierto por `git_test.go`.
- **Cuenta de GitHub en la UI** (`internal/webui/github_auth.go`): el modal
  Ajustes de Git lista las cuentas de Git Credential Manager
  (`GitHubAccounts`), permite añadir una (`GitHubLogin`, abre el navegador,
  plazo 180 s) y borrarla (`GitHubLogout`, con confirmación de dos clics). Son
  las mismas acciones que `git credential-manager github login/logout`, pero
  sin consola; Compass no guarda tokens. Los nombres se validan contra
  `[A-Za-z0-9][A-Za-z0-9-]{0,38}` antes de pasarlos como argumento.
- **Ojos de los paneles** (`frontend/src/components/EyeImage.svelte`): cada
  panel pinta una imagen, no un SVG animado. Las predeterminadas viven en
  `internal/webui/eyes/` (`rinnegan.svg` para el izquierdo y `sharingan.svg`
  para el derecho) y se embeben con `//go:embed`; `Bridge.EyeImage` las devuelve
  como data URL. Un clic sobre el ojo abre el selector nativo
  (`Bridge.PickEyeImage`, filtros png/jpg/jpeg/webp/gif/bmp/svg, máximo 8 MB) y
  guarda la ruta solo para ese panel en `settings.EyeImages` (`left`/`right`);
  el botón ↺ (`Bridge.ResetEyeImage`) vuelve a la predeterminada. Si el archivo
  desaparece o no es una imagen, se muestra la predeterminada con un aviso.
  El marco ocupa **todo el ancho del panel** y la altura la marca la imagen
  (`width:100%`, `height:auto`, tope de 340 px), así que las imágenes grandes
  ganan tamaño con el panel. `ResizeObserver` mide el marco real: si la imagen
  se ampliaría más de 2×, el tooltip avisa («Resolución baja») con las
  medidas y el tamaño recomendado. Los SVG quedan exentos. Bajo la imagen no
  se pinta ningún texto: solo la imagen (el nombre y los avisos van en el
  `title`).
  Las imágenes elegidas se **copian** a `%LOCALAPPDATA%\compass\eyes\<panel>.<ext>`
  (`storeEye`) y se guarda esa ruta: mover o borrar el original no rompe el
  panel. Las rutas antiguas externas se migran al leer; `ResetEyeImage` borra la
  copia y vuelve a la predeterminada.
  `App.svelte` mantiene `mood` (`idle` / `working` / `success` / `error`) y
  destella `success` o `error` 2.6 s al recibir `pty:exit` con `code` 0 o >0
  (un código negativo es un cierre forzado y no cuenta): `working` acelera el
  halo, `success` da un resplandor dorado y `error` sacude la imagen. Respeta
  `prefers-reduced-motion`.
  - **Cambio de proyecto**: `pickProject` resalta el proyecto de forma optimista
    antes de esperar al backend y solapa `getMenu` con la activación de la
    terminal; `SelectProject`/`AddProject` arman el vigilante fsnotify fuera del
    lock (`go b.ensureWatch(dir)`), porque recorrer el árbol bloqueaba la
    respuesta en proyectos grandes.
  - **Pestaña recordada por proyecto**: `lastTabByProject` guarda la última
    pestaña activa de cada proyecto (se actualiza en `activate`) y
    `tabForProject` la devuelve al volver; si se cerró, cae en la primera del
    proyecto. Evita que cambiar de proyecto siempre reabra la primera consola.
- **API del puente** (`internal/webui/git.go`): `Bridge.GitInfo()` devuelve un
  DTO con `isRepo`, `hasCommits`, `branch`, `upstream`, `remoteUrl`, `webUrl`,
  `isGitHub`, `ahead`, `behind`, `changes`. Nunca falla: lo que no se puede
  leer queda vacío. `Bridge.GitPush()` hace `git push` con upstream o
  `git push -u origin HEAD` la primera vez; `Bridge.GitPull()` hace
  `git pull --rebase`; `Bridge.GitSync()` encadena pull --rebase + push en una
  sola llamada y reutiliza **una** detección de `GitInfo` (siete procesos git),
  que era el coste evitable de sincronizar; el botón muestra un spinner y la
  rama/upstream mientras corre (`action` en `Git.svelte`).
  `Bridge.GitSetRemote(url)` agrega/actualiza `origin`; `Bridge.GitInitRepo()`
  inicializa, fija rama `main` y hace el primer commit; `Bridge.OpenExternal(url)`
  abre el enlace del repo en el navegador del sistema. `GitPush`/`GitPull`/`GitSync` usan
  `runGitTimeout` (90 s) para no congelar la promesa Wails si git espera
  credenciales. `@{u}` es revisión fija de git, no texto del usuario.
- **403 al hacer push** (`internal/gitmsg`): cuando `git push` falla por
  permisos, `gitmsg.ParseDenied` extrae cuenta y repo del
  `Permission to <repo>.git denied to <cuenta>` de GitHub (y `IsForbidden` el
  403 genérico). El panel Git muestra el aviso y remite a **Ajustes de Git →
  Cuenta de GitHub**; la tarea CLI (`pushCurrentBranch`) sigue imprimiendo los
  comandos de `git credential-manager`. La cuenta la elige el credential helper
  del sistema, no Compass: el backend solo ejecuta `git push`.
- **Remoto caído y asistente de re-vinculación** (`internal/webui/git_remote.go`):
  `Bridge.GitRemoteStatus(url)` comprueba el remoto con `git ls-remote
  --exit-code` (25 s) y devuelve `state` = `ok` / `empty` / `missing` / `auth` /
  `unreachable` / `none` / `error`. Con URL vacía comprueba `origin`; con URL
  comprueba el candidato del asistente. El frontend solo lo consulta una vez
  por proyecto+URL cada 5 minutos (el panel se refresca con cada guardado). Si
  el estado es `missing`, el panel avisa y bloquea Push, y ofrece el asistente
  (`Git.svelte`, modal `wiz`): crear un repo nuevo con `Bridge.GitCreateRemote(name,
  private)` (usa `gh repo create` y luego enlaza `origin`; valida el nombre con
  `^[A-Za-z0-9._-]{1,100}$`) o vincular uno existente validando la URL antes de
  `GitSetRemote`. `Bridge.GitGhInfo()` indica si `gh` está instalado y con qué
  cuenta. El asistente puede hacer push al terminar.
- **Progreso del push** (`internal/webui/git_push.go`): `pushBranch` (usado por
  `GitPush` y `GitSync`) ejecuta `git push --progress` y reenvía el avance por el
  evento `git:pushprogress` (`PushProgress{stage, percent, uploaded, total,
  speed}`). Antes del push, `pushTransferSize` suma el tamaño en disco de los
  objetos que faltan en el upstream (`rev-list --objects --no-object-names` +
  `cat-file --batch-check=%(objectsize:disk)`, 20 s) para poder decir cuántos MB
  faltan; es una estimación (el pack real añade cabeceras y deltas). El
  porcentaje global se pondera por fase (counting 0-10, compressing 10-30,
  writing 30-95, resolving 95-100) porque git reinicia el tanto por ciento en
  cada una. El proceso va con `LC_ALL=C`/`LANG=C`: las fases y los errores se
  reconocen por texto en inglés. El asistente `wiz` pinta barra determinada
  (o animada mientras no hay total) y «X subidos de Y · faltan Z».
- **Seguridad**: `GitSetRemote` valida la URL (no empieza por guion, sin CRLF,
  formato https/git@/ssh) antes de pasarla a git; `OpenExternal` solo acepta
  http/https. Los helpers `gitHost`, `gitWebURL`, `gitLooksLikeURL` y
  `gitHostIsGitHub` viven en `internal/webui/git.go` (duplicados a propósito de
  los de consola en `internal/tasks/git.go`, que no están expuestos a la GUI).
  El panel se refresca con `onRepoChanged`/`notifyRepoChanged` (`repoChanged.ts`)
  y, al instante, con `onGitChanged`.
- **Detección instantánea de cambios** (`internal/webui/watch.go`): un
  vigilante `fsnotify` por proyecto (activo + los que tienen Auto) escucha el
  árbol de trabajo, agrupa las ráfagas de un guardado (200 ms), recalcula
  `autoSig` y emite `git:changed` (`{dir, changes, conflict}`). El panel Git se
  repinta en cuanto se guarda, sin esperar al sondeo de 5 s, y el reloj del
  auto-commit arranca en el momento del guardado. Se excluyen `node_modules`,
  `dist`, `build`, `vendor`, `target`, `.git`, `bin`, `obj`, etc. (tope de
  3000 carpetas) y los temporales de editor; las carpetas nuevas se añaden al
  vuelo. Tras un commit se olvida la firma (`watchForget`) porque `.git` no
  genera eventos del árbol. El ticker de 15 s sigue como red de seguridad si
  se pierde un evento.
- **Auto-commit por inactividad** (`internal/webui/autocommit.go`): el botón
  "Auto" del panel Git activa un vigilante **por proyecto** que corre en el
  backend (no en el componente, para que siga vivo al cambiar de pestaña).
  Cada 15 s calcula la firma del árbol (`autoSig`): códigos de
  `git status --porcelain -z` **más tamaño y mtime de cada archivo cambiado**,
  de modo que volver a guardar un archivo ya modificado también reinicia el
  reloj (con solo los códigos, la segunda edición pasaba desapercibida). Si la
  firma no cambia durante `settings.AutoCommitIdleMin` minutos (2 por defecto,
  ajustable en Git → Ajustes, rango 1–240), genera el mensaje (OpenRouter; si
  no hay API key, un `chore: auto-commit <fecha>`) y commitea. Nunca
  hace push. Se salta árboles con conflictos (`isConflict`), reinicia el reloj
  con cada cambio nuevo y emite el evento `git:auto` para que la UI se
  refresque. El
  umbral se relee en cada pasada, así que cambiarlo en Git → Ajustes aplica sin
  reiniciar el botón. El modo Auto viene **activado por defecto** en todo
  proyecto git del workspace: `resumeAuto()` arma los vigilantes al arrancar y
  al cambiar de proyecto, y solo guarda la excepción cuando el usuario apaga el
  botón (`settings.AutoCommitDisabled`). Sacar un proyecto del workspace lo
  apaga (`stopAuto`) para que no commitee en segundo plano, sin borrar su
  preferencia. API: `Bridge.SetAutoCommit(bool)` y
  `Bridge.AutoCommitStatus()`.
- **Proveedor de mensajes de commit**: solo OpenRouter (`internal/webui/openrouter.go`).
  El CLI local de GitHub Copilot se retiró como proveedor; la configuración
  `commit_provider`/`copilot_model` de ficheros antiguos se ignora y desaparece
  al siguiente `Save`. `GenerateCommit` exige API key y modelo, y cae en el
  gratuito más rápido si no hay modelo elegido.
- **API key de OpenRouter**: `GetSettings` nunca devuelve la clave (ni
  enmascarada); `Bridge.OpenRouterKeyConfigured()` dice si hay una guardada.
  El modal muestra "API configurada" y solo abre el input al pulsar
  "Introducir nueva key"; `SetSettings` conserva la anterior si la nueva viene
  vacía.
- **Test de velocidad de modelos**: `Bridge.TestModelSpeeds(models, endpoint, key)`
  mide una petición real (`Reply with exactly: OK`) a cada modelo con 3 workers
  y timeout de 12 s, y devuelve `[]ModelSpeedResult` ordenado por ms (fallos al
  final). El modal lo pinta en una lista y permite fijar el ganador como modelo.
- **Modal de Opciones**: `App.svelte` lo pinta como rejilla de dos columnas de
  tarjetas (`.opt-grid`/`.opt-card`, 780 px, una columna por debajo de 720 px)
  con secciones Herramientas y General. La tarjeta Git solo remite a la pestaña
  Git; los ajustes de commit/OpenRouter se editan allí (`Git.svelte`).
- **Sin parpadeo "no es un repositorio"**: `Git.svelte` guarda el último
  `GitInfo` por proyecto en `frontend/src/lib/gitCache.ts` y arranca con ese
  valor, así al cambiar de pestaña pinta datos reales al instante (Go lanza
  varios procesos git y tardaba lo suficiente para verse el estado inicial).
  `App.svelte` precalienta el cache con un `$effect` sobre `projectPath`.
  `loaded` solo pasa a `true` con una respuesta real de Go, así que el estado
  vacío nunca se pinta antes de saber si hay repo.
- **Explorador e Historial también usan cache** (`frontend/src/lib/panelCache.ts`):
  guardan por proyecto el último snapshot del árbol (`changes`, `branch`,
  `roots`, `children`, `expanded`) y la lista de commits. Al cambiar de pestaña
  se pinta el snapshot y se refresca en segundo plano. Además `Explorer`
  resuelve `gitStatus` + `gitBranch` + `listDir` en paralelo (antes eran
  secuenciales y sumaban ~2 s). `App.svelte` precalienta ambos con
  `warmExplorer`/`warmLog` en el mismo `$effect` que `loadGitInfo`.

## Core Kits (motores canónicos): WhatsApp y D1

Compass lleva dentro dos **core kits** —motores o runtimes compartidos— en
carpetas propias de la raíz, para que viajen con el binario y no dependan de
rutas externas. Ambos se copian al instalador y Compass los gestiona; el Kit D1
además se administra desde un panel propio.

| Kit | Carpeta | Qué es | Se gestiona desde |
|-----|---------|--------|-------------------|
| **WhatsApp** | `Kit-Whatsapp/` | motor de envíos Baileys compartido (Go/Wails, Flutter, Kotlin) | etapado automático en cada release de Windows |
| **D1** | `Kit-D1/` | stack de sincronización Cloudflare D1 (módulo Go + Worker) | panel "Kit D1" del sidebar |

- **Insignias en la tarjeta del proyecto**: `Bridge.ProjectKits()`
  (`internal/webui/projectkits.go`) devuelve `{path, whatsapp, d1}` por proyecto
  y `App.svelte` pinta `WA` (verde) y `D1` (violeta) junto a las de repo y
  "Auto". WhatsApp usa `tasks.ProjectUsesWhatsappEngineAt` (misma detección que
  el staging); D1 mira `go.mod` (módulo `syncengine`) o `lib/services/d1_sync.dart`
  (Flutter). Un kit abierto como proyecto no se marca a sí mismo.

### Kit WhatsApp

- `Kit-Whatsapp/` contiene `engine.js`, `bundle.mjs`, `package.json`,
  `node_modules/` y el bundle generado `whatsapp-engine-bundle/`. **No guarda
  ningún `node.exe`**: el runtime usa el **Node 20+ del sistema** (PATH) y
  `dist.bat --with-node` copia ese Node del PATH al payload cuando se necesita
  el sidecar para distribuir a máquinas sin Node.
- **Cliente Go compartido** (`Kit-Whatsapp/go/whatsapp`): módulo propio
  `github.com/Keimer92/Compass-Go/Kit-Whatsapp/go/whatsapp`, tag
  `Kit-Whatsapp/go/whatsapp/vX.Y.Z`. Implementa el supervisor completo (resolver
  Node, instancia única por mutex, protocolo stdin/stdout, QR, envíos, sesión y
  logs) y es agnóstico del proyecto: la app solo llama a
  `Configure(Options{AppName, AppVersion, Profile, DataDir})` y `New(emit)`.
  GymPro lo consume con un shim de 60 líneas en `internal/whatsapp` y
  `models.WhatsappStatus` es un alias de `whatsapp.Status`. Flutter sigue con
  su adaptador Dart sobre el mismo protocolo (ver más abajo).
- **Sidecar para Flutter** (`Kit-Whatsapp/go/whatsapp/cmd/host`): binario
  `whatsapp-host.exe` que resuelve Node y el bundle con la misma lógica que los
  proyectos Go y reenvía stdin/stdout/stderr sin interpretar el protocolo. Se
  compila en `dist.bat` (así el binario instalado no necesita Go) y, si falta,
  al etajar (queda cacheado en `Kit-Whatsapp/host/`, gitignored). El staging lo
  copia junto a `index.js` y la regla `install()` del CMakeLists ya lo empaqueta.
  El servicio Dart lo prefiere y solo cae a `node` directo si no existe. Usa un
  job object de Windows para no dejar el motor huérfano si la app muere.
- **Resolución de ruta** (`internal/tasks/whatsapp_engine.go`):
  1. env `COMPASS_WHATSAPP_ENGINE` (override explícito);
  2. `<dir del exe>/Kit-Whatsapp` (instalación / binario compilado);
  3. `<cwd>/Kit-Whatsapp` (desarrollo con `go run`).
- **Detección de uso (opt-in + automática)** (`projectUsesWhatsappEngine` /
  `projectImportsWhatsapp` en `internal/tasks/whatsapp_engine.go`): un proyecto
  recibe el runtime si se cumple **cualquiera** de estos criterios:
  1. tiene una carpeta `whatsapp_engine` local **con `engine.js`** (motor propio
     del proyecto que hay que compilar);
  2. tiene el marcador `use-whatsapp-engine` en su raíz (opt-in explícito);
  3. en **Flutter**, `windows/CMakeLists.txt` o el código Dart de `lib/`
     mencionan `whatsapp_engine`;
  4. **escaneo automático**: sus fuentes Go importan un paquete cuya ruta
     referencia `whatsapp` (p.ej. `miproyecto/internal/whatsapp`). El escaneo
     recorre recursivamente los `.go` y omite `node_modules`, `vendor`, `.git`,
     `bin`, `resources`, `out` y `Kit-Whatsapp` (para no rallar ni falsar positivos
     dentro del propio Compass); para en cuanto encuentra una coincidencia.
  El marcador `use-whatsapp-engine` es el mecanismo **canónico y
  multiplataforma**: sirve igual para Flutter, Kotlin, Python, Go y Go+Wails y
  sobrevive a refactors del código. Los criterios 3 y 4 son atajos heredados.
  La carpeta `whatsapp_engine/` **no** hace falta en el repo: Compass la genera
  al compilar (con solo `index.js` no cuenta como motor propio).
- **Auto-instalación de dependencias**: solo cuando hay que reconstruir el
  bundle (falta `index.js` o `engine.js` es más nuevo), y si `package.json` es
  más reciente que `node_modules`, Compass ejecuta `npm install` en el kit. La
  copia instalada no lleva `node_modules` (el bundle ya viene compilado); si
  faltara y hubiera que reconstruir, se avisa y se usa el bundle existente.
- **Etapado en build**: `stageWhatsappEngine` (llamado desde `windowsArtifacts`
  en el release de escritorio) reconstruye el bundle si `engine.js` cambió y
  copia **solo `whatsapp-engine-bundle`** al `bin/resources/` del proyecto (o al
  `resources/` de Flutter/Kotlin según tipo). En **Flutter** el destino es
  `whatsapp_engine/` (index.js `--single`). No copia `node.exe` y, si quedó uno
  de un staging anterior, lo elimina para forzar el Node del PATH. La copia solo
  se reescribe si el contenido cambió (`copyFileIfChanged`), para no invalidar
  builds incrementales.
- **Convención única en dev (Go y Flutter)**: `flutter run` usa
  `prepareWhatsappEngineDev`, que **no copia** el motor al proyecto cuando
  `COMPASS_WHATSAPP_ENGINE` está definida y el kit tiene `single/index.js`; el
  servicio Dart lo lee directo del kit. Si la variable no existe (o el bundle
  falta) se etaja como siempre, que es el único modo de funcionar sin Compass
  instalado. El **release siempre lleva su copia**, porque en la máquina del
  usuario final no hay variable ni kit.
- **Node en runtime (cascada)**: los consumidores buscan primero un sidecar
  `node.exe` **del propio proyecto** (staging/release anterior) y, si no,
  `node` en el PATH; exigen **Node >= 20** (Baileys 6.7.x). No usan el
  `node.exe` del engine canónico (`COMPASS_WHATSAPP_ENGINE`), para que el
  runtime dependa del Node del sistema aunque el kit conserve el binario.
  GymPro lo hace en `internal/whatsapp/node.go` (`resolveNode` +
  `checkNodeVersion`, con `findFirstProject`); ELA Group en
  `WhatsappService._findNode` (sidecar → `where node` → rutas comunes → PATH,
  validando la versión). Error típico si falta o es viejo:
  «Node 20+ requerido».
- **Flutter: staging efímero**: tras un release correcto (`FlutterBuildWindows`)
  se llama a `cleanupStagedWhatsappResources`, que borra `whatsapp_engine/` del
  proyecto porque CMake ya instaló su copia en el bundle del release. El motor
  no queda duplicado en el repo; solo existe durante el build. No se limpia si
  el build falló ni si falta la regla `install()` (el release no tendría copia).
- **Flutter: cierre de motores huérfanos antes del build**: `closeProjectWhatsappEngines`
  (`whatsapp_process_windows.go`, llamado antes de `prepareWhatsappEngine` en los
  builds `windows-build` / `flutter-portable` / `flutter-installer`) enumera los
  `node.exe` con `CreateToolhelp32Snapshot`, obtiene su ruta con
  `QueryFullProcessImageName` y termina solo los que viven bajo la carpeta del
  proyecto (`whatsapp_engine/` o `resources/whatsapp-engine-bundle/`). Windows no
  deja sobrescribir un `.exe` en uso: si quedó un motor vivo de una prueba
  anterior, CMake fallaba al copiar `node.exe` al Release con `Permission denied`
  (envuelto en el `MSB3073` de MSBuild). Nunca toca los `node.exe` del sistema ni
  de otros proyectos; si no puede cerrar uno avisa con `[WARN]`. No hace falta
  compilador alternativo: Flutter Windows solo usa MSVC.
- **Flutter: caché de CMake tras mover el proyecto**: `ensureFlutterCMakeCache`
  (`internal/tasks/flutter.go`, llamado tras `ensurePubget` en `windows-dev`,
  `windows-build`, `flutter-portable`, `flutter-installer`, `android-dev`,
  `android-apk` y `android-aab`) compara `CMAKE_CACHEFILE_DIR` de cada
  `CMakeCache.txt` con su ubicación real y `CMAKE_HOME_DIRECTORY` con
  `<raíz>/windows`. Si el proyecto se movió o renombró, borra `build/windows`
  (o `build/.cxx` en Android) antes de compilar; CMake por sí solo aborta con
  «The current CMakeCache.txt directory ... is different than the directory
  ... where CMakeCache.txt was created» y no se recupera. Si se compila fuera
  de Compass, el equivalente manual es `flutter clean`.
- **Flutter: regla CMake automática**: si el proyecto usa el motor y
  `windows/CMakeLists.txt` no menciona `whatsapp_engine`, Compass inyecta el
  bloque `install(DIRECTORY "${CMAKE_SOURCE_DIR}/../whatsapp_engine" ...)` al
  final (`ensureFlutterWhatsappCmakeRule`, idempotente y respetando CRLF/LF).
  Así el motor viaja al release sin que el proyecto tenga que mantener la regla.
- **Sin tarea manual**: el motor se compila y etaja solo en cada release de
  Windows (`prepareWhatsappEngine` → `ensureWhatsappNpm` + `stageWhatsappEngine`,
  que reconstruye el bundle si `engine.js` es más nuevo). La antigua card
  "WhatsApp" y las tareas `whatsapp` / `whatsapp-portable` se retiraron: el
  portable lo genera el propio release para los proyectos que usan el motor.
- `install.bat` / `dist.bat` copian `Kit-Whatsapp/` junto al binario/instalador
  (sin los artefactos de build del motor: `node_modules`, `out`, `examples`, y
  sin `node.exe` salvo con `--with-node`).
- **Variable de entorno en la instalación**: `install.bat` define
  `COMPASS_WHATSAPP_ENGINE` (ámbito Usuario) apuntando al kit instalado
  (`%LOCALAPPDATA%\Programs\Keimer\Kit-Whatsapp`), para que los proyectos
  que consumen el motor (p.ej. GymPro en modo desarrollo) lo reutilicen en vivo
  sin copiarlo dentro del proyecto. `uninstall.bat` elimina esa variable.
  El modo desarrollo de Compass (`windows-dev` → `wails3 task dev`) no hace
  staging: la ventana nueva hereda el entorno de Compass, así que basta con
  reiniciar Compass tras la instalación para que el proyecto vea el engine.

#### Protocolo stdin/stdout del motor

Contrato que deben respetar todos los consumidores (Go/Wails, Flutter, Tauri,
Python). El motor corre como proceso hijo de `node` y habla **una línea JSON por
mensaje**. `engine.js` es la única fuente de verdad; los bundles son artefactos
generados y **nunca** se editan a mano.

##### Entrada (app → motor, por stdin)

```json
{ "type": "config", "browser": ["GymPro","Chrome","121.0.6167.160"], "authDir": "whatsapp_auth",
  "connectTimeoutMs": 60000,
  "rate": { "sendDelayMs": 5000, "maxWindowSends": 20, "windowMs": 60000 } }
{ "type": "send", "number": "50588888888", "text": "Hola" }
{ "type": "send_image", "number": "50588888888", "imagePath": "C:/tmp/recibo.png", "caption": "Su recibo" }
{ "type": "pair", "phoneNumber": "50588888888" }
```

`config` es opcional y puede llegar **en cualquier momento** (antes o después
de conectar); los campos no enviados conservan su default. `send` y
`send_image` pasan por la cola serial con rate-limit.

##### Salida (motor → host, por stdout con prefijos)

| Prefijo | Significado |
|---|---|
| `STATUS:init` / `STATUS:starting` / `STATUS:auth_ready` | ciclo de arranque |
| `STATUS:socket_creating` / `STATUS:connecting_socket` | conexión con servidores |
| `STATUS:restarting` / `STATUS:disconnected:<reason>` / `STATUS:error:<msg>` | reconexión y errores |
| `STATUS:connected:<client>\|\|<id>\|\|<pic>` | conectado (separador `\|\|` triple) |
| `STATUS:session_invalid` / `STATUS:session_cleared` | sesión inválida / limpiada |
| `QR_DATA_URL:data:image/png;base64,...` | QR listo para la UI |
| `SENDING:<n>` / `SENT_CONFIRM:<n>` / `SENT_RETRY_OK:<n>` / `SEND_ERROR:<msg>` / `SEND_RETRY_FAILED:<msg>` | envío de texto |
| `IMAGE_SENT_CONFIRM:<n>` / `IMAGE_ERROR:<msg>` | envío de imagen |
| `PAIR_CODE:<code>` / `PAIR_ERROR:<msg>` | código de vinculación |
| `CONFIG_RECEIVED:ok` / `ENGINE_ERROR:<msg>` | config aceptada / error interno |
| *(stderr)* | logs de depuración (`WA_DEBUG_*`, `WA_ENGINE_UNCAUGHT_*`) |

**No cambiar** el `emit()` del motor: usa `fs.writeSync(1, ...)` porque en
Windows, cuando stdout es un pipe, `console.log` puede quedar bufferizado y
llegar tarde (o perder eventos).

##### Config por app

Precedencia: **mensaje `CONFIG` > env `WHATSAPP_AUTH_DIR` > defaults**.

| Parámetro | Default | Descripción |
|---|---|---|
| `browser` | `['WhatsApp Engine','Chrome','121.0.6167.160']` | navegador que ve WhatsApp |
| `authDir` | env `WHATSAPP_AUTH_DIR` o `whatsapp_auth` | carpeta de la sesión |
| `connectTimeoutMs` | `60000` | watchdog del QR/conexión |
| `rate.sendDelayMs` | `5000` | intervalo mínimo entre envíos (ms) |
| `rate.maxWindowSends` | `20` | máximo de envíos por ventana |
| `rate.windowMs` | `60000` | ventana de tiempo (ms) |

Cada app debe usar un `authDir` distinto para evitar "logged in from another
device" entre apps propias.

##### Rate limit anti-ban y sesión

El motor centralizó esto tras un ban por ráfaga de 12 recibos al reconectar:

1. **Cola serial** (`sendChain`): los envíos van **uno a la vez**, nunca en
   paralelo. El bug original era `rl.on('line')` con handlers `async` que
   disparaban todos a la vez al reconectar.
2. **`SEND_DELAY_MS`**: espera tras cada envío (default 5000 ms).
3. **Ventana deslizante**: máximo 20 envíos por 60 s; el exceso se **encola**,
   no se descarta.
4. **Flag `isSocketOpen`**: solo envía con socket `open`; sin conexión los
   mensajes quedan bufferizados (máx 30 s).

| Código | Significado | Acción |
|---|---|---|
| `401` / `loggedOut` | sesión expirada | limpia `authDir` + pide QR nuevo |
| `403` | cuenta **baneada/suspendida** | igual que logout: limpia sesión + QR |
| `Connection Failure` | IP marcada por WhatsApp (no la cuenta) | reintenta (máx 5); **no es fix de código**, cambiar red/IP |

Evitar regenerar QR en bucle mientras la IP esté marcada: cada intento
resetea el contador.

##### Build y seguridad

- `node bundle.mjs --asset` → `whatsapp-engine-bundle/` (carpeta con `index.js`
  + `file*.js` + `worker*.js`; hay que copiar **toda** la carpeta).
  `node bundle.mjs --single` → `out/single/index.js` (un solo archivo, Flutter).
- **Baileys pinneado a `6.7.24`** (rama legacy segura; resuelve
  `GHSA-qvv5-jq5g-4cgg`). `npm audit` reporta 0 vulnerabilidades. No saltar a
  `7.x` sin migration test: es un major.
- `NODE_TLS_REJECT_UNAUTHORIZED=0` se usa para evadir inspección SSL de
  antivirus corporativos; reduce la seguridad TLS de terceros.
- **Nunca commitear** `whatsapp_auth` ni el `authDir` de una app.

#### Guía de integración del WhatsApp Engine (para agentes de IA)

Cómo hacer que un proyecto consumidor (p.ej. **GymPro**) use el motor de
WhatsApp canónico de Compass, de forma **dinámica y robusta a cambios de ruta**
(mover Compass o el proyecto no debe romper la integración). El protocolo
stdin/stdout está documentado arriba, en
[Protocolo stdin/stdout del motor](#protocolo-stdinstout-del-motor).

##### Modelo mental
- El motor **canónico** vive en `Kit-Whatsapp/` dentro de Compass Go: única
  fuente de verdad (`engine.js`, `bundle.mjs`, `node_modules/`). El repo no
  guarda `node.exe`: el runtime usa Node 20+ del sistema.
- Cada proyecto consumidor recibe **su propia copia** del bundle generado
  (`whatsapp-engine-bundle/`) en su carpeta de recursos. **Nunca** se edita a
  mano el bundle dentro del proyecto: se regenera desde el canónico.
- El motor corre como proceso hijo `node` y se comunica por stdin/stdout.

##### Resolución dinámica de la ruta del motor (sin hardcodear disco)
`whatsappEngineSource()` en `internal/tasks/whatsapp_engine.go` prueba en orden:
1. env `COMPASS_WHATSAPP_ENGINE` (override explícito);
2. `<dir del exe>/Kit-Whatsapp`;
3. `<cwd>/Kit-Whatsapp`.

Ninguna capa usa una letra de unidad fija, por tanto:
- Si **instalas** Compass, `install.bat` fija `COMPASS_WHATSAPP_ENGINE` a
  `%LOCALAPPDATA%\Programs\Keimer\Kit-Whatsapp` (ruta **relativa a la
  máquina**: sobrevive a mover el repo).
- Si trabajas **solo desde el repo** (`go run` / `wails dev`), la variable puede
  estar ausente y la resolución cae a `<cwd>/Kit-Whatsapp` (encuentra el
  motor dentro del repo).
- **Nunca** apuntes la env var a una ruta absoluta del repo
  (`D:\...\Compass Go\Kit-Whatsapp`): se rompería al volver a mover la
  carpeta. Usa siempre la ruta de instalación relativa o deja que Compass la
  resuelva por cwd/exe.

##### Detección automática en el proyecto consumidor
Un proyecto recibe el runtime si cumple **cualquiera**:
1. tiene carpeta `whatsapp_engine/` local (motor propio);
2. tiene el marcador `use-whatsapp-engine` en su raíz;
3. **escaneo automático**: sus `.go` importan un paquete cuya ruta contiene
   `whatsapp` (p.ej. `internal/whatsapp`). Es el caso normal de GymPro.

Para integrar un proyecto nuevo basta con que importe el paquete `whatsapp`;
Compass etapará el motor solo. No hace falta marcador manual.

##### Pasos operativos (integrar / actualizar)
1. **Editar el motor canónico** solo en `Kit-Whatsapp/engine.js` (y
   `bundle.mjs` si cambia el empaquetado). No tocar los bundles generados.
2. **Regenerar el bundle** (lo hace Compass al ejecutar la tarea `whatsapp`, o
   manual):
   ```bat
   cd "Kit-Whatsapp"
   npm install
   node bundle.mjs --asset      # Go/Wails          → whatsapp-engine-bundle/
   node bundle.mjs --single     # Flutter           → out/single/index.js
   ```
3. **Etapar al proyecto**: ya no hay tarea manual. El staging ocurre solo al
   compilar un release de Windows desde Compass
   (`prepareWhatsappEngine` → `stageWhatsappEngine`), que copia
   `whatsapp-engine-bundle/` a `resources/whatsapp-engine-bundle/` del proyecto
   (Go/Wails) o a la ruta de recursos según el tipo. No copia `node.exe`: el
   runtime usa Node 20+ del PATH.
4. **Dev en vivo** (sin re-etapar en cada cambio): asegúrate de que
   `COMPASS_WHATSAPP_ENGINE` apunte a la instalación (`install.bat` lo deja
   listo). El modo `windows-dev` hereda el entorno y el proyecto ve el engine.
   En Flutter, `flutter run` hace lo mismo: el servicio Dart resuelve
   `COMPASS_WHATSAPP_ENGINE/single` y Compass no copia nada al proyecto.
   Tras mover Compass, re-ejecuta `install.bat` para re-fijar la variable.

##### Por framework (dónde va el bundle)
| Framework | Destino del bundle | Resolución en runtime |
|---|---|---|
| Go + Wails v3 | `resources/whatsapp-engine-bundle/` | `COMPASS_WHATSAPP_ENGINE` → cwd de la app |
| Flutter | `whatsapp_engine/index.js` (modo single) | `COMPASS_WHATSAPP_ENGINE/single` → cwd → exe dir → app docs |
| Kotlin | carpeta de recursos del framework | según launcher |

##### Ejemplo concreto: GymPro (Go + Wails v3)

Extracto fiel y simplificado de `GymPro/internal/whatsapp` (el paquete real
vive en `supervisor.go`, `exec.go`, `instance_windows.go`, `console_windows.go`
y `logger.go`). La integración se resume en: (a) resolver `node.exe` y el
bundle, (b) lanzar `node <bundle>` con los streams conectados y cwd en el
directorio de datos, (c) mandar `CONFIG` por stdin y (d) parsear stdout por
prefijos.

```go
// internal/whatsapp/engine.go
package whatsapp

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// findFirst devuelve la 1ª ruta existente entre los candidatos relativos al
// cwd de la app y al engine canónico (COMPASS_WHATSAPP_ENGINE).
func findFirst(rel ...string) string {
	if eng := strings.TrimSpace(os.Getenv("COMPASS_WHATSAPP_ENGINE")); eng != "" {
		for _, r := range rel {
			if p := filepath.Join(eng, r); fileExists(p) {
				return p
			}
		}
	}
	if cwd, err := os.Getwd(); err == nil {
		for _, r := range rel {
			if p := filepath.Join(cwd, r); fileExists(p) {
				return p
			}
		}
	}
	return ""
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// resolveEngine localiza Node (sidecar o PATH) y el bundle generado, y valida
// que Node sea >= 20 (lo exige Baileys).
func resolveEngine() (node, bundle string, err error) {
	bundle = findFirst("whatsapp-engine-bundle/index.js",
		"resources/whatsapp-engine-bundle/index.js")
	if bundle == "" {
		return "", "", errors.New("no se encontró el bundle del motor")
	}
	if p := findFirstProject("node.exe", "resources/node.exe", "bin/node.exe",
		"resources/node-x86_64-pc-windows-msvc.exe"); p != "" {
		node = p
	} else if p, lookErr := exec.LookPath("node"); lookErr == nil {
		node = p
	} else {
		return "", "", errors.New("instala Node 20+ o vuelve a etapar el motor con su node.exe")
	}
	if err := checkNodeVersion(node); err != nil {
		return "", "", err
	}
	return node, bundle, nil
}

// startEngine lanza `node <bundle>` con los 3 streams conectados y cwd en el
// directorio de datos (donde el motor crea `whatsapp_auth`).
func startEngine(node, bundle, workDir string) (*exec.Cmd, io.WriteCloser, io.ReadCloser, io.ReadCloser, error) {
	cmd := exec.Command(node, bundle)
	cmd.Dir = workDir
	hideConsoleWindow(cmd) // Windows: evita que node.exe abra su propia consola
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, nil, nil, nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, nil, nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, nil, nil, nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, nil, nil, nil, err
	}
	return cmd, stdin, stdout, stderr, nil
}

// Run arranca el motor, lo configura y procesa sus eventos.
func Run() error {
	node, bundle, err := resolveEngine()
	if err != nil {
		return err
	}
	// workDir = directorio de datos de la app (allí el motor guarda whatsapp_auth)
	appData, _ := os.UserConfigDir()

	cmd, stdin, stdout, _, err := startEngine(node, bundle, appData)
	if err != nil {
		return err
	}
	defer cmd.Process.Kill()

	// (1) CONFIG por stdin: browser, authDir y rate-limit anti-ban.
	cfg, _ := json.Marshal(map[string]any{
		"type":    "config",
		"browser": []string{"GymPro", "Chrome", "121.0.6167.160"},
		"authDir": "whatsapp_auth",
		"rate":    map[string]any{"sendDelayMs": 5000, "maxWindowSends": 20, "windowMs": 60000},
	})
	if _, err := stdin.Write(append(cfg, '\n')); err != nil {
		return err
	}

	// (2) Eventos por stdout (una línea JSON o con prefijo STATUS:/QR_DATA_URL:/...).
	sc := bufio.NewScanner(stdout)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "QR_DATA_URL:"):
			showQR(strings.TrimPrefix(line, "QR_DATA_URL:")) // p.ej. mostrar en la UI
		case strings.HasPrefix(line, "STATUS:connected:"):
			onConnected(strings.TrimPrefix(line, "STATUS:connected:"))
		case strings.HasPrefix(line, "STATUS:disconnected:"):
			onDisconnected()
		case strings.HasPrefix(line, "SENT_CONFIRM:"):
			onSent(strings.TrimPrefix(line, "SENT_CONFIRM:"))
		}
	}
	return nil
}

// SendText despacha un mensaje; la cola serial + rate-limit las gestiona el motor.
func SendText(stdin io.Writer, number, text string) error {
	msg, _ := json.Marshal(map[string]string{"type": "send", "number": number, "text": text})
	_, err := stdin.Write(append(msg, '\n'))
	return err
}
```

> Notas de GymPro reales que un agente debe respetar:
> - `instance_windows.go` adquiere un mutex con nombre
>   (`Local\GymPro-WhatsApp-Engine`) para que **dos procesos de GymPro no
>   lancen el motor sobre la misma carpeta de sesión** (evita "Bad MAC" y envíos
>   colgados). Mantener ese candado.
> - `logger.go` auto-genera el bundle con `node bundle.mjs` **dentro del engine
>   canónico** (`COMPASS_WHATSAPP_ENGINE`) si falta. Usa el `node.exe` del
>   engine si existe; si no, se omite (el bundle ya viene compilado).
> - `resources/whatsapp-engine-bundle/` de GymPro es la copia etapada por
>   Compass; **no se edita a mano**.

Para (re)etapar el motor en GymPro tras cambiar `engine.js` basta con lanzar un
release de Windows desde Compass: `stageWhatsappEngine` detecta que `engine.js`
es más nuevo y regenera el bundle antes de copiarlo al `resources/` del proyecto.

##### Errores que un agente NO debe cometer
- ❌ Hardcodear `D:\...` en código o en la env var. Usa rutas relativas /
  `%LOCALAPPDATA%`.
- ❌ Editar el bundle dentro de `resources/whatsapp-engine-bundle/` del
  proyecto. Regenera desde el canónico.
- ❌ Asumir que en producción el engine se lee desde la máquina de dev. Cada
  instalador debe embeber su propia copia del bundle; el runtime exige Node
  20+ (sidecar solo si se compila con `--with-node`).
- ❌ Dejar `COMPASS_WHATSAPP_ENGINE` apuntando a una instalación vieja tras
  mover Compass. Re-ejecuta `install.bat`.

### Kit D1

El kit de sincronización **Cloudflare D1** vive **DENTRO de Compass** en
`Kit-D1/` (raíz del repo; sin espacios para que la ruta sea un module path de Go
válido), incorporado con
`git subtree add --prefix="Kit-D1" ../Core Station/Kit D1 main --squash`. Ya no
es un checkout separado: el antiguo repo `Keimer92/Kit-D1` se retira. Contiene
el módulo Go `github.com/Keimer92/Compass-Go/Kit-D1/go/syncengine`, el protocolo
y su fixture canónico (`protocol/fixtures/wire-session.json`), los scripts de
provisión y el `worker/template/` del que se ensamblan las instancias por
proyecto.

- **Resolución de ruta** (`kitD1Root()` en `internal/webui/kitd1.go`): se fija en
  `settings.kit_d1_path` o `COMPASS_KIT_D1`; si no, **primero** la copia
  empaquetada junto al exe (`<exe>/Kit-D1`, instalación) y **después** junto al
  proyecto activo (`Kit-D1/`, o `<padre>/Compass Go UX/Kit-D1` si el activo es
  GymPro/School Tracker). Así el binario instalado usa sus propios kits y basta
  con reinstalar Compass Go cuando cambie el kit; en desarrollo (`go run`) el exe
  vive en un temporal sin `Kit-D1` y se cae a las rutas del proyecto. Se conservan
  como fallback los nombres anteriores (`Kit D1/`, `Core Station/Kit D1`).
- **Panel de administración** (`frontend/src/components/KitD1Panel.svelte` +
  `internal/webui/kitd1.go`): botón "Kit D1" en el pie del sidebar, al lado de
  "Ajustes de Git". El kit es **global**, no por proyecto (como Git), y el panel
  muestra ruta, versión del módulo Go, rama/tag/working tree, sesión de Wrangler
  (`whoami`), bases D1, instancias de `worker/instances/*` y consumidores del
  workspace (módulo Go con `go.work` local, o Flutter). La UI usa una cabecera
  fija con el estado del kit y secciones en tarjetas; las acciones se agrupan
  por color (worker, nube, claves y kit) para separar lo seguro de lo peligroso.
- **Bases D1** (`KitD1Databases`): lista las bases de la cuenta con lo mismo que
  el dashboard de Cloudflare —tamaño, tablas y, en las últimas 24 h, queries de
  lectura/escritura y rows leídas/escritas—. Los datos salen de
  `npx wrangler d1 list --json` (tamaño/tablas) y de la API GraphQL
  (`d1AnalyticsAdaptiveGroups`) con el token que Wrangler guarda al hacer login
  (`%APPDATA%\xdg.config\.wrangler\config\default.toml`, o `CLOUDFLARE_API_TOKEN`).
  El token nunca sale del proceso. Cada base se cruza con la instancia local por
  `database_id`; una base declarada por una instancia pero inexistente en la
  cuenta se pinta como **no existe** (`missing`), que es la señal de un worker
  retirado.
- **Nombres de workers y bases**: `database_name` es la clave canónica (la
  provisión resuelve/crea la D1 por ese nombre). **Convención para instancias
  nuevas: el `name` del worker debe ser igual al `database_name`.** Las dos
  instancias heredadas no se renombran porque el nombre del worker forma la URL
  `*.workers.dev` y las apps instaladas ya apuntan a ella:
  `gympro-d1-sync` ↔ base `gympro` y `schooltracker-go-wails-v3` ↔ base
  `school-tracker-mined-go-wails-v3`. El panel muestra la pareja
  instancia · worker junto a cada base para que el mapeo siga visible.
- La instancia `school-tracker-flutter` se retiró (2026-11-27): su D1 ya no
  existía y el repo Flutter tampoco; School Tracker es ahora Go+Wails y usa la
  instancia `school-tracker`. En Cloudflare el worker `school-tracker-flutter`
  sigue desplegado como huérfano y hay que borrarlo desde el dashboard.
- **Claves de instancia** (`KitD1Keys` / `KitD1GenerateKey` /
  `KitD1GenerateAllKeys`): el panel consulta y emite el archivo `.key`
  (`{workerUrl, schoolKey}`) de cada worker sin pasar por Node. La clave se
  busca en `sync-keys.json` y, si no está, en el KV de ruteo del worker
  (`[[kv_namespaces]]` con `routingKv`, normalmente `SCHOOL_ROUTING`): el valor
  de cada clave es el `database_id` al que enruta (`primary` = la base propia
  del worker). **Nunca se rota sola**: `sk = sha256(clave)[0..8]` separa los
  datos, así que una clave nueva abre un espacio vacío y los equipos ya
  vinculados dejarían de ver lo nuevo. Solo se crea una clave cuando el worker
  no tiene ninguna, y entonces se registra en el KV y se guarda en
  `sync-keys.json`. El `.key` se escribe en el directorio de la instancia
  (`<namespace>-<slug>.key`, cubierto por el `*.key` del `.gitignore`).
- **Acciones**: ensamblar, typecheck, dev, deploy, provision dry-run/real,
  whoami/login, listar tenants, exportar/rotar clave e instalar dependencias.
  Se arman en `KitD1Script` con **whitelist** de acción + validación de
  instancia contra el disco (sin interpolación libre) y se ejecutan en una
  pestaña propia del terminal de Compass (`runKitD1` en `App.svelte`). Deploy,
  provision real y rotar clave piden **confirmación de dos pasos**. La acción
  `tag` se retiró del panel: ahora los tags se crean en el repo de Compass con
  `git tag Kit-D1/go/syncengine/vX.Y.Z`, y `git describe` filtra por
  `--match Kit-D1/go/syncengine/v*`.
- **Instalador**: `dist.bat` copia `Kit-D1/` al payload excluyendo
  `node_modules`, `.wrangler`, `dist`, `out` y `.git`; por eso la acción
  **Instalar dependencias** (`npm install`, acción `bootstrap`) precede a
  typecheck/dev/deploy en una máquina nueva.
- **Consumidores**: en desarrollo los `go.work` de GymPro y School Tracker
  apuntan con ruta relativa a `../Compass Go UX/Kit-D1/go/syncengine`; en un
  release fijan `require github.com/Keimer92/Compass-Go/Kit-D1/go/syncengine vX.Y.Z`.
  El fixture del protocolo (`Kit-D1/protocol/fixtures/wire-session.json`) es la
  fuente única para el replay Go de School Tracker (`internal/wiretest`).
- Cobertura en `internal/webui/kitd1_test.go` (fixture + detección dentro de
  Compass).

#### Contrato HTTP (protocolo v1)

Contrato entre un cliente (Go `syncengine`, cliente Dart o los tests del
Worker) y el Worker de Cloudflare de cada proyecto. Cada byte fue capturado de
una sesión real contra el worker (`wrangler dev --local`, D1/KV simulados) y se
reproduce en `TestReplayDelContratoWire` de School Tracker. La grabación
canónica es `protocol/fixtures/wire-session.json`.

- **Transporte**: `POST <workerUrl>/<path>` con cuerpo `application/json`
  (siempre un objeto, aunque sea `{}`). Toda petición lleva la cabecera
  `X-School-Key: <key>`; el Worker la enruta por la KV `SCHOOL_ROUTING` a la D1
  del proyecto (binding `DB`). Una clave = un namespace dentro de una D1.
- Las respuestas son objetos con `ok: true`. Los errores pueden venir como
  4xx/5xx **o** como HTTP 200 con `ok: false`: el cliente debe tratar **ambas**
  formas como fallo y leer `error`.
- Timestamps de fila: `YYYY-MM-DD HH:MM:SS` (estilo SQLite, texto UTC-ish
  local). `/hello.serverTime` es ISO-8601 con milisegundos.

| Endpoint | Request | Response / uso |
|---|---|---|
| `/hello` | `{}` | `{ok,databaseId,serverTime}` — prueba de conexión y enrutado |
| `/stats` | `{}` | `{ok,total,tombstones,porTabla}` — diagnóstico; nombres del manifiesto |
| `/ids` | `{deviceId,blocks:{tabla:n}}` | `{ok,blocks:{tabla:{start,end}}}` — reserva de bloques de ids **antes** de escribir, para que dispositivos offline no colisionen |
| `/push` | `{since,deviceId,data:{tabla:[fila]},deletions:[{tabla,pk}]}` | `{ok,applied,deletionsApplied}` — upsert por PK canónico sellando `updated_at` al reloj del server; los deletes se guardan como tombstone `(tabla,pk,updated_at,device_id)` |
| `/pull` | `{deviceId,since}` | `{ok,rows,deleted,serverTime}` — filas con columnas calculadas resueltas por `LEFT JOIN`; excluye las filas con `device_id` del propio cliente (anti-eco) |
| `/reset` | `{}` | `{ok,borradas}` — vacía el namespace (incluye tombstones) |

`/usage` (cuota) y las rutas no-JSON (`/ws`, `/conectar`, `/release.json`,
`/updates/latest`) son opcionales/diagnóstico; `/usage` no aparece en el
fixture porque necesita la API de Analytics, inexistente en `wrangler dev
--local`.

**Invariantes del cliente**:

- **Dos relojes independientes**: el *pull cursor* es `serverTime` y solo se
  guarda tras un pull exitoso (arranca en `1970-01-01 00:00:00`); el *push
  cursor* es reloj local (`last_push_sync`) y solo avanza tras un push real y
  exitoso. Un push fallido **nunca** lo avanza. Se reinician en
  `wipe_remote`, `reset_remote`, `restore_from_cloud` o un push `full=true`.
- **Anti-eco**: el Worker sella `updated_at`, el `/pull` excluye las filas del
  propio `deviceId` y `sync_recent_pulls` (TTL 86 400 s) completa el mecanismo.
- **Freno de reintento**: tras pushes fallidos consecutivos, backoff
  exponencial de 5 → 240 min (`push_fail_count`, `push_retry_after`). Mientras
  está armado se sigue **pulling** pero no se hace push; `force=true` lo
  salta solo para botones explícitos (cuota free tier ≈100k filas/día; un push
  completo ≈8k).
- **Identidad canónica**: la PK es la lista ordenada del manifiesto (tombstones
  y anti-eco la usan tal cual). `CloudPK` sustituye las columnas calculadas por
  su `fk` almacenado, para borrar filas remotas durante un wipe. Clave anti-eco:
  `tabla + "|" + pkPart + "|" + updated_at`, con cada valor PK en JSON y
  **barra final**, p. ej. `asistencia|"0035"|"2026-10-21"||2026-10-21 08:00:00`.

#### Especificación del manifiesto de schema (v1)

Cada proyecto declara su schema sincronizable en un manifiesto. El motor Go lo
consume como `[]syncengine.TableSpec` (ver
`go/syncengine/example/school/schema.go`); el Worker lo consume como JSON
generado a partir del registry. Ambos describen **el mismo** contrato.

**Contrato mínimo de la SQLite local**: la tabla debe existir con el mismo
nombre que en D1; tener `updated_at TEXT` mantenido en cada escritura (es la
única ordenación que conoce el protocolo); poder registrar un tombstone por PK
canónica en la **misma transacción** que el `DELETE`; y contar con las tablas de
infraestructura `d1_config`, `sync_recent_pulls`, `sync_pending_deletions`
(+ las dedicadas por tabla) y `d1_id_blocks`.

| Campo `TableSpec` | Tipo | Significado |
|---|---|---|
| `name` | ident | Nombre compartido por SQLite local y D1 |
| `pk` | ident[] | **Identidad canónica (cloud)**, en orden de tombstone; puede incluir columnas calculadas |
| `strategy` | enum | Cómo aplicar las filas bajadas (default `replace`) |
| `business_key` | ident[] | Columnas reconciliadas en vez del id (lo exige `catalog`) |
| `computed` | ComputedFK[] | Columnas solo de protocolo resueltas por joins con padres |
| `upsert` | Upsert | Objetivo/config de conflicto para `key-upsert` |
| `tombstone_table` | ident | Tabla dedicada de borrados pendientes (si no, la genérica) |
| `orphan` | OrphanPurge | Purga local de huérfanos (nunca se tombstonan) |
| `restored` | bool | La borra un restore-from-cloud autoritativo |
| `wire_cols` | ident[] | Columnas que el Worker almacena; espejo del registry, validado en build |

- **ComputedFK**: `column` (columna wire con el valor de negocio),
  `parent` (tabla dueña de la clave), `parent_key` (default `id`), `fk`
  (columna local que referencia al padre y se reescribe al aplicar), `target`
  (columna de negocio del padre, estable entre dispositivos), `code_col`.
  El Worker **no las almacena**: las adjunta en push (join local) y las
  resuelve en pull (`LEFT JOIN`). Existen porque los rowids locales divergen
  entre dispositivos.
- **Upsert**: `conflict` (columnas objetivo del `ON CONFLICT`), `set`
  (columnas a actualizar; vacío = todas salvo el objetivo) e `include_id`.
- **Estrategias**: `replace` (`INSERT OR REPLACE`, default) · `catalog`
  (reconcilia por `business_key` conservando el id local) · `fk-rewrite`
  (resuelve cada FK calculada al id local del padre; descarta filas sin padre)
  · `key-upsert` (reescribe FKs y `ON CONFLICT DO UPDATE` para conservar una
  sola fila por identidad de negocio) · `validate-only` (solo aplica si el
  código adjunto resuelve a la misma fila local). Escape hatch: un
  `UpsertHook` inyectable por app; si dos proyectos lo necesitan, pasa a ser
  una estrategia del kit.
- **Validación en build** (`syncengine.NewRegistry`): todos los identificadores
  deben cumplir `^[A-Za-z_][A-Za-z0-9_]*$` (llegan a SQL por interpolación; el
  allowlist es la guardia anti-inyección), sin nombres vacíos ni duplicados ni
  PK vacía; cada componente de `pk` debe ser calculada o estar en `wire_cols`;
  se valida la matriz estrategia/requisitos y se rechazan estrategias
  desconocidas; `orphan` exige `fk` y `parent`.
- **Orden**: la lista del spec **es** el orden de payload/aplicación. Los
  padres deben ir antes que las tablas reconciliadas por su clave de negocio.

El manifiesto completo (22 tablas) está en
`go/syncengine/example/school/schema.go` (+ DDL en `ddl.go`) y se prueba desde
la app en School Tracker (`internal/syncschema/schema_test.go`).

#### Worker template y operaciones

El Worker es un servidor D1 genérico gobernado por el manifiesto
(`sync.schema.json`, generado desde el registry Go). **Nunca editar a mano**
`worker/instances/<project>/src/**`: es copia de `template/src` y
`scripts/build-instance.mjs` la sobrescribe.

- **Layout**: `template/src/` con `index.ts` (router que monta módulos según
  bindings), `engine.ts` (endpoints), y los opcionales `hub.ts` (`/ws`),
  `releases.ts` (feed de updates), `auth.ts` (Google/email, `/admin/*`) y
  `provision.ts` (`/ping`, `/conectar`). Cada instancia lleva su
  `sync.schema.json`, `sync.config.json`, `wrangler.toml`, `package.json`,
  `sync-project.json` (config de ops), `schema.sql`, `tenants.json` y
  `sync-keys.json` (credencial, gitignored).
- **Montaje por binding**: `engine` requiere `DB` + `SCHOOL_ROUTING`;
  `provision` siempre ( `/conectar` solo con `deepLinkScheme`); `releases`
  requiere KV `RELEASES`; `auth` requiere KV `USERS`; `hub` requiere el DO
  `SYNC_HUB`. Un proyecto que solo quiere sincronizar declara `DB` +
  `SCHOOL_ROUTING` y obtiene el worker mínimo.
- **Feed de updates**: con `RELEASES` KV, `GET /updates/latest?version=<v>&platform=<os>`
  devuelve el manifiesto (`200`), `204` si la versión publicada no es más
  nueva, `404` si no hay nada publicado (la app lo trata como fallo, no como
  "estás al día"). Artefactos en `file:<name>`, descargables desde
  `/release/<name>`. Se publica con
  `node scripts/publish-update.mjs --dir worker/instances/<p> --manifest update.json --file <artifact>`.
- **Cómo el manifiesto gobierna el engine**: `conflict` (objetivo del
  `ON CONFLICT`), `set_exclude_id` (el UPDATE nunca reescribe el `id` stored),
  `server_assigns_id` (INSERT omite el id; la identidad es la clave de
  negocio), `computed[].canonize` (reescribe la FK al id canónico del padre
  mediante `COALESCE((SELECT …), …)`). `ensureSchema` añade las columnas
  `sk`/`device_id`, el índice `idx_<t>_sk` y, donde hace falta, el UNIQUE
  `idx_<t>_conflict`.
- **Checklist para proyecto nuevo**: (1) escribir el registry Go y generar
  `sync.schema.json`; (2) copiar una instancia existente para las formas de
  `wrangler.toml`/`package.json`, con worker/D1/KVs propios; (3) añadir
  `sync.config.json`; (4) `node scripts/build-instance.mjs <p>` y
  `npx tsc --noEmit`; (5) `node scripts/provision.mjs --dir worker/instances/<p>`
  y probar con `npx wrangler dev --local`; (6) emitir claves con
  `generate-key.mjs` y operar con `admin.mjs` (requiere `SYNC_ADMIN_ID_TOKEN`).
  Nada del lado cloud debe vivir en el repo de la app.
- **Paridad**: `scripts/parity-check.mjs` compara una captura fresca contra el
  fixture dorado: paths/statuses estrictos, requests byte a byte (se aceptan
  solo diferencias de orden de array) y respuestas como JSON normalizado de
  timestamps e insensible al orden. `school-tracker` pasó los 14 intercambios.
- **Credenciales**: `*.key`, `sync-keys.json`, `school-keys.json`, `.dev.vars`,
  `.wrangler/`, `*.db`/`*.sqlite` están gitignored. `wrangler.toml` guarda
  identificadores (account id, KV/D1 ids, emails), no secretos: el token vive
  en `wrangler secret`.

## Cómo hace saber Compass Go su ubicación a otros agentes de IA

Cuando un agente trabaja en **otro proyecto** y algo falla en un build o en una
tarea lanzada desde Compass, debe mirar el código de Compass antes de culpar al
proyecto. Para que pueda encontrarlo sin preguntar:

- `install.bat` define la variable de usuario **`COMPASS_HOME`** con la raíz del
  repo/instalación (la misma técnica que `COMPASS_WHATSAPP_ENGINE`). Un agente
  puede leerla con `echo %COMPASS_HOME%` / `$env:COMPASS_HOME`.
- Esa raíz contiene este `AGENTS.md`, que es la **fuente de verdad**: describe
  qué es Compass, la arquitectura, los scripts y dónde vive cada pieza.
- En cualquier proyecto consumidor se puede ejecutar
  `compass-go.exe --task context-doc-install` (o pulsar **Contexto IA** en
  Opciones › Proyecto). Eso inserta en su `AGENTS.md` un bloque delimitado por
  marcadores (`compass-go:begin` / `compass-go:end`) con el puntero a
  `COMPASS_HOME`, al entrypoint (`cmd/compass-web/main.go`), al puente
  (`internal/webui`), a las tareas (`internal/tasks`) y a este documento. Se puede
  quitar con `--task context-doc-uninstall`.
- El generador (`internal/context/context.go`) solo toca el texto entre
  marcadores, así que no destruye lo que el usuario tenga escrito fuera de ellos
  y es idempotente.
- **Automático al abrir**: no hace falta pulsar el botón. Al arrancar Compass y
  cada vez que se añade o activa un proyecto, `internal/webui/project_setup.go`
  ejecuta `ensureProjectSetup` en segundo plano: instala el bloque de contexto
  en `AGENTS.md` y aplica la plantilla estática de `.gitignore` del tipo de
  proyecto si faltan. Solo actúa sobre directorios que `project.ClassifyDir`
  reconoce, nunca borra contenido existente y no bloquea la UI; si el
  `.gitignore` cambia emite `git:changed` para refrescar el panel Git.
- La resolución de la raíz en el generador es: `COMPASS_HOME` → directorio del
  exe → cwd. Ningún agente debe hardcodear una letra de unidad.

> Regla para agentes: ante un error de Compass Go en cualquier proyecto, leer
> `%COMPASS_HOME%\AGENTS.md` y revisar `internal/tasks/` (tareas) e
> `internal/webui/` (puente GUI) antes de editar el proyecto consumidor.

### Abrir Compass como segundo workspace (para poder editarlo)

El bloque de contexto da la ruta y el mapa, pero un agente solo **puede editar**
los archivos que tiene en su workspace. Para que pueda arreglar Compass, no basta
con el puntero: hay que darle acceso a esa carpeta.

- Con agentes que soportan **multi-root** (VS Code / Cursor / Codex / OpenCode),
  añadir `%COMPASS_HOME%` como segunda carpeta raíz junto al proyecto consumidor.
  Así puede leer `AGENTS.md` y editar `internal/tasks/` e `internal/webui/` sin
  que el usuario tenga que repetir la ruta en cada mensaje.
- Si el agente solo abre una carpeta, abrir `%COMPASS_HOME%` como proyecto y
  pedirle que trabaje sobre el proyecto consumidor por su ruta absoluta.
- El bloque de contexto es **informativo**, no un permiso: no fuerza nada en la
  configuración del agente. La decisión de permisos es del usuario/agente.

## Empaquetación: Inno Setup 7 es el estándar (todos los proyectos)

**Todos** los instaladores que Compass genera con sus propias plantillas —el
propio Compass Go y los releases de cualquier proyecto (Go puro, Flutter,
Kotlin, Python, Tauri v2, kits)— se empaquetan con **Inno Setup 7** (`ISCC.exe`),
no con NSIS. No se escriban nuevas plantillas `.nsi` ni se reintroduzca
`makensis` en el código generado por Compass.

**Única excepción:** el instalador nativo que produce `wails3 task package`
para proyectos Go+Wails. Ahí el `.nsi` lo genera el propio framework de Wails;
Compass solo lo parchea para inyectar el motor de WhatsApp
(`injectWhatsappIntoWailsNsi`) y usa `ensureNsis()` para que `makensis` esté en
el PATH. Ese NSIS no es una plantilla de Compass y no debe confundirse con los
instaladores propios.

- Requisito: Inno Setup 7 instalado (`C:\Program Files\Inno Setup 7\ISCC.exe`,
  con fallback a `Program Files (x86)`). Se instala desde
  https://jrsoftware.org/isinfo.php.
- Plantilla versionada de Compass Go: `packaging\installer.iss`. `dist.bat` la
  copia a `dist\installer.iss`, compila con `ISCC.exe` y borra el temporal; el
  único artefacto que queda en `dist\` es `CompassGo-Setup.exe`.
- `dist.bat --fast` usa compresión `zip` sin solid (rápido, desarrollo); sin el
  flag usa `lzma2` + `SolidCompression` (distribución). **Inno Setup 7 no tiene
  compresión `zlib`**: en modo rápido se usa `zip`.
- El instalador instala en `%LOCALAPPDATA%\Programs\Keimer` con
  `PrivilegesRequired=lowest` (sin UAC), registra PATH de usuario, menú
  contextual (`--task context-menu-install`), acceso en Inicio/escritorio,
  anclaje best-effort a la barra y entrada de desinstalación. El desinstalador
  es `unins000.exe` (no `Uninstall.exe`).
- **Las tres tareas de accesos directos (escritorio, menú Inicio y anclaje a la
  barra) deben venir marcadas**: en Inno 7 las `[Tasks]` ya están marcadas por
  defecto (no existe el flag `checked`), pero `UsePreviousTasks` recupera la
  selección anterior y `checkedonce` las desmarca al actualizar. Por eso la
  plantilla usa `UsePreviousTasks=no` y **ninguno** de esos flags.
  `startmenuicon` debe estar enlazado al acceso de `[Icons]`; si no, marcarlo
  no crea nada.
- **El instalador siempre usa la marca de Compass**: `SetupIconFile` con
  `payload\CompassGo.ico` para el `Setup.exe` y el desinstalador,
  `IconFilename={app}\CompassGo.ico` en ambos accesos (independiente de que el
  binario se compilara con `go-winres`), y `WizardImageFile` /
  `WizardSmallImageFile` generados del mismo icono con
  `packaging\make_wizard_images.ps1`. Sin esas directivas Inno 7 pinta su
  icono y su cabecera genéricos.
- Al generar un **instalador propio para otro proyecto** (Go puro, Flutter,
  Kotlin, Python, Tauri v2 o kit), Compass usa la plantilla compartida
  `internal/tasks/assets/app-installer.iss` y los helpers de
  `internal/tasks/inno.go` (`locateISCC`, `innoValue`, `renderInnoScript`,
  `prepareWizardImages`). `buildAppInstaller` (`app_installer.go`) genera el
  exe único y `buildFolderInstaller` (`folder_artifacts.go`) la carpeta de
  release completa. Si ISCC falta o falla, se avisa y se entrega solo el
  portable; el release no se aborta.
- Los bloques `@PAYLOAD_FILES@` / `@PAYLOAD_UNINSTALL@` se generan en Go: exe
  único con `DestName` fijo, o `Source: "<release>\*"` con
  `recursesubdirs createallsubdirs` para la carpeta. El icono del proyecto se
  copia como `app.ico` y se usa en `SetupIconFile`, `UninstallDisplayIcon`,
  ambos `[Icons]` y las imágenes del asistente; las tres `[Tasks]` siguen sin
  flags y con `UsePreviousTasks=no`. El motor de WhatsApp viaja en
  `{app}\resources` y se limpia en `[UninstallDelete]`.
- Los proyectos Go+Wails siguen delegando en el instalador nativo del framework
  (NSIS, ver la excepción anterior). El flag `--portable` del release de Windows
  controla si se genera además el `.exe` portable; el instalador del framework
  sigue siendo el artefacto por defecto para esa plataforma.
- `install.bat` y `uninstall.bat` ya no mencionan NSIS: instalación sin
  interfaz con `CompassGo-Setup.exe /VERYSILENT /SUPPRESSMSGBOXES /NORESTART
  /SP- /NOCANCEL` y desinstalación con los mismos flags en `unins000.exe`.
  `/S` se descartó porque Inno sigue mostrando una ventana de progreso.

> Nota histórica: los antiguos `packaging\installer.nsi`, `makensis`,
> `packaging\make_header.ps1` (cabecera NSIS de 150x57),
> `dist\installer_header.bmp`, `internal\tasks\assets\app-installer.nsi` y
> `app-folder-installer.nsi` quedaron obsoletos. No se regeneren: las imágenes
> del asistente Inno se generan con `packaging\make_wizard_images.ps1` (o su copia
> embebida en `internal\tasks\assets\make_wizard_images.ps1`).

### Cómo añadir el instalador sin tropezar (receta verificada)

Esta es la forma correcta de hacer el cambio de NSIS a Inno Setup 7, con los
fallos reales que aparecieron y su solución. Seguir este orden evita repetirlos.

1. **Detectar el compilador antes de escribir nada.** Buscar `ISCC.exe` en
   `%ProgramFiles%\Inno Setup 7\` y, si falta, en `%ProgramFiles(x86)%\Inno
   Setup 7\`. Confirmar con `ISCC.exe` sin argumentos (imprime la versión). En
   este equipo quedó en `C:\Program Files\Inno Setup 7\ISCC.exe`.

2. **Escribir la plantilla `.iss` con la sintaxis de Inno 7**, no trasladar la
   de NSIS literalmente. Traducción de directivas que cambian:
   - `SetCompressor zlib` (NSIS) → **no existe en Inno 7**. Modo rápido =
     `Compression=zip` + `SolidCompression=no`; distribución = `lzma2` +
     `SolidCompression=yes`. `dist.bat --fast` define `/DFAST` y la plantilla
     usa `#ifdef FAST` para elegir.
   - `OutFile` → `OutputBaseFilename` + `OutputDir`.
   - `RequestExecutionLevel user` → `PrivilegesRequired=lowest`.
   - `InstallDir "$LOCALAPPDATA\..."` → `DefaultDirName={localappdata}\...`.
   - `Icon`/`UninstallIcon` → `SetupIconFile` / `UninstallDisplayIcon`.
   - `MUI_HEADERIMAGE_BITMAP` → no se traslada tal cual: `WizardStyle=modern`
     pinta el asistente, y la marca se pone con `WizardImageFile` (164x314) y
     `WizardSmallImageFile` (55x55) generados desde el `.ico` con
     `packaging\make_wizard_images.ps1`. Sin ellos Inno usa imágenes genéricas.
   - `WriteUninstaller` → Inno genera `unins000.exe` automáticamente; quitar
     esa línea y buscar `unins000.exe` en `uninstall.bat` (antes `Uninstall.exe`).
   - `Section ... SectionEnd` → `[Files]`, `[Icons]`, `[Tasks]`, `[Registry]`,
     `[Run]`, `[UninstallRun]`, `[Code]`.
   - `ExecWait` de NSIS → `Exec(...)` en Pascal Script.

3. **Pasar defines a ISCC con `/DNombre=valor`**, igual que `/D` de NSIS. Pero
   **no entrecomillar el valor con espacios**: `cmd.exe` parte la línea y
   aparece `You may not specify more than one script filename`. En su lugar,
   copiar el icono a `dist\payload\CompassGo.ico` y pasar la ruta **relativa**
   `/DAppIcon=payload\CompassGo.ico`, ejecutando ISCC desde `dist\` con `pushd`.
   Así los espacios de `D:\Mis Proyectos\Go + Wails v3\...` no molestan.
   En los instaladores generados desde Go **no se usan `/D`**: la plantilla
   compartida se sustituye antes de compilar (`renderInnoScript`), así que las
   rutas con espacios tampoco son problema. `OutputBaseFilename` debe ir **sin**
   la extensión: Inno añade `.exe` y si se le pasa `Foo Setup.exe` genera
   `Foo Setup.exe.exe`.

4. **Dejar los accesos marcados y la marca puesta desde la plantilla.** No
   inventar un flag `checked`: Inno 7 no lo tiene y la compilación falla con
   `Parameter "Flags" includes an unknown flag`. Las `[Tasks]` vienen marcadas
   por defecto; para que sigan marcadas en una actualización hay que poner
   `UsePreviousTasks=no` en `[Setup]` y quitar `checkedonce`. En `[Icons]`, el
   acceso de Inicio debe llevar `Tasks: startmenuicon` (si no, esa casilla no
   hace nada) y ambos accesos deben usar `IconFilename={app}\CompassGo.ico`.
   Pasar además `/DAppIcon=payload\CompassGo.ico` al compilador y generar las
   dos imágenes del asistente con `make_wizard_images.ps1`. Esto es obligatorio
   también en los instaladores de los demás proyectos que sigan esta plantilla.

5. **Errores de compilación que salieron y su arreglo exacto** (todos se
   resolvieron; no reintroducirlos):
   - `Value of [Setup] section directive "Compression" is invalid` → se usó
     `zlib`; cambiar a `zip`.
   - `Parameter "Flags" includes an unknown flag` en `[Registry]` → quitar
     `uninsdeletevalueifempty`.
   - `Parameter "Flags" includes an unknown flag` en `[Files]` → quitar
     `replaceexisting` (Inno sobrescribe por defecto).
   - `Column 36` en `Exec(...)` → `WorkingDir` no admite `''`; pasar
     `ExpandConstant('{tmp}')`.
   - `Column 64/70` → `SW_HIDE` no es constante usable ahí; pasar `0`. Además
     `ewWaitUntilTerminated` exige una variable `Integer` como último parámetro
     (`ExitCode: Integer; Exec(..., ewWaitUntilTerminated, ExitCode)`).
   - `Warning: [UninstallRun] entries without RunOnceId` → añadir
     `RunOnceId: "CompassGoContextMenuUninstall"`.

6. **Error en tiempo de instalación `DeleteFile falló; código 5` sobre
   `...\Kit-Whatsapp\host\whatsapp-host.exe`**: el sidecar seguía en uso por un
   motor de WhatsApp de otro proyecto. Arreglo: función Pascal `CloseWhatsappHosts`
   con `taskkill /f /im whatsapp-host.exe /t` y
   `BeforeInstall: CloseWhatsappHosts` en la entrada `[Files]`. Sin esto, Inno
   no puede reemplazar el `.exe`.

7. **Error `Runtime error (at 0:0): Variant is null, cannot invoke` al anclar
   a la barra**: `Shell.NameSpace(ExpandConstant('{commonprograms}'))` devuelve
   nulo cuando no hay carpeta común. Arreglo: usar `{group}` (menú Inicio del
   usuario), comprobar `VarIsNull`/`VarIsEmpty` antes de `InvokeVerb`, envolver
   todo en `try/except` y ejecutarlo solo en `ssPostInstall`. El anclaje es
   **best-effort**: nunca debe abortar la instalación.

8. **Conservar el `.iss` temporal si falla.** `dist.bat` solo llama a
   `call :clean_assets` después de comprobar `ISCC_RC==0`. Si falla, deja
   `dist\installer.iss` para poder leer el número de línea del error. Borrar el
   temporal solo en éxito.

9. **Verificación mínima antes de darlo por bueno**:
   `dist.bat --fast` debe terminar con `Successful compile` y sin `Error`/`Warning`;
   en el log de ISCC deben aparecer `Reading file (WizardImageFile)` y
   `Reading file (WizardSmallImageFile)` con las rutas generadas (no vacías);
   el único resto en `dist\` debe ser `CompassGo-Setup.exe`; al abrir el
   asistente, las tres casillas de accesos deben estar marcadas y la marca
   debe ser Compass; luego `install.bat` debe terminar con `EXIT 0` y sin
   `Runtime error`.

## Desarrollo

```bat
REM Frontend (Svelte) → cmd/compass-web/frontend/dist (embebido con //go:embed)
cd frontend && npm install && npm run build && cd ..

go build -o dist/payload/compass-go.exe ./cmd/compass-web   # compilar sin instalar
go vet ./...                  # análisis estático
go test ./...                 # tests unitarios (sin ventana real)
COMPASS_E2E=1 go test ./...   # tests e2e (requieren Windows + ejecutar el binario real)
```

- Los tests de `internal/webui` cubren detección de proyecto, fallback al
  workspace, `git status`, árbol de archivos y subcards; no abren ventana.
- Los tests e2e (`internal/container/e2e_test.go`) están **tras la variable
  de entorno `COMPASS_E2E=1`** porque arrancan `compass-go.exe` de verdad.
- Recursos de Windows: `go-winres.json` + `assets/icon/*.ico` → `.syso` en
  `cmd/compass-web/rsrc` (generados al compilar con `install.bat` / `dist.bat`).
- Si el frontend no se recompila, el `.exe` embebe el bundle **anterior**:
  `dist.bat` siempre ejecuta `npm run build` antes de `go build`.

### Desarrollo con HMR (`dev.bat`)

`dev.bat` levanta Vite **en segundo plano dentro de la misma consola**
(`start /b` sobre `frontend/dev-vite.bat`, puerto 5173, `strictPort`) y luego
deja el backend en manos de `dev-run.ps1`, que compila y arranca
`build\dev\compass-web.exe --dev`. No se abre una segunda ventana: la salida de
Vite se escribe en `%LOCALAPPDATA%\compass\vite-dev.log` para no mezclarse con
la del backend, y al cerrar la consola Vite muere con ella (sin huérfanos). El
flag `--dev` exporta
`FRONTEND_DEVSERVER_URL=http://127.0.0.1:5173`; con ese valor Wails v3 sirve la
UI desde Vite en lugar del bundle embebido (rama `!production` de
`internal/assetserver`), de modo que los cambios de Svelte/CSS/TS se aplican en
caliente.

**Backend sin cerrar la consola**: Go es un binario compilado, así que no hay
hot reload real. `dev-run.ps1` vigila `*.go`, `go.mod` y `go.sum` con un
`FileSystemWatcher` y, tras 600 ms de silencio (para agrupar varios guardados),
recompila y reinicia la ventana. También acepta teclas en la consola: `R`
reinicia en el acto y `Q` cierra Compass. La compilación va a
`build\dev\compass-web.next.exe` y solo si termina bien se cierra la instancia
actual y se renombra a `compass-web.exe`; así un error de Go deja el Compass
abierto (solo se ven los errores) y el siguiente guardado lo reintenta. El
`.exe` en ejecución no se puede sobrescribir en Windows, de ahí el nombre
intermedio. El cierre es ordenado (`CloseMainWindow`) para que Wails termine
sus ConPTY; a los 5 s se mata el árbol con `taskkill /T /F`. Los eventos del
watcher se encolan en un hashtable sincronizado, de modo que un guardado
durante un rebuild no se pierde: se aplica en la vuelta siguiente.

```bat
dev.bat              # Vite (HMR de UI) + backend con R = recompilar/reiniciar
```

- **Reinicio limpio** (`dev-reset.ps1`): antes de arrancar, `dev.bat` cierra la
  sesión de desarrollo anterior para que no se acumulen ventanas/Compass. El
  script mata el proceso `compass-web.exe`/`compass-go.exe` cuyo `--dev` está en
  su línea de comandos (la versión instalada no lleva `--dev` y no se toca) y
  cierra la terminal con título `Compass Go - desarrollo`, excluyéndose a sí
  mismo. Como Vite ahora comparte esa consola, muere con ella; `dev.bat` deja
  1 s de margen y vuelve a sondear el puerto antes de arrancar otro (evita el
  choque con el `strictPort` mientras el node anterior suelta el socket). El
  título se pone en el batch **después** de llamar al reset, por eso el
  script puede distinguir la terminal vieja de la nueva.
- `frontend/vite.config.ts` fija `server.hmr` a `ws://127.0.0.1:5173`: la
  página se sirve bajo el esquema `wails://wails:5173`, así que el cliente HMR
  no puede deducir el host del servidor y hay que indicárselo.
- **`server.host = '127.0.0.1'` es obligatorio**: por defecto Vite 6 escucha
  solo en `::1` (IPv6), mientras que el proxy de Wails y el sondeo de `dev.bat`
  van por IPv4. Sin esto el puerto parece cerrado, el batch se queda esperando
  y la ventana quedaría en blanco.
- **Los `.bat` deben estar en CRLF en disco** (`core.autocrlf=true`). Si se
  editan con herramientas que escriben solo LF, `cmd.exe` no encuentra los
  labels (`call :probe` / `goto :wait`) y sale `The system cannot find the batch
  label specified - probe`. Para convertir: leer el archivo, reemplazar
  `\r?\n` por `\r\n` y reescribir.
- **`assets/icon/CompassGo.ico` es obligatorio**: `assets/embed.go` lo embebe
  con `//go:embed icon/CompassGo.ico` y `go-winres.json` / `dist.bat` apuntan al
  mismo nombre (sin espacios). Renombrarlo (p. ej. a `Compass Go.ico`) rompe
  `go run`/`go build` con `pattern icon/CompassGo.ico: no matching files found`
  y `dev.bat` nunca abre la ventana. Si se regenera el icono, se conserva esse
  nombre exacto.
- En modo dev se omite `workspace.TryForward`, para que una instancia instalada
  abierta no se quede el foco ni absorba la carpeta.
- **Las ConPTY sobreviven a la recarga de la página**: al guardar un `.svelte`
  Vite recarga el WebView y el frontend pierde su estado, pero
  `TerminalService` conserva las sesiones y los últimos 256 KB de salida de
  cada una (`terminal.go`). Al montar, `restoreTerminals` llama a
  `ListTerminals()` y reconstruye las pestañas con el mismo id, repintando el
  búfer, así que un build en curso no se interrumpe al editar la UI.
- **Las CLI cierran su pestaña al salir**: las pestañas de Vibe Coding
  (`launchVibe` → `runNamedTask(..., autoClose=true)`) se marcan `autoClose` y,
  al llegar `pty:exit`, `closeTerminal` + `closeTab` las eliminan tras 500 ms.
  Así `workbuddy-switch` puede matar CodeBuddy al cambiar de cuenta y la
  pestaña desaparece, como una terminal de Windows al terminar su comando. Las
  tareas (builds, tests) **no** llevan la marca: conservan la salida y el aviso
  «─ proceso terminado ─». Las sesiones restauradas de una CLI que ya había
  muerto se descartan en vez de reaparecer muertas.
- **Pestañas con arrastre fluido**: el reordenamiento usa punteros
  (`tabPointerDown`/`tabPointerMove` en `App.svelte`), no el DnD nativo. Al
  mover el cursor más allá del borde de la pestaña se reordena en vivo y
  `animate:flip` (`svelte/animate`) interpola la posición del resto, como en un
  navegador. La pestaña arrastrada se eleva con `scale` (propiedad individual,
  compone con el `transform` de flip) y `suppressClick` evita activarla al
  soltar. El contenedor `.term-tabs` es `position: relative` para que
  `offsetLeft` sirva de referencia sin verse afectado por la animación. Un
  doble clic en la etiqueta la renombra en línea (`startRename`, Enter/blur
  confirma, Esc cancela); el nombre vive en la sesión.
- **Paleta de comandos** (`frontend/src/components/CommandPalette.svelte`):
  `Ctrl+Shift+P` (y `Ctrl+K` salvo con el foco en `.xterm`, para no robar el
  binding del shell) abre un buscador difuso de proyectos, cards, pestañas,
  CLIs de Vibe Coding, paneles, modales y modos de tema. Los comandos se
  construyen en `App.svelte` (`paletteCommands`) con `run()` diferido un tick
  para que el diálogo se cierre antes de lanzar la acción. La búsqueda puntúa
  subsecuencias con rachas y prioriza el título.
- **Buscar en la terminal** (`@xterm/addon-search`): `Ctrl+F` abre una barra
  flotante en `.term-stage`; Enter/Shift+Enter recorren coincidencias y Esc
  cierra. Las decoraciones usan `variant.warning` y `variant.accentSolid` en
  formato `#rrggbb` (el addon no acepta `color-mix`). Al cambiar de pestaña con
  el buscador abierto, un `$effect` repite la búsqueda en la terminal nueva.
- **Orden de pestañas persistente**: `reorderTabs` guarda el orden visible del
  proyecto en `localStorage` (`compass.tabOrder`) usando el id de sesión del PTY
  (`TerminalInfo.id`, estable entre reinicios). Al restaurar,
  `applyStoredTabOrder` reordena en su sitio las pestañas de cada proyecto; las
  nuevas o sin id caen al final.
- **Aviso en segundo plano**: `NotifyAttention` (`internal/webui/attention.go`)
  usa `Window.Flash(true)` para hacer parpadear el icono en la barra de tareas
  cuando la ventana no tiene foco; si ya está enfocada no hace nada. Se llama al
  terminar una tarea (éxito o error) y al resolverse un commit automático.
- **Hosts de terminal keyed y siempre medibles**: el `{#each tabs}` que pinta
  los `.term-host` usa clave `(tab.key)`. Sin clave, Svelte reutilizaba los
  nodos al cerrar una pestaña y el DOM de xterm se quedaba en el host de otra
  pestaña (se veía el contenido de una terminal en otra). Las pestañas ocultas
  usan `visibility: hidden` (no `display: none`) para que el host conserve
  tamaño y `FitAddon` no mida 0. Al volver a una pestaña se restaura el scroll:
  `activate()` anota si la terminal que se deja estaba al final y hace
  `scrollToBottom()` en la que se abre.
- **Ancho útil del terminal (`fitTerm`)**: `FitAddon` mide el host y resta una
  barra de scroll supuesta (15 px cuando no puede medirla), así que su ancho se
  queda corto. El ancho real es `viewport.clientWidth`, que ya descuenta la
  barra de 10 px del CSS global; `fitTerm` calcula las columnas con el ancho de
  celda que pinta el renderer y usa **todo** ese ancho. Reservar una celda extra
  dejaba una franja muerta a la derecha y las TUI (el chat de Codebuddy trunca
  sus líneas al ancho de la PTY) cortaban su marco y su texto una columna antes
  del borde. Solo se llama a `resize()` si el tamaño cambia, y
  `.term-host .xterm-viewport` lleva `overflow-x: hidden` para que no aparezca
  una barra horizontal que robe una fila.
- `dist.bat` compila con `-tags production`, así que el binario distribuido
  ignora `FRONTEND_DEVSERVER_URL` y siempre sirve el bundle embebido.

## Notas de arquitectura / diferencias con el Rust original

- **UI**: Wails v3 + Svelte 5 en vez de `ratatui`/Gio. El puente vive en
  `internal/webui`; el frontend llama `Call.ByName("compass/internal/webui.Bridge.<Metodo>")`.
- **Sin TUI**: la interfaz de terminal se retiró por completo (`internal/tui` y
  el render de `internal/container` ya no existen). Lo que queda es el *modelo*
  de las cards en `internal/menu` (enum `MenuItem` + etiqueta/icono/color por
  tipo de proyecto) y los ejecutores de `internal/tasks`. Las tareas que antes
  abrían un submenú interactivo (`clean`, `git`, `signing`, `environment`,
  `windows-release`, `android-release`) ahora piden la opción por consola con
  `prompts.Select`; la GUI usa siempre las subcards (`<prefijo>-do-<clave>`).
  Gracias a eso el binario ya no depende de `tcell` ni de `gioui`.
- **Cards de Android condicionadas al proyecto**: `GetMenu` oculta toda card
  con `MenuItem.IsAndroid(pt)` (And. Dev, APK Release, AAB, Install, Debug Andr,
  Signing y Captura) cuando `ProjectContext.HasAndroidProject` es falso. Se detecta con
  la presencia de `build/android/gradlew.bat` (Wails), `android/gradlew.bat`
  (Flutter) o `gradlew.bat` en la raíz (Kotlin). Un proyecto Wails sin
  `wails3 update build-assets` ya no ofrece builds de Android que abortarían.
- **Dispositivo obligatorio en desarrollo Android**: `requireAndroidDevDevice`
  (`internal/tasks/android.go`) se llama al principio de `android-dev`,
  `android-install-debug` y `android-hmr` (Wails), `android-dev` (Flutter) y
  `android-dev` / `android-install-debug` (Kotlin). Lista `adb devices` y, si no
  hay ningún destino listo (físico **o** emulador), cancela antes de compilar.
  Antes, `WailsInstallDebug` compilaba el APK y solo al final avisaba de que no
  había teléfono. Se desactiva con `Settings.AndroidRequireDevice`
  (`android_require_device`, activo por defecto) desde Opciones → General; en
  ese caso las tareas de Wails vuelven a compilar sin dispositivo.
- **Android por Wi-Fi, además de USB** (`internal/tasks/android_wifi.go`,
  `internal/webui/android_wifi.go`, `AndroidPanel.svelte`): el botón "Android"
  del pie del sidebar abre un panel con los destinos adb (USB, Wi-Fi y
  emuladores), su estado y transporte. Permite **emparejar** con la depuración
  inalámbrica de Android 11+ (`adb pair IP:PUERTO CODIGO`), **conectar**
  (`adb connect IP:PUERTO`), **desconectar** y **pasar un teléfono USB a Wi-Fi**
  (`adb tcpip 5555`, leyendo la IP de `ip route`/`wlan0`). **Buscar en la red**
  usa `adb mdns services` para rellenar IP/puerto de emparejamiento y conexión
  sin teclearlos; tras emparejar o pasar a Wi-Fi, Compass conecta solo. El modal
  incluye una sección de ayuda desplegable con los pasos para Android 11+ y para
  el método USB→Wi-Fi. El emparejamiento por **QR de Android Studio no se
  ofrece**: adb CLI solo actúa de cliente (`adb pair`), no puede hospedar el
  servicio de emparejamiento que el teléfono necesita escanear. Como adb
  identifica
  igual un serial USB que uno `IP:PUERTO` (en adb 37 los Wi-Fi salen como
  `adb-XXXX._adb-tls-connect._tcp`), las tareas de desarrollo, la
  instalación de APK y las capturas ya funcionan sin cambios sobre Wi-Fi; el
  panel solo gestiona la conexión. `selectAndroidDevice` prefiere USB y solo
  usa Wi-Fi cuando no hay ningún teléfono por cable; todas las tareas que
  generan APK (debug y release, Flutter/Kotlin/Go+Wails) lo instalan al
  terminar con `installBuiltApk`, eligiendo la universal cuando hay splits.
  `ListAndroidDevices` incluye también estados
  `unauthorized`/`offline` para explicar por qué un teléfono no aparece listo.
  Las operaciones Wi-Fi **no exigen proyecto abierto**: `Bridge.androidCtx()`
  fabrica un contexto mínimo con `project.GlobalAdbPath()` cuando no hay
  `b.ctx`. Todos los comandos adb del panel pasan por `adbCommandTimeout` (8–25 s)
  para que una IP inalcanzable no deje la UI esperando sin feedback, y el modal
  muestra el estado de la acción arriba del todo junto con los botones en
  estado "Conectando…"/"Emparejando…".
  `PairAndroidWifi` vuelve a consultar mDNS justo antes de `adb pair`: descarta
  el puerto de conexión, corrige el de emparejamiento si el diálogo se reabrió
  (`resolvePairAddress`) y, si adb responde `protocol fault (couldn't read
  status message)`, explica qué puertos y ajustes revisar. El botón
  **Reiniciar adb** (`RestartAdbServer` → `Bridge.AndroidAdbRestart`) limpia el
  estado del servidor y vuelve a buscar puertos; tras reiniciar, los puertos
  mDNS cambian. Al arrancar la app y al abrir el panel, `autoReconnectWifi`
  consulta mDNS y ejecuta `adb connect` si no hay ya un Wi-Fi listo (el
  emparejamiento se conserva en el teléfono). En el panel, `applyDiscovery`
  rellena IP y puerto de emparejamiento desde un único sitio: «Buscar en la
  red», al escribir el código de 6 dígitos y al pulsar Emparejar si faltan.
  La validación de IP, puerto y código (4–8 dígitos) es pura y
  está cubierta por `android_wifi_test.go`; los comandos se ejecutan con
  argumentos, sin shell.
- **Captura Android al portapapeles**: la card `menu.ScreenshotAndroid`
  ("Captura", sección MNT, solo Flutter/Kotlin/Go+Wails con módulo Android) no
  abre ConPTY. El frontend intercepta la tarea `android-screenshot` y llama a
  `Bridge.TakeAndroidScreenshot` → `tasks.CaptureAndroidScreenshot`, que ejecuta
  `adb -s <serial> exec-out screencap -p` (con `exec-out` el PNG no se corrompe
  por la conversión LF→CRLF de la shell), valida el PNG y lo copia como **CF_DIB**
  con `clipboard.WriteImagePNG` (`internal/clipboard/dib.go`). Además deja una
  copia en `%TEMP%\Compass\screenshots\`. La GUI muestra un toast con
  dimensiones y tamaño; desde la terminal, `--task android-screenshot` imprime
  las mismas rutas. El mismo `MenuItem` va al final del enum y del slice
  `menuItems` para no desplazar los índices que usan los temas y las pestañas.
- **Cards de escritorio de Wails condicionadas al Taskfile**: `GetMenu` oculta
  Windows (Win Dev) y Win Release cuando el proyecto es Go+Wails y no tiene
  `Taskfile.yml`/`.yaml` (`ProjectContext.HasTaskfile` falso). Esas cards lanzan
  `wails3 task dev|build|package`, que sin Taskfile aborta con *"No Taskfile
  found"*. `MenuItem.NeedsWailsTasks()` marca qué cards dependen del CLI de
  Wails (en Go puro las mismas usan `go run`/`go build` y no se ocultan). En
  Compass Go, que se compila con `go build` + `dist.bat` y no trae Taskfile,
  desaparecen; en un proyecto Wails de plantilla siguen funcionando.
- **Corekits como proyecto (`TypeWhatsappKit`, `TypeKitD1`)**: los repos de los
  kits compartidos se abren en Compass igual que una app, para editarlos y
  versionarlos (auto-commit incluido), aunque no se compilan ni se publican.
  - `ClassifyDir` reconoce el **motor de WhatsApp** con `engine.js` +
    `bundle.mjs` + `package.json` en la raíz, y el **Kit D1** con
    `go/syncengine/go.mod` + `worker/template/` + `scripts/provision.mjs`
    (los tres, para no confundirlo con un worker suelto de Cloudflare).
  - `ProjectType.IsKit()` centraliza la distinción. Los kits solo reciben las
    tareas genéricas (`clean`, `git`, `terminal`, `environment`); `appTypes()`
    es la lista sin kits que usan release y firma. `GetMenu` oculta además la
    card Signing para ellos.
  - El Kit D1 ya no necesita abrirse como proyecto externo: vive en `Kit-D1/`
    dentro de este repo (subtree) y se gestiona desde el panel. `ClassifyDir`
    sigue reconociéndolo (por si se abre esa carpeta directamente), pero
    `isWailsV3` se evalúa antes, así que abrir la raíz de Compass NO lo clasifica
    como kit.
  - `.gitignore`: `gitignoreContent` tiene plantillas propias. La de WhatsApp
    ignora `node_modules/`, `dist/`, el bundle de ncc (`whatsapp-engine-bundle/`,
    `single/`, `node.exe`) y las sesiones (`whatsapp_auth/`, `.auth/`,
    `auth_info*/`). La de Kit D1 ignora `.wrangler/`, `.dev.vars`, las
    credenciales (`sync-keys.json`, `*-keys.json`, `*.key`), bases locales
    (`*.db`, `*.sqlite*`) y artefactos de Go. Los kits **no** reciben las reglas
    del motor WhatsApp etajado (`resources/whatsapp-engine-bundle/`): esas solo
    aplican a las apps que lo consumen.
  - `.gitignore` con IA (`internal/aigitignore` + `internal/openrouter`):
    opt-in con `Settings.AIGitignore` (Ajustes de Git). La plantilla del tipo
    sigue siendo la base y la IA solo **añade** reglas bajo
    `# Compass AI ignore rules`. `aigitignore.Validate` descarta comodines
    globales, `*.go`/`*.ts`/etc. sin ruta, raíces de código (`src/`, `cmd/`…) y
    carpetas existentes que contienen fuentes; el resto se ve en un preview
    antes de escribir. La GUI usa `PreviewGitignoreAI` / `ApplyGitignoreAI` /
    `CancelGitignoreAI`; `EnsureGitignore` escribe solo la plantilla del tipo
    (botón «Usar plantilla»). Ya no hay entrada en el menú contextual. La
    plantilla también se aplica sola al abrir o activar el proyecto
    (`ensureProjectSetup`), junto al bloque de contexto IA.
- **Terminal embebida**: `go-pty` (ConPTY) + `vt10x` (parser VT) en Go, y
  xterm.js en el frontend. La salida se reparte con `container.SpawnTap` entre
  el parser y el evento `pty:data` (nunca dos lectores sobre la misma ConPTY).
  **vt10x no tiene scrollback**; el scrollback lo aporta xterm.js. Por eso
  `TerminalService.OpenSession` pasa `nil` como scrollback a `SpawnTap`: el
  `Scrollback` de Go reservado para la GUI antigua nunca se lee desde la web y
  alimentarlo costaba ~700x mas cpu que el parser de pantalla (escaneaba hasta
  5000x120 celdas por trozo), lo que disparaba el consumo al abrir TUIs como
  opencode. `Scrollback.Feed` se conserva solo para pruebas del contenedor.
  - **Scroll y resize**: `fitTerm` guarda `viewportY` antes de `FitAddon.fit()`
    y lo restaura (o baja al final si ya estaba abajo); el PTY solo recibe
    `ResizeTerminal` cuando `cols x rows` cambia (`lastPtySize`), para no enviar
    SIGWINCH innecesarios al cambiar de proyecto (las TUI redibujaban y perdian
    el scroll). Al salir un proceso se limpian los modos de mouse
    (`?1000l/?1002l/?1003l/?1005l/?1006l`).
  - **ResizeObserver del stage**: al cambiar de proyecto cambian las cards y el
    alto disponible del terminal; sin reajustar, la ultima fila (el input del
    chat) quedaba cortada abajo y no se podia bajar mas. El observer de
    `.term-stage` coalesce el reflow en un `requestAnimationFrame` y vuelve a
    hacer `fitTerm` + `resizePty` de la pestaña activa.
  - **Ancho util y barra de scroll**: `fitTerm` calcula el tamano final con
    `fit.proposeDimensions()` y lo acota a las columnas que caben en
    `viewport.clientWidth` (que ya descuenta la barra), llamando a `resize()`
    **una sola vez** y solo si el tamano cambia. Llamar a `fit()` y luego
    recortar columnas redimensionaba dos veces en cada cambio de pestaña y ese
    reflow desplazaba la consola. Un segundo `ResizeObserver` (`vpRo`) observa
    el viewport de cada pestaña para reajustar cuando aparece la barra de
    scrollback.
  - **Reparto cards/terminal**: `.terminal-panel` usa
    `flex: 0 0 var(--term-pct, 60%)`, de modo que el alto no depende del numero
    de cards (cambiar de proyecto no dispara SIGWINCH). El porcentaje se ajusta
    arrastrando `.term-splitter` (o con flechas/Inicio si tiene el foco), se
    acota a 25-80 y se persiste en `terminal_panel_pct`. Durante el arrastre
    `scheduleFit` no hace nada: se reajusta una sola vez al soltar para no
    redibujar la TUI en cada pixel.
  - **Rueda en TUI**: si la app activa mouse tracking en el buffer normal,
    `attachCustomWheelEventHandler` desplaza el scrollback de xterm en vez de
    mandar la rueda a la CLI; en el buffer alterno (vim, less, htop) se respeta
    el mouse de la aplicacion.
  - **Av Pág / Re Pág**: xterm no las mapea al scrollback por defecto, así que
    `attachCustomKeyEventHandler` intercepta `PageUp`/`PageDown` y llama a
    `term.scrollPages(-1|1)`. Solo actúa en el buffer normal (sin Ctrl/Alt); en
    el alterno el par se envía a la TUI, que es quien pagina.
  - **Panel derecho plegable**: el boton `⤢` de la barra de pestañas oculta
    `.right` (`class:collapsed`) para dar todo el ancho al terminal cuando un
    diff o una tabla no caben; al plegar/desplegar se reajusta el xterm y el PTY.
- **Sonidos de eventos**: `internal/sound` anuncia cada evento con locuciones
  en espanol incluidas en el binario (`internal/sound/wav/*.wav`, embebidas con
  `go:embed`) y reproducidas con `PlaySound` de winmm en modo memoria. Ofrece
  cinco presets (Voz, Voz rapida, Voz calmada, Tonos, Silencio) para seis
  eventos: build correcto/fallido, commit correcto/fallido y tarea de terminal
  correcta/fallida. La seccion "Sonidos" de Opciones permite elegir un preset
  por evento y escucharlo con ▶ (`GetSoundCatalog`/`PreviewSound`). Los presets
  se guardan en `sound_presets` de `settings.json`; `sound.Normalize` rellena
  claves ausentes o desconocidas. `sound.Stop` purga el audio en curso y se
  registra en `app.OnShutdown`, de modo que al cerrar Compass no queda ninguna
  locucion sonando. Los procesos hijos que lanzan builds usan `PlayWait` para
  no morir a mitad de la frase.
- **CLIs de Vibe Coding en la barra lateral**: la seccion "Vibe Coding" de
  Opciones lista todas las CLIs (`GetVibeTools`, incluidas las no instaladas)
  con un interruptor. La barra lateral pinta las **habilitadas e instaladas**
  en una rejilla de dos columnas (`vibeSide`), solo con el nombre; al hacer
  hover/foco un tooltip muestra la ruta y la accion. Al pulsar se lanza
  `vibe-run-<clave>` (`RunTask` devuelve ese id tal cual porque no tiene indice
  de menu). Las no instaladas solo se ven en Opciones, donde tambien vive
  "Instalar faltantes" (antes subcard de la card
  retirada; el enum `VibeCoding` se conserva oculto para no desplazar indices).
  Se guarda la lista de deshabilitadas (no la de habilitadas) para que una CLI
  nueva aparezca activa sin migrar el fichero;
  `settings.NormalizeVibeDisabled` recorta espacios y duplica sin distinguir
  mayusculas. La cascada del Explorador se escribe en el registro al instalarse,
  asi que `SetSettings` llama (en segundo plano y solo si la lista cambio) a
  `tasks.SyncVibeContextMenu`, que reescribe las sub-entradas con
  `resolveVibeTools` (mismo filtro) y no crea el menu si el usuario nunca lo
  instalo.
- **CodeBuddy y HIGH/CRITICAL**: `vibeEnv` fija variables de entorno por CLI
  antes de lanzarla. CodeBuddy usa `CODEBUDDY_IS_SANDBOX=1`, porque
  `--dangerously-skip-permissions` (bypassPermissions) aun pide confirmacion en
  las acciones HIGH/CRITICAL; con esa variable de proceso se aceptan por
  defecto (full pass). `vibeEnvPrefix` devuelve el prefijo `$env:NOMBRE='v'; `
  que se inserta **antes** del `&` de invocacion, tanto en la ConPTY de la GUI
  (`VibeCommand`, que ya devuelve la linea completa) como en la cascada del
  Explorador (`vibeContextCommand`). Debe ser variable de proceso: no vale
  inyectarla desde `settings.json`. El resto de CLIs no lleva prefijo.
- **Instancia única por proyecto**: `internal/lock` con
  `x/sys/windows.LockFileEx` sobre un fichero por proyecto en
  `%LOCALAPPDATA%\compass\instances` (no se escribe nada en la carpeta del
  proyecto). Si ya hay un Compass abierto para esa carpeta, la segunda
  instancia no arranca: `internal/window` trae al frente su ventana de consola
  (conhost o Windows Terminal) y, si no la encuentra, avisa y sale. El conteo
  de instancias previas usa el nombre real del exe (`os.Args[0]`), así que
  renombrar el binario no rompe el conteo.
- **Regex**: RE2 (`regexp`) en vez de la crate `regex` de Rust — **sin
  lookahead/lookbehind**.
- **Color de pestaña** (`tab_accent`): determinista por ruta de proyecto
  (FNV-1a → 12 tonos → rotación áurea por índice de instancia entre Compass
  vivos vía `CreateToolhelp32Snapshot`).
- **Menú contextual**: claves `zz_CompassGo` / `zz_VibeCoding` en `HKCU`,
  gestionadas por PowerShell desde Go. Cada entrada usa su propio `.ico`
  (`CompassGo.ico`, `VibeCoding.ico`) generado desde los `.png` de
  `assets/icon` con `packaging/make_icons.ps1`. La entrada "Add gitignore"
  (`zz_VibeGitignore`) se retiró y se limpia en cada instalación; el
  `.gitignore` se gestiona desde la GUI.
  `refreshContextIcons` reescribe el `Icon` de las entradas existentes en cada
  `context-menu-install`, de modo que mover la instalación no deja rutas
  absolutas obsoletas (que el Explorador pinta como "sin icono").
- **Instalador de proyectos**: los releases de Windows de **Go puro** generan
  además `<Nombre> v<ver> [arch] Setup.exe` con la plantilla Inno compartida
  `internal/tasks/assets/app-installer.iss`, compilada con `ISCC.exe` desde
  `internal/tasks/inno.go`. Las tres opciones de accesos van marcadas y el
  asistente ofrece "Ejecutar ahora". Go+Wails sigue usando el instalador nativo
  de su framework (NSIS, necesario para WebView2).
- **Releases de Flutter**: la tarjeta Windows Build ofrece tres subcards —
  build del host, **portable** (`flutter-portable`) e **instalador**
  (`flutter-installer`). Flutter no compila por arquitectura (no acepta
  `--target-platform`), así que solo se ofrece la del equipo (`HostArchLabel`).
  - `internal/tasks/folder_artifacts.go`: `writeFolderArchive` empaqueta la
    carpeta Release completa en `payload.tar.gz` (gzip `BestCompression`,
    renombrando el exe real a `app.exe` para esquivar espacios en ldflags);
    `buildFolderPortable` genera un stub Go (`assets/portable-launcher.go.txt`)
    que extrae a `%LOCALAPPDATA%\<App>\<hash>\`, marca con `.compass-ready` y
    lanza el exe con cwd ahí, heredando args y propagando el exit code;
    `buildFolderInstaller` usa la misma plantilla Inno compartida con un
    `Source: "<release>\*"` recursivo de todo el Release. Salidas en
    `<proyecto>/bin`.
  - Un release de ~136 MB (Flutter + `whatsapp_engine/`) da un portable de
    ~48 MB y un Setup Inno de ~32 MB. El portable tarda ~2-4 s la primera vez
    en extraer; el stub precisó ~46 MB de payload comprimido en la prueba real.
  - Tanto `FlutterBuildPortable`/`FlutterBuildInstaller` como `flutterArtifacts`
    limpian el `whatsapp_engine/` etajado al terminar (si la regla `install()`
    del CMake existe), ya que CMake copió su propia copia al Release.
- **Plataformas soportadas**: solo **Windows** como aplicación de escritorio;
  Android sigue como destino de compilación para los proyectos compatibles.

<!-- compass-go:begin -->
## Compass Go (herramienta del entorno)

Los builds, releases y tareas de desarrollo de este proyecto se lanzan
con Compass Go. Si algo falla en un build o en una tarea, revisa el codigo
de Compass **antes** de culpar a este proyecto.

- Raíz de Compass: `D:\Mis Proyectos\Go + Wails v3\Compass Go UX` (variable `COMPASS_HOME`).
- Documentación completa y mapa de código: `D:\Mis Proyectos\Go + Wails v3\Compass Go UX\AGENTS.md`.
- Entrypoint GUI: `D:\Mis Proyectos\Go + Wails v3\Compass Go UX\cmd\compass-web\main.go`.
- Puente Go/UI: `D:\Mis Proyectos\Go + Wails v3\Compass Go UX\internal\webui`.
- Tareas por plataforma: `D:\Mis Proyectos\Go + Wails v3\Compass Go UX\internal\tasks`.

Este bloque lo gestiona Compass; editalo solo dentro de los marcadores.
<!-- compass-go:end -->
