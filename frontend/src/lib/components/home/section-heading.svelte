<script lang="ts">
	import { ArrowRight } from 'lucide-svelte';

	/** Heading used by every homepage section so spacing, type and colour stay identical across themes. */
	let {
		eyebrow = '',
		title,
		subtitle = '',
		href = '',
		linkLabel = '',
		id = ''
	}: { eyebrow?: string; title: string; subtitle?: string; href?: string; linkLabel?: string; id?: string } = $props();
</script>

<div class="mx-auto flex max-w-7xl flex-col justify-between gap-3 px-4 sm:flex-row sm:items-end sm:px-6 lg:px-8">
	<div class="min-w-0">
		{#if eyebrow}<p class="mb-1.5 text-xs font-bold uppercase tracking-[0.22em] text-primary">{eyebrow}</p>{/if}
		<h2 {id} class="text-2xl font-black tracking-tight text-foreground sm:text-3xl">{title}</h2>
		{#if subtitle}<p class="mt-1 max-w-xl text-sm text-muted-foreground">{subtitle}</p>{/if}
	</div>
	{#if href && linkLabel}
		<a {href} class="inline-flex shrink-0 items-center gap-1.5 self-start text-xs font-bold text-primary transition-opacity hover:opacity-80 sm:self-auto">
			<span>{linkLabel}</span>
			<ArrowRight class="h-3.5 w-3.5" aria-hidden="true" />
		</a>
	{/if}
</div>
