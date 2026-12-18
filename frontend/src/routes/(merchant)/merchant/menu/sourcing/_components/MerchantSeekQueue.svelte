<script lang="ts">
	import { onMount } from 'svelte';
	import { api, formatApiError } from '$lib/api';
	import { merchantStore } from '../../../_lib/merchant.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Radar,
		StopCircle,
		RefreshCw,
		Layers,
		CheckCircle2,
		Clock,
		Loader2,
		Send,
		LayoutGrid
	} from 'lucide-svelte';

	export interface SeekTaskRow {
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
		activeTaskId = '',
		onLoadResultsInGrid
	}: {
		activeTaskId?: string;
		onLoadResultsInGrid?: (task: SeekTaskRow) => void;
	} = $props();

	let tasks = $state<SeekTaskRow[]>([]);
	let loadingTasks = $state(true);
	let actingTaskId = $state<string | null>(null);

	export async function refresh(autoSelectId = '') {
		loadingTasks = true;
		try {
			const res = await api.get<{ tasks: SeekTaskRow[] }>('/merchant/sourcing/seek');
			if (res.success && Array.isArray(res.data?.tasks)) {
				tasks = res.data.tasks;
				if (autoSelectId) {
					const found = tasks.find((t) => t.id === autoSelectId);
					if (found && Array.isArray(found.results) && found.results.length > 0) {
						onLoadResultsInGrid?.(found);
					}
				}
			}
		} catch {
			// non-blocking
		} finally {
			loadingTasks = false;
		}
	}

	async function endTask(id: string) {
		actingTaskId = id;
		try {
			const res = await api.post(`/merchant/sourcing/seek/${id}/end`, {});
			if (res.success) {
				toast.info('Background seek task stopped.');
				await refresh();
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
				await refresh();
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
				toast.success('Priority Bulk Wholesale Quote sent to KAZI Admin!');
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
			void refresh();
		}
	});

	onMount(() => {
		lastStoreVersion = merchantStore.storeVersion;
		void refresh(activeTaskId);
	});
</script>

{#if loadingTasks || tasks.length > 0}
	<div class="rounded-2xl border border-indigo-200/80 dark:border-indigo-500/30 bg-white dark:bg-slate-900 p-3.5 shadow-2xs space-y-2.5">
		<div class="flex items-center justify-between gap-2">
			<div class="flex items-center gap-2">
				<Radar class="h-4 w-4 text-[#5845eb]" />
				<h2 class="text-xs font-black uppercase tracking-wider text-slate-900 dark:text-white">
					Background Seek Tasks ({tasks.length})
				</h2>
			</div>
			<Button
				type="button"
				size="xs"
				variant="ghost"
				onclick={() => void refresh()}
				disabled={loadingTasks}
				class="h-6 rounded-lg text-[11px] font-bold text-slate-500 cursor-pointer gap-1"
			>
				<RefreshCw class="h-3 w-3 {loadingTasks ? 'animate-spin' : ''}" />
				<span>Refresh</span>
			</Button>
		</div>

		{#if loadingTasks && tasks.length === 0}
			<div class="flex items-center gap-2 text-xs text-slate-400 py-1">
				<Loader2 class="h-3.5 w-3.5 animate-spin" /> Loading background seek tasks...
			</div>
		{:else}
			<div class="flex flex-col gap-2">
				{#each tasks.slice(0, 8) as task (task.id)}
					{@const isSelected = task.id === activeTaskId}
					{@const matchCount = task.matched_count || (Array.isArray(task.results) ? task.results.length : 0)}
					<div
						class="flex flex-wrap items-center justify-between gap-2 rounded-xl border px-3 py-2 text-xs transition-colors {isSelected
							? 'border-[#5845eb] bg-indigo-50/60 dark:bg-indigo-950/40'
							: 'border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/40'}"
					>
						<div class="flex flex-wrap items-center gap-2 min-w-0">
							<span class="font-bold text-slate-900 dark:text-white truncate max-w-[220px]">
								{task.query}
							</span>
							{#if task.is_bulk}
								<Badge variant="outline" class="text-[10px] font-bold border-violet-300 text-violet-700 dark:text-violet-300 gap-1">
									<Layers class="h-2.5 w-2.5" /> Bulk · {task.bulk_qty} qty
								</Badge>
							{/if}
							{#if task.status === 'seeking'}
								<Badge class="bg-indigo-100 text-indigo-700 dark:bg-indigo-950 dark:text-indigo-300 text-[10px] font-bold gap-1">
									<Loader2 class="h-2.5 w-2.5 animate-spin" /> Seeking...
								</Badge>
							{:else if task.status === 'matched'}
								<Badge class="bg-emerald-100 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300 text-[10px] font-bold gap-1">
									<CheckCircle2 class="h-2.5 w-2.5" /> {matchCount} Matches Ready
								</Badge>
							{:else}
								<Badge variant="outline" class="text-[10px] font-bold text-slate-500 gap-1 capitalize">
									<Clock class="h-2.5 w-2.5" /> {task.status}
								</Badge>
							{/if}
						</div>

						<div class="flex flex-wrap items-center gap-1.5 shrink-0">
							{#if matchCount > 0}
								<Button
									type="button"
									size="xs"
									onclick={() => onLoadResultsInGrid?.(task)}
									class="h-7 rounded-lg bg-[#5845eb] hover:bg-[#4937d6] text-white text-[11px] font-bold px-2.5 cursor-pointer gap-1"
								>
									<LayoutGrid class="h-3 w-3" />
									<span>View in Grid</span>
								</Button>
							{/if}
							{#if task.is_bulk}
								<Button
									type="button"
									size="xs"
									variant="outline"
									disabled={actingTaskId === task.id}
									onclick={() => void requestBulkQuote(task)}
									class="h-7 rounded-lg text-[11px] font-bold px-2.5 cursor-pointer gap-1"
								>
									<Send class="h-3 w-3" />
									<span>Bulk Quote</span>
								</Button>
							{/if}
							{#if task.status === 'seeking'}
								<Button
									type="button"
									size="xs"
									variant="outline"
									disabled={actingTaskId === task.id}
									onclick={() => void endTask(task.id)}
									class="h-7 rounded-lg border-rose-200 text-rose-600 hover:bg-rose-50 dark:border-rose-800 text-[11px] font-bold px-2.5 cursor-pointer gap-1"
								>
									<StopCircle class="h-3 w-3" />
									<span>Stop</span>
								</Button>
							{:else}
								<Button
									type="button"
									size="xs"
									variant="outline"
									disabled={actingTaskId === task.id}
									onclick={() => void retryTask(task.id)}
									class="h-7 rounded-lg text-[11px] font-bold px-2 cursor-pointer gap-1"
								>
									<RefreshCw class="h-3 w-3" />
									<span>Retry</span>
								</Button>
							{/if}
						</div>
					</div>
				{/each}
			</div>
		{/if}
	</div>
{/if}
