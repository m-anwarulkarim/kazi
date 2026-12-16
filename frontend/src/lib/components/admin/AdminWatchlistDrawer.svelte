<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ClipboardList,
		X,
		Phone,
		CheckCircle2,
		UserCheck,
		FileWarning,
		AlertTriangle,
		MessageSquareWarning,
		ExternalLink,
		RefreshCw,
		Send,
		Award
	} from 'lucide-svelte';

	interface Props {
		onOpenCallerLookup?: (phone?: string, userId?: string) => void;
	}

	let { onOpenCallerLookup }: Props = $props();

	let open = $state(false);
	let loading = $state(false);
	let activeTab = $state<'pending_docs' | 'defaulters' | 'complaints'>('pending_docs');
	let pendingDocs = $state<any[]>([]);
	let defaulters = $state<any[]>([]);
	let complaints = $state<any[]>([]);
	let counts = $state({ pending_docs: 0, defaulters: 0, complaints: 0, total: 0 });
	let actingId = $state<string | null>(null);
	let logNoteDrafts = $state<Record<string, string>>({});

	async function loadWatchlist() {
		loading = true;
		try {
			const cc = country.isGlobalView ? 'ALL' : (country.code || 'ALL');
			const res = await api.get<any>(`/admin/watchlist?country_code=${encodeURIComponent(cc)}`);
			if (res.success && res.data) {
				pendingDocs = Array.isArray(res.data.pending_docs) ? res.data.pending_docs : [];
				defaulters = Array.isArray(res.data.defaulters) ? res.data.defaulters : [];
				complaints = Array.isArray(res.data.complaints) ? res.data.complaints : [];
				counts = res.data.counts || {
					pending_docs: pendingDocs.length,
					defaulters: defaulters.length,
					complaints: complaints.length,
					total: pendingDocs.length + defaulters.length + complaints.length
				};
			}
		} catch {
			// non-blocking
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void loadWatchlist();
	});

	async function claimStore(id: string) {
		actingId = id;
		try {
			const res = await api.post(`/admin/watchlist/pending-docs/${id}/claim`, {});
			if (res.success) {
				toast.success('Follow-up task claimed under your name');
				await loadWatchlist();
			}
		} catch (err: any) {
			toast.error(err?.message || 'Could not claim task');
		} finally {
			actingId = null;
		}
	}

	async function logCall(id: string) {
		actingId = id;
		try {
			const note = (logNoteDrafts[id] || '').trim();
			const res = await api.post(`/admin/watchlist/pending-docs/${id}/log-call`, { note });
			if (res.success) {
				toast.success('Follow-up call logged');
				logNoteDrafts = { ...logNoteDrafts, [id]: '' };
				await loadWatchlist();
			}
		} catch (err: any) {
			toast.error(err?.message || 'Could not log call');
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
				const pts = res.data?.points ?? 10;
				toast.success(
					res.data?.credit_awarded
						? `Docs complete! +${pts} Staff Promotion Credit awarded.`
						: 'Pending docs follow-up marked complete.'
				);
				await loadWatchlist();
			}
		} catch (err: any) {
			toast.error(err?.message || 'Could not mark complete');
		} finally {
			actingId = null;
		}
	}
</script>

<svelte:window
	onkeydown={(e) => {
		if (e.key === 'Escape' && open) open = false;
	}}
/>

<button
	type="button"
	onclick={() => {
		open = !open;
		if (open) void loadWatchlist();
	}}
	title="Operations Watchlist (Pending Docs, Defaulters, Complaints)"
	aria-label="Operations Watchlist"
	class="relative inline-flex items-center justify-center w-8 h-8 sm:w-9 sm:h-9 rounded-xl border text-xs font-bold transition-colors cursor-pointer shrink-0 {counts.total > 0
		? 'border-amber-300 bg-amber-50 text-amber-900 hover:bg-amber-100 dark:border-amber-700/60 dark:bg-amber-950/40 dark:text-amber-200'
		: 'border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800'}"
>
	<ClipboardList class="w-4 h-4 shrink-0" />
	{#if counts.total > 0}
		<span class="absolute -top-1 -right-1 inline-flex h-4 min-w-[16px] items-center justify-center rounded-full bg-rose-600 px-1 text-[10px] font-black text-white shadow-xs">
			{counts.total}
		</span>
	{/if}
</button>

{#if open}
	<div class="fixed inset-0 z-50 flex justify-end">
		<button
			type="button"
			aria-label="Close watchlist"
			onclick={() => (open = false)}
			class="fixed inset-0 bg-slate-950/40 backdrop-blur-[1px]"
		></button>

		<aside class="relative z-10 flex h-full w-full max-w-md flex-col border-l border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-950 shadow-2xl">
			<div class="flex items-center justify-between border-b border-slate-200 dark:border-slate-800 px-4 py-3">
				<div class="flex items-center gap-2">
					<ClipboardList class="w-4 h-4 text-[#5B4DFF]" />
					<h3 class="text-sm font-black text-slate-900 dark:text-white">Operations Watchlist</h3>
					<Badge variant="outline" class="text-[10px]">{counts.total}</Badge>
				</div>
				<div class="flex items-center gap-1">
					<Button type="button" size="sm" variant="ghost" onclick={loadWatchlist} disabled={loading} class="h-7 w-7 p-0 cursor-pointer">
						<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
					</Button>
					<Button type="button" size="sm" variant="ghost" onclick={() => (open = false)} class="h-7 w-7 p-0 cursor-pointer">
						<X class="w-4 h-4" />
					</Button>
				</div>
			</div>

			<div class="grid grid-cols-3 gap-1 border-b border-slate-200 dark:border-slate-800 p-2 bg-slate-50/70 dark:bg-slate-900/50">
				<button
					type="button"
					onclick={() => (activeTab = 'pending_docs')}
					class="rounded-lg px-2 py-1.5 text-[11px] font-bold transition-colors cursor-pointer flex items-center justify-center gap-1 {activeTab === 'pending_docs'
						? 'bg-[#5B4DFF] text-white'
						: 'text-slate-600 dark:text-slate-300 hover:bg-slate-200/60 dark:hover:bg-slate-800'}"
				>
					<FileWarning class="w-3.5 h-3.5" />
					<span>Docs ({counts.pending_docs})</span>
				</button>
				<button
					type="button"
					onclick={() => (activeTab = 'defaulters')}
					class="rounded-lg px-2 py-1.5 text-[11px] font-bold transition-colors cursor-pointer flex items-center justify-center gap-1 {activeTab === 'defaulters'
						? 'bg-[#5B4DFF] text-white'
						: 'text-slate-600 dark:text-slate-300 hover:bg-slate-200/60 dark:hover:bg-slate-800'}"
				>
					<AlertTriangle class="w-3.5 h-3.5" />
					<span>Defaulters ({counts.defaulters})</span>
				</button>
				<button
					type="button"
					onclick={() => (activeTab = 'complaints')}
					class="rounded-lg px-2 py-1.5 text-[11px] font-bold transition-colors cursor-pointer flex items-center justify-center gap-1 {activeTab === 'complaints'
						? 'bg-[#5B4DFF] text-white'
						: 'text-slate-600 dark:text-slate-300 hover:bg-slate-200/60 dark:hover:bg-slate-800'}"
				>
					<MessageSquareWarning class="w-3.5 h-3.5" />
					<span>Complaints ({counts.complaints})</span>
				</button>
			</div>

			<div class="flex-1 overflow-y-auto p-3 space-y-2.5">
				{#if activeTab === 'pending_docs'}
					{#if pendingDocs.length === 0}
						<div class="rounded-xl border border-dashed border-slate-200 dark:border-slate-800 p-6 text-center text-xs text-slate-500">
							All published stores have completed KYC follow-ups.
						</div>
					{:else}
						{#each pendingDocs as s (s.id)}
							<div class="rounded-xl border border-amber-200/80 dark:border-amber-800/50 bg-amber-50/40 dark:bg-amber-950/20 p-3 space-y-2">
								<div class="flex items-start justify-between gap-2">
									<div class="min-w-0">
										<p class="text-xs font-black text-slate-900 dark:text-white truncate">{s.business_name}</p>
										<p class="text-[11px] text-slate-500">{s.business_type} · {s.country_code || 'GLOBAL'} · {s.phone || 'No phone'}</p>
									</div>
									{#if s.followup_claimed_by_name}
										<Badge class="text-[10px] bg-indigo-50 text-indigo-700 border border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 shrink-0">
											{s.followup_claimed_by_name}
										</Badge>
									{:else}
										<Badge class="text-[10px] bg-amber-100 text-amber-900 border border-amber-300 shrink-0">Unclaimed</Badge>
									{/if}
								</div>

								{#if s.followup_notes}
									<pre class="whitespace-pre-wrap rounded-lg bg-white/80 dark:bg-slate-900 p-2 text-[10px] text-slate-600 dark:text-slate-300 border border-slate-200/70 dark:border-slate-800 max-h-20 overflow-y-auto font-sans">{s.followup_notes}</pre>
								{/if}

								<div class="flex items-center gap-1.5">
									<Input
										value={logNoteDrafts[s.id] || ''}
										oninput={(e) => (logNoteDrafts = { ...logNoteDrafts, [s.id]: (e.currentTarget as HTMLInputElement).value })}
										placeholder="Log call / follow-up note..."
										class="h-7 text-[11px] flex-1"
									/>
									<Button type="button" size="sm" variant="outline" disabled={actingId === s.id} onclick={() => logCall(s.id)} class="h-7 px-2 text-[11px] cursor-pointer">
										<Send class="w-3 h-3" />
									</Button>
								</div>

								<div class="flex flex-wrap items-center gap-1.5 pt-1">
									{#if !s.followup_claimed_by}
										<Button type="button" size="sm" variant="outline" disabled={actingId === s.id} onclick={() => claimStore(s.id)} class="h-7 px-2 text-[11px] font-bold gap-1 cursor-pointer">
											<UserCheck class="w-3 h-3" /> Claim
										</Button>
									{/if}
									{#if s.phone}
										<Button
											type="button"
											size="sm"
											variant="outline"
											onclick={() => {
												if (onOpenCallerLookup) onOpenCallerLookup(s.phone, s.user_id);
												else window.open(`tel:${s.phone}`, '_self');
											}}
											class="h-7 px-2 text-[11px] font-bold gap-1 text-emerald-700 border-emerald-200 cursor-pointer"
										>
											<Phone class="w-3 h-3" /> Call
										</Button>
									{/if}
									<a
										href={`/admin/stores/${s.id}/edit`}
										onclick={() => (open = false)}
										class="inline-flex h-7 items-center gap-1 rounded-md border border-slate-200 dark:border-slate-700 px-2 text-[11px] font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800"
									>
										<ExternalLink class="w-3 h-3" /> KYC
									</a>
									<Button
										type="button"
										size="sm"
										disabled={actingId === s.id}
										onclick={() => resolveStore(s.id)}
										class="h-7 px-2 text-[11px] font-bold gap-1 bg-emerald-600 hover:bg-emerald-700 text-white ml-auto cursor-pointer"
									>
										<CheckCircle2 class="w-3 h-3" /> Complete (+Credit)
									</Button>
								</div>
							</div>
						{/each}
					{/if}
				{:else if activeTab === 'defaulters'}
					{#if defaulters.length === 0}
						<div class="rounded-xl border border-dashed border-slate-200 dark:border-slate-800 p-6 text-center text-xs text-slate-500">
							No overdue invoices, settlement arrears, or negative wallets.
						</div>
					{:else}
						{#each defaulters as d (d.id)}
							<div class="rounded-xl border border-rose-200/80 dark:border-rose-800/50 bg-rose-50/40 dark:bg-rose-950/20 p-3 flex items-center justify-between gap-2">
								<div class="min-w-0">
									<p class="text-xs font-black text-slate-900 dark:text-white truncate">{d.title}</p>
									<p class="text-[11px] text-slate-500">{d.subtitle} · {d.currency} {Number(d.amount || 0).toFixed(2)}</p>
								</div>
								<div class="flex items-center gap-1 shrink-0">
									{#if d.phone && onOpenCallerLookup}
										<Button type="button" size="sm" variant="outline" onclick={() => onOpenCallerLookup?.(d.phone)} class="h-7 px-2 text-[11px] cursor-pointer">
											<Phone class="w-3 h-3" />
										</Button>
									{/if}
									<a href={d.link_url} onclick={() => (open = false)} class="inline-flex h-7 items-center gap-1 rounded-md border border-slate-200 dark:border-slate-700 px-2 text-[11px] font-bold">
										Open
									</a>
								</div>
							</div>
						{/each}
					{/if}
				{:else}
					{#if complaints.length === 0}
						<div class="rounded-xl border border-dashed border-slate-200 dark:border-slate-800 p-6 text-center text-xs text-slate-500">
							No open tickets, user reports, or unacknowledged alerts.
						</div>
					{:else}
						{#each complaints as c (c.id)}
							<div class="rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-900/50 p-3 flex items-center justify-between gap-2">
								<div class="min-w-0">
									<p class="text-xs font-black text-slate-900 dark:text-white truncate">{c.title}</p>
									<p class="text-[11px] text-slate-500 truncate">{c.subtitle}</p>
								</div>
								<div class="flex items-center gap-1 shrink-0">
									{#if c.phone && onOpenCallerLookup}
										<Button type="button" size="sm" variant="outline" onclick={() => onOpenCallerLookup?.(c.phone)} class="h-7 px-2 text-[11px] cursor-pointer">
											<Phone class="w-3 h-3" />
										</Button>
									{/if}
									<a href={c.link_url} onclick={() => (open = false)} class="inline-flex h-7 items-center gap-1 rounded-md border border-slate-200 dark:border-slate-700 px-2 text-[11px] font-bold">
										Open
									</a>
								</div>
							</div>
						{/each}
					{/if}
				{/if}
			</div>

			<div class="border-t border-slate-200 dark:border-slate-800 px-4 py-2.5 flex items-center justify-between text-[11px] text-slate-500">
				<span class="inline-flex items-center gap-1 font-semibold">
					<Award class="w-3.5 h-3.5 text-amber-500" /> Staff Promotion Credits active
				</span>
				<a href="/admin" onclick={() => (open = false)} class="font-bold text-[#5B4DFF] hover:underline">
					View Leaderboard →
				</a>
			</div>
		</aside>
	</div>
{/if}
