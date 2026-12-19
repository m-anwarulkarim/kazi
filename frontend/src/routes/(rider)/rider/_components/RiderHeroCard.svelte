<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { Bike, Power, Star, Trophy, WifiOff, MapPin, AlertTriangle, Globe2 } from "lucide-svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { managedRider } from "$lib/stores/managed-rider.svelte";
  import { formatNumber, formatPrice, i18n } from "$lib/i18n/index.svelte.js";
  import { vehicleLabel } from "../_lib/rider-format";
  import { country } from "$lib/stores/country.svelte";
  import { RIDER_HERO_BANNER, riderAvatarUrl } from "$lib/utils/brand-media";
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

  const name = $derived(managedRider.active?.name || driverProfile?.name || auth.user?.full_name || (t('ord_rider_assigned_label')));
  const todayEarnings = $derived(earnings ? Math.round(earnings.today_earnings / 100) : 0);
  const todayDeliveries = $derived(earnings?.today_deliveries ?? 0);
  const bn = $derived(i18n.isBangla);
  const zoneLabel = $derived(driverProfile?.zone_name || (driverProfile?.zone_id ? "Zone assigned" : null));
  const avatarSrc = $derived(riderAvatarUrl(auth.user?.avatar_url, managedRider.active?.id || driverProfile?.id || name));
</script>

{#if !isOnline}
  <div class="rounded-2xl border border-border bg-background shadow-xs overflow-hidden">
    <div class="relative h-24 w-full overflow-hidden bg-slate-900">
      <img
        src={RIDER_HERO_BANNER}
        alt="KAZI Rider Fleet"
        class="w-full h-full object-cover opacity-85"
      />
      <div class="absolute inset-0 bg-gradient-to-t from-slate-950/90 via-slate-950/40 to-transparent"></div>
      <div class="absolute bottom-2.5 left-4 right-4 flex items-center justify-between gap-2">
        <span class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-background/15 backdrop-blur-md text-white text-[10px] font-bold tracking-wide">
          KAZI FLEET PARTNER
        </span>
        {#if zoneLabel}
          <span class="text-[10px] font-bold text-emerald-300 truncate">{zoneLabel}</span>
        {/if}
      </div>
    </div>
    <div class="bg-muted/60 px-5 pt-4 pb-4 flex items-center gap-4 border-b border-border">
      <img
        src={avatarSrc}
        alt={name}
        class="w-12 h-12 rounded-2xl object-cover border-2 border-white shadow-sm shrink-0 bg-slate-200"
      />
      <div class="min-w-0">
        <div class="flex items-center gap-2 flex-wrap">
          <span class="text-sm font-black text-foreground truncate">{name}</span>
          {#if (driverProfile?.rating_avg ?? 0) >= 4.8}
            <span class="text-[10px] font-bold bg-amber-100 text-amber-700 border border-amber-200 px-1.5 py-0.5 rounded-full inline-flex items-center gap-0.5">
              <Trophy class="w-2.5 h-2.5" /> {t('top_rider')}
            </span>
          {/if}
        </div>
        <div class="flex items-center gap-2 mt-0.5 flex-wrap">
          {#if driverProfile?.vehicle_type}
            <span class="text-[11px] text-muted-foreground">{vehicleLabel(driverProfile.vehicle_type)}</span>
            <span class="text-muted-foreground/70">·</span>
          {/if}
          {#if driverProfile?.rating_avg}
            <span class="text-[11px] text-amber-600 font-bold inline-flex items-center gap-0.5">
              <Star class="w-2.5 h-2.5 fill-amber-500 text-amber-500" />
              {formatNumber(driverProfile.rating_avg.toFixed(1))}
            </span>
            <span class="text-muted-foreground/70">·</span>
          {/if}
          <span class="text-[11px] text-muted-foreground">
            {formatNumber(driverProfile?.total_deliveries ?? 0)} {t('trips_141')}
          </span>
          <span class="text-muted-foreground/70">·</span>
          <span class="text-[11px] text-muted-foreground inline-flex items-center gap-1">
            <Globe2 class="w-2.5 h-2.5" />
            {country.current?.name ?? driverProfile?.country_code ?? '—'}{zoneLabel ? ` · ${zoneLabel}` : ''}
          </span>
        </div>
      </div>
    </div>
    <div class="p-5 flex items-center justify-between gap-4">
      <div>
        <div class="flex items-center gap-1.5">
          <span class="w-2 h-2 rounded-full bg-slate-400 shrink-0"></span>
          <span class="text-xs font-bold text-muted-foreground">{t('offline_not_receiving_orders')}</span>
        </div>
        <p class="text-[11px] text-muted-foreground mt-0.5">{t('go_online_to_receive_nearby_orders')}</p>
      </div>
      <button
        type="button"
        onclick={toggleDuty}
        disabled={togglingDuty || loading}
        class="flex items-center gap-2 px-5 py-2.5 rounded-xl font-black text-sm bg-emerald-500 hover:bg-emerald-600 text-white transition-all shadow-sm shadow-emerald-500/20 cursor-pointer disabled:opacity-60 shrink-0"
      >
        <Power class="w-4 h-4" />
        {togglingDuty ? (t('please_wait')) : (t('go_online'))}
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
          <div class="text-xs font-black text-foreground truncate">{name}</div>
          <div class="flex items-center gap-2 text-[11px]">
            {#if locationSource === 'gps_live'}
              <span class="text-emerald-700 font-semibold inline-flex items-center gap-1">
                <span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
                {t('gps_live')}
              </span>
            {:else if locationSource === 'gps_stale_zone'}
              <a href="/rider/working-zone" class="text-amber-600 font-semibold inline-flex items-center gap-1 hover:underline">
                <MapPin class="w-3 h-3" />
                {t('working_zone')}
              </a>
            {:else if locationSource === 'gps_stale_no_zone'}
              <a href="/rider/working-zone" class="text-rose-600 font-semibold inline-flex items-center gap-1 hover:underline">
                <AlertTriangle class="w-3 h-3" />
                {t('gps_weak_set_zone')}
              </a>
            {:else}
              <span class="text-emerald-700 font-semibold inline-flex items-center gap-1">
                <span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
                {t('gps_active')}
              </span>
            {/if}
            {#if driverProfile?.rating_avg}
              <span class="text-muted-foreground/70">·</span>
              <span class="text-amber-600 font-bold inline-flex items-center gap-0.5">
                <Star class="w-2.5 h-2.5 fill-amber-500 text-amber-500" />
                {formatNumber(driverProfile.rating_avg.toFixed(1))}
              </span>
            {/if}
            <span class="text-muted-foreground/70">·</span>
            <span class="text-muted-foreground font-semibold inline-flex items-center gap-1">
              <Globe2 class="w-2.5 h-2.5" />
              {country.current?.name ?? driverProfile?.country_code ?? '—'}{zoneLabel ? ` · ${zoneLabel}` : ''}
            </span>
          </div>
        </div>
      </div>

      <div class="flex items-center gap-3 shrink-0">
        <div class="text-right hidden sm:block">
          <div class="text-sm font-black text-foreground font-mono">{formatPrice(todayEarnings)}</div>
          <div class="text-[10px] text-muted-foreground">{formatNumber(todayDeliveries)} {t('trips_today')}</div>
        </div>
        <button
          type="button"
          onclick={toggleDuty}
          disabled={togglingDuty}
          class="flex items-center gap-1.5 px-3.5 py-2 rounded-xl font-bold text-xs bg-background border border-border hover:bg-muted text-foreground transition-all shadow-xs cursor-pointer disabled:opacity-60"
        >
          <WifiOff class="w-3.5 h-3.5" />
          {t('go_offline')}
        </button>
      </div>
    </div>
  </div>
{/if}
