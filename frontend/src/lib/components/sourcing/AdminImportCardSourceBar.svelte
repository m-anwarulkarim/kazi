<script lang="ts">
	import { ExternalLink, Globe, AlertTriangle, MessageSquare, Loader2 } from '@lucide/svelte';
	import { api, ApiError } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import QuoteSupplierFxXRayCard, { type AdminSupplierXRay } from './QuoteSupplierFxXRayCard.svelte';
	import QuoteVendorCallButton from './QuoteVendorCallButton.svelte';
	import QuotationNegotiationPanel from './QuotationNegotiationPanel.svelte';

	let {
		variant = 'header',
		importId,
		orderCode = '',
		title = '',
		imageUrl = '',
		currency = 'BDT',
		merchantId = '',
		merchantName = '',
		merchantPhone = '',
		sourceDomain = '',
		sourceUrl = '',
		deliveryPriceUnconfirmed = false,
		supplierXRay = null,
		linkedOrderId = '',
		onUpdated
	}: {
		variant?: 'header' | 'quote_xray';
		importId: string;
		orderCode?: string;
		title?: string;
		imageUrl?: string;
		currency?: string;
		merchantId?: string | null;
		merchantName?: string;
		merchantPhone?: string;
		sourceDomain?: string;
		sourceUrl?: string;
		deliveryPriceUnconfirmed?: boolean;
		supplierXRay?: AdminSupplierXRay | null;
		linkedOrderId?: string | null;
		onUpdated?: () => void;
	} = $props();

	let resolvedOrderId = $state('');
	let showThread = $state(false);
	let openingThread = $state(false);

	const activeOrderId = $derived(resolvedOrderId || linkedOrderId || '');

	async function toggleNegotiationThread() {
		if (showThread) {
			showThread = false;
			return;
		}
		if (activeOrderId) {
			showThread = true;
			return;
		}
		openingThread = true;
		try {
			const res = await api.post<{ order_id: string }>(`/admin/sourcing/imports/${importId}/negotiation`, {});
			if (res.success && res.data?.order_id) {
				resolvedOrderId = res.data.order_id;
				showThread = true;
			} else {
				toast.error(res.message || 'Could not start negotiation thread');
			}
		} catch (e) {
			toast.error(e instanceof ApiError ? e.message : 'Could not start negotiation thread');
		} finally {
			openingThread = false;
		}
	}
</script>

{#if variant === 'header'}
	<div class="flex flex-wrap items-center gap-1.5 pt-1">
		{#if sourceDomain}
			<span class="inline-flex items-center gap-1 rounded-md bg-indigo-50 dark:bg-indigo-950/60 border border-indigo-200 dark:border-indigo-800 px-2 py-0.5 text-[11px] font-mono font-bold text-indigo-700 dark:text-indigo-300">
				<Globe class="h-3 w-3" />
				{sourceDomain}
			</span>
		{/if}
		{#if sourceUrl}
			<a
				href={sourceUrl}
				target="_blank"
				rel="noopener noreferrer"
				class="inline-flex items-center gap-1 rounded-md border border-indigo-200 dark:border-indigo-800 bg-white dark:bg-slate-900 px-2 py-0.5 text-[11px] font-bold text-[#5B4DFF] hover:bg-indigo-50 dark:hover:bg-indigo-950/50 transition-colors"
			>
				<span>Open Source</span>
				<ExternalLink class="h-3 w-3" />
			</a>
		{/if}
		{#if deliveryPriceUnconfirmed}
			<span class="inline-flex items-center gap-1 rounded-md bg-rose-600 text-white px-2 py-0.5 text-[10px] font-black uppercase tracking-wide shadow-2xs">
				<AlertTriangle class="h-3 w-3" />
				Delivery Price Unconfirmed
			</span>
		{/if}
		{#if merchantId || merchantPhone}
			<QuoteVendorCallButton
				mode="admin_to_vendor"
				orderId={activeOrderId || importId}
				orderCode={orderCode || (title || '').slice(0, 18)}
				merchantId={merchantId}
				vendorName={merchantName}
				vendorPhone={merchantPhone}
			/>
		{/if}
	</div>
{:else}
	<div class="space-y-3">
		{#if supplierXRay}
			<QuoteSupplierFxXRayCard
				xray={supplierXRay}
				title={title}
				imageUrl={imageUrl}
				currency={currency}
			/>
		{/if}

		<div class="flex flex-wrap items-center justify-between gap-2">
			<button
				type="button"
				disabled={openingThread}
				onclick={toggleNegotiationThread}
				class="inline-flex h-8 items-center gap-1.5 rounded-xl border border-indigo-200 dark:border-indigo-800 bg-white dark:bg-slate-900 px-3 text-xs font-bold text-[#5B4DFF] hover:bg-indigo-50 dark:hover:bg-indigo-950/50 cursor-pointer disabled:opacity-50"
			>
				{#if openingThread}
					<Loader2 class="h-3.5 w-3.5 animate-spin" />
				{:else}
					<MessageSquare class="h-3.5 w-3.5" />
				{/if}
				<span>{showThread ? 'Hide Counter-Offer Thread' : activeOrderId ? 'Open Counter-Offer Thread' : 'Start Multi-Round Counter-Offer'}</span>
			</button>
			{#if merchantId || merchantPhone}
				<QuoteVendorCallButton
					mode="admin_to_vendor"
					orderId={activeOrderId || importId}
					orderCode={orderCode || (title || '').slice(0, 18)}
					merchantId={merchantId}
					vendorName={merchantName}
					vendorPhone={merchantPhone}
				/>
			{/if}
		</div>

		{#if showThread && activeOrderId}
			<QuotationNegotiationPanel
				role="admin"
				orderId={activeOrderId}
				onUpdated={() => onUpdated?.()}
			/>
		{/if}
	</div>
{/if}
