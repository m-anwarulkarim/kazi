<script lang="ts">
	import { onDestroy } from 'svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { toast } from 'svelte-sonner';
	import { Bell, CheckCircle2, Globe2, Loader2, StopCircle } from 'lucide-svelte';

	interface Props {
		query: string;
		scope: 'auto' | 'local' | 'global';
		onResultsReady?: (count: number) => void;
	}

	let { query, scope, onResultsReady }: Props = $props();

	let taskId = $state<string | null>(null);
	let status = $state<'idle' | 'seeking' | 'matched' | 'ended' | 'expired'>('idle');
	let matchedCount = $state(0);
	let ending = $state(false);
	let pollTimer: ReturnType<typeof setInterval> | null = null;
	let lastStartedKey = '';

	function stopPolling() {
		if (pollTimer) {
			clearInterval(pollTimer);
			pollTimer = null;
		}
	}

	function getSessionKey(): string {
		if (typeof sessionStorage === 'undefined') return '';
		let key = sessionStorage.getItem('kazi_customer_seek_session') || '';
		if (!key) {
			key = `cs-${Math.random().toString(36).slice(2, 12)}`;
			sessionStorage.setItem('kazi_customer_seek_session', key);
		}
		return key;
	}

	async function startBackgroundSeek(q: string) {
		stopPolling();
		try {
			const res = await api.post<{
				task_id: string;
				status: string;
				cached_matches?: unknown[];
			}>('/sourcing/seek', {
				query: q,
				scope: 'global',
				session_key: getSessionKey(),
				country_code: country.code || 'GB'
			});
			if (res.success && res.data?.task_id) {
				taskId = res.data.task_id;
				status = 'seeking';
				matchedCount = Array.isArray(res.data.cached_matches) ? res.data.cached_matches.length : 0;
				pollTimer = setInterval(() => void pollTask(), 3000);
			}
		} catch {
			// non-blocking fallback
		}
	}

	async function pollTask() {
		if (!taskId) return;
		try {
			const res = await api.get<{ status: string; matched_count: number }>(`/sourcing/seek/${taskId}`);
			if (res.success && res.data) {
				matchedCount = res.data.matched_count || 0;
				if (res.data.status !== 'seeking') {
					status = res.data.status as any;
					stopPolling();
					if (status === 'matched') {
						onResultsReady?.(matchedCount);
					}
				}
			}
		} catch {
			// keep polling quietly
		}
	}

	async function handleEndSeek() {
		if (!taskId || ending) return;
		ending = true;
		try {
			await api.post(`/sourcing/seek/${taskId}/end`, {});
			status = 'ended';
			stopPolling();
			toast.info('Background global seek stopped');
		} catch {
			toast.error('Could not stop seek task');
		} finally {
			ending = false;
		}
	}

	$effect(() => {
		const q = (query || '').trim();
		if (scope !== 'global' || q.length < 2) {
			stopPolling();
			status = 'idle';
			taskId = null;
			return;
		}
		const key = `${q.toLowerCase()}_${country.code || 'GB'}`;
		if (key !== lastStartedKey) {
			lastStartedKey = key;
			void startBackgroundSeek(q);
		}
	});

	onDestroy(() => stopPolling());
</script>

{#if scope === 'global' && status !== 'idle'}
	<div class="rounded-2xl border border-indigo-200/90 dark:border-indigo-500/40 bg-indigo-50/75 dark:bg-indigo-950/35 px-3.5 py-2.5 flex flex-wrap items-center justify-between gap-2.5 text-xs">
		<div class="flex items-center gap-2 min-w-0">
			{#if status === 'seeking'}
				<Loader2 class="w-4 h-4 animate-spin text-indigo-600 dark:text-indigo-400 shrink-0" />
				<span class="font-semibold text-indigo-950 dark:text-indigo-100">
					Searching global suppliers in background — you can keep browsing, we'll ring your bell when ready!
				</span>
			{:else if status === 'matched'}
				<CheckCircle2 class="w-4 h-4 text-emerald-600 dark:text-emerald-400 shrink-0" />
				<span class="font-semibold text-emerald-900 dark:text-emerald-200">
					Found {matchedCount} global supplier match{matchedCount === 1 ? '' : 'es'} for "{query}".
				</span>
			{:else if status === 'ended'}
				<Globe2 class="w-4 h-4 text-slate-500 shrink-0" />
				<span class="font-semibold text-slate-600 dark:text-slate-300">Background global seek stopped.</span>
			{:else}
				<Bell class="w-4 h-4 text-slate-500 shrink-0" />
				<span class="font-semibold text-slate-600 dark:text-slate-300">Global seek completed.</span>
			{/if}
		</div>

		{#if status === 'seeking'}
			<Button
				type="button"
				size="xs"
				disabled={ending}
				onclick={handleEndSeek}
				class="rounded-full bg-rose-600 hover:bg-rose-700 text-white text-[11px] font-bold px-3 cursor-pointer shrink-0 gap-1"
			>
				<StopCircle class="w-3.5 h-3.5" />
				<span>{ending ? 'Stopping...' : 'End Seek'}</span>
			</Button>
		{/if}
	</div>
{/if}
