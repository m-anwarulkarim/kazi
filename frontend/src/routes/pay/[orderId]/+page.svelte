<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { t } from '$lib/i18n/index.svelte.js';
	import { Loader2, ShieldCheck } from 'lucide-svelte';

	// Stripe.js is loaded from Stripe's own origin (required for PCI scope); card data never touches our servers.
	type StripeInstance = {
		elements: (o: { clientSecret: string }) => { create: (t: string) => { mount: (el: HTMLElement) => void; destroy: () => void } };
		confirmPayment: (o: { elements: unknown; confirmParams: { return_url: string } }) => Promise<{ error?: { message?: string } }>;
	};
	const stripeFactory = () => (window as unknown as { Stripe?: (key: string) => StripeInstance }).Stripe;

	const orderId = $derived(page.params.orderId ?? '');
	let host: HTMLElement | undefined = $state();
	let loading = $state(true);
	let paying = $state(false);
	let error = $state('');
	let amountText = $state('');
	let stripe: StripeInstance | null = null;
	let elements: ReturnType<StripeInstance['elements']> | null = null;
	let paymentEl: { destroy: () => void } | null = null;

	function loadStripeJs(): Promise<void> {
		if (stripeFactory()) return Promise.resolve();
		return new Promise((resolve, reject) => {
			const s = document.createElement('script');
			s.src = 'https://js.stripe.com/v3/';
			s.async = true;
			s.onload = () => resolve();
			s.onerror = () => reject(new Error('stripe.js failed to load'));
			document.head.appendChild(s);
		});
	}

	onMount(async () => {
		try {
			// Idempotent on the server: the same order always returns the same PaymentIntent.
			const res = await api.post<{ client_secret: string; publishable_key: string; amount_minor: number; currency: string }>(
				'/payments/stripe/checkout',
				{ order_id: orderId }
			);
			if (!res.success || !res.data?.client_secret || !res.data.publishable_key) {
				error = res.error ?? t('p4_pay_not_available');
				return;
			}
			await loadStripeJs();
			stripe = stripeFactory()!(res.data.publishable_key);
			elements = stripe.elements({ clientSecret: res.data.client_secret });
			const element = elements.create('payment');
			paymentEl = element;
			if (host) element.mount(host);
			amountText = new Intl.NumberFormat('en-GB', { style: 'currency', currency: res.data.currency }).format(res.data.amount_minor / 100);
		} catch {
			error = t('p4_pay_not_available');
		} finally {
			loading = false;
		}
	});

	onDestroy(() => paymentEl?.destroy());

	async function pay() {
		if (!stripe || !elements || paying) return;
		paying = true;
		error = '';
		const { error: err } = await stripe.confirmPayment({
			elements,
			confirmParams: { return_url: `${window.location.origin}/orders/track/${orderId}` }
		});
		// On success Stripe redirects away; we only get here for errors (e.g. card declined).
		if (err) error = err.message ?? t('p4_pay_failed');
		paying = false;
	}
</script>

<svelte:head>
	<title>{t('p4_pay_title')} | {t('app_name')}</title>
</svelte:head>

<div class="max-w-md mx-auto px-4 py-10 space-y-5">
	<h1 class="text-xl font-black flex items-center gap-2"><ShieldCheck class="w-5 h-5 text-emerald-600" /> {t('p4_pay_title')}</h1>
	{#if amountText}<p class="text-sm text-slate-500">{t('p4_pay_amount')}: <b>{amountText}</b></p>{/if}

	{#if loading}
		<div class="py-10 flex justify-center"><Loader2 class="w-6 h-6 animate-spin" /></div>
	{/if}
	<div bind:this={host} class:hidden={loading || !!(error && !paymentEl)}></div>

	{#if error}
		<p role="alert" class="text-sm text-red-600">{error}</p>
	{/if}

	{#if !loading && paymentEl}
		<button type="button" onclick={pay} disabled={paying} class="w-full py-3 rounded-2xl bg-slate-900 text-white font-bold disabled:opacity-60 cursor-pointer">
			{paying ? t('p4_pay_processing') : t('p4_pay_now')}
		</button>
	{/if}
	<button type="button" onclick={() => goto(`/orders/track/${orderId}`)} class="w-full text-xs text-slate-500 underline cursor-pointer">{t('p4_pay_later')}</button>
</div>
