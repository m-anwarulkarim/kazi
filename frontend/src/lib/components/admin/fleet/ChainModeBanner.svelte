<script lang="ts">
	import { onMount } from 'svelte';
	import { Check, Route } from 'lucide-svelte';

	let {
		riderName,
		onDone
	}: {
		riderName: string;
		onDone: () => void;
	} = $props();

	onMount(() => {
		const handleKey = (e: KeyboardEvent) => {
			if (e.key === 'Escape') {
				e.preventDefault();
				e.stopPropagation();
				onDone();
			}
		};
		window.addEventListener('keydown', handleKey, true);
		return () => window.removeEventListener('keydown', handleKey, true);
	});
</script>

<div
	role="status"
	aria-live="polite"
	class="pointer-events-auto flex flex-wrap items-center justify-between gap-2.5 rounded-2xl border border-indigo-400/90 bg-slate-950/95 px-3.5 py-2 text-xs text-white shadow-xl ring-2 ring-indigo-500/35 backdrop-blur-md"
>
	<div class="flex min-w-0 items-center gap-2.5">
		<span class="relative flex h-7 w-7 shrink-0 items-center justify-center rounded-xl bg-indigo-500 text-white shadow-sm">
			<span class="absolute inset-0 animate-ping rounded-xl bg-indigo-400 opacity-35"></span>
			<Route class="relative h-4 w-4 stroke-[2.5]" />
		</span>
		<div class="min-w-0">
			<p class="font-bold leading-snug text-white">
				Chain &amp; Waypoint Mode for <span class="text-emerald-300">{riderName}</span>
			</p>
			<p class="text-[11px] text-slate-300">
				Click any Pending Order pin to chain it, or click anywhere on the map to add a Go-To Stop · Press
				<kbd class="rounded border border-slate-700 bg-slate-800 px-1.5 py-0.5 font-mono text-[10px] text-indigo-300">Esc</kbd>
				when finished
			</p>
		</div>
	</div>

	<button
		type="button"
		onclick={onDone}
		class="inline-flex shrink-0 items-center gap-1 rounded-xl bg-emerald-500 px-3 py-1.5 text-[11px] font-extrabold text-slate-950 shadow-sm transition hover:bg-emerald-400 cursor-pointer"
	>
		<Check class="h-3.5 w-3.5 stroke-[2.6]" />
		<span>Done</span>
	</button>
</div>
