<script lang="ts">
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Loader2, X, CheckCircle2, AlertTriangle } from 'lucide-svelte';
	import { bdt } from '$lib/utils/finance-ui';

	interface Line { account: string; direction: string; amount: number; line_type: string }
	interface Entry { id: string; type: string; memo: string; created_at: string; total: number; reverses_entry_id?: string; lines: Line[] }
	interface Worked {
		customer_paid: number; merchant_net: number; rider_pay: number; rider_tip: number; commission: number;
		service_fee: number; delivery_margin: number; tax: number; subsidy: number; promo: number; platform_net: number;
	}
	interface Journal { kind: string; id: string; reference: string; entries: Entry[]; worked: Worked; settled: boolean }

	let { kind, id, onclose }: { kind: 'order' | 'ride' | 'parcel'; id: string; onclose: () => void } = $props();

	const isBn = $derived(i18n.isBangla);
	let data = $state<Journal | null>(null);
	let loading = $state(true);
	let error = $state<string | null>(null);

	$effect(() => {
		const k = kind, i = id;
		loading = true; error = null; data = null;
		api.get<Journal>(`/admin/finance/journal/${k}/${i}`)
			.then((res) => {
				if (res.success && res.data) data = res.data;
				else error = res.error || res.message || (isBn ? 'লোড করা যায়নি' : 'Could not load');
			})
			.catch((e) => (error = e instanceof Error ? e.message : String(e)))
			.finally(() => (loading = false));
	});

	const sums = (e: Entry) => ({
		dr: e.lines.filter((l) => l.direction === 'debit').reduce((a, l) => a + l.amount, 0),
		cr: e.lines.filter((l) => l.direction === 'credit').reduce((a, l) => a + l.amount, 0)
	});
	const worked = $derived(
		data
			? [
					[isBn ? 'কাস্টমার দিয়েছে' : 'Customer paid', data.worked.customer_paid],
					[isBn ? 'মার্চেন্ট পেয়েছে (নিট)' : 'Merchant net', data.worked.merchant_net],
					[isBn ? 'রাইডার ডেলিভারি আয়' : 'Rider pay', data.worked.rider_pay],
					[isBn ? 'রাইডার টিপ' : 'Rider tip', data.worked.rider_tip],
					[isBn ? 'কমিশন' : 'Commission', data.worked.commission],
					[isBn ? 'সার্ভিস ফি' : 'Service fee', data.worked.service_fee],
					[isBn ? 'ডেলিভারি মার্জিন' : 'Delivery margin', data.worked.delivery_margin],
					[isBn ? 'ট্যাক্স' : 'Tax', data.worked.tax],
					[isBn ? 'ভর্তুকি' : 'Subsidy', data.worked.subsidy],
					[isBn ? 'প্রোমো' : 'Promo', data.worked.promo],
					[isBn ? 'প্ল্যাটফর্ম নিট' : 'Platform net', data.worked.platform_net]
				]
			: []
	);
</script>

<div class="fixed inset-0 z-50 bg-slate-950/60 backdrop-blur-sm flex items-center justify-center p-4" role="dialog" aria-modal="true" aria-label="Journal">
	<div class="bg-white dark:bg-slate-900 rounded-xl w-full max-w-2xl max-h-[88vh] overflow-y-auto">
		<div class="sticky top-0 bg-white dark:bg-slate-900 flex items-center justify-between p-4 border-b border-slate-200 dark:border-slate-700">
			<h3 class="font-bold text-sm">{isBn ? 'হিসাবের খাতা' : 'Ledger journal'} {data ? `— ${data.reference}` : ''}</h3>
			<button onclick={onclose} aria-label="Close" class="p-1 text-slate-500 hover:text-slate-900"><X class="w-4 h-4" /></button>
		</div>
		<div class="p-4 space-y-4">
			{#if loading}
				<div class="flex items-center justify-center py-10 text-slate-500"><Loader2 class="w-5 h-5 animate-spin mr-2" />{isBn ? 'লোড হচ্ছে…' : 'Loading…'}</div>
			{:else if error}
				<p class="text-sm text-rose-600">{error}</p>
			{:else if data}
				{#if !data.settled || data.entries.length === 0}
					<p class="text-sm text-slate-500">{isBn ? 'এই আইটেমের জন্য এখনও কোনো খাতা-এন্ট্রি নেই (ডেলিভারি হয়নি, বা খাতা চালুর আগের)।' : 'No journal entries for this item yet (not delivered, or from before the ledger went live).'}</p>
				{:else}
					<div class="grid grid-cols-2 sm:grid-cols-3 gap-2">
						{#each worked as [l, v]}
							<div class="rounded-lg border border-slate-200 dark:border-slate-700 p-2"><div class="text-[10px] text-slate-500">{l}</div><div class="text-sm font-bold">{bdt(v as number)}</div></div>
						{/each}
					</div>
					{#each data.entries as e (e.id)}
						{@const s = sums(e)}
						<div class="rounded-lg border border-slate-200 dark:border-slate-700 overflow-hidden">
							<div class="flex items-center justify-between px-3 py-2 bg-slate-50 dark:bg-slate-800 text-xs">
								<span class="font-bold">{e.type}{e.reverses_entry_id ? ` (${isBn ? 'বিপরীত' : 'reversal'})` : ''}</span>
								<span class="text-slate-500">{new Date(e.created_at).toLocaleString(isBn ? 'bn-BD' : 'en-GB')}</span>
							</div>
							<table class="w-full text-xs">
								<thead><tr class="text-left text-slate-500"><th class="px-3 py-1.5">{isBn ? 'অ্যাকাউন্ট' : 'Account'}</th><th class="px-3 text-right">{isBn ? 'ডেবিট' : 'Debit'}</th><th class="px-3 text-right">{isBn ? 'ক্রেডিট' : 'Credit'}</th></tr></thead>
								<tbody>
									{#each e.lines as l, i (i)}
										<tr class="border-t border-slate-100 dark:border-slate-800"><td class="px-3 py-1.5">{l.account}</td><td class="px-3 text-right">{l.direction === 'debit' ? bdt(l.amount) : ''}</td><td class="px-3 text-right">{l.direction === 'credit' ? bdt(l.amount) : ''}</td></tr>
									{/each}
									<tr class="border-t border-slate-200 dark:border-slate-700 font-bold"><td class="px-3 py-1.5 flex items-center gap-1">{#if s.dr === s.cr}<CheckCircle2 class="w-3.5 h-3.5 text-emerald-600" />{isBn ? 'মিলেছে' : 'Balanced'}{:else}<AlertTriangle class="w-3.5 h-3.5 text-rose-600" />{isBn ? 'মেলেনি' : 'Unbalanced'}{/if}</td><td class="px-3 text-right">{bdt(s.dr)}</td><td class="px-3 text-right">{bdt(s.cr)}</td></tr>
								</tbody>
							</table>
						</div>
					{/each}
				{/if}
			{/if}
		</div>
	</div>
</div>
