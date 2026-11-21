<script lang="ts">
  import { Bike, Power, Star, Trophy, WifiOff, MapPin, AlertTriangle } from "lucide-svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { formatNumber, formatPrice, i18n } from "$lib/i18n/index.svelte.js";
  import { vehicleLabel } from "../_lib/rider-format";
  import type { DriverProfile, EarningsSummary } from "../_lib/types";

  interface Props {
    driverProfile: DriverProfile | null;
    isOnline: boolean;
    loading: boolean;
    toggleDuty: (...args: any[]) => any;
    togglingDuty: boolean;
    earnings: EarningsSummary | null;
    locationSource?: 'gps_live' | 'gps_stale_zone' | 'gps_stale_no_zone' | 'unknown';
  }

  let { driverProfile, isOnline, loading, toggleDuty, togglingDuty, earnings, locationSource = 'unknown' }: Props = $props();

  const name = $derived(auth.user?.full_name || driverProfile?.name || (i18n.isBangla ? 'রাইডার' : 'Rider'));
  const todayEarnings = $derived(earnings ? Math.round(earnings.today_earnings / 100) : 0);
  const todayDeliveries = $derived(earnings?.today_deliveries ?? 0);
  const bn = $derived(i18n.isBangla);
</script>

{#if !isOnline}
  <div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
    <div class="bg-slate-50/60 px-5 pt-5 pb-4 flex items-center gap-4 border-b border-slate-100">
      <div class="w-12 h-12 rounded-2xl bg-slate-200 flex items-center justify-center shrink-0">
        <Bike class="w-6 h-6 text-slate-400" />
      </div>
      <div class="min-w-0">
        <div class="flex items-center gap-2 flex-wrap">
          <span class="text-sm font-black text-slate-900 truncate">{name}</span>
          {#if (driverProfile?.rating_avg ?? 0) >= 4.8}
            <span class="text-[10px] font-bold bg-amber-100 text-amber-700 border border-amber-200 px-1.5 py-0.5 rounded-full inline-flex items-center gap-0.5">
              <Trophy class="w-2.5 h-2.5" /> {bn ? 'টপ রাইডার' : 'Top Rider'}
            </span>
          {/if}
        </div>
        <div class="flex items-center gap-2 mt-0.5 flex-wrap">
          {#if driverProfile?.vehicle_type}
            <span class="text-[11px] text-slate-500">{vehicleLabel(driverProfile.vehicle_type)}</span>
            <span class="text-slate-300">·</span>
          {/if}
          {#if driverProfile?.rating_avg}
            <span class="text-[11px] text-amber-600 font-bold inline-flex items-center gap-0.5">
              <Star class="w-2.5 h-2.5 fill-amber-500 text-amber-500" />
              {formatNumber(driverProfile.rating_avg.toFixed(1))}
            </span>
            <span class="text-slate-300">·</span>
          {/if}
          <span class="text-[11px] text-slate-500">
            {formatNumber(driverProfile?.total_deliveries ?? 0)} {bn ? 'ডেলিভারি' : 'trips'}
          </span>
        </div>
      </div>
    </div>
    <div class="p-5 flex items-center justify-between gap-4">
      <div>
        <div class="flex items-center gap-1.5">
          <span class="w-2 h-2 rounded-full bg-slate-400 shrink-0"></span>
          <span class="text-xs font-bold text-slate-600">{bn ? 'অফলাইন — অর্ডার আসছে না' : 'Offline — not receiving orders'}</span>
        </div>
        <p class="text-[11px] text-slate-400 mt-0.5">{bn ? 'অনলাইন হলে কাছের অর্ডার পাবেন' : 'Go online to receive nearby orders'}</p>
      </div>
      <button
        type="button"
        onclick={toggleDuty}
        disabled={togglingDuty || loading}
        class="flex items-center gap-2 px-5 py-2.5 rounded-xl font-black text-sm bg-emerald-500 hover:bg-emerald-600 text-white transition-all shadow-sm shadow-emerald-500/20 cursor-pointer disabled:opacity-60 shrink-0"
      >
        <Power class="w-4 h-4" />
        {togglingDuty ? (bn ? 'অপেক্ষা...' : 'Please wait...') : (bn ? 'অনলাইন হন' : 'Go Online')}
      </button>
    </div>
  </div>
{:else}
  <div class="rounded-2xl border border-emerald-200 bg-emerald-50/40 shadow-xs">
    <div class="px-5 py-3.5 flex items-center justify-between gap-3">
      <div class="flex items-center gap-3 min-w-0">
        <div class="relative shrink-0">
          <div class="w-9 h-9 rounded-xl bg-emerald-500 flex items-center justify-center">
            <Bike class="w-4 h-4 text-white" />
          </div>
          <span class="absolute -top-0.5 -right-0.5 w-2.5 h-2.5 rounded-full bg-emerald-400 border-2 border-white animate-pulse"></span>
        </div>
        <div class="min-w-0">
          <div class="text-xs font-black text-slate-900 truncate">{name}</div>
          <div class="flex items-center gap-2 text-[11px]">
            {#if locationSource === 'gps_live'}
              <span class="text-emerald-700 font-semibold inline-flex items-center gap-1">
                <span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
                {bn ? 'GPS সক্রিয়' : 'GPS Live'}
              </span>
            {:else if locationSource === 'gps_stale_zone'}
              <a href="/rider/working-zone" class="text-amber-600 font-semibold inline-flex items-center gap-1 hover:underline">
                <MapPin class="w-3 h-3" />
                {bn ? 'Working Zone সক্রিয়' : 'Working Zone'}
              </a>
            {:else if locationSource === 'gps_stale_no_zone'}
              <a href="/rider/working-zone" class="text-rose-600 font-semibold inline-flex items-center gap-1 hover:underline">
                <AlertTriangle class="w-3 h-3" />
                {bn ? 'GPS দুর্বল — Zone সেট করুন' : 'GPS weak — Set Zone'}
              </a>
            {:else}
              <span class="text-emerald-700 font-semibold inline-flex items-center gap-1">
                <span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
                {bn ? 'GPS সক্রিয়' : 'GPS Active'}
              </span>
            {/if}
            {#if driverProfile?.rating_avg}
              <span class="text-slate-300">·</span>
              <span class="text-amber-600 font-bold inline-flex items-center gap-0.5">
                <Star class="w-2.5 h-2.5 fill-amber-500 text-amber-500" />
                {formatNumber(driverProfile.rating_avg.toFixed(1))}
              </span>
            {/if}
          </div>
        </div>
      </div>

      <div class="flex items-center gap-3 shrink-0">
        <div class="text-right hidden sm:block">
          <div class="text-sm font-black text-slate-900 font-mono">{formatPrice(todayEarnings)}</div>
          <div class="text-[10px] text-slate-400">{formatNumber(todayDeliveries)} {bn ? 'ট্রিপ আজ' : 'trips today'}</div>
        </div>
        <button
          type="button"
          onclick={toggleDuty}
          disabled={togglingDuty}
          class="flex items-center gap-1.5 px-3.5 py-2 rounded-xl font-bold text-xs bg-white border border-slate-200 hover:bg-slate-50 text-slate-700 transition-all shadow-xs cursor-pointer disabled:opacity-60"
        >
          <WifiOff class="w-3.5 h-3.5" />
          {bn ? 'Offline হন' : 'Go Offline'}
        </button>
      </div>
    </div>
  </div>
{/if}
