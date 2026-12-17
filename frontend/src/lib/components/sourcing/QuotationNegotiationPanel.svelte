<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Send, CheckCircle2, XCircle, Clock, RefreshCw, MessageSquare } from '@lucide/svelte';
	import QuoteSupplierFxXRayCard, { type AdminSupplierXRay } from './QuoteSupplierFxXRayCard.svelte';
	import QuoteVendorCallButton from './QuoteVendorCallButton.svelte';

	export interface QuotationRound {
		id: string;
		round_number: number;
		actor_role: 'admin' | 'customer' | 'merchant';
		actor_name: string;
		action_type: 'initial_request' | 'quote' | 'counter_offer' | 'approved' | 'rejected';
		unit_price_minor: number;
		shipping_minor: number;
		total_price_minor: number;
		quantity: number;
		currency: string;
		eta_label?: string;
		note?: string;
		created_at: string;
	}

	export interface NegotiationPayload {
		order: {
			id: string;
			order_code: string;
			order_kind: string;
			status: string;
			title: string;
			image_url?: string;
			quantity: number;
			unit_price_minor: number;
			delivery_charge_minor: number;
			total_price_minor: number;
			currency: string;
			eta_label?: string;
			negotiation_round: number;
			last_offered_by?: string;
			merchant_id?: string | null;
			assigned_agent_id?: string | null;
			assigned_agent_name?: string;
			vendor_name?: string;
			vendor_phone?: string;
			delivery_price_unconfirmed: boolean;
			supplier_xray?: AdminSupplierXRay | null;
		};
		rounds: QuotationRound[];
		can_counter: boolean;
		can_approve: boolean;
		can_reject: boolean;
		waiting_on: 'admin' | 'buyer' | 'closed';
	}

	let {
		role,
		orderId,
		guestToken = '',
		onUpdated
	}: {
		role: 'admin' | 'customer' | 'merchant';
		orderId: string;
		guestToken?: string;
		onUpdated?: (payload: NegotiationPayload) => void;
	} = $props();

	let loading = $state(true);
	let submitting = $state(false);
	let data = $state<NegotiationPayload | null>(null);
	let unitMajor = $state('');
	let shippingMajor = $state('');
	let qtyInput = $state('1');
	let etaInput = $state('');
	let noteInput = $state('');
	let confirmDeliveryCost = $state(false);

	const apiPrefix = $derived(
		role === 'admin'
			? `/admin/sourcing/orders/${orderId}`
			: role === 'merchant'
				? `/merchant/sourcing/orders/${orderId}`
				: `/sourcing/orders/${orderId}`
	);
	const qs = () => (role === 'customer' && guestToken ? `?guest_token=${encodeURIComponent(guestToken)}` : '');
	function fmt(minor: number, cur: string): string {
		const m = (minor || 0) / 100;
		const c = (cur || 'BDT').toUpperCase();
		const sym = c === 'BDT' ? '৳' : c === 'GBP' ? '£' : c === 'USD' ? '$' : c === 'EUR' ? '€' : `${c} `;
		return c === 'BDT' ? `${sym}${Math.round(m).toLocaleString()}` : `${sym}${m.toFixed(2)}`;
	}
	function parseMinor(raw: string): number {
		const n = Number(String(raw || '').replace(/[^0-9.]/g, ''));
		return Number.isFinite(n) && n >= 0 ? Math.round(n * 100) : 0;
	}

	function syncDraft(p: NegotiationPayload) {
		unitMajor = p.order.unit_price_minor > 0 ? (p.order.unit_price_minor / 100).toFixed(2) : '';
		shippingMajor = p.order.delivery_charge_minor > 0 ? (p.order.delivery_charge_minor / 100).toFixed(2) : '0';
		qtyInput = String(Math.max(1, p.order.quantity || 1));
		etaInput = p.order.eta_label || '';
		confirmDeliveryCost = !p.order.delivery_price_unconfirmed;
	}

	export async function load() {
		loading = true;
		try {
			const res = await api.get<NegotiationPayload>(`${apiPrefix}/negotiation${qs()}`);
			if (res.success && res.data) {
				data = res.data;
				syncDraft(res.data);
			}
		} catch (e) {
			toast.error(e instanceof ApiError ? e.message : 'Failed to load quotation thread');
		} finally {
			loading = false;
		}
	}

	async function sendCounterOffer() {
		if (!data || submitting) return;
		const u = parseMinor(unitMajor);
		const s = parseMinor(shippingMajor);
		const q = Math.max(1, parseInt(qtyInput, 10) || 1);
		if (u <= 0) {
			toast.error('Please enter a valid unit price');
			return;
		}
		submitting = true;
		try {
			const res = await api.post<NegotiationPayload>(`${apiPrefix}/counter${qs()}`, {
				unit_price_minor: u,
				shipping_minor: s,
				total_price_minor: u * q + s,
				quantity: q,
				eta_label: etaInput.trim(),
				note: noteInput.trim(),
				confirm_delivery_cost: role === 'admin' && confirmDeliveryCost
			});
			if (res.success && res.data) {
				data = res.data;
				noteInput = '';
				syncDraft(res.data);
				toast.success('Counter-offer sent');
				onUpdated?.(res.data);
			}
		} catch (e) {
			toast.error(e instanceof ApiError ? e.message : 'Failed to send counter-offer');
		} finally {
			submitting = false;
		}
	}

	async function sendDecision(action: 'approve' | 'reject') {
		if (!data || submitting) return;
		submitting = true;
		try {
			const res = await api.post<NegotiationPayload>(`${apiPrefix}/decision${qs()}`, {
				action,
				note: noteInput.trim()
			});
			if (res.success && res.data) {
				data = res.data;
				noteInput = '';
				toast.success(action === 'approve' ? 'Quotation approved!' : 'Quotation rejected');
				onUpdated?.(res.data);
			}
		} catch (e) {
			toast.error(e instanceof ApiError ? e.message : 'Action failed');
		} finally {
			submitting = false;
		}
	}

	onMount(() => { void load(); });
</script>

<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 space-y-4">
	{#if loading && !data}
		<div class="py-8 text-center text-xs font-semibold text-slate-500">Loading quotation negotiation thread...</div>
	{:else if data}
		<!-- Top Header + Scoped Call Button -->
		<div class="flex flex-wrap items-center justify-between gap-2 pb-3 border-b border-slate-100 dark:border-slate-800">
			<div class="flex items-center gap-2 min-w-0">
				<MessageSquare class="h-4 w-4 text-indigo-600 dark:text-indigo-400 shrink-0" />
				<div class="min-w-0">
					<div class="flex flex-wrap items-center gap-2">
						<span class="text-sm font-black text-slate-900 dark:text-white truncate">{data.order.order_code}</span>
						<span class="rounded-full bg-indigo-50 dark:bg-indigo-950/60 px-2 py-0.5 text-[10px] font-bold uppercase text-indigo-700 dark:text-indigo-300">
							{data.order.status.replace(/_/g, ' ')}
						</span>
						<span class="text-[11px] font-semibold text-slate-500">Round {data.order.negotiation_round}</span>
					</div>
					<p class="text-xs text-slate-500 dark:text-slate-400 truncate">{data.order.title}</p>
				</div>
			</div>
			<div class="flex items-center gap-2">
				{#if role === 'admin'}
					<QuoteVendorCallButton
						mode="admin_to_vendor"
						orderId={data.order.id}
						orderCode={data.order.order_code}
						merchantId={data.order.merchant_id}
						vendorName={data.order.vendor_name}
						vendorPhone={data.order.vendor_phone}
					/>
				{:else if role === 'merchant'}
					<QuoteVendorCallButton
						mode="vendor_to_agent"
						orderId={data.order.id}
						orderCode={data.order.order_code}
						assignedAgentId={data.order.assigned_agent_id}
						assignedAgentName={data.order.assigned_agent_name}
					/>
				{/if}
				<button
					type="button"
					onclick={() => load()}
					class="inline-flex h-8 w-8 items-center justify-center rounded-xl border border-slate-200 dark:border-slate-700 text-slate-500 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer"
					aria-label="Refresh thread"
				>
					<RefreshCw class="h-3.5 w-3.5" />
				</button>
			</div>
		</div>

		<!-- Admin-Only Supplier & 2-Hop FX X-Ray Card directly above the quote editor -->
		{#if role === 'admin' && data.order.supplier_xray}
			<QuoteSupplierFxXRayCard
				xray={data.order.supplier_xray}
				title={data.order.title}
				imageUrl={data.order.image_url}
				currency={data.order.currency}
			/>
		{/if}

		<!-- Round History Timeline -->
		<div class="space-y-2.5 max-h-72 overflow-y-auto pr-1">
			{#if !data.rounds || data.rounds.length === 0}
				<div class="rounded-xl border border-dashed border-slate-200 dark:border-slate-700 p-4 text-center text-xs text-slate-500">
					No counter-offer rounds yet. Send Round 1 below to start negotiation.
				</div>
			{:else}
				{#each (data.rounds ?? []) as rd (rd.id)}
					{@const isAdmin = rd.actor_role === 'admin'}
					<div class="flex {isAdmin ? 'justify-start' : 'justify-end'}">
						<div class="max-w-[88%] rounded-2xl border px-3.5 py-2.5 text-xs space-y-1 {isAdmin
							? 'border-indigo-200/80 dark:border-indigo-900/60 bg-indigo-50/60 dark:bg-indigo-950/30'
							: 'border-emerald-200/80 dark:border-emerald-900/60 bg-emerald-50/60 dark:bg-emerald-950/30'}">
							<div class="flex flex-wrap items-center justify-between gap-2">
								<span class="font-black text-slate-900 dark:text-white">
									Round {rd.round_number} · {rd.actor_name || rd.actor_role}
								</span>
								<span class="rounded-md bg-white/80 dark:bg-slate-900 px-1.5 py-0.5 text-[10px] font-bold uppercase text-slate-600 dark:text-slate-300">
									{rd.action_type.replace(/_/g, ' ')}
								</span>
							</div>
							<div class="flex flex-wrap items-center gap-3 font-mono text-[11px] font-bold text-slate-800 dark:text-slate-100">
								<span>Unit: {fmt(rd.unit_price_minor, rd.currency)}</span>
								<span>Qty: {rd.quantity}</span>
								<span>Ship: {fmt(rd.shipping_minor, rd.currency)}</span>
								<span class="text-indigo-700 dark:text-indigo-300">Total: {fmt(rd.total_price_minor, rd.currency)}</span>
							</div>
							{#if rd.eta_label}
								<p class="text-[11px] text-slate-600 dark:text-slate-300 flex items-center gap-1">
									<Clock class="h-3 w-3" /> ETA: {rd.eta_label}
								</p>
							{/if}
							{#if rd.note}
								<p class="text-xs text-slate-700 dark:text-slate-200 pt-0.5">{rd.note}</p>
							{/if}
						</div>
					</div>
				{/each}
			{/if}
		</div>

		<!-- Inline Counter-Offer & Decision Controls (Zero Popup Modals) -->
		{#if data.can_counter}
			<div class="rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/80 dark:bg-slate-950/60 p-3 space-y-3">
				<div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
					<label class="space-y-1">
						<span class="block text-[10px] font-bold uppercase text-slate-500">Unit Price ({data.order.currency})</span>
						<input type="text" inputmode="decimal" bind:value={unitMajor} class="h-8 w-full rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-2.5 text-xs font-mono font-bold text-slate-900 dark:text-white" />
					</label>
					<label class="space-y-1">
						<span class="block text-[10px] font-bold uppercase text-slate-500">Quantity</span>
						<input type="text" inputmode="numeric" bind:value={qtyInput} class="h-8 w-full rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-2.5 text-xs font-mono font-bold text-slate-900 dark:text-white" />
					</label>
					<label class="space-y-1">
						<span class="block text-[10px] font-bold uppercase text-slate-500">Shipping ({data.order.currency})</span>
						<input type="text" inputmode="decimal" bind:value={shippingMajor} class="h-8 w-full rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-2.5 text-xs font-mono font-bold text-slate-900 dark:text-white" />
					</label>
					<label class="space-y-1">
						<span class="block text-[10px] font-bold uppercase text-slate-500">ETA Label</span>
						<input type="text" bind:value={etaInput} placeholder="e.g. 7-12 days" class="h-8 w-full rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-2.5 text-xs text-slate-900 dark:text-white" />
					</label>
				</div>

				<input
					type="text"
					bind:value={noteInput}
					placeholder="Add a note for this round (optional)..."
					class="h-8 w-full rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-2.5 text-xs text-slate-900 dark:text-white"
				/>

				{#if role === 'admin' && data.order.delivery_price_unconfirmed}
					<label class="inline-flex items-center gap-2 text-xs font-semibold text-rose-700 dark:text-rose-300 cursor-pointer">
						<input type="checkbox" bind:checked={confirmDeliveryCost} class="rounded border-rose-300" />
						<span>Mark delivery price as confirmed with this offer</span>
					</label>
				{/if}

				<div class="flex flex-wrap items-center justify-between gap-2 pt-1">
					<div class="flex flex-wrap items-center gap-2">
						<button
							type="button"
							disabled={submitting}
							onclick={sendCounterOffer}
							class="inline-flex h-8 items-center gap-1.5 rounded-xl bg-[#5B4DFF] hover:bg-indigo-700 text-white px-3.5 text-xs font-bold shadow-xs cursor-pointer disabled:opacity-50"
						>
							<Send class="h-3.5 w-3.5" />
							<span>Send Counter-Offer (Round {data.order.negotiation_round + 1})</span>
						</button>
						{#if data.can_approve}
							<button
								type="button"
								disabled={submitting}
								onclick={() => sendDecision('approve')}
								class="inline-flex h-8 items-center gap-1.5 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white px-3.5 text-xs font-bold shadow-xs cursor-pointer disabled:opacity-50"
							>
								<CheckCircle2 class="h-3.5 w-3.5" />
								<span>Approve / Accept Offer</span>
							</button>
						{/if}
					</div>
					{#if data.can_reject}
						<button
							type="button"
							disabled={submitting}
							onclick={() => sendDecision('reject')}
							class="inline-flex h-8 items-center gap-1.5 rounded-xl border border-rose-200 dark:border-rose-800 text-rose-600 dark:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-950/50 px-3 text-xs font-bold cursor-pointer disabled:opacity-50"
						>
							<XCircle class="h-3.5 w-3.5" />
							<span>Reject</span>
						</button>
					{/if}
				</div>
			</div>
		{:else}
			<div class="rounded-xl bg-slate-100 dark:bg-slate-800/70 px-3 py-2 text-xs font-semibold text-slate-600 dark:text-slate-300">
				Negotiation closed ({data.order.status.replace(/_/g, ' ')}).
			</div>
		{/if}
	{/if}
</div>
