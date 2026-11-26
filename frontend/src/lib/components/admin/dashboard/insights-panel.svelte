<script lang="ts">
  import { t, formatNumber, formatPrice } from "$lib/i18n/index.svelte.js";
  import GlassPanel from "$lib/components/admin/viz/glass-panel.svelte";
  import DonutChart from "$lib/components/admin/viz/donut-chart.svelte";
  import { paymentMix, topStores } from "./dashboard-metrics";
  import type { RecentOrder } from "./dashboard-types";

  let { orders }: { orders: RecentOrder[] | undefined } = $props();

  const PAY: Record<string, { label: string; color: string }> = {
    cod: { label: "pm_cod", color: "#f59e0b" },
    bkash: { label: "pm_bkash", color: "#e11d48" },
    nagad: { label: "pm_nagad", color: "#f97316" },
    rocket: { label: "pm_rocket", color: "#a855f7" },
    card: { label: "pm_card", color: "#3b82f6" },
    wallet: { label: "pm_wallet", color: "#10b981" },
    other: { label: "dash_other", color: "#94a3b8" },
  };
  const mix = $derived(paymentMix(orders).map((s) => ({ key: s.key, value: s.value, label: t(PAY[s.key].label), color: PAY[s.key].color })));
  const stores = $derived(topStores(orders));
  const total = $derived(mix.reduce((n, s) => n + s.value, 0));
</script>

<GlassPanel title={t("dash_insights")} subtitle={t("dash_insights_sub")}>
  {#if total === 0}
    <div class="py-10 text-center text-xs text-slate-500">{t("dash_no_data")}</div>
  {:else}
    <div class="text-[11px] font-semibold uppercase tracking-wider text-slate-500 mb-3">{t("dash_pay_mix")}</div>
    <div class="flex items-center gap-5">
      <DonutChart segments={mix} size={112} thickness={13} centerValue={formatNumber(total)} />
      <ul class="flex-1 space-y-1.5 text-xs">
        {#each mix as s (s.key)}
          <li class="flex items-center justify-between gap-2">
            <span class="inline-flex items-center gap-2 text-slate-700"><span class="w-2.5 h-2.5 rounded-full" style="background: {s.color}"></span>{s.label}</span>
            <b class="tabular-nums text-slate-900">{formatNumber(Math.round((s.value / total) * 100))}%</b>
          </li>
        {/each}
      </ul>
    </div>
    {#if stores.length}
      <div class="text-[11px] font-semibold uppercase tracking-wider text-slate-500 mt-6 mb-2">{t("dash_top_stores")}</div>
      <ul class="space-y-2">
        {#each stores as s, i (s.name)}
          <li class="flex items-center gap-3 text-xs">
            <span class="w-6 h-6 rounded-lg grid place-items-center font-bold bg-slate-100 text-slate-600">{formatNumber(i + 1)}</span>
            <span class="flex-1 truncate font-semibold text-slate-800">{s.name}</span>
            <span class="tabular-nums text-slate-500">{formatNumber(s.orders)} {t("orders_count_badge")}</span>
            <b class="tabular-nums text-slate-900">{formatPrice(s.total)}</b>
          </li>
        {/each}
      </ul>
    {/if}
  {/if}
</GlassPanel>
