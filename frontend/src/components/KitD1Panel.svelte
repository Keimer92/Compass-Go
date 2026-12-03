<script lang="ts">
  import { onMount, tick } from 'svelte'
  import {
    kitD1Info,
    kitD1Whoami,
    kitD1Databases,
    kitD1Actions,
    kitD1Keys,
    kitD1GenerateKey,
    kitD1GenerateAllKeys,
    kitD1SetPath,
    kitD1PickPath,
    kitD1Script,
    type KitD1Info,
    type KitD1Databases,
    type KitD1Key,
    type KitD1ActionDef,
  } from '../lib/bridge'

  let {
    onClose,
    onRun,
  }: { onClose: () => void; onRun: (label: string, script: string) => void } = $props()

  let box: HTMLDivElement | undefined = $state()

  let info = $state<KitD1Info>({
    path: '', exists: false, goVersion: '', gitBranch: '', gitDirty: false,
    lastTag: '', instances: [], consumers: [], error: '',
  })
  let actions = $state<KitD1ActionDef[]>([])
  let whoami = $state('')
  let databases = $state<KitD1Databases>({ account: '', databases: [], error: '' })
  let keys = $state<KitD1Key[]>([])
  let keysLoaded = $state(false)
  let keyLoading = $state(false)
  // Instancia en curso ('*' = todas) para deshabilitar los botones.
  let keyBusy = $state('')
  let keyMsg = $state('')
  let revealed = $state<string[]>([])
  let loading = $state(true)
  let whoLoading = $state(false)
  let dbLoading = $state(false)
  let error = $state('')
  let selected = $state('')
  let version = $state('')
  // Confirmación de dos pasos para acciones peligrosas: guarda el id armado.
  let armed = $state('')
  let armTimer: ReturnType<typeof setTimeout> | undefined

  const groups: { id: string; label: string }[] = [
    { id: 'worker', label: 'Worker' },
    { id: 'nube', label: 'Nube / Cloudflare' },
    { id: 'claves', label: 'Claves y tenants' },
    { id: 'kit', label: 'Kit' },
  ]

  // Marca corta de cada bloque de acciones: distingue los grupos de un vistazo.
  function groupMark(id: string): string {
    switch (id) {
      case 'worker': return 'W'
      case 'nube': return 'C'
      case 'claves': return 'K'
      default: return 'T'
    }
  }

  function onKey(e: KeyboardEvent) {
    if (e.key === 'Escape') onClose()
  }

  async function load() {
    loading = true
    error = ''
    try {
      info = await kitD1Info()
      if (!selected && info.instances.length) selected = info.instances[0].name
    } catch (e) {
      error = (e as Error).message
    }
    try {
      actions = await kitD1Actions()
    } catch {
      actions = []
    }
    loading = false
    if (info.exists) {
      void refreshWhoami()
      void loadDatabases()
    }
  }

  async function loadDatabases() {
    dbLoading = true
    try {
      databases = await kitD1Databases()
    } catch (e) {
      databases = { account: '', databases: [], error: (e as Error).message }
    } finally {
      dbLoading = false
    }
  }

  // Tamaño legible como el dashboard (512 B, 12.4 kB, 3.1 MB).
  function fmtBytes(n: number): string {
    if (!n) return '—'
    const units = ['B', 'kB', 'MB', 'GB', 'TB']
    let v = n
    let i = 0
    while (v >= 1024 && i < units.length - 1) {
      v /= 1024
      i++
    }
    return `${i === 0 ? v : v.toFixed(1)} ${units[i]}`
  }

  // Contadores del dashboard: 1.2k, 3.4M…
  function fmtNum(n: number): string {
    if (n < 1000) return String(n)
    if (n < 1e6) return `${(n / 1e3).toFixed(1)}k`
    if (n < 1e9) return `${(n / 1e6).toFixed(1)}M`
    return `${(n / 1e9).toFixed(1)}G`
  }

  async function refreshWhoami() {
    whoLoading = true
    whoami = ''
    try {
      whoami = await kitD1Whoami()
    } catch (e) {
      whoami = (e as Error).message
    } finally {
      whoLoading = false
    }
  }

  // --- claves de instancia -------------------------------------------------
  // Consultar y generar tocan Wrangler (varios segundos), por eso van aparte
  // del estado que carga al abrir el modal.
  async function loadKeys() {
    keyLoading = true
    keyMsg = ''
    try {
      keys = await kitD1Keys()
      keysLoaded = true
    } catch (e) {
      keyMsg = (e as Error).message
    } finally {
      keyLoading = false
    }
  }

  async function generateKey(instance: string) {
    keyBusy = instance
    keyMsg = ''
    try {
      const k = await kitD1GenerateKey(instance)
      keys = keys.map((x) => (x.instance === k.instance ? k : x))
      keysLoaded = true
      if (k.error) keyMsg = `${instance}: ${k.error}`
      else if (k.keyFile) keyMsg = `${instance}: .key escrito en ${k.keyFile}`
    } catch (e) {
      keyMsg = (e as Error).message
    } finally {
      keyBusy = ''
    }
  }

  async function generateAllKeys() {
    keyBusy = '*'
    keyMsg = ''
    try {
      keys = await kitD1GenerateAllKeys()
      keysLoaded = true
      const written = keys.filter((k) => k.keyFile).length
      keyMsg = `Archivos .key escritos: ${written} de ${keys.length}.`
    } catch (e) {
      keyMsg = (e as Error).message
    } finally {
      keyBusy = ''
    }
  }

  function toggleReveal(instance: string) {
    revealed = revealed.includes(instance)
      ? revealed.filter((x) => x !== instance)
      : [...revealed, instance]
  }

  // La clave es una credencial: oculta el cuerpo y deja prefijo y sufijo.
  function maskKey(k: string): string {
    const i = k.indexOf('_')
    return `${i >= 0 ? k.slice(0, i + 1) : ''}${'•'.repeat(8)}${k.slice(-4)}`
  }

  function sourceLabel(k: KitD1Key): string {
    switch (k.source) {
      case 'keys-file': return 'sync-keys.json'
      case 'kv': return 'KV de ruteo'
      case 'generated': return 'nueva'
      default: return ''
    }
  }

  async function copyKey(k: KitD1Key) {
    try {
      await navigator.clipboard.writeText(k.key)
      keyMsg = `Clave de ${k.instance} copiada al portapapeles.`
    } catch {
      keyMsg = 'No se pudo copiar al portapapeles.'
    }
  }

  async function pickPath() {
    try {
      info = await kitD1PickPath()
      if (!selected && info.instances.length) selected = info.instances[0].name
      if (info.exists) {
        void refreshWhoami()
        void loadDatabases()
      }
    } catch (e) {
      error = (e as Error).message
    }
  }

  async function clearPath() {
    try {
      info = await kitD1SetPath('')
      whoami = ''
      databases = { account: '', databases: [], error: '' }
      keys = []
      keysLoaded = false
      keyMsg = ''
      if (info.exists) {
        void refreshWhoami()
        void loadDatabases()
      }
    } catch (e) {
      error = (e as Error).message
    }
  }

  function arm(id: string): boolean {
    if (armed === id) {
      clearTimeout(armTimer)
      armed = ''
      return true
    }
    armed = id
    clearTimeout(armTimer)
    armTimer = setTimeout(() => (armed = ''), 4000)
    return false
  }

  async function run(a: KitD1ActionDef) {
    error = ''
    if (a.needsInstance && !selected) {
      error = 'Elige una instancia primero.'
      return
    }
    if (a.dangerous && !arm(a.id)) return
    try {
      const script = await kitD1Script(a.id, selected, version)
      onRun(`Kit D1 · ${a.label}`, script)
      if (a.id === 'tag') version = ''
    } catch (e) {
      error = (e as Error).message
    }
  }

  onMount(async () => {
    void load()
    await tick()
    box?.focus()
  })
</script>

<div class="modal-backdrop" onclick={onClose} role="presentation">
  <div
    class="modal kitd1"
    bind:this={box}
    tabindex="-1"
    role="dialog"
    aria-modal="true"
    aria-label="Kit D1"
    onclick={(e) => e.stopPropagation()}
    onkeydown={onKey}
  >
    <header class="kd-head">
      <div class="kd-id">
        <div class="kd-logo">◫</div>
        <div class="kd-names">
          <div class="kd-title">Kit D1</div>
          <div class="kd-sub" title={info.path || ''}>
            {loading ? 'Detectando…' : info.exists ? (info.path || 'Ruta automática') : 'Sin kit detectado'}
          </div>
        </div>
      </div>
      <div class="kd-head-right">
        {#if loading}
          <span class="kd-state">Cargando…</span>
        {:else if info.exists}
          <span class="kd-state ok"><i></i>Listo</span>
        {:else}
          <span class="kd-state off"><i></i>Sin kit</span>
        {/if}
        <button class="kd-close" onclick={onClose} aria-label="Cerrar">×</button>
      </div>
    </header>

    <div class="kd-body">
    {#if loading}
      <div class="kd-loading"><span class="kd-spinner"></span>Leyendo el kit…</div>
    {:else}
      <section class="sec">
        <div class="sec-title"><span class="sec-dot"></span>Ubicación</div>
        <div class="path-row">
          <span class="path" title={info.path || '(sin fijar)'}>
            {info.path || '(autodetectar)'}
          </span>
          <button class="pill" onclick={pickPath}>Elegir ruta</button>
          {#if info.path}<button class="pill" onclick={clearPath}>Autodetectar</button>{/if}
        </div>
        {#if !info.exists}
          <p class="warn">{info.error || 'No se encontró el kit en esa ruta.'}</p>
        {:else}
          <div class="badges">
            <span class="badge">módulo Go {info.goVersion || '?'}</span>
            {#if info.gitBranch}<span class="badge">{info.gitBranch}{info.gitDirty ? ' *' : ''}</span>{/if}
            {#if info.lastTag}<span class="badge">tag {info.lastTag}</span>{/if}
            <span class="badge">{info.instances.length} instancias</span>
          </div>
        {/if}
      </section>

      {#if info.exists}
        <section class="sec">
          <div class="sec-title"><span class="sec-dot"></span>
            Wrangler
            <button class="lnk" onclick={refreshWhoami} disabled={whoLoading}>
              {whoLoading ? 'consultando…' : 'Actualizar'}
            </button>
          </div>
          <pre class="who">{whoami || 'Sin sesión de Wrangler (usa Wrangler login).'}</pre>
        </section>

        <section class="sec">
          <div class="sec-title"><span class="sec-dot"></span>
            Bases D1
            <button class="lnk" onclick={loadDatabases} disabled={dbLoading}>
              {dbLoading ? 'consultando…' : 'Actualizar'}
            </button>
          </div>
          {#if databases.error}
            <p class="warn">{databases.error}</p>
          {:else if dbLoading && !databases.databases.length}
            <p class="hint">Consultando Cloudflare…</p>
          {:else if !databases.databases.length}
            <p class="hint">La cuenta no tiene bases D1.</p>
          {:else}
            <div class="db-list">
              <div class="db-head">
                <span>Base</span>
                <span>Tamaño</span>
                <span>Queries 24 h</span>
                <span>Rows 24 h</span>
              </div>
              {#each databases.databases as db (db.id)}
                <div class="db" class:missing={db.missing}>
                  <span class="db-name" title={db.id}>
                    {db.name}
                    {#if db.missing}<span class="tag bad">no existe</span>{/if}
                    <span class="db-map">
                      {#if db.instance}{db.instance}{:else}sin instancia{/if}
                      {#if db.worker} · {db.worker}{/if}
                    </span>
                  </span>
                  <span class="num">{db.missing ? '—' : fmtBytes(db.fileSize)}</span>
                  <span class="num" title="lecturas / escrituras">
                    {#if db.analytics}{fmtNum(db.readQueries)} / {fmtNum(db.writeQueries)}{:else}—{/if}
                  </span>
                  <span class="num" title="rows leídas / escritas">
                    {#if db.analytics}{fmtNum(db.rowsRead)} / {fmtNum(db.rowsWritten)}{:else}—{/if}
                  </span>
                </div>
              {/each}
            </div>
            <p class="hint">
              Métricas de las últimas 24 h de la cuenta {databases.account || '(sin identificar)'}, igual que el dashboard de Cloudflare.
            </p>
          {/if}
        </section>

        <section class="sec">
          <div class="sec-title"><span class="sec-dot"></span>Instancias del worker</div>
          {#if info.instances.length}
            <div class="inst-grid">
              {#each info.instances as ins (ins.name)}
                <button
                  class="inst"
                  class:sel={selected === ins.name}
                  onclick={() => (selected = ins.name)}
                >
                  <span class="inst-name">{ins.name}</span>
                  <span class="inst-worker">{ins.workerName || '(sin worker)'}</span>
                  <span class="inst-url" title={ins.workerUrl}>{ins.workerUrl || 'sin URL'}</span>
                  {#if ins.databaseName}
                    <span class="inst-db" title={ins.databaseId}>base {ins.databaseName}</span>
                  {/if}
                  <span class="tags">
                    {#if ins.hasPackage}<span class="tag">pkg</span>{/if}
                    {#if ins.hasSchema}<span class="tag">schema</span>{/if}
                    {#if ins.hasKeys}<span class="tag">keys</span>{/if}
                  </span>
                </button>
              {/each}
            </div>
          {:else}
            <p class="hint">No hay instancias en worker/instances.</p>
          {/if}
        </section>

        <section class="sec">
          <div class="sec-title"><span class="sec-dot"></span>
            Claves de instancia
            {#if keysLoaded}
              <button class="lnk" onclick={loadKeys} disabled={keyLoading || keyBusy !== ''}>
                {keyLoading ? 'consultando…' : 'Actualizar'}
              </button>
            {/if}
          </div>
          {#if !keysLoaded}
            <p class="hint">
              Compass emite el archivo <code>.key</code> de cada worker (workerUrl + schoolKey).
              Reutiliza la clave ya registrada en el KV de ruteo y solo crea una nueva si el
              worker no tiene ninguna.
            </p>
            <div class="action-grid">
              <button class="pill act" onclick={loadKeys} disabled={keyLoading || keyBusy !== ''}>
                {keyLoading ? 'Consultando…' : 'Consultar claves'}
              </button>
              <button class="pill act" onclick={generateAllKeys} disabled={keyBusy !== ''}>
                {keyBusy === '*' ? 'Generando…' : 'Generar todas'}
              </button>
            </div>
          {:else if !keys.length}
            <p class="hint">No hay instancias en worker/instances.</p>
          {:else}
            <div class="key-list">
              {#each keys as k (k.instance)}
                <div class="key-row">
                  <span class="key-name">
                    {k.instance}
                    <span class="key-sub">
                      {k.worker || 'sin worker'}{#if k.source} · {sourceLabel(k)}{/if}{#if k.extra} · {k.extra} clave(s) ajena(s){/if}
                    </span>
                  </span>
                  {#if k.key}
                    <code class="key-val">{revealed.includes(k.instance) ? k.key : maskKey(k.key)}</code>
                    <button class="lnk" onclick={() => toggleReveal(k.instance)}>
                      {revealed.includes(k.instance) ? 'Ocultar' : 'Ver'}
                    </button>
                    <button class="pill mini" onclick={() => copyKey(k)}>Copiar</button>
                  {/if}
                  <button
                    class="pill mini"
                    onclick={() => generateKey(k.instance)}
                    disabled={keyBusy !== ''}
                    title={k.key ? 'Escribe el archivo .key con la clave existente' : 'Crea una clave, la registra en el KV y escribe el .key'}
                  >
                    {keyBusy === k.instance ? '…' : k.key ? 'Exportar .key' : 'Generar key'}
                  </button>
                </div>
                {#if k.error}<div class="msg error">{k.instance}: {k.error}</div>{/if}
                {#if k.note}<div class="msg note">{k.note}</div>{/if}
              {/each}
            </div>
            <div class="action-grid">
              <button class="pill act" onclick={generateAllKeys} disabled={keyBusy !== ''}>
                {keyBusy === '*' ? 'Generando…' : 'Generar todas'}
              </button>
            </div>
            {#if keyMsg}<p class="hint">{keyMsg}</p>{/if}
          {/if}
        </section>

        <section class="sec">
          <div class="sec-title"><span class="sec-dot"></span>Consumidores del workspace</div>
          {#if info.consumers.length}
            <div class="consumer-list">
              {#each info.consumers as c (c.path)}
                <div class="consumer">
                  <span class="consumer-name">{c.name}</span>
                  <span class="consumer-meta">
                    {#if c.engine === 'go'}
                      módulo Go {c.version || ''}{c.local ? ' · local (go.work)' : ''}
                    {:else}
                      Flutter (worker)
                    {/if}
                  </span>
                </div>
              {/each}
            </div>
          {:else}
            <p class="hint">No se detectaron proyectos que usen el kit.</p>
          {/if}
        </section>

        <section class="sec actions">
          <div class="sec-title"><span class="sec-dot"></span>Acciones</div>
          {#each groups as g (g.id)}
            {@const inGroup = actions.filter((a) => a.group === g.id)}
            {#if inGroup.length}
              <div class="group" data-group={g.id}>
                <div class="group-head">
                  <span class="group-mark">{groupMark(g.id)}</span>
                  <span>{g.label}</span>
                  <span class="group-count">{inGroup.length}</span>
                </div>
                <div class="action-grid">
                  {#each inGroup as a (a.id)}
                    {#if a.id === 'tag'}
                      <div class="tag-row">
                        <input
                          class="set-input ver"
                          bind:value={version}
                          placeholder="v0.1.0"
                          spellcheck="false"
                        />
                        <button
                          class="pill"
                          class:danger={a.dangerous && armed === a.id}
                          title={a.description}
                          onclick={() => run(a)}
                        >
                          {a.dangerous && armed === a.id ? '¿Seguro? pulsa de nuevo' : a.label}
                        </button>
                      </div>
                    {:else}
                      <button
                        class="pill act"
                        class:danger={a.dangerous && armed === a.id}
                        title={a.description}
                        onclick={() => run(a)}
                        disabled={a.needsInstance && !selected}
                      >
                        {a.dangerous && armed === a.id ? '¿Seguro? pulsa de nuevo' : a.label}
                      </button>
                    {/if}
                  {/each}
                </div>
              </div>
            {/if}
          {/each}
          <p class="hint foot">
            Las acciones peligrosas piden confirmación dos veces. Se ejecutan en una pestaña del terminal de Compass.
          </p>
        </section>
      {/if}

      {#if error}<div class="msg error">{error}</div>{/if}
    {/if}
    </div>
  </div>
</div>

<style>
  :global(.modal.kitd1) {
    width: 720px; max-width: 94vw; max-height: 90vh;
    display: flex; flex-direction: column; padding: 0; overflow: hidden;
    background: color-mix(in srgb, var(--panel) 82%, transparent);
    backdrop-filter: blur(20px) saturate(140%);
    border: 1px solid color-mix(in srgb, var(--text) 12%, var(--border));
    border-radius: 16px;
    box-shadow: var(--shadow-3), inset 0 1px 0 color-mix(in srgb, var(--text) 9%, transparent);
  }

  /* Cabecera fija: el cuerpo se desplaza solo, asi el titulo y el estado
     siguen visibles con media docena de secciones. */
  .kd-head {
    display: flex; align-items: center; justify-content: space-between; gap: 12px;
    flex-shrink: 0; padding: 14px 18px;
    border-bottom: 1px solid var(--border);
    background: linear-gradient(180deg, color-mix(in srgb, var(--panel) 70%, var(--bg)), transparent);
  }
  .kd-id { display: flex; align-items: center; gap: 12px; min-width: 0; }
  .kd-logo {
    display: grid; place-items: center; width: 36px; height: 36px; flex-shrink: 0;
    border: 1px solid color-mix(in srgb, var(--accent) 45%, var(--border));
    border-radius: 11px; background: color-mix(in srgb, var(--accent) 16%, transparent);
    color: var(--accent); font-size: 19px;
    box-shadow: inset 0 1px 0 rgba(255, 255, 255, .08);
  }
  .kd-names { min-width: 0; }
  .kd-title { font-size: 15px; font-weight: 700; letter-spacing: -.02em; color: var(--text); }
  .kd-sub {
    max-width: 480px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
    font-size: 10px; color: var(--muted);
  }
  .kd-head-right { display: flex; align-items: center; gap: 10px; flex-shrink: 0; }
  .kd-state {
    display: inline-flex; align-items: center; gap: 6px; padding: 4px 9px;
    border: 1px solid var(--border); border-radius: 20px;
    background: color-mix(in srgb, var(--panel) 60%, transparent);
    font-size: 10px; color: var(--muted);
  }
  .kd-state i { width: 6px; height: 6px; border-radius: 50%; background: var(--muted); }
  .kd-state.ok { color: var(--green); border-color: color-mix(in srgb, var(--green) 40%, transparent); }
  .kd-state.ok i { background: var(--green); box-shadow: 0 0 0 3px color-mix(in srgb, var(--green) 16%, transparent); }
  .kd-state.off i { background: var(--yellow); }
  .kd-close {
    display: grid; place-items: center; width: 30px; height: 30px; padding: 0;
    border: 1px solid var(--border); border-radius: 50%;
    background: color-mix(in srgb, var(--panel) 55%, transparent); color: var(--muted);
    font-size: 16px; line-height: 1; cursor: pointer;
    transition: color .16s ease, background .16s ease, border-color .16s ease, transform .16s ease;
  }
  .kd-close:hover { color: var(--text); border-color: color-mix(in srgb, var(--danger) 55%, var(--border)); background: color-mix(in srgb, var(--danger) 16%, transparent); transform: rotate(90deg); }
  .kd-close:active { transform: rotate(90deg) scale(.92); }

  .kd-body { display: flex; flex-direction: column; gap: 10px; flex: 1 1 auto; min-height: 0; overflow-y: auto; padding: 16px 18px 20px; }
  .kd-body::-webkit-scrollbar { width: 8px; }
  .kd-body::-webkit-scrollbar-thumb { border-radius: 8px; background: color-mix(in srgb, var(--border) 80%, transparent); }
  .kd-loading { display: flex; align-items: center; justify-content: center; gap: 10px; padding: 48px 0; color: var(--muted); font-size: 12px; }
  .kd-spinner {
    width: 14px; height: 14px; border: 2px solid color-mix(in srgb, var(--accent) 25%, transparent);
    border-top-color: var(--accent); border-radius: 50%; animation: kd-spin .8s linear infinite;
  }
  @keyframes kd-spin { to { transform: rotate(360deg); } }

  .sec {
    padding: 13px 14px; border: 1px solid color-mix(in srgb, var(--border) 75%, transparent);
    border-radius: 12px; background: color-mix(in srgb, var(--panel) 42%, var(--bg));
  }
  .sec-title {
    display: flex; align-items: center; gap: 7px; margin-bottom: 10px;
    font-size: 10px; font-weight: 700; text-transform: uppercase; letter-spacing: .1em; color: var(--muted);
  }
  .sec-dot { width: 7px; height: 7px; flex-shrink: 0; border-radius: 50%; background: var(--accent); box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 14%, transparent); }
  .hint { margin: 8px 0 0; font-size: 10px; line-height: 1.5; color: var(--muted); }
  .hint.foot {
    margin: 10px 0 0; padding: 9px 11px; border-radius: 9px;
    border-left: 2px solid var(--accent); background: color-mix(in srgb, var(--accent) 8%, transparent);
  }
  .warn {
    margin: 9px 0 0; padding: 8px 10px; border-radius: 8px;
    border: 1px solid color-mix(in srgb, var(--yellow) 35%, transparent);
    background: color-mix(in srgb, var(--yellow) 10%, transparent);
    font-size: 11px; color: var(--yellow);
  }
  .lnk { margin-left: auto; border: none; background: none; color: var(--muted); font: inherit; font-size: 10px; cursor: pointer; }
  .lnk:hover { color: var(--accent); }

  .pill {
    padding: 7px 11px; border: 1px solid var(--border); border-radius: 8px;
    background: color-mix(in srgb, var(--panel) 70%, var(--bg));
    color: var(--text); font: inherit; font-size: 11px; cursor: pointer;
    transition: background .14s ease, border-color .14s ease, transform .1s ease;
  }
  .pill:hover:not(:disabled) { border-color: color-mix(in srgb, var(--accent) 60%, var(--border)); background: color-mix(in srgb, var(--accent) 14%, var(--panel)); }
  .pill:active:not(:disabled) { transform: translateY(1px); }
  .pill:disabled { opacity: .45; cursor: not-allowed; }
  .pill.act { border-color: color-mix(in srgb, var(--accent) 42%, var(--border)); background: color-mix(in srgb, var(--accent) 12%, var(--panel)); }
  .pill.mini { padding: 4px 9px; font-size: 10px; }
  .pill.danger { color: var(--red) !important; border-color: var(--red) !important; background: color-mix(in srgb, var(--red) 16%, transparent) !important; }

  .path-row { display: flex; align-items: center; gap: 7px; }
  .path {
    flex: 1 1 auto; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
    padding: 7px 10px; border: 1px solid var(--border); border-radius: 8px;
    background: color-mix(in srgb, var(--panel) 55%, transparent);
    font-size: 11px; color: var(--text);
  }
  .badges { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 10px; }
  .badge {
    padding: 3px 9px; border: 1px solid color-mix(in srgb, var(--accent) 30%, var(--border));
    border-radius: 4px; background: color-mix(in srgb, var(--accent) 10%, transparent);
    font-size: 9px; font-weight: 600; letter-spacing: .03em; text-transform: uppercase; color: var(--muted);
  }
  .who {
    margin: 0; padding: 9px 11px; border: 1px solid var(--border); border-radius: 8px;
    background: var(--surface-2);
    font-size: 10px; line-height: 1.5; white-space: pre-wrap; word-break: break-word;
    max-height: 120px; overflow-y: auto; color: var(--muted);
  }

  .inst-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 8px; }
  .inst {
    position: relative; display: flex; flex-direction: column; gap: 3px; text-align: left;
    padding: 9px 11px; border: 1px solid var(--border); border-radius: 10px;
    background: color-mix(in srgb, var(--panel) 50%, transparent);
    color: var(--text); font: inherit; cursor: pointer;
    transition: border-color .14s ease, background .14s ease;
  }
  .inst:hover { border-color: color-mix(in srgb, var(--accent) 60%, var(--border)); }
  .inst.sel { border-color: var(--accent); background: color-mix(in srgb, var(--accent) 12%, transparent); }
  .inst.sel::after { content: '✓'; position: absolute; top: 7px; right: 9px; font-size: 11px; color: var(--accent); }
  .inst-name { font-size: 11px; font-weight: 700; }
  .inst-worker, .inst-url, .inst-db { font-size: 10px; color: var(--muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .inst-db { font-size: 9px; }

  .db-list { border: 1px solid var(--border); border-radius: 10px; overflow: hidden; }
  .db-head, .db { display: grid; grid-template-columns: 1.9fr .8fr 1.1fr 1.2fr; gap: 8px; align-items: center; padding: 7px 10px; }
  .db-head {
    font-size: 9px; text-transform: uppercase; letter-spacing: .06em; color: var(--muted);
    background: color-mix(in srgb, var(--panel) 80%, transparent); border-bottom: 1px solid var(--border);
  }
  .db { font-size: 11px; border-bottom: 1px solid color-mix(in srgb, var(--border) 65%, transparent); }
  .db:last-child { border-bottom: none; }
  .db.missing { opacity: .7; }
  .db-name { display: flex; flex-wrap: wrap; align-items: center; gap: 5px; min-width: 0; font-weight: 600; }
  .db-map { flex-basis: 100%; font-size: 9px; font-weight: 400; color: var(--muted); }
  .num { font-size: 10px; color: var(--muted); font-variant-numeric: tabular-nums; white-space: nowrap; }
  .tags { display: flex; gap: 4px; }
  .tag { font-size: 9px; color: var(--accent); opacity: .85; }
  .tag.bad { color: var(--red); }

  .consumer-list { display: flex; flex-direction: column; }
  .consumer {
    display: flex; align-items: center; justify-content: space-between; gap: 8px;
    padding: 8px 10px; border-bottom: 1px solid color-mix(in srgb, var(--border) 65%, transparent); font-size: 11px;
  }
  .consumer:last-child { border-bottom: none; }
  .consumer-name { font-weight: 600; }
  .consumer-meta { color: var(--muted); font-size: 10px; }

  .key-list { border: 1px solid var(--border); border-radius: 10px; overflow: hidden; }
  .key-row {
    display: flex; align-items: center; gap: 8px; padding: 8px 10px;
    border-bottom: 1px solid color-mix(in srgb, var(--border) 65%, transparent); font-size: 11px;
  }
  .key-row:last-child { border-bottom: none; }
  .key-name { display: flex; flex-direction: column; min-width: 110px; font-weight: 600; }
  .key-sub { font-size: 9px; font-weight: 400; color: var(--muted); }
  .key-val {
    flex: 1 1 auto; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 10px;
    color: var(--text); letter-spacing: .02em;
  }

  .actions .sec-title { margin-bottom: 4px; }
  .group { padding: 10px 0 4px; border-bottom: 1px solid color-mix(in srgb, var(--border) 60%, transparent); }
  .group:last-of-type { border-bottom: none; }
  .group-head { display: flex; align-items: center; gap: 8px; font-size: 10px; font-weight: 600; color: var(--text); }
  .group-mark {
    display: grid; place-items: center; width: 19px; height: 19px; flex-shrink: 0;
    border: 1px solid color-mix(in srgb, var(--accent) 40%, var(--border)); border-radius: 6px;
    background: color-mix(in srgb, var(--accent) 12%, transparent);
    font-size: 9px; font-weight: 700; color: var(--accent);
  }
  .group[data-group='nube'] .group-mark { border-color: color-mix(in srgb, var(--brand) 45%, transparent); background: color-mix(in srgb, var(--brand) 14%, transparent); color: var(--brand); }
  .group[data-group='claves'] .group-mark { border-color: color-mix(in srgb, var(--yellow) 45%, transparent); background: color-mix(in srgb, var(--yellow) 12%, transparent); color: var(--yellow); }
  .group[data-group='kit'] .group-mark { border-color: color-mix(in srgb, var(--green) 45%, transparent); background: color-mix(in srgb, var(--green) 12%, transparent); color: var(--green); }
  .group-count { margin-left: auto; font-size: 9px; font-weight: 400; color: var(--muted); }
  .action-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: 7px; margin-top: 9px; }
  .group[data-group='nube'] .pill.act { border-color: color-mix(in srgb, var(--brand) 38%, var(--border)); background: color-mix(in srgb, var(--brand) 10%, var(--panel)); }
  .group[data-group='claves'] .pill.act { border-color: color-mix(in srgb, var(--yellow) 34%, var(--border)); background: color-mix(in srgb, var(--yellow) 9%, var(--panel)); }
  .group[data-group='kit'] .pill.act { border-color: color-mix(in srgb, var(--green) 34%, var(--border)); background: color-mix(in srgb, var(--green) 9%, var(--panel)); }
  .tag-row { display: flex; gap: 7px; align-items: center; }
  .set-input {
    padding: 7px 9px; border: 1px solid var(--border); border-radius: 8px;
    background: var(--panel); color: var(--text); font: inherit; font-size: 11px; outline: none;
  }
  .set-input:focus { border-color: var(--accent); }
  .set-input.ver { width: 100px; }

  .msg { margin: 9px 0 0; padding: 7px 10px; border-radius: 8px; font-size: 11px; white-space: pre-wrap; }
  .msg.error { color: var(--red); background: color-mix(in srgb, var(--red) 12%, transparent); }
  .msg.note { color: var(--muted); background: color-mix(in srgb, var(--panel) 60%, transparent); }
</style>
