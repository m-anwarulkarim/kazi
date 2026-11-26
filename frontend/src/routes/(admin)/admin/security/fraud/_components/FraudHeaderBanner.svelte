<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { ShieldAlert, ShieldBan, RefreshCw, Plus, SlidersHorizontal, Volume2, VolumeX, TrendingUp } from 'lucide-svelte';

	let {
		isBn,
		loading,
		refreshing,
		scoring,
		openCount,
		audioEnabled = false,
		lossPrevented = 0,
		loadAlerts,
		openManualModal,
		toggleAudio = () => {}
	}: {
		isBn: boolean;
		loading: boolean;
		refreshing: boolean;
		scoring: boolean;
		openCount: number;
		audioEnabled?: boolean;
		lossPrevented?: number;
		loadAlerts: (showToast?: boolean) => Promise<void>;
		openManualModal: () => void;
		toggleAudio?: () => void;
	} = $props();
</script>

<div
	class="rounded-3xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 shadow-xs p-5 sm:p-6"
>
	<div class="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4">
		<div class="flex items-start sm:items-center gap-3.5">
			<div
				class="w-12 h-12 rounded-2xl bg-rose-50 dark:bg-rose-950/60 border border-rose-200/70 dark:border-rose-800/70 flex items-center justify-center text-rose-600 dark:text-rose-400 shrink-0 shadow-xs"
			>
				<ShieldAlert class="w-6 h-6" />
			</div>
			<div>
				<div class="flex items-center gap-2.5 flex-wrap">
					<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight">
						{t('fraud_detection_5rule_risk_engine')}
					</h1>
					<Badge
						class="bg-rose-100 text-rose-700 border border-rose-200 dark:bg-rose-950/70 dark:text-rose-300 dark:border-rose-800/80 text-[11px] font-bold"
					>
						{openCount} {t('open_alerts')}
					</Badge>
					{#if lossPrevented > 0}
						<Badge
							class="bg-emerald-100 text-emerald-800 border border-emerald-200 dark:bg-emerald-950/70 dark:text-emerald-300 dark:border-emerald-800/80 text-[11px] font-bold inline-flex items-center gap-1"
						>
							<TrendingUp class="w-3 h-3 text-emerald-600 dark:text-emerald-400" />
							<span>{isBn ? `৳${lossPrevented.toLocaleString()} ক্ষতি প্রতিরোধ` : `৳${lossPrevented.toLocaleString()} Saved`}</span>
						</Badge>
					{/if}
				</div>
				<p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-1">
					{t('realtime_monitoring_and_risk_scoring_for_highvalue')}
				</p>
			</div>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<a
				href="/admin/settings/fraud-check"
				class="inline-flex items-center gap-1.5 h-9 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800/80 hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 text-xs font-semibold transition-colors"
			>
				<SlidersHorizontal class="w-3.5 h-3.5 text-slate-500 dark:text-slate-400" />
				<span>{t('fraud_rule_settings')}</span>
			</a>

			<a
				href="/admin/security/ip-block"
				class="inline-flex items-center gap-1.5 h-9 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800/80 hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 text-xs font-semibold transition-colors"
			>
				<ShieldBan class="w-3.5 h-3.5 text-rose-500 dark:text-rose-400" />
				<span>{t('ip_blocklist')}</span>
			</a>

			<!-- Audible Notification Toggle Button -->
			<Button
				type="button"
				variant="outline"
				onclick={toggleAudio}
				title={audioEnabled ? (isBn ? 'অডিও অ্যালার্ট বন্ধ করুন' : 'Mute audio alerts') : (isBn ? 'উচ্চ ঝুঁকিপূর্ণ অ্যালার্টে শব্দ বাজান' : 'Enable audio alerts for high risk')}
				class="h-9 px-3 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800/80 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 text-xs font-semibold cursor-pointer {audioEnabled ? 'border-amber-400 dark:border-amber-700 bg-amber-50 dark:bg-amber-950/40 text-amber-800 dark:text-amber-300' : ''}"
			>
				{#if audioEnabled}
					<Volume2 class="w-3.5 h-3.5 text-amber-600 dark:text-amber-400" />
				{:else}
					<VolumeX class="w-3.5 h-3.5 text-slate-400" />
				{/if}
				<span class="ml-1.5 hidden sm:inline">{isBn ? (audioEnabled ? 'শব্দ সক্রিয়' : 'শব্দ নিঃশব্দ') : (audioEnabled ? 'Audio On' : 'Muted')}</span>
			</Button>

			<Button
				type="button"
				variant="outline"
				onclick={() => loadAlerts(true)}
				disabled={loading || refreshing}
				class="h-9 px-3.5 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800/80 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 text-xs font-semibold cursor-pointer"
			>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {refreshing ? 'animate-spin text-rose-500' : ''}" />
				<span>{t('refresh')}</span>
			</Button>

			<Button
				type="button"
				onclick={openManualModal}
				class="h-9 px-4 rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold shadow-sm shadow-rose-600/20 cursor-pointer"
			>
				<Plus class="w-4 h-4 mr-1" />
				<span>{t('manual_alert')}</span>
			</Button>
		</div>
	</div>
</div>
