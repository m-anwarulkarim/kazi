<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { cart, type SourcingCartItem } from '$lib/stores/cart.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import AddressSearch, { type AddressSuggestion } from '$lib/components/shared/address-search.svelte';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		ShieldCheck,
		Clock,
		Package,
		Wallet,
		FileText,
		MapPin,
		Phone,
		Minus,
		Plus,
		CheckCircle2,
		Loader2,
		Trash2,
		Globe2,
		Truck,
		AlertTriangle
	} from 'lucide-svelte';

	let fallbackDraft = $state<SourcingCartItem | null>(null);
	let guestName = $state('');
	let guestEmail = $state('');
	let deliveryAddress = $state('');
	let deliveryLat = $state<number | null>(null);
	let deliveryLng = $state<number | null>(null);
	let selectedPostcode = $state('');
	let customerPhone = $state('');
	let deliveryNotes = $state('');
	let paymentMethod = $state<'wallet' | 'cod_advance_pending'>(auth.isLoggedIn ? 'wallet' : 'cod_advance_pending');
	let submitting = $state(false);
	let confirmedOrders = $state<Array<{ id: string; order_code: string; guest_token?: string; title: string; total_price_minor: number; currency: string }>>([]);

	const ph = $derived(getCountryPlaceholders(country.code));

	const checkoutItems = $derived<SourcingCartItem[]>(
		cart.sourcingItems.length > 0
			? cart.sourcingItems
			: fallbackDraft
				? [fallbackDraft]
				: []
	);
	const totalUnits = $derived(checkoutItems.reduce((sum, it) => sum + (it.quantity || 1), 0));
	const deliveryTotalMinor = $derived(
		checkoutItems.reduce((sum, it) => sum + (it.delivery_charge_minor ?? 0) * (it.quantity || 1), 0)
	);
	const itemsSubtotalMinor = $derived(
		checkoutItems.reduce((sum, it) => {
			const qty = it.quantity || 1;
			const del = it.delivery_charge_minor ?? 0;
			const unitItem =
				it.item_price_minor != null && it.item_price_minor > 0
					? it.item_price_minor
					: Math.max(0, (it.total_price_minor || 0) - del);
			return sum + unitItem * qty;
		}, 0)
	);
	const totalMinor = $derived(
		checkoutItems.reduce((sum, it) => sum + (it.total_price_minor || 0) * (it.quantity || 1), 0)
	);
	const hasAdminQuoteItem = $derived(
		checkoutItems.some((it) => Boolean(it.requires_admin_quote) || it.advance_mode === 'admin_quote')
	);
	const isFullPayment = $derived(
		!hasAdminQuoteItem &&
			checkoutItems.length > 0 &&
			checkoutItems.every((it) => it.advance_mode === 'full_payment' || (it.advance_pct ?? 0) >= 100)
	);
	const advanceMinor = $derived(
		checkoutItems.reduce((sum, it) => {
			if (it.requires_admin_quote || it.advance_mode === 'admin_quote') return sum;
			const lineTotal = (it.total_price_minor || 0) * (it.quantity || 1);
			if (it.advance_mode === 'full_payment' || (it.advance_pct ?? 0) >= 100) return sum + lineTotal;
			return sum + Math.round((lineTotal * (it.advance_pct || 0)) / 100);
		}, 0)
	);
	const balanceMinor = $derived(Math.max(0, totalMinor - advanceMinor));
	const primaryCurrency = $derived(checkoutItems[0]?.currency);
	const avgAdvancePct = $derived(
		totalMinor > 0 ? Math.round((advanceMinor / totalMinor) * 100) : (checkoutItems[0]?.advance_pct || 0)
	);

	function fmtMoney(minor: number, cur?: string): string {
		const code = (cur || primaryCurrency || country.current?.currency_code || 'BDT').toUpperCase();
		const sym = code === 'GBP' ? '£' : code === 'USD' ? '$' : code === 'EUR' ? '€' : '৳';
		return `${sym}${(minor / 100).toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
	}

	function changeQty(item: SourcingCartItem, nextQty: number) {
		if (cart.sourcingItems.length > 0) {
			cart.updateSourcingQuantity(item.candidate_key, nextQty);
		} else if (fallbackDraft) {
			if (nextQty <= 0) {
				fallbackDraft = null;
			} else {
				fallbackDraft = { ...fallbackDraft, quantity: Math.min(20, nextQty) };
			}
		}
	}

	function removeItem(candidateKey: string) {
		if (cart.sourcingItems.length > 0) {
			cart.removeSourcingItem(candidateKey);
		} else {
			fallbackDraft = null;
		}
	}

	onMount(() => {
		if (cart.sourcingItems.length === 0) {
			try {
				const raw = sessionStorage.getItem('kazi_concierge_draft');
				if (raw) {
					const parsed = JSON.parse(raw);
					fallbackDraft = { ...parsed, quantity: parsed.quantity || 1 };
				}
			} catch {
				fallbackDraft = null;
			}
		}
		deliveryAddress = userLocation.address || userLocation.areaName || '';
		customerPhone = auth.user?.phone || '';
		if (!auth.isLoggedIn && paymentMethod === 'wallet') {
			paymentMethod = 'cod_advance_pending';
		}
	});

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (checkoutItems.length === 0 || submitting) return;
		if (!auth.isLoggedIn) {
			if (guestName.trim().length < 2) {
				toast.error('Please enter your full name');
				return;
			}
			if (customerPhone.trim().length < 6) {
				toast.error('Please enter a valid contact phone number');
				return;
			}
		}
		if (deliveryAddress.trim().length < 5) {
			toast.error('Please enter your complete delivery address');
			return;
		}
		submitting = true;
		try {
			const placed: Array<{ id: string; order_code: string; guest_token?: string; title: string; total_price_minor: number; currency: string }> = [];
			for (const item of checkoutItems) {
				const res = await api.post<{ id: string; order_code: string; guest_token?: string; title: string; total_price_minor: number; currency: string }>('/sourcing/orders', {
					candidate_key: item.candidate_key,
					quantity: item.quantity || 1,
					delivery_address: deliveryAddress.trim(),
					...(deliveryLat != null && deliveryLng != null ? { delivery_lat: deliveryLat, delivery_lng: deliveryLng } : {}),
					delivery_notes: deliveryNotes.trim(),
					customer_phone: customerPhone.trim(),
					...(!auth.isLoggedIn
						? {
								guest_name: guestName.trim(),
								guest_phone: customerPhone.trim(),
								guest_email: guestEmail.trim() || undefined
							}
						: {}),
					payment_method: auth.isLoggedIn ? paymentMethod : 'cod_advance_pending',
					country_code: country.code || 'BD'
				});
				if (!res.success) {
					toast.error(res.message || `Failed to place order for ${item.title}`);
					return;
				}
				if (res.data) {
					placed.push({
						id: res.data.id,
						order_code: res.data.order_code,
						guest_token: res.data.guest_token,
						title: res.data.title || item.title,
						total_price_minor: res.data.total_price_minor || (item.total_price_minor * (item.quantity || 1)),
						currency: res.data.currency || item.currency
					});
				}
			}
			if (cart.sourcingItems.length > 0) {
				cart.clearSourcing();
			}
			try {
				sessionStorage.removeItem('kazi_concierge_draft');
			} catch {
				// ignore
			}
			if (!auth.isLoggedIn && placed.length > 0) {
				try {
					const prev = JSON.parse(localStorage.getItem('kazi_guest_sourcing_orders') || '[]');
					const merged = [...placed.map((p) => ({ ...p, created_at: new Date().toISOString() })), ...(Array.isArray(prev) ? prev : [])].slice(0, 20);
					localStorage.setItem('kazi_guest_sourcing_orders', JSON.stringify(merged));
				} catch {
					// ignore
				}
				confirmedOrders = placed;
				toast.success('Order placed! Save your order code to track delivery.');
				return;
			}
			toast.success(
				placed.length > 1
					? `${placed.length} Verified Sourcing orders placed successfully!`
					: 'Verified Sourcing order placed successfully!'
			);
			await goto('/orders?tab=sourcing');
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Failed to place order');
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title>Concierge Sourcing Checkout | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen bg-slate-50 dark:bg-slate-950 py-6 sm:py-10 px-4">
	<div class="mx-auto max-w-3xl space-y-5">
		<div class="flex items-center gap-3">
			<a
				href="/search"
				class="inline-flex h-10 w-10 items-center justify-center rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800"
			>
				<ArrowLeft class="h-4 w-4" />
			</a>
			<div>
				<h1 class="text-lg sm:text-xl font-black text-slate-900 dark:text-white">
					KAZI Verified Sourcing Checkout
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					All-inclusive landed price — Sourced &amp; Delivered by KAZI.
				</p>
			</div>
		</div>

		{#if confirmedOrders.length > 0}
			<section class="rounded-2xl border border-emerald-300 dark:border-emerald-800 bg-white dark:bg-slate-900 p-6 space-y-4 shadow-sm">
				<div class="flex items-center gap-3">
					<div class="h-11 w-11 rounded-2xl bg-emerald-100 dark:bg-emerald-950 flex items-center justify-center text-emerald-600 dark:text-[#00EB79] shrink-0">
						<CheckCircle2 class="h-6 w-6" />
					</div>
					<div>
						<h2 class="text-base font-black text-slate-900 dark:text-white">Order Confirmed!</h2>
						<p class="text-xs text-slate-500 dark:text-slate-400">
							Thank you, {guestName || 'Guest'}. Save your order code(s) below — our sourcing team will confirm shortly.
						</p>
					</div>
				</div>
				<div class="divide-y divide-slate-100 dark:divide-slate-800 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 px-4">
					{#each confirmedOrders as ord (ord.id)}
						<div class="py-3 flex flex-wrap items-center justify-between gap-2 text-xs">
							<div class="min-w-0">
								<p class="font-bold text-slate-900 dark:text-white truncate">{ord.title}</p>
								<p class="font-mono text-[11px] font-bold text-emerald-700 dark:text-emerald-400 mt-0.5">
									Order Code: {ord.order_code}
								</p>
							</div>
							<span class="font-mono font-black text-slate-900 dark:text-white">
								{fmtMoney(ord.total_price_minor, ord.currency)}
							</span>
						</div>
					{/each}
				</div>
				<div class="flex flex-wrap items-center justify-between gap-3 pt-1">
					<a href="/search">
						<Button variant="outline" class="rounded-xl text-xs font-bold">Continue Shopping</Button>
					</a>
					<a href="/auth/login">
						<Button class="bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] font-black rounded-xl text-xs">
							Sign in to View All Orders
						</Button>
					</a>
				</div>
			</section>
		{:else if checkoutItems.length === 0}
			<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-10 text-center space-y-3">
				<Package class="h-10 w-10 text-slate-300 mx-auto" />
				<p class="text-sm font-bold text-slate-700 dark:text-slate-200">No sourcing item selected</p>
				<p class="text-xs text-slate-400">Search for a product first and click "Add to Cart" on a Verified Sourcing card.</p>
				<a href="/search">
					<Button class="bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] font-black rounded-xl text-xs">
						Back to Search
					</Button>
				</a>
			</div>
		{:else}
			<form onsubmit={handleSubmit} class="space-y-5">
				<!-- Item(s) Summary -->
				<section class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 sm:p-5 divide-y divide-slate-100 dark:divide-slate-800">
					{#each checkoutItems as item (item.candidate_key)}
						<div class="py-3.5 first:pt-0 last:pb-0 space-y-3">
							<div class="flex gap-3.5">
								{#if item.image_url}
									<img src={item.image_url} alt={item.title} class="h-20 w-20 shrink-0 rounded-xl border border-slate-200 dark:border-slate-700 object-cover" />
								{:else}
									<div class="flex h-20 w-20 shrink-0 items-center justify-center rounded-xl border border-dashed border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-300">
										<Package class="h-7 w-7" />
									</div>
								{/if}
								<div class="min-w-0 flex-1 space-y-1.5">
									<div class="flex flex-wrap items-center justify-between gap-1.5">
										<div class="flex flex-wrap items-center gap-1.5">
											<span class="inline-flex items-center gap-1 rounded-md bg-emerald-50 dark:bg-emerald-950/50 px-2 py-0.5 text-[10px] font-bold text-emerald-700 dark:text-emerald-300">
												<ShieldCheck class="h-3 w-3" />
												{item.badge || 'Verified Sourcing'}
											</span>
											{#if item.origin_country}
												<span class="inline-flex items-center gap-1 rounded-md bg-indigo-50 dark:bg-indigo-950/50 px-2 py-0.5 text-[10px] font-bold text-indigo-700 dark:text-indigo-300">
													<Globe2 class="h-3 w-3" />
													Origin: {item.origin_country}
												</span>
											{/if}
											{#if item.eta_label}
												<span class="inline-flex items-center gap-1 rounded-md bg-slate-100 dark:bg-slate-800 px-2 py-0.5 text-[10px] font-bold text-slate-600 dark:text-slate-300">
													<Clock class="h-3 w-3" />
													ETA: {item.eta_label}
												</span>
											{/if}
											{#if item.requires_admin_quote || item.advance_mode === 'admin_quote'}
												<span class="inline-flex items-center gap-1 rounded-md bg-amber-50 dark:bg-amber-950/60 border border-amber-200 dark:border-amber-800 px-2 py-0.5 text-[10px] font-bold text-amber-800 dark:text-amber-300">
													Admin Quotation Required
												</span>
											{:else if item.advance_mode === 'full_payment' || (item.advance_pct ?? 0) >= 100}
												<span class="inline-flex items-center gap-1 rounded-md bg-indigo-50 dark:bg-indigo-950/60 px-2 py-0.5 text-[10px] font-bold text-indigo-700 dark:text-indigo-300">
													100% Full Payment
												</span>
											{:else if item.advance_pct > 0}
												<span class="inline-flex items-center gap-1 rounded-md bg-emerald-50 dark:bg-emerald-950/50 px-2 py-0.5 text-[10px] font-bold text-emerald-700 dark:text-emerald-400">
													{item.advance_pct}% Advance
												</span>
											{/if}
										</div>
										<button
											type="button"
											onclick={() => removeItem(item.candidate_key)}
											class="text-slate-400 hover:text-rose-600 p-1 cursor-pointer"
											aria-label="Remove item"
										>
											<Trash2 class="h-3.5 w-3.5" />
										</button>
									</div>
									<h2 class="text-sm font-black text-slate-900 dark:text-white">{item.title}</h2>
									{#if item.brand}
										<p class="text-xs text-slate-500">{item.brand}</p>
									{/if}
								</div>
							</div>

							<div class="flex flex-wrap items-center justify-between gap-3">
								<div class="flex flex-wrap items-center gap-2 text-xs">
									<span class="font-bold font-mono text-slate-800 dark:text-slate-200">
										{fmtMoney(
											((item.item_price_minor != null && item.item_price_minor > 0
												? item.item_price_minor
												: Math.max(0, (item.total_price_minor || 0) - (item.delivery_charge_minor ?? 0))) *
												(item.quantity || 1)),
											item.currency
										)}
									</span>
									{#if item.delivery_charge_minor === 0}
										<span class="inline-flex items-center gap-1 rounded-md bg-emerald-100 dark:bg-emerald-950/70 border border-emerald-200 dark:border-emerald-800 px-1.5 py-0.5 text-[10px] font-black text-emerald-700 dark:text-emerald-300">
											<Truck class="h-3 w-3" />
											Free Delivery
										</span>
									{:else if (item.delivery_charge_minor ?? 0) > 0}
										<span class="font-mono text-[11px] text-slate-500">
											+ Delivery: {fmtMoney((item.delivery_charge_minor ?? 0) * (item.quantity || 1), item.currency)}
										</span>
									{/if}
								</div>
								<div class="inline-flex items-center gap-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 p-1">
									<button
										type="button"
										onclick={() => changeQty(item, (item.quantity || 1) - 1)}
										class="h-7 w-7 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-200 cursor-pointer"
									>
										<Minus class="h-3.5 w-3.5" />
									</button>
									<span class="w-8 text-center text-xs font-black font-mono text-slate-900 dark:text-white">{item.quantity || 1}</span>
									<button
										type="button"
										onclick={() => changeQty(item, (item.quantity || 1) + 1)}
										class="h-7 w-7 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-200 cursor-pointer"
									>
										<Plus class="h-3.5 w-3.5" />
									</button>
								</div>
							</div>
						</div>
					{/each}
				</section>

				<!-- Delivery Details -->
				<section class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 sm:p-5 space-y-3.5">
					<h3 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
						<MapPin class="h-4 w-4 text-[#00EB79]" />
						<span>Delivery Details</span>
					</h3>
					{#if !auth.isLoggedIn}
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
							<div class="space-y-1">
								<label for="g-name" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Full Name *</label>
								<Input id="g-name" bind:value={guestName} placeholder="Your full name" required />
							</div>
							<div class="space-y-1">
								<label for="g-email" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Email (optional)</label>
								<Input id="g-email" type="email" bind:value={guestEmail} placeholder="you@example.com" />
							</div>
						</div>
					{/if}
					<div class="space-y-1">
						<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">Full Delivery Address *</span>
						<AddressSearch
							bind:value={deliveryAddress}
							countryCode={country.code}
							biasLat={userLocation.lat}
							biasLng={userLocation.lng}
							placeholder={ph.address || 'Search street, area, postcode, or Plus Code...'}
							inputClass="w-full h-10 pl-9 pr-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950/60 text-slate-900 dark:text-white text-sm placeholder:text-slate-400 focus:border-[#00EB79] focus:outline-none focus:ring-2 focus:ring-[#00EB79]/25"
							onselect={(place: AddressSuggestion) => {
								deliveryAddress = place.display_name;
								deliveryLat = place.lat;
								deliveryLng = place.lng;
								selectedPostcode = place.postcode || '';
							}}
						/>
						{#if selectedPostcode || (deliveryLat != null && deliveryLng != null)}
							<p class="text-[11px] font-medium text-emerald-600 dark:text-emerald-400 flex items-center gap-1.5 pt-0.5">
								<MapPin class="h-3 w-3 shrink-0" />
								<span>
									Pinned{selectedPostcode ? ` · Postcode: ${selectedPostcode}` : ''}
								</span>
							</p>
						{/if}
					</div>
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
						<div class="space-y-1">
							<label for="c-phone" class="block text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center gap-1">
								<Phone class="h-3 w-3 text-slate-400" /> Contact Phone {!auth.isLoggedIn ? '*' : ''}
							</label>
							<Input id="c-phone" type="tel" bind:value={customerPhone} placeholder={ph.phone} required={!auth.isLoggedIn} />
						</div>
						<div class="space-y-1">
							<label for="c-notes" class="block text-xs font-bold text-slate-700 dark:text-slate-300">Notes (optional)</label>
							<Input id="c-notes" bind:value={deliveryNotes} placeholder={ph.note} />
						</div>
					</div>
				</section>

				<!-- Payment Method & Price Breakdown -->
				<section class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 sm:p-5 space-y-4">
					<h3 class="text-sm font-black text-slate-900 dark:text-white">Payment Method</h3>
					<div class="grid grid-cols-1 {auth.isLoggedIn ? 'sm:grid-cols-2' : ''} gap-2.5">
						{#if auth.isLoggedIn}
							<button
								type="button"
								onclick={() => (paymentMethod = 'wallet')}
								class="rounded-xl border p-3 text-left transition-all cursor-pointer {paymentMethod === 'wallet'
									? 'border-[#00EB79] bg-emerald-50/70 dark:bg-emerald-950/30'
									: 'border-slate-200 dark:border-slate-700'}"
							>
								<div class="flex items-center gap-2 text-xs font-black text-slate-900 dark:text-white">
									<Wallet class="h-4 w-4 text-emerald-600" />
									<span>Pay Advance via KAZI Wallet</span>
								</div>
								<p class="text-[11px] text-slate-500 mt-1">Instant confirmation — we start purchasing right away.</p>
							</button>
						{/if}
						<button
							type="button"
							onclick={() => (paymentMethod = 'cod_advance_pending')}
							class="rounded-xl border p-3 text-left transition-all cursor-pointer {paymentMethod === 'cod_advance_pending'
								? 'border-[#00EB79] bg-emerald-50/70 dark:bg-emerald-950/30'
								: 'border-slate-200 dark:border-slate-700'}"
						>
							<div class="flex items-center gap-2 text-xs font-black text-slate-900 dark:text-white">
								<FileText class="h-4 w-4 text-indigo-600" />
								<span>Cash on Delivery / Pay on Confirmation</span>
							</div>
							<p class="text-[11px] text-slate-500 mt-1">Lock your order now — KAZI confirms availability before payment.</p>
						</button>
					</div>

					<div class="rounded-xl bg-slate-50 dark:bg-slate-950/70 border border-slate-100 dark:border-slate-800 p-3.5 space-y-2 text-xs">
						<div class="flex justify-between">
							<span class="text-slate-500">Items Subtotal ({totalUnits}x)</span>
							<span class="font-mono font-semibold text-slate-800 dark:text-slate-200">{fmtMoney(itemsSubtotalMinor)}</span>
						</div>
						<div class="flex justify-between items-center">
							<span class="text-slate-500">Delivery Charge</span>
							{#if deliveryTotalMinor === 0}
								<span class="inline-flex items-center gap-1 rounded-md bg-emerald-100 dark:bg-emerald-950/70 border border-emerald-200 dark:border-emerald-800 px-2 py-0.5 text-[10px] font-black text-emerald-700 dark:text-emerald-300">
									<Truck class="h-3 w-3" />
									Free Delivery
								</span>
							{:else}
								<span class="font-mono font-semibold text-slate-800 dark:text-slate-200">{fmtMoney(deliveryTotalMinor)}</span>
							{/if}
						</div>
						<div class="flex justify-between border-t border-slate-200/70 dark:border-slate-800 pt-2">
							<span class="font-bold text-slate-700 dark:text-slate-200">All-Inclusive Landed Total</span>
							<span class="font-mono font-black text-slate-900 dark:text-white">{fmtMoney(totalMinor)}</span>
						</div>
						{#if hasAdminQuoteItem}
							<div class="flex items-start gap-2 rounded-lg border border-amber-200 dark:border-amber-800/70 bg-amber-50 dark:bg-amber-950/40 p-2.5 text-[11px] text-amber-900 dark:text-amber-200">
								<AlertTriangle class="h-4 w-4 text-amber-600 shrink-0 mt-0.5" />
								<div>
									<p class="font-black">Admin Quotation Required</p>
									<p class="text-[10px] opacity-85">
										This high-value order requires a custom KAZI Admin quote. Submit now — no payment will be captured until Admin confirms your final quotation.
									</p>
								</div>
							</div>
						{:else if isFullPayment}
							<div class="flex justify-between text-indigo-700 dark:text-indigo-300 font-bold pt-1">
								<span>100% Full Payment Due Now</span>
								<span class="font-mono">{fmtMoney(totalMinor)}</span>
							</div>
							<div class="flex justify-between text-slate-500">
								<span>Balance Payable on Delivery</span>
								<span class="font-mono">{fmtMoney(0)}</span>
							</div>
						{:else}
							<div class="flex justify-between text-emerald-700 dark:text-emerald-400 font-bold pt-1">
								<span>Advance Due Now ({avgAdvancePct}%)</span>
								<span class="font-mono">{fmtMoney(advanceMinor)}</span>
							</div>
							<div class="flex justify-between text-slate-500">
								<span>Balance Payable on Delivery</span>
								<span class="font-mono">{fmtMoney(balanceMinor)}</span>
							</div>
						{/if}
					</div>

					<Button
						type="submit"
						disabled={submitting}
						class="w-full h-11 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] font-black text-xs gap-2 cursor-pointer"
					>
						{#if submitting}
							<Loader2 class="h-4 w-4 animate-spin" />
							<span>Placing Order...</span>
						{:else}
							<CheckCircle2 class="h-4 w-4" />
							<span>
								{#if hasAdminQuoteItem}
									Request Admin Quotation &amp; Place Order
								{:else if auth.isLoggedIn && paymentMethod === 'wallet' && isFullPayment}
									Pay {fmtMoney(totalMinor)} (100%) &amp; Place Order
								{:else if auth.isLoggedIn && paymentMethod === 'wallet' && advanceMinor > 0}
									Pay {fmtMoney(advanceMinor)} Advance &amp; Place Order
								{:else}
									Place Verified Sourcing Order
								{/if}
							</span>
						{/if}
					</Button>
				</section>
			</form>
		{/if}
	</div>
</div>
