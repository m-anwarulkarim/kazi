<script lang="ts">
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { PlayCircle, Download, Loader2, ShieldCheck } from 'lucide-svelte';
	import { bdt, downloadAuthed } from '$lib/utils/finance-ui';

	interface Total { id: string; label: string; count: number; gov: number; would_credit: number; legacy_credit: number; delta: number; commission: number; cash_held: number }
	interface Plan {
		generated_at: string; dry_run: boolean; orders: number; rides: number; parcels: number; truncated: boolean;
		per_merchant: Total[]; per_rider: Total[];
		total_gov: number; total_commission: number; total_subsidy: number; total_tax: number;
	}

	const isBn = $derived(i18n.isBangla);
	let plan = $state<Plan | null>(null);
	let loading = $state(false);
	let error = $state<string | null>(null);
	let tab = $state<'merchants' | 'riders'>('merchants');

	async function run() {
		loading = true; error = null;
		try {
			const res = await api.get<Plan>('/admin/finance/backfill/dry-run');
			if (res.success && res.data) plan = res.data;
			else error = res.error || res.message || (t('could_not_compute'));
		} catch (e) { error = e instanceof Error ? e.message : String(e); }
		finally { loading = false; }
	}

	async function csv(view: 'merchants' | 'riders' | 'rows') {
		try { await downloadAuthed(`/admin/finance/backfill/dry-run?format=csv&view=${view}`, `kazi-backfill-${view}.csv`); }
		catch { toast.error(t('download_failed')); }
	}

	const list = $derived(plan ? (tab === 'merchants' ? plan.per_merchant : plan.per_rider) : []);
	const total = $derived(plan ? plan.orders + plan.rides + plan.parcels : 0);
</script>

<svelte:head><title>{t('backfill_preview_46')} — KAZI Admin</title></svelte:head>

<div class="p-4 sm:p-6 space-y-5 max-w-6xl mx-auto">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 class="text-xl font-black text-slate-900 dark:text-white">{t('historical_backfill_preview')}</h1>
			<p class="text-xs text-slate-500">{t('what_would_be_booked_for_orders_rides_and_parcels')}</p>
		</div>
		<Button size="sm" onclick={run} disabled={loading}>{#if loading}<Loader2 class="w-3.5 h-3.5 mr-1 animate-spin" />{:else}<PlayCircle class="w-3.5 h-3.5 mr-1" />{/if}{t('run_dryrun')}</Button>
	</div>

	<Card><CardContent class="p-3 flex items-center gap-2 text-xs text-emerald-700 dark:text-emerald-300"><ShieldCheck class="w-4 h-4 shrink-0" />{t('preview_only_nothing_is_written_and_no_balance_cha')}</CardContent></Card>

	{#if error}
		<Card><CardContent class="p-6 text-sm text-rose-600">{error}</CardContent></Card>
	{:else if !plan}
		<Card><CardContent class="p-10 text-center text-sm text-slate-500">{t('press_run_dryrun')}</CardContent></Card>
	{:else}
		<div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
			{#each [
				[t('unsettled_items'), `${total} (${plan.orders}/${plan.rides}/${plan.parcels})`],
				['GOV', bdt(plan.total_gov)],
				[t('commission'), bdt(plan.total_commission)],
				[t('subsidy_tax'), `${bdt(plan.total_subsidy)} / ${bdt(plan.total_tax)}`]
			] as [l, v]}
				<Card><CardContent class="p-4"><div class="text-[11px] font-semibold text-slate-500">{l}</div><div class="text-lg font-black mt-1">{v}</div></CardContent></Card>
			{/each}
		</div>
		{#if plan.truncated}<p class="text-xs text-amber-600">{t('result_is_capped_partial_list')}</p>{/if}

		<Card>
			<CardContent class="p-4">
				<div class="flex flex-wrap items-center justify-between gap-2 mb-3">
					<div class="inline-flex rounded-md border border-slate-200 dark:border-slate-700 overflow-hidden text-xs">
						<button class="px-3 py-1.5 font-bold {tab === 'merchants' ? 'bg-emerald-600 text-white' : ''}" onclick={() => (tab = 'merchants')}>{t('merchants')}</button>
						<button class="px-3 py-1.5 font-bold {tab === 'riders' ? 'bg-emerald-600 text-white' : ''}" onclick={() => (tab = 'riders')}>{t('riders')}</button>
					</div>
					<div class="flex gap-2">
						<Button variant="outline" size="sm" onclick={() => csv(tab)}><Download class="w-3.5 h-3.5 mr-1" />{t('this_list_csv')}</Button>
						<Button variant="outline" size="sm" onclick={() => csv('rows')}><Download class="w-3.5 h-3.5 mr-1" />{t('all_rows_csv')}</Button>
					</div>
				</div>
				{#if list.length === 0}
					<p class="text-sm text-slate-500">{t('nothing_to_show')}</p>
				{:else}
					<div class="overflow-x-auto">
						<table class="w-full text-xs">
							<thead><tr class="text-left text-slate-500 border-b border-slate-200 dark:border-slate-700"><th class="py-2 pr-2">{t('name_47')}</th><th class="pr-2 text-right">#</th><th class="pr-2 text-right">GOV</th><th class="pr-2 text-right">{t('would_credit')}</th><th class="pr-2 text-right">{t('legacy')}</th><th class="pr-2 text-right">{t('balance_change')}</th><th class="pr-2 text-right">{t('comm')}</th>{#if tab === 'riders'}<th class="text-right">{t('cash_held')}</th>{/if}</tr></thead>
							<tbody>
								{#each list as t (t.id)}
									<tr class="border-b border-slate-100 dark:border-slate-800"><td class="py-1.5 pr-2 font-semibold">{t.label || t.id.slice(0, 8)}</td><td class="pr-2 text-right">{t.count}</td><td class="pr-2 text-right">{bdt(t.gov)}</td><td class="pr-2 text-right">{bdt(t.would_credit)}</td><td class="pr-2 text-right">{bdt(t.legacy_credit)}</td><td class="pr-2 text-right font-bold {t.delta < 0 ? 'text-rose-600' : 'text-emerald-600'}">{bdt(t.delta)}</td><td class="pr-2 text-right">{bdt(t.commission)}</td>{#if tab === 'riders'}<td class="text-right">{bdt(t.cash_held)}</td>{/if}</tr>
								{/each}
							</tbody>
						</table>
					</div>
				{/if}
			</CardContent>
		</Card>
	{/if}
</div>
