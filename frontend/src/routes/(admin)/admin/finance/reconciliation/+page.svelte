<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { PlayCircle, RefreshCw, Loader2, CheckCircle2, AlertTriangle } from 'lucide-svelte';
	import { bdt } from '$lib/utils/finance-ui';

	interface Check { name: string; title: string; status: string; count: number; note?: string }
	interface Issue { check: string; severity: string; ref: string; detail: string; amount?: number }
	interface Report { window_days: number; checks: Check[]; issues: Issue[]; issue_count: number; truncated: boolean; generated_at: string }
	interface Run { id: string; started_at: string; finished_at?: string; window_days: number; status: string; issue_count: number; trigger: string; report: Report }

	const isBn = $derived(i18n.isBangla);
	let runs = $state<Run[]>([]);
	let selected = $state<Run | null>(null);
	let loading = $state(true);
	let running = $state(false);
	let error = $state<string | null>(null);

	function fmt(d?: string) { return d ? new Date(d).toLocaleString(isBn ? 'bn-BD' : 'en-GB') : '—'; }

	async function load() {
		loading = true; error = null;
		try {
			const res = await api.get<Run[]>('/admin/finance/reconciliation?limit=30');
			if (res.success && Array.isArray(res.data)) {
				runs = res.data;
				if (!selected && runs.length) selected = runs[0];
			} else error = res.error || res.message || (isBn ? 'লোড করা যায়নি' : 'Could not load');
		} catch (e) { error = e instanceof Error ? e.message : String(e); }
		finally { loading = false; }
	}

	async function runNow() {
		running = true;
		try {
			const res = await api.post<Run>('/admin/finance/reconciliation/run?window_days=7');
			if (res.success && res.data) {
				toast.success(res.data.issue_count === 0 ? (isBn ? 'সব হিসাব মিলেছে' : 'Everything reconciles') : (isBn ? `${res.data.issue_count}টি সমস্যা পাওয়া গেছে` : `${res.data.issue_count} issue(s) found`));
				selected = res.data;
				await load();
			} else toast.error(res.error || res.message || 'Failed');
		} catch (e) { toast.error(e instanceof Error ? e.message : 'Failed'); }
		finally { running = false; }
	}

	async function open(r: Run) {
		selected = r;
		try {
			const res = await api.get<Run>(`/admin/finance/reconciliation/${r.id}`);
			if (res.success && res.data) selected = res.data;
		} catch { /* keep list copy */ }
	}

	onMount(load);
</script>

<svelte:head><title>{isBn ? 'হিসাব মিলানো' : 'Reconciliation'} — KAZI Admin</title></svelte:head>

<div class="p-4 sm:p-6 space-y-5 max-w-6xl mx-auto">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 class="text-xl font-black text-slate-900 dark:text-white">{isBn ? 'হিসাব মিলানো (Reconciliation)' : 'Reconciliation'}</h1>
			<p class="text-xs text-slate-500">{isBn ? 'প্রতিদিন স্বয়ংক্রিয়ভাবে চলে। খাতা, পুরনো টেবিল ও পে-আউট মিলিয়ে দেখে।' : 'Runs automatically every day. Compares the ledger, legacy tables and payouts.'}</p>
		</div>
		<div class="flex gap-2">
			<Button variant="outline" size="sm" onclick={load} disabled={loading}><RefreshCw class="w-3.5 h-3.5 mr-1 {loading ? 'animate-spin' : ''}" />{isBn ? 'রিফ্রেশ' : 'Refresh'}</Button>
			<Button size="sm" onclick={runNow} disabled={running}>{#if running}<Loader2 class="w-3.5 h-3.5 mr-1 animate-spin" />{:else}<PlayCircle class="w-3.5 h-3.5 mr-1" />{/if}{isBn ? 'এখনই চালান' : 'Run now'}</Button>
		</div>
	</div>

	{#if loading && runs.length === 0}
		<div class="flex items-center justify-center py-16 text-slate-500"><Loader2 class="w-5 h-5 animate-spin mr-2" />{isBn ? 'লোড হচ্ছে…' : 'Loading…'}</div>
	{:else if error}
		<Card><CardContent class="p-6 text-sm text-rose-600">{error}</CardContent></Card>
	{:else if runs.length === 0}
		<Card><CardContent class="p-6 text-sm text-slate-500">{isBn ? 'এখনও কোনো রান হয়নি। "এখনই চালান" চাপুন।' : 'No runs yet. Press "Run now".'}</CardContent></Card>
	{:else}
		<div class="grid lg:grid-cols-3 gap-4">
			<Card class="lg:col-span-1">
				<CardContent class="p-0 divide-y divide-slate-100 dark:divide-slate-800 max-h-[32rem] overflow-y-auto">
					{#each runs as r (r.id)}
						<button class="w-full text-left p-3 hover:bg-slate-50 dark:hover:bg-slate-800/50 {selected?.id === r.id ? 'bg-emerald-50 dark:bg-emerald-500/10' : ''}" onclick={() => open(r)}>
							<div class="flex items-center justify-between gap-2">
								<span class="text-xs font-bold">{fmt(r.started_at)}</span>
								{#if r.issue_count === 0}
									<Badge variant="outline" class="text-[10px] border-emerald-200 text-emerald-700">{isBn ? 'ঠিক' : 'OK'}</Badge>
								{:else}
									<Badge variant="outline" class="text-[10px] border-rose-200 text-rose-700">{r.issue_count} {isBn ? 'সমস্যা' : 'issues'}</Badge>
								{/if}
							</div>
							<div class="text-[10px] text-slate-500 mt-0.5">{r.trigger} · {r.window_days} {isBn ? 'দিন' : 'days'} · {r.status}</div>
						</button>
					{/each}
				</CardContent>
			</Card>

			<div class="lg:col-span-2 space-y-4">
				{#if selected}
					<Card>
						<CardContent class="p-4">
							<h2 class="text-sm font-bold mb-3">{isBn ? 'চেকসমূহ' : 'Checks'} — {fmt(selected.started_at)}</h2>
							<div class="space-y-2">
								{#each selected.report?.checks ?? [] as c (c.name)}
									<div class="flex items-start gap-2 text-sm">
										{#if c.status === 'ok'}<CheckCircle2 class="w-4 h-4 text-emerald-600 mt-0.5 shrink-0" />{:else if c.status === 'skipped'}<span class="w-4 h-4 mt-0.5 shrink-0 text-slate-400">–</span>{:else}<AlertTriangle class="w-4 h-4 text-rose-600 mt-0.5 shrink-0" />{/if}
										<div class="min-w-0"><div class="font-semibold">{c.title} {#if c.count > 0}<span class="text-rose-600">({c.count})</span>{/if}</div>{#if c.note}<div class="text-[11px] text-slate-500">{c.note}</div>{/if}</div>
									</div>
								{/each}
							</div>
						</CardContent>
					</Card>

					<Card>
						<CardContent class="p-4">
							<h2 class="text-sm font-bold mb-3">{isBn ? 'ব্যর্থ চেকের বিবরণ' : 'Failed check details'}</h2>
							{#if (selected.report?.issues ?? []).length === 0}
								<p class="text-sm text-emerald-600">{isBn ? 'কোনো অসঙ্গতি নেই।' : 'No discrepancies.'}</p>
							{:else}
								<div class="overflow-x-auto max-h-96 overflow-y-auto">
									<table class="w-full text-xs">
										<thead><tr class="text-left text-slate-500 border-b border-slate-200 dark:border-slate-700"><th class="py-2 pr-2">{isBn ? 'চেক' : 'Check'}</th><th class="pr-2">{isBn ? 'রেফারেন্স' : 'Ref'}</th><th class="pr-2">{isBn ? 'বিবরণ' : 'Detail'}</th><th class="text-right">{isBn ? 'পার্থক্য' : 'Diff'}</th></tr></thead>
										<tbody>
											{#each selected.report.issues as i, idx (idx)}
												<tr class="border-b border-slate-100 dark:border-slate-800 align-top"><td class="py-1.5 pr-2 font-semibold">{i.check}</td><td class="pr-2 font-mono">{i.ref}</td><td class="pr-2">{i.detail}</td><td class="text-right">{i.amount ? bdt(i.amount) : ''}</td></tr>
											{/each}
										</tbody>
									</table>
								</div>
								{#if selected.report.truncated}<p class="text-[11px] text-slate-500 mt-2">{isBn ? 'তালিকা ছোট করা হয়েছে।' : 'List truncated.'}</p>{/if}
							{/if}
						</CardContent>
					</Card>
				{/if}
			</div>
		</div>
	{/if}
</div>
