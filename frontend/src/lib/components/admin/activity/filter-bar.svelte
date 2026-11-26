<script lang="ts">
  import { Calendar, Download, RefreshCw, Search, X } from "lucide-svelte";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { t, formatNumber } from "$lib/i18n/index.svelte.js";
  import { entityColor } from "./activity-metrics";
  import { typeLabel } from "./activity-format";
  import type { ActivityActor, ActivityFilters, RangeKey } from "./activity-types";

  interface Props {
    filters: ActivityFilters;
    typeCounts: Record<string, number>;
    actors: ActivityActor[];
    loading: boolean;
    exporting: boolean;
    hasActive: boolean;
    onChange: (patch: Partial<ActivityFilters>) => void;
    onSearch: (v: string) => void;
    onReset: () => void;
    onRefresh: () => void;
    onExport: () => void;
  }
  let { filters, typeCounts, actors, loading, exporting, hasActive, onChange, onSearch, onReset, onRefresh, onExport }: Props = $props();

  const ranges = $derived<{ key: RangeKey; label: string }[]>([
    { key: "today", label: t("today") },
    { key: "yesterday", label: t("yesterday") },
    { key: "7days", label: t("last_7_days") },
    { key: "30days", label: t("last_30_days") },
    { key: "this_month", label: t("this_month") },
    { key: "custom", label: t("act_custom") },
  ]);
  const todayIso = new Date().toISOString().slice(0, 10);
  const shownTypes = $derived.by(() => {
    const keys = Object.keys(typeCounts).filter((k) => typeCounts[k] > 0);
    if (filters.type && !keys.includes(filters.type)) keys.push(filters.type);
    return keys;
  });

  function pickCustom(which: "from" | "to", value: string) {
    const next = { ...filters, [which]: value };
    if (next.from && next.to && next.to < next.from) {
      if (which === "from") next.to = next.from;
      else next.from = next.to;
    }
    onChange({ range: "custom", from: next.from, to: next.to });
  }
</script>

<section class="kz-panel relative space-y-3 rounded-2xl border border-slate-200/80 bg-white p-4 shadow-xs sm:p-5" aria-label={t("act_filters")}>
  <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
    <div class="flex items-center gap-2 overflow-x-auto pb-1 lg:pb-0" role="group" aria-label={t("act_range")}>
      <Calendar class="mr-1 h-4 w-4 shrink-0 text-slate-400" />
      {#each ranges as r (r.key)}
        <button type="button" aria-pressed={filters.range === r.key} onclick={() => (r.key === "custom" ? onChange({ range: "custom", from: filters.from || todayIso, to: filters.to || todayIso }) : onChange({ range: r.key, from: "", to: "" }))}
          class="cursor-pointer whitespace-nowrap rounded-xl px-3 py-1.5 text-xs font-semibold transition-all {filters.range === r.key ? 'bg-[#5B4DFF] text-white shadow-sm' : 'border border-slate-200/60 bg-slate-50 text-slate-600 hover:bg-slate-100'}">
          {r.label}
        </button>
      {/each}
    </div>
    <div class="flex items-center gap-2 self-end lg:self-auto">
      <Button variant="outline" size="sm" class="h-9 gap-1.5 rounded-xl text-xs" onclick={onExport} disabled={exporting || loading} aria-label={t("act_export_csv")}>
        <Download class="h-3.5 w-3.5" /><span class="hidden sm:inline">{t("act_export_csv")}</span>
      </Button>
      <Button variant="outline" size="sm" class="h-9 gap-1.5 rounded-xl text-xs" onclick={onRefresh} disabled={loading}>
        <RefreshCw class="h-3.5 w-3.5 {loading ? 'animate-spin' : ''}" /><span class="hidden sm:inline">{t("refresh")}</span>
      </Button>
    </div>
  </div>

  {#if filters.range === "custom"}
    <div class="flex flex-wrap items-center gap-2 text-xs text-slate-600">
      <label class="flex items-center gap-2">{t("act_from")}
        <input type="date" value={filters.from} max={todayIso} onchange={(e) => pickCustom("from", e.currentTarget.value)} class="h-9 rounded-xl border border-slate-200 bg-slate-50 px-2.5 text-xs" />
      </label>
      <label class="flex items-center gap-2">{t("act_to")}
        <input type="date" value={filters.to} max={todayIso} onchange={(e) => pickCustom("to", e.currentTarget.value)} class="h-9 rounded-xl border border-slate-200 bg-slate-50 px-2.5 text-xs" />
      </label>
    </div>
  {/if}

  <div class="flex flex-col gap-3 md:flex-row md:items-center">
    <div class="relative w-full md:max-w-xs">
      <Search class="absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
      <Input type="search" value={filters.search} maxlength={100} oninput={(e) => onSearch((e.currentTarget as HTMLInputElement).value)} placeholder={t("search_action_details_or_user")}
        class="h-9 rounded-xl border-slate-200/80 bg-slate-50/70 pl-8 text-xs focus:bg-white" aria-label={t("search_action_details_or_user")} />
    </div>
    {#if filters.scope === "storewide" && actors.length > 0}
      <select value={filters.actor} onchange={(e) => onChange({ actor: e.currentTarget.value })} aria-label={t("act_actor")}
        class="h-9 rounded-xl border border-slate-200 bg-slate-50 px-3 text-xs text-slate-700 md:w-52">
        <option value="">{t("act_all_users")}</option>
        {#each actors as a (a.id)}<option value={a.id}>{a.name} ({formatNumber(a.count)})</option>{/each}
      </select>
    {/if}
    {#if hasActive}
      <button type="button" onclick={onReset} class="inline-flex w-fit cursor-pointer items-center gap-1 rounded-lg px-2 py-1 text-xs font-semibold text-[#5B4DFF] hover:underline">
        <X class="h-3.5 w-3.5" />{t("act_clear_filters")}
      </button>
    {/if}
  </div>

  {#if shownTypes.length > 0}
    <div class="flex flex-wrap gap-2" role="group" aria-label={t("act_type")}>
      <button type="button" aria-pressed={filters.type === ""} onclick={() => onChange({ type: "" })}
        class="cursor-pointer rounded-full border px-3 py-1 text-xs font-semibold transition-all {filters.type === '' ? 'kz-active border-transparent bg-slate-100 text-slate-900' : 'border-slate-200 text-slate-600 hover:bg-slate-50'}">{t("act_all_types")}</button>
      {#each shownTypes as k (k)}
        <button type="button" aria-pressed={filters.type === k} onclick={() => onChange({ type: filters.type === k ? "" : k })}
          class="inline-flex cursor-pointer items-center gap-2 rounded-full border px-3 py-1 text-xs font-semibold transition-all {filters.type === k ? 'kz-active border-transparent bg-slate-100 text-slate-900' : 'border-slate-200 text-slate-600 hover:bg-slate-50'}">
          <span class="h-2 w-2 rounded-full" style="background: {entityColor(k)}"></span>{typeLabel(k)}
          <span class="tabular-nums text-slate-500">{formatNumber(typeCounts[k] ?? 0)}</span>
        </button>
      {/each}
    </div>
  {/if}
</section>
