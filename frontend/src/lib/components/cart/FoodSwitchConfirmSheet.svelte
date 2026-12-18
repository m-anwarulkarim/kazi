<script lang="ts">
	import { cart } from '$lib/stores/cart.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { UtensilsCrossed, ArrowRight, X } from 'lucide-svelte';

	const conflict = $derived(cart.pendingFoodConflict);
</script>

{#if conflict}
	<div
		class="fixed inset-x-0 bottom-4 z-[95] mx-auto max-w-lg px-4 animate-in slide-in-from-bottom-4 duration-200"
		role="region"
		aria-label="Switch restaurant food order"
	>
		<div class="rounded-2xl border border-amber-200 dark:border-amber-800/70 bg-white dark:bg-slate-900 p-4 shadow-2xl ring-1 ring-black/5">
			<div class="flex items-start justify-between gap-3">
				<div class="flex items-start gap-3">
					<div class="grid h-10 w-10 shrink-0 place-items-center rounded-xl bg-amber-100 dark:bg-amber-950/60 text-amber-700 dark:text-amber-300">
						<UtensilsCrossed class="h-5 w-5" />
					</div>
					<div class="space-y-1">
						<div class="flex items-center gap-2">
							<h3 class="text-sm font-black text-slate-900 dark:text-white">Start a new restaurant order?</h3>
							<Badge variant="outline" class="text-[10px] border-amber-300 text-amber-700 dark:text-amber-300">
								1 Restaurant / Order
							</Badge>
						</div>
						<p class="text-xs leading-relaxed text-slate-600 dark:text-slate-300">
							You already have food from <strong class="text-slate-900 dark:text-white">{conflict.existingRestaurantName}</strong> in your order.
							Food orders are delivered per restaurant — replace it with
							<strong class="text-slate-900 dark:text-white">{conflict.nextRestaurantName}</strong>?
							{#if cart.shoppingBaskets.length > 0}
								<span class="block mt-1 text-[11px] text-emerald-700 dark:text-emerald-400 font-semibold">
									Your separate non-food shopping basket will stay untouched.
								</span>
							{/if}
						</p>
					</div>
				</div>
				<Button
					type="button"
					variant="ghost"
					size="icon-xs"
					onclick={() => cart.cancelFoodConflict()}
					aria-label="Dismiss"
					class="cursor-pointer shrink-0"
				>
					<X class="h-4 w-4" />
				</Button>
			</div>

			<div class="mt-4 flex flex-wrap items-center justify-end gap-2">
				<Button
					type="button"
					variant="outline"
					size="sm"
					onclick={() => cart.cancelFoodConflict()}
					class="h-9 rounded-xl text-xs font-bold cursor-pointer"
				>
					Keep {conflict.existingRestaurantName}
				</Button>
				<Button
					type="button"
					size="sm"
					onclick={() => cart.confirmReplaceFoodBasket()}
					class="h-9 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-black gap-1.5 cursor-pointer"
				>
					<span>Replace with {conflict.nextRestaurantName}</span>
					<ArrowRight class="h-3.5 w-3.5" />
				</Button>
			</div>
		</div>
	</div>
{/if}
