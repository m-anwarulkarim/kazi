<script lang="ts">
  import { ArrowDown } from "lucide-svelte";
  import { t, formatNumber } from "$lib/i18n/index.svelte.js";
  import type { FunnelStep } from "./activity-metrics";

  interface Props {
    steps: FunnelStep[];
    createdLabel: string;
  }
  let { steps, createdLabel }: Props = $props();

  const label = (k: FunnelStep["key"]) => (k === "created" ? createdLabel : k === "confirmed" ? t("status_confirmed") : t("delivered"));
  const color = ["var(--kz-accent, #5b4dff)", "var(--kz-accent-2, #06b6d4)", "var(--kz-good, #10b981)"];
</script>

<ol class="space-y-2.5">
  {#each steps as s, i (s.key)}
    {#if s.drop != null}
      <li class="flex items-center gap-2 pl-1 text-[11px] text-slate-500" aria-hidden="true">
        <ArrowDown class="h-3 w-3" />{formatNumber(Math.round(s.drop))}%
      </li>
    {/if}
    <li>
      <div class="mb-1 flex items-baseline justify-between text-xs">
        <span class="font-semibold text-slate-700">{label(s.key)}</span>
        <span class="font-bold tabular-nums text-slate-900">{formatNumber(s.value)}</span>
      </div>
      <div class="h-7 overflow-hidden rounded-lg" style="background: var(--kz-track, #e2e8f0)">
        <div class="h-full rounded-lg transition-all duration-700" style="width: {Math.max(s.value > 0 ? 4 : 0, s.pct)}%; background: {color[i]}"></div>
      </div>
    </li>
  {/each}
</ol>
