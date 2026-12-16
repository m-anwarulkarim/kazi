<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		FileWarning,
		AlertTriangle,
		MessageSquareWarning,
		Award,
		RefreshCw,
		UserCheck,
		CheckCircle2,
		ExternalLink,
		Trophy
	} from 'lucide-svelte';

	let view = $state<'watchlist' | 'credits'>('watchlist');
	let loading = $state(false);
	let pendingDocs = $state<any[]>([]);
	let defaulters = $state<any[]>([]);
	let complaints = $state<any[]>([]);
	let leaderboard = $state<any[]>([]);
	let recentLedger = $state<any[]>([]);
	let weights = $state({ pending_docs_resolved: 10, defaulter_recovered: 15, complaint_resolved: 10 });
	let actingId = $state<string | null>(null);

	async function loadAll() {
		loading = true;
		try {
			const cc = country.isGlobalView ? 'ALL' : (country.code || 'ALL');
			const [wRes, cRes] = await Promise.all([
				api.get<any>(`/admin/watchlist?country_code=${encodeURIComponent(cc)}`),
				api.get<any>('/admin/staff-credits')
			]);
			if (wRes.success && wRes.data) {
				pendingDocs = Array.isArray(wRes.data.pending_docs) ? wRes.data.pending_docs : [];
				defaulters = Array.isArray(wRes.data.defaulters) ? wRes.data.defaulters : [];
				complaints = Array.isArray(wRes.data.complaints) ? wRes.data.complaints : [];
			}
			if (cRes.success && cRes.data) {
				leaderboard = Array.isArray(cRes.data.leaderboard) ? cRes.data.leaderboard : [];
				recentLedger = Array.isArray(cRes.data.recent_ledger) ? cRes.data.recent_ledger : [];
				if (cRes.data.weights) weights = cRes.data.weights;
			}
		} catch {
			// non-blocking
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void loadAll();
	});

	async function claimStore(id: string) {
		actingId = id;
		try {
			const res = await api.post(`/admin/watchlist/pending-docs/${id}/claim`, {});
			if (res.success) {
				toast.success('Follow-up claimed');
				await loadAll();
			}
		} finally {
			actingId = null;
		}
	}

	async function resolveStore(id: string) {
		actingId = id;
		try {
			const res = await api.post<{ credit_awarded?: boolean; points?: number }>(
				`/admin/watchlist/pending-docs/${id}/resolve`,
				{}
			);
			if (res.success) {
				toast.success(`Marked complete (+${res.data?.points ?? 10} Promotion Credit)`);
				await loadAll();
			}
		} finally {
			actingId = null;
		}
	}
</script>

<section class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 sm:p-5 space-y-4 shadow-2xs">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex items-center gap-2.5">
			<div class="flex h-9 w-9 items-center justify-center rounded-xl bg-amber-50 dark:bg-amber-950/50 text-amber-600 dark:text-amber-400">
				{#if view === 'watchlist'}
					<FileWarning class="w-4 h-4" />
				{:else}
					<Trophy class="w-4 h-4" />
				{/if}
			</div>
			<div>
				<h2 class="text-sm sm:text-base font-black text-slate-900 dark:text-white">
					Operations Watchlist &amp; Staff Promotion Credits
				</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400">
					Track provisionally published stores awaiting KYC, defaulters, open complaints, and staff resolution credits.
				</p>
			</div>
		</div>

		<div class="flex items-center gap-2">
			<div class="inline-flex rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 p-0.5">
				<button
					type="button"
					onclick={() => (view = 'watchlist')}
					class="rounded-lg px-3 py-1 text-xs font-bold cursor-pointer {view === 'watchlist'
						? 'bg-[#5B4DFF] text-white'
						: 'text-slate-600 dark:text-slate-300'}"
				>
					3-Box Watchlist ({pendingDocs.length + defaulters.length + complaints.length})
				</button>
				<button
					type="button"
					onclick={() => (view = 'credits')}
					class="rounded-lg px-3 py-1 text-xs font-bold cursor-pointer inline-flex items-center gap-1 {view === 'credits'
						? 'bg-[#5B4DFF] text-white'
						: 'text-slate-600 dark:text-slate-300'}"
				>
					<Award class="w-3.5 h-3.5" />
					Staff Credits ({leaderboard.length})
				</button>
			</div>
			<Button type="button" size="sm" variant="outline" onclick={loadAll} disabled={loading} class="h-8 rounded-xl px-2.5 cursor-pointer">
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			</Button>
		</div>
	</div>

	{#if view === 'watchlist'}
		<div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
			<!-- Box 1: Pending Docs Stores -->
			<div class="rounded-xl border border-amber-200/80 dark:border-amber-800/50 bg-amber-50/30 dark:bg-amber-950/15 p-3.5 space-y-2.5">
				<div class="flex items-center justify-between">
					<h3 class="text-xs font-black text-amber-900 dark:text-amber-300 flex items-center gap-1.5">
						<FileWarning class="w-4 h-4" /> Pending Docs Stores
					</h3>
					<Badge class="bg-amber-100 text-amber-900 border border-amber-300 text-[10px]">{pendingDocs.length}</Badge>
				</div>
				{#if pendingDocs.length === 0}
					<p class="text-xs text-slate-500 py-4 text-center">No stores awaiting KYC follow-up.</p>
				{:else}
					<div class="space-y-2 max-h-64 overflow-y-auto pr-1">
						{#each pendingDocs.slice(0, 8) as s (s.id)}
							<div class="rounded-lg border border-amber-200/70 dark:border-amber-900/60 bg-white dark:bg-slate-900 p-2.5 space-y-1.5">
								<div class="flex items-center justify-between gap-2">
									<span class="text-xs font-bold text-slate-900 dark:text-white truncate">{s.business_name}</span>
									<span class="text-[10px] font-bold text-slate-500">{s.country_code || 'GLOBAL'}</span>
								</div>
								<div class="flex flex-wrap items-center gap-1.5">
									{#if s.followup_claimed_by_name}
										<Badge variant="outline" class="text-[10px]">Claimed: {s.followup_claimed_by_name}</Badge>
									{:else}
										<Button type="button" size="sm" variant="outline" disabled={actingId === s.id} onclick={() => claimStore(s.id)} class="h-6 px-2 text-[10px] gap-1 cursor-pointer">
											<UserCheck class="w-3 h-3" /> Claim
										</Button>
									{/if}
									<a href={`/admin/stores/${s.id}/edit`} class="inline-flex h-6 items-center gap-1 rounded-md border border-slate-200 dark:border-slate-700 px-2 text-[10px] font-bold">
										<ExternalLink class="w-2.5 h-2.5" /> KYC
									</a>
									<Button type="button" size="sm" disabled={actingId === s.id} onclick={() => resolveStore(s.id)} class="h-6 px-2 text-[10px] bg-emerald-600 hover:bg-emerald-700 text-white ml-auto gap-1 cursor-pointer">
										<CheckCircle2 class="w-3 h-3" /> +{weights.pending_docs_resolved}pts
									</Button>
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</div>

			<!-- Box 2: Defaulters -->
			<div class="rounded-xl border border-rose-200/80 dark:border-rose-800/50 bg-rose-50/30 dark:bg-rose-950/15 p-3.5 space-y-2.5">
				<div class="flex items-center justify-between">
					<h3 class="text-xs font-black text-rose-900 dark:text-rose-300 flex items-center gap-1.5">
						<AlertTriangle class="w-4 h-4" /> Defaulters &amp; Arrears
					</h3>
					<Badge class="bg-rose-100 text-rose-900 border border-rose-300 text-[10px]">{defaulters.length}</Badge>
				</div>
				{#if defaulters.length === 0}
					<p class="text-xs text-slate-500 py-4 text-center">Zero overdue balances or defaulters.</p>
				{:else}
					<div class="space-y-2 max-h-64 overflow-y-auto pr-1">
						{#each defaulters.slice(0, 8) as d (d.id)}
							<a href={d.link_url} class="block rounded-lg border border-rose-200/70 dark:border-rose-900/60 bg-white dark:bg-slate-900 p-2.5 hover:border-rose-400 transition-colors">
								<div class="flex items-center justify-between gap-2">
									<span class="text-xs font-bold text-slate-900 dark:text-white truncate">{d.title}</span>
									<span class="text-[11px] font-black text-rose-600">{d.currency} {Number(d.amount || 0).toFixed(2)}</span>
								</div>
								<p class="text-[10px] text-slate-500 truncate mt-0.5">{d.subtitle}</p>
							</a>
						{/each}
					</div>
				{/if}
			</div>

			<!-- Box 3: Open Complaints -->
			<div class="rounded-xl border border-indigo-200/80 dark:border-indigo-800/50 bg-indigo-50/30 dark:bg-indigo-950/15 p-3.5 space-y-2.5">
				<div class="flex items-center justify-between">
					<h3 class="text-xs font-black text-indigo-900 dark:text-indigo-300 flex items-center gap-1.5">
						<MessageSquareWarning class="w-4 h-4" /> Open Complaints
					</h3>
					<Badge class="bg-indigo-100 text-indigo-900 border border-indigo-300 text-[10px]">{complaints.length}</Badge>
				</div>
				{#if complaints.length === 0}
					<p class="text-xs text-slate-500 py-4 text-center">No open tickets, reports, or anomaly alerts.</p>
				{:else}
					<div class="space-y-2 max-h-64 overflow-y-auto pr-1">
						{#each complaints.slice(0, 8) as c (c.id)}
							<a href={c.link_url} class="block rounded-lg border border-indigo-200/70 dark:border-indigo-900/60 bg-white dark:bg-slate-900 p-2.5 hover:border-indigo-400 transition-colors">
								<div class="flex items-center justify-between gap-2">
									<span class="text-xs font-bold text-slate-900 dark:text-white truncate">{c.title}</span>
									<Badge variant="outline" class="text-[10px] uppercase">{c.priority}</Badge>
								</div>
								<p class="text-[10px] text-slate-500 truncate mt-0.5">{c.subtitle}</p>
							</a>
						{/each}
					</div>
				{/if}
			</div>
		</div>
	{:else}
		<div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
			<div class="rounded-xl border border-slate-200 dark:border-slate-800 p-3.5 space-y-2">
				<div class="flex items-center justify-between">
					<h3 class="text-xs font-black text-slate-900 dark:text-white flex items-center gap-1.5">
						<Trophy class="w-4 h-4 text-amber-500" /> Staff Promotion Leaderboard
					</h3>
					<span class="text-[10px] text-slate-500">Docs +{weights.pending_docs_resolved} · Defaulter +{weights.defaulter_recovered} · Complaint +{weights.complaint_resolved}</span>
				</div>
				{#if leaderboard.length === 0}
					<p class="text-xs text-slate-500 py-6 text-center">No staff promotion credits recorded yet.</p>
				{:else}
					<div class="space-y-1.5">
						{#each leaderboard as row, idx (row.staff_user_id)}
							<div class="flex items-center justify-between rounded-lg border border-slate-100 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-950/50 px-3 py-2">
								<div class="flex items-center gap-2 min-w-0">
									<span class="inline-flex h-5 w-5 items-center justify-center rounded-full bg-[#5B4DFF]/15 text-[10px] font-black text-[#5B4DFF]">
										{idx + 1}
									</span>
									<div class="min-w-0">
										<p class="text-xs font-bold text-slate-900 dark:text-white truncate">{row.staff_name}</p>
										<p class="text-[10px] text-slate-500">
											Docs: {row.pending_docs_count} · Defaulters: {row.defaulter_count} · Complaints: {row.complaint_count}
										</p>
									</div>
								</div>
								<Badge class="bg-emerald-50 text-emerald-700 border border-emerald-200 font-black text-xs">
									{row.total_points} pts
								</Badge>
							</div>
						{/each}
					</div>
				{/if}
			</div>

			<div class="rounded-xl border border-slate-200 dark:border-slate-800 p-3.5 space-y-2">
				<h3 class="text-xs font-black text-slate-900 dark:text-white">Recent Promotion Credit Ledger</h3>
				{#if recentLedger.length === 0}
					<p class="text-xs text-slate-500 py-6 text-center">Credits appear here automatically when staff resolve Watchlist items.</p>
				{:else}
					<div class="space-y-1.5 max-h-60 overflow-y-auto pr-1">
						{#each recentLedger as item (item.id)}
							<div class="flex items-center justify-between gap-2 rounded-lg border border-slate-100 dark:border-slate-800 px-3 py-2 text-xs">
								<div class="min-w-0">
									<p class="font-bold text-slate-900 dark:text-white truncate">{item.staff_name} — {item.summary || item.category}</p>
									<p class="text-[10px] text-slate-500">{item.category.replace(/_/g, ' ')}</p>
								</div>
								<span class="font-black text-emerald-600 shrink-0">+{item.points}</span>
							</div>
						{/each}
					</div>
				{/if}
			</div>
		</div>
	{/if}
</section>
