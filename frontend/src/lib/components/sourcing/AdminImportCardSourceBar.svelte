<script lang="ts">
	import { ExternalLink, Globe, AlertTriangle, MessageSquare, Loader2, Link2, Check, X } from '@lucide/svelte';
	import { api, ApiError } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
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
	let editingSource = $state(false);
	let sourceDraft = $state('');
	let savingSource = $state(false);

	const activeOrderId = $derived(resolvedOrderId || linkedOrderId || '');

	async function saveSourceUrl() {
		if (savingSource) return;
		savingSource = true;
		try {
			const res = await api.put<{ source_url: string; source_domain: string }>(
				`/admin/sourcing/imports/${importId}/source-url`,
				{ source_url: sourceDraft.trim() }
			);
			if (res.success) {
				toast.success('Supplier source URL saved');
				editingSource = false;
				onUpdated?.();
			} else {
				toast.error(res.message || 'Could not update source URL');
			}
		} catch (e) {
			toast.error(e instanceof ApiError ? e.message : 'Could not update source URL');
		} finally {
			savingSource = false;
		}
	}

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
			<Badge variant="outline" class="rounded-md bg-indigo-50 dark:bg-indigo-950/60 border-indigo-200 dark:border-indigo-800 px-2 py-0.5 text-[11px] font-mono font-bold text-indigo-700 dark:text-indigo-300">
				<Globe class="h-3 w-3" />
				{sourceDomain}
			</Badge>
		{/if}
		{#if sourceUrl}
			<Button
				variant="outline"
				size="xs"
				href={sourceUrl}
				target="_blank"
				rel="noopener noreferrer"
				class="h-6 rounded-md border-indigo-200 dark:border-indigo-800 px-2 text-[11px] font-bold text-[#5B4DFF] hover:bg-indigo-50 dark:hover:bg-indigo-950/50"
			>
				<span>Open Source</span>
				<ExternalLink class="h-3 w-3" />
			</Button>
		{/if}
		{#if editingSource}
			<div class="inline-flex items-center gap-1">
				<Input
					type="url"
					bind:value={sourceDraft}
					placeholder="https://amazon.com/dp/..."
					class="h-6 w-48 rounded-md px-2 text-[11px]"
				/>
				<Button type="button" size="xs" disabled={savingSource} onclick={saveSourceUrl} class="h-6 rounded-md bg-emerald-600 hover:bg-emerald-700 text-white px-2 text-[10px] font-bold cursor-pointer">
					{#if savingSource}<Loader2 class="h-3 w-3 animate-spin" />{:else}<Check class="h-3 w-3" />{/if}
				</Button>
				<Button type="button" size="xs" variant="ghost" onclick={() => (editingSource = false)} class="h-6 rounded-md px-1.5 cursor-pointer">
					<X class="h-3 w-3" />
				</Button>
			</div>
		{:else}
			<Button
				type="button"
				size="xs"
				variant="outline"
				onclick={() => {
					sourceDraft = sourceUrl || '';
					editingSource = true;
				}}
				class="h-6 rounded-md border-slate-200 dark:border-slate-700 px-2 text-[10px] font-bold text-slate-600 dark:text-slate-300 cursor-pointer"
			>
				<Link2 class="h-3 w-3" />
				<span>{sourceUrl ? 'Edit URL' : 'Set Source URL'}</span>
			</Button>
		{/if}
		{#if deliveryPriceUnconfirmed}
			<Badge class="rounded-md bg-rose-600 text-white px-2 py-0.5 text-[10px] font-black uppercase tracking-wide shadow-2xs">
				<AlertTriangle class="h-3 w-3" />
				Delivery Price Unconfirmed
			</Badge>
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
			<Button
				type="button"
				size="sm"
				variant="outline"
				disabled={openingThread}
				onclick={toggleNegotiationThread}
				class="h-8 rounded-xl border-indigo-200 dark:border-indigo-800 px-3 text-xs font-bold text-[#5B4DFF] hover:bg-indigo-50 dark:hover:bg-indigo-950/50 cursor-pointer gap-1.5"
			>
				{#if openingThread}
					<Loader2 class="h-3.5 w-3.5 animate-spin" />
				{:else}
					<MessageSquare class="h-3.5 w-3.5" />
				{/if}
				<span>{showThread ? 'Hide Counter-Offer Thread' : activeOrderId ? 'Open Counter-Offer Thread' : 'Start Multi-Round Counter-Offer'}</span>
			</Button>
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
