<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatPrice } from '$lib/i18n/index.svelte.js';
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
				toast.success(res.message || (isBn ? 'ইন্সপেকশন ও রিফান্ড সম্পন্ন হয়েছে' : 'Return inspected & processed'));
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
	<title>{isBn ? 'রিটার্ন ইন্সপেকশন ও রিফান্ড — KAZI Merchant' : 'Return Inspections — KAZI Merchant'}</title>
</svelte:head>

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 class="text-xl sm:text-2xl font-extrabold text-slate-900 dark:text-white flex items-center gap-2">
				<RotateCcw class="w-6 h-6 text-amber-500" />
				{isBn ? 'রিটার্ন পার্সেল ইন্সপেকশন ও অটো-রিফান্ড' : 'Return Parcel Inspection & Refunds'}
			</h1>
			<p class="text-xs sm:text-sm text-slate-500 mt-1">
				{isBn ? 'কাস্টমারের রিটার্ন শিপমেন্ট যাচাই করে সরাসরি KAZI ওয়ালেটে রিফান্ড অনুমোদন করুন' : 'Inspect returned parcels and trigger instant wallet refunds'}
			</p>
		</div>
		<Button variant="outline" size="sm" onclick={loadReturns} class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer">
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			{isBn ? 'রিফ্রেশ' : 'Refresh'}
		</Button>
	</div>

	<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
		{#if returns.length === 0 && !loading}
			<Card class="md:col-span-2 rounded-3xl p-10 text-center text-xs text-slate-500">
				{isBn ? 'এই মুহূর্তে কোনো রিটার্ন শিপমেন্ট নেই' : 'No return shipments for your store'}
			</Card>
		{:else}
			{#each returns as rt (rt.id)}
				<Card class="rounded-3xl border-slate-200 dark:border-slate-800">
					<CardHeader class="pb-3 border-b border-slate-100 dark:border-slate-800 flex flex-row items-center justify-between">
						<div>
							<CardTitle class="text-sm font-extrabold">#{rt.order_number} · {rt.customer_name}</CardTitle>
							<p class="text-[11px] font-mono text-indigo-600">{rt.tracking_code}</p>
						</div>
						<Badge variant="outline" class="text-[10px] uppercase">{rt.status}</Badge>
					</CardHeader>
					<CardContent class="p-4 space-y-3 text-xs">
						<p><strong>{isBn ? 'কারণ:' : 'Reason:'}</strong> [{rt.reason_category}] {rt.reason}</p>
						<p><strong>{isBn ? 'দাবীকৃত রিফান্ড:' : 'Refund Value:'}</strong> {formatPrice(rt.refund_amount_bdt)}</p>
						{#if rt.status !== 'completed' && rt.status !== 'rejected'}
							<Button size="sm" onclick={() => openInspect(rt)} class="rounded-xl bg-[#00EB79] text-[#04110D] font-bold text-xs gap-1.5 cursor-pointer">
								<ShieldCheck class="w-3.5 h-3.5" />
								{isBn ? 'ইন্সপেকশন ও রিফান্ড দিন' : 'Inspect & Process Refund'}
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
			<Dialog.Title>{isBn ? 'রিটার্ন ইন্সপেকশন' : 'Inspect Return Parcel'}</Dialog.Title>
			<Dialog.Description class="text-xs">{inspectTarget?.tracking_code} · #{inspectTarget?.order_number}</Dialog.Description>
		</Dialog.Header>
		<form onsubmit={submitInspect} class="space-y-3.5 pt-2">
			<div class="space-y-1">
				<Label class="text-xs font-bold">Inspection Decision</Label>
				<select bind:value={resultType} class="w-full h-9 rounded-xl border border-input bg-background px-3 text-xs">
					<option value="approved">Approved — Full Refund to Wallet</option>
					<option value="partial">Partial Refund to Wallet</option>
					<option value="rejected">Rejected — No Refund</option>
				</select>
			</div>
			{#if resultType === 'partial'}
				<div class="space-y-1">
					<Label class="text-xs font-bold">Refund Amount (BDT)</Label>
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
