<script lang="ts">
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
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
			else error = res.error || res.message || (isBn ? 'হিসাব করা যায়নি' : 'Could not compute');
		} catch (e) { error = e instanceof Error ? e.message : String(e); }
		finally { loading = false; }
	}

	async function csv(view: 'merchants' | 'riders' | 'rows') {
		try { await downloadAuthed(`/admin/finance/backfill/dry-run?format=csv&view=${view}`, `kazi-backfill-${view}.csv`); }
		catch { toast.error(isBn ? 'ডাউনলোড ব্যর্থ' : 'Download failed'); }
	}

	const list = $derived(plan ? (tab === 'merchants' ? plan.per_merchant : plan.per_rider) : []);
	const total = $derived(plan ? plan.orders + plan.rides + plan.parcels : 0);
</script>

<svelte:head><title>{isBn ? 'ব্যাকফিল প্রিভিউ' : 'Backfill preview'} — KAZI Admin</title></svelte:head>

<div class="p-4 sm:p-6 space-y-5 max-w-6xl mx-auto">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 class="text-xl font-black text-slate-900 dark:text-white">{isBn ? 'পুরনো ডেটার ব্যাকফিল প্রিভিউ' : 'Historical backfill preview'}</h1>
			<p class="text-xs text-slate-500">{isBn ? 'খাতা চালুর আগের ডেলিভার-হওয়া অর্ডার, রাইড ও পার্সেলের জন্য কী লেখা হতো তার হিসাব।' : 'What would be booked for orders, rides and parcels delivered before the ledger went live.'}</p>
		</div>
		<Button size="sm" onclick={run} disabled={loading}>{#if loading}<Loader2 class="w-3.5 h-3.5 mr-1 animate-spin" />{:else}<PlayCircle class="w-3.5 h-3.5 mr-1" />{/if}{isBn ? 'ড্রাই-রান চালান' : 'Run dry-run'}</Button>
	</div>

	<Card><CardContent class="p-3 flex items-center gap-2 text-xs text-emerald-700 dark:text-emerald-300"><ShieldCheck class="w-4 h-4 shrink-0" />{isBn ? 'শুধু প্রিভিউ — এই পেজ থেকে কিছু লেখা বা ব্যালেন্স বদলানো হয় না। প্রয়োগ আলাদাভাবে, অনুমতি নিয়ে করা হয়।' : 'Preview only — nothing is written and no balance changes from this page. Applying is a separate, deliberate step.'}</CardContent></Card>

	{#if error}
		<Card><CardContent class="p-6 text-sm text-rose-600">{error}</CardContent></Card>
	{:else if !plan}
		<Card><CardContent class="p-10 text-center text-sm text-slate-500">{isBn ? '"ড্রাই-রান চালান" চাপুন।' : 'Press "Run dry-run".'}</CardContent></Card>
	{:else}
		<div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
			{#each [
				[isBn ? 'অনিষ্পন্ন আইটেম' : 'Unsettled items', `${total} (${plan.orders}/${plan.rides}/${plan.parcels})`],
				['GOV', bdt(plan.total_gov)],
				[isBn ? 'কমিশন' : 'Commission', bdt(plan.total_commission)],
				[isBn ? 'ভর্তুকি / ট্যাক্স' : 'Subsidy / Tax', `${bdt(plan.total_subsidy)} / ${bdt(plan.total_tax)}`]
			] as [l, v]}
				<Card><CardContent class="p-4"><div class="text-[11px] font-semibold text-slate-500">{l}</div><div class="text-lg font-black mt-1">{v}</div></CardContent></Card>
			{/each}
		</div>
		{#if plan.truncated}<p class="text-xs text-amber-600">{isBn ? 'ফলাফল সীমিত — আংশিক তালিকা।' : 'Result is capped — partial list.'}</p>{/if}

		<Card>
			<CardContent class="p-4">
				<div class="flex flex-wrap items-center justify-between gap-2 mb-3">
					<div class="inline-flex rounded-md border border-slate-200 dark:border-slate-700 overflow-hidden text-xs">
						<button class="px-3 py-1.5 font-bold {tab === 'merchants' ? 'bg-emerald-600 text-white' : ''}" onclick={() => (tab = 'merchants')}>{isBn ? 'মার্চেন্ট' : 'Merchants'}</button>
						<button class="px-3 py-1.5 font-bold {tab === 'riders' ? 'bg-emerald-600 text-white' : ''}" onclick={() => (tab = 'riders')}>{isBn ? 'রাইডার' : 'Riders'}</button>
					</div>
					<div class="flex gap-2">
						<Button variant="outline" size="sm" onclick={() => csv(tab)}><Download class="w-3.5 h-3.5 mr-1" />{isBn ? 'এই তালিকা CSV' : 'This list CSV'}</Button>
						<Button variant="outline" size="sm" onclick={() => csv('rows')}><Download class="w-3.5 h-3.5 mr-1" />{isBn ? 'সব সারি CSV' : 'All rows CSV'}</Button>
					</div>
				</div>
				{#if list.length === 0}
					<p class="text-sm text-slate-500">{isBn ? 'কিছু নেই।' : 'Nothing to show.'}</p>
				{:else}
					<div class="overflow-x-auto">
						<table class="w-full text-xs">
							<thead><tr class="text-left text-slate-500 border-b border-slate-200 dark:border-slate-700"><th class="py-2 pr-2">{isBn ? 'নাম' : 'Name'}</th><th class="pr-2 text-right">#</th><th class="pr-2 text-right">GOV</th><th class="pr-2 text-right">{isBn ? 'লেখা হবে' : 'Would credit'}</th><th class="pr-2 text-right">{isBn ? 'আগের' : 'Legacy'}</th><th class="pr-2 text-right">{isBn ? 'ব্যালেন্স পরিবর্তন' : 'Balance change'}</th><th class="pr-2 text-right">{isBn ? 'কমিশন' : 'Comm.'}</th>{#if tab === 'riders'}<th class="text-right">{isBn ? 'হাতে ক্যাশ' : 'Cash held'}</th>{/if}</tr></thead>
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
