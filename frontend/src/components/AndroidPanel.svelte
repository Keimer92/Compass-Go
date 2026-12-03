<script lang="ts">
  import { onMount } from 'svelte'
  import {
    androidAdbRestart,
    androidDevices,
    androidWifiConnect,
    androidWifiDisconnect,
    androidWifiDiscover,
    androidWifiEnable,
    androidWifiPair,
    type AndroidDevice,
    type AndroidMdnsService,
  } from '../lib/bridge'

  let { onClose }: { onClose: () => void } = $props()

  let devices = $state<AndroidDevice[]>([])
  let busy = $state('')
  let refreshing = $state(false)
  let autofilling = $state(false)
  let note = $state<{ kind: 'ok' | 'err'; text: string } | null>(null)
  let forgetDevice = $state<AndroidDevice | null>(null)

  // Un bridge que no responde no debe dejar los botones bloqueados para siempre.
  const bounded = <T>(p: Promise<T>, ms = 30000): Promise<T> =>
    Promise.race([
      p,
      new Promise<T>((_, reject) => setTimeout(() => reject(new Error('La operación tardó demasiado. Revisa adb y vuelve a intentarlo.')), ms)),
    ])
  let addr = $state('')
  let pairHost = $state('')
  let pairPort = $state('')
  let pairCode = $state('')

  const usbDevices = $derived(devices.filter((d) => d.transport === 'usb' && d.state === 'device'))
  const visibleDevices = $derived.by(() => {
    const ipWifiModels = new Set(
      devices
        .filter((d) => d.transport === 'wifi' && d.serial.includes(':') && d.model && d.product)
        .map((d) => `${d.product}\0${d.model}`),
    )
    return devices.filter((d) => {
      if (d.transport !== 'wifi' || !d.serial.includes('_adb-tls-connect._tcp') || !d.model || !d.product) {
        return true
      }
      return !ipWifiModels.has(`${d.product}\0${d.model}`)
    })
  })

  async function refresh() {
    refreshing = true
    try {
      devices = await bounded(androidDevices(), 15000)
    } catch (e) {
      note = { kind: 'err', text: (e as Error).message }
    } finally {
      refreshing = false
    }
  }

  // Al abrir el panel, si el teléfono ya está emparejado se reconecta solo con
  // el puerto de conexión que anuncia mDNS.
  async function reconnectWifi() {
    try {
      const list = await bounded(androidDevices(), 15000)
      if (list.some((d) => d.transport === 'wifi' && d.state === 'device')) return
      const found = await bounded(androidWifiDiscover(), 15000)
      applyDiscovery(found)
      const target = found.find((s) => s.type === 'connect')?.address
      if (!target) return
      await bounded(androidWifiConnect(target), 20000)
      await refresh()
    } catch {
      // Silencioso: el usuario puede pulsar Conectar a mano.
    }
  }

  onMount(() => {
    void refresh()
    void reconnectWifi()
  })

  async function run(label: string, fn: () => Promise<unknown>, okText: string, startText = 'Trabajando…') {
    busy = label
    // Feedback inmediato: el resultado (o el error de adb) se ve arriba, sin
    // tener que desplazar el modal.
    note = { kind: 'ok', text: startText }
    try {
      await bounded(fn())
      note = { kind: 'ok', text: okText }
      await refresh()
    } catch (e) {
      note = { kind: 'err', text: (e as Error).message }
    } finally {
      busy = ''
    }
  }

  async function restartAdb() {
    await run('restart', () => androidAdbRestart(),
      'Servidor adb reiniciado. Buscando puertos nuevos…', 'Reiniciando servidor adb…')
    if (note?.kind === 'ok') await discover()
  }

  function connect() {
    const target = addr.trim()
    if (!target) {
      note = { kind: 'err', text: 'Escribe la dirección IP:PUERTO del teléfono.' }
      return
    }
    void run('connect', () => androidWifiConnect(target), `Conectado a ${target}`, `Conectando con ${target}…`)
  }

  function splitAddress(address: string) {
    const i = address.lastIndexOf(':')
    return { host: address.slice(0, i), port: address.slice(i + 1) }
  }

  // Un único sitio rellena los tres campos: Buscar, escribir el código y
  // Emparejar comparten este resultado para que siempre haya que teclear solo
  // el código de 6 dígitos.
  function applyDiscovery(found: AndroidMdnsService[]) {
    const pairing = found.find((s) => s.type === 'pairing')
    const conn = found.find((s) => s.type === 'connect')
    if (pairing) {
      const { host, port } = splitAddress(pairing.address)
      pairHost = host
      pairPort = port
    } else if (conn) {
      // No conservar un puerto de emparejamiento anterior si ya no se anuncia.
      pairHost = splitAddress(conn.address).host
      pairPort = ''
    }
    if (conn) addr = conn.address
    return { pairing, conn }
  }

  async function autofillPairing(quiet = false) {
    if (autofilling) return
    autofilling = true
    note = { kind: 'ok', text: quiet ? 'Rellenando IP y puerto del teléfono…' : 'Buscando el puerto de emparejamiento…' }
    try {
      const found = await bounded(androidWifiDiscover(), 15000)
      const { pairing } = applyDiscovery(found)
      note = pairing
        ? { kind: 'ok', text: `Puerto de emparejamiento ${pairing.address} rellenado. Falta solo el código.` }
        : { kind: 'err', text: 'No se detectó el puerto de emparejamiento. Abre «Emparejar dispositivo con código» y usa la IP y el puerto de ese diálogo, no los de la pantalla principal.' }
    } catch (e) {
      note = { kind: 'err', text: (e as Error).message }
    } finally {
      autofilling = false
    }
  }

  function searchPairing() {
    void autofillPairing()
  }

  async function discover() {
    busy = 'discover'
    note = { kind: 'ok', text: 'Buscando teléfonos en la red…' }
    try {
      const found = await bounded(androidWifiDiscover(), 15000)
      const { pairing, conn } = applyDiscovery(found)
      note = found.length
        ? {
            kind: 'ok',
            text: pairing && !conn
              ? 'Emparejamiento en ' + pairing.address + '. IP y puerto ya rellenados: escribe solo el código de 6 dígitos y pulsa Emparejar.'
              : pairing
                ? `Emparejamiento en ${pairing.address}. IP y puerto rellenados: escribe el código y pulsa Emparejar; si ya lo está, conecta con ${conn?.address}.`
              : `Solo se detectó el puerto de conexión ${conn?.address}. Para emparejar, abre «Emparejar dispositivo con código» y usa el puerto distinto que muestra ese diálogo; no uses el puerto de la pantalla principal.`,
          }
        : {
            kind: 'err',
            text: 'No se encontró ningún teléfono. Activa la depuración inalámbrica y comprueba que estáis en la misma red Wi-Fi.',
          }
    } catch (e) {
      note = { kind: 'err', text: (e as Error).message }
    } finally {
      busy = ''
    }
  }

  async function pair() {
    let host = pairHost.trim()
    let port = Number(pairPort)
    const code = pairCode.trim()
    // Si el usuario solo escribió el código, se buscan IP y puerto ahora.
    if ((!host || !port) && !autofilling) {
      await autofillPairing(true)
      host = pairHost.trim()
      port = Number(pairPort)
    }
    if (!host || !port || !code) {
      note = {
        kind: 'err',
        text: 'Abre «Emparejar dispositivo con código» en el teléfono, pulsa Buscar en la red y escribe el código.',
      }
      return
    }
    busy = 'pair'
    note = { kind: 'ok', text: 'Emparejando…' }
    try {
      // El chequeo mDNS previo suma hasta 10 s: el límite debe cubrirlo.
      await bounded(androidWifiPair(host, port, code), 45000)
      note = { kind: 'ok', text: 'Emparejado. Acepta el aviso en el teléfono si aparece; buscando el puerto de conexión…' }
      // Tras emparejar, el teléfono anuncia el puerto de conexión por mDNS:
      // se usa para conectar sin que el usuario lo copie a mano.
      await new Promise((r) => setTimeout(r, 800))
      let target = ''
      try {
        const found = await bounded(androidWifiDiscover(), 15000)
        target = found.find((s) => s.type === 'connect')?.address ?? ''
      } catch {
        /* sin mDNS se pide la dirección a mano */
      }
      if (target) {
        addr = target
        await bounded(androidWifiConnect(target), 20000)
        note = { kind: 'ok', text: `Emparejado y conectado a ${target}` }
      } else {
        note = {
          kind: 'ok',
          text: 'Emparejado. Escribe la IP:PUERTO de conexión que muestra el teléfono y pulsa Conectar.',
        }
      }
      await refresh()
    } catch (e) {
      note = { kind: 'err', text: (e as Error).message }
    } finally {
      busy = ''
    }
  }

  async function enableWifi(d: AndroidDevice) {
    busy = 'enable'
    note = { kind: 'ok', text: 'Activando modo Wi-Fi…' }
    try {
      const res = await bounded(androidWifiEnable(d.serial), 15000)
      if (res.address) {
        addr = res.address
        await bounded(androidWifiConnect(res.address), 20000)
        note = { kind: 'ok', text: `Modo Wi-Fi activo y conectado a ${res.address}. Puedes quitar el cable.` }
      } else {
        note = { kind: 'ok', text: res.message || 'Modo Wi-Fi activado. Conecta con la IP del teléfono.' }
      }
      await refresh()
    } catch (e) {
      note = { kind: 'err', text: (e as Error).message }
    } finally {
      busy = ''
    }
  }

  async function disconnect(d: AndroidDevice, explainForget = false) {
    await run(
      'disconnect',
      () => androidWifiDisconnect(d.serial),
      `Conexión eliminada: ${d.model || d.serial}`,
    )
    if (explainForget && note?.kind === 'ok') forgetDevice = d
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

    {#if note}
      <p class="adb-note" class:err={note.kind === 'err'} class:ok={note.kind === 'ok'} role="status" aria-live="polite">{note.text}</p>
    {/if}

    <section class="adb-sec">
      <div class="adb-head">
        <h3 class="adb-title">Dispositivos</h3>
        <div class="adb-tools">
          <button class="adb-refresh" disabled={busy === 'discover'} onclick={discover} title="Buscar por mDNS en la red Wi-Fi">
            {busy === 'discover' ? 'Buscando…' : 'Buscar en la red'}
          </button>
          <button class="adb-refresh" disabled={refreshing} onclick={refresh}>
            {refreshing ? 'Leyendo…' : 'Actualizar'}
          </button>
          <button class="adb-refresh" disabled={busy === 'restart'} onclick={restartAdb}
                  title="Reinicia adb cuando el emparejamiento falla con protocol fault">
            {busy === 'restart' ? 'Reiniciando…' : 'Reiniciar adb'}
          </button>
        </div>
      </div>
      {#if !visibleDevices.length}
        <p class="adb-empty">
          No hay dispositivos. Conecta uno por USB o usa la depuración inalámbrica
          (Ajustes → Opciones de desarrollador → Depuración inalámbrica).
        </p>
      {:else}
        <ul class="dev-list">
          {#each visibleDevices as d (d.serial)}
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
                <button class="dev-act" disabled={busy === 'enable'} onclick={() => enableWifi(d)}>
                  {busy === 'enable' ? 'Activando…' : 'Pasar a Wi-Fi'}
                </button>
              {:else if d.transport === 'wifi'}
                <button class="dev-act danger" disabled={busy === 'disconnect'} onclick={() => disconnect(d, true)}>
                  {busy === 'disconnect' ? 'Eliminando…' : 'Eliminar'}
                </button>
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
          <button class="btn-primary" disabled={busy === 'connect'} onclick={connect}>
            {busy === 'connect' ? 'Conectando…' : 'Conectar'}
          </button>
        </div>
      </section>

      <section class="adb-sec">
        <div class="adb-pair-head">
          <div>
            <h3 class="adb-title">Emparejar (Android 11+)</h3>
            <p class="adb-hint">Busca los datos del diálogo del teléfono; luego solo escribe el código.</p>
          </div>
          <button class="adb-refresh" disabled={autofilling} onclick={searchPairing}>
            {autofilling ? 'Buscando…' : 'Buscar IP y puerto'}
          </button>
        </div>
        <div class="adb-form pair">
          <input class="adb-input" aria-label="IP de emparejamiento" placeholder="IP" bind:value={pairHost} />
          <input class="adb-input port" aria-label="Puerto de emparejamiento" placeholder="Puerto" bind:value={pairPort} />
          <input class="adb-input code" placeholder="Código" bind:value={pairCode}
                 oninput={() => {
                   if (pairCode.trim().length >= 6 && (!pairHost || !pairPort)) void autofillPairing(true)
                 }} />
          <button class="btn-primary" disabled={busy === 'pair' || autofilling} onclick={pair}>
            {busy === 'pair' ? 'Emparejando…' : 'Emparejar'}
          </button>
        </div>
      </section>
    </div>

    <details class="adb-help">
      <summary>Cómo conectar por Wi-Fi</summary>
      <div class="help-body">
        <h4>Android 11 o superior (depuración inalámbrica)</h4>
        <ol>
          <li>Activa <b>Opciones de desarrollador → Depuración inalámbrica</b> en el teléfono.</li>
          <li>Teléfono y PC deben estar en la <b>misma red Wi-Fi</b> (sin VPN ni red de invitados).</li>
          <li>En el teléfono abre <b>Emparejar dispositivo con código</b> y déjalo abierto.</li>
          <li>Pulsa <b>Buscar en la red</b>: Compass rellena IP y puerto. Si abriste el diálogo después, escribe el código y los campos se rellenan solos.</li>
          <li>Pulsa <b>Emparejar</b>. Compass conecta solo; si no, copia la IP:PUERTO de conexión y pulsa <b>Conectar</b>.</li>
        </ol>
        <h4>Android 10 o inferior (o método clásico)</h4>
        <ol>
          <li>Conecta el teléfono por <b>USB</b> y acepta la huella RSA.</li>
          <li>Pulsa <b>Pasar a Wi-Fi</b> en su fila: ejecuta <code>adb tcpip 5555</code> y conecta.</li>
          <li>Ya puedes quitar el cable.</li>
        </ol>
        <p class="help-tip">
          Una vez conectado, todas las tareas de Android (Dev, APK, Captura) usan el
          teléfono por Wi-Fi igual que por USB. Si desconecta, pulsa <b>Conectar</b> de nuevo.
          El emparejamiento por QR de Android Studio no está disponible porque adb CLI no
          puede hospedar el servicio de emparejamiento; usa el código de 6 dígitos.
        </p>
        <p class="help-tip">
          Si aparece <code>protocol fault (couldn't read status message)</code>, el puerto
          caducó o usaste el de conexión: abre de nuevo «Emparejar dispositivo con código»,
          pulsa <b>Buscar en la red</b> y usa el código nuevo. Si persiste, desactiva VPN y
          MAC aleatoria en el teléfono, activa también Depuración USB y pulsa
          <b>Reiniciar adb</b>.
        </p>
      </div>
    </details>

    <div class="modal-actions">
      <button onclick={onClose}>Cerrar</button>
    </div>
  </div>
</div>

{#if forgetDevice}
  <div class="modal-backdrop" onclick={() => (forgetDevice = null)} role="presentation">
    <div class="modal forget-modal" onclick={(e) => e.stopPropagation()} role="dialog" aria-label="Olvidar dispositivo Android">
      <div class="modal-head">
        <span>Conexión eliminada</span>
        <button onclick={() => (forgetDevice = null)}>×</button>
      </div>
      <p>
        Se desconectó <b>{forgetDevice.model || forgetDevice.serial}</b> de Compass.
        El emparejamiento sigue guardado en el teléfono.
      </p>
      <p>Para olvidarlo también, en Android abre:</p>
      <ol>
        <li><b>Opciones de desarrollador → Depuración inalámbrica</b>.</li>
        <li>En <b>Dispositivos emparejados</b>, selecciona este PC y pulsa <b>Olvidar</b>.</li>
      </ol>
      <div class="modal-actions">
        <button onclick={() => (forgetDevice = null)}>Entendido</button>
      </div>
    </div>
  </div>
{/if}

<style>
  .adb { width: 680px; }
  .forget-modal { width: min(440px, calc(100vw - 32px)); }
  .forget-modal p, .forget-modal ol { margin: 12px 0; color: var(--text); font-size: 12px; line-height: 1.55; }
  .forget-modal ol { padding-left: 22px; }
  .forget-modal li { margin: 4px 0; }
  .adb-sec { display: flex; flex-direction: column; gap: 7px; margin-bottom: 16px; }
  .adb-head { display: flex; align-items: center; justify-content: space-between; }
  .adb-tools { display: flex; gap: 6px; }
  .adb-help { margin: 0 0 14px; border: 1px solid var(--border); border-radius: 9px; background: var(--surface-2); }
  .adb-help summary { padding: 9px 12px; color: var(--text); font-size: 11px; font-weight: 700; cursor: pointer; user-select: none; }
  .adb-help summary:hover { color: var(--accent); }
  .help-body { padding: 0 14px 12px; font-size: 11px; line-height: 1.55; color: var(--text); }
  .help-body h4 { margin: 10px 0 4px; color: var(--muted); font-size: 10px; font-weight: 700; letter-spacing: .08em; text-transform: uppercase; }
  .help-body ol { margin: 0; padding-left: 18px; }
  .help-body li { margin: 2px 0; }
  .help-body code { font-family: 'Cascadia Mono', Consolas, monospace; font-size: 10px; color: var(--accent); }
  .help-tip { margin: 10px 0 0; padding-top: 9px; border-top: 1px solid color-mix(in srgb, var(--border) 70%, transparent); color: var(--muted); font-size: 10px; }
  .adb-title { margin: 0; color: var(--muted); font-size: 10px; font-weight: 700; letter-spacing: .1em; text-transform: uppercase; }
  .adb-refresh { padding: 4px 10px; border: 1px solid var(--border); border-radius: 7px; background: transparent; color: var(--muted); font-size: 10px; }
  .adb-refresh:hover:not(:disabled) { color: var(--text); border-color: var(--accent); }
  .adb-empty { margin: 0; padding: 14px; border: 1px dashed var(--border-strong); border-radius: 9px; color: var(--muted); font-size: 11px; line-height: 1.5; }
  .adb-hint { margin: 0; font-size: 10px; color: var(--muted); line-height: 1.5; }
  .adb-hint code { font-family: 'Cascadia Mono', Consolas, monospace; color: var(--text); }
  .dev-list { display: flex; flex-direction: column; gap: 5px; margin: 0; padding: 0; list-style: none; max-height: 30vh; overflow-y: auto; }
  .dev-row { display: flex; align-items: center; gap: 9px; padding: 8px 10px; border: 1px solid var(--border); border-radius: 8px; background: var(--surface-2); }
  .dev-badge { flex-shrink: 0; padding: 2px 7px; border-radius: 4px; font-size: 9px; font-weight: 700; letter-spacing: .04em; text-transform: uppercase; border: 1px solid transparent; }
  .dev-badge.usb { background: color-mix(in srgb, var(--info) 12%, transparent); border-color: color-mix(in srgb, var(--info) 30%, transparent); color: var(--info); }
  .dev-badge.wifi { background: color-mix(in srgb, var(--success) 12%, transparent); border-color: color-mix(in srgb, var(--success) 30%, transparent); color: var(--success); }
  .dev-badge.emulator { background: color-mix(in srgb, var(--warning) 12%, transparent); border-color: color-mix(in srgb, var(--warning) 30%, transparent); color: var(--warning); }
  .dev-text { display: flex; flex-direction: column; gap: 1px; min-width: 0; flex: 1; }
  .dev-name { font-size: 12px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .dev-serial { font-size: 10px; color: var(--muted); font-family: 'Cascadia Mono', Consolas, monospace; }
  .dev-state { flex-shrink: 0; font-size: 10px; color: var(--muted); }
  .dev-state.ok { color: var(--success); }
  .dev-state.bad { color: var(--warning); }
  .dev-act { flex-shrink: 0; padding: 4px 9px; border: 1px solid color-mix(in srgb, var(--accent) 45%, var(--border)); border-radius: 7px; background: color-mix(in srgb, var(--accent) 10%, transparent); color: var(--accent); font-size: 10px; }
  .dev-act:hover:not(:disabled) { background: color-mix(in srgb, var(--accent) 18%, transparent); }
  .dev-act.danger { border-color: color-mix(in srgb, var(--danger) 45%, var(--border)); background: transparent; color: var(--danger); }
  .dev-act:disabled { opacity: .5; cursor: default; }
  .adb-cols { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
  @media (max-width: 640px) { .adb-cols { grid-template-columns: 1fr; } }
  .adb-pair-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
  .adb-form { display: flex; gap: 6px; }
  .adb-form.pair { flex-wrap: wrap; }
  .adb-input { flex: 1; min-width: 0; padding: 7px 9px; border: 1px solid var(--border-strong); border-radius: 8px; background: var(--surface-3); color: var(--text); font: inherit; font-size: 11px; }
  .adb-input:focus { outline: 2px solid var(--focus-ring); border-color: var(--accent); }
  .adb-input.port { flex: 0 0 72px; }
  .adb-input.code { flex: 0 0 82px; }
  .adb-form .btn-primary { flex-shrink: 0; padding: 7px 12px; }
  .adb-refresh:disabled, .adb-form .btn-primary:disabled { opacity: .45; cursor: not-allowed; }
  .adb-note { margin: 0 0 12px; padding: 9px 11px; border-radius: 8px; font-size: 11px; line-height: 1.45; white-space: pre-wrap; }
  .adb-note.ok { background: color-mix(in srgb, var(--success) 12%, var(--surface-2)); color: var(--text); border-left: 3px solid var(--success); }
  .adb-note.err { background: color-mix(in srgb, var(--danger) 12%, var(--surface-2)); color: var(--text); border-left: 3px solid var(--danger); }
</style>
