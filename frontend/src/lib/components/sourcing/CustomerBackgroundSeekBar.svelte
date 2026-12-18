<script lang="ts">
	import { page } from '$app/state';
	import { country } from '$lib/stores/country.svelte';
	import { backgroundSeekStore } from '$lib/stores/background-seek.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Bell, CheckCircle2, Globe2, Loader2, StopCircle } from 'lucide-svelte';

	interface Props {
		query: string;
		scope: 'local' | 'global';
		imageUrl?: string;
		onResultsReady?: (results: any[]) => void;
	}

	let { query, scope, imageUrl = '', onResultsReady }: Props = $props();

	let lastStartedKey = $state('');
	let lastNotifiedKey = $state('');

	const active = $derived(backgroundSeekStore.active);
	const isCurrentQuery = $derived(
		Boolean(
			active &&
				active.portal === 'customer' &&
				active.query.toLowerCase() === (query || '').trim().toLowerCase()
		)
	);

	$effect(() => {
		const seekId = page.url.searchParams.get('seek_id') || '';
		if (seekId && active?.taskId !== seekId) {
			void backgroundSeekStore.loadCustomerSeekById(seekId).then((res) => {
				if (res.length > 0) onResultsReady?.(res);
			});
			return;
		}
		const q = (query || '').trim();
		if (scope !== 'global' || q.length < 2) return;
		const key = `${q.toLowerCase()}_${country.code || 'GB'}`;
		if (key !== lastStartedKey) {
			lastStartedKey = key;
			void backgroundSeekStore.startCustomerSeek(q, country.code || 'GB', imageUrl);
		}
	});

	$effect(() => {
		if (!isCurrentQuery || !active) return;
		if (active.results.length > 0) {
			const sig = `${active.taskId}:${active.status}:${active.results.length}`;
			if (sig !== lastNotifiedKey) {
				lastNotifiedKey = sig;
				onResultsReady?.(active.results);
			}
		}
	});
</script>

{#if scope === 'global' && isCurrentQuery && active && !active.minimized}
	<div class="rounded-2xl border border-indigo-200/90 dark:border-indigo-500/40 bg-indigo-50/75 dark:bg-indigo-950/35 px-3.5 py-2.5 flex flex-wrap items-center justify-between gap-2.5 text-xs">
		<div class="flex items-center gap-2 min-w-0">
			{#if active.status === 'seeking'}
				<Loader2 class="w-4 h-4 animate-spin text-indigo-600 dark:text-indigo-400 shrink-0" />
				<span class="font-semibold text-indigo-950 dark:text-indigo-100">
					Searching global suppliers for more deals on "{active.query}"...
				</span>
			{:else if active.status === 'matched'}
				<CheckCircle2 class="w-4 h-4 text-emerald-600 dark:text-emerald-400 shrink-0" />
				<span class="font-semibold text-emerald-900 dark:text-emerald-200">
					Found {active.matchedCount} global supplier deal{active.matchedCount === 1 ? '' : 's'} for "{active.query}".
				</span>
			{:else if active.status === 'ended'}
				<Globe2 class="w-4 h-4 text-slate-500 shrink-0" />
				<span class="font-semibold text-slate-600 dark:text-slate-300">Background global search stopped.</span>
			{:else}
				<Bell class="w-4 h-4 text-slate-500 shrink-0" />
				<span class="font-semibold text-slate-600 dark:text-slate-300">Global search completed.</span>
			{/if}
		</div>

		{#if active.status === 'seeking'}
			<div class="flex items-center gap-1.5 shrink-0">
				<Button
					type="button"
					size="xs"
					variant="outline"
					onclick={() => backgroundSeekStore.keepBrowsing()}
					class="rounded-full border-indigo-300 dark:border-indigo-700 bg-white dark:bg-slate-900 text-indigo-700 dark:text-indigo-300 text-[11px] font-bold px-3 cursor-pointer gap-1"
				>
					<Bell class="w-3 h-3" />
					<span>Keep Browsing (Notify Me)</span>
				</Button>
				<Button
					type="button"
					size="xs"
					disabled={backgroundSeekStore.stopping}
					onclick={() => void backgroundSeekStore.stopActive()}
					class="rounded-full bg-rose-600 hover:bg-rose-700 text-white text-[11px] font-bold px-3 cursor-pointer gap-1"
				>
					<StopCircle class="w-3.5 h-3.5" />
					<span>{backgroundSeekStore.stopping ? 'Stopping...' : 'Stop Search'}</span>
				</Button>
			</div>
		{/if}
	</div>
{/if}
