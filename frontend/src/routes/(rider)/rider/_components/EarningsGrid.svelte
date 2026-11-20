<script lang="ts">
  import { CheckCircle2, Clock, Star, TrendingUp, Wallet } from "lucide-svelte";
  import { formatNumber, formatPrice, t } from "$lib/i18n/index.svelte.js";
  import type { DriverProfile, EarningsSummary } from "../_lib/types";

  interface Props {
    driverProfile: DriverProfile | null;
    earnings: EarningsSummary | null;
  }

  let {
    driverProfile,
    earnings = $bindable(),
  }: Props = $props();
</script>

	<!-- ═══════════════════════════════════════════════════════════════ -->
	<!-- 2. EARNINGS & STATS GRID                                        -->
	<!-- ═══════════════════════════════════════════════════════════════ -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
		<!-- Today earnings -->
		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">{t('today_revenue')}</span>
				<div class="w-7 h-7 rounded-lg bg-emerald-50 text-emerald-600 flex items-center justify-center">
					<Wallet class="w-3.5 h-3.5" />
				</div>
			</div>
			<div class="text-2xl font-black text-slate-900 font-mono">{formatPrice(earnings ? Math.round(earnings.today_earnings / 100) : 0)}</div>
			<div class="text-[11px] font-medium text-emerald-600 mt-1 flex items-center gap-1">
				<CheckCircle2 class="w-3 h-3" />
				<span>{t('completed_orders_count', { count: formatNumber(earnings?.today_deliveries ?? 0) })}</span>
			</div>
		</div>

		<!-- Tips -->
		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">{t('today_tips')}</span>
				<div class="w-7 h-7 rounded-lg bg-violet-50 text-[#5B4DFF] flex items-center justify-center">
					<TrendingUp class="w-3.5 h-3.5" />
				</div>
			</div>
			<div class="text-2xl font-black text-[#5B4DFF] font-mono">{formatPrice(earnings ? Math.round(earnings.today_tips / 100) : 0)}</div>
			<div class="text-[11px] text-slate-500 mt-1">{t('tips_100_percent')}</div>
		</div>

		<!-- This week -->
		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">{t('this_week')}</span>
				<div class="w-7 h-7 rounded-lg bg-amber-50 text-amber-600 flex items-center justify-center">
					<Clock class="w-3.5 h-3.5" />
				</div>
			</div>
			<div class="text-2xl font-black text-amber-600 font-mono">{formatPrice(earnings ? Math.round(earnings.week_earnings / 100) : 0)}</div>
			<div class="text-[11px] text-slate-500 mt-1">{t('weekly_trips_count', { count: formatNumber(earnings?.week_deliveries ?? 0) })}</div>
		</div>

		<!-- Rating + total -->
		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-2">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">{t('service_rating')}</span>
				<div class="w-7 h-7 rounded-lg bg-amber-50 text-amber-500 flex items-center justify-center">
					<Star class="w-3.5 h-3.5 fill-amber-400" />
				</div>
			</div>
			<div class="text-2xl font-black text-amber-500 font-mono flex items-center gap-1">
				{formatNumber(driverProfile?.rating_avg?.toFixed(1) ?? '0.0')}
				<Star class="w-4 h-4 fill-amber-400 text-amber-400" />
			</div>
			<div class="text-[11px] text-slate-500 mt-1">
				{(driverProfile?.rating_avg ?? 0) >= 4.8 ? t('top_performer') : `${t('total')}: ${formatNumber(driverProfile?.total_deliveries ?? 0)}`}
			</div>
		</div>
	</div>
