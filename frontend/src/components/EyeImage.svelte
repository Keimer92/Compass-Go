<script lang="ts">
  // Imagen del ojo de cada panel. Por defecto se usa la version embebida; el
  // clic abre el selector nativo y la eleccion se guarda solo para ese panel.
  import { onMount } from 'svelte'
  import {
    eyeImage,
    pickEyeImage,
    resetEyeImage,
    type EyeImageInfo,
  } from '../lib/bridge'

  type Mood = 'idle' | 'working' | 'success' | 'error'

  let {
    panel = 'right' as 'left' | 'right',
    mood = 'idle' as Mood,
  }: { panel?: 'left' | 'right'; mood?: Mood } = $props()

  let info = $state<EyeImageInfo | null>(null)
  let busy = $state(false)
  let error = $state('')
  // Tamano real de la imagen cargada, para avisar si se amplia demasiado.
  let natural = $state({ w: 0, h: 0 })
  // Color dominante de la imagen: rellena las bandas que deja el encuadre.
  let dominant = $state('')
  // Tamano real del marco: el ojo ocupa todo el ancho del panel, asi que el
  // aviso de resolucion se calcula con estas medidas y no con una constante.
  let frameEl: HTMLDivElement
  let frameSize = $state({ w: 138, h: 88 })

  let label = $derived(panel === 'left' ? 'Rinnegan' : 'Sharingan')
  let src = $derived(info?.src ?? '')
  let fileName = $derived(
    (info?.path ?? '').split(/[\\/]/).pop() ?? ''
  )
  // A 2x hacen falta el doble de pixeles que el marco real. Los SVG son
  // vectoriales y no se degradan, asi que quedan fuera del aviso.
  let quality = $derived.by(() => {
    if (!natural.w || !natural.h || src.startsWith('data:image/svg')) return ''
    const scale = Math.min(frameSize.w / natural.w, frameSize.h / natural.h)
    if (scale > 0.5) return 'Resolución baja'
    return ''
  })
  let qualityTitle = $derived(
    quality
      ? `${natural.w}×${natural.h} px · recomendado ${Math.ceil(frameSize.w * 2)}×${Math.ceil(frameSize.h * 2)}`
      : ''
  )
  let detail = $derived(
    error
      ? error
      : quality
        ? quality
        : info?.default || !fileName
          ? 'Predeterminada'
          : fileName
  )

  // Reduce la imagen a 32x32 y agrupa los pixeles opacos en cubos de color.
  // El cubo con mas presencia da el color medio de esa zona dominante.
  function dominantColor(img: HTMLImageElement): string {
    try {
      const size = 32
      const canvas = document.createElement('canvas')
      canvas.width = size
      canvas.height = size
      const ctx = canvas.getContext('2d', { willReadFrequently: true })
      if (!ctx) return ''
      ctx.drawImage(img, 0, 0, size, size)
      const { data } = ctx.getImageData(0, 0, size, size)
      const buckets = new Map<number, { n: number; r: number; g: number; b: number }>()
      for (let i = 0; i < data.length; i += 4) {
        if (data[i + 3] < 40) continue
        const r = data[i]
        const g = data[i + 1]
        const b = data[i + 2]
        const key = ((r >> 4) << 8) | ((g >> 4) << 4) | (b >> 4)
        const bucket = buckets.get(key)
        if (bucket) {
          bucket.n++
          bucket.r += r
          bucket.g += g
          bucket.b += b
        } else {
          buckets.set(key, { n: 1, r, g, b })
        }
      }
      let best: { n: number; r: number; g: number; b: number } | null = null
      for (const bucket of buckets.values()) {
        if (!best || bucket.n > best.n) best = bucket
      }
      if (!best) return ''
      return `rgb(${Math.round(best.r / best.n)} ${Math.round(best.g / best.n)} ${Math.round(best.b / best.n)})`
    } catch {
      return ''
    }
  }

  function handleLoad(e: Event) {
    const img = e.currentTarget as HTMLImageElement
    natural = { w: img.naturalWidth, h: img.naturalHeight }
    dominant = ''
    // Los SVG son vectoriales y no dejan bandas que rellenar.
    if (!src.startsWith('data:image/svg')) dominant = dominantColor(img)
  }

  onMount(async () => {
    try {
      info = await eyeImage(panel)
    } catch (e) {
      error = e instanceof Error ? e.message : String(e)
    }
  })

  // El ancho del panel se puede ajustar desde Interfaz: el aviso de calidad
  // debe seguir al marco en vivo, no a un tamano fijo.
  onMount(() => {
    if (!frameEl) return
    const ro = new ResizeObserver((entries) => {
      const box = entries[0]?.contentRect
      if (box && box.width > 0 && box.height > 0) {
        frameSize = { w: box.width, h: box.height }
      }
    })
    ro.observe(frameEl)
    return () => ro.disconnect()
  })

  async function choose() {
    if (busy) return
    busy = true
    error = ''
    try {
      const next = await pickEyeImage(panel)
      if (next?.src) {
        natural = { w: 0, h: 0 }
        dominant = ''
        info = next
      }
      if (next?.error) error = next.error
    } catch (e) {
      error = e instanceof Error ? e.message : String(e)
    } finally {
      busy = false
    }
  }

  async function reset() {
    if (busy) return
    busy = true
    error = ''
    try {
      const next = await resetEyeImage(panel)
      if (next?.src) {
        natural = { w: 0, h: 0 }
        dominant = ''
        info = next
      }
      if (next?.error) error = next.error
    } catch (e) {
      error = e instanceof Error ? e.message : String(e)
    } finally {
      busy = false
    }
  }
</script>

<div
  class="eye-widget"
  class:left={panel === 'left'}
  class:working={mood === 'working'}
  class:success={mood === 'success'}
  class:error={mood === 'error'}
  title={error ||
    `${label} · ${fileName || 'Predeterminada'}${qualityTitle ? ` · ${qualityTitle}` : ''}`}
>
  <div
    class="eye-frame"
    class:has-fill={!!dominant}
    style={`--eye-fill: ${dominant || 'transparent'}`}
    bind:this={frameEl}
  >
    <span class="halo" aria-hidden="true"></span>
    <button
      class="eye-button"
      onclick={choose}
      disabled={busy}
      aria-label={`${label}. Clic para elegir otra imagen`}
      title="Clic para elegir otra imagen"
    >
      {#if src}
        <img {src} alt={label} draggable="false" onload={handleLoad} />
      {/if}
      <span class="eye-overlay">{busy ? 'Leyendo…' : 'Cambiar imagen'}</span>
    </button>
    {#if info && !info.default}
      <button
        class="eye-reset"
        onclick={reset}
        disabled={busy}
        title="Volver a la imagen predeterminada"
        aria-label="Volver a la imagen predeterminada"
      >↺</button>
    {/if}
  </div>

  <div class="eye-meta">
    <span class="eye-name">{label}</span>
    <span class="eye-detail" class:bad={!!error} class:warn={!!quality && !error}>{detail}</span>
  </div>
</div>

<style>
  .eye-widget {
    --eye-red: #e6384f;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 5px;
    padding: 12px 10px 11px;
    border-bottom: 1px solid var(--border);
    background: radial-gradient(ellipse at 50% 42%, color-mix(in srgb, var(--eye-red) 13%, transparent), transparent 70%);
  }
  .eye-widget.left { --eye-red: #a855f7; }

  .eye-frame {
    position: relative;
    width: 100%;
    min-height: 76px;
    border-radius: 10px;
    transition: background .2s ease, box-shadow .2s ease;
  }
  /* Las bandas del encuadre toman el color dominante de la propia imagen. */
  .eye-frame.has-fill {
    background: var(--eye-fill);
    box-shadow: inset 0 0 22px color-mix(in srgb, #05060a 34%, transparent);
  }

  .halo {
    position: absolute;
    inset: 4px -6px;
    border-radius: 50%;
    background: radial-gradient(ellipse at center, color-mix(in srgb, var(--eye-red) 34%, transparent), transparent 70%);
    filter: blur(10px);
    animation: haloPulse 3.4s ease-in-out infinite;
    pointer-events: none;
  }

  .eye-button {
    position: relative;
    display: block;
    width: 100%;
    height: auto;
    padding: 0;
    border: 0;
    background: none;
    cursor: pointer;
    border-radius: 10px;
  }
  .eye-button:focus-visible { outline: 2px solid var(--accent); outline-offset: 3px; }
  .eye-button:disabled { cursor: progress; }

  .eye-button img {
    display: block;
    width: 100%;
    height: auto;
    max-height: 340px;
    object-fit: contain;
    filter: drop-shadow(0 0 7px color-mix(in srgb, var(--eye-red) 44%, transparent));
    user-select: none;
  }

  .eye-overlay {
    position: absolute;
    inset: auto 0 0;
    display: flex;
    align-items: flex-end;
    justify-content: center;
    height: 34px;
    padding-bottom: 3px;
    border-radius: 0 0 10px 10px;
    background: linear-gradient(to top, rgba(8, 10, 16, .82), transparent);
    color: #fff;
    font-size: 10px;
    font-weight: 600;
    letter-spacing: .04em;
    opacity: 0;
    transition: opacity .16s ease;
    pointer-events: none;
  }
  .eye-button:hover .eye-overlay,
  .eye-button:focus-visible .eye-overlay { opacity: 1; }

  .eye-reset {
    position: absolute;
    top: 2px;
    right: -2px;
    display: grid;
    place-items: center;
    width: 22px;
    height: 22px;
    padding: 0;
    border: 1px solid var(--border);
    border-radius: 50%;
    background: color-mix(in srgb, var(--panel) 82%, transparent);
    color: var(--muted);
    font-size: 13px;
    line-height: 1;
    cursor: pointer;
    opacity: 0;
    transition: opacity .16s ease, color .16s ease, border-color .16s ease;
  }
  .eye-frame:hover .eye-reset,
  .eye-reset:focus-visible { opacity: 1; }
  .eye-reset:hover { color: var(--text); border-color: color-mix(in srgb, var(--accent-solid) 55%, var(--border)); }

  .eye-widget.working .halo { animation-duration: .9s; }
  .eye-widget.success .eye-button img { filter: drop-shadow(0 0 13px rgba(255, 190, 92, .9)); }
  .eye-widget.error .eye-frame { animation: eyeShake .5s ease-in-out 2; }
  .eye-widget.error .eye-button img { filter: drop-shadow(0 0 15px rgba(240, 32, 52, .95)); }

  .eye-meta { display: flex; align-items: baseline; justify-content: center; gap: 7px; width: 100%; line-height: 1.2; }
  .eye-name { color: #ff8b78; font-size: 11px; font-weight: 700; letter-spacing: .07em; text-transform: uppercase; flex-shrink: 0; }
  .left .eye-name { color: #d8a7ff; }
  .eye-detail {
    color: var(--muted);
    font-size: 10px;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .eye-detail.bad { color: var(--danger); }
  .eye-detail.warn { color: var(--warning); }

  @keyframes haloPulse { 0%, 100% { opacity: .55; transform: scale(.96); } 50% { opacity: 1; transform: scale(1.05); } }
  @keyframes eyeShake { 0%, 100% { transform: translateX(0); } 25% { transform: translateX(-4px); } 75% { transform: translateX(4px); } }

  @media (prefers-reduced-motion: reduce) {
    .halo, .eye-frame { animation: none !important; }
  }
</style>
