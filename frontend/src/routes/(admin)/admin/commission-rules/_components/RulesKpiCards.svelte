<script lang="ts">
	import { t, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Layers, CheckCircle2, Percent, Target } from 'lucide-svelte';

	let { rules, activeCount, scopedCount, avgCommissionPct } = $props();
</script>

<div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
	<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
		<div class="flex items-center justify-between mb-2.5">
			<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
				{t('comm_stat_total')}
			</span>
			<div
				class="w-8 h-8 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center"
			>
				<Layers class="w-4 h-4" />
			</div>
		</div>
		<div class="text-2xl sm:text-3xl font-black text-slate-900 font-mono">
			{formatNumber(rules.length)}
		</div>
	</div>

	<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
		<div class="flex items-center justify-between mb-2.5">
			<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
				{t('comm_stat_active')}
			</span>
			<div
				class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center"
			>
				<CheckCircle2 class="w-4 h-4" />
			</div>
		</div>
		<div class="text-2xl sm:text-3xl font-black text-emerald-600 font-mono">
			{formatNumber(activeCount)}
		</div>
	</div>

	<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
		<div class="flex items-center justify-between mb-2.5">
			<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
				{t('comm_stat_avg_pct')}
			</span>
			<div
				class="w-8 h-8 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center"
			>
				<Percent class="w-4 h-4" />
			</div>
		</div>
		<div class="text-2xl sm:text-3xl font-black text-[#5B4DFF] font-mono">
			{formatNumber(avgCommissionPct.toFixed(1))}%
		</div>
	</div>

	<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
		<div class="flex items-center justify-between mb-2.5">
			<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
				{t('comm_stat_scoped')}
			</span>
			<div class="w-8 h-8 rounded-xl bg-sky-50 text-sky-600 flex items-center justify-center">
				<Target class="w-4 h-4" />
			</div>
		</div>
		<div class="text-2xl sm:text-3xl font-black text-sky-600 font-mono">
			{formatNumber(scopedCount)}
		</div>
	</div>
</div>
