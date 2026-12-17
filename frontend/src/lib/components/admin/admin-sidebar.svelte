<script lang="ts">
	import { goto } from '$app/navigation';
	import { Flame, Search, Eye, LogOut, PanelLeftOpen } from 'lucide-svelte';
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
	class="hidden lg:flex flex-col bg-white dark:bg-slate-950 border-r border-slate-200/90 dark:border-slate-800 fixed inset-y-0 left-0 z-30 shadow-sm select-none transition-all duration-300 ease-out {sidebarOpen
		? 'w-72'
		: 'w-20'}"
>
	<!-- Brand Header -->
	<div class="h-18 flex items-center {sidebarOpen ? 'justify-between px-5' : 'justify-center px-2'} border-b border-slate-100 dark:border-slate-800/80 shrink-0">
		<a href="/admin" class="flex items-center gap-3 group min-w-0" title={adminBranding.brandName}>
			<div class="w-10 h-10 rounded-2xl bg-gradient-to-tr from-[#5845eb] via-[#7c3aed] to-[#9333ea] p-[1.5px] shadow-md shadow-indigo-600/20 transition-transform group-hover:scale-105 shrink-0">
				<div class="w-full h-full bg-white dark:bg-slate-900 rounded-[14px] overflow-hidden flex items-center justify-center">
					{#if adminBranding.logoUrl}
						<img src={adminBranding.logoUrl} alt={adminBranding.brandName} class="w-full h-full object-cover" />
					{:else}
						<Flame class="w-5 h-5 text-[#5845eb]" />
					{/if}
				</div>
			</div>
			{#if sidebarOpen}
				<div class="min-w-0">
					<div class="font-black text-slate-900 dark:text-white leading-tight flex items-center gap-1.5 text-[16px] tracking-tight">
						<span class="truncate">{adminBranding.brandName}</span>
						<span class="px-1.5 py-0.5 rounded text-[8.5px] font-black uppercase tracking-widest bg-indigo-50 dark:bg-indigo-950/70 text-[#5845eb] dark:text-indigo-300 border border-indigo-200/80 dark:border-indigo-800 shrink-0">PRO</span>
					</div>
					<div class="text-[11px] text-slate-400 font-medium mt-0.5 truncate">
						{adminBranding.subtitle || t('admin_dashboard_title')}
					</div>
				</div>
			{/if}
		</a>
		{#if sidebarOpen && onToggleSidebar}
			<button
				type="button"
				onclick={() => onToggleSidebar?.()}
				class="w-9 h-9 rounded-2xl border border-slate-200/90 dark:border-slate-700 flex items-center justify-center text-slate-800 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 hover:border-slate-300 transition-all shadow-2xs cursor-pointer shrink-0"
				title="Collapse sidebar"
				aria-label="Collapse sidebar"
			>
				<svg class="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
					<polyline points="16 18 22 12 16 6" />
					<polyline points="8 6 2 12 8 18" />
				</svg>
			</button>
		{/if}
	</div>

	<!-- Command Palette Search Trigger -->
	{#if sidebarOpen}
		<div class="px-3.5 pt-3.5 pb-2 border-b border-slate-100/70 dark:border-slate-800/60">
			<button
				type="button"
				onclick={() => onOpenSearch?.()}
				class="w-full flex items-center gap-2.5 px-3.5 py-2.5 bg-slate-50 dark:bg-slate-900 hover:bg-slate-100/80 dark:hover:bg-slate-800 border border-slate-200/90 dark:border-slate-700 hover:border-[#5845eb]/50 rounded-2xl text-left transition-all shadow-2xs cursor-pointer group"
				title="Search (Ctrl+K)"
			>
				<Search class="w-4 h-4 text-slate-400 group-hover:text-[#5845eb] shrink-0 transition-colors" />
				<span class="flex-1 min-w-0 truncate text-xs font-medium text-slate-400 group-hover:text-slate-700 dark:group-hover:text-slate-200">
					Search menu...
				</span>
				<kbd class="shrink-0 text-[10px] font-mono text-slate-400 bg-slate-200/70 dark:bg-slate-800 px-1.5 py-0.5 rounded-md font-semibold">
					Ctrl K
				</kbd>
			</button>
		</div>
	{:else}
		<div class="px-2.5 pt-3 pb-1 flex justify-center">
			<button
				type="button"
				onclick={() => onOpenSearch?.()}
				class="w-12 h-12 rounded-2xl bg-slate-50 dark:bg-slate-900 border border-slate-200/90 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:text-[#5845eb] hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center justify-center transition-colors cursor-pointer"
				title="Search (Ctrl+K)"
				aria-label={t('search')}
			>
				<Search class="w-5 h-5" />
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

	<!-- Bottom Website View & Logout Pill Footer -->
	<div class="p-3 border-t border-slate-100 dark:border-slate-800 bg-white dark:bg-slate-950 shrink-0">
		{#if sidebarOpen}
			<div class="flex items-center gap-2">
				<a
					href="/"
					target="_blank"
					class="flex-1 inline-flex items-center justify-center gap-2 py-2.5 px-3 rounded-full border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-800 dark:text-slate-100 text-xs font-bold transition-all shadow-2xs group"
					title={t('admin_website')}
				>
					<Eye class="w-4 h-4 text-slate-800 dark:text-slate-200 group-hover:scale-105 transition-transform" />
					<span>{t('admin_website')}</span>
				</a>

				<button
					type="button"
					onclick={handleLogout}
					class="flex-1 inline-flex items-center justify-center gap-2 py-2.5 px-3 rounded-full bg-rose-50 dark:bg-rose-950/50 hover:bg-rose-100 dark:hover:bg-rose-950/80 text-rose-600 dark:text-rose-400 text-xs font-bold transition-all border border-rose-100/80 dark:border-rose-900/60 cursor-pointer group"
					title={t('logout')}
				>
					<LogOut class="w-4 h-4 text-rose-600 dark:text-rose-400 group-hover:scale-105 transition-transform" />
					<span>{t('logout')}</span>
				</button>
			</div>
		{:else}
			<div class="flex flex-col items-center gap-2">
				<a
					href="/"
					target="_blank"
					title={t('admin_website')}
					class="w-10 h-10 rounded-full border border-slate-200 dark:border-slate-700 flex items-center justify-center text-slate-700 dark:text-slate-200 hover:text-slate-900 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors shadow-2xs"
				>
					<Eye class="w-4 h-4" />
				</a>
				<button
					type="button"
					onclick={handleLogout}
					title={t('logout')}
					class="w-10 h-10 rounded-full bg-rose-50 dark:bg-rose-950/50 text-rose-600 dark:text-rose-400 hover:bg-rose-100 flex items-center justify-center transition-colors cursor-pointer border border-rose-100/80 dark:border-rose-900/60 shadow-2xs"
				>
					<LogOut class="w-4 h-4" />
				</button>
				{#if onToggleSidebar}
					<button
						type="button"
						onclick={() => onToggleSidebar?.()}
						title="Expand sidebar"
						aria-label="Expand sidebar"
						class="w-10 h-10 rounded-full border border-slate-200 dark:border-slate-700 flex items-center justify-center text-slate-600 dark:text-slate-300 hover:text-slate-900 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors cursor-pointer shadow-2xs"
					>
						<PanelLeftOpen class="w-4 h-4" />
					</button>
				{/if}
			</div>
		{/if}
	</div>
</aside>
