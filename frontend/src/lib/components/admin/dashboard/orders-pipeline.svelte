<script lang="ts">
  import { t, formatNumber } from "$lib/i18n/index.svelte.js";
  import GlassPanel from "$lib/components/admin/viz/glass-panel.svelte";
  import DonutChart from "$lib/components/admin/viz/donut-chart.svelte";
  import RingGauge from "$lib/components/admin/viz/ring-gauge.svelte";
  import { pipelineSegments, deliverySuccess } from "./dashboard-metrics";
  import type { StatusCount } from "./dashboard-types";

  let { breakdown }: { breakdown: StatusCount[] | undefined } = $props();

  const LABELS: Record<string, string> = {
    pending: "status_placed",
    preparing: "status_preparing",
    ready: "status_ready",
    on_the_way: "status_on_the_way",
    delivered: "status_delivered",
    cancelled: "status_cancelled",
  };
  const segs = $derived(pipelineSegments(breakdown).map((s) => ({ ...s, label: t(LABELS[s.key] ?? s.key) })));
  const total = $derived(segs.reduce((n, s) => n + s.value, 0));
  const success = $derived(deliverySuccess(breakdown));
</script>

<GlassPanel title={t("dash_pipeline")} subtitle={t("dash_pipeline_sub")}>
  <div class="grid gap-6 sm:grid-cols-[auto_1fr] items-center">
    <div class="flex items-center justify-center gap-4">
      <DonutChart segments={segs} centerValue={formatNumber(total)} centerLabel={t("dash_total")} />
    </div>
    <ul class="space-y-2.5">
      {#each segs as s (s.key)}
        {@const pct = total > 0 ? Math.round((s.value / total) * 100) : 0}
        <li>
          <div class="flex items-center justify-between text-xs mb-1">
            <span class="inline-flex items-center gap-2 font-medium text-slate-700"><span class="w-2.5 h-2.5 rounded-full" style="background: {s.color}"></span>{s.label}</span>
            <span class="font-bold tabular-nums text-slate-900">{formatNumber(s.value)} <span class="font-medium text-slate-500">({formatNumber(pct)}%)</span></span>
          </div>
          <div class="h-1.5 rounded-full overflow-hidden" style="background: var(--kz-track, #e2e8f0)">
            <div class="h-full rounded-full transition-all duration-700" style="width: {pct}%; background: {s.color}"></div>
          </div>
        </li>
      {/each}
    </ul>
  </div>
  <div class="mt-6 flex items-center gap-5 rounded-2xl p-4 bg-slate-50/70 border border-slate-200/60">
    <RingGauge value={success.rate} label={t("dash_success_rate")} size={132} thickness={9} ticks={false} class="shrink-0" />
    <dl class="grid grid-cols-2 gap-x-6 gap-y-2 text-xs">
      <dt class="text-slate-500">{t("dash_active_orders")}</dt><dd class="font-bold tabular-nums text-slate-900 text-right">{formatNumber(success.active)}</dd>
      <dt class="text-slate-500">{t("status_delivered")}</dt><dd class="font-bold tabular-nums text-emerald-600 text-right">{formatNumber(success.delivered)}</dd>
      <dt class="text-slate-500">{t("status_cancelled")}</dt><dd class="font-bold tabular-nums text-rose-600 text-right">{formatNumber(success.cancelled)}</dd>
    </dl>
  </div>
</GlassPanel>
