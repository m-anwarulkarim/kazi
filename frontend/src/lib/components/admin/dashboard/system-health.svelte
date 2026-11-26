<script lang="ts">
  import { Truck, ShieldCheck, Users } from "lucide-svelte";
  import { t, formatNumber } from "$lib/i18n/index.svelte.js";
  import type { CourierBanner, SecuritySnapshot } from "./dashboard-types";

  interface Props {
    courier?: CourierBanner;
    security: SecuritySnapshot | null;
    visitors: number | null;
  }
  let { courier, security, visitors }: Props = $props();

  type State = "ok" | "warn" | "down" | "unknown";
  const courierState = $derived<State>(!courier ? "unknown" : courier.api_connected === false ? "down" : "ok");
  const secState = $derived<State>(!security ? "unknown" : /down|error|fail/i.test(security.waf) ? "warn" : "ok");
  const dot: Record<State, string> = { ok: "bg-emerald-500", warn: "bg-amber-500", down: "bg-rose-500", unknown: "bg-slate-400" };
  const word = (s: State) => (s === "ok" ? t("dash_h_ok") : s === "unknown" ? t("dash_unavailable") : t("dash_h_down"));
</script>

<div class="kz-panel grid grid-cols-1 sm:grid-cols-3 divide-y sm:divide-y-0 sm:divide-x divide-slate-200/70 rounded-2xl border border-slate-200/80 bg-white shadow-xs" aria-label={t("dash_system_health")}>
  <a href="/admin/courier-hub" class="flex items-center gap-3 p-4 hover:bg-slate-50/60 transition-colors rounded-t-2xl sm:rounded-l-2xl sm:rounded-tr-none">
    <span class="kz-tile-icon kz-tone-cyan w-10 h-10 rounded-xl grid place-items-center text-white"><Truck class="w-5 h-5" /></span>
    <div class="min-w-0">
      <div class="text-[11px] font-semibold uppercase tracking-wider text-slate-500">{t("dash_h_courier")}</div>
      <div class="flex items-center gap-2 text-sm font-bold text-slate-900"><span class="w-2 h-2 rounded-full {dot[courierState]} {courierState === 'ok' ? 'kz-live-dot' : ''}"></span>{word(courierState)}</div>
    </div>
  </a>
  <a href="/admin/security/fraud" class="flex items-center gap-3 p-4 hover:bg-slate-50/60 transition-colors">
    <span class="kz-tile-icon kz-tone-emerald w-10 h-10 rounded-xl grid place-items-center text-white"><ShieldCheck class="w-5 h-5" /></span>
    <div class="min-w-0">
      <div class="text-[11px] font-semibold uppercase tracking-wider text-slate-500">{t("dash_h_security")}</div>
      <div class="flex items-center gap-2 text-sm font-bold text-slate-900"><span class="w-2 h-2 rounded-full {dot[secState]}"></span>{word(secState)}
        {#if security}<span class="text-[11px] font-medium text-slate-500">· {formatNumber(security.threatsToday)} {t("dash_h_threats")}</span>{/if}
      </div>
    </div>
  </a>
  <a href="/admin/visitors" class="flex items-center gap-3 p-4 hover:bg-slate-50/60 transition-colors rounded-b-2xl sm:rounded-r-2xl sm:rounded-bl-none">
    <span class="kz-tile-icon kz-tone-violet w-10 h-10 rounded-xl grid place-items-center text-white"><Users class="w-5 h-5" /></span>
    <div class="min-w-0">
      <div class="text-[11px] font-semibold uppercase tracking-wider text-slate-500">{t("dash_h_visitors")}</div>
      <div class="text-sm font-bold tabular-nums text-slate-900">{visitors === null ? "—" : formatNumber(visitors)} <span class="text-[11px] font-medium text-slate-500">{t("dash_h_visitors_now")}</span></div>
    </div>
  </a>
</div>
