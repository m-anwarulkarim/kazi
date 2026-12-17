<script lang="ts">
	import { onMount } from 'svelte';
	import { api, formatApiError } from '$lib/api';
	import { formatPrice } from '$lib/i18n/index.svelte.js';
	import { merchantStore } from '../../../_lib/merchant.svelte';
	import SeekMultimodalBar from '$lib/components/sourcing/SeekMultimodalBar.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Radar,
		Plus,
		Trash2,
		Bell,
		StopCircle,
		RefreshCw,
		Package,
		Layers,
		CheckCircle2,
		Clock,
		ChevronDown,
		ChevronUp,
		Loader2,
		Send
	} from 'lucide-svelte';

	interface SeekDraft {
		id: string;
		query: string;
		is_bulk: boolean;
		bulk_qty: number;
	}

	interface SeekTaskRow {
		id: string;
		query: string;
		is_bulk: boolean;
		bulk_qty: number;
		status: 'seeking' | 'matched' | 'ended' | 'expired';
		attempt_count: number;
		max_attempts: number;
		matched_count: number;
		results: any[];
		created_at: string;
	}

	let {
		onSelectCandidate
	}: {
		onSelectCandidate?: (cand: any) => void;
	} = $props();

	let drafts = $state<SeekDraft[]>([{ id: crypto.randomUUID(), query: '', is_bulk: false, bulk_qty: 0 }]);
	let submitting = $state(false);
	let reassuranceBanner = $state('');
	let tasks = $state<SeekTaskRow[]>([]);
	let loadingTasks = $state(true);
	let expandedTaskId = $state<string | null>(null);
	let actingTaskId = $state<string | null>(null);

	function addDraftRow() {
		if (drafts.length >= 20) {
			toast.info('Maximum 20 items per Seek batch.');
			return;
		}
		drafts = [...drafts, { id: crypto.randomUUID(), query: '', is_bulk: false, bulk_qty: 0 }];
	}

	function removeDraftRow(id: string) {
		if (drafts.length <= 1) {
			drafts = [{ id: crypto.randomUUID(), query: '', is_bulk: false, bulk_qty: 0 }];
			return;
		}
		drafts = drafts.filter((d) => d.id !== id);
	}

	async function loadTasks() {
		loadingTasks = true;
		try {
			const res = await api.get<{ tasks: SeekTaskRow[] }>('/merchant/sourcing/seek');
			if (res.success && Array.isArray(res.data?.tasks)) {
				tasks = res.data.tasks;
			}
		} catch {
			// ignore
		} finally {
			loadingTasks = false;
		}
	}

	async function submitSeekBatch() {
		const valid = drafts
			.map((d) => ({ query: d.query.trim(), is_bulk: d.is_bulk, bulk_qty: d.is_bulk ? Math.max(10, Number(d.bulk_qty) || 20) : 0 }))
			.filter((d) => d.query.length > 0);
		if (valid.length === 0) {
			toast.error('Add at least one product name to seek.');
			return;
		}
		submitting = true;
		try {
			const res = await api.post<{ tasks: SeekTaskRow[]; retry_interval_minutes?: number }>('/merchant/sourcing/seek', {
				items: valid
			});
			if (res.success) {
				reassuranceBanner =
					"We're seeking your product(s) in the background — feel free to step away! We'll ring your notification bell as soon as matches arrive.";
				toast.success(reassuranceBanner);
				drafts = [{ id: crypto.randomUUID(), query: '', is_bulk: false, bulk_qty: 0 }];
				await loadTasks();
			} else {
				toast.error(res.error || res.message || 'Could not start Seek task');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Could not start Seek task'));
		} finally {
			submitting = false;
		}
	}

	async function endTask(id: string) {
		actingTaskId = id;
		try {
			const res = await api.post(`/merchant/sourcing/seek/${id}/end`, {});
			if (res.success) {
				toast.info('Seek task stopped.');
				await loadTasks();
			}
		} finally {
			actingTaskId = null;
		}
	}

	async function retryTask(id: string) {
		actingTaskId = id;
		try {
			const res = await api.post(`/merchant/sourcing/seek/${id}/retry`, {});
			if (res.success) {
				toast.success('Re-seeking in background...');
				await loadTasks();
			}
		} finally {
			actingTaskId = null;
		}
	}

	async function requestBulkQuote(task: SeekTaskRow) {
		actingTaskId = task.id;
		try {
			const res = await api.post(`/merchant/sourcing/seek/${task.id}/bulk-quote`, {});
			if (res.success) {
				toast.success('Priority Bulk Wholesale Quote sent to KAZI Admin & Call Center!');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Could not send bulk quote'));
		} finally {
			actingTaskId = null;
		}
	}

	let lastStoreVersion = -1;
	$effect(() => {
		const ver = merchantStore.storeVersion;
		if (lastStoreVersion !== -1 && ver !== lastStoreVersion) {
			lastStoreVersion = ver;
			void loadTasks();
		}
	});

	onMount(() => {
		lastStoreVersion = merchantStore.storeVersion;
		void loadTasks();
	});
</script>

<div class="rounded-2xl border border-indigo-200/80 dark:border-indigo-500/30 bg-white dark:bg-slate-900 p-4 sm:p-5 shadow-xs space-y-4">
	<div class="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 dark:border-slate-800 pb-3">
		<div class="flex items-center gap-2.5">
			<div class="grid h-9 w-9 place-items-center rounded-xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 text-white shadow-sm">
				<Radar class="h-4.5 w-4.5" />
			</div>
			<div>
				<h2 class="text-sm sm:text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
					<span>Seek Product (SEEK) — Multi-Item Watchlist</span>
					<Badge class="bg-indigo-100 text-[#5B4DFF] dark:bg-indigo-500/20 dark:text-violet-300 text-[10px] font-black">Background Auto-Seek</Badge>
				</h2>
				<p class="text-[11px] text-slate-500 dark:text-slate-400">
					Queue 1–20 products (Retail or Bulk Wholesale). Step away — KAZI retries automatically &amp; rings your notification bell when found.
				</p>
			</div>
		</div>
		<Button size="sm" variant="outline" class="h-8 rounded-xl text-xs font-bold gap-1 cursor-pointer" onclick={loadTasks}>
			<RefreshCw class="h-3.5 w-3.5 {loadingTasks ? 'animate-spin' : ''}" /> Refresh
		</Button>
	</div>

	{#if reassuranceBanner}
		<div class="flex items-center gap-2.5 rounded-xl border border-emerald-200 dark:border-emerald-500/30 bg-emerald-50 dark:bg-emerald-500/10 px-3.5 py-2.5 text-xs font-bold text-emerald-800 dark:text-emerald-200">
			<Bell class="h-4 w-4 shrink-0 text-emerald-600 animate-bounce" />
			<span>{reassuranceBanner}</span>
		</div>
	{/if}

	<!-- Multi-Item Seek Builder -->
	<div class="space-y-2">
		{#each drafts as row, idx (row.id)}
			<div class="flex flex-wrap items-center gap-2 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 p-2.5">
				<span class="w-5 text-center text-[11px] font-black text-slate-400">{idx + 1}.</span>
				<input
					type="text"
					bind:value={row.query}
					placeholder="e.g. Curtain Rod, Luggage Bag, Summer Fan..."
					onkeydown={(e) => e.key === 'Enter' && void submitSeekBatch()}
					class="flex-1 min-w-[180px] h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs text-slate-900 dark:text-white"
				/>
				<SeekMultimodalBar onDetectedQuery={(q) => (row.query = q)} />
				<label class="inline-flex items-center gap-1.5 px-2.5 h-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-[11px] font-bold cursor-pointer">
					<Switch checked={row.is_bulk} onCheckedChange={(v) => (row.is_bulk = v)} />
					<span class={row.is_bulk ? 'text-amber-600 dark:text-amber-400' : 'text-slate-600 dark:text-slate-300'}>Bulk (Wholesale)</span>
				</label>
				{#if row.is_bulk}
					<input
						type="number"
						min="10"
						bind:value={row.bulk_qty}
						placeholder="Qty (e.g. 50)"
						class="w-24 h-9 px-2.5 rounded-xl border border-amber-300 dark:border-amber-500/40 bg-white dark:bg-slate-900 text-xs font-mono"
					/>
				{/if}
				<button
					type="button"
					onclick={() => removeDraftRow(row.id)}
					class="grid h-8 w-8 place-items-center rounded-lg text-slate-400 hover:bg-rose-50 hover:text-rose-600 cursor-pointer"
					aria-label="Remove item"
				>
					<Trash2 class="h-3.5 w-3.5" />
				</button>
			</div>
		{/each}

		<div class="flex flex-wrap items-center justify-between gap-2 pt-1">
			<Button size="sm" variant="outline" class="h-8 rounded-xl text-xs font-bold gap-1 cursor-pointer" onclick={addDraftRow}>
				<Plus class="h-3.5 w-3.5" /> Add Another Product
			</Button>
			<Button size="sm" disabled={submitting} onclick={submitSeekBatch} class="h-9 px-4 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-extrabold gap-1.5 cursor-pointer">
				{#if submitting}<Loader2 class="h-3.5 w-3.5 animate-spin" />{:else}<Radar class="h-3.5 w-3.5" />{/if}
				Seek Products ({drafts.filter((d) => d.query.trim()).length || 1})
			</Button>
		</div>
	</div>

	<!-- Active & Matched Watchlist -->
	{#if tasks.length > 0}
		<div class="space-y-2 pt-3 border-t border-slate-100 dark:border-slate-800">
			<p class="text-[11px] font-black uppercase tracking-wider text-slate-400">Your Seek Watchlist ({tasks.length})</p>
			{#each tasks as task (task.id)}
				<div class="rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-950/40 p-3 space-y-2">
					<div class="flex flex-wrap items-center justify-between gap-2">
						<div class="flex flex-wrap items-center gap-1.5 min-w-0">
							<span class="text-xs font-extrabold text-slate-900 dark:text-white">{task.query}</span>
							{#if task.is_bulk}
								<Badge class="bg-amber-100 text-amber-800 text-[10px] font-bold"><Layers class="mr-1 h-2.5 w-2.5" />Bulk{task.bulk_qty > 0 ? ` (${task.bulk_qty})` : ''}</Badge>
							{/if}
							{#if task.status === 'seeking'}
								<Badge class="bg-indigo-100 text-indigo-800 text-[10px]"><Clock class="mr-1 h-2.5 w-2.5 animate-spin" />Seeking · Try #{task.attempt_count}/{task.max_attempts}</Badge>
							{:else if task.status === 'matched'}
								<Badge class="bg-emerald-100 text-emerald-800 text-[10px]"><CheckCircle2 class="mr-1 h-2.5 w-2.5" />{task.matched_count} Match(es) Ready</Badge>
							{:else}
								<Badge variant="outline" class="text-[10px] capitalize">{task.status}</Badge>
							{/if}
						</div>

						<div class="flex flex-wrap items-center gap-1.5">
							{#if task.status === 'matched' && task.results?.length > 0}
								<Button size="sm" variant="outline" class="h-7 rounded-lg text-[11px] font-bold gap-1 cursor-pointer" onclick={() => (expandedTaskId = expandedTaskId === task.id ? null : task.id)}>
									<Package class="h-3 w-3" /> View Matches
									{#if expandedTaskId === task.id}<ChevronUp class="h-3 w-3" />{:else}<ChevronDown class="h-3 w-3" />{/if}
								</Button>
							{/if}
							{#if task.is_bulk}
								<Button size="sm" variant="outline" disabled={actingTaskId === task.id} class="h-7 rounded-lg border-amber-300 text-amber-700 dark:text-amber-300 text-[11px] font-bold gap-1 cursor-pointer" onclick={() => requestBulkQuote(task)}>
									<Send class="h-3 w-3" /> Bulk Quote
								</Button>
							{/if}
							{#if task.status === 'seeking'}
								<Button size="sm" variant="outline" disabled={actingTaskId === task.id} class="h-7 rounded-lg border-rose-200 text-rose-600 text-[11px] font-bold gap-1 cursor-pointer" onclick={() => endTask(task.id)}>
									<StopCircle class="h-3 w-3" /> End Task
								</Button>
							{:else}
								<Button size="sm" variant="outline" disabled={actingTaskId === task.id} class="h-7 rounded-lg text-[11px] font-bold gap-1 cursor-pointer" onclick={() => retryTask(task.id)}>
									<RefreshCw class="h-3 w-3" /> Re-Seek
								</Button>
							{/if}
						</div>
					</div>

					{#if expandedTaskId === task.id && task.results?.length > 0}
						<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2 pt-2 border-t border-slate-200/70 dark:border-slate-800">
							{#each task.results as cand (cand.candidate_key || cand.title)}
								<button
									type="button"
									onclick={() => onSelectCandidate?.(cand)}
									class="flex items-center gap-2.5 rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-2 text-left hover:border-[#5B4DFF] transition cursor-pointer"
								>
									{#if cand.image_url}
										<img src={cand.image_url} alt={cand.title} class="h-11 w-11 rounded-lg object-cover shrink-0" />
									{/if}
									<div class="min-w-0 flex-1">
										<p class="line-clamp-1 text-xs font-bold text-slate-900 dark:text-white">{cand.title}</p>
										<p class="text-[11px] font-extrabold text-emerald-600">{formatPrice((cand.suggested_price_minor || 0) / 100, cand.currency || 'GBP')}</p>
									</div>
								</button>
							{/each}
						</div>
					{/if}
				</div>
			{/each}
		</div>
	{/if}
</div>
