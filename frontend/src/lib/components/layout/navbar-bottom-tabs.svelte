<script lang="ts">
	import { cart } from '$lib/stores/cart.svelte';
	import { cartDrawer } from '$lib/stores/cart-drawer.svelte';
	import { t, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Flame, Menu, Receipt, ShoppingBag, Store } from 'lucide-svelte';

	interface Props {
		isHomeActive: boolean;
		isFoodActive: boolean;
		isCartActive: boolean;
		isOrdersActive: boolean;
		isMobileMenuOpen: boolean;
		onNavigate: () => void;
		onToggleMenu: () => void;
	}

	let {
		isHomeActive,
		isFoodActive,
		isCartActive,
		isOrdersActive,
		isMobileMenuOpen,
		onNavigate,
		onToggleMenu
	}: Props = $props();
</script>

<nav
	class="lg:hidden fixed bottom-0 inset-x-0 z-40 bg-white/95 dark:bg-[#071913]/98 backdrop-blur-md border-t border-slate-200 dark:border-white/10 shadow-[0_-4px_20px_rgba(0,0,0,0.08)] dark:shadow-[0_-4px_20px_rgba(0,0,0,0.25)] px-2 pt-1.5 pb-[max(0.4rem,env(safe-area-inset-bottom))] flex items-center justify-around select-none print:hidden"
	aria-label="Mobile Navigation"
>
	<a
		href="/"
		onclick={onNavigate}
		class="flex flex-col items-center justify-center py-1 px-2.5 rounded-xl transition-colors min-w-[56px] {isHomeActive
			? 'text-[#5B4DFF] dark:text-[#00EB79]'
			: 'text-slate-500 hover:text-slate-900 dark:text-white/65 dark:hover:text-white'}"
	>
		<Flame class="w-5 h-5 {isHomeActive ? 'stroke-[2.5]' : 'stroke-[1.8]'}" />
		<span class="text-[10px] font-bold mt-1 tracking-tight">{t('home')}</span>
	</a>

	<a
		href="/food"
		onclick={onNavigate}
		class="flex flex-col items-center justify-center py-1 px-2.5 rounded-xl transition-colors min-w-[56px] {isFoodActive
			? 'text-[#5B4DFF] dark:text-[#00EB79]'
			: 'text-slate-500 hover:text-slate-900 dark:text-white/65 dark:hover:text-white'}"
	>
		<Store class="w-5 h-5 {isFoodActive ? 'stroke-[2.5]' : 'stroke-[1.8]'}" />
		<span class="text-[10px] font-bold mt-1 tracking-tight">{t('food')}</span>
	</a>

	<button
		type="button"
		onclick={() => { onNavigate(); cartDrawer.openCart(); }}
		aria-label={t('cart')}
		aria-haspopup="dialog"
		class="relative flex flex-col items-center justify-center py-1 px-2.5 rounded-xl transition-colors min-w-[56px] {isCartActive
			? 'text-[#5B4DFF] dark:text-[#00EB79]'
			: 'text-slate-500 hover:text-slate-900 dark:text-white/65 dark:hover:text-white'}"
	>
		<div class="relative">
			<ShoppingBag class="w-5 h-5 {isCartActive ? 'stroke-[2.5]' : 'stroke-[1.8]'}" />
			{#if cart.totalCount > 0}
				<span class="absolute -top-1.5 -right-2 min-w-[17px] h-[17px] px-1 rounded-full bg-[#5B4DFF] dark:bg-[#00EB79] text-white dark:text-[#071913] text-[9px] font-black flex items-center justify-center ring-2 ring-white dark:ring-[#071913]">
					{cart.totalCount > 99 ? '99+' : formatNumber(cart.totalCount)}
				</span>
			{/if}
		</div>
		<span class="text-[10px] font-bold mt-1 tracking-tight">{t('cart')}</span>
	</button>

	<a
		href="/orders"
		onclick={onNavigate}
		class="flex flex-col items-center justify-center py-1 px-2.5 rounded-xl transition-colors min-w-[56px] {isOrdersActive
			? 'text-[#5B4DFF] dark:text-[#00EB79]'
			: 'text-slate-500 hover:text-slate-900 dark:text-white/65 dark:hover:text-white'}"
	>
		<Receipt class="w-5 h-5 {isOrdersActive ? 'stroke-[2.5]' : 'stroke-[1.8]'}" />
		<span class="text-[10px] font-bold mt-1 tracking-tight">{t('orders')}</span>
	</a>

	<button
		type="button"
		onclick={onToggleMenu}
		class="flex flex-col items-center justify-center py-1 px-2.5 rounded-xl transition-colors min-w-[56px] cursor-pointer {isMobileMenuOpen
			? 'text-[#5B4DFF] dark:text-[#00EB79]'
			: 'text-slate-500 hover:text-slate-900 dark:text-white/65 dark:hover:text-white'}"
		aria-label={t('menu')}
	>
		<Menu class="w-5 h-5 {isMobileMenuOpen ? 'stroke-[2.5]' : 'stroke-[1.8]'}" />
		<span class="text-[10px] font-bold mt-1 tracking-tight">{t('menu')}</span>
	</button>
</nav>
