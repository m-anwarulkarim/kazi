<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { removeCurrentPushToken } from '$lib/utils/push-notifications';
	import { userLocation } from '$lib/stores/location.svelte';
	import { pixel } from '$lib/utils/pixel';
	import { t, formatPrice, formatNumber, i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Textarea } from '$lib/components/ui/textarea/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ShoppingBag,
		Trash2,
		Plus,
		Minus,
		ArrowLeft,
		MapPin,
		FileText,
		Tag,
		CheckCircle2,
		ShieldCheck,
		Lock,
		CreditCard,
		Banknote,
		User,
		Smartphone,
		Wallet,
		Zap,
		Heart,
		Clock,
		Gift
	} from 'lucide-svelte';

	interface UserAddress {
		id: string;
		label: string;
		full_address: string;
		latitude?: number;
		longitude?: number;
		is_default?: boolean;
	}

	let placingOrder = $state(false);
	let validatingCoupon = $state(false);

	const DEFAULT_DHAKA_LAT = 23.7461;
	const DEFAULT_DHAKA_LNG = 90.3742;

	// Checkout fields — initialized from userLocation instead of hardcoded address
	const initialAddress = userLocation.address || '';
	let deliveryAddress = $state(initialAddress);
	let deliveryLat = $state(userLocation.lat || DEFAULT_DHAKA_LAT);
	let deliveryLng = $state(userLocation.lng || DEFAULT_DHAKA_LNG);
	// Tracks whether deliveryAddress is still the unset/fallback value, so a saved
	// default address can be applied once without overwriting a real user-entered address
	let isDefaultAddress = $state(!initialAddress.trim());
	let deliveryNotes = $state('');
	let paymentMethod = $state('CASH_ON_DELIVERY');
	let couponInput = $state('');
	let tipAmount = $state(0);
	let isPriority = $state(false);
	let isGift = $state(false);
	let giftMessage = $state('');
	let scheduledAt = $state('');
	let savedAddresses = $state<UserAddress[]>([]);
	let walletBalance = $state<number | null>(null);

	// Admin-controlled payment-method toggles (GET /settings/public, group "payment-methods").
	// Defaults to true (fail open) until loaded, or if the fetch fails, so a settings-endpoint
	// hiccup never hides every payment option at checkout.
	let paymentMethodFlags = $state<Record<string, boolean>>({
		cod_enabled: true,
		wallet_enabled: true,
		bkash_enabled: true,
		nagad_enabled: true,
		sslcommerz_enabled: true
	});

	const basePaymentMethods = [
		{ id: 'CASH_ON_DELIVERY', flagKey: 'cod_enabled', title: () => t('cash_on_delivery'), desc: () => t('cod_desc'), icon: Banknote },
		{ id: 'BKASH', flagKey: 'bkash_enabled', title: () => 'bKash', desc: () => 'তাৎক্ষণিক মোবাইল পেমেন্ট', icon: Smartphone },
		{ id: 'NAGAD', flagKey: 'nagad_enabled', title: () => 'Nagad', desc: () => 'দ্রুত ও সহজ পেমেন্ট', icon: Smartphone },
		{ id: 'CARD', flagKey: 'sslcommerz_enabled', title: () => 'Visa / Mastercard', desc: () => 'নিরাপদ কার্ড পেমেন্ট', icon: CreditCard },
		{
			id: 'WALLET',
			flagKey: 'wallet_enabled',
			title: () => 'KAZI ওয়ালেট',
			desc: () => (walletBalance !== null ? `ব্যালেন্স: ৳${walletBalance.toFixed(0)}` : 'ওয়ালেট ব্যালেন্স থেকে'),
			icon: Wallet
		}
	];

	let availablePaymentMethods = $derived(
		basePaymentMethods
			.filter((pm) => paymentMethodFlags[pm.flagKey] !== false)
			.map((pm) => ({ id: pm.id, title: pm.title(), desc: pm.desc(), icon: pm.icon }))
	);

	async function loadPaymentMethodFlags() {
		try {
			const res = await api.get<Record<string, Record<string, any>>>('/settings/public');
			if (res.success && res.data && res.data['payment-methods']) {
				const g = res.data['payment-methods'];
				paymentMethodFlags = {
					cod_enabled: g.cod_enabled !== false,
					wallet_enabled: g.wallet_enabled !== false,
					bkash_enabled: g.bkash_enabled !== false,
					nagad_enabled: g.nagad_enabled !== false,
					sslcommerz_enabled: g.sslcommerz_enabled !== false
				};
			}
		} catch {
			// silent fail — keep the fail-open defaults above
		}
	}

	let payableTotal = $derived(
		Math.max(0, cart.grandTotal + (isPriority ? 25 : 0) + tipAmount)
	);

	// Auth — uses shared store
	let customerPhone = $state('');
	let customerPassword = $state('');
	let loggingIn = $state(false);

	async function loadCheckoutContext() {
		if (!auth.isLoggedIn) return;
		try {
			const [addrRes, walRes] = await Promise.all([
				api.get<UserAddress[]>('/auth/addresses').catch(() => null),
				api.get<{ balance?: number; balance_bdt?: number }>('/wallet/balance').catch(() => null)
			]);
			if (addrRes?.success && Array.isArray(addrRes.data) && addrRes.data.length > 0) {
				savedAddresses = addrRes.data;
				const def = addrRes.data.find((a) => a.is_default) || addrRes.data[0];
				if (isDefaultAddress) {
					deliveryAddress = def.full_address;
					isDefaultAddress = false;
					if (def.latitude && def.longitude) {
						deliveryLat = def.latitude;
						deliveryLng = def.longitude;
					}
				}
			}
			if (walRes?.success && walRes.data) {
				walletBalance =
					walRes.data.balance_bdt !== undefined
						? walRes.data.balance_bdt
						: (walRes.data.balance || 0) / 100;
			}
		} catch {
			// non-blocking
		}
	}

	function selectSavedAddress(addr: UserAddress) {
		deliveryAddress = addr.full_address;
		isDefaultAddress = false;
		if (addr.latitude && addr.longitude) {
			deliveryLat = addr.latitude;
			deliveryLng = addr.longitude;
		}
		toast.success(`${addr.label} ঠিকানা সিলেক্ট করা হয়েছে`);
	}

	async function loginCustomer() {
		try {
			loggingIn = true;
			const result = await auth.login(customerPhone.trim(), customerPassword.trim());
			if (result.success) {
				toast.success('সফলভাবে লগইন হয়েছে!');
			} else {
				toast.error(result.error || 'লগইন ব্যর্থ');
			}
		} catch {
			toast.error('লগইন করার সময় ত্রুটি হয়েছে');
		} finally {
			loggingIn = false;
		}
	}

	async function applyCoupon() {
		if (!couponInput.trim()) {
			toast.error('কুপন কোড লিখুন');
			return;
		}
		try {
			validatingCoupon = true;
			const res = await api.post<{
				code: string;
				discount_amount: number;
				is_valid: boolean;
			}>('/orders/coupons/validate', {
				code: couponInput.trim(),
				order_amount: cart.itemsTotal
			});

			if (res.success && res.data) {
				cart.applyCoupon(res.data.code, res.data.discount_amount);
				toast.success(`কুপন ${res.data.code} সফলভাবে যুক্ত হয়েছে! ৳${res.data.discount_amount} ছাড় পেয়েছেন`);
			} else {
				toast.error(res.error || 'এই কুপন কোডটি কার্যকর নয়');
			}
		} catch (err) {
			toast.error('কুপন যাচাই করতে সমস্যা হয়েছে');
		} finally {
			validatingCoupon = false;
		}
	}

	async function placeOrder() {
		if (cart.items.length === 0) {
			toast.error('আপনার কার্ট খালি');
			return;
		}
		if (!deliveryAddress.trim()) {
			toast.error('অনুগ্রহ করে ডেলিভারি ঠিকানা লিখুন');
			return;
		}
		if (!auth.isLoggedIn) {
			toast.error('অর্ডার করতে অনুগ্রহ করে লগইন করুন');
			return;
		}

		try {
			placingOrder = true;
			const itemsPayload = cart.items.map((i) => ({
				product_id: i.menuItemId,
				item_name: i.name,
				quantity: i.quantity,
				unit_price: i.price,
				notes: '',
				addons: (i.addons || []).map((a) => ({
					addon_id: a.id,
					addon_name: a.name,
					price: a.price
				}))
			}));

			const paymentMethodMap: Record<string, string> = {
				CASH_ON_DELIVERY: 'cod',
				BKASH: 'bkash',
				NAGAD: 'nagad',
				CARD: 'card',
				WALLET: 'wallet'
			};

			const notesCombined = [
				deliveryNotes.trim(),
				isGift && giftMessage.trim() ? `🎁 গিফট মেসেজ: ${giftMessage.trim()}` : ''
			]
				.filter(Boolean)
				.join(' | ');

			const payload: Record<string, any> = {
				merchant_id: cart.restaurantId,
				items: itemsPayload,
				delivery_address: deliveryAddress.trim(),
				delivery_lat: deliveryLat || DEFAULT_DHAKA_LAT,
				delivery_lng: deliveryLng || DEFAULT_DHAKA_LNG,
				special_instructions: notesCombined,
				payment_method: paymentMethodMap[paymentMethod] || paymentMethod.toLowerCase(),
				coupon_code: cart.couponCode || '',
				is_priority: isPriority,
				tip: tipAmount
			};
			if (scheduledAt) {
				payload.scheduled_at = new Date(scheduledAt).toISOString();
			}

			const res = await api.post<{
				id: string;
				order_number: string;
				status: string;
			}>('/orders', payload);

			if (res.success && res.data) {
				pixel.trackPurchase({
					orderId: res.data.id,
					orderNumber: res.data.order_number,
					total: cart.grandTotal,
					items: cart.items.map((i) => ({
						id: i.menuItemId,
						name: i.name,
						price: i.price,
						quantity: i.quantity
					})),
					email: auth.user?.email,
					phone: auth.user?.phone
				});
				toast.success(`অর্ডার #${res.data.order_number} সফলভাবে প্লেস হয়েছে!`);
				cart.clear();
				goto(`/orders/track/${res.data.id}`);
			} else {
				toast.error(res.error || 'অর্ডার প্লেস করা সম্ভব হয়নি');
			}
		} catch (err) {
			toast.error('অর্ডার করার সময় ত্রুটি ঘটেছে');
		} finally {
			placingOrder = false;
		}
	}

	// If the currently-selected payment method gets disabled by admin settings after
	// loading, fall back to the first still-available option so checkout never submits
	// a disabled method.
	$effect(() => {
		if (availablePaymentMethods.length === 0) return;
		if (!availablePaymentMethods.some((pm) => pm.id === paymentMethod)) {
			paymentMethod = availablePaymentMethods[0].id;
		}
	});

	onMount(() => {
		loadCheckoutContext();
		loadPaymentMethodFlags();
		if (cart.items.length > 0) {
			pixel.trackInitiateCheckout({
				items: cart.items.map((i) => ({
					id: i.menuItemId,
					name: i.name,
					price: i.price,
					quantity: i.quantity
				})),
				total: cart.grandTotal
			});
		}
	});
</script>

<svelte:head>
	<title>{t('cart')} & {t('checkout')} | {t('app_name')}</title>
</svelte:head>

<div class="space-y-8 max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 pt-6 pb-20">
	<!-- Page Header -->
	<div class="flex items-center justify-between pb-4 border-b border-slate-200/80">
		<div class="flex items-center gap-3">
			<a href="/">
				<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:text-slate-900 dark:text-white h-10 w-10">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
					<ShoppingBag class="w-6 h-6 text-[#00EB79]" />
					<span>{t('cart_and_checkout')}</span>
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					{cart.restaurantName ? `${t('restaurants')}: ${cart.restaurantName}` : t('order_review_details')}
				</p>
			</div>
		</div>

		{#if cart.items.length > 0}
			<Button
				variant="outline"
				class="text-xs text-rose-600 border-rose-200 hover:bg-rose-50 rounded-xl h-9"
				onclick={() => cart.clear()}
			>
				<Trash2 class="w-3.5 h-3.5 mr-1" />
				<span>{t('clear_cart')}</span>
			</Button>
		{/if}
	</div>

	{#if cart.items.length === 0}
		<div class="py-24 text-center bg-white dark:bg-slate-900 rounded-3xl border border-slate-200/80 p-8 space-y-4">
			<div class="w-16 h-16 rounded-full bg-violet-50 text-[#00EB79] flex items-center justify-center mx-auto">
				<ShoppingBag class="w-8 h-8 text-[#00EB79]" />
			</div>
			<h2 class="text-xl font-bold text-slate-900 dark:text-white">{t('empty_cart')}</h2>
			<p class="text-xs text-slate-500 dark:text-slate-400 max-w-sm mx-auto">
				{t('empty_cart_desc')}
			</p>
			<a href="/">
				<Button class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl px-6 text-xs font-bold h-11 mt-2">
					{t('browse_menu')}
				</Button>
			</a>
		</div>
	{:else}
		<!-- 2-Column Checkout Layout -->
		<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
			<!-- Left Column (Items & Delivery Info - 2 Cols) -->
			<div class="lg:col-span-2 space-y-6">
				<!-- 1. Ordered Items Table Card -->
				<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900 overflow-hidden">
					<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800 flex flex-row items-center justify-between">
						<CardTitle class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
							<ShoppingBag class="w-4 h-4 text-[#00EB79]" />
							<span>{t('ordered_items')}</span>
						</CardTitle>
						<Badge variant="outline" class="border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400 text-xs font-bold">
							{t('items_count', { count: cart.totalCount })}
						</Badge>
					</CardHeader>
					<div class="divide-y divide-slate-100 p-6 space-y-4">
						{#each cart.items as item}
							{@const addonTotal = item.addons.reduce((a, b) => a + b.price, 0)}
							{@const itemSubtotal = (item.price + addonTotal) * item.quantity}
							<div class="flex items-start justify-between gap-4 pt-4 first:pt-0">
								<div class="flex-1">
									<div class="font-bold text-slate-900 dark:text-white text-sm">{item.name}</div>
									<div class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">{t('unit_price')}: {formatPrice(item.price)}</div>
									{#if item.addons.length > 0}
										<div class="text-[11px] text-[#00EB79] mt-1 flex flex-wrap gap-1">
											{#each item.addons as ad}
												<span class="bg-violet-50 px-2 py-0.5 rounded-md font-semibold">
													+ {ad.name} ({formatPrice(ad.price)})
												</span>
											{/each}
										</div>
									{/if}
								</div>

								<!-- Quantity & Subtotal Controls -->
								<div class="flex items-center gap-4">
									<div class="flex items-center gap-1.5 bg-slate-100 dark:bg-slate-800 p-1 rounded-xl">
										<button
											type="button"
											onclick={() => cart.updateQuantity(item.id, -1)}
											class="w-6 h-6 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-300 hover:bg-slate-200 shadow-2xs font-bold"
										>
											<Minus class="w-3 h-3" />
										</button>
										<span class="w-5 text-center text-xs font-bold text-slate-900 dark:text-white">{formatNumber(item.quantity)}</span>
										<button
											type="button"
											onclick={() => cart.updateQuantity(item.id, 1)}
											class="w-6 h-6 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-300 hover:bg-slate-200 shadow-2xs font-bold"
										>
											<Plus class="w-3 h-3" />
										</button>
									</div>

									<div class="text-right min-w-[65px]">
										<div class="font-black text-slate-900 dark:text-white text-sm">{formatPrice(itemSubtotal)}</div>
									</div>

									<button
										type="button"
										onclick={() => cart.removeItem(item.id)}
										class="text-slate-400 dark:text-slate-500 hover:text-rose-600 transition-colors"
									>
										<Trash2 class="w-4 h-4" />
									</button>
								</div>
							</div>
						{/each}
					</div>
				</Card>

				<!-- 2. Delivery Address & Instructions Card -->
				<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900">
					<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800">
						<CardTitle class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
							<MapPin class="w-4 h-4 text-[#00EB79]" />
							<span>{t('delivery_address_and_notes')}</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6 space-y-4">
						{#if savedAddresses.length > 0}
							<div class="space-y-1.5">
								<span class="text-[11px] font-bold text-slate-500">সংরক্ষিত ঠিকানা থেকে বেছে নিন:</span>
								<div class="flex flex-wrap gap-2">
									{#each savedAddresses as addr}
										<button
											type="button"
											onclick={() => selectSavedAddress(addr)}
											class="px-3 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {deliveryAddress === addr.full_address
												? 'bg-violet-50 border-[#00EB79] text-[#00EB79]'
												: 'bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300'}"
										>
											📍 {addr.label}
										</button>
									{/each}
								</div>
							</div>
						{/if}

						<div>
							<label for="del-addr" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5">
								{t('full_address')} *
							</label>
							<Input
								id="del-addr"
								bind:value={deliveryAddress}
								oninput={() => (isDefaultAddress = false)}
								placeholder={t('address_placeholder')}
								class="h-11 rounded-xl bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-xs focus-visible:ring-[#00EB79]"
								required
							/>
						</div>

						<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
							<div>
								<label for="del-notes" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5">
									{t('delivery_instructions_opt')}
								</label>
								<Input
									id="del-notes"
									bind:value={deliveryNotes}
									placeholder={t('notes_placeholder')}
									class="h-11 rounded-xl bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-xs focus-visible:ring-[#00EB79]"
								/>
							</div>
							<div>
								<label for="del-sched" class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center gap-1 mb-1.5">
									<Clock class="w-3.5 h-3.5 text-[#00EB79]" /> শিডিউল ডেলিভারি (ঐচ্ছিক)
								</label>
								<input
									id="del-sched"
									type="datetime-local"
									bind:value={scheduledAt}
									class="w-full h-11 px-3 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-xs text-slate-900 dark:text-white"
								/>
							</div>
						</div>

						<!-- Priority Delivery & Gift Toggle -->
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-1">
							<button
								type="button"
								onclick={() => (isPriority = !isPriority)}
								class="p-3 rounded-2xl border text-left flex items-center justify-between transition-all cursor-pointer {isPriority
									? 'bg-amber-50 border-amber-400 text-amber-900'
									: 'bg-slate-50/70 dark:bg-slate-800/50 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300'}"
							>
								<div class="flex items-center gap-2">
									<Zap class="w-4 h-4 text-amber-500" />
									<div>
										<div class="text-xs font-bold">প্রাইওরিটি এক্সপ্রেস ডেলিভারি</div>
										<div class="text-[10px] text-slate-500">সরাসরি দ্রুত ডেলিভারি (+৳২৫)</div>
									</div>
								</div>
								<span class="text-xs font-black">{isPriority ? '✓ চালু' : 'যোগ করুন'}</span>
							</button>

							<button
								type="button"
								onclick={() => (isGift = !isGift)}
								class="p-3 rounded-2xl border text-left flex items-center justify-between transition-all cursor-pointer {isGift
									? 'bg-rose-50 border-rose-300 text-rose-900'
									: 'bg-slate-50/70 dark:bg-slate-800/50 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300'}"
							>
								<div class="flex items-center gap-2">
									<Gift class="w-4 h-4 text-rose-500" />
									<div>
										<div class="text-xs font-bold">গিফট হিসেবে পাঠান</div>
										<div class="text-[10px] text-slate-500">প্রিয়জনের জন্য বিশেষ মেসেজ</div>
									</div>
								</div>
								<span class="text-xs font-black">{isGift ? '✓ চালু' : 'যোগ করুন'}</span>
							</button>
						</div>

						{#if isGift}
							<Input
								bind:value={giftMessage}
								placeholder="প্রিয়জনের জন্য শুভেচ্ছা বার্তা লিখুন..."
								class="h-10 rounded-xl bg-rose-50/50 border-rose-200 text-xs"
							/>
						{/if}

						<!-- Rider Tip Selector -->
						<div class="pt-2 border-t border-slate-100 dark:border-slate-800 space-y-2">
							<div class="flex items-center justify-between">
								<span class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center gap-1.5">
									<Heart class="w-3.5 h-3.5 text-rose-500" /> রাইডারকে টিপস দিন (১০০% রাইডার পাবেন)
								</span>
								{#if tipAmount > 0}
									<span class="text-xs font-black text-emerald-600">+৳{tipAmount}</span>
								{/if}
							</div>
							<div class="flex flex-wrap gap-2">
								{#each [0, 20, 30, 50, 100] as amt}
									<button
										type="button"
										onclick={() => (tipAmount = amt)}
										class="px-3.5 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {tipAmount === amt
											? 'bg-[#00EB79] border-[#00EB79] text-[#04110D] shadow-xs'
											: 'bg-white dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:border-violet-300'}"
									>
										{amt === 0 ? 'এখন নয়' : `৳${amt}`}
									</button>
								{/each}
							</div>
						</div>
					</CardContent>
				</Card>

				<!-- 3. Payment Method Card (5 Methods) -->
				<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900">
					<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800">
						<CardTitle class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
							<Banknote class="w-4 h-4 text-[#00EB79]" />
							<span>{t('payment_method_title')}</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
						{#each availablePaymentMethods as pm}
							<button
								type="button"
								onclick={() => (paymentMethod = pm.id)}
								class="p-3.5 rounded-2xl border text-left transition-all flex items-center gap-3 cursor-pointer {paymentMethod === pm.id
									? 'bg-violet-50 border-[#00EB79] text-[#00EB79] shadow-xs'
									: 'bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800'}"
							>
								<div class="w-9 h-9 rounded-xl bg-violet-100/70 text-[#00EB79] flex items-center justify-center shrink-0">
									<pm.icon class="w-4 h-4" />
								</div>
								<div class="min-w-0">
									<div class="font-bold text-xs truncate">{pm.title}</div>
									<div class="text-[10px] text-slate-500 dark:text-slate-400 mt-0.5 truncate">{pm.desc}</div>
								</div>
							</button>
						{/each}
					</CardContent>
				</Card>
			</div>

			<!-- Right Column (Customer Auth, Coupon, Billing Summary - 1 Col) -->
			<div class="space-y-6">
				<!-- Customer Auth Card if Not Logged In -->
				{#if !auth.isLoggedIn}
					<Card class="rounded-3xl border-violet-200 shadow-md bg-gradient-to-br from-violet-50 to-white">
						<CardHeader class="p-6 border-b border-violet-100">
							<CardTitle class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
								<User class="w-4 h-4 text-[#00EB79]" />
								<span>{t('customer_login')}</span>
							</CardTitle>
							<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">{t('customer_login_prompt')}</p>
						</CardHeader>
						<CardContent class="p-6 space-y-3">
							<div>
								<label for="cust-phone" class="text-xs font-semibold text-slate-700 dark:text-slate-300 block mb-1">{t('phone')}</label>
								<Input
									id="cust-phone"
									bind:value={customerPhone}
									class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-xs"
								/>
							</div>
							<div>
								<label for="cust-pwd" class="text-xs font-semibold text-slate-700 dark:text-slate-300 block mb-1">{t('password')}</label>
								<Input
									id="cust-pwd"
									type="password"
									bind:value={customerPassword}
									class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-xs"
								/>
							</div>
							<Button
								class="w-full bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl text-xs font-bold h-10 mt-1 shadow-sm"
								onclick={loginCustomer}
								disabled={loggingIn}
							>
								{loggingIn ? t('logging_in') : t('login_and_continue')}
							</Button>
						</CardContent>
					</Card>
				{:else}
					<div class="p-4 rounded-2xl bg-emerald-50 border border-emerald-200 text-emerald-800 text-xs flex items-center justify-between">
						<div class="flex items-center gap-2">
							<CheckCircle2 class="w-4 h-4 text-emerald-600" />
							<span>{t('customer_verified')} ({auth.user?.phone || auth.user?.full_name || ''})</span>
						</div>
						<button
							type="button"
							onclick={() => {
								removeCurrentPushToken().catch(() => {});
								auth.logout();
							}}
							class="text-[11px] font-bold text-rose-600 hover:underline"
						>
							{t('logout')}
						</button>
					</div>
				{/if}

				<!-- Coupon Card -->
				<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900">
					<CardContent class="p-6 space-y-3">
						<div class="flex items-center gap-2 text-xs font-bold text-slate-800 dark:text-slate-200">
							<Tag class="w-4 h-4 text-[#00EB79]" />
							<span>{t('promo_coupon')}</span>
						</div>
						{#if cart.couponCode}
							<div class="p-3 rounded-xl bg-emerald-50 dark:bg-emerald-950/40 border border-emerald-200 dark:border-emerald-800 flex items-center justify-between text-xs text-emerald-700 dark:text-emerald-400 font-bold">
								<span>{t('coupon_applied', { code: cart.couponCode, amount: formatPrice(cart.discountAmount) })}</span>
								<button
									type="button"
									onclick={() => cart.removeCoupon()}
									class="text-rose-600 dark:text-rose-400 hover:underline text-[11px]"
								>
									{t('remove')}
								</button>
							</div>
						{:else}
							<div class="flex items-center gap-2">
								<Input
									bind:value={couponInput}
									placeholder="KAZI50"
									class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 font-mono text-xs uppercase text-slate-900 dark:text-white"
								/>
								<Button
									variant="outline"
									class="h-10 px-4 rounded-xl text-xs font-bold border-slate-200 dark:border-slate-700 hover:border-[#00EB79] hover:text-[#00EB79]"
									onclick={applyCoupon}
									disabled={validatingCoupon}
								>
									{t('apply')}
								</Button>
							</div>
						{/if}
					</CardContent>
				</Card>

				<!-- Bill Summary Card -->
				<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900">
					<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800">
						<CardTitle class="text-sm font-bold text-slate-900 dark:text-white">
							{t('order_summary')}
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6 space-y-3 text-xs">
						<div class="flex items-center justify-between text-slate-600 dark:text-slate-400">
							<span>{t('subtotal')}:</span>
							<span class="font-bold text-slate-800 dark:text-white">{formatPrice(cart.itemsTotal)}</span>
						</div>
						<div class="flex items-center justify-between text-slate-600 dark:text-slate-400">
							<span>{t('delivery_fee')}:</span>
							<span class="font-bold text-slate-800 dark:text-white">{formatPrice(cart.deliveryFee)}</span>
						</div>
						<div class="flex items-center justify-between text-slate-600 dark:text-slate-400">
							<span>{t('platform_fee')}:</span>
							<span class="font-bold text-slate-800 dark:text-white">{formatPrice(cart.platformFee)}</span>
						</div>
						{#if isPriority}
							<div class="flex items-center justify-between text-amber-600 font-bold">
								<span>প্রাইওরিটি এক্সপ্রেস ফি:</span>
								<span>+ {formatPrice(25)}</span>
							</div>
						{/if}
						{#if tipAmount > 0}
							<div class="flex items-center justify-between text-rose-600 font-bold">
								<span>রাইডার টিপস:</span>
								<span>+ {formatPrice(tipAmount)}</span>
							</div>
						{/if}
						{#if cart.discountAmount > 0}
							<div class="flex items-center justify-between text-emerald-600 font-bold">
								<span>{t('discount')}:</span>
								<span>- {formatPrice(cart.discountAmount)}</span>
							</div>
						{/if}

						<div class="pt-3 border-t border-slate-200 dark:border-slate-700 flex items-center justify-between">
							<span class="text-base font-extrabold text-slate-900 dark:text-white">{t('total')}:</span>
							<span class="text-2xl font-black text-[#00EB79]">{formatPrice(payableTotal)}</span>
						</div>

						<!-- Place Order Button -->
						<Button
							class="w-full bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl h-12 text-sm font-bold shadow-lg shadow-[#00EB79]/30 flex items-center justify-center gap-2 mt-4"
							onclick={placeOrder}
							disabled={placingOrder}
						>
							<CheckCircle2 class="w-4 h-4" />
							<span>{placingOrder ? t('loading') : t('place_order')}</span>
						</Button>
					</CardContent>
				</Card>
			</div>
		</div>
	{/if}
</div>
