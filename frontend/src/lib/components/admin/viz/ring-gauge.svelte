<script lang="ts">
  interface Props {
    /** 0-100, or null when unknown (renders an empty ring and an em dash). */
    value: number | null;
    label: string;
    /** Overrides the centre text (default: rounded percentage). */
    display?: string;
    size?: number;
    thickness?: number;
    from?: string;
    to?: string;
    ticks?: boolean;
    class?: string;
  }

  let {
    value,
    label,
    display,
    size = 176,
    thickness = 12,
    from = "var(--kz-accent, #5b4dff)",
    to = "var(--kz-accent-2, #06b6d4)",
    ticks = true,
    class: className = "",
  }: Props = $props();

  const uid = $props.id();
  const TICKS = 48;

  const clamped = $derived(value == null || !Number.isFinite(value) ? 0 : Math.min(100, Math.max(0, value)));
  const text = $derived(display ?? (value == null ? "—" : `${Math.round(clamped)}%`));

  // Animate from 0 on mount and between values.
  let shown = $state(0);
  $effect(() => {
    const v = clamped;
    const id = requestAnimationFrame(() => (shown = v));
    return () => cancelAnimationFrame(id);
  });

  const c = $derived(size / 2);
  const r = $derived(size / 2 - thickness / 2 - (ticks ? 16 : 4));
  const circ = $derived(2 * Math.PI * r);

  function tick(i: number) {
    const a = (i / TICKS) * Math.PI * 2 - Math.PI / 2;
    const long = i % 4 === 0;
    const r1 = size / 2 - (long ? 11 : 8);
    const r2 = size / 2 - 3;
    return { x1: c + Math.cos(a) * r1, y1: c + Math.sin(a) * r1, x2: c + Math.cos(a) * r2, y2: c + Math.sin(a) * r2, long };
  }
  const tickList = Array.from({ length: TICKS }, (_, i) => ({ i, ...tick(i) }));
</script>

<div class="relative inline-block {className}" style="width: {size}px; height: {size}px" role="img" aria-label="{label}: {text}">
  <svg viewBox="0 0 {size} {size}" width={size} height={size} class="block">
    <defs>
      <linearGradient id="kz-g-{uid}" x1="0" y1="0" x2="1" y2="1">
        <stop offset="0" style="stop-color: {from}" />
        <stop offset="1" style="stop-color: {to}" />
      </linearGradient>
    </defs>
    {#if ticks}
      {#each tickList as tk (tk.i)}
        <line
          class="kz-tick"
          x1={tk.x1}
          y1={tk.y1}
          x2={tk.x2}
          y2={tk.y2}
          stroke-width={tk.long ? 1.6 : 1}
          stroke-linecap="round"
          style="stroke: {(tk.i / TICKS) * 100 < shown ? 'var(--kz-accent, #5b4dff)' : 'var(--kz-track, #e2e8f0)'}; opacity: {(tk.i / TICKS) * 100 < shown ? 0.9 : tk.long ? 1 : 0.7}"
        />
      {/each}
    {/if}
    <circle cx={c} cy={c} {r} fill="none" stroke-width={thickness} style="stroke: var(--kz-track, #e2e8f0)" />
    <circle
      class="kz-ring-arc"
      cx={c}
      cy={c}
      {r}
      fill="none"
      stroke="url(#kz-g-{uid})"
      stroke-width={thickness}
      stroke-linecap="round"
      stroke-dasharray={circ}
      stroke-dashoffset={circ * (1 - shown / 100)}
      transform="rotate(-90 {c} {c})"
    />
  </svg>
  <div class="absolute inset-0 grid place-items-center text-center pointer-events-none">
    <div>
      <div class="text-3xl font-black tabular-nums text-slate-900 leading-none">{text}</div>
      <div class="mt-1.5 text-[11px] font-semibold uppercase tracking-wide text-slate-500 max-w-[7.5rem]">{label}</div>
    </div>
  </div>
</div>
