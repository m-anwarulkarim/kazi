<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { ShoppingBasket, Scale, Mic, CheckCircle2, Truck, RefreshCw } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let orders = $state<any[]>([]);

	let adjustOrderId = $state<string | null>(null);
	let actualTotalBdt = $state(0);
	let voiceTranscript = $state('');
	let shopperNotes = $state('');

	onMount(loadOrders);

	async function loadOrders() {
		loading = true;
		try {
			const res = await api.get<{ orders: any[] }>('/drivers/fresh-market');
			if (res.success && res.data?.orders) orders = res.data.orders;
		} catch {
			toast.error(isBn ? 'কাঁচাবাজার অর্ডার লোড ব্যর্থ' : 'Failed to load wet-market orders');
		} finally {
			loading = false;
		}
	}

	async function claimOrder(id: string) {
		const res = await api.post(`/drivers/fresh-market/${id}/claim`, {});
		if (res.success) {
			toast.success(isBn ? 'অর্ডার গ্রহণ করা হয়েছে! বাজারে যান।' : 'Order claimed! Start shopping.');
			await loadOrders();
		} else {
			toast.error(res.message || 'Could not claim');
		}
	}

	function openAdjust(ord: any) {
		adjustOrderId = ord.id;
		actualTotalBdt = Math.round((ord.estimated_total || 0) / 100);
		voiceTranscript = ord.voice_note_transcript || '';
		shopperNotes = ord.shopper_notes || '';
	}

	async function submitWeightAdjust() {
		if (!adjustOrderId || actualTotalBdt <= 0) return;
		const res = await api.put(`/drivers/fresh-market/${adjustOrderId}/weight-adjust`, {
			actual_total: Math.round(actualTotalBdt * 100),
			weight_adjustments: [{ note: shopperNotes || 'Weighed live at market' }],
			voice_note_transcript: voiceTranscript,
			shopper_notes: shopperNotes
		});
		if (res.success) {
			toast.success(isBn ? 'আসল ওজন ও দাম কাস্টমারের কাছে পাঠানো হয়েছে!' : 'Actual weight sent to customer for confirmation!');
			adjustOrderId = null;
			await loadOrders();
		}
	}

	async function updateStatus(id: string, status: 'delivering' | 'delivered') {
		const res = await api.put(`/drivers/fresh-market/${id}/status`, { status });
		if (res.success) {
			toast.success(isBn ? `স্ট্যাটাস আপডেট: ${status}` : `Updated to ${status}`);
			await loadOrders();
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'কাঁচাবাজার পার্সোনাল শপার | KAZI Rider' : 'Wet-Market Personal Shopper | KAZI Rider'}</title>
</svelte:head>

<div class="mx-auto max-w-4xl space-y-5 pb-12">
	<div class="flex items-center justify-between rounded-2xl border border-emerald-200 bg-gradient-to-r from-emerald-900 to-teal-900 p-5 text-white shadow-sm">
		<div>
			<h1 class="flex items-center gap-2 text-xl font-black">
				<ShoppingBasket class="h-5 w-5 text-emerald-300" />
				{isBn ? 'কাঁচাবাজার পার্সোনাল শপার' : 'Wet-Market Personal Shopper'}
			</h1>
			<p class="mt-0.5 text-xs text-emerald-100/80">
				{isBn ? 'কাস্টমারের বাজারের তালিকা নিন, লাইভ ওজন করুন ও ভয়েস আপডেট পাঠান' : 'Claim market orders, weigh items live, and send voice updates to customers'}
			</p>
		</div>
		<Button variant="outline" size="sm" class="border-white/20 bg-white/10 text-white hover:bg-white/20" onclick={loadOrders}>
			<RefreshCw class="mr-1.5 h-3.5 w-3.5" /> {isBn ? 'রিফ্রেশ' : 'Refresh'}
		</Button>
	</div>

	{#if loading}
		<div class="h-40 animate-pulse rounded-2xl bg-slate-200"></div>
	{:else if orders.length === 0}
		<div class="rounded-2xl border border-slate-200 bg-white p-10 text-center text-sm text-slate-500">
			{isBn ? 'এই মুহূর্তে কোনো কাঁচাবাজার অর্ডার নেই।' : 'No wet-market orders available right now.'}
		</div>
	{:else}
		<div class="space-y-4">
			{#each orders as ord (ord.id)}
				<div class="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
					<div class="flex flex-wrap items-center justify-between gap-2">
						<div>
							<h2 class="text-base font-extrabold text-slate-900">{ord.market_name}</h2>
							<p class="text-xs text-slate-500">{ord.customer_name} • Slot: {ord.delivery_slot}</p>
						</div>
						<Badge class={ord.status === 'pending' ? 'bg-amber-100 text-amber-800' : ord.status === 'confirmed' ? 'bg-emerald-100 text-emerald-800' : 'bg-indigo-100 text-indigo-800'}>
							{ord.status.toUpperCase()}
						</Badge>
					</div>

					<div class="mt-3 space-y-1.5 rounded-xl bg-slate-50 p-3 text-xs">
						{#each ord.items || [] as item}
							<div class="flex justify-between">
								<span class="font-semibold text-slate-700">{item.name} ({item.est_weight})</span>
								<span class="font-bold text-slate-900">{formatPrice(item.est_price_bdt || 0)}</span>
							</div>
						{/each}
					</div>

					<div class="mt-3 flex flex-wrap items-center justify-between gap-3">
						<div class="text-xs">
							<span class="text-slate-500">{isBn ? 'আনুমানিক' : 'Est.'}: </span>
							<b>{formatPrice(Math.round((ord.estimated_total || 0) / 100))}</b>
							{#if ord.actual_total > 0}
								<span class="ml-3 text-emerald-700">{isBn ? 'আসল' : 'Actual'}: <b>{formatPrice(Math.round((ord.actual_total || 0) / 100))}</b></span>
							{/if}
						</div>

						<div class="flex flex-wrap gap-2">
							{#if ord.status === 'pending'}
								<Button size="sm" class="bg-emerald-600 text-white hover:bg-emerald-500" onclick={() => claimOrder(ord.id)}>
									{isBn ? 'অর্ডার নিন' : 'Claim & Shop'}
								</Button>
							{:else if ord.status === 'shopping'}
								<Button size="sm" class="bg-amber-500 text-slate-950 hover:bg-amber-400" onclick={() => openAdjust(ord)}>
									<Scale class="mr-1.5 h-3.5 w-3.5" /> {isBn ? 'ওজন ও দাম আপডেট' : 'Adjust Weight & Price'}
								</Button>
							{:else if ord.status === 'confirmed'}
								<Button size="sm" class="bg-indigo-600 text-white" onclick={() => updateStatus(ord.id, 'delivering')}>
									<Truck class="mr-1.5 h-3.5 w-3.5" /> {isBn ? 'ডেলিভারি শুরু' : 'Start Delivery'}
								</Button>
							{:else if ord.status === 'delivering'}
								<Button size="sm" class="bg-emerald-600 text-white" onclick={() => updateStatus(ord.id, 'delivered')}>
									<CheckCircle2 class="mr-1.5 h-3.5 w-3.5" /> {isBn ? 'ডেলিভারি সম্পন্ন' : 'Mark Delivered'}
								</Button>
							{/if}
						</div>
					</div>

					{#if adjustOrderId === ord.id}
						<div class="mt-4 space-y-3 rounded-xl border border-amber-200 bg-amber-50/70 p-4">
							<p class="text-xs font-bold text-amber-900">{isBn ? 'আসল ওজন ও ভয়েস নোট লিখুন' : 'Enter Actual Weight Total & Vendor Voice Update'}</p>
							<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
								<div>
									<label class="mb-1 block text-[11px] font-semibold text-slate-700" for="adj-total">{isBn ? 'আসল মোট বিল (BDT)' : 'Actual Total (BDT)'}</label>
									<Input id="adj-total" type="number" bind:value={actualTotalBdt} class="bg-white" />
								</div>
								<div>
									<label class="mb-1 block text-[11px] font-semibold text-slate-700" for="adj-note">{isBn ? 'শপার নোট' : 'Shopper Notes'}</label>
									<Input id="adj-note" bind:value={shopperNotes} placeholder="Rui fish weighed 1.6kg" class="bg-white" />
								</div>
							</div>
							<div>
								<label class="mb-1 block text-[11px] font-semibold text-slate-700" for="adj-voice">
									<Mic class="mr-1 inline h-3 w-3" /> {isBn ? 'ভয়েস নোট ট্রান্সক্রিপ্ট / স্টক আপডেট' : 'Voice Note Transcript / Stock Update'}
								</label>
								<Input id="adj-voice" bind:value={voiceTranscript} placeholder={isBn ? 'যেমন: তাজা রুই ১.৬ কেজি পাওয়া গেছে...' : 'Fresh Rui 1.6kg selected from Arot 4...'} class="bg-white" />
							</div>
							<div class="flex gap-2">
								<Button size="sm" class="bg-emerald-600 text-white" onclick={submitWeightAdjust}>{isBn ? 'কাস্টমারকে পাঠান' : 'Send for Review'}</Button>
								<Button size="sm" variant="outline" onclick={() => (adjustOrderId = null)}>{isBn ? 'বাতিল' : 'Cancel'}</Button>
							</div>
						</div>
					{/if}
				</div>
			{/each}
		</div>
	{/if}
</div>
