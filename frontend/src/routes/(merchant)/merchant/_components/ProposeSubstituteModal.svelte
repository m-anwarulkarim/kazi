<script lang="ts">
	/**
	 * ProposeSubstituteModal
	 * Merchant modal for proposing an attractive deal / substitute item when an ordered item is unavailable.
	 */
	import { onMount } from 'svelte';
	import { Sparkles, Tag, Clock, ArrowRight, Check, X, AlertCircle } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Textarea } from '$lib/components/ui/textarea/index.js';
	import { type MerchantOrder, type OrderActions } from '../_lib/orders.svelte';
	import { fetchMenu, type MenuItem } from '../_lib/menu';
	import { formatMoney, tr } from '../_lib/format';
	import { formatNumber, i18n } from '$lib/i18n/index.svelte.js';

	let {
		actions
	}: {
		actions: OrderActions;
	} = $props();

	const order = $derived(actions.substituteTarget);
	const open = $derived(order !== null);
	const busy = $derived(order ? actions.isBusy(order.id) : false);

	let menuItems = $state<MenuItem[]>([]);
	let loadingMenu = $state(false);

	let selectedOriginalItemId = $state('');
	let selectedProposedProductId = $state('');
	let offerPrice = $state<number>(0);
	let merchantNote = $state('');
	let productSearch = $state('');

	const QUICK_NOTES = [
		'অনুপস্থিত আইটেমটির বদলে আকর্ষণীয় ছাড়ে এই সুস্বাদু বিকল্পটি অফার করছি!',
		'ভাইয়া, এই আইটেমটি শেষ, তবে দারুণ ছাড়ে বিকল্প পণ্যটি নিতে পারেন!',
		'Special discount on this premium alternative just for you!'
	];

	// Load menu items when dialog opens
	$effect(() => {
		if (open && order) {
			if (order.items && order.items.length > 0) {
				selectedOriginalItemId = order.items[0].id;
			}
			loadProducts();
			merchantNote = QUICK_NOTES[0];
		}
	});

	async function loadProducts() {
		if (menuItems.length > 0) return;
		loadingMenu = true;
		try {
			const cats = await fetchMenu();
			if (cats) {
				const all: MenuItem[] = [];
				for (const c of cats) {
					for (const it of c.items) {
						if (it.is_available) {
							all.push(it);
						}
					}
				}
				menuItems = all;
				if (all.length > 0 && !selectedProposedProductId) {
					selectedProposedProductId = all[0].id;
					offerPrice = Math.max(10, Math.round(all[0].base_price * 0.85)); // Default 15% discount
				}
			}
		} finally {
			loadingMenu = false;
		}
	}

	const selectedOriginalItem = $derived(
		order?.items.find((it) => it.id === selectedOriginalItemId)
	);

	const selectedProposedProduct = $derived(
		menuItems.find((p) => p.id === selectedProposedProductId)
	);

	// Update default offer price when proposed product changes
	function selectProduct(p: MenuItem) {
		selectedProposedProductId = p.id;
		offerPrice = Math.max(10, Math.round(p.base_price * 0.85)); // 15% attractive offer discount
	}

	const savingsAmount = $derived(
		selectedProposedProduct ? Math.max(0, selectedProposedProduct.base_price - offerPrice) : 0
	);

	const savingsPercent = $derived(
		selectedProposedProduct && selectedProposedProduct.base_price > 0
			? Math.round((savingsAmount / selectedProposedProduct.base_price) * 100)
			: 0
	);

	const filteredProducts = $derived(
		!productSearch.trim()
			? menuItems
			: menuItems.filter((p) =>
					(p.name + ' ' + (p.name_bn || '')).toLowerCase().includes(productSearch.toLowerCase().trim())
				)
	);

	async function handleSubmit() {
		if (!order || !selectedOriginalItemId || !selectedProposedProductId || offerPrice <= 0) return;
		await actions.proposeSubstitute(
			order,
			selectedOriginalItemId,
			selectedProposedProductId,
			offerPrice,
			merchantNote
		);
	}
</script>

{#if open && order}
	<div
		role="dialog"
		aria-modal="true"
		class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60 backdrop-blur-xs animate-in fade-in duration-200"
	>
		<div
			class="bg-white dark:bg-slate-900 rounded-3xl shadow-2xl border border-slate-200 dark:border-slate-800 w-full max-w-xl max-h-[92vh] flex flex-col overflow-hidden text-slate-900 dark:text-slate-100 animate-in zoom-in-95 duration-200"
		>
			<!-- Header -->
			<div class="px-6 py-5 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between bg-gradient-to-r from-purple-50/70 to-indigo-50/70 dark:from-purple-950/20 dark:to-indigo-950/20 shrink-0">
				<div class="flex items-center gap-3">
					<div class="w-10 h-10 rounded-2xl bg-[#5B4DFF] text-white flex items-center justify-center shadow-md shadow-[#5B4DFF]/30">
						<Sparkles class="w-5 h-5" />
					</div>
					<div>
						<h3 class="text-base font-extrabold tracking-tight">
							{tr('Propose Tempting Substitute Deal', 'লোভনীয় বিকল্প অফার পাঠান')}
						</h3>
						<p class="text-xs text-slate-500 font-medium">
							{tr(`Order #${order.order_number}`, `অর্ডার #${order.order_number}`)} • {tr('Live device alert will be sent to customer', 'কাস্টমারের ডিভাইসে ৫ মিনিটের লাইভ অ্যালার্ট যাবে')}
						</p>
					</div>
				</div>
				<button
					type="button"
					onclick={() => actions.cancelSubstitute()}
					class="w-8 h-8 rounded-full flex items-center justify-center text-slate-400 hover:text-slate-600 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors cursor-pointer"
					aria-label={tr('Close', 'বন্ধ করুন')}
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<!-- Body -->
			<div class="p-6 space-y-5 overflow-y-auto custom-scrollbar flex-1">
				<!-- Step 1: Select Missing Item -->
				<div>
					<label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5 uppercase tracking-wider">
						১. {tr('Which ordered item is out of stock?', 'কোন আইটেমটি স্টকে নেই?')}
					</label>
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
						{#each order.items as it}
							<button
								type="button"
								onclick={() => (selectedOriginalItemId = it.id)}
								class="p-3 rounded-2xl border text-left flex items-center justify-between gap-2 transition-all cursor-pointer {selectedOriginalItemId === it.id
									? 'border-rose-400 bg-rose-50/70 dark:bg-rose-950/20 text-rose-900 dark:text-rose-200 ring-2 ring-rose-400/20 font-bold'
									: 'border-slate-200 dark:border-slate-800 hover:border-slate-300 bg-slate-50/50'}"
							>
								<div class="min-w-0">
									<div class="text-xs font-bold truncate">❌ {it.item_name}</div>
									<div class="text-[11px] text-slate-500 font-mono mt-0.5">
										{formatNumber(it.quantity)}× {formatMoney(it.unit_price)}
									</div>
								</div>
								{#if selectedOriginalItemId === it.id}
									<span class="px-2 py-0.5 rounded-full text-[10px] font-extrabold bg-rose-500 text-white shrink-0">
										{tr('Missing', 'অনুপস্থিত')}
									</span>
								{/if}
							</button>
						{/each}
					</div>
				</div>

				<!-- Step 2: Select Replacement Item from Menu -->
				<div>
					<div class="flex items-center justify-between mb-1.5">
						<label class="text-xs font-bold text-slate-700 dark:text-slate-300 uppercase tracking-wider">
							২. {tr('Select substitute product from menu', 'বিকল্প পণ্য বেছে নিন')}
						</label>
						{#if menuItems.length > 5}
							<input
								type="text"
								bind:value={productSearch}
								placeholder={tr('Search menu…', 'মেনু খুঁজুন…')}
								class="h-7 text-xs px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800"
							/>
						{/if}
					</div>

					{#if loadingMenu}
						<div class="p-8 text-center text-xs text-slate-400">
							{tr('Loading menu products…', 'মেনু আইটেম লোড হচ্ছে…')}
						</div>
					{:else if filteredProducts.length === 0}
						<div class="p-4 text-center text-xs text-slate-400 rounded-xl bg-slate-50 border border-slate-200">
							{tr('No available products found in menu.', 'মেনুতে কোনো সক্রিয় আইটেম পাওয়া যায়নি।')}
						</div>
					{:else}
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-2 max-h-44 overflow-y-auto p-1 border border-slate-100 rounded-2xl bg-slate-50/30">
							{#each filteredProducts as p}
								<button
									type="button"
									onclick={() => selectProduct(p)}
									class="p-2.5 rounded-xl border text-left flex items-center justify-between gap-2 transition-all cursor-pointer {selectedProposedProductId === p.id
										? 'border-[#5B4DFF] bg-purple-50/70 dark:bg-purple-950/20 text-[#5B4DFF] ring-2 ring-[#5B4DFF]/20 font-bold'
										: 'border-slate-200 dark:border-slate-800 hover:border-slate-300 bg-white dark:bg-slate-900'}"
								>
									<div class="min-w-0">
										<div class="text-xs font-bold truncate">✨ {i18n.isBangla && p.name_bn ? p.name_bn : p.name}</div>
										<div class="text-[11px] text-slate-500 font-mono mt-0.5">
											{tr('Regular', 'রেগুলার')}: {formatMoney(p.base_price)}
										</div>
									</div>
									{#if selectedProposedProductId === p.id}
										<div class="w-5 h-5 rounded-full bg-[#5B4DFF] text-white flex items-center justify-center shrink-0">
											<Check class="w-3 h-3" />
										</div>
									{/if}
								</button>
							{/each}
						</div>
					{/if}
				</div>

				<!-- Step 3: Set Tempting Deal Price -->
				{#if selectedProposedProduct}
					<div class="p-4 rounded-2xl bg-gradient-to-br from-amber-50/80 to-purple-50/80 dark:from-slate-800 dark:to-slate-800/80 border border-purple-200/80 dark:border-purple-800/40 space-y-3">
						<div class="flex items-center justify-between">
							<span class="text-xs font-bold text-slate-800 dark:text-slate-200 flex items-center gap-1.5">
								<Tag class="w-4 h-4 text-purple-600" />
								৩. {tr('Set Tempting Deal Price (BDT)', 'লোভনীয় অফার মূল্য দিন (টাকা)')}
							</span>
							{#if savingsAmount > 0}
								<span class="px-2 py-0.5 rounded-full text-[11px] font-black bg-emerald-500 text-white animate-pulse">
									{tr(`Save ৳${savingsAmount} (${savingsPercent}% OFF)`, `৳${savingsAmount} ছাড় (${savingsPercent}% সেভ)`)}
								</span>
							{/if}
						</div>

						<div class="flex items-center gap-3">
							<div class="flex-1">
								<div class="text-[11px] text-slate-500 font-medium mb-1">
									{tr('Offer Price (what customer pays):', 'কাস্টমার যা পরিশোধ করবেন:')}
								</div>
								<div class="relative">
									<span class="absolute left-3 top-1/2 -translate-y-1/2 font-bold text-slate-400 font-mono">৳</span>
									<Input
										type="number"
										min="1"
										bind:value={offerPrice}
										class="pl-8 h-10 text-base font-black font-mono rounded-xl border-purple-300 focus-visible:ring-purple-500 bg-white"
									/>
								</div>
							</div>
							<div class="text-right text-xs pt-4 font-mono">
								<span class="text-slate-400 line-through">{formatMoney(selectedProposedProduct.base_price)}</span>
								<div class="text-sm font-black text-purple-600">
									➔ {formatMoney(offerPrice)}
								</div>
							</div>
						</div>
					</div>
				{/if}

				<!-- Step 4: Sweet Merchant Note -->
				<div>
					<label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5 uppercase tracking-wider">
						৪. {tr('Friendly message for the customer', 'কাস্টমারের জন্য বার্তা')}
					</label>
					<Textarea
						rows={2}
						bind:value={merchantNote}
						class="text-xs rounded-xl border-slate-200 dark:border-slate-800 focus-visible:ring-purple-500"
						placeholder={tr('Write an attractive note to convince the customer…', 'কাস্টমারকে উৎসাহিত করতে মিষ্টি মেসেজ লিখুন…')}
					/>
					<div class="flex items-center gap-1.5 mt-2 overflow-x-auto pb-1">
						{#each QUICK_NOTES as qn}
							<button
								type="button"
								onclick={() => (merchantNote = qn)}
								class="text-[10px] px-2.5 py-1 rounded-full border border-slate-200 text-slate-600 hover:bg-slate-100 whitespace-nowrap transition-colors cursor-pointer"
							>
								{qn.substring(0, 30)}…
							</button>
						{/each}
					</div>
				</div>

				<!-- Live Notice -->
				<div class="p-3 rounded-2xl bg-indigo-50/70 dark:bg-indigo-950/30 border border-indigo-200/60 dark:border-indigo-800/40 flex items-center gap-2.5 text-xs text-indigo-700 dark:text-indigo-300">
					<Clock class="w-4 h-4 shrink-0 text-indigo-600" />
					<p class="leading-relaxed">
						{tr(
							'Customer will have 5 minutes to accept the offer or customize. If accepted, the bill updates automatically!',
							'কাস্টমার ৫ মিনিট সময় পাবেন অফার গ্রহণ বা কাস্টমাইজ করতে। গ্রহণ করলে স্বয়ংক্রিয়ভাবে বিল আপডেট হবে!'
						)}
					</p>
				</div>
			</div>

			<!-- Footer -->
			<div class="p-4 px-6 border-t border-slate-100 dark:border-slate-800 flex items-center justify-end gap-2.5 bg-slate-50/60 dark:bg-slate-900/60 shrink-0">
				<Button
					variant="outline"
					size="sm"
					class="rounded-xl border-slate-200 text-xs font-bold cursor-pointer"
					onclick={() => actions.cancelSubstitute()}
					disabled={busy}
				>
					{tr('Cancel', 'বাতিল')}
				</Button>

				<Button
					size="sm"
					class="rounded-xl bg-gradient-to-r from-[#5B4DFF] to-indigo-600 hover:from-purple-700 hover:to-indigo-700 text-white text-xs font-extrabold gap-1.5 px-5 shadow-sm shadow-[#5B4DFF]/30 cursor-pointer"
					onclick={handleSubmit}
					disabled={busy || !selectedOriginalItemId || !selectedProposedProductId || offerPrice <= 0}
				>
					<Sparkles class="w-4 h-4" />
					{busy ? tr('Sending offer…', 'অফার পাঠানো হচ্ছে…') : tr('Send Deal to Customer', 'কাস্টমারকে অফার পাঠান')}
				</Button>
			</div>
		</div>
	</div>
{/if}
