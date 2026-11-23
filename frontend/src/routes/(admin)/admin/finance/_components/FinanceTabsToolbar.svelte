<script lang="ts">
	import { Search, X, Bike, Store, Receipt } from 'lucide-svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { statusChips } from '../constants';
	import { formatTaka } from '../helpers';

	let { settlements, cashouts, ledger, activeTab = $bindable(), statusFilter = $bindable(), searchQuery = $bindable(), settlementCounts, cashoutCounts, currentStatusCounts, filteredLedger, ledgerTotals } = $props();
</script>

<!-- 3 Clean Tabs -->
<div
	class="border-b border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/50 px-4 pt-3 flex items-center gap-1.5 overflow-x-auto"
>
	<button
		type="button"
		onclick={() => {
			activeTab = 'settlements';
		}}
		class="inline-flex items-center gap-2 px-4 py-2.5 text-xs font-bold rounded-t-xl border-b-2 transition-colors whitespace-nowrap cursor-pointer {activeTab ===
		'settlements'
			? 'border-[#5B4DFF] text-[#5B4DFF] dark:text-violet-400 bg-white dark:bg-slate-900'
			: 'border-transparent text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'}"
	>
		<Store class="w-4 h-4" />
		{i18n.isBangla ? 'মার্চেন্ট সেটেলমেন্ট' : 'Merchant Settlements'}
		<span
			class="px-2 py-0.5 rounded-full text-[10px] font-bold {activeTab === 'settlements'
				? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-violet-500/20 dark:text-violet-300'
				: 'bg-slate-200/80 text-slate-600 dark:bg-slate-800 dark:text-slate-400'}"
		>
			{settlements.length}
		</span>
		{#if settlementCounts.pending > 0}
			<span
				class="px-1.5 py-0.5 rounded-full text-[10px] font-bold bg-amber-100 text-amber-700 dark:bg-amber-500/20 dark:text-amber-300"
			>
				{settlementCounts.pending} {i18n.isBangla ? 'পেন্ডিং' : 'pending'}
			</span>
		{/if}
	</button>

	<button
		type="button"
		onclick={() => {
			activeTab = 'cashouts';
		}}
		class="inline-flex items-center gap-2 px-4 py-2.5 text-xs font-bold rounded-t-xl border-b-2 transition-colors whitespace-nowrap cursor-pointer {activeTab ===
		'cashouts'
			? 'border-[#5B4DFF] text-[#5B4DFF] dark:text-violet-400 bg-white dark:bg-slate-900'
			: 'border-transparent text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'}"
	>
		<Bike class="w-4 h-4" />
		{i18n.isBangla ? 'রাইডার ক্যাশআউট' : 'Rider Cashouts'}
		<span
			class="px-2 py-0.5 rounded-full text-[10px] font-bold {activeTab === 'cashouts'
				? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-violet-500/20 dark:text-violet-300'
				: 'bg-slate-200/80 text-slate-600 dark:bg-slate-800 dark:text-slate-400'}"
		>
			{cashouts.length}
		</span>
		{#if cashoutCounts.pending > 0}
			<span
				class="px-1.5 py-0.5 rounded-full text-[10px] font-bold bg-orange-100 text-orange-700 dark:bg-orange-500/20 dark:text-orange-300"
			>
				{cashoutCounts.pending} {i18n.isBangla ? 'পেন্ডিং' : 'pending'}
			</span>
		{/if}
	</button>

	<button
		type="button"
		onclick={() => {
			activeTab = 'ledger';
		}}
		class="inline-flex items-center gap-2 px-4 py-2.5 text-xs font-bold rounded-t-xl border-b-2 transition-colors whitespace-nowrap cursor-pointer {activeTab ===
		'ledger'
			? 'border-[#5B4DFF] text-[#5B4DFF] dark:text-violet-400 bg-white dark:bg-slate-900'
			: 'border-transparent text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'}"
	>
		<Receipt class="w-4 h-4" />
		{i18n.isBangla ? 'কমিশন লেজার' : 'Commission Ledger'}
		<span
			class="px-2 py-0.5 rounded-full text-[10px] font-bold {activeTab === 'ledger'
				? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-violet-500/20 dark:text-violet-300'
				: 'bg-slate-200/80 text-slate-600 dark:bg-slate-800 dark:text-slate-400'}"
		>
			{ledger.length}
		</span>
	</button>
</div>

<!-- Search & Status Filter Toolbar -->
<div
	class="p-4 border-b border-slate-100 dark:border-slate-800 flex flex-col lg:flex-row lg:items-center justify-between gap-3"
>
	<div class="relative flex-1 max-w-md">
		<Search
			class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
		/>
		<input
			type="text"
			bind:value={searchQuery}
			placeholder={activeTab === 'settlements'
				? (i18n.isBangla ? 'মার্চেন্ট, অ্যাকাউন্ট নম্বর, রেফারেন্স খুঁজুন...' : 'Search merchant, account, reference...')
				: activeTab === 'cashouts'
					? (i18n.isBangla ? 'রাইডার নাম, ফোন, অ্যাকাউন্ট বা TrxID খুঁজুন...' : 'Search rider name, phone, account or TrxID...')
					: (i18n.isBangla ? 'অর্ডার নম্বর বা মার্চেন্ট নাম খুঁজুন...' : 'Search order number or merchant name...')}
			class="w-full h-10 pl-9 pr-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-900 dark:text-slate-100 placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF]"
		/>
		{#if searchQuery.trim()}
			<button
				type="button"
				onclick={() => (searchQuery = '')}
				aria-label={i18n.isBangla ? 'সার্চ মুছুন' : 'Clear search'}
				class="absolute right-2.5 top-1/2 -translate-y-1/2 p-1 rounded-lg text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-200/70 dark:hover:bg-slate-800 cursor-pointer"
			>
				<X class="w-3.5 h-3.5" />
			</button>
		{/if}
	</div>

	{#if activeTab !== 'ledger'}
		<div class="flex items-center flex-wrap gap-1.5">
			{#each statusChips as chip (chip.key)}
				{@const count = currentStatusCounts[chip.key]}
				<button
					type="button"
					onclick={() => (statusFilter = chip.key)}
					class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-semibold transition-all cursor-pointer border {statusFilter ===
					chip.key
						? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-xs'
						: 'bg-white dark:bg-slate-950 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800'}"
				>
					{i18n.isBangla ? chip.labelBn : chip.labelEn}
					<span
						class="text-[10px] px-1.5 py-0.5 rounded-full {statusFilter === chip.key
							? 'bg-white/20 text-white'
							: 'bg-slate-100 dark:bg-slate-800 text-slate-500 dark:text-slate-400'}"
					>
						{count}
					</span>
				</button>
			{/each}
		</div>
	{:else}
		<div class="flex items-center flex-wrap gap-2 text-xs">
			<span
				class="px-3 py-1.5 rounded-xl bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold"
			>
				{i18n.isBangla ? `অর্ডার: ${filteredLedger.length}টি` : `Orders: ${filteredLedger.length}`}
			</span>
			<span
				class="px-3 py-1.5 rounded-xl bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 font-bold"
			>
				{i18n.isBangla ? `মোট কমিশন: ${formatTaka(ledgerTotals.commissionTotal)}` : `Total Commission: ${formatTaka(ledgerTotals.commissionTotal)}`}
			</span>
		</div>
	{/if}
</div>
