<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { RotateCcw, RefreshCw, MapPin, Store, CheckCircle2 } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let returns = $state<any[]>([]);
	let updatingId = $state<string | null>(null);

	async function loadQueue() {
		loading = true;
		try {
			const res = await api.get<any[]>('/verticals/drivers/returns');
			if (res.success) returns = res.data || [];
		} finally {
			loading = false;
		}
	}

	async function advanceReturn(id: string, action: string) {
		updatingId = id;
		try {
			const res = await api.put(`/verticals/drivers/returns/${id}/status`, { action });
			if (res.success) {
				toast.success(isBn ? 'রিটার্ন স্ট্যাটাস আপডেট হয়েছে' : 'Return status updated');
				await loadQueue();
			} else {
				toast.error(res.error || 'Could not update return');
			}
		} finally {
			updatingId = null;
		}
	}

	onMount(loadQueue);
</script>

<svelte:head>
	<title>{isBn ? 'রিভার্স রিটার্ন পিকআপ — KAZI Rider' : 'Reverse Return Pickups — KAZI Rider'}</title>
</svelte:head>

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 class="text-xl sm:text-2xl font-extrabold text-slate-900 dark:text-white flex items-center gap-2">
				<RotateCcw class="w-6 h-6 text-[#00EB79]" />
				{isBn ? 'রিভার্স রিটার্ন পিকআপ কিউ' : 'Reverse Logistics Return Pickups'}
			</h1>
			<p class="text-xs sm:text-sm text-slate-500 mt-1">
				{isBn ? 'কাস্টমারের বাসা থেকে রিটার্ন পার্সেল সংগ্রহ করে মার্চেন্ট স্টোরে পৌঁছে দিন' : 'Collect return parcels from customers and hand over to the merchant'}
			</p>
		</div>
		<Button variant="outline" size="sm" onclick={loadQueue} class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer">
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			{isBn ? 'রিফ্রেশ' : 'Refresh'}
		</Button>
	</div>

	<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
		{#if returns.length === 0 && !loading}
			<Card class="md:col-span-2 rounded-3xl p-10 text-center text-xs text-slate-500">
				{isBn ? 'এই মুহূর্তে কোনো রিটার্ন পিকআপ রিকোয়েস্ট নেই' : 'No active reverse pickup tasks right now'}
			</Card>
		{:else}
			{#each returns as rt (rt.id)}
				<Card class="rounded-3xl border-slate-200 dark:border-slate-800">
					<CardHeader class="pb-3 border-b border-slate-100 dark:border-slate-800 flex flex-row items-center justify-between">
						<div>
							<CardTitle class="text-sm font-extrabold font-mono text-indigo-600">{rt.tracking_code}</CardTitle>
							<p class="text-xs text-slate-500">#{rt.order_number} · {rt.pickup_slot || 'ASAP'}</p>
						</div>
						<Badge class="uppercase text-[10px] font-bold">{rt.status}</Badge>
					</CardHeader>
					<CardContent class="p-4 space-y-2.5 text-xs">
						<div class="flex items-start gap-2">
							<MapPin class="w-4 h-4 text-rose-500 shrink-0 mt-0.5" />
							<div>
								<p class="font-bold">Pickup: {rt.customer_name} ({rt.customer_phone})</p>
								<p class="text-slate-500">{rt.pickup_address || 'Address on order'}</p>
							</div>
						</div>
						<div class="flex items-start gap-2">
							<Store class="w-4 h-4 text-[#00EB79] shrink-0 mt-0.5" />
							<div>
								<p class="font-bold">Return To: {rt.merchant_name}</p>
								<p class="text-slate-500">{rt.merchant_address || 'Merchant store'}</p>
							</div>
						</div>

						<div class="flex flex-wrap gap-2 pt-2 border-t border-slate-100 dark:border-slate-800">
							{#if rt.status === 'requested'}
								<Button size="sm" disabled={updatingId === rt.id} onclick={() => advanceReturn(rt.id, 'accept_pickup')} class="rounded-xl bg-[#00EB79] text-[#04110D] font-bold text-xs cursor-pointer">
									{isBn ? 'পিকআপ গ্রহণ করুন' : 'Accept Return Pickup'}
								</Button>
							{:else if rt.status === 'pickup_scheduled'}
								<Button size="sm" disabled={updatingId === rt.id} onclick={() => advanceReturn(rt.id, 'picked_up')} class="rounded-xl bg-indigo-600 text-white font-bold text-xs cursor-pointer">
									{isBn ? 'পার্সেল সংগ্রহ করেছি' : 'Mark Picked Up'}
								</Button>
							{:else if rt.status === 'picked_up'}
								<Button size="sm" disabled={updatingId === rt.id} onclick={() => advanceReturn(rt.id, 'delivered_to_merchant')} class="rounded-xl bg-emerald-600 text-white font-bold text-xs cursor-pointer">
									<CheckCircle2 class="w-3.5 h-3.5 mr-1" />
									{isBn ? 'মার্চেন্টে জমা দিয়েছি' : 'Delivered to Merchant'}
								</Button>
							{/if}
						</div>
					</CardContent>
				</Card>
			{/each}
		{/if}
	</div>
</div>
