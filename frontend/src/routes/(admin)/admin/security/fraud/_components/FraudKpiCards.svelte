<script lang="ts">
	import { ShieldCheck, AlertTriangle, Eye, Flame, Activity } from 'lucide-svelte';

	let { isBn, statusFilter = $bindable(), highRiskOnly = $bindable(), totalCount, openCount, investigatingCount, resolvedCount, highRiskCount, resetFilters } = $props();
</script>

<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
	<!-- Total Alerts -->
	<button
		type="button"
		onclick={resetFilters}
		class="text-left rounded-2xl p-4 sm:p-5 bg-white dark:bg-slate-900 border transition-all cursor-pointer hover:shadow-sm {statusFilter ===
			'all' && !highRiskOnly
			? 'border-slate-900 dark:border-slate-300 ring-2 ring-slate-900/10 dark:ring-slate-300/15'
			: 'border-slate-200/80 dark:border-slate-800 hover:border-slate-300 dark:hover:border-slate-700'}"
	>
		<div class="flex items-center justify-between">
			<span class="text-xs font-bold text-slate-500 dark:text-slate-400">{isBn ? "মোট অ্যালার্ট" : "Total Alerts"}</span>
			<span
				class="w-8 h-8 rounded-xl bg-slate-100 dark:bg-slate-800 flex items-center justify-center text-slate-600 dark:text-slate-300"
			>
				<Activity class="w-4 h-4" />
			</span>
		</div>
		<div class="mt-3 flex items-baseline justify-between">
			<span class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white">
				{totalCount}
			</span>
			<span class="text-[11px] font-semibold text-slate-400 dark:text-slate-500">{isBn ? "সব ফিল্টার রিসেট" : "Reset all filters"}</span>
		</div>
	</button>

	<!-- Open / Urgent -->
	<button
		type="button"
		onclick={() => {
			statusFilter = 'open';
			highRiskOnly = false;
		}}
		class="text-left rounded-2xl p-4 sm:p-5 bg-white dark:bg-slate-900 border transition-all cursor-pointer hover:shadow-sm {statusFilter ===
			'open' && !highRiskOnly
			? 'border-rose-500 ring-2 ring-rose-500/15 dark:border-rose-400'
			: 'border-slate-200/80 dark:border-slate-800 hover:border-rose-300 dark:hover:border-rose-800'}"
	>
		<div class="flex items-center justify-between">
			<span class="text-xs font-bold text-slate-500 dark:text-slate-400">{isBn ? "ওপেন / জরুরি" : "Open / Urgent"}</span>
			<span
				class="w-8 h-8 rounded-xl bg-rose-50 dark:bg-rose-950/60 flex items-center justify-center text-rose-600 dark:text-rose-400"
			>
				<AlertTriangle class="w-4 h-4" />
			</span>
		</div>
		<div class="mt-3 flex items-baseline justify-between">
			<span class="text-2xl sm:text-3xl font-black text-rose-600 dark:text-rose-400">
				{openCount}
			</span>
			<span class="text-[11px] font-semibold text-rose-500 dark:text-rose-400">{isBn ? "তাৎক্ষণিক নজর" : "Needs attention"}</span>
		</div>
	</button>

	<!-- Investigating -->
	<button
		type="button"
		onclick={() => {
			statusFilter = 'investigating';
			highRiskOnly = false;
		}}
		class="text-left rounded-2xl p-4 sm:p-5 bg-white dark:bg-slate-900 border transition-all cursor-pointer hover:shadow-sm {statusFilter ===
			'investigating' && !highRiskOnly
			? 'border-amber-500 ring-2 ring-amber-500/15 dark:border-amber-400'
			: 'border-slate-200/80 dark:border-slate-800 hover:border-amber-300 dark:hover:border-amber-800'}"
	>
		<div class="flex items-center justify-between">
			<span class="text-xs font-bold text-slate-500 dark:text-slate-400">{isBn ? "তদন্তাধীন" : "Investigating"}</span>
			<span
				class="w-8 h-8 rounded-xl bg-amber-50 dark:bg-amber-950/60 flex items-center justify-center text-amber-600 dark:text-amber-400"
			>
				<Eye class="w-4 h-4" />
			</span>
		</div>
		<div class="mt-3 flex items-baseline justify-between">
			<span class="text-2xl sm:text-3xl font-black text-amber-600 dark:text-amber-400">
				{investigatingCount}
			</span>
			<span class="text-[11px] font-semibold text-amber-600/80 dark:text-amber-400/80">{isBn ? "যাচাই চলছে" : "In review"}</span>
		</div>
	</button>

	<!-- High Risk (70+) / Resolved -->
	<button
		type="button"
		onclick={() => {
			statusFilter = 'all';
			highRiskOnly = !highRiskOnly;
		}}
		class="text-left rounded-2xl p-4 sm:p-5 bg-white dark:bg-slate-900 border transition-all cursor-pointer hover:shadow-sm {highRiskOnly
			? 'border-orange-500 ring-2 ring-orange-500/15 dark:border-orange-400'
			: 'border-slate-200/80 dark:border-slate-800 hover:border-orange-300 dark:hover:border-orange-800'}"
	>
		<div class="flex items-center justify-between">
			<span class="text-xs font-bold text-slate-500 dark:text-slate-400">{isBn ? "হাই-রিস্ক (৭০+)" : "High-Risk (70+)"}</span>
			<span
				class="w-8 h-8 rounded-xl bg-orange-50 dark:bg-orange-950/60 flex items-center justify-center text-orange-600 dark:text-orange-400"
			>
				<Flame class="w-4 h-4" />
			</span>
		</div>
		<div class="mt-3 flex items-baseline justify-between gap-2">
			<span class="text-2xl sm:text-3xl font-black text-orange-600 dark:text-orange-400">
				{highRiskCount}
			</span>
			<span
				class="text-[11px] font-semibold text-emerald-600 dark:text-emerald-400 inline-flex items-center gap-1"
			>
				<ShieldCheck class="w-3.5 h-3.5" />
				{isBn ? `সমাধানকৃত: ${resolvedCount}` : `Resolved: ${resolvedCount}`}
			</span>
		</div>
	</button>
</div>
