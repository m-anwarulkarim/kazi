<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js';
	import { Car, Package, ShoppingBag, Search, X } from 'lucide-svelte';
	import { STATUS_CHIPS } from '../_lib/types';
	import { formatDigits } from '../_lib/helpers';
	import type { StatusFilter, VerticalTab } from '../_lib/types';
	import { i18n } from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);

	let {
		kind,
		activeTab = $bindable(),
		statusFilter = $bindable(),
		searchQuery = $bindable(),
		crossMatches
	}: {
		kind: VerticalTab;
		activeTab: VerticalTab;
		statusFilter: StatusFilter;
		searchQuery: string;
		crossMatches: Record<VerticalTab, number>;
	} = $props();

	const NOUN: Record<VerticalTab, { en: string; bn: string }> = {
		orders: { en: 'food orders', bn: 'ফুড অর্ডার' },
		rides: { en: 'passenger rides', bn: 'প্যাসেঞ্জার রাইড' },
		parcels: { en: 'parcels', bn: 'পার্সেল' }
	};
	const TAB_LABEL: Record<VerticalTab, { en: string; bn: string }> = {
		orders: { en: 'Food Orders', bn: 'ফুড অর্ডার' },
		rides: { en: 'Passenger Rides', bn: 'প্যাসেঞ্জার রাইডস' },
		parcels: { en: 'Parcels', bn: 'পার্সেল' }
	};

	let filterLabel = $derived.by(() => {
		const c = STATUS_CHIPS.find((s) => s.key === statusFilter);
		return c ? (isBn ? c.labelBn : c.labelEn) : statusFilter;
	});
	let others = $derived((['orders', 'rides', 'parcels'] as VerticalTab[]).filter((k) => k !== kind && crossMatches[k] > 0));
	const icons = { orders: ShoppingBag, rides: Car, parcels: Package };
</script>

<div class="py-12 px-4 text-center bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 text-xs text-slate-500 dark:text-slate-400 space-y-3" role="status">
	<div class="w-12 h-12 rounded-full bg-slate-100 dark:bg-slate-800 flex items-center justify-center mx-auto text-slate-400">
		<Search class="w-6 h-6" />
	</div>
	<p class="text-sm font-bold text-slate-800 dark:text-slate-200">
		{#if searchQuery.trim()}
			{isBn ? `"${searchQuery}" এর জন্য কোনো ${NOUN[kind].bn} পাওয়া যায়নি` : `No ${NOUN[kind].en} found matching "${searchQuery}"`}
		{:else if statusFilter === 'unassigned'}
			{isBn ? 'চমৎকার! রাইডারের অপেক্ষায় কিছু নেই।' : 'All clear! Nothing is waiting for a rider.'}
		{:else if statusFilter !== 'all'}
			{isBn ? `"${filterLabel}" ফিল্টারে কোনো ${NOUN[kind].bn} নেই` : `No ${NOUN[kind].en} under "${filterLabel}"`}
		{:else}
			{isBn ? `এখন কোনো ${NOUN[kind].bn} নেই।` : `No ${NOUN[kind].en} right now.`}
		{/if}
	</p>
	{#if searchQuery.trim() && others.length > 0}
		<div class="inline-flex flex-wrap items-center justify-center gap-2 p-3 rounded-2xl bg-[#5B4DFF]/10 border border-[#5B4DFF]/30 text-[#5B4DFF] dark:text-indigo-400 text-xs">
			<span>{isBn ? 'অন্যান্য সেকশনে ফলাফল পাওয়া গেছে:' : 'Matches found in other sections:'}</span>
			{#each others as k (k)}
				{@const Icon = icons[k]}
				<button
					type="button"
					class="h-7 px-3 rounded-xl bg-[#5B4DFF] hover:bg-[#4838f5] text-white text-[11px] font-bold inline-flex items-center gap-1 cursor-pointer"
					onclick={() => {
						activeTab = k;
						statusFilter = 'all';
					}}
				>
					<Icon class="w-3 h-3" />
					{isBn ? TAB_LABEL[k].bn : TAB_LABEL[k].en} ({formatDigits(crossMatches[k])})
				</button>
			{/each}
		</div>
	{/if}
	<div class="flex items-center justify-center gap-2 pt-1">
		{#if searchQuery.trim()}
			<Button variant="outline" size="sm" class="rounded-xl text-xs font-bold cursor-pointer" onclick={() => (searchQuery = '')}>
				<X class="w-3.5 h-3.5 mr-1" />{isBn ? 'সার্চ মুছুন' : 'Clear search'}
			</Button>
		{/if}
		{#if statusFilter !== 'all'}
			<Button variant="outline" size="sm" class="rounded-xl text-xs font-bold cursor-pointer" onclick={() => (statusFilter = 'all')}>
				{isBn ? 'সব স্ট্যাটাস দেখুন' : 'Show all statuses'}
			</Button>
		{/if}
	</div>
</div>
