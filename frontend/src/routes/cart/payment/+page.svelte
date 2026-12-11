<script lang="ts">
	import { getContext } from 'svelte';
	import { goto } from '$app/navigation';
	import PaymentStep from '$lib/components/checkout/PaymentStep.svelte';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { t, i18n } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import type { CheckoutContext } from '../checkout-context';

	const ctx = getContext<CheckoutContext>('checkoutContext');

	$effect(() => {
		if (ctx && !ctx.isNavigatingToOrder && (!ctx.co.address.trim() || !ctx.co.pinConfirmed)) {
			goto('/cart/delivery');
		}
	});
</script>

<svelte:head>
	<title>{t('co_step_payment')} | {t('app_name')}</title>
</svelte:head>

{#if ctx}
	{#if ctx.corpAllowance?.eligible}
		<div class="mb-4 rounded-2xl border border-indigo-200 bg-indigo-50/70 p-4 dark:border-indigo-900 dark:bg-indigo-950/30">
			<label class="flex cursor-pointer items-center justify-between gap-3">
				<div>
					<p class="text-sm font-extrabold text-indigo-950 dark:text-indigo-200">
						Pay with Corporate Allowance ({ctx.corpAllowance.allowance?.company_name})
					</p>
					<p class="text-xs text-indigo-700 dark:text-indigo-300">
						Remaining Today: {i18n.formatPrice((ctx.corpAllowance.remaining_daily || 0) / (country.current?.config?.minor_units_per_major ?? 100))} • Month: {i18n.formatPrice((ctx.corpAllowance.remaining_monthly || 0) / (country.current?.config?.minor_units_per_major ?? 100))}
					</p>
				</div>
				<input
					type="checkbox"
					checked={ctx.useCorporateAllowance}
					onchange={(e) => {
						const checked = (e.currentTarget as HTMLInputElement).checked;
						ctx.setUseCorporateAllowance(checked);
						if (checked) {
							ctx.co.paymentMethod = 'WALLET';
							void api
								.post('/verticals/corporate/spend', {
									amount: Math.round((ctx.effectiveQuote?.total || 0)),
									note: 'Checkout corporate allowance authorization'
								})
								.then((r: any) => {
									if (r.success) toast.success('Corporate allowance authorized!');
									else {
										ctx.setUseCorporateAllowance(false);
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

	<PaymentStep
		co={ctx.co}
		quote={ctx.effectiveQuote}
		walletBalance={ctx.walletBalance}
		flags={ctx.flags}
		config={ctx.paymentConfig}
	/>
{/if}
