<script lang="ts">
  import { Eye, EyeOff, ShieldBan, ShieldCheck, Smartphone, Monitor, Tablet } from "lucide-svelte";
  import { t, formatNumber } from "$lib/i18n/index.svelte.js";
  import { relativeTime, absoluteTime } from "../activity/activity-format";
  import { maskIp } from "./visitors-metrics";
  import type { VisitorEvent } from "./visitors-types";

  interface Props {
    rows: VisitorEvent[];
    total: number;
    loading: boolean;
    failed: boolean;
    hasMore: boolean;
    loadingMore: boolean;
    busyIp: string | null;
    onToggleBlock: (v: VisitorEvent) => void;
    onLoadMore: () => void;
    onRetry: () => void;
  }
  let { rows, total, loading, failed, hasMore, loadingMore, busyIp, onToggleBlock, onLoadMore, onRetry }: Props = $props();

  let revealed = $state<Record<string, boolean>>({});
  const icon = (d: string) => (d?.toLowerCase() === "mobile" ? Smartphone : d?.toLowerCase() === "tablet" ? Tablet : Monitor);
</script>

{#if loading && rows.length === 0}
  <div class="space-y-2 p-5">{#each [0, 1, 2, 3, 4] as i (i)}<div class="kz-skel h-11 rounded-xl"></div>{/each}</div>
{:else if failed && rows.length === 0}
  <div class="p-8 text-center text-sm text-slate-600">
    {t("failed_to_load_visitor_analytics")}
    <button type="button" class="ml-2 cursor-pointer font-semibold text-[#5B4DFF] hover:underline" onclick={onRetry}>{t("refresh")}</button>
  </div>
{:else if rows.length === 0}
  <div class="p-10 text-center">
    <p class="text-sm font-semibold text-slate-700">{t("no_visitor_logs_recorded_yet")}</p>
    <p class="mt-1 text-xs text-slate-500">{t("real_visitor_sessions_will_appear_here_automatical")}</p>
  </div>
{:else}
  <div class="overflow-x-auto">
    <table class="w-full min-w-[720px] text-left text-xs">
      <thead>
        <tr class="border-b border-slate-200/70 text-[11px] uppercase tracking-wider text-slate-500">
          <th class="px-5 py-3 font-semibold">{t("time")}</th>
          <th class="px-3 py-3 font-semibold">{t("page_event")}</th>
          <th class="px-3 py-3 font-semibold">{t("ip_address")}</th>
          <th class="px-3 py-3 font-semibold">{t("device_browser")}</th>
          <th class="px-3 py-3 font-semibold">{t("location")}</th>
          <th class="px-3 py-3 font-semibold">{t("source")}</th>
          <th class="px-5 py-3 text-right font-semibold">{t("waf_action")}</th>
        </tr>
      </thead>
      <tbody class="divide-y divide-slate-200/50">
        {#each rows as v (v.id)}
          {@const Icon = icon(v.device_type)}
          <tr class="transition-colors hover:bg-slate-50/70">
            <td class="whitespace-nowrap px-5 py-3 text-slate-600" title={absoluteTime(v.created_at)}>{relativeTime(v.created_at)}</td>
            <td class="max-w-[220px] px-3 py-3">
              <p class="truncate font-semibold text-slate-800" title={v.path_url}>{v.path_name || v.path_url}</p>
              <p class="truncate text-[11px] text-slate-500">{v.path_url}</p>
            </td>
            <td class="whitespace-nowrap px-3 py-3 font-mono text-slate-700">
              <span class="inline-flex items-center gap-1.5">
                {revealed[v.id] ? v.ip_address : maskIp(v.ip_address)}
                <button type="button" class="cursor-pointer text-slate-400 hover:text-slate-700" onclick={() => (revealed[v.id] = !revealed[v.id])} aria-label={revealed[v.id] ? t("vis_hide_ip") : t("vis_show_ip")} aria-pressed={!!revealed[v.id]}>
                  {#if revealed[v.id]}<EyeOff class="h-3.5 w-3.5" />{:else}<Eye class="h-3.5 w-3.5" />{/if}
                </button>
              </span>
            </td>
            <td class="px-3 py-3 text-slate-700"><span class="inline-flex items-center gap-1.5"><Icon class="h-3.5 w-3.5 text-slate-400" />{v.browser || "—"}{v.os ? ` · ${v.os}` : ""}</span></td>
            <td class="px-3 py-3 text-slate-700">{v.location || "—"}</td>
            <td class="px-3 py-3 text-slate-700">{v.traffic_source || t("vis_direct")}</td>
            <td class="px-5 py-3 text-right">
              <button type="button" disabled={busyIp === v.ip_address} onclick={() => onToggleBlock(v)}
                class="inline-flex cursor-pointer items-center gap-1 rounded-lg border px-2.5 py-1 text-[11px] font-semibold transition-colors disabled:opacity-50 {v.is_blocked ? 'border-emerald-200 bg-emerald-50 text-emerald-700 hover:bg-emerald-100' : 'border-rose-200 bg-rose-50 text-rose-700 hover:bg-rose-100'}">
                {#if v.is_blocked}<ShieldCheck class="h-3.5 w-3.5" />{t("unblock")}{:else}<ShieldBan class="h-3.5 w-3.5" />{t("block_ip")}{/if}
              </button>
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
  <div class="flex items-center justify-between gap-3 border-t border-slate-200/60 px-5 py-3 text-xs text-slate-500">
    <span>{t("vis_showing", { shown: formatNumber(rows.length), total: formatNumber(total) })}</span>
    {#if hasMore}
      <button type="button" disabled={loadingMore} onclick={onLoadMore} class="kz-glass-btn cursor-pointer rounded-xl border border-slate-200 bg-white px-3 py-1.5 font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-50">{loadingMore ? t("loading_visitor_logs") : t("vis_load_more")}</button>
    {/if}
  </div>
{/if}
