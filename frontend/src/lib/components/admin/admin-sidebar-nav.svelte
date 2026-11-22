<script lang="ts">
	import { page } from '$app/state';
	import { t } from '$lib/i18n/index.svelte.js';
	import {
		type AdminNavItem,
		type AdminSubNavItem,
		isAdminItemActive
	} from './admin-nav';

	interface Props {
		openSubmenu: string | null;
		dashboardSubItems?: AdminSubNavItem[];
		mainNavItems: AdminNavItem[];
		searchQuery?: string;
		collapsed?: boolean;
		onRequestExpand?: () => void;
		onNavigate?: () => void;
	}

	let {
		openSubmenu = $bindable<string | null>(null),
		dashboardSubItems = [],
		mainNavItems,
		searchQuery = '',
		collapsed = false,
		onRequestExpand,
		onNavigate
	}: Props = $props();

	let normalizedQuery = $derived(searchQuery.trim().toLowerCase());

	let filteredMainItems = $derived(
		!normalizedQuery
			? mainNavItems
			: mainNavItems.filter(
					(item) =>
						item.title.toLowerCase().includes(normalizedQuery) ||
						item.submenu?.some((s) => s.title.toLowerCase().includes(normalizedQuery))
				)
	);

	let allNavHrefs = $derived(mainNavItems.map((item) => item.href));

	function handleClick() {
		openSubmenu = null;
		onNavigate?.();
	}
</script>

<nav class="flex-1 {collapsed ? 'px-2.5 py-3' : 'px-4 py-4'} space-y-1.5 overflow-y-auto custom-scrollbar">
	{#each filteredMainItems as item, i}
		{#if item.sectionLabel && !collapsed && i > 0}
			<div class="!mt-4 pt-3 border-t border-slate-100 px-1 pb-1">
				<span class="text-[9px] font-black uppercase tracking-widest text-slate-400">{item.sectionLabel}</span>
			</div>
		{:else if item.sectionLabel && !collapsed && i === 0}
			<div class="px-1 pb-1">
				<span class="text-[9px] font-black uppercase tracking-widest text-slate-400">{item.sectionLabel}</span>
			</div>
		{:else if item.sectionLabel && collapsed && i > 0}
			<div class="!mt-3 mx-auto w-8 border-t border-slate-200/60"></div>
		{/if}

		{@const active = isAdminItemActive(page.url.pathname, item.href, allNavHrefs)}
		<a
			href={item.href}
			onclick={handleClick}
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

			{#if !collapsed}
				{#if item.isLive}
					<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-bold shrink-0 {active ? 'bg-white/20 text-white' : 'bg-emerald-50 border border-emerald-200 text-emerald-700'}">
						<span class="w-1.5 h-1.5 rounded-full {active ? 'bg-white' : 'bg-emerald-500'} animate-pulse"></span>
						{t('live')}
					</span>
				{:else if item.badge}
					<span
						class="min-w-[22px] h-[20px] px-2 rounded-full text-[10px] font-bold inline-flex items-center justify-center shrink-0 {active
							? 'bg-white/20 text-white'
							: item.badgeType === 'count'
								? 'bg-rose-500 text-white'
								: item.badgeType === 'hub'
									? 'bg-[#ECEAFE] text-[#5B4DFF]'
									: 'bg-slate-100 text-slate-600 group-hover:bg-slate-200'}"
					>
						{item.badge}
					</span>
				{/if}
			{/if}
		</a>
	{/each}

	{#if filteredMainItems.length === 0}
		<div class="px-3 py-8 text-center text-xs text-slate-400">
			No menu items found
		</div>
	{/if}
</nav>
