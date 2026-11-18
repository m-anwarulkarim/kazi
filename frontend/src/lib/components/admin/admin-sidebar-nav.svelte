<script lang="ts">
	import { page } from '$app/state';
	import { LayoutDashboard, ChevronDown, ChevronUp } from 'lucide-svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import {
		type AdminNavItem,
		type AdminSubNavItem,
		isAdminDashboardActive,
		isAdminItemActive,
		isAdminSubItemActive
	} from './admin-nav';

	interface Props {
		openSubmenu: string | null;
		dashboardSubItems: AdminSubNavItem[];
		mainNavItems: AdminNavItem[];
		searchQuery?: string;
		collapsed?: boolean;
		onRequestExpand?: () => void;
		onNavigate?: () => void;
	}

	let {
		openSubmenu = $bindable<string | null>(null),
		dashboardSubItems,
		mainNavItems,
		searchQuery = '',
		collapsed = false,
		onRequestExpand,
		onNavigate
	}: Props = $props();

	let normalizedQuery = $derived(searchQuery.trim().toLowerCase());

	let showDashboard = $derived(
		!normalizedQuery ||
			t('admin_nav_dashboard').toLowerCase().includes(normalizedQuery) ||
			dashboardSubItems.some((s) => s.title.toLowerCase().includes(normalizedQuery))
	);

	let filteredMainItems = $derived(
		!normalizedQuery
			? mainNavItems
			: mainNavItems.filter(
					(item) =>
						item.title.toLowerCase().includes(normalizedQuery) ||
						item.submenu?.some((s) => s.title.toLowerCase().includes(normalizedQuery))
				)
	);

	function toggleSubmenu(key: string) {
		if (collapsed) {
			openSubmenu = key;
			onRequestExpand?.();
			return;
		}
		openSubmenu = openSubmenu === key ? null : key;
	}

	function handleNonSubmenuClick() {
		openSubmenu = null;
		onNavigate?.();
	}

	function handleSubItemClick(parentKey: string) {
		openSubmenu = parentKey;
		onNavigate?.();
	}
</script>

<nav class="flex-1 {collapsed ? 'px-2.5 py-3' : 'px-4 py-4'} space-y-1.5 overflow-y-auto custom-scrollbar">
	<!-- 1. Dashboard Accordion Group -->
	{#if showDashboard}
		{@const dashActive = isAdminDashboardActive(page.url.pathname)}
		{@const dashOpen = !collapsed && (openSubmenu === 'dashboard' || Boolean(normalizedQuery))}
		<div>
			<button
				type="button"
				onclick={() => toggleSubmenu('dashboard')}
				title={t('admin_nav_dashboard')}
				class="{collapsed
					? 'w-11 h-11 mx-auto justify-center px-0'
					: 'w-full justify-between px-3.5 py-2.5'} flex items-center rounded-xl text-sm transition-all cursor-pointer group {dashActive
					? 'bg-[#5B4DFF] text-white shadow-sm shadow-[#5B4DFF]/25 font-bold'
					: 'text-slate-700 hover:text-slate-900 hover:bg-slate-100/80 font-semibold'}"
			>
				<div class="flex items-center {collapsed ? 'justify-center' : 'gap-3 min-w-0'}">
					<LayoutDashboard
						class="w-[18px] h-[18px] stroke-[2] shrink-0 {dashActive
							? 'text-white'
							: 'text-slate-500 group-hover:text-slate-800'}"
					/>
					{#if !collapsed}
						<span class="truncate tracking-tight">{t('admin_nav_dashboard')}</span>
					{/if}
				</div>
				{#if !collapsed}
					<div class="transition-transform duration-200 shrink-0">
						{#if dashOpen}
							<ChevronUp class="w-4 h-4 {dashActive ? 'text-white/80' : 'text-slate-400'} stroke-[2]" />
						{:else}
							<ChevronDown class="w-4 h-4 {dashActive ? 'text-white/80' : 'text-slate-400'} stroke-[2]" />
						{/if}
					</div>
				{/if}
			</button>

			{#if dashOpen}
				<div class="mt-1 ml-4 pl-3 border-l-2 border-slate-200/80 space-y-1 py-1 animate-in fade-in slide-in-from-top-1 duration-150">
					{#each dashboardSubItems as sub}
						{@const active = isAdminSubItemActive(page.url.pathname, sub.href)}
						<a
							href={sub.href}
							onclick={() => handleSubItemClick('dashboard')}
							class="flex items-center justify-between px-3 py-2 rounded-xl text-[13px] font-semibold transition-all group {active
								? 'text-[#5B4DFF] font-bold bg-violet-50/90'
								: 'text-slate-600 hover:text-slate-900 hover:bg-slate-100/60'}"
						>
							<div class="flex items-center gap-2.5 min-w-0">
								<span class="w-1.5 h-1.5 rounded-full shrink-0 {active ? 'bg-[#5B4DFF]' : 'bg-slate-300 group-hover:bg-slate-400'}"></span>
								<span class="truncate">{sub.title}</span>
							</div>

							{#if sub.isLive}
								<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-emerald-50 border border-emerald-200 text-emerald-700 text-[10px] font-bold shrink-0">
									<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
									{t('live')}
								</span>
							{:else if sub.badge}
								<span class="min-w-[20px] h-[20px] px-1.5 rounded-full text-[10px] font-bold bg-slate-100 text-slate-600 inline-flex items-center justify-center shrink-0">
									{sub.badge}
								</span>
							{/if}
						</a>
					{/each}
				</div>
			{/if}
		</div>
	{/if}

	<!-- 2. Primary Menu Items -->
	{#each filteredMainItems as item}
		{@const active = isAdminItemActive(page.url.pathname, item.href)}
		{#if item.submenu}
			{@const isOpen = !collapsed && (openSubmenu === item.href || Boolean(normalizedQuery))}
			<div>
				<button
					type="button"
					onclick={() => toggleSubmenu(item.href)}
					title={item.title}
					class="{collapsed
						? 'w-11 h-11 mx-auto justify-center px-0'
						: 'w-full justify-between px-3.5 py-2.5'} flex items-center rounded-xl text-sm transition-all cursor-pointer group {active
						? 'bg-[#5B4DFF] text-white shadow-sm shadow-[#5B4DFF]/25 font-bold'
						: 'text-slate-700 hover:text-slate-900 hover:bg-slate-100/80 font-semibold'}"
				>
					<div class="flex items-center {collapsed ? 'justify-center' : 'gap-3 min-w-0'}">
						<item.icon
							class="w-[18px] h-[18px] stroke-[2] shrink-0 {active
								? 'text-white'
								: 'text-slate-500 group-hover:text-slate-800'}"
						/>
						{#if !collapsed}
							<span class="truncate tracking-tight">{item.title}</span>
						{/if}
					</div>

					{#if !collapsed}
						<div class="flex items-center gap-2 shrink-0">
							{#if isOpen}
								<ChevronUp class="w-4 h-4 {active ? 'text-white/80' : 'text-slate-400'} stroke-[2]" />
							{:else}
								<ChevronDown class="w-4 h-4 {active ? 'text-white/80' : 'text-slate-400'} stroke-[2]" />
							{/if}
						</div>
					{/if}
				</button>

				{#if isOpen}
					<div class="mt-1 ml-4 pl-3 border-l-2 border-slate-200/80 space-y-1 py-1 animate-in fade-in slide-in-from-top-1 duration-150">
						{#each item.submenu as sub}
							{@const isSubActive =
								page.url.pathname === sub.href ||
								(sub.href === '/admin/customization' && page.url.pathname.startsWith('/admin/customization'))}
							<a
								href={sub.href}
								onclick={() => handleSubItemClick(item.href)}
								class="flex items-center justify-between px-3 py-2 rounded-xl text-[13px] font-semibold transition-all group {isSubActive
									? 'text-[#5B4DFF] font-bold bg-violet-50/90'
									: 'text-slate-600 hover:text-slate-900 hover:bg-slate-100/60'}"
							>
								<div class="flex items-center gap-2.5 min-w-0">
									<span class="w-1.5 h-1.5 rounded-full shrink-0 {isSubActive ? 'bg-[#5B4DFF]' : 'bg-slate-300 group-hover:bg-slate-400'}"></span>
									<span class="truncate">{sub.title}</span>
								</div>
							</a>
						{/each}
					</div>
				{/if}
			</div>
		{:else}
			<a
				href={item.href}
				onclick={handleNonSubmenuClick}
				title={item.title}
				class="{collapsed
					? 'w-11 h-11 mx-auto justify-center px-0'
					: 'w-full justify-between px-3.5 py-2.5'} flex items-center rounded-xl text-sm transition-all group {active
					? 'bg-[#5B4DFF] text-white shadow-sm shadow-[#5B4DFF]/25 font-bold'
					: 'text-slate-700 hover:text-slate-900 hover:bg-slate-100/80 font-semibold'}"
			>
				<div class="flex items-center {collapsed ? 'justify-center' : 'gap-3 min-w-0'}">
					<item.icon
						class="w-[18px] h-[18px] stroke-[2] shrink-0 {active
							? 'text-white'
							: 'text-slate-500 group-hover:text-slate-800'}"
					/>
					{#if !collapsed}
						<span class="truncate tracking-tight">{item.title}</span>
					{/if}
				</div>

				{#if !collapsed && item.badge}
					<span
						class="min-w-[22px] h-[20px] px-2 rounded-full text-[10px] font-bold inline-flex items-center justify-center shrink-0 {active
							? 'bg-white/20 text-white'
							: item.badgeType === 'hub'
								? 'bg-[#ECEAFE] text-[#5B4DFF]'
								: 'bg-slate-100 text-slate-600 group-hover:bg-slate-200'}"
					>
						{item.badge}
					</span>
				{/if}
			</a>
		{/if}
	{/each}
</nav>
