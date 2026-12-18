<script lang="ts">
	import { onMount, untrack, setContext, type Snippet } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { pixel } from '$lib/utils/pixel';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { ShoppingBag, Trash2, ArrowLeft, ArrowRight, CheckCircle2, Loader2, ShieldAlert, Plus, Minus, Package } from 'lucide-svelte';
	import StepBar from '$lib/components/checkout/StepBar.svelte';
	import OrderSummary from '$lib/components/checkout/OrderSummary.svelte';
	import CheckoutModeTabs from '$lib/components/checkout/CheckoutModeTabs.svelte';
	import { getAdClickIdForMerchant } from '$lib/components/ads/ad-attribution';
	import { emptyPaymentConfig, parsePaymentConfig } from '$lib/components/checkout/payment-config';
	import {
		checkout as co,
		checkoutErrorMessage,
		money,
		pickLocale,
		type MerchantInfo,
		type UserAddress
	} from '$lib/components/checkout/checkout-state.svelte';
	import type { CheckoutContext } from './checkout-context';

	let { children }: { children: Snippet } = $props();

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
	let isNavigatingToOrder = $state(false);
	let merchant = $state<MerchantInfo | null>(null);
	let savedAddresses = $state<UserAddress[]>([]);
	let walletBalance = $state<number | null>(null);
	let corpAllowance = $state<any>(null);
	let useCorporateAllowance = $state(false);
	let flags = $state<Record<string, boolean>>({});
	let paymentConfig = $state(emptyPaymentConfig());
	let checkoutFlowMode = $state<'multi_step' | 'single_page'>('multi_step');
	let allergenConflicts = $state<Array<{ product_id: string; product_name: string; matched_allergens: string[]; source: string }>>([]);
	let allergenHardBlock = $state(false);

	const pathname = $derived(page.url.pathname);
	const step = $derived(
		pathname.startsWith('/cart/payment') ? 3 : pathname.startsWith('/cart/delivery') ? 2 : 1
	);

	$effect(() => {
		const m = page.url.searchParams.get('mode');
		if (m === 'food' || m === 'shopping') {
			cart.setCheckoutMode(m);
		}
		void cart.hydrateLegacyFoodFlags();
	});

	const activeRestId = $derived(cart.activeRestaurantId);
	const merchantId = $derived(
		merchant?.id && (!activeRestId || merchant.id === activeRestId)
			? merchant.id
			: activeRestId && UUID_RE.test(activeRestId)
				? activeRestId
				: null
	);

	function mapCartModifiers(item: (typeof cart.items)[number]) {
		return (item.modifiers || [])
			.map((g) => ({
				group_id: g.group_id,
				option_ids: (g.options || []).map((o) => o.id).filter(Boolean)
			}))
			.filter((g) => g.group_id && g.option_ids.length > 0);
	}

	const quoteBody = $derived.by(() => {
		if (cart.isActiveMultiMerchant || cart.activeItems.length === 0 || !merchantId) return null;
		return {
			merchant_id: merchantId,
			order_type: cart.orderMode === 'curbside' ? 'pickup' : cart.orderMode,
			items: cart.activeItems.map((i) => {
				const mods = mapCartModifiers(i);
				return {
					product_id: i.menuItemId,
					quantity: i.quantity,
					addons: i.addons.map((a) => ({ addon_id: a.id })),
					...(mods.length > 0 ? { modifiers: mods } : {})
				};
			}),
			delivery_lat: co.lat,
			delivery_lng: co.lng,
			coupon_code: cart.couponCode || '',
			tip: co.tip,
			is_priority: co.isPriority,
			payment_method: METHOD_CODE[co.paymentMethod] || 'cod'
		};
	});

	const effectiveQuote = $derived.by(() => {
		if (!cart.isActiveMultiMerchant) return co.quote;
		const sub = Math.round(cart.activeItemsTotal * 100);
		const del = cart.orderMode === 'delivery' ? Math.round(cart.deliveryFee * cart.activeBaskets.length * 100) : 0;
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

	const effectiveQuoteStatus = $derived(cart.isActiveMultiMerchant ? ('ok' as const) : co.quoteStatus);

	$effect(() => {
		const body = quoteBody;
		untrack(() => co.requestQuote(body));
	});

	$effect(() => {
		// Auto-persist checkout form state across browser reloads
		const _ = [
			co.guestName,
			co.guestPhone,
			co.guestEmail,
			co.address,
			co.lat,
			co.lng,
			co.pinConfirmed,
			co.restaurantNote,
			co.noCutlery,
			co.deliveryNotes,
			co.scheduledAt,
			co.isPriority,
			co.dropoffMode,
			co.tip,
			co.paymentMethod
		];
		co.persist();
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
			} catch {}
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
					business_type?: string;
					service_ids?: string[];
				}>(`/restaurants/${encodeURIComponent(rid)}`);
				if (res.success && res.data?.id && cart.restaurantId === rid) {
					const { lat, lng } = res.data.location ?? {};
					const bt = (res.data.business_type || '').toLowerCase();
					const svcs = Array.isArray(res.data.service_ids)
						? res.data.service_ids.map((s) => s.toLowerCase())
						: [];
					const isPharmacy =
						bt === 'pharmacy' ||
						bt === 'pharma_distributor' ||
						svcs.includes('pharmacy') ||
						svcs.includes('pharma_distributor');
					merchant = {
						id: res.data.id,
						lat: typeof lat === 'number' && (lat !== 0 || lng !== 0) ? lat : null,
						lng: typeof lng === 'number' && (lat !== 0 || lng !== 0) ? lng : null,
						prepTimeMin: res.data.prep_time_avg || 20,
						isPharmacy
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
			auth.isLoggedIn ? api.get<any>('/verticals/corporate/my-allowance').catch(() => null) : null
		]);
		if (corpRes?.success && corpRes.data?.eligible) {
			corpAllowance = corpRes.data;
		}
		const orderCfg = flagRes?.success ? flagRes.data?.['order-settings'] : null;
		if (orderCfg?.checkout_flow_mode) {
			checkoutFlowMode = orderCfg.checkout_flow_mode === 'single_page' ? 'single_page' : 'multi_step';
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
		if (cart.items.some((i) => Boolean(i.requires_prescription)) && !co.prescriptionUrl.trim()) {
			return fail('Please upload a valid doctor prescription before placing this pharmacy order.');
		}
		return true;
	}

	function fail(msg: string): false {
		toast.error(msg);
		return false;
	}

	function next() {
		if (step === 1) {
			if (cart.items.length === 0) return void fail(t('co_err_empty'));
			if ((co.quote?.item_errors?.length ?? 0) > 0) return void fail(t('co_err_item'));
			goto('/cart/delivery');
		} else if (step === 2) {
			if (validateDelivery()) goto('/cart/payment');
		}
	}

	function back() {
		if (step === 3) goto('/cart/delivery');
		else if (step === 2) goto('/cart');
		else goto('/');
	}

	function handleStepGo(n: number) {
		if (n === 1) goto('/cart');
		else if (n === 2) {
			if (cart.items.length === 0) return void fail(t('co_err_empty'));
			goto('/cart/delivery');
		} else if (n === 3) {
			if (cart.items.length === 0) return void fail(t('co_err_empty'));
			if (validateDelivery()) goto('/cart/payment');
		}
	}

	async function placeOrder() {
		if (placingOrder) return;
		if (cart.items.length === 0) return void fail(t('co_err_empty'));
		if (!validateDelivery()) return;
		if (quoteBlocking) return;

		placingOrder = true;
		placing = true;
		try {
			if (cart.isActiveMultiMerchant) {
				const combinedMultiNotes = [
					co.restaurantNote.trim() && `Store note: ${co.restaurantNote.trim()}`,
					co.noCutlery && 'No cutlery',
					co.deliveryNotes.trim() && `Delivery note: ${co.deliveryNotes.trim()}`
				]
					.filter(Boolean)
					.join(' | ');
				const multiPayload: Record<string, unknown> = {
					merchants: cart.activeBaskets.map((b) => ({
						merchant_id: b.restaurantId,
						order_type: cart.orderMode === 'curbside' ? 'pickup' : cart.orderMode,
						delivery_fee_bdt: cart.orderMode === 'delivery' ? cart.deliveryFee : 0,
						tip_bdt: co.tip > 0 ? Number((co.tip / cart.activeBaskets.length).toFixed(2)) : 0,
						delivery_note: combinedMultiNotes,
						special_instructions: combinedMultiNotes,
						no_cutlery: co.noCutlery,
						scheduled_at: co.scheduledAt ? new Date(co.scheduledAt).toISOString() : undefined,
						prescription_url: co.prescriptionUrl.trim() || undefined,
						table_number: cart.tableNumber,
						curbside_vehicle: cart.curbsideVehicle,
						items: b.items.map((i) => {
							const mods = mapCartModifiers(i);
							return {
								product_id: i.menuItemId,
								quantity: i.quantity,
								addons: i.addons.map((a) => ({ addon_id: a.id })),
								...(mods.length > 0 ? { modifiers: mods } : {})
							};
						})
					})),
					delivery_address: co.address.trim(),
					delivery_lat: co.lat,
					delivery_lng: co.lng,
					payment_method: METHOD_CODE[co.paymentMethod] || 'cod',
					coupon_code: cart.couponCode || '',
					scheduled_at: co.scheduledAt ? new Date(co.scheduledAt).toISOString() : undefined,
					prescription_url: co.prescriptionUrl.trim() || undefined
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
					isNavigatingToOrder = true;
					toast.success(
						`Orders placed successfully across ${multiRes.data.orders?.length || cart.activeBaskets.length} stores!`
					);
					co.resetIdempotency();
					co.clearPersisted();
					cart.clearActiveMode();
					await goto('/orders');
				} else {
					toast.error(multiRes.error ? pickLocale(multiRes.error) : t('co_err_generic'));
				}
				return;
			}

			let targetMerchant = merchantId;
			if (!targetMerchant) {
				const r = await api.get<{ id: string }>(`/restaurants/${encodeURIComponent(cart.activeRestaurantId || cart.restaurantId || '')}`);
				targetMerchant = r.data?.id ?? null;
			}
			if (!targetMerchant) return void fail(t('co_err_generic'));

			const notes = [
				co.restaurantNote.trim() && `Restaurant note: ${co.restaurantNote.trim()}`,
				co.noCutlery && 'No cutlery',
				co.deliveryNotes.trim() && `Delivery note: ${co.deliveryNotes.trim()}`
			]
				.filter(Boolean)
				.join(' | ');

			const payload: Record<string, unknown> = {
				merchant_id: targetMerchant,
				order_type: cart.orderMode === 'curbside' ? 'pickup' : cart.orderMode,
				table_number: cart.tableNumber || undefined,
				curbside_vehicle: cart.curbsideVehicle || undefined,
				items: cart.activeItems.map((i) => {
					const mods = mapCartModifiers(i);
					return {
						product_id: i.menuItemId,
						item_name: i.name,
						quantity: i.quantity,
						addons: i.addons.map((a) => ({ addon_id: a.id })),
						...(mods.length > 0 ? { modifiers: mods } : {})
					};
				}),
				delivery_address: co.address.trim(),
				delivery_lat: co.lat,
				delivery_lng: co.lng,
				special_instructions: notes,
				payment_method: METHOD_CODE[co.paymentMethod] || 'cod',
				coupon_code: cart.couponCode || '',
				is_priority: co.isPriority,
				dropoff_mode: co.dropoffMode,
				tip: co.tip
			};
			if (!auth.isLoggedIn) {
				payload.customer_name = co.guestName.trim();
				payload.customer_phone = co.guestPhone.trim();
				if (co.guestEmail.trim()) payload.customer_email = co.guestEmail.trim();
			}
			if (co.scheduledAt) payload.scheduled_at = new Date(co.scheduledAt).toISOString();

			const adClickId = getAdClickIdForMerchant(targetMerchant);
			if (adClickId) {
				payload.ad_click_id = adClickId;
			}

			if (co.prescriptionUrl.trim()) {
				payload.prescription_url = co.prescriptionUrl.trim();
			}
			try {
				const rxRaw = localStorage.getItem('kazi_uploaded_rx');
				if (rxRaw) {
					const rx = JSON.parse(rxRaw);
					if (!payload.prescription_url && rx?.url) payload.prescription_url = rx.url;
					if (rx?.digital) payload.prescription_digital = rx.digital;
				}
			} catch {}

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

				isNavigatingToOrder = true;
				const orderId = res.data.id;
				const trackUrl = `/orders/track/${orderId}?new=1`;

				toast.success(t('co_placed', { number: res.data.order_number }));
				co.resetIdempotency();
				co.clearPersisted();
				try { localStorage.removeItem('kazi_uploaded_rx'); } catch {}
				cart.clearActiveMode();

				// No session came back: the phone belongs to an existing account, and starting an
				// online payment needs that account's owner to sign in.
				if (!auth.isLoggedIn && (isOnlineGateway || paidOnline === 'paypal')) {
					toast.info(t('co_login_to_pay'));
					window.location.href = `/auth/login?redirect=${encodeURIComponent(trackUrl)}`;
					return;
				}

				if (paidOnline === 'stripe' || paidOnline === 'apple_pay' || paidOnline === 'google_pay') {
					window.location.href = `/pay/${res.data.id}`;
					return;
				}
				if (paidOnline === 'paypal') {
					try {
						const pay = await api.post<{ approval_url?: string }>('/payments/paypal/checkout', { order_id: res.data.id });
						if (pay.success && pay.data?.approval_url) {
							toast.info(t('co_redirect_pay'));
							window.location.href = pay.data.approval_url;
							return;
						}
					} catch {}
					toast.error(t('co_pay_start_failed'));
					window.location.href = trackUrl;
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
					} catch {}
					toast.error(t('co_pay_start_failed'));
				}
				window.location.href = trackUrl;
				return;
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
		if (checkoutFlowMode === 'single_page' || step === 3) placeOrder();
		else next();
	}

	const primaryDisabled = $derived(
		placing ||
			allergenHardBlock ||
			(checkoutFlowMode === 'multi_step' && ((step === 1 && co.quoteStatus === 'error') || (step >= 2 && quoteBlocking))) ||
			(checkoutFlowMode === 'single_page' && quoteBlocking) ||
			(!cart.isMultiMerchant && (step === 3 || checkoutFlowMode === 'single_page') && co.quoteStatus === 'idle')
	);

	// Provide unified context to child step pages
	setContext('checkoutContext', {
		co,
		get effectiveQuote() {
			return effectiveQuote;
		},
		get effectiveQuoteStatus() {
			return effectiveQuoteStatus;
		},
		get merchant() {
			return merchant;
		},
		get savedAddresses() {
			return savedAddresses;
		},
		get walletBalance() {
			return walletBalance;
		},
		get flags() {
			return flags;
		},
		get paymentConfig() {
			return paymentConfig;
		},
		get corpAllowance() {
			return corpAllowance;
		},
		get useCorporateAllowance() {
			return useCorporateAllowance;
		},
		setUseCorporateAllowance: (val: boolean) => {
			useCorporateAllowance = val;
		},
		get checkoutFlowMode() {
			return checkoutFlowMode;
		},
		get isNavigatingToOrder() {
			return isNavigatingToOrder;
		}
	} satisfies CheckoutContext);

	onMount(() => {
		loadContext();
		if (cart.items.length > 0) {
			pixel.trackInitiateCheckout({
				items: cart.items.map((i) => ({ id: i.menuItemId, name: i.name, price: i.price, quantity: i.quantity })),
				total: cart.itemsTotal
			});
		}
	});

	// If single_page mode is enabled and user is on /delivery or /payment, redirect to /cart
	$effect(() => {
		if (checkoutFlowMode === 'single_page' && (pathname.startsWith('/cart/delivery') || pathname.startsWith('/cart/payment'))) {
			goto('/cart');
		}
	});

	// If user directly visits /cart/delivery or /cart/payment without items, redirect to /cart
	$effect(() => {
		if (
			!isNavigatingToOrder &&
			!placing &&
			cart.items.length === 0 &&
			(pathname.startsWith('/cart/delivery') || pathname.startsWith('/cart/payment'))
		) {
			goto('/cart');
		}
	});
</script>

<svelte:head>
	<title>{t('cart')} | {t('app_name')}</title>
</svelte:head>

<div class="space-y-6 max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 pt-6 pb-48 lg:pb-20">
	<CheckoutModeTabs />
	<div class="flex items-center justify-between pb-4 border-b border-slate-200/80 dark:border-slate-800">
		<div class="flex items-center gap-3 min-w-0">
			<Button
				variant="outline"
				size="icon"
				class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 h-10 w-10 cursor-pointer"
				onclick={back}
				aria-label={t('co_back')}
			>
				<ArrowLeft class="w-4 h-4" />
			</Button>
			<div class="min-w-0">
				<h1 class="text-lg font-black text-slate-900 dark:text-white flex items-center gap-2 truncate">
					<ShoppingBag class="w-5 h-5 text-[#00EB79]" />
					{t('checkout')}
				</h1>
				{#if cart.totalCount > 0}
					<p class="text-xs text-slate-500 dark:text-slate-400 truncate">
						{#if cart.activeItems.length === 0 && cart.sourcingItems.length > 0}
							Verified Sourcing
						{:else if cart.isActiveMultiMerchant}
							{t('multi_merchant_cart', { count: cart.activeBaskets.length })}
						{:else}
							{t('single_merchant_cart', { name: cart.activeBaskets[0]?.restaurantName || cart.restaurantName || t('restaurant') })}
						{/if}
					</p>
				{/if}
			</div>
		</div>

		{#if cart.totalCount > 0}
			<Button
				variant="ghost"
				size="sm"
				class="text-rose-600 dark:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-950/30 rounded-xl text-xs font-bold gap-1.5 cursor-pointer"
				onclick={() => {
					co.clearPersisted();
					cart.clear();
					goto('/cart');
				}}
			>
				<Trash2 class="w-3.5 h-3.5" />
				<span class="hidden sm:inline">{t('clear_cart')}</span>
			</Button>
		{/if}
	</div>

	{#if isNavigatingToOrder}
		<div class="py-24 text-center bg-white dark:bg-slate-900 rounded-3xl border border-emerald-500/20 p-8 space-y-4 animate-in fade-in zoom-in-95 duration-300 shadow-sm">
			<div class="w-16 h-16 rounded-full bg-emerald-500/15 text-[#00EB79] flex items-center justify-center mx-auto animate-bounce">
				<CheckCircle2 class="w-10 h-10 text-[#00EB79]" />
			</div>
			<h2 class="text-xl font-black text-slate-900 dark:text-white">
				{t('order_placed_successfully')}
			</h2>
			<p class="text-xs text-slate-500 dark:text-slate-400 max-w-sm mx-auto">
				{t('redirecting_to_order_tracking')}
			</p>
		</div>
	{:else if cart.items.length === 0 && cart.sourcingItems.length > 0}
		<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200/80 dark:border-slate-800 p-5 sm:p-6 space-y-5 shadow-xs">
			<div class="flex items-center justify-between gap-3 flex-wrap border-b border-slate-100 dark:border-slate-800 pb-4">
				<div class="flex items-center gap-3">
					<div class="w-11 h-11 rounded-2xl bg-emerald-50 dark:bg-emerald-950/40 text-emerald-600 dark:text-[#00EB79] flex items-center justify-center shrink-0">
						<Package class="w-5 h-5" />
					</div>
					<div>
						<h2 class="text-base font-black text-slate-900 dark:text-white">Verified Sourcing Cart</h2>
						<p class="text-xs text-slate-500 dark:text-slate-400">
							{cart.sourcingCount} {cart.sourcingCount === 1 ? 'item' : 'items'} ready for concierge checkout
						</p>
					</div>
				</div>
				<Button
					variant="outline"
					size="sm"
					class="rounded-xl text-xs font-bold text-rose-600 dark:text-rose-400 border-rose-200 dark:border-rose-900/50 hover:bg-rose-50 dark:hover:bg-rose-950/30 cursor-pointer"
					onclick={() => cart.clearSourcing()}
				>
					<Trash2 class="w-3.5 h-3.5 mr-1.5" />
					Clear
				</Button>
			</div>

			<div class="divide-y divide-slate-100 dark:divide-slate-800">
				{#each cart.sourcingItems as item (item.candidate_key)}
					{@const unitMajor = (item.total_price_minor || 0) / 100}
					{@const lineMajor = unitMajor * (item.quantity || 1)}
					<div class="py-3.5 flex items-center justify-between gap-3 flex-wrap sm:flex-nowrap">
						<div class="flex items-center gap-3 min-w-0 flex-1">
							{#if item.image_url}
								<img src={item.image_url} alt={item.title} class="w-14 h-14 rounded-xl object-cover border border-slate-200 dark:border-slate-700 shrink-0" />
							{:else}
								<div class="w-14 h-14 rounded-xl bg-slate-100 dark:bg-slate-800 flex items-center justify-center text-slate-400 shrink-0">
									<Package class="w-5 h-5" />
								</div>
							{/if}
							<div class="min-w-0">
								<p class="text-sm font-bold text-slate-900 dark:text-white truncate">{item.title}</p>
								<p class="text-xs text-slate-500 dark:text-slate-400 truncate">
									{item.brand || item.badge || 'Verified Sourcing'} · {i18n.formatPrice(unitMajor, item.currency)} each
								</p>
							</div>
						</div>

						<div class="flex items-center gap-3 shrink-0 ml-auto">
							<div class="inline-flex items-center rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 p-0.5">
								<button
									type="button"
									aria-label="Decrease quantity"
									onclick={() => cart.updateSourcingQuantity(item.candidate_key, (item.quantity || 1) - 1)}
									class="w-7 h-7 rounded-lg flex items-center justify-center text-slate-600 dark:text-slate-300 hover:bg-white dark:hover:bg-slate-700 cursor-pointer"
								>
									<Minus class="w-3.5 h-3.5" />
								</button>
								<span class="w-7 text-center text-xs font-black text-slate-900 dark:text-white">{item.quantity || 1}</span>
								<button
									type="button"
									aria-label="Increase quantity"
									onclick={() => cart.updateSourcingQuantity(item.candidate_key, (item.quantity || 1) + 1)}
									class="w-7 h-7 rounded-lg flex items-center justify-center text-slate-600 dark:text-slate-300 hover:bg-white dark:hover:bg-slate-700 cursor-pointer"
								>
									<Plus class="w-3.5 h-3.5" />
								</button>
							</div>
							<div class="min-w-[76px] text-right font-mono text-sm font-black text-slate-900 dark:text-white">
								{i18n.formatPrice(lineMajor, item.currency)}
							</div>
						</div>
					</div>
				{/each}
			</div>

			<div class="pt-4 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between gap-4 flex-wrap">
				<div>
					<span class="text-xs text-slate-500 dark:text-slate-400 block">Estimated All-Inclusive Total</span>
					<span class="text-xl font-black font-mono text-slate-900 dark:text-white">
						{i18n.formatPrice(cart.sourcingTotal, cart.sourcingItems[0]?.currency)}
					</span>
				</div>
				<a href="/sourcing/checkout">
					<Button class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl px-6 text-xs font-black h-11 shadow-md shadow-[#00EB79]/25 gap-1.5 cursor-pointer">
						<span>Proceed to Checkout</span>
						<ArrowRight class="w-4 h-4" />
					</Button>
				</a>
			</div>
		</div>
	{:else if cart.totalCount === 0}
		<div class="py-24 text-center bg-white dark:bg-slate-900 rounded-3xl border border-slate-200/80 dark:border-slate-800 p-8 space-y-4">
			<div class="w-16 h-16 rounded-full bg-emerald-50 dark:bg-emerald-950/30 flex items-center justify-center mx-auto">
				<ShoppingBag class="w-8 h-8 text-[#00EB79]" />
			</div>
			<h2 class="text-xl font-bold text-slate-900 dark:text-white">{t('empty_cart')}</h2>
			<p class="text-xs text-slate-500 dark:text-slate-400 max-w-sm mx-auto">{t('empty_cart_desc')}</p>
			<a href="/">
				<Button class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl px-6 text-xs font-bold h-11 mt-2 cursor-pointer">{t('browse_menu')}</Button>
			</a>
		</div>
	{:else}
		{#if checkoutFlowMode === 'multi_step'}
			<StepBar {step} onGo={handleStepGo} />
		{/if}

		{#if allergenConflicts.length > 0}
			<div class="rounded-2xl p-4 bg-rose-50 dark:bg-rose-950/40 border border-rose-300 dark:border-rose-800 flex items-start justify-between gap-3 flex-wrap">
				<div class="flex items-start gap-3">
					<ShieldAlert class="w-5 h-5 text-rose-600 dark:text-rose-400 shrink-0 mt-0.5" />
					<div class="space-y-1 text-xs">
						<p class="font-black text-rose-800 dark:text-rose-200">
							{allergenHardBlock
								? 'Allergen AI Guard Blocked Checkout'
								: 'Allergen Warning'}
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
				{@render children()}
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
							{:else if checkoutFlowMode === 'multi_step' && step < 3}
								<span>{t('co_continue')}</span><ArrowRight class="w-4 h-4" />
							{:else}
								<CheckCircle2 class="w-4 h-4" />
								<span>{effectiveQuote ? t('co_confirm_order', { amount: money(effectiveQuote.total, effectiveQuote.currency) }) : t('place_order')}</span>
							{/if}
						</Button>
						{#if checkoutFlowMode === 'multi_step' && step > 1}
							<Button variant="outline" class="w-full rounded-xl h-10 text-xs font-bold cursor-pointer" onclick={back} disabled={placing}>
								<ArrowLeft class="w-3.5 h-3.5 mr-1" />{t('co_back')}
							</Button>
						{/if}
					</div>
				</OrderSummary>
			</div>
		</div>

		<div class="lg:hidden fixed inset-x-0 bottom-[calc(3.9rem+env(safe-area-inset-bottom))] z-40 bg-white/95 dark:bg-[#071913]/98 backdrop-blur-md border-t border-slate-200 dark:border-white/10 px-4 py-3 flex items-center gap-3">
			{#if checkoutFlowMode === 'multi_step' && step > 1}
				<Button variant="outline" size="icon" class="rounded-xl h-12 w-12 shrink-0 cursor-pointer" onclick={back} disabled={placing} aria-label={t('co_back')}>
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
				{:else if checkoutFlowMode === 'multi_step' && step < 3}
					<span>{t('co_continue')}</span><ArrowRight class="w-4 h-4" />
				{:else}
					<span>{t('place_order')}</span>
				{/if}
			</Button>
		</div>
	{/if}
</div>
