<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ShoppingBasket,
		Sun,
		Clock,
		Mic,
		Scale,
		CheckCircle2,
		Plus,
		Trash2,
		UserCheck,
		Store
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let orders = $state<any[]>([]);
	let loading = $state(false);
	let submitting = $state(false);

	const MARKETS = [
		{ id: 'Karwan Bazar', bn: 'কারওয়ান বাজার (Karwan Bazar)' },
		{ id: 'Hatirpool Bazar', bn: 'হাতিরপুল বাজার (Hatirpool)' },
		{ id: 'Shantinagar Bazar', bn: 'শান্তিনগর বাজার (Shantinagar)' },
		{ id: 'Mohakhali Kacha Bazar', bn: 'মহাখালী কাঁচাবাজার' },
		{ id: 'Mirpur-1 Bazar', bn: 'মিরপুর-১ কাঁচাবাজার' }
	];

	const STALL_TYPES = [
		{ key: 'veg', en: 'Vegetable Stall', bn: 'সবজি স্টল' },
		{ key: 'fish', en: 'Fish Arot', bn: 'মাছের আড়ত' },
		{ key: 'meat', en: 'Meat & Poultry', bn: 'মাংস ও মুরগি' },
		{ key: 'spice', en: 'Spices & Oil', bn: 'মসলা ও তেল' }
	];

	let marketName = $state('Karwan Bazar');
	let deliverySlot = $state<'morning_express' | 'standard' | 'evening'>('morning_express');
	let selectedStalls = $state<string[]>(['veg', 'fish']);
	let voiceNoteUrl = $state('');
	let shopperNotes = $state('');

	interface MarketItem {
		name: string;
		stall: string;
		est_weight: string;
		est_price_bdt: number;
	}

	let items = $state<MarketItem[]>([
		{ name: 'Rui Fish (Deshi Cut)', stall: 'fish', est_weight: '1.5 kg', est_price_bdt: 570 },
		{ name: 'Deshi Red Onion & Green Chili', stall: 'veg', est_weight: '2 kg', est_price_bdt: 210 }
	]);

	let newItemName = $state('');
	let newItemWeight = $state('1 kg');
	let newItemPrice = $state(150);
	let newItemStall = $state('veg');

	let estimatedTotalBdt = $derived(items.reduce((s, it) => s + (Number(it.est_price_bdt) || 0), 0));

	onMount(async () => {
		if (auth.isLoggedIn) {
			await loadOrders();
		}
	});

	async function loadOrders() {
		loading = true;
		try {
			const res = await api.get<{ orders: any[] }>('/fresh-market/orders');
			if (res.success && res.data?.orders) orders = res.data.orders;
		} catch {
			// ignore
		} finally {
			loading = false;
		}
	}

	function toggleStall(key: string) {
		if (selectedStalls.includes(key)) {
			selectedStalls = selectedStalls.filter((s) => s !== key);
		} else {
			selectedStalls = [...selectedStalls, key];
		}
	}

	function addItem() {
		if (!newItemName.trim()) return;
		items = [
			...items,
			{
				name: newItemName.trim(),
				stall: newItemStall,
				est_weight: newItemWeight.trim() || '1 kg',
				est_price_bdt: Math.max(10, Number(newItemPrice) || 100)
			}
		];
		if (!selectedStalls.includes(newItemStall)) {
			selectedStalls = [...selectedStalls, newItemStall];
		}
		newItemName = '';
	}

	function removeItem(idx: number) {
		items = items.filter((_, i) => i !== idx);
	}

	async function placeMarketOrder() {
		if (!auth.isLoggedIn) {
			toast.info(isBn ? 'পার্সোনাল শপার বুক করতে লগইন করুন' : 'Please sign in to book a personal shopper');
			return;
		}
		if (items.length === 0) {
			toast.error(isBn ? 'কমপক্ষে একটি বাজার আইটেম যোগ করুন' : 'Add at least one market item');
			return;
		}
		submitting = true;
		try {
			const res = await api.post('/fresh-market/orders', {
				market_name: marketName,
				delivery_slot: deliverySlot,
				stalls: selectedStalls,
				items,
				estimated_total: Math.round(estimatedTotalBdt * 100),
				voice_note_url: voiceNoteUrl.trim(),
				shopper_notes: shopperNotes.trim()
			});
			if (res.success) {
				toast.success(isBn ? 'কাঁচাবাজার শপার রিকোয়েস্ট পাঠানো হয়েছে!' : 'Personal shopper request placed!');
				shopperNotes = '';
				voiceNoteUrl = '';
				await loadOrders();
			} else {
				toast.error(res.message || 'Failed');
			}
		} catch {
			toast.error(isBn ? 'অর্ডার করতে ব্যর্থ হয়েছে' : 'Failed to create order');
		} finally {
			submitting = false;
		}
	}

	async function confirmActualPrice(orderId: string) {
		const res = await api.post(`/fresh-market/orders/${orderId}/confirm-weight`, {});
		if (res.success) {
			toast.success(isBn ? 'ওজন ও আসল দাম কনফার্ম হয়েছে! ডেলিভারি আসছে।' : 'Actual weight & price confirmed! Out for delivery.');
			await loadOrders();
		}
	}

	async function cancelOrder(orderId: string) {
		await api.post(`/fresh-market/orders/${orderId}/cancel`, {});
		toast.info(isBn ? 'অর্ডার বাতিল করা হয়েছে' : 'Order cancelled');
		await loadOrders();
	}
</script>

<section class="mx-auto my-8 max-w-7xl px-4 sm:px-6">
	<div class="overflow-hidden rounded-3xl border border-emerald-200/80 bg-gradient-to-br from-emerald-950 via-teal-950 to-slate-900 p-6 text-white shadow-xl sm:p-8">
		<div class="flex flex-col justify-between gap-4 border-b border-white/10 pb-6 md:flex-row md:items-center">
			<div>
				<Badge class="border-emerald-400/30 bg-emerald-500/20 text-emerald-300">
					<ShoppingBasket class="mr-1.5 h-3.5 w-3.5" />
					{isBn ? 'কাঁচাবাজার ডিজিটাইজেশন • পার্সোনাল শপার' : 'Wet-Market Personal Shopper'}
				</Badge>
				<h2 class="mt-2 text-2xl font-black tracking-tight sm:text-3xl">
					{isBn ? 'সরাসরি কাঁচাবাজার থেকে তাজা মাছ, মাংস ও সবজি' : 'Live Wet-Market Shopping with Weight-Verified Pricing'}
				</h2>
				<p class="mt-1 max-w-2xl text-xs text-emerald-100/80 sm:text-sm">
					{isBn ? 'একাধিক স্টল (সবজি, মাছ, মাংস, মসলা) একসাথে অর্ডার করুন। শপার বাজারে গিয়ে আসল ওজন ও ভয়েস নোট পাঠালে আপনি কনফার্ম করবেন।' : 'Consolidate multiple market stalls into one order. Your personal shopper weighs items live and sends voice updates before you confirm actual price.'}
				</p>
			</div>
			<div class="flex flex-wrap gap-2">
				<span class="inline-flex items-center gap-1.5 rounded-xl bg-amber-500/20 px-3 py-1.5 text-xs font-bold text-amber-300">
					<Sun class="h-4 w-4" /> {isBn ? 'মর্নিং এক্সপ্রেস (সকাল ৬–৮টা)' : 'Morning Express (6–8 AM)'}
				</span>
			</div>
		</div>

		<div class="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-5">
			<!-- Left Builder -->
			<div class="space-y-4 rounded-2xl border border-white/10 bg-white/5 p-5 lg:col-span-3">
				<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
					<div>
						<label class="mb-1 block text-xs font-bold text-emerald-200" for="wm-market">{isBn ? 'কাঁচাবাজার নির্বাচন' : 'Select Wet Market'}</label>
						<select id="wm-market" bind:value={marketName} class="h-10 w-full rounded-xl border border-white/15 bg-slate-900 px-3 text-xs text-white">
							{#each MARKETS as m (m.id)}
								<option value={m.id}>{isBn ? m.bn : m.id}</option>
							{/each}
						</select>
					</div>
					<div>
						<label class="mb-1 block text-xs font-bold text-emerald-200" for="wm-slot">{isBn ? 'ডেলিভারি স্লট' : 'Delivery Slot'}</label>
						<select id="wm-slot" bind:value={deliverySlot} class="h-10 w-full rounded-xl border border-white/15 bg-slate-900 px-3 text-xs text-white">
							<option value="morning_express">{isBn ? 'ভোরের মর্নিং এক্সপ্রেস (৬টা - ৮টা)' : 'Morning Express (6 AM - 8 AM)'}</option>
							<option value="standard">{isBn ? 'স্ট্যান্ডার্ড (৪৫-৬০ মিনিট)' : 'Standard Fresh (45-60 mins)'}</option>
							<option value="evening">{isBn ? 'সন্ধ্যার বাজার (৫টা - ৭টা)' : 'Evening Slot (5 PM - 7 PM)'}</option>
						</select>
					</div>
				</div>

				<!-- Multi-Stall Consolidation -->
				<div>
					<p class="mb-2 flex items-center gap-1.5 text-xs font-bold text-emerald-200">
						<Store class="h-3.5 w-3.5" /> {isBn ? 'মাল্টি-স্টল কনসোলিডেশন (কোন কোন স্টল থেকে কিনবেন)' : 'Multi-Stall Consolidation'}
					</p>
					<div class="flex flex-wrap gap-2">
						{#each STALL_TYPES as st (st.key)}
							<button
								type="button"
								onclick={() => toggleStall(st.key)}
								class="rounded-full border px-3 py-1 text-xs font-bold transition {selectedStalls.includes(st.key) ? 'border-emerald-400 bg-emerald-500 text-slate-950' : 'border-white/20 bg-white/5 text-slate-300 hover:bg-white/10'}"
							>
								{isBn ? st.bn : st.en}
							</button>
						{/each}
					</div>
				</div>

				<!-- Market Shopping List -->
				<div class="space-y-2">
					<p class="text-xs font-bold text-emerald-200">{isBn ? 'বাজারের তালিকা (আনুমানিক ওজন ও দাম)' : 'Market List (Estimated Weight & Price)'}</p>
					{#each items as item, idx (idx)}
						<div class="flex items-center justify-between gap-2 rounded-xl border border-white/10 bg-slate-900/70 px-3 py-2 text-xs">
							<div class="min-w-0 flex-1">
								<p class="truncate font-bold text-white">{item.name}</p>
								<p class="text-[11px] text-slate-400">{item.est_weight} • {item.stall}</p>
							</div>
							<span class="font-extrabold text-emerald-400">{formatPrice(item.est_price_bdt)}</span>
							<button type="button" onclick={() => removeItem(idx)} class="rounded-lg p-1 text-rose-400 hover:bg-rose-500/20">
								<Trash2 class="h-3.5 w-3.5" />
							</button>
						</div>
					{/each}

					<div class="grid grid-cols-1 gap-2 pt-1 sm:grid-cols-12">
						<Input bind:value={newItemName} placeholder={isBn ? 'যেমন: ইলিশ মাছ / লাউ' : 'Item name (e.g. Hilsa)'} class="border-white/15 bg-slate-900 text-xs text-white sm:col-span-5" />
						<Input bind:value={newItemWeight} placeholder="1 kg" class="border-white/15 bg-slate-900 text-xs text-white sm:col-span-2" />
						<Input type="number" bind:value={newItemPrice} placeholder="BDT" class="border-white/15 bg-slate-900 text-xs text-white sm:col-span-2" />
						<select bind:value={newItemStall} class="h-9 rounded-md border border-white/15 bg-slate-900 px-2 text-xs text-white sm:col-span-2">
							{#each STALL_TYPES as st}
								<option value={st.key}>{isBn ? st.bn : st.en}</option>
							{/each}
						</select>
						<Button size="sm" class="bg-emerald-500 text-slate-950 hover:bg-emerald-400 sm:col-span-1" onclick={addItem}>
							<Plus class="h-4 w-4" />
						</Button>
					</div>
				</div>

				<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
					<Input bind:value={shopperNotes} placeholder={isBn ? 'শপারের জন্য নির্দেশনা (যেমন: কম কাটা মাছ)' : 'Notes (e.g. cut medium pieces)'} class="border-white/15 bg-slate-900 text-xs text-white" />
					<div class="relative">
						<Mic class="absolute left-3 top-2.5 h-4 w-4 text-emerald-400" />
						<Input bind:value={voiceNoteUrl} placeholder={isBn ? 'ভয়েস নোট লিংক (ঐচ্ছিক)' : 'Optional voice note URL'} class="border-white/15 bg-slate-900 pl-9 text-xs text-white" />
					</div>
				</div>

				<div class="flex flex-wrap items-center justify-between gap-3 border-t border-white/10 pt-4">
					<div>
						<p class="text-[11px] text-slate-400">{isBn ? 'আনুমানিক মোট বিল' : 'Estimated Total'}</p>
						<p class="text-xl font-black text-emerald-400">{formatPrice(estimatedTotalBdt)}</p>
					</div>
					<Button class="bg-emerald-500 px-6 font-extrabold text-slate-950 hover:bg-emerald-400" disabled={submitting} onclick={placeMarketOrder}>
						{submitting ? (isBn ? 'পাঠানো হচ্ছে...' : 'Booking...') : (isBn ? 'পার্সোনাল শপার বুক করুন' : 'Book Personal Shopper')}
					</Button>
				</div>
			</div>

			<!-- Right Live Order Status -->
			<div class="space-y-3 rounded-2xl border border-white/10 bg-slate-950/60 p-5 lg:col-span-2">
				<h3 class="flex items-center gap-2 text-sm font-extrabold text-white">
					<Scale class="h-4 w-4 text-amber-400" />
					{isBn ? 'আমার কাঁচাবাজার অর্ডার ও ওজন কনফার্মেশন' : 'Live Market Orders & Weight Review'}
				</h3>
				{#if !auth.isLoggedIn}
					<p class="py-8 text-center text-xs text-slate-400">
						{isBn ? 'আপনার কাঁচাবাজার অর্ডার ও ওজন অ্যাডজাস্টমেন্ট দেখতে লগইন করুন।' : 'Sign in to track your wet-market orders and confirm actual weights.'}
					</p>
				{:else if loading}
					<p class="py-6 text-center text-xs text-slate-400">{isBn ? 'লোড হচ্ছে...' : 'Loading...'}</p>
				{:else if orders.length === 0}
					<p class="py-8 text-center text-xs text-slate-400">
						{isBn ? 'এখনো কোনো কাঁচাবাজার অর্ডার নেই।' : 'No fresh market orders yet.'}
					</p>
				{:else}
					<div class="max-h-[420px] space-y-3 overflow-y-auto pr-1">
						{#each orders as ord (ord.id)}
							<div class="rounded-2xl border border-white/10 bg-white/5 p-3.5 text-xs">
								<div class="flex items-center justify-between gap-2">
									<span class="font-extrabold text-white">{ord.market_name}</span>
									<Badge class={ord.status === 'review' ? 'bg-amber-500 text-slate-950' : ord.status === 'confirmed' || ord.status === 'delivered' ? 'bg-emerald-500 text-slate-950' : 'bg-white/15 text-white'}>
										{ord.status.toUpperCase()}
									</Badge>
								</div>
								<div class="mt-1.5 flex items-center gap-3 text-[11px] text-slate-400">
									<span class="inline-flex items-center gap-1"><Clock class="h-3 w-3" /> {ord.delivery_slot}</span>
									{#if ord.shopper_name}
										<span class="inline-flex items-center gap-1 text-emerald-300"><UserCheck class="h-3 w-3" /> {ord.shopper_name}</span>
									{/if}
								</div>
								<div class="mt-2 flex items-center justify-between rounded-xl bg-black/30 px-3 py-2">
									<div>
										<span class="text-[10px] text-slate-400">{isBn ? 'আনুমানিক' : 'Est.'}: </span>
										<span class="font-bold">{formatPrice(Math.round((ord.estimated_total || 0) / 100))}</span>
									</div>
									<div>
										<span class="text-[10px] text-amber-300">{isBn ? 'আসল ওজন বিল' : 'Actual'}: </span>
										<span class="font-black text-emerald-400">{formatPrice(Math.round((ord.actual_total || 0) / 100))}</span>
									</div>
								</div>
								{#if ord.voice_note_transcript}
									<p class="mt-2 rounded-lg bg-emerald-500/10 p-2 text-[11px] text-emerald-200">
										<Mic class="mr-1 inline h-3 w-3" /> “{ord.voice_note_transcript}”
									</p>
								{/if}
								{#if ord.status === 'review'}
									<div class="mt-2.5 flex gap-2">
										<Button size="sm" class="h-8 flex-1 bg-emerald-500 text-xs font-bold text-slate-950 hover:bg-emerald-400" onclick={() => confirmActualPrice(ord.id)}>
											<CheckCircle2 class="mr-1 h-3.5 w-3.5" /> {isBn ? 'আসল দাম কনফার্ম করুন' : 'Confirm Actual Price'}
										</Button>
										<Button size="sm" variant="outline" class="h-8 border-rose-400/40 text-xs text-rose-300" onclick={() => cancelOrder(ord.id)}>
											{isBn ? 'বাতিল' : 'Cancel'}
										</Button>
									</div>
								{/if}
							</div>
						{/each}
					</div>
				{/if}
			</div>
		</div>
	</div>
</section>
