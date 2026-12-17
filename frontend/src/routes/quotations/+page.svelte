<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { toast } from 'svelte-sonner';
	import { FileText, RefreshCw, ArrowRight, MessageSquare } from '@lucide/svelte';
	import QuotationNegotiationPanel from '$lib/components/sourcing/QuotationNegotiationPanel.svelte';

	interface CustomerQuotationItem {
		id: string;
		order_code: string;
		status: string;
		title: string;
		image_url?: string;
		quantity: number;
		total_price_minor: number;
		currency: string;
		negotiation_round: number;
		last_offered_by?: string;
		updated_at: string;
	}

	let loading = $state(true);
	let items = $state<CustomerQuotationItem[]>([]);
	let selectedId = $state<string>('');

	function fmt(minor: number, cur: string): string {
		const m = (minor || 0) / 100;
		const c = (cur || 'BDT').toUpperCase();
		const sym = c === 'BDT' ? '৳' : c === 'GBP' ? '£' : c === 'USD' ? '$' : c === 'EUR' ? '€' : `${c} `;
		return c === 'BDT' ? `${sym}${Math.round(m).toLocaleString()}` : `${sym}${m.toFixed(2)}`;
	}

	async function loadQuotations() {
		if (!auth.user) {
			loading = false;
			return;
		}
		loading = true;
		try {
			const res = await api.get<{ quotations: CustomerQuotationItem[] }>('/sourcing/quotations');
			if (res.success && res.data?.quotations) {
				items = res.data.quotations;
				if (!selectedId && items.length > 0) {
					selectedId = items[0].id;
				}
			}
		} catch (e) {
			toast.error(e instanceof ApiError ? e.message : 'Failed to load quotations');
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void loadQuotations();
	});
</script>

<svelte:head>
	<title>My Quotations — KAZI</title>
</svelte:head>

<div class="mx-auto max-w-6xl px-4 py-6 sm:px-6 space-y-5">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 class="text-xl font-black text-slate-900 dark:text-white flex items-center gap-2">
				<FileText class="h-5 w-5 text-[#5B4DFF]" />
				<span>My Sourcing Quotations</span>
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400">
				Review quotes from KAZI, negotiate unlimited counter-offer rounds, and approve when ready.
			</p>
		</div>
		<button
			type="button"
			onclick={() => loadQuotations()}
			class="inline-flex h-9 items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3.5 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer"
		>
			<RefreshCw class="h-3.5 w-3.5" />
			<span>Refresh</span>
		</button>
	</div>

	{#if !auth.user}
		<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-8 text-center space-y-3">
			<p class="text-sm font-bold text-slate-800 dark:text-slate-100">Sign in to view and negotiate your quotations</p>
			<a
				href="/login?redirect=/quotations"
				class="inline-flex h-10 items-center gap-2 rounded-xl bg-[#5B4DFF] px-5 text-xs font-bold text-white hover:bg-indigo-700"
			>
				<span>Sign In</span>
				<ArrowRight class="h-3.5 w-3.5" />
			</a>
		</div>
	{:else if loading && items.length === 0}
		<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-8 text-center text-xs text-slate-500">
			Loading your quotations...
		</div>
	{:else if items.length === 0}
		<div class="rounded-2xl border border-dashed border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-900 p-10 text-center space-y-2">
			<MessageSquare class="mx-auto h-8 w-8 text-slate-300 dark:text-slate-600" />
			<p class="text-sm font-bold text-slate-800 dark:text-slate-100">No sourcing quotations yet</p>
			<p class="text-xs text-slate-500">Request a quote from Global Sourcing to start a negotiation thread.</p>
		</div>
	{:else}
		<div class="grid grid-cols-1 lg:grid-cols-12 gap-5 items-start">
			<div class="lg:col-span-4 space-y-2">
				{#each items as q (q.id)}
					<button
						type="button"
						onclick={() => (selectedId = q.id)}
						class="w-full text-left rounded-2xl border p-3.5 transition-all cursor-pointer {selectedId === q.id
							? 'border-[#5B4DFF] bg-indigo-50/60 dark:bg-indigo-950/30 shadow-xs'
							: 'border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 hover:border-slate-300 dark:hover:border-slate-700'}"
					>
						<div class="flex items-center justify-between gap-2">
							<span class="text-xs font-black text-slate-900 dark:text-white">{q.order_code}</span>
							<span class="rounded-full bg-slate-100 dark:bg-slate-800 px-2 py-0.5 text-[10px] font-bold uppercase text-slate-600 dark:text-slate-300">
								{q.status.replace(/_/g, ' ')}
							</span>
						</div>
						<p class="mt-1 text-xs font-semibold text-slate-700 dark:text-slate-200 line-clamp-1">{q.title}</p>
						<div class="mt-2 flex items-center justify-between text-[11px] text-slate-500">
							<span>Qty {q.quantity} · Round {q.negotiation_round}</span>
							<span class="font-mono font-black text-slate-900 dark:text-white">{fmt(q.total_price_minor, q.currency)}</span>
						</div>
					</button>
				{/each}
			</div>

			<div class="lg:col-span-8">
				{#if selectedId}
					{#key selectedId}
						<QuotationNegotiationPanel
							role="customer"
							orderId={selectedId}
							onUpdated={() => loadQuotations()}
						/>
					{/key}
				{/if}
			</div>
		</div>
	{/if}
</div>
