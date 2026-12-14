<script lang="ts">
	import { onMount } from 'svelte';
	import { Crosshair, X } from 'lucide-svelte';

	let {
		riderName,
		currentZoneLabel = '',
		onCancel
	}: {
		riderName: string;
		currentZoneLabel?: string;
		onCancel: () => void;
	} = $props();

	onMount(() => {
		const handleKey = (e: KeyboardEvent) => {
			if (e.key === 'Escape') {
				e.preventDefault();
				e.stopPropagation();
				onCancel();
			}
		};
		window.addEventListener('keydown', handleKey, true);
		return () => window.removeEventListener('keydown', handleKey, true);
	});
</script>

<div
	role="status"
	aria-live="polite"
	class="pointer-events-auto flex flex-wrap items-center justify-between gap-2.5 rounded-2xl border border-emerald-400/90 bg-slate-950/95 px-3.5 py-2 text-xs text-white shadow-xl ring-2 ring-emerald-500/30 backdrop-blur-md"
>
	<div class="flex items-center gap-2.5 min-w-0">
		<span class="relative flex h-7 w-7 shrink-0 items-center justify-center rounded-xl bg-emerald-500 text-slate-950 shadow-sm">
			<span class="absolute inset-0 animate-ping rounded-xl bg-emerald-400 opacity-35"></span>
			<Crosshair class="relative h-4 w-4 stroke-[2.5]" />
		</span>
		<div class="min-w-0">
			<p class="font-bold leading-snug text-white">
				Click anywhere on the map to place <span class="text-emerald-300">{riderName}</span>
			</p>
			<p class="text-[11px] text-slate-300">
				Works inside any zone or out-of-zone{currentZoneLabel ? ` · Currently: ${currentZoneLabel}` : ''} · Press <kbd class="rounded bg-slate-800 px-1.5 py-0.5 font-mono text-[10px] text-emerald-300 border border-slate-700">Esc</kbd> to cancel
			</p>
		</div>
	</div>

	<button
		type="button"
		onclick={onCancel}
		class="inline-flex shrink-0 items-center gap-1 rounded-xl border border-slate-700 bg-slate-900 px-2.5 py-1.5 text-[11px] font-bold text-slate-200 transition hover:border-rose-500/60 hover:bg-rose-950/70 hover:text-rose-200 cursor-pointer"
	>
		<X class="h-3.5 w-3.5" />
		<span>Cancel</span>
	</button>
</div>
