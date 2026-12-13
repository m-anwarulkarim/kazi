<script lang="ts">
	import { page } from '$app/state';
	import { cart } from '$lib/stores/cart.svelte';
	import { floatingUi } from '$lib/stores/floating-ui.svelte';
	import { t, i18n, formatPrice } from '$lib/i18n/index.svelte.js';
	import { toBengaliNum } from '$lib/utils';
	import { ShoppingBag, ArrowRight } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';

	// Determine if the dock should be hidden on current route
	let pathname = $derived(page.url.pathname);

	let isHiddenRoute = $derived.by(() => {
		if (
			pathname.startsWith('/cart') ||
			pathname.startsWith('/checkout') ||
			pathname.startsWith('/sourcing/checkout') ||
			pathname.startsWith('/orders/track') ||
			pathname.startsWith('/auth') ||
			pathname === '/login' ||
			pathname === '/register' ||
			pathname.startsWith('/admin') ||
			pathname.startsWith('/merchant') ||
			pathname.startsWith('/rider')
		) {
			return true;
		}
		return false;
	});

	let isOnlySourcing = $derived(cart.sourcingItems.length > 0 && cart.items.length === 0);
	let targetHref = $derived(isOnlySourcing ? '/sourcing/checkout' : '/cart');
	let shouldShow = $derived(cart.totalCount > 0 && !isHiddenRoute);

	// the button stack sits above this bar on phones, so tell it when the bar is on screen
	$effect(() => {
		floatingUi.cartDockVisible = shouldShow;
		return () => {
			floatingUi.cartDockVisible = false;
		};
	});
</script>

{#if shouldShow}
	<!-- Universal Floating Cart Dock: sleek, ultra-responsive, perfectly placed above mobile nav -->
	<aside
		class="fixed bottom-[68px] sm:bottom-[72px] lg:bottom-6 inset-x-3 sm:inset-x-6 max-w-lg mx-auto z-40 animate-in fade-in slide-in-from-bottom-3 duration-200 pointer-events-none select-none print:hidden"
		aria-label="Floating Cart Dock"
	>
		<div
			class="pointer-events-auto bg-[#071913]/95 dark:bg-[#071913]/98 text-white px-3 sm:px-4 py-2 sm:py-2.5 rounded-2xl sm:rounded-3xl shadow-[0_8px_32px_rgba(0,0,0,0.5)] border border-emerald-500/30 backdrop-blur-xl flex items-center justify-between gap-2 sm:gap-3"
		>
			<!-- Left: Icon + Clean Compact Info (NO overflowing long text on mobile) -->
			<div class="flex items-center gap-2 sm:gap-2.5 min-w-0">
				<div
					class="w-9 h-9 sm:w-10 sm:h-10 rounded-xl bg-[#00EB79] flex items-center justify-center text-[#04110D] font-black shrink-0 shadow-sm shadow-[#00EB79]/30"
				>
					<ShoppingBag class="w-4 h-4 sm:w-5 sm:h-5" />
				</div>
				<div class="min-w-0 flex flex-col justify-center">
					<div class="flex items-center gap-1.5 text-xs text-slate-300 dark:text-slate-400">
						<span class="font-bold text-white whitespace-nowrap text-xs sm:text-sm">
							{t('items_in_cart', { count: toBengaliNum(cart.totalCount) })}
						</span>
						{#if cart.restaurantName}
							<!-- Truncated merchant name visible only on large screens -->
							<span class="hidden lg:inline text-slate-400 dark:text-slate-500 truncate max-w-[140px]">
								• {cart.restaurantName}
							</span>
						{:else if isOnlySourcing}
							<span class="hidden lg:inline text-emerald-300 truncate max-w-[140px]">
								• Verified Sourcing
							</span>
						{/if}
					</div>
					<div class="text-xs sm:text-sm font-black text-[#00EB79] tracking-tight leading-tight">
						{formatPrice(cart.itemsTotal, cart.currency)}
					</div>
				</div>
			</div>

			<!-- Right: Compact Responsive Checkout Button -->
			<a href={targetHref} class="shrink-0">
				<Button
					size="sm"
					class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl text-xs sm:text-sm font-black h-8 sm:h-9 px-3 sm:px-4 shadow-md shadow-[#00EB79]/25 flex items-center gap-1 sm:gap-1.5 cursor-pointer whitespace-nowrap transition-transform active:scale-95"
				>
					<span class="inline sm:hidden">{t('ui_view_cart')}</span>
					<span class="hidden sm:inline">{t('view_cart_and_order')}</span>
					<ArrowRight class="w-3.5 h-3.5 sm:w-4 sm:h-4 stroke-[2.5]" />
				</Button>
			</a>
		</div>
	</aside>
{/if}
