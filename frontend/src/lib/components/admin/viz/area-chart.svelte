<script lang="ts">
  import { smoothPath, niceMax } from "./svg-math";

  export interface AreaPoint {
    label: string;
    sub?: string;
    value: number;
    secondary?: number;
  }

  interface Props {
    points: AreaPoint[];
    formatValue: (n: number) => string;
    formatSecondary?: (n: number) => string;
    emptyText: string;
    height?: number;
  }
  let { points, formatValue, formatSecondary, emptyText, height = 240 }: Props = $props();

  const uid = $props.id();
  /** Show roughly 8 axis labels at most; the rest stay as invisible spacers so columns keep their width. */
  const labelEvery = $derived(Math.max(1, Math.ceil(points.length / 8)));
  const W = 600;
  const PAD_T = 14;
  const PAD_B = 6;
  const hasData = $derived(points.some((p) => p.value > 0));
  const max = $derived(niceMax(Math.max(0, ...points.map((p) => p.value))));
  const xy = $derived(
    points.map((p, i) => ({
      x: points.length > 1 ? (i / (points.length - 1)) * W : W / 2,
      y: PAD_T + (1 - p.value / max) * (height - PAD_T - PAD_B),
    })),
  );
  const line = $derived(smoothPath(xy));
  const area = $derived(xy.length > 1 ? `${line}L${W},${height}L0,${height}Z` : "");
  const gridY = $derived([0, 0.25, 0.5, 0.75, 1].map((f) => PAD_T + f * (height - PAD_T - PAD_B)));

  let active = $state<number | null>(null);
  function onMove(e: PointerEvent) {
    const el = e.currentTarget as HTMLElement;
    const rect = el.getBoundingClientRect();
    if (!rect.width || points.length === 0) return;
    const f = Math.min(1, Math.max(0, (e.clientX - rect.left) / rect.width));
    active = points.length > 1 ? Math.round(f * (points.length - 1)) : 0;
  }
  const tip = $derived(active == null ? null : { p: points[active], left: (xy[active].x / W) * 100, top: xy[active].y });
</script>

{#if !hasData}
  <div class="grid place-items-center text-xs text-slate-500" style="height: {height}px">{emptyText}</div>
{:else}
  <div>
    <div
      class="relative touch-pan-y"
      style="height: {height}px"
      role="img"
      aria-label={points.map((p) => `${p.label}: ${formatValue(p.value)}`).join(", ")}
      onpointermove={onMove}
      onpointerleave={() => (active = null)}
    >
      <svg viewBox="0 0 {W} {height}" preserveAspectRatio="none" class="absolute inset-0 w-full h-full">
        <defs>
          <linearGradient id="kz-ar-{uid}" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0" style="stop-color: var(--kz-accent, #5b4dff)" stop-opacity="0.32" />
            <stop offset="1" style="stop-color: var(--kz-accent-2, #06b6d4)" stop-opacity="0" />
          </linearGradient>
          <linearGradient id="kz-ln-{uid}" x1="0" y1="0" x2="1" y2="0">
            <stop offset="0" style="stop-color: var(--kz-accent, #5b4dff)" />
            <stop offset="1" style="stop-color: var(--kz-accent-2, #06b6d4)" />
          </linearGradient>
        </defs>
        {#each gridY as y}
          <line x1="0" x2={W} y1={y} y2={y} stroke-dasharray="3 5" vector-effect="non-scaling-stroke" style="stroke: var(--kz-grid, rgba(15,23,42,.07))" />
        {/each}
        <path d={area} fill="url(#kz-ar-{uid})" />
        <path class="kz-area-line" d={line} fill="none" stroke="url(#kz-ln-{uid})" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" vector-effect="non-scaling-stroke" />
      </svg>
      {#if tip}
        <div class="absolute inset-y-0 w-px pointer-events-none" style="left: {tip.left}%; background: var(--kz-grid, rgba(15,23,42,.15))"></div>
        <div
          class="absolute w-3 h-3 -ml-1.5 -mt-1.5 rounded-full border-2 pointer-events-none"
          style="left: {tip.left}%; top: {tip.top}px; background: var(--kz-accent, #5b4dff); border-color: #fff; box-shadow: 0 0 10px var(--kz-accent, #5b4dff)"
        ></div>
        <div
          class="absolute z-10 -translate-y-full pointer-events-none rounded-xl px-3 py-2 text-[11px] leading-tight shadow-lg bg-slate-900 text-white whitespace-nowrap"
          style="left: clamp(12%, {tip.left}%, 88%); top: {Math.max(36, tip.top - 10)}px; transform: translate(-50%, -100%)"
        >
          <div class="font-semibold">{tip.p.label}{tip.p.sub ? ` · ${tip.p.sub}` : ""}</div>
          <div class="mt-0.5 font-bold tabular-nums">{formatValue(tip.p.value)}</div>
          {#if tip.p.secondary != null && formatSecondary}<div class="opacity-70 tabular-nums">{formatSecondary(tip.p.secondary)}</div>{/if}
        </div>
      {/if}
    </div>
    <div class="mt-2 flex justify-between text-[11px] text-slate-500">
      {#each points as p, i}
        <span class="text-center flex-1 whitespace-nowrap" class:invisible={i % labelEvery !== 0} aria-hidden={i % labelEvery !== 0}>{p.label}</span>
      {/each}
    </div>
  </div>
{/if}
