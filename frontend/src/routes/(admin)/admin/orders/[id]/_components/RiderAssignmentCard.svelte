<script lang="ts">
  import {
    Bike,
    ExternalLink,
    Lock,
    Phone,
    Star,
    UserCheck,
  } from "lucide-svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import {
    Card,
    CardContent,
    CardHeader,
    CardTitle,
  } from "$lib/components/ui/card/index.js";
  import { formatNumber, i18n, t } from "$lib/i18n/index.svelte.js";
  import type { FleetDriverOption, OrderDetail } from "../_lib/types";

  interface Props {
    assignKaziRider: (...args: any[]) => any;
    assigningRider: boolean;
    copyToClipboard: (...args: any[]) => any;
    fleetDrivers: FleetDriverOption[];
    isLocked: any;
    order: OrderDetail;
    selectedRiderId: string;
    onRequestAssignRider?: () => void;
  }

  let {
    assignKaziRider,
    assigningRider,
    copyToClipboard,
    fleetDrivers,
    isLocked,
    order,
    selectedRiderId = $bindable(),
    onRequestAssignRider,
  }: Props = $props();

  function handleAssignClick() {
    if (onRequestAssignRider) {
      onRequestAssignRider();
    } else {
      assignKaziRider();
    }
  }

  /** API messages are "English | বাংলা" — show the half matching the UI language. */
  function pickLang(msg?: string | null): string {
    if (!msg) return "";
    const parts = msg.split(" | ");
    if (parts.length < 2) return msg;
    return i18n.isBangla ? parts[parts.length - 1].trim() : parts[0].trim();
  }
</script>

<!-- 3. In-House KAZI Rider Assignment Card -->
<Card
  class="rounded-2xl border-emerald-200/80 shadow-xs bg-white text-slate-900"
>
  <CardHeader class="p-5 border-b border-slate-100">
    <CardTitle
      class="text-sm font-bold text-slate-900 flex items-center justify-between gap-2"
    >
      <span class="flex items-center gap-2">
        <Bike class="w-4 h-4 text-emerald-600" />
        <span>{t("ord_detail_rider_title")}</span>
      </span>
      <a
        href="/admin/dispatch"
        class="text-[11px] font-bold text-[#5B4DFF] hover:underline whitespace-nowrap"
      >
        {t("ord_detail_dispatch_board")} →
      </a>
    </CardTitle>
    <p class="text-xs text-slate-500 mt-0.5">
      {t("ord_detail_rider_sub")}
    </p>
  </CardHeader>
  <CardContent class="p-5 space-y-3.5">
    {#if order.driver}
      <!-- Assigned Rider Summary Card -->
      <div
        class="p-3.5 rounded-xl bg-emerald-50/80 border border-emerald-200 space-y-2"
      >
        <div class="flex items-center justify-between gap-2">
          <span
            class="text-[11px] font-bold text-emerald-800 uppercase tracking-wide flex items-center gap-1.5"
          >
            <UserCheck class="w-3.5 h-3.5 text-emerald-600" />
            <span>{t("ord_detail_assigned_rider")}</span>
          </span>
          <a
            href="/admin/fleet/live-map"
            class="text-[11px] font-bold text-emerald-700 hover:text-emerald-900 hover:underline flex items-center gap-1"
          >
            <span>{t("ord_detail_live_map")}</span>
            <ExternalLink class="w-3 h-3" />
          </a>
        </div>

        <div class="flex items-center justify-between gap-2">
          <div class="font-bold text-sm text-slate-900">
            {order.driver.full_name || "KAZI Rider"}
          </div>
          {#if order.driver.rating_avg}
            <span
              class="inline-flex items-center gap-0.5 text-[11px] font-bold text-amber-600 bg-white px-2 py-0.5 rounded-full border border-amber-200"
            >
              <Star class="w-3 h-3 fill-amber-500 text-amber-500" />
              {formatNumber(Number(order.driver.rating_avg).toFixed(1))}
            </span>
          {/if}
        </div>

        {#if order.driver.phone}
          <div class="text-xs text-slate-600 flex items-center gap-1.5">
            <Phone class="w-3.5 h-3.5 text-emerald-600" />
            <span>{order.driver.phone}</span>
            <button
              type="button"
              onclick={() =>
                copyToClipboard(
                  order?.driver?.phone || "",
                  t("ord_detail_assigned_rider"),
                )}
              class="text-[#5B4DFF] hover:underline text-[11px] font-medium ml-1"
            >
              {t("ord_detail_copy")}
            </button>
          </div>
        {/if}

        {#if order.driver.vehicle_type || order.driver.vehicle_number}
          <div class="text-[11px] text-slate-500 flex items-center gap-1.5">
            <Bike class="w-3.5 h-3.5 text-slate-400" />
            <span class="capitalize">{order.driver.vehicle_type || "bike"}</span
            >
            {#if order.driver.vehicle_number}
              <span>·</span>
              <span class="font-mono font-semibold text-slate-700">
                {order.driver.vehicle_number}
              </span>
            {/if}
          </div>
        {/if}
      </div>
    {/if}

    {#if isLocked}
      <div
        class="p-3.5 rounded-xl bg-slate-50 border border-slate-200 text-slate-600 text-xs flex items-start gap-2.5"
      >
        <Lock class="w-4 h-4 text-slate-400 shrink-0 mt-0.5" />
        <span>{t("ord_detail_locked_notice")}</span>
      </div>
    {:else}
      <select
        bind:value={selectedRiderId}
        aria-label={t("ord_detail_select_rider")}
        class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-slate-50 text-xs font-medium text-slate-800 focus:ring-2 focus:ring-emerald-500 focus:outline-none"
      >
        <option value="">{t("ord_detail_select_rider")}</option>
        {#each fleetDrivers as drv (drv.id)}
          {@const load = drv.active_total ?? 0}
          {@const maxCap = drv.max_capacity ?? 3}
          {@const avail = drv.available_capacity ?? Math.max(0, maxCap - load)}
          {@const capText = i18n.isBangla
            ? `[ক্যাপাসিটি: ${formatNumber(load)}/${formatNumber(maxCap)}${avail > 0 ? ` · ${formatNumber(avail)}টি খালি` : " · ফুল"}]`
            : `[Cap: ${load}/${maxCap}${avail > 0 ? ` · ${avail} free` : " · full"}]`}
          <option value={drv.id} disabled={drv.assignable === false}>
            {drv.status === "online"
              ? "● [Online]"
              : drv.status === "busy"
                ? "● [Busy]"
                : "○ [Offline]"}
            {drv.full_name || drv.user?.full_name || "KAZI Rider"}
            ({drv.vehicle_type || "bike"}{drv.vehicle_number
              ? " · " + drv.vehicle_number
              : ""}) · {capText} · Rating {formatNumber(
              Number(drv.rating_avg || 5).toFixed(1),
            )}{typeof drv.distance_km === "number"
              ? ` · ${formatNumber(drv.distance_km.toFixed(1))} km`
              : ""}{drv.assignable === false && drv.unassignable_reason
              ? " — " + pickLang(drv.unassignable_reason)
              : ""}
          </option>
        {/each}
      </select>
      <Button
        class="w-full bg-emerald-600 hover:bg-emerald-700 text-white rounded-xl text-xs h-10 font-bold cursor-pointer"
        onclick={handleAssignClick}
        disabled={assigningRider || !selectedRiderId}
      >
        <UserCheck class="w-4 h-4 mr-1.5" />
        <span>
          {assigningRider
            ? t("ord_detail_assigning")
            : t("ord_detail_assign_rider_btn")}
        </span>
      </Button>
    {/if}
  </CardContent>
</Card>
