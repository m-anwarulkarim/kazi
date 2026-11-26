<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { pixel } from '$lib/utils/pixel';
	import { t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { ShoppingBag, Trash2, ArrowLeft, ArrowRight, CheckCircle2, Loader2, ShieldAlert } from 'lucide-svelte';
	import StepBar from '$lib/components/checkout/StepBar.svelte';
	import CartItems from '$lib/components/checkout/CartItems.svelte';
	import DeliveryStep from '$lib/components/checkout/DeliveryStep.svelte';
	import PaymentStep from '$lib/components/checkout/PaymentStep.svelte';
	import { emptyPaymentConfig, parsePaymentConfig } from '$lib/components/checkout/payment-config';
	import OrderSummary from '$lib/components/checkout/OrderSummary.svelte';
	import {
		CheckoutState,
		checkoutErrorMessage,
		money,
		pickLocale,
		type MerchantInfo,
		type UserAddress
	} from '$lib/components/checkout/checkout-state.svelte';

	const co = new CheckoutState();
	const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
	const METHOD_CODE: Record<string, string> = {
		CASH_ON_DELIVERY: 'cod',
		BKASH: 'bkash',
		NAGAD: 'nagad',
		CARD: 'card',
		STRIPE: 'stripe',
		APPLE_PAY: 'apple_pay',
		GOOGLE_PAY: 'google_pay',
		WALLET: 'wallet'
	};

	let placingOrder = false;
	let placing = $state(false);
	let merchant = $state<MerchantInfo | null>(null);
	let savedAddresses = $state<UserAddress[]>([]);
	let walletBalance = $state<number | null>(null);
	let corpAllowance = $state<any>(null);
	let useCorporateAllowance = $state(false);
	let flags = $state<Record<string, boolean>>({});
	let paymentConfig = $state(emptyPaymentConfig());
	let allergenConflicts = $state<Array<{ product_id: string; product_name: string; matched_allergens: string[]; source: string }>>([]);
	let allergenHardBlock = $state(false);

	const merchantId = $derived(
		merchant?.id || (cart.restaurantId && UUID_RE.test(cart.restaurantId) ? cart.restaurantId : null)
	);

	const quoteBody = $derived.by(() => {
		if (cart.isMultiMerchant || cart.items.length === 0 || !merchantId) return null;
		return {
			merchant_id: merchantId,
			order_type: cart.orderMode === 'curbside' ? 'pickup' : cart.orderMode,
			items: cart.items.map((i) => ({
				product_id: i.menuItemId,
				quantity: i.quantity,
				addons: i.addons.map((a) => ({ addon_id: a.id }))
			})),
			delivery_lat: co.lat,
			delivery_lng: co.lng,
			coupon_code: cart.couponCode || '',
			tip: co.tip,
			is_priority: co.isPriority,
			payment_method: METHOD_CODE[co.paymentMethod] || 'cod'
		};
	});

	const effectiveQuote = $derived.by(() => {
		if (!cart.isMultiMerchant) return co.quote;
		const sub = Math.round(cart.itemsTotal * 100);
		const del = cart.orderMode === 'delivery' ? Math.round(cart.deliveryFee * cart.basketsList.length * 100) : 0;
		const disc = Math.round(cart.discountAmount * 100);
		const tip = Math.round((co.tip || 0) * 100);
		return {
			subtotal: sub,
			delivery_fee: del,
			service_fee: 0,
			priority_fee: 0,
			tax: 0,
			discount: disc,
			tip,
			total: Math.max(0, sub + del + tip - disc),
			deliverable: true
		};
	});

	const effectiveQuoteStatus = $derived(cart.isMultiMerchant ? 'ok' as const : co.quoteStatus);

	$effect(() => {
		const body = quoteBody;
		untrack(() => co.requestQuote(body));
	});

	$effect(() => {
		const productIds = cart.items.map((i) => i.menuItemId).filter(Boolean);
		const loggedIn = auth.isLoggedIn;
		if (!loggedIn || productIds.length === 0) {
			allergenConflicts = [];
			allergenHardBlock = false;
			return;
		}
		untrack(async () => {
			try {
				const res = await api.post<{
					has_conflicts: boolean;
					hard_block: boolean;
					conflicts: Array<{ product_id: string; product_name: string; matched_allergens: string[]; source: string }>;
				}>('/ai/allergens/check', { product_ids: productIds });
				if (res.success && res.data) {
					allergenConflicts = res.data.conflicts || [];
					allergenHardBlock = Boolean(res.data.hard_block && allergenConflicts.length > 0);
				}
			} catch {
				// fail open on transient network blip; backend multi-checkout enforces hard-block
			}
		});
	});

	$effect(() => {
		const rid = cart.restaurantId;
		if (!rid) {
			merchant = null;
			return;
		}
		untrack(async () => {
			try {
				const res = await api.get<{
					id: string;
					location?: { lat?: number; lng?: number };
					prep_time_avg?: number;
				}>(`/restaurants/${encodeURIComponent(rid)}`);
				if (res.success && res.data?.id && cart.restaurantId === rid) {
					const { lat, lng } = res.data.location ?? {};
					merchant = {
						id: res.data.id,
						lat: typeof lat === 'number' && (lat !== 0 || lng !== 0) ? lat : null,
						lng: typeof lng === 'number' && (lat !== 0 || lng !== 0) ? lng : null,
						prepTimeMin: res.data.prep_time_avg || 20
					};
				}
			} catch {
				merchant = null;
			}
		});
	});

	const quoteBlocking = $derived(
		cart.isMultiMerchant
			? false
			: co.quoteStatus === 'loading' ||
					co.quoteStatus === 'error' ||
					co.quote?.deliverable === false ||
					(co.quote?.item_errors?.length ?? 0) > 0
	);

	async function loadContext() {
		const [flagRes, addrRes, walRes, corpRes] = await Promise.all([
			api.get<Record<string, Record<string, any>>>('/settings/public').catch(() => null),
			auth.isLoggedIn ? api.get<UserAddress[]>('/auth/addresses').catch(() => null) : null,
			auth.isLoggedIn
				? api.get<{ balance?: number; balance_bdt?: number }>('/wallet/balance').catch(() => null)
				: null,
			auth.isLoggedIn
				? api.get<any>('/verticals/corporate/my-allowance').catch(() => null)
				: null
		]);
		if (corpRes?.success && corpRes.data?.eligible) {
			corpAllowance = corpRes.data;
		}
		const g = flagRes?.success ? flagRes.data?.['payment-methods'] : null;
		if (g) {
			paymentConfig = parsePaymentConfig(g);
			flags = {
				cod_enabled: g.cod_enabled !== false,
				wallet_enabled: g.wallet_enabled !== false,
				bkash_enabled: g.bkash_enabled !== false,
				nagad_enabled: g.nagad_enabled !== false,
				sslcommerz_enabled: g.sslcommerz_enabled !== false
			};
		}
		if (addrRes?.success && Array.isArray(addrRes.data) && addrRes.data.length > 0) {
			savedAddresses = addrRes.data;
			const def = addrRes.data.find((a) => a.is_default) || addrRes.data[0];
			if (!co.address.trim() || !co.pinConfirmed) {
				co.address = def.full_address;
				if (def.latitude && def.longitude) co.setPin(def.latitude, def.longitude);
			}
		}
		if (walRes?.success && walRes.data) {
			walletBalance =
				walRes.data.balance_bdt !== undefined ? walRes.data.balance_bdt : (walRes.data.balance || 0) / 100;
		}
	}

	function goStep(n: number) {
		co.step = n;
		if (typeof window !== 'undefined') window.scrollTo({ top: 0, behavior: 'smooth' });
	}

	function validateDelivery(): boolean {
		if (!auth.isLoggedIn) {
			if (!co.guestName.trim()) return fail(t('co_err_name'));
			const phone = co.guestPhone.trim();
			if (!phone) return fail(t('co_err_phone'));
			const digits = phone.replace(/\D/g, '');
			if (digits.length < 10 || digits.length > 14) return fail(t('co_err_phone_invalid'));
		}
		if (!co.address.trim()) return fail(t('co_err_address'));
		if (!co.pinConfirmed) return fail(t('co_err_pin'));
		if (co.quote?.deliverable === false) return fail(t('co_out_of_range_generic'));
		return true;
	}

	function fail(msg: string): false {
		toast.error(msg);
		return false;
	}

	function next() {
		if (co.step === 1) {
			if (cart.items.length === 0) return void fail(t('co_err_empty'));
			if ((co.quote?.item_errors?.length ?? 0) > 0) return void fail(t('co_err_item'));
			goStep(2);
		} else if (co.step === 2) {
			if (validateDelivery()) goStep(3);
		}
	}

	function back() {
		if (co.step > 1) goStep(co.step - 1);
	}

	async function placeOrder() {
		if (placingOrder) return;
		if (cart.items.length === 0) return void fail(t('co_err_empty'));
		if (!validateDelivery()) return;
		if (quoteBlocking) return;

		placingOrder = true;
		placing = true;
		try {
			if (cart.isMultiMerchant) {
				const multiPayload: Record<string, unknown> = {
					merchants: cart.basketsList.map((b) => ({
						merchant_id: b.restaurantId,
						order_type: cart.orderMode === 'curbside' ? 'pickup' : cart.orderMode,
						delivery_fee_bdt: cart.orderMode === 'delivery' ? cart.deliveryFee : 0,
						tip_bdt: co.tip > 0 ? Number((co.tip / cart.basketsList.length).toFixed(2)) : 0,
						delivery_note: co.deliveryNotes.trim(),
						table_number: cart.tableNumber,
						curbside_vehicle: cart.curbsideVehicle,
						items: b.items.map((i) => ({ product_id: i.menuItemId, quantity: i.quantity }))
					})),
					delivery_address: co.address.trim(),
					delivery_lat: co.lat,
					delivery_lng: co.lng,
					payment_method: METHOD_CODE[co.paymentMethod] || 'cod',
					coupon_code: cart.couponCode || ''
				};
				if (!auth.isLoggedIn) {
					multiPayload.customer_name = co.guestName.trim();
					multiPayload.customer_phone = co.guestPhone.trim();
					if (co.guestEmail.trim()) multiPayload.customer_email = co.guestEmail.trim();
				}
				const multiRes = await api.post<{
					checkout_group_id: string;
					grand_total_bdt: number;
					orders: Array<{ id: string; order_number: string; merchant_name: string }>;
					access_token?: string;
					refresh_token?: string;
					user?: any;
				}>('/orders/multi-checkout', multiPayload);
				if (multiRes.success && multiRes.data) {
					if (multiRes.data.access_token && multiRes.data.user) {
						auth.setSession({
							access_token: multiRes.data.access_token,
							refresh_token: multiRes.data.refresh_token,
							user: multiRes.data.user
						});
						pixel.trackCompleteRegistration('guest_checkout');
					}
					toast.success(
						`${multiRes.data.orders?.length || cart.basketsList.length}টি দোকানে অর্ডার সফলভাবে পাঠানো হয়েছে!`
					);
					co.resetIdempotency();
					cart.clear();
					goto('/orders');
				} else {
					toast.error(multiRes.error ? pickLocale(multiRes.error) : t('co_err_generic'));
				}
				return;
			}

			let targetMerchant = merchantId;
			if (!targetMerchant) {
				const r = await api.get<{ id: string }>(`/restaurants/${encodeURIComponent(cart.restaurantId || '')}`);
				targetMerchant = r.data?.id ?? null;
			}
			if (!targetMerchant) return void fail(t('co_err_generic'));

			const notes = [
				co.restaurantNote.trim() && `Restaurant note / রেস্টুরেন্ট নোট: ${co.restaurantNote.trim()}`,
				co.noCutlery && 'No cutlery / ছুরি-কাঁটা লাগবে না',
				co.deliveryNotes.trim() && `Delivery note / ডেলিভারি নোট: ${co.deliveryNotes.trim()}`
			]
				.filter(Boolean)
				.join(' | ');

			const payload: Record<string, unknown> = {
				merchant_id: targetMerchant,
				order_type: cart.orderMode === 'curbside' ? 'pickup' : cart.orderMode,
				table_number: cart.tableNumber || undefined,
				curbside_vehicle: cart.curbsideVehicle || undefined,
				items: cart.items.map((i) => ({
					product_id: i.menuItemId,
					item_name: i.name,
					quantity: i.quantity,
					addons: i.addons.map((a) => ({ addon_id: a.id }))
				})),
				delivery_address: co.address.trim(),
				delivery_lat: co.lat,
				delivery_lng: co.lng,
				special_instructions: notes,
				payment_method: METHOD_CODE[co.paymentMethod] || 'cod',
				coupon_code: cart.couponCode || '',
				is_priority: co.isPriority,
				tip: co.tip
			};
			if (!auth.isLoggedIn) {
				payload.customer_name = co.guestName.trim();
				payload.customer_phone = co.guestPhone.trim();
				if (co.guestEmail.trim()) payload.customer_email = co.guestEmail.trim();
			}
			if (co.scheduledAt) payload.scheduled_at = new Date(co.scheduledAt).toISOString();

			const res = await api.post<{
				id: string;
				order_number: string;
				status: string;
				access_token?: string;
				refresh_token?: string;
				user?: any;
			}>('/orders', payload, { 'Idempotency-Key': co.idempotencyKeyFor(payload) });

			if (res.success && res.data) {
				if (res.data.access_token && res.data.user) {
					auth.setSession({
						access_token: res.data.access_token,
						refresh_token: res.data.refresh_token,
						user: res.data.user
					});
					pixel.trackCompleteRegistration('guest_checkout');
				}

				const paidOnline = METHOD_CODE[co.paymentMethod];
				const isOnlineGateway =
					paidOnline === 'bkash' ||
					paidOnline === 'nagad' ||
					paidOnline === 'card' ||
					paidOnline === 'stripe' ||
					paidOnline === 'apple_pay' ||
					paidOnline === 'google_pay';
				const amountBdt = co.quote ? co.quote.total / 100 : cart.itemsTotal;

				// Offline / Direct capture (Cash on Delivery, Wallet): Fire Meta Purchase immediately.
				// Online gateways (bKash, SSLCommerz): Meta Purchase fires on the tracking page after payment confirmation.
				if (!isOnlineGateway) {
					pixel.trackPurchase({
						orderId: res.data.id,
						orderNumber: res.data.order_number,
						total: amountBdt,
						items: cart.items.map((i) => ({ id: i.menuItemId, name: i.name, price: i.price, quantity: i.quantity })),
						email: auth.user?.email || co.guestEmail.trim() || undefined,
						phone: auth.user?.phone || co.guestPhone.trim() || undefined
					});
				}

				toast.success(t('co_placed', { number: res.data.order_number }));
				co.resetIdempotency();
				cart.clear();
				// Online methods: the order waits for payment, so send the customer to the gateway now.
				// UK (non-BDT) card / Apple Pay / Google Pay: pay on our Stripe page; the order is already created.
				if (((res.data as { currency?: string }).currency ?? (country.isNonBdt ? country.current.currency : 'BDT')) !== 'BDT' && (paidOnline === 'card' || paidOnline === 'stripe' || paidOnline === 'apple_pay' || paidOnline === 'google_pay')) {
					goto(`/pay/${res.data.id}`);
					return;
				}
				if (paidOnline === 'bkash' || paidOnline === 'nagad' || paidOnline === 'card') {
					try {
						const endpoint = paidOnline === 'bkash' ? '/payments/bkash/checkout' : '/payments/ssl/checkout';
						const pay = await api.post<{ gateway_url?: string }>(endpoint, { order_id: res.data.id, amount: amountBdt });
						if (pay.success && pay.data?.gateway_url) {
							toast.info(t('co_redirect_pay'));
							window.location.href = pay.data.gateway_url;
							return;
						}
					} catch {
						/* fall through: the order exists; payment can be retried from the order page */
					}
					toast.error(t('co_pay_start_failed'));
				}
				goto(`/orders/track/${res.data.id}`);
			} else {
				toast.error(res.error?.includes('|') ? pickLocale(res.error) : t('co_err_generic'));
			}
		} catch (err) {
			toast.error(checkoutErrorMessage(err));
		} finally {
			placingOrder = false;
			placing = false;
		}
	}

	function primaryAction() {
		if (co.step < 3) next();
		else placeOrder();
	}

	const primaryDisabled = $derived(
		placing || allergenHardBlock || (co.step >= 2 && quoteBlocking) || (!cart.isMultiMerchant && co.step === 3 && co.quoteStatus === 'idle')
	);

	onMount(() => {
		loadContext();
		if (cart.items.length > 0) {
			pixel.trackInitiateCheckout({
				items: cart.items.map((i) => ({ id: i.menuItemId, name: i.name, price: i.price, quantity: i.quantity })),
				total: cart.itemsTotal
			});
		}
	});
</script>

<svelte:head>
	<title>{t('cart')} & {t('checkout')} | {t('app_name')}</title>
</svelte:head>

<div class="space-y-6 max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 pt-6 pb-48 lg:pb-20">
	<div class="flex items-center justify-between pb-4 border-b border-slate-200/80 dark:border-slate-800">
		<div class="flex items-center gap-3 min-w-0">
			<a href="/" aria-label={t('home')}>
				<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 h-10 w-10">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div class="min-w-0">
				<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
					<ShoppingBag class="w-6 h-6 text-[#00EB79]" />
					<span>{t('checkout')}</span>
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5 truncate">
					{cart.restaurantName ? `${t('restaurants')}: ${cart.restaurantName}` : t('order_review_details')}
				</p>
			</div>
		</div>
		{#if cart.items.length > 0}
			<Button variant="outline" class="text-xs text-rose-600 border-rose-200 dark:border-rose-900 hover:bg-rose-50 dark:hover:bg-rose-950/30 rounded-xl h-9" onclick={() => cart.clear()}>
				<Trash2 class="w-3.5 h-3.5 mr-1" /><span>{t('clear_cart')}</span>
			</Button>
		{/if}
	</div>

	{#if cart.items.length === 0}
		<div class="py-24 text-center bg-white dark:bg-slate-900 rounded-3xl border border-slate-200/80 dark:border-slate-800 p-8 space-y-4">
			<div class="w-16 h-16 rounded-full bg-emerald-50 dark:bg-emerald-950/30 flex items-center justify-center mx-auto">
				<ShoppingBag class="w-8 h-8 text-[#00EB79]" />
			</div>
			<h2 class="text-xl font-bold text-slate-900 dark:text-white">{t('empty_cart')}</h2>
			<p class="text-xs text-slate-500 dark:text-slate-400 max-w-sm mx-auto">{t('empty_cart_desc')}</p>
			<a href="/">
				<Button class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl px-6 text-xs font-bold h-11 mt-2">{t('browse_menu')}</Button>
			</a>
		</div>
	{:else}
		<StepBar step={co.step} onGo={goStep} />

		{#if allergenConflicts.length > 0}
			<div class="rounded-2xl p-4 bg-rose-50 dark:bg-rose-950/40 border border-rose-300 dark:border-rose-800 flex items-start justify-between gap-3 flex-wrap">
				<div class="flex items-start gap-3">
					<ShieldAlert class="w-5 h-5 text-rose-600 dark:text-rose-400 shrink-0 mt-0.5" />
					<div class="space-y-1 text-xs">
						<p class="font-black text-rose-800 dark:text-rose-200">
							{allergenHardBlock
								? 'অ্যালার্জেন AI গার্ড চেকআউট ব্লক করেছে | Allergen AI Guard Blocked Checkout'
								: 'অ্যালার্জেন সতর্কতা | Allergen Warning'}
						</p>
						<ul class="text-rose-700 dark:text-rose-300 space-y-0.5">
							{#each allergenConflicts as c}
								<li>• <span class="font-bold">{c.product_name}</span> — {c.matched_allergens.join(', ')}</li>
							{/each}
						</ul>
					</div>
				</div>
				<a href="/profile" class="text-xs font-bold text-rose-700 dark:text-rose-300 underline shrink-0">
					Update Allergen Guard →
				</a>
			</div>
		{/if}

		<div class="grid grid-cols-1 lg:grid-cols-3 gap-6 items-start">
			<div class="lg:col-span-2">
				{#if co.step === 1}
					<CartItems {co} quote={effectiveQuote} />
				{:else if co.step === 2}
					<DeliveryStep {co} {merchant} quote={effectiveQuote} {savedAddresses} />
				{:else}
					{#if corpAllowance?.eligible}
						<div class="mb-4 rounded-2xl border border-indigo-200 bg-indigo-50/70 p-4 dark:border-indigo-900 dark:bg-indigo-950/30">
							<label class="flex cursor-pointer items-center justify-between gap-3">
								<div>
									<p class="text-sm font-extrabold text-indigo-950 dark:text-indigo-200">
										Pay with Corporate Allowance ({corpAllowance.allowance?.company_name})
									</p>
									<p class="text-xs text-indigo-700 dark:text-indigo-300">
										Remaining Today: ৳{Math.round((corpAllowance.remaining_daily || 0) / 100)} • Month: ৳{Math.round((corpAllowance.remaining_monthly || 0) / 100)}
									</p>
								</div>
								<input
									type="checkbox"
									bind:checked={useCorporateAllowance}
									onchange={() => {
										if (useCorporateAllowance) {
											co.paymentMethod = 'WALLET';
											void api.post('/verticals/corporate/spend', {
												amount: Math.round((effectiveQuote?.grand_total || cart.grandTotal) * 100),
												note: 'Checkout corporate allowance authorization'
											}).then((r: any) => {
												if (r.success) toast.success('Corporate allowance authorized!');
												else {
													useCorporateAllowance = false;
													toast.error(r.message || 'Allowance limit exceeded');
												}
											});
										}
									}}
									class="h-5 w-5 accent-indigo-600"
								/>
							</label>
						</div>
					{/if}
					<PaymentStep {co} quote={effectiveQuote} {walletBalance} {flags} config={paymentConfig} />
				{/if}
			</div>

			<div class="lg:sticky lg:top-24 space-y-4">
				<OrderSummary quote={effectiveQuote} status={effectiveQuoteStatus} message={co.quoteMessage} isPriority={co.isPriority}>
					<div class="hidden lg:flex flex-col gap-2">
						<Button
							class="w-full bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl h-12 text-sm font-bold shadow-lg shadow-[#00EB79]/30 flex items-center justify-center gap-2 cursor-pointer"
							onclick={primaryAction}
							disabled={primaryDisabled}
						>
							{#if placing}
								<Loader2 class="w-4 h-4 animate-spin" /><span>{t('co_placing')}</span>
							{:else if co.step < 3}
								<span>{t('co_continue')}</span><ArrowRight class="w-4 h-4" />
							{:else}
								<CheckCircle2 class="w-4 h-4" />
								<span>{effectiveQuote ? t('co_confirm_order', { amount: money(effectiveQuote.total, effectiveQuote.currency) }) : t('place_order')}</span>
							{/if}
						</Button>
						{#if co.step > 1}
							<Button variant="outline" class="w-full rounded-xl h-10 text-xs font-bold" onclick={back} disabled={placing}>
								<ArrowLeft class="w-3.5 h-3.5 mr-1" />{t('co_back')}
							</Button>
						{/if}
					</div>
				</OrderSummary>
			</div>
		</div>

		<div class="lg:hidden fixed inset-x-0 bottom-[calc(3.9rem+env(safe-area-inset-bottom))] z-40 bg-white/95 dark:bg-[#071913]/98 backdrop-blur-md border-t border-slate-200 dark:border-white/10 px-4 py-3 flex items-center gap-3">
			{#if co.step > 1}
				<Button variant="outline" size="icon" class="rounded-xl h-12 w-12 shrink-0" onclick={back} disabled={placing} aria-label={t('co_back')}>
					<ArrowLeft class="w-4 h-4" />
				</Button>
			{/if}
			<div class="min-w-0">
				<div class="text-[10px] font-bold text-slate-500 dark:text-slate-400">{t('total')}</div>
				<div class="text-lg font-black text-slate-900 dark:text-white leading-tight">
					{effectiveQuote ? money(effectiveQuote.total, effectiveQuote.currency) : effectiveQuoteStatus === 'loading' ? '…' : '—'}
				</div>
			</div>
			<Button
				class="flex-1 bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl h-12 text-sm font-bold flex items-center justify-center gap-2 cursor-pointer"
				onclick={primaryAction}
				disabled={primaryDisabled}
			>
				{#if placing}
					<Loader2 class="w-4 h-4 animate-spin" /><span>{t('co_placing')}</span>
				{:else if co.step < 3}
					<span>{t('co_continue')}</span><ArrowRight class="w-4 h-4" />
				{:else}
					<span>{t('place_order')}</span>
				{/if}
			</Button>
		</div>
	{/if}
</div>
