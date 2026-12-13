<script lang="ts">
	import type { Snippet } from 'svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { money, type Quote, type QuoteStatus } from './checkout-state.svelte';

	let {
		quote,
		status,
		message = '',
		isPriority = false,
		children
	}: {
		quote: Quote | null;
		status: QuoteStatus;
		message?: string;
		isPriority?: boolean;
		children?: Snippet;
	} = $props();

	const rows = $derived(
		quote
			? [
					{ label: t('subtotal'), value: quote.subtotal, show: true, tone: '' },
					{
						label: t('delivery_fee'),
						value: quote.delivery_fee,
						show: true,
						tone: '',
						free: quote.delivery_fee === 0
					},
					{ label: t('co_service_fee'), value: quote.service_fee, show: quote.service_fee > 0, tone: '' },
					{
						label: t('co_priority_fee'),
						value: quote.priority_fee,
						show: isPriority || quote.priority_fee > 0,
						tone: 'text-amber-600'
					},
					{ label: t('co_tax'), value: quote.tax, show: quote.tax > 0, tone: '' },
					{ label: t('discount'), value: -quote.discount, show: quote.discount > 0, tone: 'text-emerald-600' },
					{ label: t('co_tip_line'), value: quote.tip, show: quote.tip > 0, tone: 'text-rose-600' }
				].filter((r) => r.show)
			: []
	);
</script>

<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900">
	<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800">
		<CardTitle class="text-sm font-bold text-slate-900 dark:text-white">{t('order_summary')}</CardTitle>
	</CardHeader>
	<CardContent class="p-6 space-y-3 text-xs">
		{#if status === 'loading' && !quote}
			<div class="space-y-3 animate-pulse" aria-busy="true" aria-label={t('co_quote_pending')}>
				{#each [0, 1, 2, 3] as i (i)}
					<div class="flex justify-between">
						<div class="h-3 w-24 rounded bg-slate-200 dark:bg-slate-700"></div>
						<div class="h-3 w-12 rounded bg-slate-200 dark:bg-slate-700"></div>
					</div>
				{/each}
			</div>
		{:else if quote}
			<div class="space-y-3 {status === 'loading' ? 'opacity-60 transition-opacity' : ''}">
				{#each rows as r}
					<div class="flex items-center justify-between text-slate-600 dark:text-slate-400 {r.tone}">
						<span>{r.label}</span>
						<span class="font-bold {r.tone || 'text-slate-800 dark:text-white'}">
							{#if r.free}{t('co_free')}{:else}{r.value < 0 ? '- ' : ''}{money(Math.abs(r.value), quote.currency)}{/if}
						</span>
					</div>
				{/each}
			</div>
			<div class="pt-3 border-t border-slate-200 dark:border-slate-700 flex items-center justify-between">
				<span class="text-base font-extrabold text-slate-900 dark:text-white">{t('total')}</span>
				<span class="text-2xl font-black text-[#00EB79]">{money(quote.total, quote.currency)}</span>
			</div>
		{:else if status === 'error'}
			<div class="rounded-xl border border-rose-200 dark:border-rose-800/70 bg-rose-50 dark:bg-rose-950/40 p-3 text-rose-700 dark:text-rose-300 font-semibold" role="alert">
				{message}
			</div>
		{:else if status === 'unavailable'}
			<p class="text-slate-500 dark:text-slate-400">{t('co_quote_unavailable')}</p>
		{:else}
			<p class="text-slate-500 dark:text-slate-400">{t('co_quote_pending')}</p>
		{/if}

		{#if children}
			<div class="pt-2">{@render children()}</div>
		{/if}
	</CardContent>
</Card>
