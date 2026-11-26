<script lang="ts">
  import { ArrowDown } from "lucide-svelte";
  import { t, formatNumber } from "$lib/i18n/index.svelte.js";
  import type { FunnelStep } from "./visitors-metrics";

  interface Props {
    steps: FunnelStep[];
  }
  let { steps }: Props = $props();

  const label: Record<FunnelStep["key"], string> = {
    get visit() { return t("vis_step_visit"); },
    get content() { return t("vis_step_content"); },
    get cart() { return t("vis_step_cart"); },
    get checkout() { return t("vis_step_checkout"); },
    get order() { return t("vis_step_order"); },
  };
  const color = ["var(--kz-accent, #5b4dff)", "var(--kz-accent-2, #06b6d4)", "#f59e0b", "#f472b6", "#10b981"];
</script>

<ol class="space-y-2.5">
  {#each steps as s, i (s.key)}
    {#if s.drop != null}
      <li class="flex items-center gap-2 pl-1 text-[11px] text-slate-500" aria-hidden="true">
        <ArrowDown class="h-3 w-3" />{t("vis_drop_off", { pct: formatNumber(Math.round(s.drop)) })}
      </li>
    {/if}
    <li>
      <div class="mb-1 flex items-baseline justify-between text-xs">
        <span class="font-semibold text-slate-700">{label[s.key]}</span>
        <span class="tabular-nums text-slate-600"><b class="text-slate-900">{formatNumber(s.value)}</b> · {formatNumber(Math.round(s.pct))}%</span>
      </div>
      <div class="h-2.5 overflow-hidden rounded-full" style="background: var(--kz-track, #eef0f6)" role="img" aria-label="{label[s.key]}: {formatNumber(s.value)}">
        <div class="h-full rounded-full transition-[width] duration-700" style="width: {Math.max(s.value > 0 ? 2 : 0, s.pct)}%; background: {color[i]}"></div>
      </div>
    </li>
  {/each}
</ol>
