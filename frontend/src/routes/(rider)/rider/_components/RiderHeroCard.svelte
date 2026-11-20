<script lang="ts">
  import { Bike, Power, Star, Trophy } from "lucide-svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { formatNumber, t } from "$lib/i18n/index.svelte.js";
  import { vehicleLabel } from "../_lib/rider-format";
  import type { DriverProfile } from "../_lib/types";

  interface Props {
    driverProfile: DriverProfile | null;
    isOnline: boolean;
    loading: boolean;
    toggleDuty: (...args: any[]) => any;
    togglingDuty: boolean;
  }

  let {
    driverProfile,
    isOnline,
    loading,
    toggleDuty,
    togglingDuty,
  }: Props = $props();
</script>

	<!-- ═══════════════════════════════════════════════════════════════ -->
	<!-- 1. RIDER HERO CARD — profile + online/offline toggle           -->
	<!-- ═══════════════════════════════════════════════════════════════ -->
	<div class="rounded-2xl border overflow-hidden {isOnline ? 'border-emerald-200 bg-emerald-50/40' : 'border-slate-200/80 bg-white'} shadow-xs transition-all">
		<div class="p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
			<!-- Profile info -->
			<div class="flex items-center gap-4">
				<div class="w-14 h-14 rounded-2xl {isOnline ? 'bg-emerald-500' : 'bg-slate-200'} flex items-center justify-center shrink-0 transition-colors shadow-sm">
					<Bike class="w-7 h-7 {isOnline ? 'text-white' : 'text-slate-500'}" />
				</div>
				<div>
					<div class="flex items-center gap-2">
						<h1 class="text-sm font-black text-slate-900">{auth.user?.full_name || driverProfile?.name || t('rider_dashboard')}</h1>
						{#if (driverProfile?.rating_avg ?? 0) >= 4.8}
							<span class="text-[10px] font-bold bg-amber-100 text-amber-700 border border-amber-200 px-1.5 py-0.5 rounded-full inline-flex items-center gap-0.5">
								<Trophy class="w-2.5 h-2.5" /> {t('top_rider')}
							</span>
						{/if}
					</div>
					<div class="flex items-center gap-2 mt-0.5 flex-wrap">
						{#if driverProfile?.vehicle_type}
							<span class="text-[11px] text-slate-500">{vehicleLabel(driverProfile.vehicle_type)}</span>
							<span class="text-slate-300">·</span>
						{/if}
						<span class="text-[11px] text-slate-500">{t('total_completed_deliveries', { count: formatNumber(driverProfile?.total_deliveries ?? 0) })}</span>
						{#if driverProfile?.rating_avg}
							<span class="text-slate-300">·</span>
							<span class="text-[11px] text-amber-600 font-bold flex items-center gap-0.5">
								<Star class="w-2.5 h-2.5 fill-amber-500 text-amber-500" />
								{formatNumber(driverProfile.rating_avg.toFixed(1))} {t('rating')}
							</span>
						{/if}
					</div>
					<div class="mt-1.5">
						<span class="text-[11px] font-semibold {isOnline ? 'text-emerald-700' : 'text-slate-400'}">
							{isOnline ? t('online_gps_active') : t('offline_requests_paused')}
						</span>
					</div>
				</div>
			</div>

			<!-- Toggle -->
			<div class="flex items-center gap-3 sm:flex-shrink-0">
				<div class="text-right hidden sm:block">
					<div class="text-xs font-bold {isOnline ? 'text-emerald-700' : 'text-slate-500'}">
						{isOnline ? t('orders_active') : t('orders_stopped')}
					</div>
					<div class="text-[11px] text-slate-400">{isOnline ? t('duty_online_msg') : t('duty_offline_msg')}</div>
				</div>
				<button
					type="button"
					onclick={toggleDuty}
					disabled={togglingDuty}
					class="flex items-center gap-2 px-4 py-2.5 rounded-xl font-bold text-sm transition-all shadow-sm cursor-pointer disabled:opacity-60 {isOnline
						? 'bg-emerald-500 hover:bg-emerald-600 text-white'
						: 'bg-slate-200 hover:bg-slate-300 text-slate-700'}"
				>
					<Power class="w-4 h-4" />
					{togglingDuty ? t('loading') : isOnline ? t('online') : t('offline')}
				</button>
			</div>
		</div>
	</div>
