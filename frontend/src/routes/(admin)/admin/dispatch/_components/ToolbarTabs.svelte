<script lang="ts">
	import { Car, Package, ShoppingBag, Search, X, LayoutList, LayoutGrid } from 'lucide-svelte';
	import { STATUS_CHIPS } from '../_lib/types';
	import { formatDigits } from '../_lib/helpers';
	import type { StatusFilter, VerticalTab } from '../_lib/types';
	import { i18n } from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);

	let {
		activeTab = $bindable(),
		statusFilter = $bindable(),
		searchQuery = $bindable(),
		viewMode = $bindable(),
		crossMatches,
		activeTabStatusCounts
	}: {
		activeTab: VerticalTab;
		statusFilter: StatusFilter;
		searchQuery: string;
		viewMode: 'table' | 'cards';
		crossMatches: Record<VerticalTab, number>;
		activeTabStatusCounts: Record<StatusFilter, number>;
	} = $props();

	let tabs = $derived([
		{ key: 'orders' as VerticalTab, icon: ShoppingBag, label: isBn ? 'ফুড অর্ডার' : 'Food Orders', hint: '1' },
		{ key: 'rides' as VerticalTab, icon: Car, label: isBn ? 'প্যাসেঞ্জার রাইডস' : 'Passenger Rides', hint: '2' },
		{ key: 'parcels' as VerticalTab, icon: Package, label: isBn ? 'পার্সেল' : 'Parcels', hint: '3' }
	]);
</script>

<div class="space-y-3">
	<div class="flex flex-col md:flex-row md:items-center justify-between gap-3">
		<div class="flex items-center gap-2 flex-wrap" role="tablist" aria-label={isBn ? 'ডিসপ্যাচ বিভাগ' : 'Dispatch sections'}>
			{#each tabs as tab (tab.key)}
				{@const Icon = tab.icon}
				<button
					type="button"
					role="tab"
					aria-selected={activeTab === tab.key}
					onclick={() => (activeTab = tab.key)}
					title="{tab.label} ({tab.hint})"
					class="px-4 py-2 rounded-xl text-xs font-black flex items-center gap-1.5 cursor-pointer transition-all {activeTab === tab.key
						? 'bg-[#5B4DFF] text-white shadow-sm'
						: 'bg-white text-slate-700 border border-slate-200 hover:bg-slate-50 dark:bg-slate-900 dark:text-slate-200 dark:border-slate-800 dark:hover:bg-slate-800'}"
				>
					<Icon class="w-3.5 h-3.5" />
					{tab.label} ({formatDigits(crossMatches[tab.key])})
				</button>
			{/each}
		</div>

		<div class="relative w-full md:w-72">
			<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
			<input
				id="dispatch-search"
				type="search"
				bind:value={searchQuery}
				aria-label={isBn ? 'ডিসপ্যাচ সার্চ' : 'Search dispatch'}
				placeholder={isBn ? 'সার্চ (নম্বর, ফোন, নাম, ঠিকানা)...  [/]' : 'Search (number, phone, name, address)...  [/]'}
				class="h-9 pl-8 pr-8 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white placeholder:text-slate-400 text-xs w-full focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/40 [&::-webkit-search-cancel-button]:hidden"
			/>
			{#if searchQuery}
				<button
					type="button"
					onclick={() => (searchQuery = '')}
					class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 cursor-pointer"
					aria-label={isBn ? 'সার্চ মুছুন' : 'Clear search'}
				>
					<X class="w-3.5 h-3.5" />
				</button>
			{/if}
		</div>

		<!-- Table/cards switch: small screens always use cards, so the control is desktop-only -->
		<div class="hidden lg:flex items-center gap-1 bg-slate-100 dark:bg-slate-800 p-1 rounded-xl" role="group" aria-label={isBn ? 'ভিউ মোড' : 'View mode'}>
			<button
				type="button"
				onclick={() => (viewMode = 'table')}
				aria-pressed={viewMode === 'table'}
				class="p-1.5 px-2.5 rounded-lg text-xs font-bold transition-all flex items-center gap-1.5 cursor-pointer {viewMode === 'table' ? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-2xs' : 'text-slate-500 hover:text-slate-900 dark:hover:text-white'}"
				title={isBn ? 'টেবিল ভিউ' : 'Table view'}
			>
				<LayoutList class="w-3.5 h-3.5" /><span class="text-[11px]">{isBn ? 'টেবিল' : 'Table'}</span>
			</button>
			<button
				type="button"
				onclick={() => (viewMode = 'cards')}
				aria-pressed={viewMode === 'cards'}
				class="p-1.5 px-2.5 rounded-lg text-xs font-bold transition-all flex items-center gap-1.5 cursor-pointer {viewMode === 'cards' ? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-2xs' : 'text-slate-500 hover:text-slate-900 dark:hover:text-white'}"
				title={isBn ? 'কার্ড ভিউ' : 'Card view'}
			>
				<LayoutGrid class="w-3.5 h-3.5" /><span class="text-[11px]">{isBn ? 'কার্ড' : 'Cards'}</span>
			</button>
		</div>
	</div>

	<!-- Sticky status filter chips with live counts -->
	<div class="sticky top-0 z-20 -mx-1 px-1 py-2 bg-[#F8F9FD]/90 dark:bg-slate-950/90 backdrop-blur-sm flex items-center gap-2 flex-wrap" role="group" aria-label={isBn ? 'স্ট্যাটাস ফিল্টার' : 'Status filter'}>
		{#each STATUS_CHIPS as chip (chip.key)}
			<button
				type="button"
				onclick={() => (statusFilter = chip.key)}
				aria-pressed={statusFilter === chip.key}
				class="px-3 py-1.5 rounded-xl text-xs font-bold cursor-pointer transition-all flex items-center gap-1.5 {statusFilter === chip.key
					? 'bg-slate-900 text-white dark:bg-white dark:text-slate-900 shadow-xs'
					: 'bg-white text-slate-600 border border-slate-200 hover:bg-slate-50 dark:bg-slate-900 dark:text-slate-300 dark:border-slate-800 dark:hover:bg-slate-800'}"
			>
				<span>{isBn ? chip.labelBn : chip.labelEn}</span>
				<span
					class="px-1.5 py-0.5 rounded-md text-[10px] font-mono {statusFilter === chip.key
						? 'bg-white/20 text-white dark:bg-slate-900/15 dark:text-slate-900'
						: chip.key === 'unassigned' && activeTabStatusCounts[chip.key] > 0
							? 'bg-rose-100 text-rose-700 dark:bg-rose-950 dark:text-rose-300'
							: 'bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300'}"
				>
					{formatDigits(activeTabStatusCounts[chip.key])}
				</span>
			</button>
		{/each}
		<span class="hidden xl:inline-flex items-center gap-1.5 ml-auto text-[10px] text-slate-400 dark:text-slate-500" aria-hidden="true">
			<kbd class="px-1.5 py-0.5 rounded border border-slate-200 dark:border-slate-700 font-mono">/</kbd>{isBn ? 'সার্চ' : 'search'}
			<kbd class="px-1.5 py-0.5 rounded border border-slate-200 dark:border-slate-700 font-mono">1 2 3</kbd>{isBn ? 'ট্যাব' : 'tabs'}
			<kbd class="px-1.5 py-0.5 rounded border border-slate-200 dark:border-slate-700 font-mono">R</kbd>{isBn ? 'রিফ্রেশ' : 'refresh'}
			<kbd class="px-1.5 py-0.5 rounded border border-slate-200 dark:border-slate-700 font-mono">B</kbd>/<kbd class="px-1.5 py-0.5 rounded border border-slate-200 dark:border-slate-700 font-mono">P</kbd>{isBn ? 'বুকিং' : 'book'}
		</span>
	</div>
</div>
