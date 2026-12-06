<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { UtensilsCrossed, Search, Eye, LogOut } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { auth } from '$lib/stores/auth.svelte';
	import { t, i18n } from '$lib/i18n/index.svelte.js';
	import { merchantStore } from '../../../routes/(merchant)/merchant/_lib/merchant.svelte';
	import MerchantSidebarNav from './merchant-sidebar-nav.svelte';
	import { getMerchantMainNavItems, type MerchantNavItem } from './merchant-nav';
	import { badgeCounts } from '$lib/stores/badge-counts.svelte';
	import { businessTypeRegistry } from '$lib/config/business-types-registry.svelte';
	import RoleSwitcher from '$lib/components/auth/RoleSwitcher.svelte';
	import AccountSwitcher from '$lib/components/auth/AccountSwitcher.svelte';
	import StoreSwitcher from '$lib/components/auth/StoreSwitcher.svelte';

	interface Props {
		openSubmenu: string | null;
		sidebarOpen?: boolean;
		onToggleSidebar?: () => void;
	}

	let {
		openSubmenu = $bindable<string | null>(null),
		sidebarOpen = true,
		onToggleSidebar
	}: Props = $props();

	let searchQuery = $state('');
	let searchInputEl = $state<HTMLInputElement | null>(null);

	const isBn = $derived(i18n.locale === 'bn' || i18n.isBangla);
	const isPharmacy = $derived(merchantStore.merchant?.business_type === 'pharmacy');
	const mainNavItems = $derived(
		getMerchantMainNavItems(
			badgeCounts.counts.merchant_orders,
			badgeCounts.counts.merchant_withdrawal,
			merchantStore.merchant?.business_type
		)
	);
	const merchantName = $derived(merchantStore.profile?.name ?? '');

	function handleLogout() {
		merchantStore.reset();
		auth.logout();
		toast.success(t('signed_out_from_merchant_portal'));
		goto('/merchant/login');
	}

	onMount(() => {
		function handleKeyDown(e: KeyboardEvent) {
			if ((e.ctrlKey || e.metaKey) && (e.key === 'k' || e.key === 'K')) {
				e.preventDefault();
				if (!sidebarOpen) {
					onToggleSidebar?.();
					setTimeout(() => searchInputEl?.focus(), 150);
				} else {
					searchInputEl?.focus();
				}
			}
		}

		window.addEventListener('keydown', handleKeyDown);
		businessTypeRegistry.load();
		badgeCounts.fetch();
		badgeCounts.connectWS();
		return () => {
			window.removeEventListener('keydown', handleKeyDown);
			badgeCounts.disconnectWS();
		};
	});
</script>

<aside
	class="hidden lg:flex flex-col bg-white border-r border-slate-200/80 fixed inset-y-0 left-0 z-30 shadow-xs select-none transition-all duration-200 ease-out {sidebarOpen
		? 'w-72'
		: 'w-20'}"
>
	<!-- Brand Header -->
	<div class="h-18 flex items-center {sidebarOpen ? 'justify-between px-5' : 'justify-center px-2'} border-b border-slate-100 shrink-0">
		<a href="/merchant" class="flex items-center gap-3 group min-w-0" title="KAZI MERCHANT">
			<div class="w-10 h-10 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white font-black text-lg shadow-sm shadow-[#5B4DFF]/25 shrink-0">
				<UtensilsCrossed class="w-5 h-5" />
			</div>
			{#if sidebarOpen}
				<div class="min-w-0">
					<div class="font-extrabold text-slate-900 leading-tight flex items-center gap-1.5 text-[15px] tracking-tight">
						<span class="truncate">KAZI MERCHANT</span>
						<span class="text-[9px] uppercase px-1.5 py-0.5 rounded-sm bg-violet-100 text-[#5B4DFF] font-black shrink-0">PRO</span>
					</div>
					<div class="text-[11px] text-slate-400 font-medium mt-0.5 truncate">
						{merchantName || (isPharmacy ? (isBn ? 'ফার্মেসি অর্ডার ও ভল্ট' : 'Pharmacy Orders & Vault') : t('kitchen_order_operations'))}
					</div>
				</div>
			{/if}
		</a>
	</div>

	<!-- Search Input Box -->
	{#if sidebarOpen}
		<div class="px-4 pt-4 pb-2">
			<div class="relative">
				<Search class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
				<input
					bind:this={searchInputEl}
					type="text"
					bind:value={searchQuery}
					placeholder={t('search_tools_or_menu')}
					class="w-full pl-10 pr-14 py-2 bg-slate-50 border border-slate-200/80 rounded-xl text-sm text-slate-800 placeholder:text-slate-400 focus:outline-none focus:ring-1 focus:ring-[#5B4DFF] focus:bg-white transition-all shadow-2xs"
				/>
				<span class="absolute right-2.5 top-1/2 -translate-y-1/2 text-[10px] font-mono text-slate-400 bg-slate-200/70 px-1.5 py-0.5 rounded-md font-semibold">
					Ctrl K
				</span>
			</div>
		</div>
	{:else}
		<div class="px-2.5 pt-3 pb-1 flex justify-center">
			<button
				type="button"
				onclick={() => onToggleSidebar?.()}
				class="w-11 h-11 rounded-xl bg-slate-50 border border-slate-200/80 text-slate-500 hover:text-[#5B4DFF] hover:bg-slate-100 flex items-center justify-center transition-colors cursor-pointer"
				title={t('search_tools')}
				aria-label={t('search')}
			>
				<Search class="w-[18px] h-[18px]" />
			</button>
		</div>
	{/if}

	<!-- Shared Navigation Items -->
	<MerchantSidebarNav
		bind:openSubmenu
		{mainNavItems}
		{searchQuery}
		collapsed={!sidebarOpen}
		onRequestExpand={() => !sidebarOpen && onToggleSidebar?.()}
	/>

	<!-- Role & Account Switchers + Bottom Website View & Logout -->
	{#if sidebarOpen}
		<div class="px-3.5 pt-2.5 pb-2 border-t border-slate-100 space-y-2 shrink-0">
			<RoleSwitcher dropUp />
			<AccountSwitcher dropUp />
			<StoreSwitcher dropUp />
		</div>
		<div class="p-3.5 border-t border-slate-100 flex items-center justify-between text-sm shrink-0">
			<a
				href="/"
				target="_blank"
				class="flex items-center gap-2 text-slate-700 hover:text-[#5B4DFF] px-3 py-2 rounded-xl hover:bg-slate-100 transition-colors font-semibold"
			>
				<Eye class="w-4 h-4" />
				<span>{t('admin_website')}</span>
			</a>

			<button
				type="button"
				onclick={handleLogout}
				class="flex items-center gap-2 text-rose-600 hover:text-rose-700 px-3 py-2 rounded-xl hover:bg-rose-50 transition-colors font-bold cursor-pointer"
			>
				<LogOut class="w-4 h-4" />
				<span>{t('logout')}</span>
			</button>
		</div>
	{:else}
		<div class="p-2.5 border-t border-slate-100 flex flex-col items-center gap-1.5 shrink-0">
			<a
				href="/"
				target="_blank"
				title={t('admin_website')}
				class="w-11 h-11 rounded-xl flex items-center justify-center text-slate-600 hover:text-[#5B4DFF] hover:bg-slate-100 transition-colors"
			>
				<Eye class="w-[18px] h-[18px]" />
			</a>
			<button
				type="button"
				onclick={handleLogout}
				title={t('logout')}
				class="w-11 h-11 rounded-xl flex items-center justify-center text-rose-600 hover:bg-rose-50 transition-colors cursor-pointer"
			>
				<LogOut class="w-[18px] h-[18px]" />
			</button>
		</div>
	{/if}
</aside>
