<script lang="ts">
	import DiscoveryGateway from '$lib/components/discovery/discovery-gateway.svelte';

	/** The home page's way into Worldwide and Collection; the admin sets the heading. */
	let { title, subtitle = '' }: { title: string; subtitle?: string; href?: string } = $props();
</script>

<section class="mx-auto max-w-7xl space-y-4 px-4 py-8 sm:px-6 sm:py-10 lg:px-8" aria-label={title}>
	<div>
		<h2 class="text-xl font-black tracking-tight text-foreground sm:text-2xl">{title}</h2>
		{#if subtitle}<p class="mt-1 max-w-lg text-sm text-muted-foreground">{subtitle}</p>{/if}
	</div>
	<DiscoveryGateway />
</section>
