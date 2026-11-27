<script lang="ts">
	import { getContext } from 'svelte';
	import CartItems from '$lib/components/checkout/CartItems.svelte';
	import ExpressSinglePageCheckout from '$lib/components/checkout/ExpressSinglePageCheckout.svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import type { CheckoutContext } from './checkout-context';

	const ctx = getContext<CheckoutContext>('checkoutContext');
</script>

<svelte:head>
	<title>{t('cart')} | {t('app_name')}</title>
</svelte:head>

{#if ctx}
	{#if ctx.checkoutFlowMode === 'single_page'}
		<ExpressSinglePageCheckout
			co={ctx.co}
			quote={ctx.effectiveQuote}
			merchant={ctx.merchant}
			savedAddresses={ctx.savedAddresses}
			walletBalance={ctx.walletBalance}
			flags={ctx.flags}
			paymentConfig={ctx.paymentConfig}
			corpAllowance={ctx.corpAllowance}
			useCorporateAllowance={ctx.useCorporateAllowance}
			onSetUseCorporateAllowance={ctx.setUseCorporateAllowance}
		/>
	{:else}
		<CartItems co={ctx.co} quote={ctx.effectiveQuote} />
	{/if}
{/if}
