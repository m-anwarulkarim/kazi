<script lang="ts">
	import { goto } from '$app/navigation';
	import { cart } from '$lib/stores/cart.svelte';
	import { cartDrawer } from '$lib/stores/cart-drawer.svelte';
	import { t, formatPrice } from '$lib/i18n/index.svelte.js';
	import * as Sheet from '$lib/components/ui/sheet/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { ShoppingBag, Minus, Plus, Trash2, ArrowRight } from 'lucide-svelte';

	/** Every basket item across all active stores, each tagged with which basket it came from. */
	const rows = $derived(
		cart.activeBaskets.flatMap((basket) => basket.items.map((item) => ({ item, basket })))
	);
	const isEmpty = $derived(rows.length === 0);

	function goCart() {
		cartDrawer.closeCart();
		void goto('/cart');
	}

	function goCheckout() {
		cartDrawer.closeCart();
		void goto('/checkout');
	}
</script>

<Sheet.Root bind:open={cartDrawer.open}>
	<Sheet.Content side="right" class="flex w-full flex-col gap-0 duration-300 ease-out motion-reduce:animate-none motion-reduce:transition-none sm:max-w-md">
		<Sheet.Header class="border-b">
			<Sheet.Title class="flex items-center gap-2">
				<ShoppingBag class="h-5 w-5 text-primary" />
				{t('ui_your_cart')}
				{#if cart.totalCount > 0}
					<span class="text-sm font-bold text-muted-foreground">({cart.totalCount})</span>
				{/if}
			</Sheet.Title>
		</Sheet.Header>

		{#if isEmpty}
			<div class="flex flex-1 flex-col items-center justify-center gap-2 p-8 text-center">
				<ShoppingBag class="h-10 w-10 text-muted-foreground/40" aria-hidden="true" />
				<p class="font-bold text-foreground">{t('ui_your_cart_is_empty')}</p>
				<p class="text-sm text-muted-foreground">{t('ui_start_adding_items_you_like')}</p>
			</div>
		{:else}
			<div class="flex-1 overflow-y-auto px-4 py-3">
				<ul class="space-y-3">
					{#each rows as { item, basket } (item.id)}
						<li class="flex gap-3 rounded-xl border border-border/70 p-2.5">
							<div class="h-16 w-16 shrink-0 overflow-hidden rounded-lg bg-muted">
								{#if item.image}
									<img src={item.image} alt={item.name} class="h-full w-full object-cover" />
								{:else}
									<div class="flex h-full w-full items-center justify-center text-muted-foreground">
										<ShoppingBag class="h-5 w-5" aria-hidden="true" />
									</div>
								{/if}
							</div>
							<div class="min-w-0 flex-1 space-y-1">
								<p class="line-clamp-1 text-sm font-bold text-foreground">{item.name}</p>
								<p class="line-clamp-1 text-xs text-muted-foreground">{basket.restaurantName}</p>
								<div class="flex items-center justify-between gap-2 pt-0.5">
									<div class="flex items-center gap-1.5 rounded-lg border border-border/70 px-1">
										<button
											type="button"
											onclick={() => cart.updateQuantity(item.id, -1)}
											class="flex h-6 w-6 items-center justify-center rounded-md text-foreground hover:bg-muted cursor-pointer"
											aria-label={t('ui_remove')}
										>
											<Minus class="h-3 w-3" />
										</button>
										<span class="w-4 text-center text-xs font-bold">{item.quantity}</span>
										<button
											type="button"
											onclick={() => cart.updateQuantity(item.id, 1)}
											class="flex h-6 w-6 items-center justify-center rounded-md text-foreground hover:bg-muted cursor-pointer"
											aria-label={t('ui_add_to_cart')}
										>
											<Plus class="h-3 w-3" />
										</button>
									</div>
									<span class="text-sm font-black text-foreground">
										{formatPrice(cart.getItemUnitWithExtras(item) * item.quantity, item.currency)}
									</span>
								</div>
							</div>
							<button
								type="button"
								onclick={() => cart.removeItem(item.id)}
								class="h-7 w-7 shrink-0 self-start rounded-lg text-muted-foreground hover:bg-destructive/10 hover:text-destructive cursor-pointer flex items-center justify-center"
								aria-label={t('ui_remove')}
							>
								<Trash2 class="h-3.5 w-3.5" />
							</button>
						</li>
					{/each}
				</ul>
			</div>

			<Sheet.Footer class="flex-col gap-3 border-t sm:flex-col">
				<div class="flex w-full items-center justify-between text-sm">
					<span class="font-semibold text-muted-foreground">{t('ui_subtotal')}</span>
					<span class="text-base font-black text-foreground">{formatPrice(cart.activeItemsTotal, cart.currency)}</span>
				</div>
				<div class="flex w-full gap-2">
					<Button variant="outline" class="flex-1 cursor-pointer" onclick={goCart}>
						{t('ui_view_full_cart')}
					</Button>
					<Button class="flex-1 gap-1.5 cursor-pointer" onclick={goCheckout}>
						{t('view_cart_and_order')}
						<ArrowRight class="h-4 w-4" />
					</Button>
				</div>
			</Sheet.Footer>
		{/if}
	</Sheet.Content>
</Sheet.Root>
