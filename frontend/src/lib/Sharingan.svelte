<script lang="ts">
  // Ojo eterno del panel derecho: SVG puro, sin assets externos. Clic cambia
  // el movimiento; mood reacciona a las tareas sin borrar el modo elegido.
  type Mood = 'idle' | 'working' | 'success' | 'error'
  type Mode = { key: string; label: string; detail: string }

  const modes: Mode[] = [
    { key: 'spin', label: 'Eterno', detail: 'Giro continuo' },
    { key: 'blink', label: 'Parpadeo', detail: 'Pestañeo rítmico' },
    { key: 'scan', label: 'Escudriñar', detail: 'Mirada lateral' },
    { key: 'flare', label: 'Amaterasu', detail: 'Destello negro' },
    { key: 'focus', label: 'Concentración', detail: 'Foco en la pupila' },
  ]

  // Un mismo widget dibuja el Sharingan del panel derecho y el Rinnegan del
  // izquierdo: comparten tamano, posicion, movimientos y reaccion a mood.
  let {
    mood = 'idle' as Mood,
    variant = 'sharingan' as 'sharingan' | 'rinnegan',
  }: { mood?: Mood; variant?: 'sharingan' | 'rinnegan' } = $props()
  let isRinnegan = $derived(variant === 'rinnegan')
  let eyePath = $derived(
    isRinnegan
      ? 'M4 38 Q60 -12 116 38 Q60 88 4 38Z'
      : 'M6 38 Q60 -4 114 38 Q60 80 6 38Z'
  )
  let index = $state(0)
  let mode = $derived(modes[index])
  const uid = 'sh' + Math.random().toString(36).slice(2, 9)

  function next() {
    index = (index + 1) % modes.length
  }
</script>

<div
  class="eye-widget"
  class:rinnegan={isRinnegan}
  class:mode-spin={mode.key === 'spin'}
  class:mode-blink={mode.key === 'blink'}
  class:mode-scan={mode.key === 'scan'}
  class:mode-flare={mode.key === 'flare'}
  class:mode-focus={mode.key === 'focus'}
  class:working={mood === 'working'}
  class:success={mood === 'success'}
  class:error={mood === 'error'}
>
  <button
    class="eye-button"
    onclick={next}
    aria-label={`${isRinnegan ? 'Rinnegan' : 'Sharingan'} ${mode.label}: ${mode.detail}. Clic para cambiar de movimiento`}
    title={`${isRinnegan ? 'Rinnegan' : 'Sharingan'} · ${mode.label} · ${mode.detail} — clic para cambiar`}
  >
    <span class="halo" aria-hidden="true"></span>
    <svg class="eye-svg" viewBox="0 0 120 76" aria-hidden="true">
      <defs>
        <radialGradient id={`sclera-${uid}`} cx="46%" cy="36%" r="72%">
          <stop offset="0" stop-color="#fff8f6" />
          <stop offset=".66" stop-color="#f2d9d8" />
          <stop offset="1" stop-color="#a95f6c" />
        </radialGradient>
        <radialGradient id={`iris-sha-${uid}`} cx="50%" cy="50%" r="52%">
          <stop offset="0" stop-color="#ff9a63" />
          <stop offset=".26" stop-color="#e33b48" />
          <stop offset=".7" stop-color="#9c0f27" />
          <stop offset="1" stop-color="#39050f" />
        </radialGradient>
        <radialGradient id={`iris-rin-${uid}`} cx="50%" cy="50%" r="52%">
          <stop offset="0" stop-color="#e9c6ff" />
          <stop offset=".26" stop-color="#b16be8" />
          <stop offset=".7" stop-color="#6f2aa3" />
          <stop offset="1" stop-color="#250a3b" />
        </radialGradient>
        <radialGradient id={`pupil-${uid}`} cx="38%" cy="32%" r="72%">
          <stop offset="0" stop-color="#290106" />
          <stop offset="1" stop-color="#050005" />
        </radialGradient>
        <clipPath id={`eye-${uid}`}>
          <path d={eyePath} />
        </clipPath>
      </defs>

      <path class="sclera" d={eyePath} fill={`url(#sclera-${uid})`} />

      <g clip-path={`url(#eye-${uid})`}>
        <g class="scan">
          <circle cx="60" cy="38" r="30" fill={`url(#iris-${isRinnegan ? 'rin' : 'sha'}-${uid})`} />
          <circle cx="60" cy="38" r="30.5" fill="none" stroke={isRinnegan ? '#d9a4ff' : '#ff7a66'} stroke-width=".8" opacity=".55" />
          <circle cx="60" cy="38" r="17" fill="none" stroke={isRinnegan ? '#e9c6ff' : '#ffc0a7'} stroke-width=".7" opacity=".26" />
          {#each [0, 30, 60, 90, 120, 150, 180, 210, 240, 270, 300, 330] as angle}
            <line
              x1="60" y1="9" x2="60" y2="20"
              stroke={isRinnegan ? '#220636' : '#2a0209'} stroke-width=".7" opacity=".28"
              transform={`rotate(${angle} 60 38)`}
            />
          {/each}

          <g class="pattern">
            {#if isRinnegan}
              <!-- Rinnegan: anillos concentricos y nueve tomoe. -->
              <circle cx="60" cy="38" r="24" fill="none" stroke="#3b0b57" stroke-width="1.1" opacity=".85" />
              <circle cx="60" cy="38" r="17" fill="none" stroke="#3b0b57" stroke-width="1" opacity=".8" />
              <circle cx="60" cy="38" r="11" fill="none" stroke="#3b0b57" stroke-width=".9" opacity=".75" />
              {#each [0, 40, 80, 120, 160, 200, 240, 280, 320] as angle}
                <g transform={`rotate(${angle} 60 38)`}>
                  <circle cx="60" cy="20" r="3.4" fill="#1b0428" />
                  <path d="M58.5 22.5 C56.5 26 57 30 60 32 C58.5 28 60.5 25 61.5 22.8Z" fill="#1b0428" />
                </g>
              {/each}
              <circle cx="60" cy="38" r="11" fill="none" stroke="#d9a4ff" stroke-width=".8" opacity=".4" />
              <circle class="pupil" cx="60" cy="38" r="7.5" fill={`url(#pupil-${uid})`} />
            {:else}
              <!-- Mangekyo eterno: seis aspas y tres tomoe. -->
              {#each [0, 60, 120, 180, 240, 300] as angle}
                <path
                  class="blade"
                  d="M60 38 C64 26 75 16 87 17 C82 21 79 26 78 32 C73 30 67 33 60 38Z"
                  fill="#140207"
                  transform={`rotate(${angle} 60 38)`}
                />
              {/each}
              {#each [0, 120, 240] as angle}
                <g transform={`rotate(${angle} 60 38)`}>
                  <circle cx="60" cy="15" r="5.2" fill="#140207" />
                  <path d="M57.5 18.5 C54 24 55 30 60 33 C57.5 28 60 23 62.5 19Z" fill="#140207" />
                </g>
              {/each}
              <circle cx="60" cy="38" r="12.5" fill="none" stroke="#ff6b57" stroke-width=".8" opacity=".35" />
              <circle class="pupil" cx="60" cy="38" r="9" fill={`url(#pupil-${uid})`} />
            {/if}
          </g>

          {#if isRinnegan}
            <ellipse cx="48" cy="22" rx="6" ry="3" fill="#fff" opacity=".34" />
            <circle cx="78" cy="52" r="2" fill="#fff" opacity=".2" />
          {:else}
            <ellipse cx="49" cy="25" rx="9" ry="5" fill="#fff" opacity=".52" />
            <circle cx="76" cy="49" r="3" fill="#fff" opacity=".26" />
          {/if}
        </g>
      </g>

      <path class="lid lid-top" d="M-4 -30 H124 V34 Q60 -6 -4 34Z" fill="#100a13" />
      <path class="lid lid-bottom" d="M-4 106 H124 V42 Q60 82 -4 42Z" fill="#100a13" />
    </svg>
  </button>

  <div class="eye-meta">
    <span class="eye-name">{mode.label}</span>
    <span class="eye-detail">{mode.detail}</span>
  </div>
  <div class="eye-dots" aria-hidden="true">
    {#each modes as m, i}
      <span class:active={i === index}></span>
    {/each}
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
  .eye-widget.rinnegan { --eye-red: #a855f7; }

  .eye-button {
    position: relative;
    display: block;
    width: 138px;
    height: 88px;
    padding: 0;
    border: 0;
    background: none;
    cursor: pointer;
  }
  .eye-button:focus-visible { outline: 2px solid var(--accent); outline-offset: 3px; border-radius: 12px; }

  .halo {
    position: absolute;
    inset: 4px -6px;
    border-radius: 50%;
    background: radial-gradient(ellipse at center, color-mix(in srgb, var(--eye-red) 34%, transparent), transparent 70%);
    filter: blur(10px);
    animation: haloPulse 3.4s ease-in-out infinite;
    pointer-events: none;
  }

  .eye-svg {
    position: relative;
    display: block;
    width: 100%;
    height: 100%;
    filter: drop-shadow(0 0 7px color-mix(in srgb, var(--eye-red) 44%, transparent));
  }

  .pattern {
    transform-box: view-box;
    transform-origin: 60px 38px;
    animation: eyeSpin var(--spin, 15s) linear infinite;
  }
  .scan { transform-box: view-box; transform-origin: 60px 38px; }
  .pupil { transform-box: fill-box; transform-origin: center; }
  .lid { transition: transform .12s ease; }
  .lid-top { transform: translateY(-52px); }
  .lid-bottom { transform: translateY(52px); }

  .mode-spin { --spin: 15s; }
  .mode-blink { --spin: 28s; }
  .mode-scan { --spin: 24s; }
  .mode-flare { --spin: 4s; }
  .mode-focus { --spin: 46s; }

  .mode-blink .lid-top { animation: blinkTop 3.8s ease-in-out infinite; }
  .mode-blink .lid-bottom { animation: blinkBottom 3.8s ease-in-out infinite; }
  .mode-scan .scan { animation: eyeScan 2.8s ease-in-out infinite; }
  .mode-flare .halo { animation: haloFlare 1.5s ease-in-out infinite; }
  .mode-flare .eye-svg { filter: drop-shadow(0 0 13px color-mix(in srgb, var(--eye-red) 85%, transparent)); }
  .mode-focus .pupil { animation: pupilFocus 1.7s ease-in-out infinite; }

  /* Los estados de tarea mandan sobre el modo elegido, pero no lo cambian. */
  .eye-widget.working { --spin: 2.8s; }
  .eye-widget.working .halo { animation-duration: .9s; }
  .eye-widget.success .eye-svg { filter: drop-shadow(0 0 13px rgba(255, 190, 92, .9)); }
  .eye-widget.error .eye-button { animation: eyeShake .5s ease-in-out 2; }
  .eye-widget.error .eye-svg { filter: drop-shadow(0 0 15px rgba(240, 32, 52, .95)); }

  .eye-meta { display: flex; align-items: baseline; gap: 7px; line-height: 1.2; }
  .eye-name { color: #ff8b78; font-size: 11px; font-weight: 700; letter-spacing: .07em; text-transform: uppercase; }
  .rinnegan .eye-name { color: #d8a7ff; }
  .eye-detail { color: var(--muted); font-size: 10px; }
  .eye-dots { display: flex; gap: 5px; }
  .eye-dots span { width: 5px; height: 5px; border-radius: 50%; background: var(--border); transition: background .15s ease, transform .15s ease; }
  .eye-dots span.active { background: var(--eye-red); transform: scale(1.35); box-shadow: 0 0 7px color-mix(in srgb, var(--eye-red) 70%, transparent); }

  @keyframes eyeSpin { to { transform: rotate(360deg); } }
  @keyframes haloPulse { 0%, 100% { opacity: .55; transform: scale(.96); } 50% { opacity: 1; transform: scale(1.05); } }
  @keyframes haloFlare { 0%, 100% { opacity: .45; transform: scale(.95); } 50% { opacity: 1; transform: scale(1.12); } }
  @keyframes eyeScan { 0%, 100% { transform: translateX(-7px); } 50% { transform: translateX(7px); } }
  @keyframes pupilFocus { 0%, 100% { transform: scale(.78); } 50% { transform: scale(1.18); } }
  @keyframes blinkTop { 0%, 86%, 100% { transform: translateY(-52px); } 92%, 96% { transform: translateY(0); } }
  @keyframes blinkBottom { 0%, 86%, 100% { transform: translateY(52px); } 92%, 96% { transform: translateY(0); } }
  @keyframes eyeShake { 0%, 100% { transform: translateX(0); } 25% { transform: translateX(-4px); } 75% { transform: translateX(4px); } }

  @media (prefers-reduced-motion: reduce) {
    .pattern, .halo, .lid, .scan, .pupil, .eye-button { animation: none !important; }
  }
</style>
