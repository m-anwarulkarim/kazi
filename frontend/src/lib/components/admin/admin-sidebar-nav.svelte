<script lang="ts">
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { ChevronDown } from 'lucide-svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { presence, normalizePresenceRoute } from '$lib/stores/presence.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { getAdminPermissionForPath } from '$lib/rbac/admin-permissions';
	import PresenceAvatars from '$lib/components/shared/PresenceAvatars.svelte';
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

	let permittedMainItems = $derived.by(() => {
		const out: AdminNavItem[] = [];
		for (const item of mainNavItems) {
			if (item.submenu?.length) {
				const allowedSubs = item.submenu.filter((sub) =>
					auth.hasPermission(getAdminPermissionForPath(sub.href))
				);
				if (allowedSubs.length > 0) {
					out.push({ ...item, submenu: allowedSubs });
				}
			} else if (auth.hasPermission(getAdminPermissionForPath(item.href))) {
				out.push(item);
			}
		}
		return out;
	});

	let filteredMainItems = $derived(
		!normalizedQuery
			? permittedMainItems
			: permittedMainItems.filter(
					(item) =>
						item.title.toLowerCase().includes(normalizedQuery) ||
						item.submenu?.some((s) => s.title.toLowerCase().includes(normalizedQuery))
				)
	);

	let allNavHrefs = $derived(
		mainNavItems.flatMap((item) => [
			item.href,
			...(item.submenu?.map((s) => s.href) ?? [])
		])
	);

	let routeTitles = $derived.by(() => {
		const map: Record<string, string> = {};
		for (const item of mainNavItems) {
			if (item.href) map[normalizePresenceRoute(item.href).routeKey] = item.title;
			for (const sub of item.submenu ?? []) {
				if (sub.href) map[normalizePresenceRoute(sub.href).routeKey] = sub.title;
			}
		}
		return map;
	});

	function hasActiveSubitem(item: AdminNavItem): boolean {
		if (!item.submenu?.length) return false;
		return item.submenu.some((sub) => isAdminItemActive(page.url.pathname, sub.href, allNavHrefs));
	}

	// Sync open submenu automatically when route changes:
	// keep the matching parent group open if navigating to one of its children,
	// otherwise close any open submenu.
	let lastPathname = '';
	$effect(() => {
		const currentPath = page.url.pathname;
		if (currentPath === lastPathname) return;
		lastPathname = currentPath;
		const activeGroup = mainNavItems.find(
			(item) => item.hasSubmenu && item.submenu?.length && hasActiveSubitem(item)
		);
		openSubmenu = activeGroup ? activeGroup.href : null;
	});

	function isGroupExpanded(item: AdminNavItem): boolean {
		if (collapsed) return false;
		if (normalizedQuery) return true;
		return openSubmenu === item.href;
	}

	function toggleGroup(item: AdminNavItem) {
		const firstHref = item.submenu?.[0]?.href;
		if (collapsed) {
			onRequestExpand?.();
			openSubmenu = item.href;
			if (firstHref && !hasActiveSubitem(item)) {
				goto(firstHref);
				onNavigate?.();
			}
			return;
		}
		if (openSubmenu === item.href) {
			openSubmenu = null;
			return;
		}
		openSubmenu = item.href;
		if (firstHref && !hasActiveSubitem(item)) {
			goto(firstHref);
			onNavigate?.();
		}
	}

	function visibleSubitems(item: AdminNavItem): AdminSubNavItem[] {
		const list = item.submenu ?? [];
		if (!normalizedQuery) return list;
		if (item.title.toLowerCase().includes(normalizedQuery)) return list;
		return list.filter((s) => s.title.toLowerCase().includes(normalizedQuery));
	}

	function handleSubitemClick(parentHref: string) {
		openSubmenu = parentHref;
		onNavigate?.();
	}

	function handleRootLinkClick() {
		openSubmenu = null;
		onNavigate?.();
	}
</script>

<nav class="flex-1 {collapsed ? 'px-2.5 py-3' : 'px-4 py-4'} space-y-1.5 overflow-y-auto custom-scrollbar">
	{#each filteredMainItems as item, i (item.href)}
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

		{#if item.hasSubmenu && item.submenu?.length}
			{@const groupActive = hasActiveSubitem(item)}
			{@const expanded = isGroupExpanded(item)}
			{@const childHrefs = item.submenu.map((s) => s.href)}
			{@const groupUsers = presence.othersInRoutes(childHrefs)}
			<div class="space-y-1">
				<button
					type="button"
					onclick={() => toggleGroup(item)}
					title={item.title}
					aria-expanded={expanded}
					class="{collapsed
						? 'w-11 h-11 mx-auto justify-center px-0'
						: 'w-full justify-between px-3.5 py-2.5'} flex items-center rounded-xl text-sm transition-all group cursor-pointer {groupActive
						? 'bg-[#F5F3FF] text-[#312E81] border border-[#DDD6FE]/80 font-extrabold'
						: expanded
							? 'bg-slate-50 text-slate-900 font-bold'
							: 'text-slate-700 hover:text-slate-900 hover:bg-slate-100/80 font-semibold'}"
				>
					<div class="flex items-center {collapsed ? 'justify-center' : 'gap-3 min-w-0'}">
						<item.icon
							class="w-[18px] h-[18px] stroke-[2] shrink-0 {groupActive
								? 'text-[#5B4DFF]'
								: 'text-slate-500 group-hover:text-slate-800'}"
						/>
						{#if !collapsed}
							<span class="truncate tracking-tight">{item.title}</span>
						{/if}
					</div>

					{#if !collapsed}
						<div class="flex items-center gap-1.5 shrink-0">
							{#if !expanded && groupUsers.length > 0}
								<PresenceAvatars users={groupUsers} size="xs" max={2} {routeTitles} />
							{/if}
							{#if item.badge}
								<span
									class="min-w-[20px] h-[18px] px-1.5 rounded-full text-[10px] font-bold inline-flex items-center justify-center {item.badgeType === 'count'
										? 'bg-rose-500 text-white'
										: item.badgeType === 'hub'
											? 'bg-[#ECEAFE] text-[#5B4DFF]'
											: 'bg-slate-100 text-slate-600'}"
								>
									{item.badge}
								</span>
							{/if}
							<ChevronDown
								class="w-4 h-4 transition-transform duration-200 {groupActive ? 'text-[#5B4DFF]' : 'text-slate-400'} {expanded ? 'rotate-180' : ''}"
							/>
						</div>
					{/if}
				</button>

				{#if expanded}
					<div class="ml-5 pl-3 border-l-2 border-slate-200/80 space-y-0.5 py-0.5">
						{#each visibleSubitems(item) as sub (sub.href)}
							{@const subActive = isAdminItemActive(page.url.pathname, sub.href, allNavHrefs)}
							<a
								href={sub.href}
								onclick={() => handleSubitemClick(item.href)}
								title={sub.title}
								class="w-full flex items-center justify-between gap-2 px-2.5 py-2 rounded-lg text-xs transition-all group/sub {subActive
									? 'bg-[#5B4DFF] text-white font-bold shadow-xs shadow-[#5B4DFF]/25'
									: 'text-slate-600 hover:text-slate-900 hover:bg-slate-100/80 font-semibold'}"
							>
								<div class="flex items-center gap-2.5 min-w-0">
									{#if sub.icon}
										{@const SubIcon = sub.icon}
										<SubIcon
											class="w-3.5 h-3.5 stroke-[2] shrink-0 {subActive
												? 'text-white'
												: 'text-slate-400 group-hover/sub:text-slate-700'}"
										/>
									{/if}
									<span class="truncate">{sub.title}</span>
								</div>
								<div class="flex items-center gap-1.5 shrink-0">
									<PresenceAvatars users={presence.othersOnRoute(sub.href)} size="xs" max={2} {routeTitles} />
									{#if sub.isLive}
										<span
											class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-full text-[9px] font-bold shrink-0 {subActive
												? 'bg-white/20 text-white'
												: 'bg-emerald-50 border border-emerald-200 text-emerald-700'}"
										>
											<span class="w-1.5 h-1.5 rounded-full {subActive ? 'bg-white' : 'bg-emerald-500'} animate-pulse"></span>
											{t('live')}
										</span>
									{:else if sub.badge}
										<span
											class="min-w-[20px] h-[18px] px-1.5 rounded-full text-[9.5px] font-bold inline-flex items-center justify-center shrink-0 {subActive
												? 'bg-white/20 text-white'
												: sub.badgeType === 'count'
													? 'bg-rose-500 text-white'
													: sub.badgeType === 'hub'
														? 'bg-[#ECEAFE] text-[#5B4DFF]'
														: 'bg-slate-100 text-slate-600'}"
										>
											{sub.badge}
										</span>
									{/if}
								</div>
							</a>
						{/each}
					</div>
				{/if}
			</div>
		{:else}
			{@const active = isAdminItemActive(page.url.pathname, item.href, allNavHrefs)}
			<a
				href={item.href}
				onclick={handleRootLinkClick}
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
					<div class="flex items-center gap-1.5 shrink-0">
						<PresenceAvatars users={presence.othersOnRoute(item.href)} size="xs" max={2} {routeTitles} />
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
					</div>
				{/if}
			</a>
		{/if}
	{/each}

	{#if filteredMainItems.length === 0}
		<div class="px-3 py-8 text-center text-xs text-slate-400">
			No menu items found
		</div>
	{/if}
</nav>
