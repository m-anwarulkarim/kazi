<script lang="ts">
	import { getContext } from 'svelte';
	import DeliveryStep from '$lib/components/checkout/DeliveryStep.svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import type { CheckoutContext } from '../checkout-context';

	const ctx = getContext<CheckoutContext>('checkoutContext');
</script>

<svelte:head>
	<title>{t('co_step_delivery')} | {t('app_name')}</title>
</svelte:head>

{#if ctx}
	<DeliveryStep
		co={ctx.co}
		merchant={ctx.merchant}
		quote={ctx.effectiveQuote}
		savedAddresses={ctx.savedAddresses}
		orderMode={cart.orderMode}
	/>
{/if}
