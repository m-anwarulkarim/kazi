<script lang="ts">
	import { mediaUrl } from '$lib/utils/media-url';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import AdminImportCardSourceBar from './AdminImportCardSourceBar.svelte';
	import AdminSourcingXRayPanel from '../../../routes/(admin)/admin/sourcing/_components/AdminSourcingXRayPanel.svelte';
	import {
		Globe2,
		Clock,
		ScanSearch,
		SlidersHorizontal,
		ChevronUp,
		ChevronDown,
		CheckCircle2,
		X
	} from 'lucide-svelte';

	type DeliveryMethod = 'seller_direct' | 'own_fleet' | 'courier_api';

	export interface ImportQuoteDraft {
		overridePriceMajor: string;
		commissionMajor: string;
		deliveryChargeMajor: string;
		originCountry: string;
		deliveryMethod: DeliveryMethod;
		etaLabel: string;
	}

	const DELIVERY_METHOD_OPTIONS: Array<{ value: DeliveryMethod; label: string }> = [
		{ value: 'own_fleet', label: 'KAZI Fleet' },
		{ value: 'courier_api', label: 'Courier API' },
		{ value: 'seller_direct', label: 'Seller Direct' }
	];

	let {
		imp,
		canEdit = false,
		actingImportId = null,
		expandedXRay = false,
		expandedQuote = false,
		quoteDraft = null,
		rejectReason = $bindable(''),
		fmtMinor,
		onToggleXRay,
		onToggleQuote,
		onApprove,
		onReject,
		onUpdated
	}: {
		imp: any;
		canEdit?: boolean;
		actingImportId?: string | null;
		expandedXRay?: boolean;
		expandedQuote?: boolean;
		quoteDraft?: ImportQuoteDraft | null;
		rejectReason?: string;
		fmtMinor: (minor: number | undefined, cur?: string) => string;
		onToggleXRay: () => void;
		onToggleQuote: () => void;
		onApprove: (useDraft: boolean) => void;
		onReject: () => void;
		onUpdated: () => void;
	} = $props();

	const thumbSrc = $derived(mediaUrl(imp.image_url || imp.image_urls?.[0] || ''));
	const statusBadgeClass = $derived(
		imp.approval_status === 'approved'
			? 'bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-emerald-950/50 dark:text-emerald-300 dark:border-emerald-800'
			: imp.approval_status === 'rejected'
				? 'bg-rose-50 text-rose-700 border border-rose-200 dark:bg-rose-950/50 dark:text-rose-300 dark:border-rose-800'
				: 'bg-amber-50 text-amber-800 border border-amber-200 dark:bg-amber-950/50 dark:text-amber-300 dark:border-amber-800'
	);
</script>

<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 space-y-3 shadow-2xs">
	<div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
		<div class="flex gap-3 min-w-0">
			{#if thumbSrc}
				<img
					src={thumbSrc}
					alt={imp.name}
					class="h-16 w-16 shrink-0 rounded-xl border border-slate-200 dark:border-slate-700 object-cover bg-white"
				/>
			{:else}
				<div class="flex h-16 w-16 shrink-0 items-center justify-center rounded-xl border border-dashed border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-300">
					<Globe2 class="h-5 w-5" />
				</div>
			{/if}

			<div class="min-w-0 space-y-1">
				<div class="flex flex-wrap items-center gap-1.5">
					<Badge variant="outline" class="text-[10px] font-bold">{imp.merchant_name}</Badge>
					<Badge class="text-[10px] font-bold uppercase {statusBadgeClass}">
						{(imp.approval_status || '').replace('_', ' ')}
					</Badge>
					{#if imp.brand}
						<Badge variant="outline" class="text-[10px] font-bold">{imp.brand}</Badge>
					{/if}
					{#if imp.origin_country}
						<Badge class="bg-indigo-50 text-indigo-700 border border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 text-[10px] font-bold">
							Origin: {imp.origin_country}
						</Badge>
					{/if}
					{#if imp.eta_label}
						<Badge variant="outline" class="text-[10px] font-bold gap-0.5">
							<Clock class="h-2.5 w-2.5" />
							{imp.eta_label}
						</Badge>
					{/if}
				</div>

				<p class="text-sm font-black text-slate-900 dark:text-white">{imp.name}</p>

				<div class="flex flex-wrap items-center gap-3 text-xs text-slate-500">
					<span>Source Cost: <strong class="font-mono text-slate-800 dark:text-slate-100">{fmtMinor(imp.source_cost_minor, imp.currency)}</strong></span>
					<span>Merchant Price: <strong class="font-mono text-[#5B4DFF]">{fmtMinor(imp.price_minor, imp.currency)}</strong></span>
					<span>Markup: <strong class="font-mono">{Number(imp.markup_pct || 0).toFixed(1)}%</strong></span>
					{#if imp.delivery_charge_minor === 0}
						<span class="inline-flex items-center rounded-md bg-emerald-100 dark:bg-emerald-950/70 px-1.5 py-0.5 text-[10px] font-black text-emerald-700 dark:text-emerald-300">
							Free Delivery
						</span>
					{:else if (imp.delivery_charge_minor ?? 0) > 0}
						<span>Delivery: <strong class="font-mono text-slate-800 dark:text-slate-100">{fmtMinor(imp.delivery_charge_minor, imp.currency)}</strong></span>
					{/if}
				</div>

				<!-- Admin-Only Supplier Source Pill, Open Source ↗, Unconfirmed Shipping & Call Vendor -->
				<div class="flex flex-wrap items-center gap-2 pt-0.5">
					<AdminImportCardSourceBar
						variant="header"
						importId={imp.id}
						title={imp.name}
						merchantId={imp.merchant_id}
						merchantName={imp.merchant_name}
						merchantPhone={imp.merchant_phone || ''}
						sourceDomain={imp.source_domain}
						sourceUrl={imp.source_url}
						deliveryPriceUnconfirmed={Boolean(imp.delivery_price_unconfirmed)}
						linkedOrderId={imp.linked_order_id || ''}
					/>
					<button
						type="button"
						onclick={onToggleXRay}
						class="inline-flex items-center gap-1 rounded-lg border border-indigo-200 dark:border-indigo-800 px-2 py-0.5 text-[11px] font-bold text-[#5B4DFF] hover:bg-indigo-50 dark:hover:bg-indigo-950/40 cursor-pointer"
					>
						<ScanSearch class="h-3 w-3" />
						<span>{expandedXRay ? 'Hide X-Ray' : 'X-Ray Details'}</span>
					</button>
				</div>

				{#if imp.rejection_reason}
					<p class="text-[11px] font-semibold text-rose-600">Rejection reason: {imp.rejection_reason}</p>
				{/if}
			</div>
		</div>

		{#if canEdit}
			<div class="flex flex-col gap-2 sm:w-72 shrink-0">
				<div class="flex gap-1.5">
					<Button
						type="button"
						size="sm"
						variant="outline"
						onclick={onToggleQuote}
						class="h-8 flex-1 rounded-xl border-indigo-200 text-[#5B4DFF] hover:bg-indigo-50 dark:hover:bg-indigo-950/40 text-xs font-bold gap-1 cursor-pointer"
					>
						<SlidersHorizontal class="h-3.5 w-3.5" />
						<span>Edit Quote</span>
						{#if expandedQuote}
							<ChevronUp class="h-3.5 w-3.5" />
						{:else}
							<ChevronDown class="h-3.5 w-3.5" />
						{/if}
					</Button>
					<Button
						type="button"
						size="sm"
						disabled={actingImportId === imp.id}
						onclick={() => onApprove(false)}
						class="h-8 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold shrink-0 cursor-pointer"
					>
						Approve
					</Button>
				</div>
				<div class="flex gap-1.5">
					<Input
						type="text"
						bind:value={rejectReason}
						placeholder="Rejection reason (optional)"
						class="h-8 text-xs"
					/>
					<Button
						type="button"
						size="sm"
						variant="outline"
						disabled={actingImportId === imp.id}
						onclick={onReject}
						class="h-8 rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/40 text-xs font-bold shrink-0 cursor-pointer"
					>
						Reject
					</Button>
				</div>
			</div>
		{/if}
	</div>

	{#if expandedXRay}
		<AdminSourcingXRayPanel
			candidateKey={imp.candidate_key || ''}
			snapshot={{
				title: imp.name,
				brand: imp.brand,
				description: imp.description,
				image_url: imp.image_url,
				image_urls: imp.image_urls,
				source_domain: imp.source_domain,
				source_url: imp.source_url,
				origin_country: imp.origin_country,
				delivery_method: imp.delivery_method,
				eta_label: imp.eta_label,
				currency: imp.currency,
				source_cost_minor: imp.source_cost_minor,
				commission_minor: imp.commission_minor,
				delivery_charge_minor: imp.delivery_charge_minor,
				total_price_minor: imp.price_minor
			}}
			onEditQuote={canEdit ? onToggleQuote : undefined}
		/>
	{/if}

	{#if canEdit && expandedQuote && quoteDraft}
		<!-- Auto-expanded Supplier FX X-Ray + Multi-Round Counter-Offer Thread right above Quote Override -->
		<AdminImportCardSourceBar
			variant="quote_xray"
			importId={imp.id}
			title={imp.name}
			imageUrl={thumbSrc}
			currency={imp.currency}
			merchantId={imp.merchant_id}
			merchantName={imp.merchant_name}
			merchantPhone={imp.merchant_phone || ''}
			sourceDomain={imp.source_domain}
			sourceUrl={imp.source_url}
			deliveryPriceUnconfirmed={Boolean(imp.delivery_price_unconfirmed)}
			supplierXRay={imp.supplier_xray || null}
			linkedOrderId={imp.linked_order_id || ''}
			{onUpdated}
		/>

		<div class="rounded-xl border border-indigo-200/80 dark:border-indigo-900/60 bg-indigo-50/40 dark:bg-indigo-950/20 p-3.5 space-y-3">
			<div class="flex items-center justify-between">
				<span class="text-xs font-black text-slate-900 dark:text-white flex items-center gap-1.5">
					<SlidersHorizontal class="h-3.5 w-3.5 text-[#5B4DFF]" />
					Inline Quote &amp; Delivery Override ({imp.currency})
				</span>
				<button
					type="button"
					onclick={onToggleQuote}
					class="text-slate-400 hover:text-slate-700 cursor-pointer"
					aria-label="Close quote editor"
				>
					<X class="h-3.5 w-3.5" />
				</button>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-3 lg:grid-cols-5 gap-2.5">
				<div class="space-y-1">
					<span class="block text-[10px] font-bold uppercase text-slate-500">Final Quoted Price</span>
					<Input type="number" min="0" step="0.01" bind:value={quoteDraft.overridePriceMajor} class="h-8 text-xs font-mono bg-white dark:bg-slate-900" />
				</div>
				<div class="space-y-1">
					<span class="block text-[10px] font-bold uppercase text-slate-500">Commission</span>
					<Input type="number" min="0" step="0.01" bind:value={quoteDraft.commissionMajor} placeholder="Auto" class="h-8 text-xs font-mono bg-white dark:bg-slate-900" />
				</div>
				<div class="space-y-1">
					<span class="block text-[10px] font-bold uppercase text-slate-500">Delivery Charge (0=Free)</span>
					<Input type="number" min="0" step="0.01" bind:value={quoteDraft.deliveryChargeMajor} class="h-8 text-xs font-mono bg-white dark:bg-slate-900" />
				</div>
				<div class="space-y-1">
					<span class="block text-[10px] font-bold uppercase text-slate-500">Origin Country</span>
					<Input type="text" bind:value={quoteDraft.originCountry} placeholder="e.g. GB, BD" class="h-8 text-xs uppercase bg-white dark:bg-slate-900" />
				</div>
				<div class="space-y-1">
					<span class="block text-[10px] font-bold uppercase text-slate-500">ETA Label</span>
					<Input type="text" bind:value={quoteDraft.etaLabel} placeholder="e.g. 2–4 days" class="h-8 text-xs bg-white dark:bg-slate-900" />
				</div>
			</div>

			<div class="flex flex-wrap items-center justify-between gap-3 pt-1">
				<div class="flex flex-wrap items-center gap-1.5">
					<span class="text-[10px] font-bold uppercase text-slate-500 mr-1">Delivery Method:</span>
					{#each DELIVERY_METHOD_OPTIONS as opt (opt.value)}
						<button
							type="button"
							onclick={() => (quoteDraft.deliveryMethod = opt.value)}
							class="rounded-lg border px-2.5 py-1 text-[11px] font-bold transition-colors cursor-pointer {quoteDraft.deliveryMethod === opt.value
								? 'border-[#5B4DFF] bg-[#5B4DFF] text-white'
								: 'border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300'}"
						>
							{opt.label}
						</button>
					{/each}
				</div>

				<Button
					type="button"
					size="sm"
					disabled={actingImportId === imp.id}
					onclick={() => onApprove(true)}
					class="h-8 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold gap-1.5 cursor-pointer"
				>
					<CheckCircle2 class="h-3.5 w-3.5" />
					<span>Save Quote &amp; Approve</span>
				</Button>
			</div>
		</div>
	{/if}
</div>
