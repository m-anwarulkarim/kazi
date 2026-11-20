<script lang="ts">
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { ShieldAlert, ShieldBan, RefreshCw, Plus, SlidersHorizontal } from 'lucide-svelte';

	let { isBn, loading, refreshing, scoring, openCount, loadAlerts, openManualModal } = $props();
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
						{isBn ? 'ফ্রড ডিটেকশন ও ৫-রুল রিস্ক ইঞ্জিন' : 'Fraud Detection & 5-Rule Risk Engine'}
					</h1>
					<Badge
						class="bg-rose-100 text-rose-700 border border-rose-200 dark:bg-rose-950/70 dark:text-rose-300 dark:border-rose-800/80 text-[11px] font-bold"
					>
						{openCount} {isBn ? 'ওপেন অ্যালার্ট' : 'Open Alerts'}
					</Badge>
				</div>
				<p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-1">
					{isBn ? 'হাই-ভ্যালু COD, ভেলোসিটি, নতুন ডিভাইস, জিও-মিসম্যাচ এবং কুপন অপব্যবহার রিয়েলটাইম মনিটরিং ও রিস্ক স্কোরিং' : 'Real-time monitoring and risk scoring for high-value COD, velocity, new devices, geo-mismatches, and coupon abuse'}
				</p>
			</div>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<a
				href="/admin/settings/fraud-check"
				class="inline-flex items-center gap-1.5 h-9 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800/80 hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 text-xs font-semibold transition-colors"
			>
				<SlidersHorizontal class="w-3.5 h-3.5 text-slate-500 dark:text-slate-400" />
				<span>{isBn ? 'ফ্রড রুল সেটিংস' : 'Fraud Rule Settings'}</span>
			</a>

			<a
				href="/admin/security/ip-block"
				class="inline-flex items-center gap-1.5 h-9 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800/80 hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 text-xs font-semibold transition-colors"
			>
				<ShieldBan class="w-3.5 h-3.5 text-rose-500 dark:text-rose-400" />
				<span>{isBn ? 'IP ব্লকলিস্ট' : 'IP Blocklist'}</span>
			</a>

			<Button
				type="button"
				variant="outline"
				onclick={() => loadAlerts(true)}
				disabled={loading || refreshing}
				class="h-9 px-3.5 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800/80 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 text-xs font-semibold cursor-pointer"
			>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {refreshing ? 'animate-spin text-rose-500' : ''}" />
				<span>{isBn ? 'রিফ্রেশ' : 'Refresh'}</span>
			</Button>

			<Button
				type="button"
				onclick={openManualModal}
				class="h-9 px-4 rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold shadow-sm shadow-rose-600/20 cursor-pointer"
			>
				<Plus class="w-4 h-4 mr-1" />
				<span>{isBn ? 'ম্যানুয়াল অ্যালার্ট' : 'Manual Alert'}</span>
			</Button>
		</div>
	</div>
</div>
