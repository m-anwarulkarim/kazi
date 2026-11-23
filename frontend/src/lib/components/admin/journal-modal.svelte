<script lang="ts">
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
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
				else error = res.error || res.message || (t('could_not_load'));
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
					[t('customer_paid'), data.worked.customer_paid],
					[t('merchant_net'), data.worked.merchant_net],
					[t('rider_pay'), data.worked.rider_pay],
					[t('co_tip_line'), data.worked.rider_tip],
					[t('commission'), data.worked.commission],
					[t('co_service_fee'), data.worked.service_fee],
					[t('delivery_margin'), data.worked.delivery_margin],
					[t('tax'), data.worked.tax],
					[t('subsidy'), data.worked.subsidy],
					[t('promo'), data.worked.promo],
					[t('platform_net'), data.worked.platform_net]
				]
			: []
	);
</script>

<div class="fixed inset-0 z-50 bg-slate-950/60 backdrop-blur-sm flex items-center justify-center p-4" role="dialog" aria-modal="true" aria-label="Journal">
	<div class="bg-white dark:bg-slate-900 rounded-xl w-full max-w-2xl max-h-[88vh] overflow-y-auto">
		<div class="sticky top-0 bg-white dark:bg-slate-900 flex items-center justify-between p-4 border-b border-slate-200 dark:border-slate-700">
			<h3 class="font-bold text-sm">{t('ledger_journal')} {data ? `— ${data.reference}` : ''}</h3>
			<button onclick={onclose} aria-label="Close" class="p-1 text-slate-500 hover:text-slate-900"><X class="w-4 h-4" /></button>
		</div>
		<div class="p-4 space-y-4">
			{#if loading}
				<div class="flex items-center justify-center py-10 text-slate-500"><Loader2 class="w-5 h-5 animate-spin mr-2" />{t('loading_1')}</div>
			{:else if error}
				<p class="text-sm text-rose-600">{error}</p>
			{:else if data}
				{#if !data.settled || data.entries.length === 0}
					<p class="text-sm text-slate-500">{t('no_journal_entries_for_this_item_yet_not_delivered')}</p>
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
								<span class="font-bold">{e.type}{e.reverses_entry_id ? ` (${t('reversal')})` : ''}</span>
								<span class="text-slate-500">{new Date(e.created_at).toLocaleString(isBn ? 'bn-BD' : 'en-GB')}</span>
							</div>
							<table class="w-full text-xs">
								<thead><tr class="text-left text-slate-500"><th class="px-3 py-1.5">{t('account')}</th><th class="px-3 text-right">{t('debit')}</th><th class="px-3 text-right">{t('credit')}</th></tr></thead>
								<tbody>
									{#each e.lines as l, i (i)}
										<tr class="border-t border-slate-100 dark:border-slate-800"><td class="px-3 py-1.5">{l.account}</td><td class="px-3 text-right">{l.direction === 'debit' ? bdt(l.amount) : ''}</td><td class="px-3 text-right">{l.direction === 'credit' ? bdt(l.amount) : ''}</td></tr>
									{/each}
									<tr class="border-t border-slate-200 dark:border-slate-700 font-bold"><td class="px-3 py-1.5 flex items-center gap-1">{#if s.dr === s.cr}<CheckCircle2 class="w-3.5 h-3.5 text-emerald-600" />{t('aigov_filter_balanced')}{:else}<AlertTriangle class="w-3.5 h-3.5 text-rose-600" />{t('unbalanced')}{/if}</td><td class="px-3 text-right">{bdt(s.dr)}</td><td class="px-3 text-right">{bdt(s.cr)}</td></tr>
								</tbody>
							</table>
						</div>
					{/each}
				{/if}
			{/if}
		</div>
	</div>
</div>
