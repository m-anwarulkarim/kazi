<script lang="ts">
  import {
    AlertTriangle,
    Bike,
    MapPin,
    Phone,
    RefreshCw,
    Star,
    UserCheck,
    X
  } from "lucide-svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import { formatNumber, i18n, t } from "$lib/i18n/index.svelte.js";
  import type { FleetDriverOption, OrderDetail } from "../_lib/types";

  interface Props {
    show: boolean;
    rider: FleetDriverOption | null;
    order: OrderDetail | null;
    assigningRider: boolean;
    onConfirm: (forceOffline?: boolean) => Promise<void> | void;
    onCancel: () => void;
  }

  let {
    show = $bindable(false),
    rider = null,
    order = null,
    assigningRider = false,
    onConfirm,
    onCancel
  }: Props = $props();

  let isOffline = $derived(Boolean(rider && rider.status !== "online" && rider.status !== "busy"));
  let riderName = $derived(
    rider?.full_name || rider?.user?.full_name || (i18n.isBangla ? "কাজী রাইডার" : "KAZI Rider")
  );
  let riderPhone = $derived(rider?.phone || rider?.user?.phone || "");
</script>

{#if show && rider}
  <div
    class="fixed inset-0 z-50 bg-slate-900/50 backdrop-blur-xs flex items-center justify-center p-4 animate-in fade-in duration-150"
    role="dialog"
    aria-modal="true"
    aria-labelledby="rider-modal-title"
  >
    <div
      class="bg-white rounded-2xl border border-slate-200 shadow-2xl max-w-md w-full overflow-hidden animate-in zoom-in-95 duration-150"
    >
      <!-- Modal Header -->
      <div class="px-6 py-4 border-b border-slate-100 flex items-center justify-between">
        <div class="flex items-center gap-2.5">
          <div class="w-8 h-8 rounded-xl bg-emerald-100 text-emerald-700 flex items-center justify-center">
            <UserCheck class="w-4 h-4" />
          </div>
          <div>
            <h2 id="rider-modal-title" class="text-sm font-bold text-slate-900">
              {i18n.isBangla ? "রাইডার অ্যাসাইন নিশ্চিতকরণ" : "Confirm Rider Assignment"}
            </h2>
            <p class="text-[11px] text-slate-400">
              #{order?.order_number || ""}
            </p>
          </div>
        </div>
        <button
          type="button"
          onclick={onCancel}
          disabled={assigningRider}
          class="text-slate-400 hover:text-slate-600 p-1.5 rounded-lg hover:bg-slate-100 transition-colors"
          aria-label={t("cancel")}
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <!-- Modal Body -->
      <div class="p-6 space-y-4">
        <!-- Selected Rider Card -->
        <div class="p-4 rounded-xl bg-emerald-50/70 border border-emerald-200/80 space-y-2.5">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold text-emerald-900 flex items-center gap-1.5">
              <Bike class="w-4 h-4 text-emerald-600" />
              <span>{riderName}</span>
            </span>

            <span
              class="inline-flex items-center gap-1 text-[11px] font-semibold px-2 py-0.5 rounded-full {rider.status === 'online'
                ? 'bg-emerald-100 text-emerald-800 border border-emerald-300'
                : rider.status === 'busy'
                  ? 'bg-amber-100 text-amber-800 border border-amber-300'
                  : 'bg-slate-200 text-slate-700 border border-slate-300'}"
            >
              <span class="w-2 h-2 rounded-full {rider.status === 'online' ? 'bg-emerald-500 ring-2 ring-emerald-200' : rider.status === 'busy' ? 'bg-amber-500 ring-2 ring-amber-200' : 'bg-slate-400 ring-2 ring-slate-200'}"></span>
              <span class="capitalize">{rider.status}</span>
            </span>
          </div>

          <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-600">
            {#if riderPhone}
              <span class="flex items-center gap-1">
                <Phone class="w-3 h-3 text-emerald-600" />
                <span>{riderPhone}</span>
              </span>
            {/if}

            <span class="flex items-center gap-1">
              <Star class="w-3 h-3 fill-amber-500 text-amber-500" />
              <span>{formatNumber(Number(rider.rating_avg || 5).toFixed(1))}</span>
            </span>

            {#if rider.vehicle_type || rider.vehicle_number}
              <span class="text-slate-500 font-mono text-[11px]">
                {rider.vehicle_type || "bike"}{rider.vehicle_number ? ` · ${rider.vehicle_number}` : ""}
              </span>
            {/if}

            {#if typeof rider.distance_km === "number"}
              <span class="text-emerald-700 font-medium text-[11px]">
                ~{formatNumber(rider.distance_km.toFixed(1))} km away
              </span>
            {/if}

            <span class="inline-flex items-center gap-1 text-[11px] font-semibold px-2 py-0.5 rounded-md bg-white border border-slate-200">
              <span class="text-slate-500">{i18n.isBangla ? "ক্যাপাসিটি:" : "Capacity:"}</span>
              <span class={(rider.available_capacity ?? (3 - (rider.active_total ?? 0))) <= 0 ? "text-purple-600 font-bold" : "text-emerald-700 font-bold"}>
                {formatNumber(rider.active_total ?? 0)}/{formatNumber(rider.max_capacity ?? 3)}
                {(rider.available_capacity ?? (3 - (rider.active_total ?? 0))) > 0
                  ? ` (${formatNumber(rider.available_capacity ?? (3 - (rider.active_total ?? 0)))}টি স্লট বাকি)`
                  : ` (${i18n.isBangla ? "ফুল" : "Full"})`}
              </span>
            </span>
          </div>
        </div>

        <!-- Destination Details -->
        {#if order?.delivery_address}
          <div class="p-3 rounded-xl bg-slate-50 border border-slate-100 text-xs text-slate-600 flex items-start gap-2">
            <MapPin class="w-4 h-4 text-rose-500 shrink-0 mt-0.5" />
            <div class="space-y-0.5">
              <span class="text-[10px] uppercase font-bold text-slate-400 block tracking-wider">
                {i18n.isBangla ? "ডেলিভারি ঠিকানা" : "Delivery Address"}
              </span>
              <span class="text-slate-800 font-medium line-clamp-2">
                {order.delivery_address}
              </span>
            </div>
          </div>
        {/if}

        <!-- Offline Rider Warning -->
        {#if isOffline}
          <div class="p-3.5 rounded-xl bg-amber-50 border border-amber-200 text-amber-900 text-xs flex items-start gap-2">
            <AlertTriangle class="w-4 h-4 text-amber-600 shrink-0 mt-0.5" />
            <div class="leading-relaxed">
              <strong>{i18n.isBangla ? "সতর্কতা:" : "Warning:"}</strong>
              {i18n.isBangla
                ? " এই রাইডার বর্তমানে অফলাইনে আছেন। তিনি অ্যাপে তাৎক্ষণিক নোটিফিকেশন নাও পেতে পারেন। তবুও কি অ্যাসাইন করবেন?"
                : " This rider is currently offline and may not see the instant app notification. Do you want to force-assign anyway?"}
            </div>
          </div>
        {/if}

        <!-- Action Buttons -->
        <div class="flex items-center justify-end gap-2.5 pt-2">
          <Button
            variant="outline"
            class="rounded-xl border-slate-200 text-xs h-9 px-4 font-semibold hover:bg-slate-50"
            onclick={onCancel}
            disabled={assigningRider}
          >
            {t("cancel")}
          </Button>
          <Button
            class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs h-9 px-4 font-bold shadow-xs flex items-center gap-1.5"
            onclick={() => onConfirm(isOffline)}
            disabled={assigningRider}
          >
            {#if assigningRider}
              <RefreshCw class="w-3.5 h-3.5 animate-spin" />
              <span>{i18n.isBangla ? "অ্যাসাইন হচ্ছে..." : "Assigning..."}</span>
            {:else}
              <UserCheck class="w-3.5 h-3.5" />
              <span>{i18n.isBangla ? "হ্যাঁ, অ্যাসাইন করুন" : "Confirm Assignment"}</span>
            {/if}
          </Button>
        </div>
      </div>
    </div>
  </div>
{/if}
