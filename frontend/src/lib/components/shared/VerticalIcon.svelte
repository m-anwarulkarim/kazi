<script lang="ts">
	import type { VerticalIconKey } from '$lib/config/vertical-form-schemas';
	import { UtensilsCrossed, Pill, ShoppingBasket, ShoppingBag, Shirt, Cpu, Package } from 'lucide-svelte';

	let {
		key = 'package',
		class: className = 'w-4 h-4'
	}: {
		key?: VerticalIconKey;
		class?: string;
	} = $props();
</script>

{#if key === 'utensils'}
	<UtensilsCrossed class={className} />
{:else if key === 'pill'}
	<Pill class={className} />
{:else if key === 'shopping-basket'}
	<ShoppingBasket class={className} />
{:else if key === 'shopping-bag'}
	<ShoppingBag class={className} />
{:else if key === 'shirt'}
	<Shirt class={className} />
{:else if key === 'cpu'}
	<Cpu class={className} />
{:else}
	<Package class={className} />
{/if}
