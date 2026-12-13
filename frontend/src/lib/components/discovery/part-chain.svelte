<script lang="ts">
	import { tick, type Snippet } from 'svelte';
	import DiscoveryGateway from './discovery-gateway.svelte';
	import { pickNext, pickTop, remaining, type Part } from './part-chain';

	/**
	 * After the local content: the two doors. The chosen part opens below them, and when it ends the
	 * other door waits there, so the page carries on instead of stopping.
	 */
	let {
		parts,
		opened = $bindable<Part[]>([]),
		anchor,
		pictures = true,
		content,
		onchange
	}: {
		parts: Part[];
		opened?: Part[];
		/** element id of the top doors, scrolled to when one is chosen */
		anchor: string;
		pictures?: boolean;
		content: Snippet<[Part]>;
		onchange?: (opened: Part[]) => void;
	} = $props();

	const next = $derived(remaining(parts, opened));

	async function fromTop(part: Part) {
		opened = pickTop(opened, part);
		onchange?.(opened);
		await tick();
		if (opened.length) document.getElementById(anchor)?.scrollIntoView({ behavior: 'smooth', block: 'start' });
	}

	// added where the visitor already is, so nothing jumps
	function fromEnd(part: Part) {
		opened = pickNext(opened, part);
		onchange?.(opened);
	}
</script>

<div id={anchor} class="mx-auto max-w-7xl scroll-mt-24 px-3 py-6 sm:px-6 lg:px-8">
	<DiscoveryGateway {parts} {pictures} selected={opened[0] ?? null} onselect={fromTop} />
</div>

{#each opened as part (part)}
	<div data-part={part}>{@render content(part)}</div>
{/each}

{#if opened.length > 0 && next.length > 0}
	<div class="mx-auto max-w-7xl px-3 py-8 sm:px-6 lg:px-8" data-next>
		<DiscoveryGateway parts={next} {pictures} onselect={fromEnd} />
	</div>
{/if}
