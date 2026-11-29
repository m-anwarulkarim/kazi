<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api, ApiError } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import CustomerFloorExplorer from '$lib/components/floorplan/CustomerFloorExplorer.svelte';
	import { type FloorArea } from '$lib/components/floorplan/types';
	import { Button } from '$lib/components/ui/button/index.js';
	import { ArrowLeft, Loader2, Calendar, Users, Store } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';

	const isBn = $derived(i18n.isBangla);
	const merchantId = $derived(page.params.id);

	let loading = $state(true);
	let merchant = $state<any>(null);
	let floorAreas = $state<FloorArea[]>([]);
	let freeIds = $state<string[]>([]);
	let selectedTableId = $state<string | null>(null);

	let party = $state(2);
	let date = $state(new Date().toISOString().slice(0, 10));

	async function loadFloor() {
		loading = true;
		try {
			// 1. Merchant info
			const mRes = await api.get<any>(`/merchants/${merchantId}`);
			if (mRes.success && mRes.data) {
				merchant = mRes.data;
			}

			// 2. The floor endpoint needs a concrete reservation time to compute
			// availability against — pull the day's first open slot for this
			// party size and use that, so this explorer stays a true preview of
			// "what's free right now" rather than guessing a time.
			const availRes = await api.get<{ slots: { time: string; available: boolean }[] }>(
				`/dine-in/merchants/${merchantId}/availability?date=${date}&party=${party}`
			);
			const firstFree = availRes.success ? availRes.data?.slots?.find((s) => s.available) : undefined;
			if (!firstFree) {
				floorAreas = [];
				freeIds = [];
				return;
			}

			const q = new URLSearchParams({ time: firstFree.time, party: String(party) });
			const fRes = await api.get<{ areas: FloorArea[]; available_table_ids: string[] }>(`/dine-in/merchants/${merchantId}/floor?${q}`);
			if (fRes.success && fRes.data) {
				floorAreas = fRes.data.areas || [];
				freeIds = fRes.data.available_table_ids || [];
			}
		} catch (e: any) {
			toast.error(isBn ? 'ফ্লোর ম্যাপ লোড করা যায়নি' : 'Could not load floor plan');
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		if (merchantId) loadFloor();
	});

	function handleTableConfirmed(tableId: string | null) {
		if (tableId) {
			toast.success(isBn ? 'টেবিল নির্বাচন সম্পন্ন হয়েছে! বুকিং ফর্মে ফিরে যাওয়া হচ্ছে...' : 'Table selected! Returning to reservation...');
			goto(`/restaurants/${merchantId}?tableId=${tableId}#dine-in-booking`);
		} else {
			goto(`/restaurants/${merchantId}#dine-in-booking`);
		}
	}
</script>

<svelte:head>
	<title>{merchant?.business_name ? `${merchant.business_name} ফ্লোর ম্যাপ` : 'Floor Map'} — KAZI</title>
</svelte:head>

<div class="min-h-screen bg-slate-50 dark:bg-slate-950 p-2 sm:p-6 flex flex-col max-w-7xl mx-auto space-y-4">
	<!-- Top Navigation -->
	<div class="flex flex-wrap items-center justify-between gap-3 bg-white dark:bg-slate-900 px-4 py-3 rounded-2xl border border-slate-200 dark:border-slate-800 shadow-xs">
		<div class="flex items-center gap-3">
			<a
				href="/restaurants/{merchantId}"
				class="rounded-xl p-2 hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-600 dark:text-slate-300 transition-colors"
				aria-label={isBn ? 'ফিরে যান' : 'Back'}
			>
				<ArrowLeft class="w-5 h-5" />
			</a>
			<div>
				<h1 class="text-base sm:text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
					<Store class="w-4 h-4 text-[#00B860]" />
					{merchant?.business_name || (isBn ? 'রেস্টুরেন্ট ফ্লোর প্ল্যান' : 'Restaurant Floor Plan')}
				</h1>
				<p class="text-xs text-slate-500">
					{isBn ? 'ইন্টারেক্টিভ ফ্লোর ম্যাপ থেকে সরাসরি পছন্দের টেবিল নির্বাচন করুন' : 'Explore the full architectural layout & pick your table'}
				</p>
			</div>
		</div>

		<div class="flex items-center gap-2">
			<Button
				variant="outline"
				size="sm"
				onclick={() => goto(`/restaurants/${merchantId}`)}
				class="rounded-xl text-xs font-bold"
			>
				{isBn ? 'মেনু ও রেস্টুরেন্ট' : 'Restaurant Menu'}
			</Button>
		</div>
	</div>

	<!-- Main Floor Explorer -->
	<div class="flex-1 min-h-[500px]">
		{#if loading}
			<div class="h-96 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 flex flex-col items-center justify-center gap-3">
				<Loader2 class="w-8 h-8 animate-spin text-[#00B860]" />
				<p class="text-xs font-bold text-slate-500">{isBn ? 'ফ্লোর ম্যাপ তৈরি হচ্ছে...' : 'Loading architectural floor plan...'}</p>
			</div>
		{:else if floorAreas.length === 0}
			<div class="h-96 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 flex flex-col items-center justify-center p-6 text-center">
				<p class="text-sm font-bold text-slate-600 dark:text-slate-300">
					{isBn ? 'এই রেস্টুরেন্টের এখনো কোনো ডিজিটাল ফ্লোর প্ল্যান প্রকাশ করা হয়নি।' : 'No digital floor plan published for this restaurant yet.'}
				</p>
				<Button class="mt-4 rounded-xl bg-[#00EB79] text-[#04110D] font-black" onclick={() => goto(`/restaurants/${merchantId}`)}>
					{isBn ? 'রেস্টুরেন্টে ফিরে যান' : 'Back to Restaurant'}
				</Button>
			</div>
		{:else}
			<CustomerFloorExplorer
				areas={floorAreas}
				{freeIds}
				bind:selectedTableId
				{isBn}
				restaurantName={merchant?.business_name}
				subtitle={isBn ? 'সবুজ টেবিলগুলো খালি — আপনার টেবিলটি বেছে নিন' : 'Green tables are available — choose your preferred table'}
				onselect={(id) => (selectedTableId = id)}
				onconfirm={handleTableConfirmed}
			/>
		{/if}
	</div>
</div>
