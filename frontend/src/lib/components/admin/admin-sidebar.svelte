<script lang="ts">
	import { goto } from '$app/navigation';
	import { Flame, Search, Eye, LogOut } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { auth } from '$lib/stores/auth.svelte';
	import { adminBranding } from '$lib/stores/admin-branding.svelte';
	import { t, i18n } from '$lib/i18n/index.svelte.js';
	import AdminSidebarNav from './admin-sidebar-nav.svelte';
	import type { AdminNavItem, AdminSubNavItem } from './admin-nav';

	interface Props {
		openSubmenu: string | null;
		sidebarOpen?: boolean;
		onToggleSidebar?: () => void;
		onOpenSearch?: () => void;
		dashboardSubItems: AdminSubNavItem[];
		mainNavItems: AdminNavItem[];
	}

	let {
		openSubmenu = $bindable<string | null>(null),
		sidebarOpen = true,
		onToggleSidebar,
		onOpenSearch,
		dashboardSubItems,
		mainNavItems
	}: Props = $props();

	let searchQuery = $state('');

	function handleLogout() {
		auth.logout();
		toast.success(t('signed_out_from_admin_panel'));
		goto('/admin/login');
	}
</script>

<aside
	class="hidden lg:flex flex-col bg-white border-r border-slate-200/80 fixed inset-y-0 left-0 z-30 shadow-xs select-none transition-all duration-200 ease-out {sidebarOpen
		? 'w-72'
		: 'w-20'}"
>
	<!-- Brand Header -->
	<div class="h-18 flex items-center {sidebarOpen ? 'justify-between px-5' : 'justify-center px-2'} border-b border-slate-100 shrink-0">
		<a href="/admin" class="flex items-center gap-3 group min-w-0" title={adminBranding.brandName}>
			<div class="w-10 h-10 rounded-2xl overflow-hidden bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white font-black text-lg shadow-sm shadow-[#5B4DFF]/25 shrink-0">
				{#if adminBranding.logoUrl}
					<img src={adminBranding.logoUrl} alt={adminBranding.brandName} class="w-full h-full object-cover" />
				{:else}
					<Flame class="w-5 h-5" />
				{/if}
			</div>
			{#if sidebarOpen}
				<div class="min-w-0">
					<div class="font-extrabold text-slate-900 leading-tight flex items-center gap-1.5 text-[15px] tracking-tight">
						<span class="truncate">{adminBranding.brandName}</span>
						<span class="text-[9px] uppercase px-1.5 py-0.5 rounded-sm bg-violet-100 text-[#5B4DFF] font-black shrink-0">PRO</span>
					</div>
					<div class="text-[11px] text-slate-400 font-medium mt-0.5 truncate">
						{adminBranding.subtitle || t('admin_dashboard_title')}
					</div>
				</div>
			{/if}
		</a>
	</div>

	<!-- Command Palette Search Trigger -->
	{#if sidebarOpen}
		<div class="px-4 pt-4 pb-2">
			<button
				type="button"
				onclick={() => onOpenSearch?.()}
				class="w-full flex items-center gap-2.5 px-3 py-2 bg-slate-50 hover:bg-slate-100/90 border border-slate-200/80 hover:border-[#5B4DFF]/40 rounded-xl text-left transition-all shadow-2xs cursor-pointer group"
				title="Search (Ctrl+K)"
			>
				<Search class="w-4 h-4 text-slate-400 group-hover:text-[#5B4DFF] shrink-0 transition-colors" />
				<span class="flex-1 min-w-0 truncate text-xs font-medium text-slate-400 group-hover:text-slate-600">
					Search...
				</span>
				<kbd class="shrink-0 text-[10px] font-mono text-slate-400 bg-slate-200/70 px-1.5 py-0.5 rounded-md font-semibold">
					Ctrl K
				</kbd>
			</button>
		</div>
	{:else}
		<div class="px-2.5 pt-3 pb-1 flex justify-center">
			<button
				type="button"
				onclick={() => onOpenSearch?.()}
				class="w-11 h-11 rounded-xl bg-slate-50 border border-slate-200/80 text-slate-500 hover:text-[#5B4DFF] hover:bg-slate-100 flex items-center justify-center transition-colors cursor-pointer"
				title="Search (Ctrl+K)"
				aria-label={t('search')}
			>
				<Search class="w-[18px] h-[18px]" />
			</button>
		</div>
	{/if}

	<!-- Shared Accordion Navigation -->
	<AdminSidebarNav
		bind:openSubmenu
		{dashboardSubItems}
		{mainNavItems}
		{searchQuery}
		collapsed={!sidebarOpen}
		onRequestExpand={() => !sidebarOpen && onToggleSidebar?.()}
	/>

	<!-- Bottom Website View & Logout -->
	{#if sidebarOpen}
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
