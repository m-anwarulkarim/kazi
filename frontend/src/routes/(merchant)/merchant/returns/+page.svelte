<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatPrice, t } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';
	import FilterDropdown from '$lib/components/admin/FilterDropdown.svelte';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import { RotateCcw, RefreshCw, CheckCircle2, XCircle, ShieldCheck } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let returns = $state<any[]>([]);
	let searchQuery = $state('');

	let filteredReturns = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return returns;
		return returns.filter((r: any) =>
			(r.order_number ?? '').toLowerCase().includes(q) ||
			(r.customer_name ?? '').toLowerCase().includes(q) ||
			(r.tracking_code ?? '').toLowerCase().includes(q) ||
			(r.status ?? '').toLowerCase().includes(q) ||
			(r.reason ?? '').toLowerCase().includes(q) ||
			(r.reason_category ?? '').toLowerCase().includes(q) ||
			(r.inspection_notes ?? '').toLowerCase().includes(q) ||
			(r.id ?? '').toLowerCase().includes(q)
		);
	});

	let inspectTarget = $state<any>(null);
	let resultType = $state<'approved' | 'partial' | 'rejected'>('approved');
	let refundBdt = $state(0);
	let notes = $state('');
	let submitting = $state(false);

	async function loadReturns() {
		loading = true;
		try {
			const res = await api.get<any[]>('/restaurants/my/returns');
			if (res.success) returns = res.data || [];
		} finally {
			loading = false;
		}
	}

	function openInspect(r: any) {
		inspectTarget = r;
		resultType = 'approved';
		refundBdt = Number(r.refund_amount_bdt || 0);
		notes = '';
	}

	async function submitInspect(e: SubmitEvent) {
		e.preventDefault();
		if (!inspectTarget) return;
		submitting = true;
		try {
			const res = await api.put(`/restaurants/my/returns/${inspectTarget.id}/inspect`, {
				inspection_result: resultType,
				inspection_notes: notes.trim(),
				refund_amount_bdt: Number(refundBdt || 0)
			});
			if (res.success) {
				toast.success(res.message || (t('ui_return_inspected_processed')));
				inspectTarget = null;
				await loadReturns();
			} else {
				toast.error(res.error || 'Failed to inspect return');
			}
		} finally {
			submitting = false;
		}
	}

	onMount(loadReturns);
</script>

<svelte:head>
	<title>{t('ui_return_inspections_kazi_merchant')}</title>
</svelte:head>

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 class="text-xl sm:text-2xl font-extrabold text-foreground dark:text-white flex items-center gap-2">
				<RotateCcw class="w-6 h-6 text-amber-500" />
				{t('ui_return_parcel_inspection_refunds')}
			</h1>
			<p class="text-xs sm:text-sm text-muted-foreground mt-1">
				{t('ui_inspect_returned_parcels_and_trigger_insta')}
			</p>
		</div>
		<Button variant="outline" size="sm" onclick={loadReturns} class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer">
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			{t('refresh')}
		</Button>
	</div>

	<SearchToolbar bind:value={searchQuery} placeholder={t('ui_search_returns')} compact resultCount={filteredReturns.length} totalCount={returns.length} />

	<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
		{#if filteredReturns.length === 0 && !loading}
			<Card class="md:col-span-2 rounded-3xl p-10 text-center space-y-3">
				<p class="text-xs text-muted-foreground">
					{searchQuery.trim().length > 0 ? 'No return shipments match your search.' : t('ui_no_return_shipments_for_your_store')}
				</p>
				{#if searchQuery.trim().length > 0}
					<Button variant="outline" size="sm" onclick={() => (searchQuery = '')} class="rounded-xl text-xs cursor-pointer">
						Clear search
					</Button>
				{/if}
			</Card>
		{:else}
			{#each filteredReturns as rt (rt.id)}
				<Card class="rounded-3xl border-border">
					<CardHeader class="pb-3 border-b border-border flex flex-row items-center justify-between">
						<div>
							<CardTitle class="text-sm font-extrabold">#{rt.order_number} · {rt.customer_name}</CardTitle>
							<p class="text-[11px] font-mono text-indigo-600">{rt.tracking_code}</p>
						</div>
						<Badge variant="outline" class="text-[10px] uppercase">{rt.status}</Badge>
					</CardHeader>
					<CardContent class="p-4 space-y-3 text-xs">
						<p><strong>{t('reason')}</strong> [{rt.reason_category}] {rt.reason}</p>
						<p><strong>{t('ui_refund_value')}</strong> {formatPrice(rt.refund_amount_bdt)}</p>
						{#if rt.status !== 'completed' && rt.status !== 'rejected'}
							<Button size="sm" onclick={() => openInspect(rt)} class="rounded-xl bg-[#00EB79] text-[#04110D] font-bold text-xs gap-1.5 cursor-pointer">
								<ShieldCheck class="w-3.5 h-3.5" />
								{t('ui_inspect_process_refund')}
							</Button>
						{:else if rt.inspection_result === 'rejected'}
							<p class="text-rose-600 font-bold flex items-center gap-1"><XCircle class="w-3.5 h-3.5" /> Rejected: {rt.inspection_notes}</p>
						{:else}
							<p class="text-emerald-600 font-bold flex items-center gap-1"><CheckCircle2 class="w-3.5 h-3.5" /> Refunded ({rt.inspection_result})</p>
						{/if}
					</CardContent>
				</Card>
			{/each}
		{/if}
	</div>
</div>

<Dialog.Root open={!!inspectTarget} onOpenChange={(o) => !o && (inspectTarget = null)}>
	<Dialog.Content class="max-w-md rounded-3xl">
		<Dialog.Header>
			<Dialog.Title>{t('ui_inspect_return_parcel')}</Dialog.Title>
			<Dialog.Description class="text-xs">{inspectTarget?.tracking_code} · #{inspectTarget?.order_number}</Dialog.Description>
		</Dialog.Header>
		<form onsubmit={submitInspect} class="space-y-3.5 pt-2">
			<div class="space-y-1">
				<Label class="text-xs font-bold">Inspection Decision</Label>
				<FilterDropdown
					value={resultType}
					options={[
						{ value: 'approved', label: 'Approved — Full Refund to Wallet', dotColor: 'emerald' },
						{ value: 'partial', label: 'Partial Refund to Wallet', dotColor: 'amber' },
						{ value: 'rejected', label: 'Rejected — No Refund', dotColor: 'rose' }
					]}
					showAllOption={false}
					searchable={false}
					widthClass="w-full"
					menuWidthClass="w-80"
					onchange={(val) => (resultType = val as 'approved' | 'partial' | 'rejected')}
				/>
			</div>
			{#if resultType === 'partial'}
				<div class="space-y-1">
					<Label class="text-xs font-bold">Refund Amount ({country.currencyCode || i18n.currency})</Label>
					<Input type="number" min="0.01" step="0.01" inputmode="decimal" bind:value={refundBdt} class="h-9 rounded-xl text-xs" />
				</div>
			{/if}
			<div class="space-y-1">
				<Label class="text-xs font-bold">Inspection Notes</Label>
				<Input bind:value={notes} placeholder="Packaging opened / verified item condition..." class="h-9 rounded-xl text-xs" />
			</div>
			<Dialog.Footer class="gap-2 pt-2">
				<Button type="button" variant="outline" onclick={() => (inspectTarget = null)} class="rounded-xl text-xs cursor-pointer">Cancel</Button>
				<Button type="submit" disabled={submitting} class="rounded-xl bg-[#00EB79] text-[#04110D] text-xs font-bold cursor-pointer">
					{submitting ? 'Processing...' : 'Confirm Decision'}
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
