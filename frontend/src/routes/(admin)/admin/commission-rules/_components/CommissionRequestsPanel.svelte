<script lang="ts">
	import { api, ApiError } from '$lib/api';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { CheckCircle2, XCircle, Clock, Store } from 'lucide-svelte';
	import { formatPaisa, ruleTypeBadgeClass, ruleTypeLabel } from '../helpers';
	import type { MerchantCommissionRequest } from '../types';

	let {
		requests,
		loading = false,
		onReviewed
	}: {
		requests: MerchantCommissionRequest[];
		loading?: boolean;
		onReviewed: () => void | Promise<void>;
	} = $props();

	let adminNotes = $state<Record<string, string>>({});
	let busyId = $state<string | null>(null);

	function proposedSummary(r: MerchantCommissionRequest): string {
		if (r.proposed_calc_type === 'flat_amount') {
			return `${formatPaisa(r.proposed_flat_amount)} / ${r.proposed_apply_per === 'item' ? 'item' : 'order'}`;
		}
		if (r.proposed_calc_type === 'tiered') {
			const n = Array.isArray(r.proposed_tiers) ? r.proposed_tiers.length : 0;
			return `${n} range tier${n === 1 ? '' : 's'}`;
		}
		return `${Number(r.proposed_pct ?? 0).toFixed(2)}%`;
	}

	async function review(id: string, action: 'approve' | 'reject') {
		if (busyId) return;
		busyId = id;
		try {
			const res = await api.post(`/admin/commission-requests/${id}/review`, {
				action,
				admin_note: (adminNotes[id] || '').trim(),
				auto_apply: action === 'approve'
			});
			if (res.success) {
				toast.success(action === 'approve' ? 'Request approved & rule applied!' : 'Request rejected');
				await onReviewed();
			} else {
				toast.error(res.message || 'Review failed');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Review failed');
		} finally {
			busyId = null;
		}
	}
</script>

<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
	<div class="p-4 border-b border-slate-100 flex items-center justify-between">
		<div>
			<h3 class="text-sm font-extrabold text-slate-900">Merchant Commission Negotiation Requests</h3>
			<p class="text-xs text-slate-500">Approving automatically creates/updates the active commission rule and logs an audit entry</p>
		</div>
	</div>

	{#if loading}
		<div class="py-12 text-center text-xs text-slate-400">Loading requests...</div>
	{:else if requests.length === 0}
		<div class="py-14 text-center text-xs text-slate-400">No merchant commission requests yet.</div>
	{:else}
		<div class="divide-y divide-slate-100">
			{#each requests as req (req.id)}
				<div class="p-4 flex flex-col lg:flex-row lg:items-center justify-between gap-4">
					<div class="space-y-1.5 min-w-0">
						<div class="flex flex-wrap items-center gap-2">
							<a
								href="/admin/stores/{req.merchant_id}"
								class="inline-flex items-center gap-1.5 text-xs font-extrabold text-slate-900 hover:text-[#5B4DFF] hover:underline transition-colors"
							>
								<Store class="w-3.5 h-3.5 text-[#5B4DFF]" />
								{req.merchant_name || req.merchant_id.slice(0, 8)}
							</a>
							<Badge class="{ruleTypeBadgeClass(req.scope)} border text-[10px]">{ruleTypeLabel(req.scope)}</Badge>
							<Badge class="text-[10px] border {req.status === 'approved'
								? 'bg-emerald-50 text-emerald-700 border-emerald-200'
								: req.status === 'rejected'
									? 'bg-rose-50 text-rose-700 border-rose-200'
									: 'bg-amber-50 text-amber-700 border-amber-200'}">
								{#if req.status === 'pending'}
									<Clock class="w-3 h-3 mr-1" />
								{/if}
								{req.status}
							</Badge>
						</div>
						<p class="text-xs text-slate-700">
							Proposed: <strong class="font-mono text-[#5B4DFF]">{proposedSummary(req)}</strong>
							{#if req.product_name}
								<span> • Product: <strong>{req.product_name}</strong></span>
							{:else if req.category_name}
								<span> • Category: <strong>{req.category_name}</strong></span>
							{/if}
						</p>
						<p class="text-xs text-slate-500 italic">“{req.reason}”</p>
						{#if req.admin_note}
							<p class="text-[11px] font-semibold text-slate-600">Admin Note: {req.admin_note}</p>
						{/if}
					</div>

					{#if req.status === 'pending'}
						<div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-2 shrink-0">
							<Input
								value={adminNotes[req.id] || ''}
								oninput={(e) => {
									adminNotes = { ...adminNotes, [req.id]: (e.currentTarget as HTMLInputElement).value };
								}}
								placeholder="Optional admin note..."
								class="h-8 w-48 text-xs rounded-xl"
							/>
							<Button
								size="sm"
								disabled={busyId === req.id}
								onclick={() => review(req.id, 'approve')}
								class="h-8 bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold gap-1 cursor-pointer"
							>
								<CheckCircle2 class="w-3.5 h-3.5" /> Approve &amp; Apply
							</Button>
							<Button
								size="sm"
								variant="destructive"
								disabled={busyId === req.id}
								onclick={() => review(req.id, 'reject')}
								class="h-8 text-xs font-bold gap-1 cursor-pointer"
							>
								<XCircle class="w-3.5 h-3.5" /> Reject
							</Button>
						</div>
					{/if}
				</div>
			{/each}
		</div>
	{/if}
</div>
