<script lang="ts">
  import { onMount } from 'svelte'
  import {
    androidDevices,
    androidWifiConnect,
    androidWifiDisconnect,
    androidWifiEnable,
    androidWifiPair,
    type AndroidDevice,
  } from '../lib/bridge'

  let { onClose }: { onClose: () => void } = $props()

  let devices = $state<AndroidDevice[]>([])
  let busy = $state('')
  let note = $state<{ kind: 'ok' | 'err'; text: string } | null>(null)
  let addr = $state('')
  let pairHost = $state('')
  let pairPort = $state('')
  let pairCode = $state('')

  const usbDevices = $derived(devices.filter((d) => d.transport === 'usb' && d.state === 'device'))

  async function refresh() {
    busy = 'refresh'
    try {
      devices = await androidDevices()
    } catch (e) {
      note = { kind: 'err', text: (e as Error).message }
    } finally {
      busy = ''
    }
  }

  onMount(refresh)

  async function run(label: string, fn: () => Promise<unknown>, okText: string) {
    busy = label
    note = null
    try {
      await fn()
      note = { kind: 'ok', text: okText }
      await refresh()
    } catch (e) {
      note = { kind: 'err', text: (e as Error).message }
    } finally {
      busy = ''
    }
  }

  function connect() {
    const target = addr.trim()
    if (!target) {
      note = { kind: 'err', text: 'Escribe la dirección IP:PUERTO del teléfono.' }
      return
    }
    void run('connect', () => androidWifiConnect(target), `Conectado a ${target}`)
  }

  function pair() {
    const host = pairHost.trim()
    const port = Number(pairPort)
    const code = pairCode.trim()
    if (!host || !port || !code) {
      note = { kind: 'err', text: 'Completa IP, puerto de emparejamiento y código.' }
      return
    }
    void run(
      'pair',
      () => androidWifiPair(host, port, code),
      'Emparejado. Ahora conecta con la IP y el puerto de conexión que muestra el teléfono.',
    )
  }

  function enableWifi(d: AndroidDevice) {
    void run('enable', async () => {
      const res = await androidWifiEnable(d.serial)
      if (res.address) addr = res.address
      return res
    }, 'Modo Wi-Fi activado. Puedes desconectar el cable.')
  }

  function disconnect(d: AndroidDevice) {
    void run('disconnect', () => androidWifiDisconnect(d.serial), `Desconectado ${d.serial}`)
  }

  const stateLabel: Record<string, string> = {
    device: 'Listo',
    unauthorized: 'Sin autorizar',
    offline: 'Desconectado',
  }
  const transportLabel: Record<string, string> = { usb: 'USB', wifi: 'Wi-Fi', emulator: 'Emulador' }
</script>

<div class="modal-backdrop" onclick={onClose} role="presentation">
  <div class="modal wide adb" onclick={(e) => e.stopPropagation()} role="dialog" aria-label="Android por Wi-Fi">
    <div class="modal-head">
      <span>Android</span>
      <button onclick={onClose}>×</button>
    </div>

    <section class="adb-sec">
      <div class="adb-head">
        <h3 class="adb-title">Dispositivos</h3>
        <button class="adb-refresh" disabled={busy === 'refresh'} onclick={refresh}>
          {busy === 'refresh' ? 'Leyendo…' : 'Actualizar'}
        </button>
      </div>
      {#if !devices.length}
        <p class="adb-empty">
          No hay dispositivos. Conecta uno por USB o usa la depuración inalámbrica
          (Ajustes → Opciones de desarrollador → Depuración inalámbrica).
        </p>
      {:else}
        <ul class="dev-list">
          {#each devices as d (d.serial)}
            <li class="dev-row">
              <span class="dev-badge {d.transport}">{transportLabel[d.transport] ?? d.transport}</span>
              <span class="dev-text">
                <span class="dev-name">{d.model || d.serial}</span>
                <span class="dev-serial">{d.serial}</span>
              </span>
              <span class="dev-state" class:ok={d.state === 'device'} class:bad={d.state !== 'device'}>
                {stateLabel[d.state] ?? d.state}
              </span>
              {#if d.transport === 'usb' && d.state === 'device'}
                <button class="dev-act" disabled={!!busy} onclick={() => enableWifi(d)}>Pasar a Wi-Fi</button>
              {:else if d.transport === 'wifi'}
                <button class="dev-act danger" disabled={!!busy} onclick={() => disconnect(d)}>Desconectar</button>
              {/if}
            </li>
          {/each}
        </ul>
      {/if}
      {#if usbDevices.length}
        <p class="adb-hint">«Pasar a Wi-Fi» ejecuta <code>adb tcpip 5555</code> y rellena la dirección del teléfono.</p>
      {/if}
    </section>

    <div class="adb-cols">
      <section class="adb-sec">
        <h3 class="adb-title">Conectar</h3>
        <p class="adb-hint">IP y puerto de conexión que muestra el teléfono (suele ser 5555).</p>
        <div class="adb-form">
          <input class="adb-input" placeholder="192.168.1.42:5555" bind:value={addr}
                 onkeydown={(e) => e.key === 'Enter' && connect()} />
          <button class="btn-primary" disabled={!!busy} onclick={connect}>Conectar</button>
        </div>
      </section>

      <section class="adb-sec">
        <h3 class="adb-title">Emparejar (Android 11+)</h3>
        <p class="adb-hint">Datos del diálogo «Emparejar dispositivo con código».</p>
        <div class="adb-form pair">
          <input class="adb-input" placeholder="IP" bind:value={pairHost} />
          <input class="adb-input port" placeholder="Puerto" bind:value={pairPort} />
          <input class="adb-input code" placeholder="Código" bind:value={pairCode} />
          <button class="btn-primary" disabled={!!busy} onclick={pair}>Emparejar</button>
        </div>
      </section>
    </div>

    {#if note}
      <p class="adb-note" class:err={note.kind === 'err'} class:ok={note.kind === 'ok'}>{note.text}</p>
    {/if}

    <div class="modal-actions">
      <button onclick={onClose}>Cerrar</button>
    </div>
  </div>
</div>

<style>
  .adb { width: 680px; }
  .adb-sec { display: flex; flex-direction: column; gap: 7px; margin-bottom: 16px; }
  .adb-head { display: flex; align-items: center; justify-content: space-between; }
  .adb-title { margin: 0; color: var(--brand); font-size: 10px; font-weight: 700; letter-spacing: .1em; text-transform: uppercase; }
  .adb-refresh { padding: 4px 10px; border: 1px solid var(--border); border-radius: 8px; background: transparent; color: var(--muted); font-size: 10px; }
  .adb-refresh:hover:not(:disabled) { color: var(--text); border-color: var(--accent); }
  .adb-empty { margin: 0; padding: 14px; border: 1px dashed color-mix(in srgb, var(--border) 85%, transparent); border-radius: 10px; color: var(--muted); font-size: 11px; line-height: 1.5; }
  .adb-hint { margin: 0; font-size: 10px; color: var(--muted); line-height: 1.5; }
  .adb-hint code { font-family: 'Cascadia Mono', Consolas, monospace; color: var(--text); }
  .dev-list { display: flex; flex-direction: column; gap: 5px; margin: 0; padding: 0; list-style: none; max-height: 30vh; overflow-y: auto; }
  .dev-row { display: flex; align-items: center; gap: 9px; padding: 8px 10px; border: 1px solid color-mix(in srgb, var(--border) 85%, transparent); border-radius: 10px; background: var(--surface-2); }
  .dev-badge { flex-shrink: 0; padding: 2px 7px; border-radius: 6px; font-size: 9px; font-weight: 700; letter-spacing: .04em; text-transform: uppercase; }
  .dev-badge.usb { background: color-mix(in srgb, var(--info) 16%, transparent); color: var(--info); }
  .dev-badge.wifi { background: color-mix(in srgb, var(--success) 16%, transparent); color: var(--success); }
  .dev-badge.emulator { background: color-mix(in srgb, var(--warning) 16%, transparent); color: var(--warning); }
  .dev-text { display: flex; flex-direction: column; gap: 1px; min-width: 0; flex: 1; }
  .dev-name { font-size: 12px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .dev-serial { font-size: 10px; color: var(--muted); font-family: 'Cascadia Mono', Consolas, monospace; }
  .dev-state { flex-shrink: 0; font-size: 10px; color: var(--muted); }
  .dev-state.ok { color: var(--success); }
  .dev-state.bad { color: var(--warning); }
  .dev-act { flex-shrink: 0; padding: 4px 9px; border: 1px solid color-mix(in srgb, var(--accent) 45%, var(--border)); border-radius: 8px; background: color-mix(in srgb, var(--accent) 12%, transparent); color: var(--accent); font-size: 10px; }
  .dev-act:hover:not(:disabled) { background: color-mix(in srgb, var(--accent) 22%, transparent); }
  .dev-act.danger { border-color: color-mix(in srgb, var(--danger) 45%, var(--border)); background: transparent; color: var(--danger); }
  .dev-act:disabled { opacity: .5; cursor: default; }
  .adb-cols { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
  @media (max-width: 640px) { .adb-cols { grid-template-columns: 1fr; } }
  .adb-form { display: flex; gap: 6px; }
  .adb-form.pair { flex-wrap: wrap; }
  .adb-input { flex: 1; min-width: 0; padding: 7px 9px; border: 1px solid var(--border); border-radius: 8px; background: var(--surface-1); color: var(--text); font: inherit; font-size: 11px; }
  .adb-input:focus { outline: none; border-color: var(--accent); }
  .adb-input.port { flex: 0 0 72px; }
  .adb-input.code { flex: 0 0 82px; }
  .adb-form .btn-primary { flex-shrink: 0; padding: 7px 12px; }
  .adb-note { margin: 0 0 12px; padding: 9px 11px; border-radius: 9px; font-size: 11px; line-height: 1.45; white-space: pre-wrap; }
  .adb-note.ok { background: color-mix(in srgb, var(--success) 12%, var(--surface-2)); color: var(--text); border-left: 3px solid var(--success); }
  .adb-note.err { background: color-mix(in srgb, var(--danger) 12%, var(--surface-2)); color: var(--text); border-left: 3px solid var(--danger); }
</style>
