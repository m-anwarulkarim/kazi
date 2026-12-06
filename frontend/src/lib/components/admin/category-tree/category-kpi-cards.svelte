<script lang="ts">
	import type { KpiItem } from './types';

	/** the small summary cards above a tree; a card with an `onclick` doubles as a filter button */
	let { items }: { items: KpiItem[] } = $props();

	// written out in full so Tailwind can see every class
	const COLUMNS: Record<number, string> = { 1: 'lg:grid-cols-1', 2: 'lg:grid-cols-2', 3: 'lg:grid-cols-3', 4: 'lg:grid-cols-4' };

	const TONES: Record<KpiItem['tone'], { box: string; value: string }> = {
		slate: { box: 'bg-muted text-foreground', value: 'text-foreground' },
		emerald: { box: 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400', value: 'text-emerald-600 dark:text-emerald-400' },
		amber: { box: 'bg-amber-500/10 text-amber-500', value: 'text-amber-500' },
		sky: { box: 'bg-sky-500/10 text-sky-600 dark:text-sky-400', value: 'text-sky-600 dark:text-sky-400' },
		rose: { box: 'bg-rose-500/10 text-rose-500', value: 'text-rose-500' }
	};
</script>

<div class="grid grid-cols-2 gap-4 {COLUMNS[Math.min(Math.max(items.length, 1), 4)]}">
	{#each items as item (item.key)}
		{@const tone = TONES[item.tone]}
		{@const Icon = item.icon}
		{#snippet body()}
			<div class="flex size-10 shrink-0 items-center justify-center rounded-xl {tone.box}">
				<Icon class="size-5" />
			</div>
			<div class="min-w-0 text-left">
				<p class="truncate text-xs text-muted-foreground">{item.label}</p>
				<p class="text-2xl font-black {tone.value}">{item.value}</p>
			</div>
		{/snippet}

		{#if item.onclick}
			<button
				type="button"
				onclick={item.onclick}
				aria-pressed={item.active ?? false}
				class="flex cursor-pointer items-center gap-3 rounded-2xl border bg-card p-4 transition-colors hover:border-primary/40 {item.active ? 'border-primary ring-2 ring-primary/20' : 'border-border'}"
			>
				{@render body()}
			</button>
		{:else}
			<div class="flex items-center gap-3 rounded-2xl border border-border bg-card p-4">
				{@render body()}
			</div>
		{/if}
	{/each}
</div>
