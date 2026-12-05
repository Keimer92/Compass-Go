<script lang="ts">
  import { tick } from 'svelte'
  import { svg } from '../lib/icons'
  import type { PaletteCommand } from '../lib/palette'

  let {
    open,
    commands,
    onClose,
  }: {
    open: boolean
    commands: PaletteCommand[]
    onClose: () => void
  } = $props()

  let query = $state('')
  let active = $state(0)
  let inputEl: HTMLInputElement | null = null
  let listEl: HTMLDivElement | null = null

  // Puntuación de subsecuencia: cada carácter encontrado suma y las rachas
  // seguidas puntúan más, así «gtr» prioriza «Git» sobre coincidencias sueltas.
  function score(text: string, q: string): number {
    if (!q) return 0
    const t = text.toLowerCase()
    const s = q.toLowerCase()
    let ti = 0
    let si = 0
    let total = 0
    let streak = 0
    while (ti < t.length && si < s.length) {
      if (t[ti] === s[si]) {
        streak += 1
        total += 1 + streak
        si += 1
      } else {
        streak = 0
      }
      ti += 1
    }
    return si === s.length ? total : 0
  }

  const filtered = $derived.by(() => {
    const q = query.trim()
    if (!q) return commands
    return commands
      .map((c) => ({
        c,
        s: Math.max(
          score(c.title, q) * 3,
          score(c.subtitle ?? '', q),
          score(c.group, q)
        ),
      }))
      .filter((x) => x.s > 0)
      .sort((a, b) => b.s - a.s)
      .map((x) => x.c)
  })

  // Al abrir: limpiar y enfocar. Al cambiar la lista, mantener el índice válido.
  $effect(() => {
    if (open) {
      query = ''
      active = 0
      tick().then(() => inputEl?.focus())
    }
  })

  $effect(() => {
    if (active > filtered.length - 1) {
      active = Math.max(0, filtered.length - 1)
    }
  })

  function scrollActiveIntoView() {
    const el = listEl?.querySelector<HTMLElement>(`[data-index="${active}"]`)
    el?.scrollIntoView({ block: 'nearest' })
  }

  function run(cmd: PaletteCommand | undefined) {
    if (!cmd) return
    onClose()
    // Se espera un tick para que el diálogo se cierre antes de lanzar la
    // acción (abrir un modal o una terminal no debe pelearse con el teclado).
    tick().then(() => cmd.run())
  }

  function onkeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') {
      e.preventDefault()
      onClose()
    } else if (e.key === 'ArrowDown') {
      e.preventDefault()
      if (filtered.length) {
        active = (active + 1) % filtered.length
        scrollActiveIntoView()
      }
    } else if (e.key === 'ArrowUp') {
      e.preventDefault()
      if (filtered.length) {
        active = (active - 1 + filtered.length) % filtered.length
        scrollActiveIntoView()
      }
    } else if (e.key === 'Enter') {
      e.preventDefault()
      run(filtered[active])
    }
  }
</script>

{#if open}
  <div class="palette-backdrop" onclick={onClose} role="presentation">
    <div
      class="palette"
      role="dialog"
      aria-label="Paleta de comandos"
      onclick={(e) => e.stopPropagation()}
    >
      <div class="palette-head">
        <span class="palette-icon" aria-hidden="true">{@html svg('compass', 18)}</span>
        <input
          bind:this={inputEl}
          bind:value={query}
          class="palette-input"
          type="text"
          placeholder="Buscar proyecto, card, pestaña o acción…"
          aria-label="Buscar comando"
          autocomplete="off"
          spellcheck="false"
          onkeydown={onkeydown}
        />
        <kbd class="palette-kbd">Esc</kbd>
      </div>

      <div class="palette-list" bind:this={listEl} role="listbox" aria-label="Resultados">
        {#each filtered as cmd, i (cmd.id)}
          {#if i === 0 || filtered[i - 1].group !== cmd.group}
            <div class="palette-group">{cmd.group}</div>
          {/if}
          <button
            type="button"
            class="palette-item"
            class:active={i === active}
            role="option"
            aria-selected={i === active}
            data-index={i}
            onmouseenter={() => (active = i)}
            onclick={() => run(cmd)}
          >
            <span class="palette-item-icon" aria-hidden="true">
              {#if cmd.icon}{@html svg(cmd.icon, 16)}{:else}·{/if}
            </span>
            <span class="palette-item-text">
              <span class="palette-item-title">{cmd.title}</span>
              {#if cmd.subtitle}<span class="palette-item-sub">{cmd.subtitle}</span>{/if}
            </span>
            {#if cmd.hint}<span class="palette-item-hint">{cmd.hint}</span>{/if}
          </button>
        {/each}

        {#if !filtered.length}
          <p class="palette-empty">Sin resultados para «{query}».</p>
        {/if}
      </div>

      <div class="palette-foot">
        <span><kbd>↑</kbd><kbd>↓</kbd> navegar</span>
        <span><kbd>Enter</kbd> abrir</span>
        <span class="palette-foot-key"><kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>P</kbd></span>
      </div>
    </div>
  </div>
{/if}

<style>
  .palette-backdrop {
    position: fixed;
    inset: 0;
    z-index: 90;
    display: flex;
    justify-content: center;
    align-items: flex-start;
    padding: 12vh 20px 20px;
    background: color-mix(in srgb, var(--bg) 42%, transparent);
    backdrop-filter: blur(6px) saturate(120%);
  }
  .palette {
    width: 620px;
    max-width: 94vw;
    max-height: 68vh;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    background: color-mix(in srgb, var(--panel) 88%, transparent);
    backdrop-filter: blur(22px) saturate(150%);
    border: 1px solid color-mix(in srgb, var(--text) 13%, var(--border));
    border-radius: 14px;
    box-shadow: var(--shadow-3), inset 0 1px 0 color-mix(in srgb, var(--text) 9%, transparent);
    animation: paletteIn .14s ease-out;
  }
  @keyframes paletteIn {
    from { opacity: 0; transform: translateY(-8px) scale(.985); }
    to { opacity: 1; transform: none; }
  }
  .palette-head {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 12px 14px;
    border-bottom: 1px solid color-mix(in srgb, var(--border) 80%, transparent);
  }
  .palette-icon { display: grid; place-items: center; color: var(--accent); flex-shrink: 0; }
  .palette-input {
    flex: 1;
    min-width: 0;
    border: none;
    background: transparent;
    color: var(--text);
    font: inherit;
    font-size: 15px;
    outline: none;
  }
  .palette-input::placeholder { color: var(--muted); }
  .palette-kbd, .palette-foot kbd {
    padding: 1px 5px;
    border: 1px solid var(--border);
    border-radius: 5px;
    background: color-mix(in srgb, var(--surface-3) 70%, transparent);
    color: var(--muted);
    font-size: 10px;
    font-family: inherit;
  }
  .palette-list { flex: 1; min-height: 0; overflow-y: auto; padding: 6px; }
  .palette-group {
    padding: 8px 10px 4px;
    color: var(--muted);
    font-size: 10px;
    font-weight: 700;
    letter-spacing: .08em;
    text-transform: uppercase;
  }
  .palette-item {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    padding: 8px 10px;
    border: 1px solid transparent;
    border-radius: 9px;
    background: transparent;
    color: var(--text);
    text-align: left;
    cursor: pointer;
    transition: background .1s ease, border-color .1s ease;
  }
  .palette-item.active {
    background: color-mix(in srgb, var(--accent-solid) 14%, var(--surface-2));
    border-color: color-mix(in srgb, var(--accent-solid) 38%, var(--border));
  }
  .palette-item-icon {
    display: grid;
    place-items: center;
    width: 26px;
    height: 26px;
    flex-shrink: 0;
    border-radius: 7px;
    background: color-mix(in srgb, currentColor 10%, transparent);
    color: var(--accent);
  }
  .palette-item-text { display: flex; flex-direction: column; gap: 1px; min-width: 0; flex: 1; }
  .palette-item-title { font-size: 13px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .palette-item-sub { font-size: 11px; color: var(--muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .palette-item-hint {
    flex-shrink: 0;
    font-size: 10px;
    color: var(--muted);
    text-transform: uppercase;
    letter-spacing: .05em;
  }
  .palette-empty { margin: 22px 10px; color: var(--muted); font-size: 12px; text-align: center; }
  .palette-foot {
    display: flex;
    align-items: center;
    gap: 14px;
    padding: 8px 14px;
    border-top: 1px solid color-mix(in srgb, var(--border) 80%, transparent);
    color: var(--muted);
    font-size: 10px;
  }
  .palette-foot-key { margin-left: auto; }
</style>
