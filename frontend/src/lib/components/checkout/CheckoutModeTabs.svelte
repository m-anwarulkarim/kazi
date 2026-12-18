<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { cart } from '$lib/stores/cart.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { cn } from '$lib/utils.js';
	import { UtensilsCrossed, ShoppingBag } from 'lucide-svelte';

	const foodBasket = $derived(cart.foodBasket);
	const shoppingCount = $derived(cart.shoppingItemCount);
	const foodCount = $derived(cart.foodItemCount);
	const activeMode = $derived(cart.effectiveCheckoutMode);

	function selectMode(mode: 'food' | 'shopping') {
		cart.setCheckoutMode(mode);
		const url = new URL(page.url.href);
		url.searchParams.set('mode', mode);
		void goto(`${url.pathname}?${url.searchParams.toString()}`, { replaceState: true });
	}
</script>

{#if foodBasket && shoppingCount > 0}
	<div class="mb-5 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-2 shadow-xs">
		<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
			<Button
				type="button"
				variant={activeMode === 'food' ? 'default' : 'ghost'}
				onclick={() => selectMode('food')}
				class={cn(
					'h-11 justify-between rounded-xl px-3.5 text-xs font-black cursor-pointer',
					activeMode === 'food'
						? 'bg-emerald-600 hover:bg-emerald-700 text-white shadow-sm'
						: 'text-slate-700 dark:text-slate-300'
				)}
			>
				<span class="inline-flex items-center gap-2 min-w-0 truncate">
					<UtensilsCrossed class="h-4 w-4 shrink-0" />
					<span class="truncate">Food Order · {foodBasket.restaurantName}</span>
				</span>
				<Badge
					variant={activeMode === 'food' ? 'secondary' : 'outline'}
					class="ml-2 shrink-0 text-[10px] font-black"
				>
					{foodCount}
				</Badge>
			</Button>

			<Button
				type="button"
				variant={activeMode === 'shopping' ? 'default' : 'ghost'}
				onclick={() => selectMode('shopping')}
				class={cn(
					'h-11 justify-between rounded-xl px-3.5 text-xs font-black cursor-pointer',
					activeMode === 'shopping'
						? 'bg-[#5845eb] hover:bg-[#4937d6] text-white shadow-sm'
						: 'text-slate-700 dark:text-slate-300'
				)}
			>
				<span class="inline-flex items-center gap-2 min-w-0 truncate">
					<ShoppingBag class="h-4 w-4 shrink-0" />
					<span class="truncate">Store Shopping</span>
				</span>
				<Badge
					variant={activeMode === 'shopping' ? 'secondary' : 'outline'}
					class="ml-2 shrink-0 text-[10px] font-black"
				>
					{shoppingCount}
				</Badge>
			</Button>
		</div>
	</div>
{/if}
