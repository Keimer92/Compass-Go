<script lang="ts">
  import { onMount } from 'svelte'
  import {
    gitSetRemote,
    gitInitRepo,
    gitRemoteStatus,
    gitGhInfo,
    gitCreateRemote,
    openExternal,
    onPushProgress,
    getSettings,
    previewGitignoreAI,
    applyGitignoreAI,
    cancelGitignoreAI,
    ensureGitignore,
    type GitInfo,
    type RemoteStatus,
    type GhInfo,
    type PushProgress,
    type GitignorePreview,
  } from '../lib/bridge'
  import { draftFor, runFor, setMessage, generateFor, cancelFor, commitFor } from '../lib/commitStore.svelte'
  import { taskFor as gitTaskFor, runPush } from '../lib/gitTaskStore.svelte'
  import { onRepoChanged, notifyRepoChanged } from '../lib/repoChanged'
  import { emptyGitInfo, peekGitInfo, loadGitInfo } from '../lib/gitCache'
  import { svg } from '../lib/icons'

  let { projectPath }: { projectPath: string } = $props()

  // Si ya se visito esta pestana antes, se arranca con los datos cacheados:
  // sin "Leyendo…" ni parpadeo de "no es un repositorio".
  const cached = peekGitInfo(projectPath)
  let info = $state<GitInfo>(cached ?? emptyGitInfo())
  let refreshing = $state(false)
  let refreshQueued = false
  // `loaded` solo pasa a true con una respuesta real de Go: mientras tanto no
  // se puede afirmar que la carpeta no sea un repo.
  let loaded = $state(cached !== null)
  // `busy` es solo para iniciar/vincular el repo. Push y sync viven en el
  // store, para que su estado siga visible aunque este panel se desmonte.
  let busy = $state(false)
  let error = $state('')
  let notice = $state('')
  let connectOpen = $state(false)
  let remoteInput = $state('')
  let task = $derived(gitTaskFor(projectPath))

  // Estado del remoto: se comprueba con `git ls-remote` (una sola vez por
  // proyecto+URL cada pocos minutos) para detectar repositorios borrados.
  let remote = $state<RemoteStatus>({ state: 'none', detail: '', url: '' })
  let remoteKey = ''
  let remoteAt = 0

  // Asistente para vincular otro repositorio cuando el actual ya no existe.
  let wizardOpen = $state(false)
  let wizStep = $state<'choose' | 'create' | 'link'>('choose')
  let wizBusy = $state(false)
  let wizError = $state('')
  let wizPush = $state(true)
  let gh = $state<GhInfo>({ available: false, account: '' })
  let newName = $state('')
  let newPrivate = $state(true)
  let linkUrl = $state('')
  // Progreso del push del asistente. Lo emite Go mientras `git push
  // --progress` trabaja; `wizStatus` cubre las fases que no reportan avance
  // (crear el repositorio con gh).
  let pushProg = $state<PushProgress | null>(null)
  let wizStatus = $state('')

  // El borrador del commit vive en el store, como en la antigua pestaña:
  // sobrevive al cambio de pestaña y a los refrescos del panel.
  let draft = $derived(draftFor(projectPath))
  let state = $derived(runFor(projectPath))

  // .gitignore con IA: el interruptor vive en Ajustes de Git. Se relee al
  // abrir el panel y, como mucho, cada 5 s en los refrescos (el modal de
  // ajustes avisa con notifyRepoChanged al guardar).
  let aiGitignore = $state(false)
  let settingsAt = 0
  let giOpen = $state(false)
  let giBusy = $state(false)
  let giApplying = $state(false)
  let giTemplateBusy = $state(false)
  let giError = $state('')
  let gi = $state<GitignorePreview | null>(null)

  async function loadAISetting(force = false) {
    if (!force && Date.now() - settingsAt < 5000) return
    settingsAt = Date.now()
    try {
      aiGitignore = (await getSettings()).ai_gitignore
    } catch {
      /* si falla, se mantiene el valor actual */
    }
  }

  async function openGitignore() {
    if (giBusy) return
    giOpen = true
    giBusy = true
    giError = ''
    gi = null
    try {
      gi = await previewGitignoreAI()
    } catch (e) {
      giError = (e as Error).message
    } finally {
      giBusy = false
    }
  }

  function cancelGitignore() {
    cancelGitignoreAI().catch(() => {})
  }

  // Plantilla estatica del tipo de proyecto, sin IA. Es la sustituta del
  // antiguo "Add gitignore" del menu contextual.
  async function applyTemplate() {
    if (giTemplateBusy) return
    giTemplateBusy = true
    try {
      notice = await ensureGitignore()
      error = ''
      notifyRepoChanged()
    } catch (e) {
      error = (e as Error).message
      notice = ''
    } finally {
      giTemplateBusy = false
    }
  }

  function closeGitignore() {
    if (giBusy || giApplying) return
    giOpen = false
    gi = null
    giError = ''
  }

  async function applyGitignore() {
    if (!gi || giApplying) return
    giApplying = true
    giError = ''
    try {
      const n = gi.added.length
      await applyGitignoreAI(gi.proposed)
      giOpen = false
      gi = null
      notice = `Se añadieron ${n} regla${n === 1 ? '' : 's'} al .gitignore.`
      error = ''
      notifyRepoChanged()
    } catch (e) {
      giError = (e as Error).message
    } finally {
      giApplying = false
    }
  }

  async function refresh() {
    // Si llega un aviso mientras ya se esta consultando (guardar y guardar
    // otra vez), se encola UNA repeticion: descartarlo dejaria el panel con
    // el estado de la primera consulta.
    if (refreshing) {
      refreshQueued = true
      return
    }
    refreshing = true
    try {
      info = await loadGitInfo(projectPath)
      error = ''
      loaded = true
      void loadAISetting()
      void checkRemote()
    } catch (e) {
      error = (e as Error).message
    } finally {
      refreshing = false
      if (refreshQueued) {
        refreshQueued = false
        void refresh()
      }
    }
  }

  // checkRemote consulta al remoto real. Se cachea por proyecto+URL unos
  // minutos: refresh() corre con cada guardado de archivo y no conviene lanzar
  // una peticion de red cada vez.
  async function checkRemote(force = false) {
    if (!info.remoteUrl) {
      remote = { state: 'none', detail: '', url: '' }
      return
    }
    const key = `${projectPath}|${info.remoteUrl}`
    if (!force && key === remoteKey && Date.now() - remoteAt < 5 * 60_000) return
    remoteKey = key
    remoteAt = Date.now()
    try {
      const st = await gitRemoteStatus()
      // Descarta la respuesta si el remoto cambio mientras se comprobaba.
      if (st.url === info.remoteUrl) remote = st
    } catch {
      /* la comprobacion es informativa: no rompe el panel */
    }
  }

  function openWizard() {
    wizStep = 'choose'
    wizError = ''
    wizBusy = false
    wizPush = true
    newPrivate = true
    pushProg = null
    wizStatus = ''
    const base = projectPath.split(/[\\/]/).filter(Boolean).pop() ?? 'mi-repo'
    newName = base.replace(/[^A-Za-z0-9._-]+/g, '-')
    linkUrl = ''
    wizardOpen = true
    gitGhInfo().then((g) => (gh = g)).catch(() => (gh = { available: false, account: '' }))
  }

  function closeWizard() {
    if (wizBusy) return
    wizardOpen = false
    pushProg = null
    wizStatus = ''
  }

  async function wizardCreate() {
    wizBusy = true
    wizError = ''
    pushProg = null
    try {
      wizStatus = 'Creando el repositorio en GitHub…'
      let msg = await gitCreateRemote(newName.trim(), newPrivate)
      if (wizPush) {
        wizStatus = 'Preparando la subida…'
        try {
          msg += '\n' + (await runPush(projectPath, 'push', { silent: true }))
        } catch (e) {
          msg += '\nNo se pudo subir todavía: ' + (e as Error).message
        }
      }
      wizardOpen = false
      done(msg)
    } catch (e) {
      wizError = (e as Error).message
    } finally {
      wizBusy = false
      wizStatus = ''
    }
  }

  async function wizardLink() {
    wizBusy = true
    wizError = ''
    pushProg = null
    try {
      const url = linkUrl.trim()
      if (!url) {
        wizError = 'Escribe la URL del repositorio.'
        return
      }
      // Verifica que el destino exista antes de tocar la configuracion.
      wizStatus = 'Comprobando el repositorio…'
      const st = await gitRemoteStatus(url)
      if (st.state === 'missing' || st.state === 'none' || st.state === 'error') {
        wizError = st.detail || 'Ese repositorio no existe o no es accesible.'
        return
      }
      let msg = await gitSetRemote(url)
      if (wizPush) {
        wizStatus = 'Preparando la subida…'
        try {
          msg += '\n' + (await runPush(projectPath, 'push', { silent: true }))
        } catch (e) {
          msg += '\nNo se pudo subir todavía: ' + (e as Error).message
        }
      }
      wizardOpen = false
      done(msg)
    } catch (e) {
      wizError = (e as Error).message
    } finally {
      wizBusy = false
      wizStatus = ''
    }
  }

  // Rutas de Windows: comparar sin distinguir mayusculas ni el tipo de barra.
  function samePath(a: string, b: string) {
    if (!a || !b) return false
    return a.replace(/\\/g, '/').toLowerCase() === b.replace(/\\/g, '/').toLowerCase()
  }

  onMount(() => {
    refresh()
    void loadAISetting(true)
    // App.svelte traduce `git:changed` a notifyRepoChanged, así que este bus
    // cubre tanto los cambios del vigilante como los de un commit o un push.
    const offRepo = onRepoChanged(refresh)
    // El store global ya enruta el avance por proyecto; acá solo se pinta la
    // barra del asistente, y solo del proyecto que muestra este panel.
    const offPush = onPushProgress((p) => {
      if (!wizardOpen || !samePath(p.dir, projectPath)) return
      pushProg = p
    })
    return () => {
      offRepo()
      offPush()
    }
  })

  function done(msg: string) {
    notice = msg
    error = ''
    connectOpen = false
    remoteInput = ''
    notifyRepoChanged()
    refresh().then(() => checkRemote(true))
  }

  function fail(e: unknown) {
    error = (e as Error).message
    notice = ''
  }

  async function initRepo() {
    busy = true
    try { done(await gitInitRepo()) } catch (e) { fail(e) } finally { busy = false }
  }

  async function connectRemote() {
    busy = true
    try { done(await gitSetRemote(remoteInput)) } catch (e) { fail(e) } finally { busy = false }
  }

  async function push() {
    await runPush(projectPath, 'push')
  }

  async function sync() {
    // Pull --rebase + push en una sola llamada al backend: comparte la
    // deteccion de GitInfo y evita un viaje extra por la red de Wails.
    await runPush(projectPath, 'sync')
  }

  function openWeb() {
    if (!info.webUrl) return
    openExternal(info.webUrl).catch(fail)
  }

  // `canPush` exige commits pendientes: con el árbol y la rama al día, `git
  // push` solo respondería "Everything up-to-date", así que el botón se apaga
  // hasta que haya un commit nuevo. Una rama sin upstream (nunca subida) sí
  // puede subirse aunque `ahead` sea 0.
  let ready = $derived(
    info.isRepo && info.hasCommits && !!info.remoteUrl && remote.state !== 'missing' &&
    !info.branch.startsWith('detached') && !busy && !task.busy
  )
  let upToDate = $derived(!!info.upstream && info.ahead === 0 && info.behind === 0)
  let canPush = $derived(ready && (!info.upstream || info.ahead > 0))
  // Sincronizar sigue disponible con la rama al día: puede haber commits que
  // bajar (behind > 0) aunque no haya nada que subir.
  let canSync = $derived(ready && !!info.upstream)

  let pushTitle = $derived.by(() => {
    if (remote.state === 'missing') return 'El remoto ya no existe: vincula otro repositorio'
    if (!info.remoteUrl) return 'Configura un remoto primero'
    if (upToDate) return 'Todo subido: no hay commits pendientes'
    if (info.upstream && info.ahead === 0) return 'Nada que subir; usa Sincronizar para bajar cambios'
    return 'Subir rama actual'
  })

  // ── Progreso del push del asistente ──
  // En MB (la unidad que se pidio) cuando hay volumen suficiente; en KB/B para
  // pushes diminutos, donde "0.0 MB de 0.0 MB" no diria nada.
  function humanBytes(bytes: number) {
    const n = Math.max(0, bytes)
    if (n >= 1024 * 1024) return `${(n / (1024 * 1024)).toFixed(1)} MB`
    if (n >= 1024) return `${Math.round(n / 1024)} KB`
    return `${Math.round(n)} B`
  }
  // Con total conocido la barra es determinada; si no, queda animada.
  let pushKnown = $derived(!!pushProg && pushProg.total > 0)
  let pushPct = $derived(pushProg ? Math.max(0, Math.min(100, pushProg.percent)) : 0)
  let pushLeft = $derived(pushKnown ? Math.max(0, (pushProg as PushProgress).total - (pushProg as PushProgress).uploaded) : 0)

  // Etiqueta de fase del push, compartida por el asistente y el panel.
  function stageLabel(p: PushProgress | null, fallback: string): string {
    if (!p) return fallback
    switch (p.stage) {
      case 'counting': return 'Preparando los objetos…'
      case 'compressing': return 'Comprimiendo…'
      case 'writing':
        return p.speed > 0 ? `Subiendo · ${humanBytes(p.speed)}/s` : 'Subiendo…'
      case 'resolving': return 'Confirmando en GitHub…'
      case 'done': return 'Subida completa'
    }
    return fallback
  }

  let pushLabel = $derived(wizBusy ? stageLabel(pushProg, wizStatus) : '')

  // Barra de progreso real del push/sync del panel (misma fuente de eventos:
  // `git push --progress`). Durante el pull del sync aún no hay avance, así
  // que la barra queda animada hasta que llegan los objetos.
  let liveProg = $derived(task.busy ? task.progress : null)
  let liveKnown = $derived(!!liveProg && liveProg.total > 0)
  let livePct = $derived(liveProg ? Math.max(0, Math.min(100, liveProg.percent)) : 0)
  let liveLeft = $derived(liveKnown ? Math.max(0, (liveProg as PushProgress).total - (liveProg as PushProgress).uploaded) : 0)
  let liveLabel = $derived(
    stageLabel(liveProg, task.action === 'sync' ? 'Pull --rebase…' : 'Preparando la subida…')
  )
</script>

<div class="head">
  <span>GIT</span>
  <div class="head-actions">
    <button
      class="refresh"
      class:spin={refreshing}
      onclick={refresh}
      disabled={refreshing}
      title="Refrescar estado de git"
      aria-label="Refrescar estado de git"
    >{@html svg('reload', 14)}</button>
  </div>
</div>
{#if error}<div class="msg error">{error}</div>{/if}
{#if notice}<div class="msg ok">{notice}</div>{/if}
{#if task.error}<div class="msg error">{task.error}</div>{/if}
{#if task.notice}<div class="msg ok">{task.notice}</div>{/if}

{#if !loaded}
  <div class="loading">
    {#if error}
      <p>No se pudo leer el estado de git.</p>
      <button class="pill ghost" onclick={refresh}>Reintentar</button>
    {:else}
      Leyendo el estado de git…
    {/if}
  </div>
{:else if !info.isRepo}
  <div class="empty">
    <div class="empty-ico">{@html svg('git', 26)}</div>
    <p>Esta carpeta aún no es un repositorio.</p>
    <button class="pill primary" onclick={initRepo} disabled={busy}>
      {busy ? 'Inicializando...' : 'Inicializar repositorio'}
    </button>
    <span class="hint">Crea la rama main y hace el primer commit.</span>
  </div>
{:else}
  {#if info.branch}
    <div class="branch" title="Rama actual">
      <span class="branch-ico">{@html svg('branch', 13)}</span>
      <span class="branch-name">{info.branch}</span>
      {#if info.ahead > 0}<span class="ahead" title="Commits por subir">↑{info.ahead}</span>{/if}
      {#if info.behind > 0}<span class="behind" title="Commits por bajar">↓{info.behind}</span>{/if}
    </div>
    {#if info.upstream}
      <div class="upstream" title="Rama de seguimiento">{info.upstream}</div>
    {/if}
  {/if}

  <div class="section">REMOTO</div>
  {#if info.remoteUrl}
    <div class="remote">
      <div class="remote-row">
        <span class="host">{info.isGitHub ? 'GitHub' : 'Remoto'}</span>
        <div class="remote-actions">
          {#if info.webUrl}
            <button class="link" onclick={openWeb} title="Abrir en el navegador">Abrir ↗</button>
          {/if}
          <button class="link" onclick={openWizard} title="Vincular otro repositorio">Cambiar</button>
        </div>
      </div>
      <div class="remote-url" title={info.remoteUrl}>{info.remoteUrl}</div>
      {#if remote.state === 'missing' || remote.state === 'auth' || remote.state === 'unverifiable'}
        <div class="remote-warn">
          {remote.detail}
          <button class="warn-cta" onclick={openWizard}>Vincular otro repositorio</button>
        </div>
      {/if}
    </div>
  {:else if connectOpen}
    <div class="connect">
      <input
        class="url-input"
        placeholder="https://github.com/usuario/repo.git"
        bind:value={remoteInput}
        onkeydown={(e) => { if (e.key === 'Enter') connectRemote(); if (e.key === 'Escape') connectOpen = false }}
      />
      <div class="connect-actions">
        <button class="pill ghost" onclick={() => (connectOpen = false)} disabled={busy}>Cancelar</button>
        <button class="pill primary" onclick={connectRemote} disabled={busy || !remoteInput.trim()}>
          {busy ? 'Guardando...' : 'Conectar'}
        </button>
      </div>
    </div>
  {:else}
    <button class="pill ghost connect-btn" onclick={() => (connectOpen = true)}>
      Conectar con remoto
    </button>
  {/if}

  {#if info.hasCommits}
    <div class="section">CAMBIOS</div>
    <div class="changes-line">
      {info.changes === 0 ? 'Sin cambios pendientes.' : `${info.changes} cambio${info.changes === 1 ? '' : 's'} pendiente${info.changes === 1 ? '' : 's'}.`}
    </div>
    <div class="actions">
      <button class="pill primary" onclick={push} disabled={!canPush} title={pushTitle}>
        {task.action === 'push' ? 'Subiendo…' : 'Push'}
      </button>
      <button class="pill ghost" onclick={sync} disabled={!canSync} title={info.upstream ? 'Pull --rebase + Push' : 'La rama no tiene upstream'}>
        {task.action === 'sync' ? 'Sincronizando…' : 'Sincronizar'}
      </button>
    </div>
    {#if upToDate && !task.busy}
      <div class="sync-line ok-line">Al día con {info.upstream}.</div>
    {/if}
    {#if task.busy}
      <div class="push-prog" aria-live="polite">
        <div class="pp-bar" class:indet={!liveKnown}>
          <div class="pp-fill" style={`width:${liveKnown ? livePct : 35}%`}></div>
        </div>
        <div class="pp-meta">
          <span class="pp-label">{liveLabel}</span>
          {#if liveProg && (liveProg.uploaded > 0 || liveKnown)}
            <span class="pp-bytes">
              {humanBytes(liveProg.uploaded)}{#if liveKnown} de {humanBytes(liveProg.total)}{/if}{#if liveLeft > 0} · faltan {humanBytes(liveLeft)}{/if}
            </span>
          {/if}
        </div>
      </div>
    {/if}
  {/if}

  <div class="section">GITIGNORE</div>
  <div class="gi-actions">
    {#if aiGitignore}
      <button class="pill ghost" onclick={openGitignore} disabled={giBusy || giTemplateBusy}>
        {giBusy ? 'Generando…' : 'Generar con IA'}
      </button>
    {/if}
    <button class="pill ghost" onclick={applyTemplate} disabled={giBusy || giTemplateBusy}>
      {giTemplateBusy ? 'Escribiendo…' : 'Usar plantilla'}
    </button>
  </div>
  <div class="gi-hint">
    {#if aiGitignore}
      La plantilla del proyecto se mantiene; la IA solo añade reglas que revisas antes de aplicar.
    {:else}
      Añade las reglas del tipo de proyecto. Activa «Generar .gitignore con IA» en Ajustes de Git para reglas extra.
    {/if}
  </div>

  <div class="commit-box">
    <div class="commit-head">Commit con IA</div>
    <div class="commit-body">
        <div class="commit-input">
          <textarea
            placeholder="Mensaje del commit..."
            value={draft.message}
            oninput={(e) => setMessage(projectPath, e.currentTarget.value)}
          ></textarea>
          {#if draft.message}
            <button
              class="clear-msg"
              onclick={() => setMessage(projectPath, '')}
              title="Limpiar el mensaje"
              aria-label="Limpiar el mensaje"
            >×</button>
          {/if}
        </div>
        <div class="commit-actions">
          <button
            class="pill ghost"
            onclick={() => generateFor(projectPath)}
            disabled={state.loading || !!draft.message.trim()}
          >
            {state.loading ? 'Generando...' : 'Generar'}
          </button>
          <button
            class="pill primary"
            onclick={() => commitFor(projectPath)}
            disabled={state.committing || !draft.message.trim()}
          >
            {state.committing ? 'Commiteando...' : 'Commit'}
          </button>
        </div>
        {#if state.loading}
          <div class="gen-row">
            <div class="progress"><div class="bar"></div></div>
            <span class="elapsed">{(state.elapsedMs / 1000).toFixed(1)} s</span>
          </div>
          <button class="pill ghost" onclick={() => cancelFor(projectPath)}>Cancelar</button>
        {:else if draft.lastMs > 0}
          <div class="elapsed done">Última: {(draft.lastMs / 1000).toFixed(1)} s</div>
        {/if}
        {#if state.error}<div class="msg error">{state.error}</div>{/if}
        {#if state.ok}<div class="msg ok">{state.ok}</div>{/if}
        <div class="hint">Se añadirán todos los cambios (git add -A).</div>
      </div>
    </div>
{/if}

{#if wizardOpen}
  <div class="wiz-backdrop" onclick={closeWizard} role="presentation">
    <div class="wiz" tabindex="-1" onclick={(e) => e.stopPropagation()} role="dialog" aria-label="Vincular repositorio">
      <div class="wiz-head">
        <span>Vincular repositorio</span>
        <button class="wiz-x" onclick={closeWizard} disabled={wizBusy} aria-label="Cerrar">×</button>
      </div>

      {#if wizStep === 'choose'}
        <p class="wiz-text">
          {remote.state === 'missing'
            ? 'El remoto configurado ya no existe en GitHub. Elige cómo continuar:'
            : 'Elige el nuevo destino para este repositorio:'}
        </p>
        {#if remote.state === 'unverifiable'}
          <p class="wiz-hint">No se pudo confirmar el remoto actual (GitHub devolvió 404). Puedes seguir usando este repositorio o vincular otro.</p>
        {/if}
        <button class="wiz-opt" onclick={() => (wizStep = 'create')} disabled={!gh.available}>
          <span class="wiz-opt-title">Crear uno nuevo en GitHub</span>
          <span class="wiz-opt-sub">
            {gh.available
              ? (gh.account ? `Se creará en la cuenta ${gh.account}` : 'Usa el CLI de GitHub (gh)')
              : 'Requiere el CLI de GitHub (gh) instalado'}
          </span>
        </button>
        <button class="wiz-opt" onclick={() => (wizStep = 'link')}>
          <span class="wiz-opt-title">Vincular uno existente</span>
          <span class="wiz-opt-sub">Pega la URL del repositorio de GitHub</span>
        </button>
        {#if !gh.available}
          <p class="wiz-hint">
            Para crear repositorios desde aquí instala <code>gh</code> y ejecuta
            <code>gh auth login</code>.
          </p>
        {/if}
      {:else if wizStep === 'create'}
        <p class="wiz-text">Se creará el repositorio y se enlazará como <b>origin</b>.</p>
        <label class="wiz-col">
          <span class="wiz-label">Nombre</span>
          <input class="wiz-input" bind:value={newName} placeholder="mi-proyecto" />
        </label>
        <div class="wiz-col">
          <span class="wiz-label">Visibilidad</span>
          <div class="wiz-seg">
            <button class:on={newPrivate} onclick={() => (newPrivate = true)}>Privado</button>
            <button class:on={!newPrivate} onclick={() => (newPrivate = false)}>Público</button>
          </div>
        </div>
        <label class="wiz-check">
          <input type="checkbox" bind:checked={wizPush} />
          <span>Subir la rama actual al terminar</span>
        </label>
      {:else}
        <p class="wiz-text">Pega la URL del repositorio al que quieres enlazar este proyecto.</p>
        <label class="wiz-col">
          <span class="wiz-label">URL del remoto</span>
          <input
            class="wiz-input"
            bind:value={linkUrl}
            placeholder="https://github.com/usuario/repo.git"
            onkeydown={(e) => { if (e.key === 'Enter') wizardLink() }}
          />
        </label>
        <label class="wiz-check">
          <input type="checkbox" bind:checked={wizPush} />
          <span>Subir la rama actual al terminar</span>
        </label>
        <p class="wiz-hint">Se comprobará que el repositorio exista antes de enlazarlo.</p>
      {/if}

      {#if wizError}<div class="wiz-err">{wizError}</div>{/if}

      {#if wizBusy}
        <div class="wiz-progress" aria-live="polite">
          <div class="wiz-bar" class:indet={!pushKnown}>
            <div class="wiz-fill" style={`width:${pushKnown ? pushPct : 35}%`}></div>
          </div>
          <div class="wiz-meta">
            <span>{pushLabel}</span>
            {#if pushProg && (pushProg.uploaded > 0 || pushKnown)}
              <span class="wiz-bytes">
                {humanBytes(pushProg.uploaded)} subidos{#if pushKnown} de {humanBytes(pushProg.total)}{/if}{#if pushLeft > 0} · faltan {humanBytes(pushLeft)}{/if}
              </span>
            {/if}
          </div>
        </div>
      {/if}

      <div class="wiz-actions">
        {#if wizStep === 'choose'}
          <button class="pill ghost" onclick={closeWizard} disabled={wizBusy}>Cancelar</button>
        {:else}
          <button class="pill ghost" onclick={() => { wizStep = 'choose'; wizError = '' }} disabled={wizBusy}>Atrás</button>
          {#if wizStep === 'create'}
            <button class="pill primary" onclick={wizardCreate} disabled={wizBusy || !newName.trim()}>
              {wizBusy ? 'Creando...' : 'Crear y vincular'}
            </button>
          {:else}
            <button class="pill primary" onclick={wizardLink} disabled={wizBusy || !linkUrl.trim()}>
              {wizBusy ? 'Vinculando...' : 'Vincular'}
            </button>
          {/if}
        {/if}
      </div>
    </div>
  </div>
{/if}

{#if giOpen}
  <div class="wiz-backdrop" onclick={closeGitignore} role="presentation">
    <div
      class="wiz gi-modal"
      tabindex="-1"
      onclick={(e) => e.stopPropagation()}
      role="dialog"
      aria-label="Generar .gitignore con IA"
    >
      <div class="wiz-head">
        <span>.gitignore con IA</span>
        <button class="wiz-x" onclick={closeGitignore} disabled={giBusy || giApplying} aria-label="Cerrar">×</button>
      </div>

      {#if gi}
        {#if gi.added.length}
          <div class="gi-block">
            <div class="gi-title">Reglas nuevas ({gi.added.length})</div>
            <div class="gi-rules">
              {#each gi.added as rule (rule)}<code>{rule}</code>{/each}
            </div>
          </div>
        {:else}
          <p class="wiz-hint">La IA no propuso reglas nuevas: el .gitignore ya cubre lo que encontró.</p>
        {/if}

        {#if gi.rejected.length}
          <details class="gi-block">
            <summary class="gi-title">Descartadas por seguridad ({gi.rejected.length})</summary>
            {#each gi.rejected as r (r.rule)}
              <div class="gi-rej">
                <code>{r.rule}</code>
                <span>{r.reason}</span>
              </div>
            {/each}
          </details>
        {/if}

        <details class="gi-block">
          <summary class="gi-title">Contenido propuesto</summary>
          <pre class="gi-pre">{gi.proposed}</pre>
        </details>

        {#if giError}<div class="wiz-err">{giError}</div>{/if}

        <div class="wiz-actions">
          <button class="pill ghost" onclick={closeGitignore} disabled={giApplying}>Cancelar</button>
          <button class="pill primary" onclick={applyGitignore} disabled={giApplying || !gi.added.length}>
            {giApplying ? 'Aplicando…' : 'Aplicar'}
          </button>
        </div>
      {:else if giBusy}
        <div class="gi-loading">
          <div class="progress"><div class="bar"></div></div>
          <p class="wiz-hint">Analizando el proyecto con el modelo de OpenRouter…</p>
        </div>
        <div class="wiz-actions">
          <button class="pill ghost" onclick={cancelGitignore}>Cancelar</button>
        </div>
      {:else}
        {#if giError}<div class="wiz-err">{giError}</div>{/if}
        <div class="wiz-actions">
          <button class="pill ghost" onclick={closeGitignore}>Cerrar</button>
        </div>
      {/if}
    </div>
  </div>
{/if}

<style>
  .head { display:flex; align-items:center; justify-content:space-between; padding:14px 14px 8px; color:var(--accent); font-weight:700; font-size:11px; letter-spacing:.08em; }
  .head-actions { display:flex; align-items:center; gap:6px; }
  .loading { padding:26px 18px; text-align:center; color:var(--muted); font-size:11px; }
  .loading p { margin:0 0 8px; }
  .refresh { display:grid; place-items:center; width:26px; height:26px; padding:0; border:1px solid var(--border); border-radius:8px; background:color-mix(in srgb, var(--panel) 50%, transparent); color:var(--muted); cursor:pointer; }
  .refresh:hover:not(:disabled) { color:var(--accent); border-color:color-mix(in srgb, var(--accent) 55%, var(--border)); }
  .refresh:disabled { opacity:.65; cursor:default; }
  .refresh.spin :global(svg) { animation:spin .8s linear infinite; }
  @keyframes spin { to { transform:rotate(360deg); } }
  .msg { margin:2px 14px 6px; padding:6px 9px; border-radius:8px; font-size:11px; white-space:pre-wrap; word-break:break-word; }
  .msg.error { color:var(--red); background:color-mix(in srgb, var(--red) 12%, transparent); }
  .msg.ok { color:var(--green); background:color-mix(in srgb, var(--green) 12%, transparent); }
  .section { padding:12px 14px 6px; color:var(--muted); font-size:10px; letter-spacing:.08em; }
  .branch { display:flex; align-items:center; gap:7px; margin:2px 12px 0; padding:5px 9px; border-radius:9px; background:color-mix(in srgb, var(--brand) 14%, transparent); border:1px solid color-mix(in srgb, var(--brand) 28%, transparent); color:var(--text); font-size:11px; }
  .branch-ico { display:grid; place-items:center; color:var(--brand); flex-shrink:0; }
  .branch-name { flex:1; font-family:'Cascadia Mono', Consolas, monospace; white-space:nowrap; overflow:hidden; text-overflow:ellipsis; }
  .ahead, .behind { padding:1px 6px; border-radius:9px; font-size:10px; font-variant-numeric:tabular-nums; flex-shrink:0; }
  .ahead { color:var(--green); background:color-mix(in srgb, var(--green) 18%, transparent); }
  .behind { color:var(--yellow); background:color-mix(in srgb, var(--yellow) 18%, transparent); }
  .upstream { margin:4px 14px 0; color:var(--muted); font-size:10px; font-family:'Cascadia Mono', Consolas, monospace; }
  .remote { margin:0 12px; padding:8px 10px; border:1px solid var(--border); border-radius:9px; background:color-mix(in srgb, var(--panel) 45%, transparent); }
  .remote-row { display:flex; align-items:center; justify-content:space-between; }
  .host { color:var(--brand); font-weight:700; font-size:11px; }
  .link { border:none; background:none; color:var(--accent); font-size:11px; cursor:pointer; }
  .link:hover { text-decoration:underline; }
  .remote-url { margin-top:3px; color:var(--muted); font-size:10px; font-family:'Cascadia Mono', Consolas, monospace; white-space:nowrap; overflow:hidden; text-overflow:ellipsis; }
  .connect { margin:0 12px; }
  .url-input { width:100%; box-sizing:border-box; padding:7px 9px; border:1px solid var(--border); border-radius:8px; background:var(--panel); color:var(--text); font:inherit; font-size:11px; outline:none; }
  .url-input:focus { border-color:var(--accent); }
  .connect-actions, .actions, .commit-actions { display:flex; gap:8px; margin-top:8px; }
  .connect-btn { margin:0 12px; }
  .changes-line { margin:0 14px; color:var(--text); font-size:11px; }
  .pill { padding:7px 12px; border:1px solid transparent; border-radius:8px; font:inherit; font-size:11px; font-weight:600; cursor:pointer; transition:border-color .14s ease, background .14s ease, filter .14s ease; }
  .pill.primary { border-color:var(--accent-solid); background:var(--accent-solid); color:var(--on-accent); }
  .pill.primary:hover:not(:disabled) { filter:brightness(1.08); }
  .pill.ghost { border-color:var(--border); background:transparent; color:var(--text); }
  .pill.ghost:hover:not(:disabled) { border-color:color-mix(in srgb, var(--accent) 55%, var(--border)); }
  .pill:disabled { opacity:.5; cursor:default; }
  .actions .pill, .commit-actions .pill { flex:1; }
  .actions .pill { display:inline-flex; align-items:center; justify-content:center; gap:6px; }
  .sync-line { margin-top:6px; font-size:10px; color:var(--muted); }
  .ok-line { color:var(--green); }
  .push-prog { margin-top:8px; }
  .pp-bar { height:5px; border-radius:3px; background:color-mix(in srgb, var(--border) 60%, transparent); overflow:hidden; }
  .pp-fill { height:100%; border-radius:3px; background:var(--accent); transition:width .18s linear; }
  .pp-bar.indet .pp-fill { animation:indeterminate 1.1s ease-in-out infinite; }
  .pp-meta { display:flex; flex-wrap:wrap; align-items:baseline; justify-content:space-between; gap:2px 8px; margin-top:5px; font-size:10px; color:var(--muted); }
  .pp-label { min-width:0; }
  .pp-bytes { color:var(--text); font-variant-numeric:tabular-nums; white-space:nowrap; }
  @media (prefers-reduced-motion: reduce) {
    .pp-fill { transition:none; }
    .pp-bar.indet .pp-fill { animation-duration:2.4s; }
  }
  .empty { padding:26px 18px; text-align:center; color:var(--text); }
  .empty-ico { color:var(--brand); }
  .empty p { font-size:12px; line-height:1.5; }
  .empty .pill { margin-top:4px; }
  .hint { display:block; margin-top:8px; color:var(--muted); font-size:10px; line-height:1.4; }
  .commit-box { margin:14px 12px 4px; border:1px solid var(--border); border-radius:8px; background:var(--surface-2); }
  .commit-head { padding:9px 11px; color:var(--accent); font-size:11px; font-weight:700; }
  .commit-body { padding:0 11px 11px; }
  .commit-input { position:relative; }
  .commit-input textarea { padding-right:26px; }
  .clear-msg { position:absolute; top:4px; right:4px; width:18px; height:18px; display:flex; align-items:center; justify-content:center; border:none; border-radius:50%; background:color-mix(in srgb, var(--border) 70%, transparent); color:var(--muted); font-size:13px; line-height:1; cursor:pointer; padding:0; }
  .clear-msg:hover { background:color-mix(in srgb, var(--accent) 45%, var(--bg)); color:var(--text); }
  textarea { width:100%; box-sizing:border-box; height:82px; resize:vertical; background:var(--panel); color:var(--text); border:1px solid var(--border); border-radius:8px; padding:8px; font:inherit; font-size:11px; outline:none; }
  textarea:focus { border-color:var(--accent); }
  .gen-row { display:flex; align-items:center; gap:8px; margin-top:8px; }
  .progress { flex:1; height:4px; border-radius:2px; background:color-mix(in srgb, var(--border) 55%, transparent); overflow:hidden; }
  .progress .bar { width:35%; height:100%; background:var(--accent); animation:indeterminate 1.1s ease-in-out infinite; }
  @keyframes indeterminate { 0% { transform:translateX(-110%); } 100% { transform:translateX(320%); } }
  .elapsed { font-size:10px; color:var(--muted); font-variant-numeric:tabular-nums; }
  .elapsed.done { display:block; margin-top:6px; }

  .remote-actions { display:flex; align-items:center; gap:8px; }
  .remote-warn { margin-top:7px; padding:6px 8px; border-radius:7px; background:color-mix(in srgb, var(--yellow) 13%, transparent); color:var(--yellow); font-size:10px; line-height:1.45; }
  .warn-cta { display:block; margin-top:5px; padding:0; border:none; background:none; color:var(--accent); font:inherit; font-size:10px; font-weight:700; text-decoration:underline; cursor:pointer; }

  .wiz-backdrop { position:fixed; inset:0; z-index:60; display:grid; place-items:center; background:var(--overlay); backdrop-filter:blur(2px); }
  .wiz { width:400px; max-width:92vw; max-height:88vh; overflow-y:auto; box-sizing:border-box; padding:16px; border:1px solid var(--border); border-radius:var(--r-lg); background:var(--surface-1); box-shadow:var(--shadow-3); }
  .wiz-head { display:flex; align-items:center; justify-content:space-between; margin-bottom:10px; color:var(--accent); font-size:12px; font-weight:700; }
  .wiz-x { width:22px; height:22px; padding:0; border:none; border-radius:6px; background:none; color:var(--muted); font-size:16px; line-height:1; cursor:pointer; }
  .wiz-x:hover:not(:disabled) { color:var(--text); background:color-mix(in srgb, var(--border) 60%, transparent); }
  .wiz-text { margin:0 0 12px; color:var(--text); font-size:11px; line-height:1.5; }
  .wiz-opt { display:flex; flex-direction:column; gap:3px; width:100%; box-sizing:border-box; margin-bottom:8px; padding:10px 11px; border:1px solid var(--border); border-radius:8px; background:var(--surface-2); color:var(--text); font:inherit; text-align:left; cursor:pointer; }
  .wiz-opt:hover:not(:disabled) { border-color:color-mix(in srgb, var(--accent) 55%, var(--border)); background:color-mix(in srgb, var(--accent) 10%, transparent); }
  .wiz-opt:disabled { opacity:.5; cursor:default; }
  .wiz-opt-title { font-size:11px; font-weight:700; }
  .wiz-opt-sub { color:var(--muted); font-size:10px; }
  .wiz-col { display:flex; flex-direction:column; gap:4px; margin-bottom:10px; }
  .wiz-label { color:var(--muted); font-size:10px; }
  .wiz-input { width:100%; box-sizing:border-box; padding:7px 9px; border:1px solid var(--border); border-radius:8px; background:var(--panel); color:var(--text); font:inherit; font-size:11px; outline:none; }
  .wiz-input:focus { border-color:var(--accent); }
  .wiz-seg { display:flex; gap:6px; }
  .wiz-seg button { flex:1; padding:6px 8px; border:1px solid var(--border); border-radius:8px; background:color-mix(in srgb, var(--panel) 45%, transparent); color:var(--muted); font:inherit; font-size:11px; cursor:pointer; }
  .wiz-seg button.on { border-color:color-mix(in srgb, var(--accent) 60%, var(--border)); background:color-mix(in srgb, var(--accent) 22%, transparent); color:var(--text); }
  .wiz-check { display:flex; align-items:center; gap:7px; margin-bottom:10px; color:var(--text); font-size:11px; cursor:pointer; }
  .wiz-check input { accent-color:var(--accent); }
  .wiz-hint { margin:0 0 10px; color:var(--muted); font-size:10px; line-height:1.45; }
  .wiz-hint code { padding:1px 4px; border-radius:4px; background:color-mix(in srgb, var(--border) 55%, transparent); font-family:'Cascadia Mono', Consolas, monospace; }
  .wiz-err { margin-bottom:10px; padding:6px 9px; border-radius:8px; background:color-mix(in srgb, var(--red) 12%, transparent); color:var(--red); font-size:11px; white-space:pre-wrap; word-break:break-word; }
  .wiz-progress { margin-bottom:10px; }
  .wiz-bar { height:6px; border-radius:3px; background:color-mix(in srgb, var(--border) 60%, transparent); overflow:hidden; }
  .wiz-fill { height:100%; border-radius:3px; background:var(--accent); transition:width .18s linear; }
  .wiz-bar.indet .wiz-fill { animation:indeterminate 1.1s ease-in-out infinite; }
  .wiz-meta { display:flex; flex-wrap:wrap; align-items:baseline; justify-content:space-between; gap:2px 8px; margin-top:5px; font-size:10px; color:var(--muted); }
  .wiz-meta > span:first-child { min-width:0; }
  .wiz-bytes { color:var(--text); font-variant-numeric:tabular-nums; white-space:nowrap; }
  @media (prefers-reduced-motion: reduce) {
    .wiz-fill { transition:none; }
    .wiz-bar.indet .wiz-fill { animation-duration:2.4s; }
  }
  .wiz-actions { display:flex; gap:8px; }
  .wiz-actions .pill { flex:1; }

  .gi-actions { display:flex; gap:8px; margin:0 12px; }
  .gi-actions .pill { flex:1; }
  .gi-hint { margin:6px 14px 0; color:var(--muted); font-size:10px; line-height:1.4; }
  .wiz.gi-modal { width:560px; }
  .gi-block { margin-bottom:10px; }
  .gi-title { margin-bottom:5px; color:var(--muted); font-size:10px; letter-spacing:.04em; }
  details .gi-title { cursor:pointer; }
  .gi-rules { display:flex; flex-wrap:wrap; gap:5px; }
  .gi-rules code, .gi-rej code { padding:2px 6px; border-radius:5px; background:color-mix(in srgb, var(--green) 14%, transparent); color:var(--text); font-family:'Cascadia Mono', Consolas, monospace; font-size:10px; }
  .gi-rej { display:flex; align-items:baseline; gap:8px; margin-top:4px; color:var(--muted); font-size:10px; }
  .gi-rej code { flex:0 0 auto; background:color-mix(in srgb, var(--red) 12%, transparent); }
  .gi-pre { margin:6px 0 0; padding:8px; max-height:220px; overflow:auto; border:1px solid var(--border); border-radius:7px; background:color-mix(in srgb, var(--panel) 55%, transparent); font-family:'Cascadia Mono', Consolas, monospace; font-size:10px; line-height:1.45; white-space:pre; }
  .gi-loading { margin:6px 0 12px; }
  .gi-loading .wiz-hint { margin-top:8px; }
</style>
