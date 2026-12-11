<script lang="ts">
	import { saveMapStyle, type MapStyleKey } from '$lib/utils/vps-map';

	let {
		value = $bindable<MapStyleKey>('hybrid'),
		onchange,
		compact = false,
		class: className = ''
	}: {
		value?: MapStyleKey;
		onchange?: (style: MapStyleKey) => void;
		compact?: boolean;
		class?: string;
	} = $props();

	const options: { key: MapStyleKey; label: string }[] = [
		{ key: 'street', label: 'Map' },
		{ key: 'hybrid', label: 'Hybrid' },
		{ key: 'satellite', label: 'Satellite' },
		{ key: 'dark', label: 'Dark' }
	];

	function selectStyle(style: MapStyleKey) {
		if (value === style) return;
		value = style;
		saveMapStyle(style);
		onchange?.(style);
	}
</script>

<div
	role="group"
	aria-label="Map style"
	class="pointer-events-auto inline-flex max-w-full whitespace-nowrap items-center gap-0.5 overflow-x-auto no-scrollbar rounded-xl border border-slate-200/90 bg-white/95 p-0.5 shadow-md backdrop-blur-md dark:border-slate-700/90 dark:bg-slate-900/95 {className}"
>
	{#each options as opt (opt.key)}
		{@const active = value === opt.key}
		<button
			type="button"
			aria-pressed={active}
			onclick={() => selectStyle(opt.key)}
			class="shrink-0 cursor-pointer rounded-lg font-bold transition-all {compact
				? 'px-2 py-0.5 text-[10px]'
				: 'px-2 py-1 text-[10px] sm:px-2.5 sm:text-[11px]'} {active
				? 'bg-emerald-600 text-white shadow-xs'
				: 'text-slate-700 hover:bg-slate-100 dark:text-slate-200 dark:hover:bg-slate-800'}"
		>
			{opt.label}
		</button>
	{/each}
</div>
