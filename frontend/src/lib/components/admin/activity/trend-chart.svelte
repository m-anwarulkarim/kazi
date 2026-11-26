<script lang="ts">
  import { smoothPath, niceMax } from "../viz/svg-math";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import type { TimelinePoint } from "./activity-types";

  interface Props {
    points: TimelinePoint[];
    activitiesLabel: string;
    ordersLabel: string;
    revenueLabel: string;
    formatMoney: (n: number) => string;
    formatNumber: (n: number) => string;
    emptyText: string;
    height?: number;
  }
  let { points, activitiesLabel, ordersLabel, revenueLabel, formatMoney, formatNumber, emptyText, height = 260 }: Props = $props();

  const uid = $props.id();
  const W = 600;
  const PAD_T = 16;
  const PAD_B = 6;

  let showAct = $state(true);
  let showOrd = $state(true);

  const maxAct = $derived(niceMax(Math.max(0, ...points.map((p) => p.activities))));
  const maxOrd = $derived(niceMax(Math.max(0, ...points.map((p) => p.orders))));
  const hasData = $derived(points.some((p) => p.activities > 0 || p.orders > 0));

  const x = (i: number) => (points.length > 1 ? (i / (points.length - 1)) * W : W / 2);
  const y = (v: number, max: number) => PAD_T + (1 - v / max) * (height - PAD_T - PAD_B);
  const actPts = $derived(points.map((p, i) => ({ x: x(i), y: y(p.activities, maxAct) })));
  const ordPts = $derived(points.map((p, i) => ({ x: x(i), y: y(p.orders, maxOrd) })));
  const actLine = $derived(smoothPath(actPts));
  const ordLine = $derived(smoothPath(ordPts));
  const actArea = $derived(actPts.length > 1 ? `${actLine}L${W},${height}L0,${height}Z` : "");
  const grid = $derived([0, 0.25, 0.5, 0.75, 1].map((f) => PAD_T + f * (height - PAD_T - PAD_B)));

  const dateFmt = $derived(new Intl.DateTimeFormat(i18n.locale, { month: "short", day: "numeric" }));
  const label = (p: TimelinePoint) => {
    if (!p.iso) return p.date;
    const d = new Date(`${p.iso}T00:00:00`);
    return Number.isNaN(d.getTime()) ? p.date : dateFmt.format(d);
  };
  const ticks = $derived.by(() => {
    const n = points.length;
    if (n === 0) return [] as number[];
    const target = Math.min(n, 7);
    return Array.from(new Set(Array.from({ length: target }, (_, k) => Math.round((k * (n - 1)) / Math.max(1, target - 1)))));
  });

  let active = $state<number | null>(null);
  function onMove(e: PointerEvent) {
    const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
    if (!rect.width || !points.length) return;
    const f = Math.min(1, Math.max(0, (e.clientX - rect.left) / rect.width));
    active = points.length > 1 ? Math.round(f * (points.length - 1)) : 0;
  }
  const tip = $derived(active == null || !points[active] ? null : { p: points[active], left: (x(active) / W) * 100 });
</script>

<div>
  <div class="mb-3 flex flex-wrap items-center gap-2" role="group" aria-label={activitiesLabel + " / " + ordersLabel}>
    <button type="button" aria-pressed={showAct} onclick={() => (showAct = !showAct)}
      class="inline-flex items-center gap-2 rounded-full border px-3 py-1 text-xs font-semibold transition-opacity {showAct ? 'border-slate-200 text-slate-800' : 'border-slate-200 text-slate-400 opacity-60'}">
      <span class="h-2.5 w-2.5 rounded-full" style="background: var(--kz-accent, #5b4dff)"></span>{activitiesLabel}
    </button>
    <button type="button" aria-pressed={showOrd} onclick={() => (showOrd = !showOrd)}
      class="inline-flex items-center gap-2 rounded-full border px-3 py-1 text-xs font-semibold transition-opacity {showOrd ? 'border-slate-200 text-slate-800' : 'border-slate-200 text-slate-400 opacity-60'}">
      <span class="h-2.5 w-2.5 rounded-full" style="background: var(--kz-accent-2, #f59e0b)"></span>{ordersLabel}
    </button>
  </div>

  {#if !hasData}
    <div class="grid place-items-center text-xs text-slate-500" style="height: {height}px">{emptyText}</div>
  {:else}
    <div class="relative touch-pan-y" style="height: {height}px" role="img"
      aria-label={points.map((p) => `${label(p)}: ${formatNumber(p.activities)} / ${formatNumber(p.orders)}`).join(", ")}
      onpointermove={onMove} onpointerleave={() => (active = null)}>
      <svg viewBox="0 0 {W} {height}" preserveAspectRatio="none" class="absolute inset-0 h-full w-full">
        <defs>
          <linearGradient id="kz-ta-{uid}" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0" style="stop-color: var(--kz-accent, #5b4dff)" stop-opacity="0.34" />
            <stop offset="1" style="stop-color: var(--kz-accent, #5b4dff)" stop-opacity="0" />
          </linearGradient>
        </defs>
        {#each grid as gy}
          <line x1="0" x2={W} y1={gy} y2={gy} stroke-dasharray="3 5" vector-effect="non-scaling-stroke" style="stroke: var(--kz-grid, rgba(15,23,42,.07))" />
        {/each}
        {#if showAct}
          <path d={actArea} fill="url(#kz-ta-{uid})" />
          <path class="kz-area-line" d={actLine} fill="none" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" vector-effect="non-scaling-stroke" style="stroke: var(--kz-accent, #5b4dff)" />
        {/if}
        {#if showOrd}
          <path d={ordLine} fill="none" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" stroke-dasharray="0" vector-effect="non-scaling-stroke" style="stroke: var(--kz-accent-2, #f59e0b)" />
        {/if}
      </svg>
      {#if tip}
        <div class="pointer-events-none absolute inset-y-0 w-px" style="left: {tip.left}%; background: var(--kz-grid, rgba(15,23,42,.15))"></div>
        <div class="pointer-events-none absolute z-10 whitespace-nowrap rounded-xl bg-slate-900 px-3 py-2 text-[11px] leading-snug text-white shadow-lg"
          style="left: clamp(14%, {tip.left}%, 86%); top: 8px; transform: translateX(-50%)">
          <div class="font-semibold">{label(tip.p)}</div>
          <div class="mt-1 flex items-center gap-2 tabular-nums"><span class="h-2 w-2 rounded-full" style="background: var(--kz-accent, #5b4dff)"></span>{activitiesLabel}: <b>{formatNumber(tip.p.activities)}</b></div>
          <div class="flex items-center gap-2 tabular-nums"><span class="h-2 w-2 rounded-full" style="background: var(--kz-accent-2, #f59e0b)"></span>{ordersLabel}: <b>{formatNumber(tip.p.orders)}</b></div>
          {#if tip.p.revenue > 0}<div class="opacity-75 tabular-nums">{revenueLabel}: {formatMoney(tip.p.revenue)}</div>{/if}
        </div>
      {/if}
    </div>
    <div class="relative mt-2 h-4 text-[11px] text-slate-500">
      {#each ticks as i}
        <span class="absolute -translate-x-1/2 whitespace-nowrap" style="left: {points.length > 1 ? (i / (points.length - 1)) * 100 : 50}%; {i === 0 ? 'transform: none' : i === points.length - 1 ? 'transform: translateX(-100%)' : ''}">{label(points[i])}</span>
      {/each}
    </div>
  {/if}
</div>
