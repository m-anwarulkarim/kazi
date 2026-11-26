<script lang="ts">
  import { i18n } from "$lib/i18n/index.svelte.js";

  interface Props {
    /** [weekday Monday=0][hour] */
    grid: number[][] | undefined;
    format: (n: number) => string;
    emptyText: string;
    unit: string;
  }
  let { grid, format, emptyText, unit }: Props = $props();

  const rows = $derived(Array.from({ length: 7 }, (_, d) => Array.from({ length: 24 }, (_, h) => grid?.[d]?.[h] ?? 0)));
  const max = $derived(Math.max(0, ...rows.flat()));
  // 2024-01-01 is a Monday, so index 0 = Monday in every locale
  const dayNames = $derived(Array.from({ length: 7 }, (_, d) => new Intl.DateTimeFormat(i18n.locale, { weekday: "short" }).format(new Date(2024, 0, 1 + d))));
  const hourName = (h: number) => new Intl.DateTimeFormat(i18n.locale, { hour: "numeric", hour12: undefined }).format(new Date(2024, 0, 1, h));
</script>

{#if max === 0}
  <div class="grid h-40 place-items-center text-xs text-slate-500">{emptyText}</div>
{:else}
  <div class="grid gap-[3px]" style="grid-template-columns: auto repeat(24, minmax(0, 1fr))" role="img"
    aria-label={rows.map((r, d) => `${dayNames[d]}: ${r.reduce((a, b) => a + b, 0)}`).join(", ")}>
    {#each rows as row, d}
      <div class="pr-2 text-[10px] font-semibold uppercase leading-4 text-slate-500 self-center">{dayNames[d]}</div>
      {#each row as v, h}
        <div class="aspect-square rounded-[4px] min-h-[10px]"
          title="{dayNames[d]} {hourName(h)} · {format(v)} {unit}"
          style="background: {v === 0 ? 'var(--kz-track, #e2e8f0)' : `color-mix(in srgb, var(--kz-accent, #5b4dff) ${Math.max(14, Math.round((v / max) * 100))}%, transparent)`}; {v === 0 ? 'opacity: .55' : ''}"></div>
      {/each}
    {/each}
    <div></div>
    {#each [0, 6, 12, 18] as h}
      <div class="text-[10px] text-slate-500" style="grid-column: {h + 2} / span 6">{hourName(h)}</div>
    {/each}
  </div>
{/if}
