<script lang="ts">
  import { Calendar, Download, RefreshCw, Search, X } from "lucide-svelte";
  import { t } from "$lib/i18n/index.svelte.js";
  import type { VisitorFilters, VisitorRange } from "./visitors-types";

  interface Props {
    filters: VisitorFilters;
    sources: string[];
    busy: boolean;
    exporting: boolean;
    hasActive: boolean;
    onChange: (patch: Partial<VisitorFilters>) => void;
    onSearch: (v: string) => void;
    onReset: () => void;
    onRefresh: () => void;
    onExport: () => void;
  }
  let { filters, sources, busy, exporting, hasActive, onChange, onSearch, onReset, onRefresh, onExport }: Props = $props();

  const ranges = $derived<{ key: VisitorRange; label: string }[]>([
    { key: "today", label: t("today") },
    { key: "yesterday", label: t("yesterday") },
    { key: "7days", label: t("last_7_days") },
    { key: "30days", label: t("last_30_days") },
    { key: "this_month", label: t("this_month") },
  ]);
  const sel = "h-9 rounded-xl border border-slate-200 bg-slate-50 px-3 text-xs text-slate-700";
</script>

<section class="kz-panel relative space-y-3 rounded-2xl border border-slate-200/80 bg-white p-4 shadow-xs sm:p-5" aria-label={t("vis_filters")}>
  <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
    <div class="flex items-center gap-2 overflow-x-auto pb-1 lg:pb-0" role="group" aria-label={t("vis_range")}>
      <Calendar class="mr-1 h-4 w-4 shrink-0 text-slate-400" />
      {#each ranges as r (r.key)}
        <button type="button" aria-pressed={filters.range === r.key} onclick={() => onChange({ range: r.key })}
          class="cursor-pointer whitespace-nowrap rounded-xl px-3 py-1.5 text-xs font-semibold transition-all {filters.range === r.key ? 'bg-[#5B4DFF] text-white shadow-sm' : 'border border-slate-200/60 bg-slate-50 text-slate-600 hover:bg-slate-100'}">{r.label}</button>
      {/each}
    </div>
    <div class="flex items-center gap-2 self-end lg:self-auto">
      <button type="button" class="kz-glass-btn inline-flex h-9 cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3 text-xs font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-50" onclick={onExport} disabled={exporting} aria-label={t("act_export_csv")}>
        <Download class="h-3.5 w-3.5" /><span class="hidden sm:inline">{t("act_export_csv")}</span>
      </button>
      <button type="button" class="kz-glass-btn inline-flex h-9 cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3 text-xs font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-50" onclick={onRefresh} disabled={busy}>
        <RefreshCw class="h-3.5 w-3.5 {busy ? 'animate-spin' : ''}" /><span class="hidden sm:inline">{t("refresh")}</span>
      </button>
    </div>
  </div>

  <div class="flex flex-col gap-2 md:flex-row md:flex-wrap md:items-center">
    <div class="relative w-full md:max-w-xs">
      <Search class="absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
      <input type="search" value={filters.search} maxlength={100} oninput={(e) => onSearch(e.currentTarget.value)} placeholder={t("search_ip_page_or_location")} aria-label={t("search_ip_page_or_location")}
        class="h-9 w-full rounded-xl border border-slate-200/80 bg-slate-50/70 pl-8 pr-3 text-xs focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30" />
    </div>
    <select value={filters.device} onchange={(e) => onChange({ device: e.currentTarget.value as VisitorFilters["device"] })} aria-label={t("device_browser")} class={sel}>
      <option value="">{t("vis_all_devices")}</option>
      <option value="mobile">{t("mobile")}</option>
      <option value="desktop">{t("desktop")}</option>
      <option value="tablet">{t("tablet")}</option>
    </select>
    <select value={filters.source} onchange={(e) => onChange({ source: e.currentTarget.value })} aria-label={t("source")} class={sel}>
      <option value="">{t("vis_all_sources")}</option>
      {#each sources as s (s)}<option value={s}>{s}</option>{/each}
      {#if filters.source && !sources.includes(filters.source)}<option value={filters.source}>{filters.source}</option>{/if}
    </select>
    <select value={filters.blocked} onchange={(e) => onChange({ blocked: e.currentTarget.value as VisitorFilters["blocked"] })} aria-label={t("waf_action")} class={sel}>
      <option value="">{t("vis_all_ips")}</option>
      <option value="yes">{t("vis_only_blocked")}</option>
      <option value="no">{t("vis_only_active")}</option>
    </select>
    {#if hasActive}
      <button type="button" onclick={onReset} class="inline-flex w-fit cursor-pointer items-center gap-1 rounded-lg px-2 py-1 text-xs font-semibold text-[#5B4DFF] hover:underline">
        <X class="h-3.5 w-3.5" />{t("act_clear_filters")}
      </button>
    {/if}
  </div>
</section>
