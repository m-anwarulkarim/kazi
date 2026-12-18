<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { backgroundSeekStore } from '$lib/stores/background-seek.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { cn } from '$lib/utils.js';
	import { Loader2, CheckCircle2, ArrowRight, X } from 'lucide-svelte';

	let {
		portal = 'customer'
	}: {
		portal?: 'customer' | 'merchant';
	} = $props();

	const active = $derived(backgroundSeekStore.active);
	const onSearchPage = $derived(
		portal === 'merchant'
			? page.url.pathname.startsWith('/merchant/menu/sourcing')
			: page.url.pathname.startsWith('/search')
	);

	const visible = $derived(
		Boolean(
			active &&
				active.portal === portal &&
				(active.status === 'seeking' || (active.status === 'matched' && active.matchedCount > 0)) &&
				(!onSearchPage || active.minimized)
		)
	);

	function openResults() {
		if (!active) return;
		if (portal === 'merchant') {
			void goto(`/merchant/menu/sourcing?seek_id=${encodeURIComponent(active.taskId)}`);
		} else {
			void goto(
				`/search?q=${encodeURIComponent(active.query)}&scope=global&seek_id=${encodeURIComponent(active.taskId)}`
			);
		}
		if (active.status === 'matched') {
			backgroundSeekStore.active = { ...active, minimized: false };
		}
	}
</script>

{#if visible && active}
	<div
		class={cn(
			'fixed bottom-20 right-4 z-40 max-w-sm rounded-full border shadow-lg backdrop-blur-md px-3.5 py-2 flex items-center gap-2.5 text-xs transition-all',
			active.status === 'matched'
				? 'border-emerald-300/90 dark:border-emerald-700 bg-emerald-50/95 dark:bg-emerald-950/90 text-emerald-950 dark:text-emerald-100'
				: 'border-indigo-200/90 dark:border-indigo-700 bg-white/95 dark:bg-slate-900/95 text-slate-900 dark:text-white'
		)}
	>
		{#if active.status === 'seeking'}
			<Loader2 class="h-3.5 w-3.5 animate-spin text-[#5845eb] shrink-0" />
			<span class="font-semibold truncate max-w-[160px]">
				Searching "{active.query}"...
			</span>
			<Button
				type="button"
				size="xs"
				variant="outline"
				onclick={openResults}
				class="h-6 rounded-full px-2.5 text-[11px] font-bold cursor-pointer"
			>
				View
			</Button>
			<Button
				type="button"
				size="icon-xs"
				variant="ghost"
				disabled={backgroundSeekStore.stopping}
				onclick={() => void backgroundSeekStore.stopActive()}
				aria-label="Stop background search"
				class="rounded-full text-slate-500 hover:text-rose-600 cursor-pointer"
			>
				<X class="h-3.5 w-3.5" />
			</Button>
		{:else}
			<CheckCircle2 class="h-4 w-4 text-emerald-600 dark:text-emerald-400 shrink-0" />
			<span class="font-bold truncate max-w-[180px]">
				{active.matchedCount} deal{active.matchedCount === 1 ? '' : 's'} found for "{active.query}"!
			</span>
			<Button
				type="button"
				size="xs"
				onclick={openResults}
				class="h-6 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white px-2.5 text-[11px] font-bold cursor-pointer gap-1"
			>
				<span>View Results</span>
				<ArrowRight class="h-3 w-3" />
			</Button>
			<Button
				type="button"
				size="icon-xs"
				variant="ghost"
				onclick={() => backgroundSeekStore.dismiss()}
				aria-label="Dismiss notification"
				class="rounded-full text-emerald-700 dark:text-emerald-300 cursor-pointer"
			>
				<X class="h-3.5 w-3.5" />
			</Button>
		{/if}
	</div>
{/if}
