<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, formatPrice, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Dialog from '$lib/components/ui/dialog';
	import { toast } from 'svelte-sonner';
	import {
		Package,
		Plus,
		CalendarOff,
		RefreshCw,
		Pause,
		Play,
		Zap,
		Loader2,
		Search,
		Check,
		ShieldAlert
	} from 'lucide-svelte';

	interface CatalogProduct {
		id: string;
		merchant_id: string;
		merchant_name: string;
		business_type: string;
		name: string;
		name_bn?: string;
		price_bdt: number;
		image_url?: string;
		allergens: string[];
	}

	interface BoxItem {
		id: string;
		product_id: string;
		product_name: string;
		quantity: number;
		unit_price_bdt: number;
		is_swappable: boolean;
	}

	interface SubBox {
		id: string;
		merchant_id: string;
		merchant_name: string;
		name: string;
		box_type: string;
		frequency: string;
		delivery_address?: string;
		delivery_slot?: string;
		price_per_delivery_bdt: number;
		payment_method?: string;
		is_active: boolean;
		next_delivery_at?: string;
		skipped_dates: string[];
		paused_reason?: string;
		total_deliveries: number;
		items: BoxItem[];
	}

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let boxes = $state<SubBox[]>([]);
	let catalog = $state<CatalogProduct[]>([]);
	let catalogSearch = $state('');

	// Create Box Modal
	let createOpen = $state(false);
	let creating = $state(false);
	let boxName = $state('Weekly Family Essentials Box');
	let boxType = $state('grocery');
	let frequency = $state('weekly');
	let deliveryAddress = $state('');
	let paymentMethod = $state('wallet');
	let selectedItems = $state<Record<string, number>>({});

	// Swap Item Modal
	let swapOpen = $state(false);
	let swapping = $state(false);
	let swapTargetBoxId = $state('');
	let swapTargetItemId = $state('');
	let swapTargetMerchantId = $state('');

	// Skip Date & Action states
	let skipInputs = $state<Record<string, string>>({});
	let busyBoxId = $state<string | null>(null);

	const filteredCatalog = $derived.by(() => {
		const q = catalogSearch.trim().toLowerCase();
		if (!q) return catalog;
		return catalog.filter(
			(p) =>
				p.name.toLowerCase().includes(q) ||
				(p.name_bn || '').toLowerCase().includes(q) ||
				p.merchant_name.toLowerCase().includes(q)
		);
	});

	const selectedEstimateBDT = $derived.by(() => {
		let sum = 0;
		for (const p of catalog) {
			const qty = selectedItems[p.id] || 0;
			if (qty > 0) sum += p.price_bdt * qty;
		}
		return sum;
	});

	async function loadAll() {
		loading = true;
		try {
			const [catRes, boxRes] = await Promise.all([
				api.get<CatalogProduct[]>('/subscriptions/catalog'),
				auth.isLoggedIn ? api.get<SubBox[]>('/subscriptions/boxes') : Promise.resolve({ success: true, data: [] })
			]);
			if (catRes.success && Array.isArray(catRes.data)) {
				catalog = catRes.data;
			}
			if (boxRes.success && Array.isArray(boxRes.data)) {
				boxes = boxRes.data;
			}
		} catch {
			// quiet
		} finally {
			loading = false;
		}
	}

	function togglePick(id: string) {
		const cur = selectedItems[id] || 0;
		const next = { ...selectedItems };
		if (cur > 0) delete next[id];
		else next[id] = 1;
		selectedItems = next;
	}

	async function submitCreateBox() {
		const entries = Object.entries(selectedItems).filter(([, qty]) => qty > 0);
		if (!boxName.trim() || entries.length === 0) {
			toast.error(t('p4_enter_a_box_name_and_select'));
			return;
		}
		creating = true;
		try {
			const res = await api.post('/subscriptions/boxes', {
				name: boxName.trim(),
				box_type: boxType,
				frequency,
				delivery_address: deliveryAddress.trim(),
				delivery_slot: '08:00 AM - 10:00 AM',
				payment_method: paymentMethod,
				items: entries.map(([product_id, quantity]) => ({ product_id, quantity }))
			});
			if (res.success) {
				toast.success(t('p4_subscription_box_created'));
				createOpen = false;
				selectedItems = {};
				await loadAll();
			} else {
				toast.error(res.error || 'Failed to create subscription box');
			}
		} finally {
			creating = false;
		}
	}

	async function togglePauseResume(b: SubBox) {
		busyBoxId = b.id;
		try {
			const res = await api.patch(`/subscriptions/boxes/${b.id}/status`, {
				is_active: !b.is_active,
				paused_reason: b.is_active ? 'Paused by customer from app' : ''
			});
			if (res.success) {
				toast.success(
					b.is_active
						? t('p4_box_paused')
						: t('p4_box_resumed')
				);
				await loadAll();
			} else {
				toast.error(res.error || 'Failed to update status');
			}
		} finally {
			busyBoxId = null;
		}
	}

	async function toggleSkipDate(boxId: string, dateStr?: string) {
		const dt = (dateStr || skipInputs[boxId] || new Date(Date.now() + 86400000).toISOString().slice(0, 10)).trim();
		if (!dt) return;
		busyBoxId = boxId;
		try {
			const res = await api.post(`/subscriptions/boxes/${boxId}/skip`, { skip_date: dt });
			if (res.success) {
				toast.success(t('p4_skip_date_p0_updated', { p0: dt }));
				await loadAll();
			} else {
				toast.error(res.error || 'Failed to update skip date');
			}
		} finally {
			busyBoxId = null;
		}
	}

	function openSwapModal(b: SubBox, item: BoxItem) {
		swapTargetBoxId = b.id;
		swapTargetItemId = item.id;
		swapTargetMerchantId = b.merchant_id || '';
		swapOpen = true;
	}

	async function performSwap(newProductId: string) {
		swapping = true;
		try {
			const res = await api.put(`/subscriptions/boxes/${swapTargetBoxId}/items`, {
				box_item_id: swapTargetItemId,
				new_product_id: newProductId,
				quantity: 1
			});
			if (res.success) {
				toast.success(t('p4_item_swapped_successfully'));
				swapOpen = false;
				await loadAll();
			} else {
				toast.error(res.error || 'Failed to swap item');
			}
		} finally {
			swapping = false;
		}
	}

	async function triggerNow(b: SubBox) {
		busyBoxId = b.id;
		try {
			const res = await api.post<{ order_number: string }>(`/subscriptions/boxes/${b.id}/trigger-now`, {});
			if (res.success && res.data) {
				toast.success(
					t('p4_auto_replenish_order_p0_placed', { p0: res.data.order_number })
				);
				await loadAll();
			} else {
				toast.error(res.error || 'Failed to trigger replenishment');
			}
		} finally {
			busyBoxId = null;
		}
	}

	function formatShortDate(iso?: string): string {
		if (!iso) return '—';
		return new Date(iso).toLocaleDateString(isBn ? 'bn-BD' : 'en-US', {
			month: 'short',
			day: 'numeric',
			year: 'numeric'
		});
	}

	onMount(loadAll);
</script>

<svelte:head>
	<title>{t('p4_subscription_boxes_kazi')}</title>
</svelte:head>

<div class="max-w-6xl mx-auto px-4 sm:px-6 py-8 space-y-6">
	<div class="rounded-3xl p-6 sm:p-8 bg-gradient-to-br from-emerald-950 via-slate-900 to-teal-950 text-white border border-[#00EB79]/25 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
		<div class="space-y-1.5">
			<span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-[#00EB79]/20 text-[#00EB79] text-[11px] font-bold">
				<RefreshCw class="w-3.5 h-3.5" />
				{t('p4_autonomous_replenishment')}
			</span>
			<h1 class="text-2xl sm:text-3xl font-black tracking-tight">
				{t('p4_curated_subscription_boxes')}
			</h1>
			<p class="text-xs sm:text-sm text-slate-300 max-w-2xl">
				{t('p4_auto_deliver_fresh_milk_groceries_meals')}
			</p>
		</div>

		{#if auth.isLoggedIn}
			<Button
				type="button"
				onclick={() => (createOpen = true)}
				class="h-11 px-5 rounded-xl bg-[#00EB79] hover:bg-[#00d16b] text-[#04110D] font-black text-sm gap-2 shrink-0 cursor-pointer"
			>
				<Plus class="w-4 h-4" />
				<span>{t('p4_create_subscription_box')}</span>
			</Button>
		{:else}
			<a href="/auth/login">
				<Button class="h-11 px-5 rounded-xl bg-[#00EB79] text-[#04110D] font-black text-sm">
					{t('p4_sign_in_to_subscribe')}
				</Button>
			</a>
		{/if}
	</div>

	{#if loading}
		<div class="py-16 flex items-center justify-center gap-2 text-slate-400">
			<Loader2 class="w-5 h-5 animate-spin text-[#00EB79]" />
			<span class="text-sm">{t('p4_loading_boxes_catalog')}</span>
		</div>
	{:else}
		{#if auth.isLoggedIn}
			{#if boxes.length === 0}
				<Card class="rounded-3xl border-slate-200/80 dark:border-slate-800">
					<CardContent class="py-14 text-center space-y-3">
						<Package class="w-12 h-12 mx-auto text-slate-300 dark:text-slate-600" />
						<h2 class="text-lg font-black text-slate-900 dark:text-white">
							{t('p4_no_subscription_boxes_yet')}
						</h2>
						<p class="text-xs text-slate-500 max-w-md mx-auto">
							{t('p4_build_your_first_recurring_box_from')}
						</p>
						<Button type="button" onclick={() => (createOpen = true)} class="bg-[#00EB79] text-[#04110D] font-bold rounded-xl h-10 px-5 text-xs">
							{t('p4_build_your_first_box')}
						</Button>
					</CardContent>
				</Card>
			{:else}
				<div class="grid grid-cols-1 lg:grid-cols-2 gap-5">
					{#each boxes as box}
						<Card class={`rounded-3xl border shadow-sm transition ${box.is_active ? 'border-emerald-200 dark:border-emerald-800/60 bg-white dark:bg-slate-900' : 'border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/60 opacity-90'}`}>
							<CardContent class="p-5 sm:p-6 space-y-4">
								<div class="flex items-start justify-between gap-3">
									<div>
										<div class="flex items-center gap-2 flex-wrap">
											<span class={`text-[10px] font-black uppercase px-2.5 py-0.5 rounded-full ${box.is_active ? 'bg-[#00EB79]/20 text-emerald-700 dark:text-[#00EB79]' : 'bg-amber-100 text-amber-800 dark:bg-amber-950/60 dark:text-amber-300'}`}>
												{box.is_active ? (t('p4_active')) : (t('p4_paused'))}
											</span>
											<span class="text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300">
												{box.frequency}
											</span>
										</div>
										<h3 class="text-lg font-black text-slate-900 dark:text-white mt-1.5">{box.name}</h3>
										<p class="text-xs text-slate-500">{box.merchant_name} · {box.total_deliveries} deliveries completed</p>
									</div>
									<div class="text-right">
										<p class="text-lg font-black text-slate-900 dark:text-white">{formatPrice(box.price_per_delivery_bdt)}</p>
										<p class="text-[11px] text-slate-400">Next: {formatShortDate(box.next_delivery_at)}</p>
									</div>
								</div>

								<div class="space-y-2 border-t border-b border-slate-100 dark:border-slate-800 py-3">
									{#each box.items || [] as item}
										<div class="flex items-center justify-between gap-2 text-xs">
											<div class="min-w-0">
												<span class="font-bold text-slate-800 dark:text-slate-100">{item.quantity}× {item.product_name}</span>
												<span class="text-slate-400 ml-1.5">({formatPrice(item.unit_price_bdt)})</span>
											</div>
											{#if item.is_swappable}
												<button
													type="button"
													onclick={() => openSwapModal(box, item)}
													class="text-[11px] font-bold text-[#00c766] hover:underline shrink-0 cursor-pointer"
												>
													{t('p4_swap_item')}
												</button>
											{/if}
										</div>
									{/each}
								</div>

								{#if box.skipped_dates?.length > 0}
									<div class="flex items-center gap-1.5 flex-wrap">
										<span class="text-[11px] font-bold text-slate-500">{t('p4_skipped')}</span>
										{#each box.skipped_dates as sd}
											<button
												type="button"
												onclick={() => toggleSkipDate(box.id, sd)}
												class="px-2 py-0.5 rounded-lg bg-amber-100 dark:bg-amber-950/50 text-amber-800 dark:text-amber-300 text-[10px] font-bold cursor-pointer"
												title="Click to unskip"
											>
												{sd} ×
											</button>
										{/each}
									</div>
								{/if}

								<div class="flex flex-wrap items-center gap-2">
									<input
										type="date"
										bind:value={skipInputs[box.id]}
										class="px-2.5 py-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs text-slate-800 dark:text-white"
									/>
									<Button
										type="button"
										variant="outline"
										size="sm"
										disabled={busyBoxId === box.id}
										onclick={() => toggleSkipDate(box.id)}
										class="rounded-xl text-xs h-8 gap-1 cursor-pointer"
									>
										<CalendarOff class="w-3.5 h-3.5" />
										<span>{t('p4_skip_date')}</span>
									</Button>
									<Button
										type="button"
										variant="outline"
										size="sm"
										disabled={busyBoxId === box.id}
										onclick={() => togglePauseResume(box)}
										class="rounded-xl text-xs h-8 gap-1 cursor-pointer"
									>
										{#if box.is_active}
											<Pause class="w-3.5 h-3.5" /><span>{t('p4_pause')}</span>
										{:else}
											<Play class="w-3.5 h-3.5" /><span>{t('p4_resume')}</span>
										{/if}
									</Button>
									<Button
										type="button"
										size="sm"
										disabled={busyBoxId === box.id || !box.is_active}
										onclick={() => triggerNow(box)}
										class="rounded-xl text-xs h-8 bg-[#00EB79] hover:bg-[#00d16b] text-[#04110D] font-bold gap-1 ml-auto cursor-pointer"
									>
										{#if busyBoxId === box.id}<Loader2 class="w-3.5 h-3.5 animate-spin" />{:else}<Zap class="w-3.5 h-3.5" />{/if}
										<span>{t('p4_replenish_now')}</span>
									</Button>
								</div>
							</CardContent>
						</Card>
					{/each}
				</div>
			{/if}
		{/if}

		<!-- Public Subscription Catalog Preview -->
		<div class="space-y-3 pt-2">
			<div class="flex items-center justify-between flex-wrap gap-2">
				<h2 class="text-lg font-black text-slate-900 dark:text-white">
					{t('p4_eligible_essentials_meal_catalog')}
				</h2>
				<div class="relative w-full sm:w-64">
					<Search class="w-4 h-4 text-slate-400 absolute left-3 top-2.5" />
					<input
						type="text"
						bind:value={catalogSearch}
						placeholder={t('p4_search_products_or_stores')}
						class="w-full pl-9 pr-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs text-slate-900 dark:text-white"
					/>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-3.5">
				{#each filteredCatalog.slice(0, 12) as item}
					<div class="rounded-2xl p-3.5 bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 space-y-2 flex flex-col justify-between">
						<div>
							<p class="text-[10px] font-bold text-[#00c766] truncate">{item.merchant_name}</p>
							<h3 class="text-xs sm:text-sm font-bold text-slate-900 dark:text-white truncate">{isBn && item.name_bn ? item.name_bn : item.name}</h3>
							<p class="text-sm font-black text-slate-900 dark:text-white mt-1">{formatPrice(item.price_bdt)}</p>
							{#if item.allergens?.length > 0}
								<p class="text-[10px] text-rose-500 mt-1 inline-flex items-center gap-1">
									<ShieldAlert class="w-3 h-3" /> {item.allergens.join(', ')}
								</p>
							{/if}
						</div>
						{#if auth.isLoggedIn}
							<Button
								type="button"
								variant="outline"
								size="sm"
								onclick={() => {
									selectedItems = { [item.id]: 1 };
									boxName = `${item.name} Auto-Box`;
									createOpen = true;
								}}
								class="w-full rounded-xl text-xs h-8 font-bold cursor-pointer"
							>
								{t('p4_subscribe_to_item')}
							</Button>
						{/if}
					</div>
				{/each}
			</div>
		</div>
	{/if}
</div>

<Dialog.Root bind:open={createOpen}>
	<Dialog.Content class="max-w-xl max-h-[90vh] overflow-y-auto rounded-3xl">
		<Dialog.Header>
			<Dialog.Title class="text-lg font-black">{t('p4_build_custom_subscription_box')}</Dialog.Title>
		</Dialog.Header>
		<div class="space-y-4 py-2">
			<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
				<div class="space-y-1">
					<label for="sub-name" class="text-xs font-bold text-slate-600 dark:text-slate-300">{t('p4_box_name')}</label>
					<input id="sub-name" type="text" bind:value={boxName} class="w-full px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs sm:text-sm" />
				</div>
				<div class="space-y-1">
					<label for="sub-freq" class="text-xs font-bold text-slate-600 dark:text-slate-300">{t('p4_frequency')}</label>
					<select id="sub-freq" bind:value={frequency} class="w-full px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs sm:text-sm">
						<option value="daily">{t('p4_daily')}</option>
						<option value="weekly">{t('p4_weekly')}</option>
						<option value="biweekly">{t('p4_biweekly')}</option>
						<option value="monthly">{t('p4_monthly')}</option>
					</select>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
				<div class="space-y-1">
					<label for="sub-addr" class="text-xs font-bold text-slate-600 dark:text-slate-300">{t('p4_delivery_address')}</label>
					<input id="sub-addr" type="text" bind:value={deliveryAddress} placeholder="Enter delivery address" class="w-full px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs sm:text-sm" />
				</div>
				<div class="space-y-1">
					<label for="sub-pay" class="text-xs font-bold text-slate-600 dark:text-slate-300">{t('p4_payment')}</label>
					<select id="sub-pay" bind:value={paymentMethod} class="w-full px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs sm:text-sm">
						<option value="wallet">KAZI Wallet (Auto-Debit)</option>
						<option value="cod">Cash on Delivery</option>
					</select>
				</div>
			</div>

			<div class="space-y-2">
				<p class="text-xs font-bold text-slate-600 dark:text-slate-300">{t('p4_select_items')} ({Object.keys(selectedItems).length} selected · {formatPrice(selectedEstimateBDT)})</p>
				<div class="max-h-52 overflow-y-auto space-y-1.5 border border-slate-200 dark:border-slate-700 rounded-2xl p-2">
					{#each catalog.slice(0, 30) as cat}
						{@const picked = (selectedItems[cat.id] || 0) > 0}
						<button
							type="button"
							onclick={() => togglePick(cat.id)}
							class={`w-full flex items-center justify-between px-3 py-2 rounded-xl text-left text-xs transition cursor-pointer ${picked ? 'bg-[#00EB79]/20 border border-[#00EB79]' : 'hover:bg-slate-100 dark:hover:bg-slate-800'}`}
						>
							<span class="truncate pr-2 font-semibold">{cat.name} <span class="text-slate-400">({cat.merchant_name})</span></span>
							<span class="font-bold shrink-0 inline-flex items-center gap-1.5">
								{formatPrice(cat.price_bdt)}
								{#if picked}<Check class="w-3.5 h-3.5 text-[#00c766]" />{/if}
							</span>
						</button>
					{/each}
				</div>
			</div>
		</div>
		<Dialog.Footer>
			<Button type="button" variant="outline" onclick={() => (createOpen = false)}>{t('p4_cancel')}</Button>
			<Button type="button" disabled={creating} onclick={submitCreateBox} class="bg-[#00EB79] text-[#04110D] font-black">
				{#if creating}<Loader2 class="w-4 h-4 animate-spin mr-1" />{/if}
				<span>{t('p4_start_subscription')}</span>
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={swapOpen}>
	<Dialog.Content class="max-w-lg max-h-[85vh] overflow-y-auto rounded-3xl">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black">{t('p4_swap_box_item')}</Dialog.Title>
		</Dialog.Header>
		<div class="space-y-2 py-2 max-h-80 overflow-y-auto">
			{#each catalog.filter((c) => !swapTargetMerchantId || c.merchant_id === swapTargetMerchantId) as alt}
				<button
					type="button"
					disabled={swapping}
					onclick={() => performSwap(alt.id)}
					class="w-full flex items-center justify-between px-3.5 py-2.5 rounded-xl border border-slate-200 dark:border-slate-700 hover:border-[#00EB79] text-left text-xs cursor-pointer"
				>
					<span class="font-bold truncate pr-2">{alt.name}</span>
					<span class="font-black text-[#00c766] shrink-0">{formatPrice(alt.price_bdt)}</span>
				</button>
			{/each}
		</div>
	</Dialog.Content>
</Dialog.Root>
