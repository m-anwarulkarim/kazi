<script lang="ts">
  import { formatNumber } from "$lib/i18n/index.svelte.js";

  export interface BarRow {
    key: string;
    label: string;
    sub?: string;
    value: number;
    pct: number;
    color?: string;
  }
  interface Props {
    rows: BarRow[];
    emptyText: string;
    loading?: boolean;
  }
  let { rows, emptyText, loading = false }: Props = $props();
</script>

{#if loading}
  <div class="space-y-3">{#each [0, 1, 2, 3] as i (i)}<div class="kz-skel h-8 rounded-lg"></div>{/each}</div>
{:else if rows.length === 0}
  <p class="py-6 text-center text-xs text-slate-500">{emptyText}</p>
{:else}
  <ul class="space-y-3">
    {#each rows as r (r.key)}
      <li>
        <div class="mb-1 flex items-baseline justify-between gap-3 text-xs">
          <span class="min-w-0 truncate font-semibold text-slate-700" title={r.sub ?? r.label}>{r.label}</span>
          <span class="shrink-0 tabular-nums text-slate-600"><b class="text-slate-900">{formatNumber(r.value)}</b> · {formatNumber(Math.round(r.pct))}%</span>
        </div>
        <div class="h-2 overflow-hidden rounded-full" style="background: var(--kz-track, #eef0f6)">
          <div class="h-full rounded-full transition-[width] duration-700" style="width: {Math.max(r.value > 0 ? 2 : 0, Math.min(100, r.pct))}%; background: {r.color ?? 'var(--kz-accent, #5b4dff)'}"></div>
        </div>
      </li>
    {/each}
  </ul>
{/if}
