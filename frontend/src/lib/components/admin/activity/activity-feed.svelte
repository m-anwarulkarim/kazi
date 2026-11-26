<script lang="ts">
  import { Activity, ChevronRight, FileText, Phone, ShieldCheck, ShoppingBag, Truck } from "lucide-svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import { i18n, t, formatNumber } from "$lib/i18n/index.svelte.js";
  import GlassPanel from "../viz/glass-panel.svelte";
  import { entityColor, entityHref, groupByDay } from "./activity-metrics";
  import { absoluteTime, relativeTime, safeBadgeClass } from "./activity-format";
  import type { ActivityLog } from "./activity-types";

  interface Props {
    items: ActivityLog[];
    total: number;
    title: string;
    loading: boolean;
    failed: boolean;
    hasMore: boolean;
    loadingMore: boolean;
    onMore: () => void;
    onRetry: () => void;
  }
  let { items, total, title, loading, failed, hasMore, loadingMore, onMore, onRetry }: Props = $props();

  const icon = (type: string) => {
    switch ((type || "").toUpperCase()) {
      case "ORDER": return ShoppingBag;
      case "COURIER": return Truck;
      case "SECURITY":
      case "BOT_POLICY": return ShieldCheck;
      case "CALL": return Phone;
      default: return FileText;
    }
  };
  const groups = $derived(groupByDay(items));
  const dayFmt = $derived(new Intl.DateTimeFormat(i18n.locale, { weekday: "long", day: "numeric", month: "long" }));
  const heading = (g: (typeof groups)[number]) => (g.bucket === "today" ? t("today") : g.bucket === "yesterday" ? t("yesterday") : dayFmt.format(g.date));
</script>

<GlassPanel {title} subtitle={`${formatNumber(total)} ${t("act_records")}`} bodyClass="p-0">
  {#if loading && items.length === 0}
    <ul class="divide-y divide-slate-100" aria-busy="true">
      {#each Array(5) as _, i (i)}
        <li class="flex items-start gap-3 p-5"><div class="kz-skel h-10 w-10 rounded-xl"></div><div class="flex-1 space-y-2"><div class="kz-skel h-3.5 w-1/3"></div><div class="kz-skel h-3 w-2/3"></div></div></li>
      {/each}
    </ul>
  {:else if failed && items.length === 0}
    <div class="px-6 py-12 text-center">
      <p class="text-sm font-semibold text-slate-700">{t("failed_to_load_activity_data")}</p>
      <Button variant="outline" size="sm" class="mt-3 rounded-lg" onclick={onRetry}>{t("dash_retry")}</Button>
    </div>
  {:else if items.length === 0}
    <div class="px-6 py-14 text-center">
      <div class="mx-auto mb-3 grid h-12 w-12 place-items-center rounded-2xl bg-slate-100 text-slate-400"><Activity class="h-6 w-6" /></div>
      <h3 class="text-sm font-bold text-slate-700">{t("no_activity_logs_recorded")}</h3>
      <p class="mt-1 text-xs text-slate-500">{t("act_empty_hint")}</p>
    </div>
  {:else}
    {#each groups as g (g.key)}
      <div class="border-b border-slate-100 bg-slate-50/60 px-5 py-2 text-[11px] font-bold uppercase tracking-wider text-slate-500 sm:px-6">{heading(g)}</div>
      <ul class="divide-y divide-slate-100">
        {#each g.items as item (item.id)}
          {@const Icon = icon(item.entity_type)}
          <li>
            <a href={entityHref(item)} class="group flex items-start gap-3.5 px-5 py-4 transition-colors hover:bg-slate-50/70 sm:px-6">
              <span class="grid h-10 w-10 shrink-0 place-items-center rounded-xl" style="background: color-mix(in srgb, {entityColor(item.entity_type)} 16%, transparent); color: {entityColor(item.entity_type)}"><Icon class="h-[18px] w-[18px]" /></span>
              <span class="min-w-0 flex-1">
                <span class="flex flex-wrap items-center gap-2">
                  <span class="text-sm font-bold text-slate-900">{item.action}</span>
                  {#if item.badge}<span class="rounded-full border px-2 py-0.5 text-[10px] font-bold {safeBadgeClass(item.badge_color)}">{item.badge}</span>{/if}
                </span>
                <span class="mt-0.5 block break-words text-xs text-slate-600">{item.details}</span>
                <span class="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-[11px] text-slate-500">
                  <span class="font-semibold text-slate-600">{item.user_name}</span>
                  <time datetime={item.created_at} title={absoluteTime(item.created_at)}>{relativeTime(item.created_at)}</time>
                  {#if item.ip_address}<span class="font-mono text-[10px]">{item.ip_address}</span>{/if}
                </span>
              </span>
              <ChevronRight class="mt-2.5 h-4 w-4 shrink-0 text-slate-300 transition-transform group-hover:translate-x-0.5 group-hover:text-slate-500" />
            </a>
          </li>
        {/each}
      </ul>
    {/each}
    {#if hasMore}
      <div class="p-4 text-center">
        <Button variant="outline" class="rounded-xl text-xs" onclick={onMore} disabled={loadingMore}>{loadingMore ? t("loading") : t("act_load_more")}</Button>
      </div>
    {/if}
  {/if}
</GlassPanel>
