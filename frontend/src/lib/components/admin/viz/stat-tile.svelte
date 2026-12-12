<script lang="ts">
  import { ArrowUpRight, ArrowDownRight } from "lucide-svelte";
  import Sparkline from "./sparkline.svelte";

  interface Props {
    label: string;
    value: string;
    icon: any;
    tone?: "violet" | "cyan" | "amber" | "emerald" | "rose" | "blue" | "fuchsia";
    delta?: { text: string; positive: boolean } | null;
    hint?: string;
    series?: number[];
    href?: string;
    loading?: boolean;
  }
  let { label, value, icon: Icon, tone = "violet", delta = null, hint, series, href, loading = false }: Props = $props();
</script>

<svelte:element
  this={href ? "a" : "div"}
  {href}
  class="kz-panel group relative block min-w-0 rounded-2xl border border-slate-200/80 bg-white p-3.5 sm:p-5 shadow-xs transition-all {href ? 'hover:-translate-y-0.5 hover:shadow-md' : ''}"
>
  <div class="flex items-start justify-between gap-2 sm:gap-3">
    <div class="kz-tile-icon kz-tone-{tone} w-10 h-10 sm:w-11 sm:h-11 rounded-2xl grid place-items-center text-white shrink-0">
      <Icon class="w-4 h-4 sm:w-5 sm:h-5" />
    </div>
    {#if delta}
      <span class="inline-flex items-center gap-0.5 rounded-full px-2 py-0.5 text-[10px] sm:text-[11px] font-bold tabular-nums shrink-0 {delta.positive ? 'bg-emerald-50 text-emerald-700' : 'bg-rose-50 text-rose-700'}">
        {#if delta.positive}<ArrowUpRight class="w-3 h-3" />{:else}<ArrowDownRight class="w-3 h-3" />{/if}
        {delta.text}
      </span>
    {/if}
  </div>
  <div class="mt-3 sm:mt-4 text-[10px] sm:text-[11px] font-semibold uppercase tracking-wider text-slate-500 line-clamp-1">{label}</div>
  <div class="mt-1 flex flex-col items-start sm:flex-row sm:items-end sm:justify-between gap-1.5 sm:gap-2 min-w-0">
    {#if loading}
      <div class="h-7 sm:h-8 w-24 rounded-lg bg-slate-200/70 animate-pulse"></div>
    {:else}
      <div class="text-lg sm:text-[1.7rem] font-extrabold tabular-nums text-slate-900 leading-tight truncate min-w-0 w-full sm:w-auto">{value}</div>
    {/if}
    {#if series && series.length > 1 && !loading}<Sparkline values={series} class="shrink-0" />{/if}
  </div>
  {#if hint}<div class="mt-1 text-[11px] text-slate-500 line-clamp-1">{hint}</div>{/if}
</svelte:element>
