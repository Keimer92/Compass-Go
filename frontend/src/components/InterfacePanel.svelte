<script lang="ts">
  import { onMount } from 'svelte'
  import {
    backgroundImage,
    getModules,
    getSettings,
    pickBackground,
    resetBackground,
    setSettings,
    onWorkspaceChanged,
    type BackgroundInfo,
    type ModuleInfo,
    type Settings,
    type ThemeMode,
  } from '../lib/bridge'
  import { svg } from '../lib/icons'

  let {
    onClose,
    onPreview,
    onbackground,
    cardColor,
    mode,
    onmode,
  }: {
    onClose: () => void
    onPreview: (patch: Partial<Settings>) => void
    onbackground: (info: BackgroundInfo) => void
    cardColor: (key: string) => string
    mode: ThemeMode
    onmode: (mode: ThemeMode) => void
  } = $props()

  // Ribbon de acentos predefinidos. El primero es el de fabrica (vacio).
  const ACCENTS: { value: string; color: string; label: string }[] = [
    { value: '', color: '#f2842c', label: 'Naranja' },
    { value: '#3ddc97', color: '#3ddc97', label: 'Mint' },
    { value: '#f472b6', color: '#f472b6', label: 'Pink' },
    { value: '#22d3ee', color: '#22d3ee', label: 'Cyan' },
    { value: '#a78bfa', color: '#a78bfa', label: 'Púrpura' },
    { value: '#ef4444', color: '#ef4444', label: 'Escarlata' },
  ]

  let modules = $state<ModuleInfo[]>([])
  let hidden = $state<string[]>([])
  let order = $state<string[]>([])
  let accents = $state<Record<string, string>>({})
  let size = $state<Settings['card_size']>('cozy')
  let accentColor = $state('')
  let bg = $state<BackgroundInfo | null>(null)
  let bgScope = $state<Settings['background_scope']>('none')
  let bgStrength = $state(45)
  let bgBlur = $state(0)
  let bgBusy = $state(false)
  let sidebarWidth = $state(252)
  let rightWidth = $state(300)
  let busy = $state(false)
  let error = $state('')
  let dragKey = $state<string | null>(null)

  // Orden efectivo: primero los guardados que siguen existiendo, luego el
  // resto del catalogo en su orden natural. Asi un modulo nuevo nunca se
  // pierde por no estar en card_order.
  const ordered = $derived.by(() => {
    const byKey = new Map(modules.map((m) => [m.key, m]))
    const out: ModuleInfo[] = []
    for (const key of order) {
      const m = byKey.get(key)
      if (m) {
        out.push(m)
        byKey.delete(key)
      }
    }
    for (const m of modules) if (byKey.has(m.key)) out.push(m)
    return out
  })

  // El catalogo depende del proyecto activo (o del catalogo completo si no
  // hay ninguno): se recarga al cambiar de proyecto para que los acentos y la
  // lista de modulos no queden obsoletos con el modal abierto.
  async function loadModules() {
    try {
      modules = await getModules()
    } catch (e) {
      error = (e as Error).message
    }
  }

  onMount(async () => {
    try {
      const [mods, saved, bgInfo] = await Promise.all([
        getModules(),
        getSettings(),
        backgroundImage(),
      ])
      modules = mods
      hidden = [...(saved.card_hidden ?? [])]
      order = [...(saved.card_order ?? [])]
      accents = { ...(saved.card_accents ?? {}) }
      size = saved.card_size
      accentColor = saved.accent_color ?? ''
      bg = bgInfo
      bgScope = saved.background_scope ?? 'none'
      bgStrength = saved.background_strength ?? 45
      bgBlur = saved.background_blur ?? 0
      sidebarWidth = saved.sidebar_width
      rightWidth = saved.right_width
    } catch (e) {
      error = (e as Error).message
    }
  })

  onMount(() => {
    const off = onWorkspaceChanged(() => { void loadModules() })
    return typeof off === 'function' ? off : undefined
  })

  function preview(patch: Partial<Settings>) {
    onPreview(patch)
  }

  function setAccentColor(value: string) {
    accentColor = value
    preview({ accent_color: value })
  }

  function setBgScope(scope: Settings['background_scope']) {
    bgScope = scope
    preview({ background_scope: scope })
  }

  function setBgStrength(value: number) {
    bgStrength = Math.round(value)
    preview({ background_strength: bgStrength })
  }

  function setBgBlur(value: number) {
    bgBlur = Math.round(value)
    preview({ background_blur: bgBlur })
  }

  async function chooseBackground() {
    if (bgBusy) return
    bgBusy = true
    try {
      const info = await pickBackground()
      bg = info
      onbackground(info)
      bgScope = info.scope
      bgStrength = info.strength
      bgBlur = info.blur
      preview({
        background_path: info.path,
        background_scope: info.scope,
        background_strength: info.strength,
        background_blur: info.blur,
      })
    } finally {
      bgBusy = false
    }
  }

  async function clearBackground() {
    if (bgBusy) return
    bgBusy = true
    try {
      const info = await resetBackground()
      bg = info
      onbackground(info)
      bgScope = 'none'
      preview({ background_path: '', background_scope: 'none' })
    } finally {
      bgBusy = false
    }
  }

  function setSize(next: Settings['card_size']) {
    size = next
    preview({ card_size: next })
  }

  function setSidebar(next: number) {
    sidebarWidth = Math.min(360, Math.max(200, Math.round(next)))
    preview({ sidebar_width: sidebarWidth })
  }

  function setRight(next: number) {
    rightWidth = Math.min(480, Math.max(240, Math.round(next)))
    preview({ right_width: rightWidth })
  }

  function toggle(key: string) {
    hidden = hidden.includes(key) ? hidden.filter((k) => k !== key) : [...hidden, key]
    preview({ card_hidden: hidden })
  }

  function move(key: string, delta: number) {
    const keys = ordered.map((m) => m.key)
    const from = keys.indexOf(key)
    const to = from + delta
    if (from < 0 || to < 0 || to >= keys.length) return
    keys.splice(to, 0, keys.splice(from, 1)[0])
    order = keys
    preview({ card_order: order })
  }

  function onKeydown(e: KeyboardEvent, key: string) {
    if (!e.altKey) return
    if (e.key === 'ArrowUp') {
      e.preventDefault()
      move(key, -1)
    } else if (e.key === 'ArrowDown') {
      e.preventDefault()
      move(key, 1)
    }
  }

  function dragStart(e: DragEvent, key: string) {
    dragKey = key
    e.dataTransfer?.setData('text/plain', key)
    if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move'
  }

  function dragOver(e: DragEvent, key: string) {
    if (!dragKey || dragKey === key) return
    e.preventDefault()
    const keys = ordered.map((m) => m.key)
    const from = keys.indexOf(dragKey)
    const to = keys.indexOf(key)
    if (from < 0 || to < 0) return
    keys.splice(to, 0, keys.splice(from, 1)[0])
    order = keys
  }

  function dragEnd() {
    if (dragKey) preview({ card_order: order })
    dragKey = null
  }

  function setAccent(key: string, value: string) {
    accents = { ...accents, [key]: value }
    preview({ card_accents: accents })
  }

  function clearAccent(key: string) {
    const next = { ...accents }
    delete next[key]
    accents = next
    preview({ card_accents: accents })
  }

  function resetModules() {
    hidden = []
    order = []
    accents = {}
    preview({ card_hidden: [], card_order: [], card_accents: {} })
  }

  async function save() {
    busy = true
    error = ''
    try {
      const cur = await getSettings()
      await setSettings({
        ...cur,
        card_hidden: hidden,
        card_order: order,
        card_accents: accents,
        card_size: size,
        accent_color: accentColor,
        background_path: bg?.path ?? '',
        background_scope: bgScope,
        background_strength: bgStrength,
        background_blur: bgBlur,
        sidebar_width: sidebarWidth,
        right_width: rightWidth,
      })
      onClose()
    } catch (e) {
      error = (e as Error).message
    } finally {
      busy = false
    }
  }
</script>

<div class="modal-backdrop iface-backdrop" onclick={onClose} role="presentation">
  <div class="modal interface" onclick={(e) => e.stopPropagation()} role="dialog" aria-label="Interfaz">
    <div class="modal-head"><span>Interfaz</span><button onclick={onClose}>×</button></div>

    <section class="iface-sec">
      <h3 class="iface-title">Apariencia</h3>
      <div class="mode-row" role="group" aria-label="Modo de color">
        {#each [['system', 'Sistema'], ['light', 'Claro'], ['dark', 'Oscuro']] as [id, label]}
          <button class="mode-btn" class:active={mode === id} onclick={() => onmode(id as ThemeMode)}>
            {label}
          </button>
        {/each}
      </div>
      <p class="iface-hint">El modo se aplica al instante; no depende de Guardar.</p>
    </section>

    <section class="iface-sec">
      <h3 class="iface-title">Acento de la interfaz</h3>
      <div class="accent-ribbon" role="radiogroup" aria-label="Acento de la interfaz">
        {#each ACCENTS as a}
          <button
            type="button"
            class="accent-chip"
            class:active={accentColor === a.value}
            style={`--chip:${a.color}`}
            role="radio"
            aria-checked={accentColor === a.value}
            aria-label={a.label}
            title={a.label}
            onclick={() => setAccentColor(a.value)}
          >
            <span class="accent-dot" aria-hidden="true"></span>
            <span class="accent-name">{a.label}</span>
          </button>
        {/each}
      </div>
      <p class="iface-hint">Tiñe botones, bordes de foco, pestañas activas y realces. Se previsualiza al instante.</p>
    </section>

    <section class="iface-sec">
      <h3 class="iface-title">Fondo de la ventana</h3>
      <div class="bg-row">
        <div
          class="bg-thumb"
          class:empty={!bg?.src}
          style={bg?.src ? `background-image:url("${bg.src}")` : ''}
        ></div>
        <div class="bg-actions">
          <button class="bg-pick" onclick={chooseBackground} disabled={bgBusy}>
            {bgBusy ? 'Leyendo…' : bg?.src ? 'Cambiar imagen' : 'Elegir imagen'}
          </button>
          {#if bg?.src}
            <button class="bg-clear" onclick={clearBackground} disabled={bgBusy}>Quitar</button>
          {/if}
        </div>
      </div>
      {#if bg?.error}<p class="iface-error">{bg.error}</p>{/if}
      <div class="bg-scope" role="group" aria-label="Alcance del fondo">
        {#each [['window', 'Toda'], ['center', 'Centro'], ['sides', 'Laterales'], ['none', 'Sin fondo']] as [id, label]}
          <button class="mode-btn" class:active={bgScope === id}
                  onclick={() => setBgScope(id as Settings['background_scope'])}>
            {label}
          </button>
        {/each}
      </div>
      <label class="iface-slider">
        <span>Intensidad <b>{bgStrength}%</b></span>
        <input type="range" min="0" max="100" step="1" value={bgStrength}
               oninput={(e) => setBgStrength(+e.currentTarget.value)} />
      </label>
      <label class="iface-slider">
        <span>Desenfoque <b>{bgBlur}px</b></span>
        <input type="range" min="0" max="24" step="1" value={bgBlur}
               oninput={(e) => setBgBlur(+e.currentTarget.value)} />
      </label>
      <p class="iface-hint">La imagen se copia a la carpeta de Compass: puedes mover o borrar el original.</p>
    </section>

    <section class="iface-sec">
      <h3 class="iface-title">Densidad</h3>
      <div class="mode-row" role="group" aria-label="Densidad de las cards">
        {#each [['compact', 'Compacta'], ['cozy', 'Normal'], ['large', 'Amplia']] as [id, label]}
          <button class="mode-btn" class:active={size === id} onclick={() => setSize(id as Settings['card_size'])}>
            {label}
          </button>
        {/each}
      </div>
    </section>

    <section class="iface-sec">
      <h3 class="iface-title">Paneles laterales</h3>
      <label class="iface-slider">
        <span>Barra lateral <b>{sidebarWidth}px</b></span>
        <input type="range" min="200" max="360" step="2" value={sidebarWidth}
               oninput={(e) => setSidebar(+e.currentTarget.value)} />
      </label>
      <label class="iface-slider">
        <span>Panel derecho <b>{rightWidth}px</b></span>
        <input type="range" min="240" max="480" step="2" value={rightWidth}
               oninput={(e) => setRight(+e.currentTarget.value)} />
      </label>
    </section>

    <section class="iface-sec">
      <div class="iface-head">
        <h3 class="iface-title">Módulos y acentos</h3>
        <button class="iface-reset" onclick={resetModules}>Restablecer</button>
      </div>
      <p class="iface-hint">Arrastra para reordenar, Alt+↑/↓ con el teclado. El color muestra el tono que usa la card; pulsa la muestra para cambiarlo. Se aplica a todos los proyectos.</p>
      <ul class="mod-list">
        {#each ordered as m (m.key)}
          <li class="mod-row" class:hidden={hidden.includes(m.key)}
              draggable="true"
              ondragstart={(e) => dragStart(e, m.key)}
              ondragover={(e) => dragOver(e, m.key)}
              ondrop={(e) => { e.preventDefault(); dragEnd() }}
              ondragend={dragEnd}
              tabindex="0"
              onkeydown={(e) => onKeydown(e, m.key)}>
            <span class="mod-grip" aria-hidden="true">⋮⋮</span>
            <span class="mod-icon" style="color:{cardColor(m.key)}">{@html svg(m.icon, 16)}</span>
            <span class="mod-text">
              <span class="mod-label">{m.label}</span>
              <span class="mod-desc">{m.description}</span>
            </span>
            <label class="mod-color" title="Color de acento">
              <input type="color" value={cardColor(m.key)}
                     aria-label={`Color de acento de ${m.label}`}
                     oninput={(e) => setAccent(m.key, e.currentTarget.value)} />
              {#if accents[m.key]}
                <button type="button" class="mod-clear" onclick={() => clearAccent(m.key)} title="Quitar color">×</button>
              {/if}
            </label>
            <button class="mod-eye" class:off={hidden.includes(m.key)}
                    onclick={() => toggle(m.key)}
                    aria-label={hidden.includes(m.key) ? `Mostrar ${m.label}` : `Ocultar ${m.label}`}
                    title={hidden.includes(m.key) ? 'Mostrar' : 'Ocultar'}>
              {hidden.includes(m.key) ? '◌' : '◉'}
            </button>
          </li>
        {/each}
      </ul>
    </section>

    {#if error}<p class="iface-error">{error}</p>{/if}
    <div class="modal-actions">
      <button onclick={onClose}>Cancelar</button>
      <button class="btn-primary" disabled={busy} onclick={save}>{busy ? 'Guardando…' : 'Guardar'}</button>
    </div>
  </div>
</div>

<style>
  .interface { width: 560px; max-width: 94vw; }
  /* El velo del modal no lleva desenfoque: este panel ajusta la transparencia y
     el desenfoque del fondo, y hay que ver el efecto real mientras se mueve el
     slider. Solo queda un tinte suave para separar el modal de la app. */
  .iface-backdrop {
    background: color-mix(in srgb, var(--bg) 18%, transparent);
    backdrop-filter: none;
  }
  .iface-sec { display: flex; flex-direction: column; gap: 9px; margin-bottom: 18px; }
  .iface-title { margin: 0; color: var(--muted); font-size: 10px; font-weight: 700; letter-spacing: .1em; text-transform: uppercase; }
  .iface-head { display: flex; align-items: center; justify-content: space-between; }
  .iface-hint { margin: 0; font-size: 10px; color: var(--muted); line-height: 1.5; }
  .iface-reset { padding: 3px 9px; border: 1px solid var(--border); border-radius: 8px; background: transparent; color: var(--muted); font-size: 10px; }
  .iface-reset:hover { color: var(--text); border-color: var(--accent); }
  .bg-row { display: flex; align-items: center; gap: 11px; }
  .bg-thumb { width: 104px; height: 62px; flex-shrink: 0; border: 1px solid var(--border); border-radius: 9px; background-color: var(--surface-3); background-size: cover; background-position: center; }
  .bg-thumb.empty { background-image: linear-gradient(135deg, color-mix(in srgb, var(--border) 50%, transparent), transparent 70%); }
  .bg-actions { display: flex; flex-wrap: wrap; gap: 7px; }
  .bg-pick, .bg-clear { padding: 7px 11px; border-radius: 8px; font-size: 11px; font-weight: 600; }
  .bg-pick { border: 1px solid color-mix(in srgb, var(--accent-solid) 45%, var(--border)); background: color-mix(in srgb, var(--accent-solid) 12%, transparent); color: var(--accent); }
  .bg-pick:hover:not(:disabled) { background: color-mix(in srgb, var(--accent-solid) 20%, transparent); }
  .bg-clear { border: 1px solid var(--border); background: transparent; color: var(--muted); }
  .bg-clear:hover:not(:disabled) { color: var(--danger); border-color: color-mix(in srgb, var(--danger) 55%, var(--border)); }
  .bg-pick:disabled, .bg-clear:disabled { opacity: .5; cursor: progress; }
  .bg-scope { display: grid; grid-template-columns: repeat(4, 1fr); gap: 4px; padding: 4px; border: 1px solid var(--border); border-radius: 10px; background: var(--surface-3); }
  .accent-ribbon { display: grid; grid-template-columns: repeat(6, 1fr); gap: 6px; }
  .accent-chip { display: flex; flex-direction: column; align-items: center; gap: 6px; padding: 9px 4px 7px; border: 1px solid var(--border); border-radius: 10px; background: var(--surface-2); color: var(--muted); font: inherit; font-size: 10px; font-weight: 600; cursor: pointer; transition: border-color .14s ease, background .14s ease, transform .12s ease, color .14s ease; }
  .accent-chip:hover { border-color: color-mix(in srgb, var(--chip) 55%, var(--border)); transform: translateY(-1px); color: var(--text); }
  .accent-chip.active { border-color: var(--chip); background: color-mix(in srgb, var(--chip) 15%, var(--surface-2)); color: var(--text); box-shadow: 0 0 0 1px color-mix(in srgb, var(--chip) 45%, transparent); }
  .accent-chip:focus-visible { outline: 2px solid var(--chip); outline-offset: 2px; }
  .accent-dot { width: 22px; height: 22px; border-radius: 50%; background: var(--chip); box-shadow: inset 0 0 0 1px rgba(255,255,255,.25), 0 2px 7px color-mix(in srgb, var(--chip) 45%, transparent); transition: box-shadow .14s ease, transform .12s ease; }
  .accent-chip.active .accent-dot { box-shadow: inset 0 0 0 2px rgba(255,255,255,.6), 0 0 12px color-mix(in srgb, var(--chip) 75%, transparent); transform: scale(1.06); }
  .iface-slider { display: flex; flex-direction: column; gap: 5px; font-size: 12px; }
  .iface-slider span { display: flex; justify-content: space-between; color: var(--text); }
  .iface-slider b { color: var(--muted); font-variant-numeric: tabular-nums; font-weight: 600; }
  .iface-slider input { accent-color: var(--accent); }
  .mod-list { display: flex; flex-direction: column; gap: 5px; max-height: 40vh; overflow-y: auto; margin: 0; padding: 2px; list-style: none; }
  .mod-row { display: flex; align-items: center; gap: 9px; padding: 7px 9px; border: 1px solid var(--border); border-radius: 8px; background: var(--surface-2); transition: border-color .14s ease, opacity .14s ease; }
  .mod-row:hover, .mod-row:focus-visible { border-color: color-mix(in srgb, var(--accent) 55%, var(--border)); outline: none; }
  .mod-row.hidden { opacity: .5; }
  .mod-grip { color: var(--muted); font-size: 10px; letter-spacing: -2px; cursor: grab; }
  .mod-icon { display: grid; place-items: center; width: 24px; height: 24px; flex-shrink: 0; border-radius: 7px; background: color-mix(in srgb, currentColor 14%, transparent); }
  .mod-text { display: flex; flex-direction: column; gap: 1px; min-width: 0; flex: 1; }
  .mod-label { font-size: 12px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .mod-desc { font-size: 10px; color: var(--muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .mod-color { position: relative; display: grid; place-items: center; flex-shrink: 0; }
  .mod-color input { width: 24px; height: 24px; padding: 0; border: 1px solid var(--border-strong); border-radius: 7px; background: none; cursor: pointer; transition: box-shadow .14s ease, border-color .14s ease, transform .12s ease; }
  .mod-color input:hover, .mod-color input:focus-visible { border-color: var(--accent); box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 20%, transparent); outline: none; transform: scale(1.06); }
  .mod-color input::-webkit-color-swatch-wrapper { padding: 2px; }
  .mod-color input::-webkit-color-swatch { border: none; border-radius: 4px; }
  .mod-clear { position: absolute; top: -6px; right: -6px; width: 14px; height: 14px; padding: 0; border: none; border-radius: 50%; background: var(--surface-1); color: var(--muted); font-size: 10px; line-height: 1; box-shadow: var(--shadow-1); }
  .mod-clear:hover { color: var(--danger); }
  .mod-eye { flex-shrink: 0; width: 24px; height: 24px; padding: 0; border: none; border-radius: 7px; background: transparent; color: var(--accent); font-size: 13px; }
  .mod-eye.off { color: var(--muted); }
  .mod-eye:hover { background: color-mix(in srgb, var(--accent) 14%, transparent); }
  .iface-error { margin: 0 0 8px; font-size: 11px; color: var(--danger); }
</style>
