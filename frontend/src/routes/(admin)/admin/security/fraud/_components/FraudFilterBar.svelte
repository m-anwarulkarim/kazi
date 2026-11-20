<script lang="ts">
	import { Search, X, Flame } from 'lucide-svelte';

	let { isBn, alerts, statusFilter = $bindable(), highRiskOnly = $bindable(), searchQuery = $bindable(), totalCount, openCount, investigatingCount, resolvedCount, dismissedCount } = $props();
</script>

<div
	class="rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 shadow-xs p-3 sm:p-4 flex flex-col lg:flex-row lg:items-center justify-between gap-3"
>
	<!-- Status Filter Chips -->
	<div class="flex items-center gap-1.5 flex-wrap">
		<button
			type="button"
			onclick={() => (statusFilter = 'all')}
			class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer {statusFilter ===
			'all'
				? 'bg-slate-900 text-white dark:bg-white dark:text-slate-900 shadow-xs'
				: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700'}"
		>
			{isBn ? `সব (${totalCount})` : `All (${totalCount})`}
		</button>

		<button
			type="button"
			onclick={() => (statusFilter = 'open')}
			class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer {statusFilter ===
			'open'
				? 'bg-rose-600 text-white shadow-xs'
				: 'bg-rose-50 dark:bg-rose-950/50 text-rose-700 dark:text-rose-300 hover:bg-rose-100 dark:hover:bg-rose-950'}"
		>
			{isBn ? `ওপেন (${openCount})` : `Open (${openCount})`}
		</button>

		<button
			type="button"
			onclick={() => (statusFilter = 'investigating')}
			class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer {statusFilter ===
			'investigating'
				? 'bg-amber-500 text-white shadow-xs'
				: 'bg-amber-50 dark:bg-amber-950/50 text-amber-700 dark:text-amber-300 hover:bg-amber-100 dark:hover:bg-amber-950'}"
		>
			{isBn ? `তদন্তাধীন (${investigatingCount})` : `Investigating (${investigatingCount})`}
		</button>

		<button
			type="button"
			onclick={() => (statusFilter = 'resolved')}
			class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer {statusFilter ===
			'resolved'
				? 'bg-emerald-600 text-white shadow-xs'
				: 'bg-emerald-50 dark:bg-emerald-950/50 text-emerald-700 dark:text-emerald-300 hover:bg-emerald-100 dark:hover:bg-emerald-950'}"
		>
			{isBn ? `সমাধান (${resolvedCount})` : `Resolved (${resolvedCount})`}
		</button>

		<button
			type="button"
			onclick={() => (statusFilter = 'dismissed')}
			class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer {statusFilter ===
			'dismissed'
				? 'bg-slate-700 text-white dark:bg-slate-300 dark:text-slate-900 shadow-xs'
				: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200 dark:hover:bg-slate-700'}"
		>
			{isBn ? `বাতিল (${dismissedCount})` : `Dismissed (${dismissedCount})`}
		</button>

		<button
			type="button"
			onclick={() => (highRiskOnly = !highRiskOnly)}
			class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer inline-flex items-center gap-1 border {highRiskOnly
				? 'bg-orange-600 text-white border-orange-600 shadow-xs'
				: 'bg-white dark:bg-slate-900 text-orange-600 dark:text-orange-400 border-orange-200 dark:border-orange-900/70 hover:bg-orange-50 dark:hover:bg-orange-950/40'}"
		>
			<Flame class="w-3.5 h-3.5" />
			<span>{isBn ? 'হাই-রিস্ক ৭০+' : 'High-Risk 70+'}</span>
		</button>
	</div>

	<!-- Search Box -->
	<div class="relative w-full lg:w-80">
		<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
		<input
			type="text"
			bind:value={searchQuery}
			placeholder={isBn ? "IP, কাস্টমার, ফোন, অর্ডার বা রুল খুঁজুন..." : "Search by IP, customer, phone, order or rule..."}
			aria-label={isBn ? "অ্যালার্ট খুঁজুন" : "Search alerts"}
			class="w-full h-9 pl-9 pr-8 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-900 dark:text-slate-100 placeholder:text-slate-400 dark:placeholder:text-slate-500 focus:outline-none focus:ring-2 focus:ring-rose-500/40"
		/>
		{#if searchQuery}
			<button
				type="button"
				onclick={() => (searchQuery = '')}
				aria-label={isBn ? "সার্চ মুছুন" : "Clear search"}
				class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 cursor-pointer"
			>
				<X class="w-3.5 h-3.5" />
			</button>
		{/if}
	</div>
</div>
