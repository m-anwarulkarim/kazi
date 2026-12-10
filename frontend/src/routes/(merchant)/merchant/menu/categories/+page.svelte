<script lang="ts">
	import { formatNumber, t } from '$lib/i18n/index.svelte.js';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu/index.js';
	import * as AlertDialog from '$lib/components/ui/alert-dialog/index.js';
	import {
		collectParentIds,
		countNodes,
		indentFor,
		moveWithinSiblings
	} from '$lib/utils/category-tree';
	import { toast } from 'svelte-sonner';
	import {
		Layers,
		Plus,
		RotateCw,
		Pencil,
		Trash2,
		MoreVertical,
		Search,
		Package,
		ChevronRight,
		ChevronDown,
		CornerDownRight,
		FolderPlus,
		FolderTree,
		GitBranch,
		Lock,
		ShieldCheck,
		Globe,
		ArrowUp,
		ArrowDown,
		ChevronsUpDown,
		ChevronsDownUp,
		X,
		AlertTriangle
	} from 'lucide-svelte';
	import { merchantStore } from '../../_lib/merchant.svelte';
	import MenuTabs from '../../_components/MenuTabs.svelte';
	import {
		fetchMenu,
		fetchCategoryTree,
		fetchCategoryPolicy,
		isMerchantCategoryProtected,
		DEFAULT_MERCHANT_CATEGORY_POLICY,
		UNCATEGORIZED_ID,
		type MenuCategory,
		type CategoryTreeItem,
		type MerchantCategoryPolicy
	} from '../../_lib/menu';

	let categories = $state<MenuCategory[]>([]);
	let categoryTree = $state<CategoryTreeItem[]>([]);
	let policy = $state<MerchantCategoryPolicy>({ ...DEFAULT_MERCHANT_CATEGORY_POLICY });
	let terminology = $derived(merchantStore.terminology);
	let itemPluralLower = $derived(terminology.itemPlural.toLowerCase());
	let itemSingularShort = $derived(terminology.itemSingular.includes('/') ? 'Item' : terminology.itemSingular);
	let loading = $state(true);
	let deletingId = $state<string | null>(null);
	let reorderingId = $state<string | null>(null);
	let deleteTarget = $state<FlatRow | null>(null);
	let searchQuery = $state('');
	let expandedIds = $state<Set<string>>(new Set());
	let didInitialExpand = $state(false);

	interface FlatRow {
		node: CategoryTreeItem;
		cat: MenuCategory;
		depth: number;
		hasChildren: boolean;
		childCount: number;
		isExpanded: boolean;
		itemCount: number;
		siblings: CategoryTreeItem[];
		siblingIndex: number;
		isProtected: boolean;
	}

	const itemCountMap = $derived.by(() => {
		const map = new Map<string, number>();
		for (const cat of categories) {
			map.set(cat.id, cat.items.length);
		}
		return map;
	});

	const categoryMap = $derived.by(() => {
		const map = new Map<string, MenuCategory>();
		for (const cat of categories) map.set(cat.id, cat);
		return map;
	});

	function flattenMenuTree(
		tree: CategoryTreeItem[],
		depth: number,
		expanded: Set<string>,
		forceOpen: boolean,
		catMap: Map<string, MenuCategory>,
		countMap: Map<string, number>,
		pol: MerchantCategoryPolicy
	): FlatRow[] {
		const rows: FlatRow[] = [];
		const ordered = [...tree].sort(
			(a, b) => (a.sort_order ?? 0) - (b.sort_order ?? 0) || a.name.localeCompare(b.name)
		);
		ordered.forEach((node, idx) => {
			const existing = catMap.get(node.id);
			const cat: MenuCategory = {
				id: node.id,
				restaurant_id: node.merchant_id,
				parent_id: node.parent_id ?? null,
				name: node.name,
				name_bn: node.name_bn || existing?.name_bn || '',
				slug: node.slug,
				icon_url: node.icon_url || existing?.icon_url || '',
				sort_order: node.sort_order ?? 0,
				is_active: node.is_active ?? true,
				created_by_role: node.created_by_role,
				is_locked_by_admin: node.is_locked_by_admin ?? false,
				master_category_id: node.master_category_id ?? null,
				allow_merchant_subcategories: node.allow_merchant_subcategories ?? true,
				items: existing?.items ?? []
			};
			const children = node.children ?? [];
			const hasChildren = children.length > 0;
			const isExpanded = hasChildren && (forceOpen || expanded.has(node.id));
			const isProtected = isMerchantCategoryProtected(node, pol);
			rows.push({
				node,
				cat,
				depth,
				hasChildren,
				childCount: countNodes(children),
				isExpanded,
				itemCount: countMap.get(node.id) ?? 0,
				siblings: ordered,
				siblingIndex: idx,
				isProtected
			});
			if (isExpanded) {
				rows.push(
					...flattenMenuTree(children, depth + 1, expanded, forceOpen, catMap, countMap, pol)
				);
			}
		});
		return rows;
	}

	function filterTree(items: CategoryTreeItem[], q: string): CategoryTreeItem[] {
		if (!q) return items;
		const result: CategoryTreeItem[] = [];
		for (const item of items) {
			const filteredChildren = filterTree(item.children ?? [], q);
			const matches =
				item.name.toLowerCase().includes(q) ||
				(item.name_bn?.toLowerCase().includes(q) ?? false);
			if (filteredChildren.length > 0 || matches) {
				result.push({ ...item, children: filteredChildren });
			}
		}
		return result;
	}

	let isSearching = $derived(searchQuery.trim().length > 0);

	let filteredTree = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return filterTree(categoryTree, q);
	});

	let flatRows = $derived(
		flattenMenuTree(
			filteredTree,
			0,
			expandedIds,
			isSearching,
			categoryMap,
			itemCountMap,
			policy
		)
	);

	let uncategorized = $derived(categories.find((c) => c.id === UNCATEGORIZED_ID));

	let totalCount = $derived(countNodes(categoryTree));
	let rootCount = $derived(categoryTree.length);
	let subCount = $derived(Math.max(0, totalCount - rootCount));
	let totalDishes = $derived(
		categories.reduce((acc, c) => acc + (c.items?.length ?? 0), 0)
	);
	let parentIds = $derived(collectParentIds(categoryTree));

	let canShowTopCreateButton = $derived(
		policy.effective_mode !== 'read_only' &&
			(policy.can_create_root || (policy.can_create_subcategory && rootCount > 0))
	);

	function toggleExpand(id: string) {
		const next = new Set(expandedIds);
		if (next.has(id)) next.delete(id);
		else next.add(id);
		expandedIds = next;
	}

	function expandAll() {
		expandedIds = new Set(parentIds);
	}

	function collapseAll() {
		expandedIds = new Set();
	}

	async function loadCategories() {
		loading = true;
		const [data, tree, pol] = await Promise.all([
			fetchMenu(),
			fetchCategoryTree(),
			fetchCategoryPolicy()
		]);
		if (data) {
			categories = data;
		} else {
			toast.error(t('p4_toast_27f44e33'));
		}
		if (tree) {
			categoryTree = tree;
			if (!didInitialExpand) {
				expandedIds = collectParentIds(tree);
				didInitialExpand = true;
			}
		}
		policy = pol;
		loading = false;
	}

	async function moveRow(row: FlatRow, delta: -1 | 1) {
		if (!policy.allow_reorder || row.isProtected) return;
		const nextOrder = moveWithinSiblings(row.siblings, row.node.id, delta);
		if (!nextOrder) return;

		reorderingId = row.node.id;
		try {
			const res = await api.put('/restaurants/my/categories/reorder', {
				items: nextOrder
			});
			if (res.success) {
				toast.success('Category order updated');
				await loadCategories();
			} else {
				toast.error(res.error || 'Could not update order');
			}
		} catch {
			toast.error('Network error — please try again');
		} finally {
			reorderingId = null;
		}
	}

	async function toggleActive(row: FlatRow) {
		if (row.isProtected) return;
		try {
			const nextActive = !row.cat.is_active;
			const res = await api.put(`/restaurants/my/categories/${row.cat.id}`, {
				is_active: nextActive
			});
			if (res.success) {
				toast.success(nextActive ? 'Category activated' : 'Category deactivated');
				await loadCategories();
			} else {
				toast.error(res.error || 'Failed to update status');
			}
		} catch {
			toast.error(t('p4_toast_9f10adc3'));
		}
	}

	async function confirmDeleteCategory() {
		if (!deleteTarget) return;
		const cat = deleteTarget.cat;
		deletingId = cat.id;
		try {
			const res = await api.delete(`/restaurants/my/categories/${cat.id}`);
			if (res.success) {
				toast.success(`"${cat.name}" deleted`);
				deleteTarget = null;
				await loadCategories();
			} else {
				toast.error(res.error || 'Could not delete category');
			}
		} catch {
			toast.error(t('p4_toast_9f10adc3'));
		} finally {
			deletingId = null;
		}
	}

	onMount(loadCategories);

	const th =
		'px-4 py-3 text-left text-[11px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400 bg-slate-50 dark:bg-slate-800/80 first:rounded-l-xl last:rounded-r-xl whitespace-nowrap';
	const td =
		'px-4 py-3 align-middle bg-white dark:bg-slate-900 border-y border-slate-200/80 dark:border-slate-800 first:border-l first:rounded-l-2xl last:border-r last:rounded-r-2xl transition-colors';
</script>

<div class="space-y-5">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div>
			<h1
				class="text-xl sm:text-2xl font-black text-slate-900 dark:text-slate-100 tracking-tight flex items-center gap-2"
			>
				<FolderTree class="w-6 h-6 text-[#5B4DFF]" />
				<span>{terminology.categoriesTitle} & Subcategories</span>
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
				Organize your {terminology.storeLabel.toLowerCase()} catalog neatly with a root and subcategory tree
			</p>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			{#if canShowTopCreateButton}
				<Button
					size="sm"
					onclick={() =>
						goto(
							policy.can_create_root
								? '/merchant/menu/categories/new'
								: `/merchant/menu/categories/new?parent=${categoryTree[0]?.id || ''}`
						)}
					class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-9 gap-1.5 text-xs font-bold cursor-pointer shadow-xs shadow-[#5B4DFF]/25"
				>
					<Plus class="w-4 h-4" />
					<span>{policy.can_create_root ? 'New Category' : 'New Subcategory'}</span>
				</Button>
			{/if}
			<Button
				variant="outline"
				size="sm"
				class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 h-9 gap-1.5 cursor-pointer"
				onclick={loadCategories}
				disabled={loading}
			>
				<RotateCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-[#5B4DFF]' : ''}" />
				<span class="text-xs">Refresh</span>
			</Button>
		</div>
	</div>

	<MenuTabs />

	<!-- Policy Governance Notice (Shown cleanly when restricted) -->
	{#if !loading && policy.effective_mode === 'subcategories_only'}
		<div
			class="rounded-2xl border border-indigo-200/80 dark:border-indigo-500/30 bg-gradient-to-r from-indigo-50/90 to-violet-50/70 dark:from-indigo-500/10 dark:to-violet-500/10 p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
		>
			<div class="flex items-start gap-3">
				<div
					class="w-9 h-9 rounded-xl bg-[#5B4DFF]/10 dark:bg-indigo-500/20 text-[#5B4DFF] dark:text-indigo-300 flex items-center justify-center shrink-0 mt-0.5"
				>
					<ShieldCheck class="w-5 h-5" />
				</div>
				<div class="text-xs leading-relaxed">
					<div class="flex items-center gap-2 flex-wrap">
						<span class="font-extrabold text-slate-900 dark:text-slate-100 text-sm">
							Root Categories Admin-Managed • Subcategories Open
						</span>
						<Badge
							variant="outline"
							class="border-indigo-300 dark:border-indigo-500/40 bg-white/80 dark:bg-slate-900/60 text-[#5B4DFF] dark:text-indigo-300 text-[10px] font-bold"
						>
							Subcategory Mode
						</Badge>
					</div>
					<p class="text-slate-600 dark:text-slate-300 mt-0.5">
						{#if rootCount > 0}
							Click the <strong>"+ Sub"</strong> button next to any root category to create, edit, and reorder your own subcategories.
						{:else}
							The admin has not added root categories for this store yet. Once root categories are pushed, you can add subcategories under them.
						{/if}
					</p>
				</div>
			</div>
		</div>
	{:else if !loading && policy.effective_mode === 'read_only'}
		<div
			class="rounded-2xl border border-amber-200/90 dark:border-amber-500/30 bg-amber-50/80 dark:bg-amber-500/10 p-4 flex items-start gap-3"
		>
			<div
				class="w-9 h-9 rounded-xl bg-amber-500/15 text-amber-700 dark:text-amber-300 flex items-center justify-center shrink-0 mt-0.5"
			>
				<Lock class="w-4 h-4" />
			</div>
			<div class="text-xs leading-relaxed">
				<p class="font-extrabold text-amber-950 dark:text-amber-100 text-sm">
					Category structure is admin-controlled (View-only mode)
				</p>
				<p class="text-amber-800/90 dark:text-amber-200/90 mt-0.5">
					Creating or editing categories is currently disabled, but you can still add new items directly using the <strong>"+ {itemSingularShort}"</strong> button next to any category.
				</p>
			</div>
		</div>
	{/if}

	<!-- KPI Strip -->
	{#if !loading && totalCount > 0}
		<div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
			<div
				class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-3.5 flex items-center gap-3 shadow-2xs"
			>
				<div class="w-9 h-9 rounded-xl bg-violet-50 dark:bg-violet-500/15 text-[#5B4DFF] flex items-center justify-center shrink-0">
					<Layers class="w-4 h-4" />
				</div>
				<div>
					<p class="text-[11px] font-bold text-slate-500 dark:text-slate-400">Total Categories</p>
					<p class="text-lg font-black text-slate-900 dark:text-slate-100">{formatNumber(totalCount)}</p>
				</div>
			</div>

			<div
				class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-3.5 flex items-center gap-3 shadow-2xs"
			>
				<div class="w-9 h-9 rounded-xl bg-indigo-50 dark:bg-indigo-500/15 text-indigo-600 dark:text-indigo-400 flex items-center justify-center shrink-0">
					<FolderTree class="w-4 h-4" />
				</div>
				<div>
					<p class="text-[11px] font-bold text-slate-500 dark:text-slate-400">Root Categories</p>
					<p class="text-lg font-black text-slate-900 dark:text-slate-100">{formatNumber(rootCount)}</p>
				</div>
			</div>

			<div
				class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-3.5 flex items-center gap-3 shadow-2xs"
			>
				<div class="w-9 h-9 rounded-xl bg-emerald-50 dark:bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 flex items-center justify-center shrink-0">
					<GitBranch class="w-4 h-4" />
				</div>
				<div>
					<p class="text-[11px] font-bold text-slate-500 dark:text-slate-400">Subcategories</p>
					<p class="text-lg font-black text-slate-900 dark:text-slate-100">{formatNumber(subCount)}</p>
				</div>
			</div>

			<div
				class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-3.5 flex items-center gap-3 shadow-2xs"
			>
				<div class="w-9 h-9 rounded-xl bg-amber-50 dark:bg-amber-500/15 text-amber-600 dark:text-amber-400 flex items-center justify-center shrink-0">
					<Package class="w-4 h-4" />
				</div>
				<div>
					<p class="text-[11px] font-bold text-slate-500 dark:text-slate-400">Total Linked {terminology.itemPlural}</p>
					<p class="text-lg font-black text-slate-900 dark:text-slate-100">{formatNumber(totalDishes)}</p>
				</div>
			</div>
		</div>
	{/if}

	<!-- Search & Expand/Collapse Toolbar -->
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="relative flex-1 min-w-[220px] max-w-md">
			<Search
				class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
			/>
			<input
				type="text"
				bind:value={searchQuery}
				placeholder="Search categories or subcategories..."
				class="w-full h-9 pl-9 pr-8 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 focus:border-[#5B4DFF] focus:outline-none text-xs"
			/>
			{#if searchQuery}
				<button
					type="button"
					onclick={() => (searchQuery = '')}
					class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 cursor-pointer"
					aria-label="Clear search"
				>
					<X class="w-3.5 h-3.5" />
				</button>
			{/if}
		</div>

		{#if parentIds.size > 0}
			<div class="flex items-center gap-1.5">
				<Button
					type="button"
					variant="outline"
					size="sm"
					onclick={expandAll}
					class="h-8 rounded-xl text-xs gap-1 border-slate-200 dark:border-slate-700 cursor-pointer"
				>
					<ChevronsUpDown class="w-3.5 h-3.5" />
					<span>Expand All</span>
				</Button>
				<Button
					type="button"
					variant="outline"
					size="sm"
					onclick={collapseAll}
					class="h-8 rounded-xl text-xs gap-1 border-slate-200 dark:border-slate-700 cursor-pointer"
				>
					<ChevronsDownUp class="w-3.5 h-3.5" />
					<span>Collapse All</span>
				</Button>
			</div>
		{/if}
	</div>

	<!-- Content -->
	{#if loading}
		<div class="py-24 text-center bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-slate-800">
			<div
				class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"
			></div>
			<p class="text-xs font-semibold text-slate-500 dark:text-slate-400">Loading category tree...</p>
		</div>
	{:else if totalCount === 0 && !uncategorized}
		<div
			class="p-14 sm:p-16 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 text-center space-y-4 shadow-xs"
		>
			<FolderTree class="w-12 h-12 text-slate-300 dark:text-slate-600 mx-auto" />
			<div class="space-y-1">
				<p class="text-base font-bold text-slate-800 dark:text-slate-100">No categories created yet</p>
				<p class="text-xs text-slate-500 dark:text-slate-400 max-w-md mx-auto">
					{#if policy.can_create_root}
						Create your first root category to start organizing your menu. You can then add subcategories under any root category.
					{:else}
						Root categories for this store are managed by the admin. Once added, you can create subcategories under them.
					{/if}
				</p>
			</div>
			{#if policy.can_create_root}
				<Button
					size="sm"
					onclick={() => goto('/merchant/menu/categories/new')}
					class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold gap-1.5 cursor-pointer"
				>
					<Plus class="w-4 h-4" /> Create First Category
				</Button>
			{/if}
		</div>
	{:else if flatRows.length === 0 && !uncategorized}
		<div
			class="p-14 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 text-center shadow-xs space-y-2"
		>
			<p class="text-sm font-bold text-slate-800 dark:text-slate-100">No categories match your search</p>
			<Button variant="outline" size="sm" onclick={() => (searchQuery = '')} class="rounded-xl text-xs cursor-pointer">
				Reset Search
			</Button>
		</div>
	{:else}
		<div class="overflow-x-auto">
			<table class="w-full min-w-[760px] border-separate border-spacing-y-2 text-sm">
				<thead>
					<tr>
						<th class="{th} w-28">Order</th>
						<th class={th}>Category Tree</th>
						<th class="{th} w-32">Status</th>
						<th class="{th} w-36">{terminology.itemPlural}</th>
						<th class="{th} text-right w-56">Quick Actions</th>
					</tr>
				</thead>
				<tbody>
					{#if uncategorized}
						<tr>
							<td class="{td} font-mono text-slate-400">—</td>
							<td class={td}>
								<div class="flex items-center gap-2.5">
									<div class="w-9 h-9 rounded-xl bg-slate-100 dark:bg-slate-800 text-slate-500 flex items-center justify-center shrink-0">
										<Layers class="w-4 h-4" />
									</div>
									<div>
										<p class="font-bold text-slate-900 dark:text-slate-100">{uncategorized.name}</p>
										<p class="text-[11px] text-slate-400">{terminology.itemPlural} not yet assigned to a category</p>
									</div>
								</div>
							</td>
							<td class={td}>
								<span class="text-xs text-slate-400">—</span>
							</td>
							<td class={td}>
								<a
									href="/merchant/menu?category={uncategorized.id}"
									class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-violet-100 dark:border-violet-500/30 bg-violet-50 dark:bg-violet-500/15 text-[#5B4DFF] dark:text-indigo-300 text-xs font-bold font-mono hover:bg-violet-100"
								>
									<Package class="w-3 h-3" />
									{formatNumber(uncategorized.items.length)} {itemPluralLower}
								</a>
							</td>
							<td class="{td} text-right">
								<span class="text-xs text-slate-400">—</span>
							</td>
						</tr>
					{/if}

					{#each flatRows as row (row.cat.id)}
						{@const cat = row.cat}
						{@const indent = indentFor(row.depth)}
						{@const canMoveUp =
							policy.allow_reorder && !row.isProtected && !isSearching && row.siblingIndex > 0}
						{@const canMoveDown =
							policy.allow_reorder &&
							!row.isProtected &&
							!isSearching &&
							row.siblingIndex < row.siblings.length - 1}
						<tr>
							<!-- Sort & Reorder -->
							<td class={td}>
								<div class="inline-flex items-center gap-1">
									<span
										class="inline-flex items-center justify-center min-w-7 h-7 px-1.5 rounded-lg bg-slate-100 dark:bg-slate-800 text-xs font-mono font-bold text-slate-700 dark:text-slate-300"
									>
										{cat.sort_order}
									</span>
									{#if policy.allow_reorder && !row.isProtected && !isSearching && row.siblings.length > 1}
										<div class="inline-flex flex-col">
											<button
												type="button"
												disabled={!canMoveUp || reorderingId === cat.id}
												onclick={() => moveRow(row, -1)}
												title="Move up"
												class="w-5 h-4 rounded flex items-center justify-center text-slate-400 hover:text-[#5B4DFF] hover:bg-violet-50 dark:hover:bg-slate-800 disabled:opacity-30 disabled:pointer-events-none cursor-pointer"
											>
												<ArrowUp class="w-3 h-3" />
											</button>
											<button
												type="button"
												disabled={!canMoveDown || reorderingId === cat.id}
												onclick={() => moveRow(row, 1)}
												title="Move down"
												class="w-5 h-4 rounded flex items-center justify-center text-slate-400 hover:text-[#5B4DFF] hover:bg-violet-50 dark:hover:bg-slate-800 disabled:opacity-30 disabled:pointer-events-none cursor-pointer"
											>
												<ArrowDown class="w-3 h-3" />
											</button>
										</div>
									{/if}
								</div>
							</td>

							<!-- Tree Name & Badges -->
							<td class={td}>
								<div class="flex items-center gap-2.5" style="padding-left: {indent}px">
									{#if row.hasChildren}
										<button
											type="button"
											onclick={() => toggleExpand(cat.id)}
											class="w-7 h-7 rounded-lg flex items-center justify-center text-slate-500 hover:bg-violet-50 dark:hover:bg-slate-800 hover:text-[#5B4DFF] transition-colors cursor-pointer shrink-0"
											aria-label={row.isExpanded ? 'Collapse' : 'Expand'}
										>
											{#if row.isExpanded}
												<ChevronDown class="w-4 h-4" />
											{:else}
												<ChevronRight class="w-4 h-4" />
											{/if}
										</button>
									{:else if row.depth > 0}
										<span class="w-7 h-7 flex items-center justify-center text-slate-300 dark:text-slate-600 shrink-0">
											<CornerDownRight class="w-3.5 h-3.5" />
										</span>
									{:else}
										<span class="w-7 shrink-0"></span>
									{/if}

									<!-- Thumbnail / Fallback Icon -->
									<div
										class="w-9 h-9 rounded-xl overflow-hidden border border-slate-200/80 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 flex items-center justify-center shrink-0"
									>
										{#if cat.icon_url}
											<img src={cat.icon_url} alt={cat.name} class="w-full h-full object-cover" />
										{:else if row.depth === 0}
											<Layers class="w-4 h-4 text-[#5B4DFF]" />
										{:else}
											<GitBranch class="w-4 h-4 text-emerald-600 dark:text-emerald-400" />
										{/if}
									</div>

									<div class="min-w-0">
										<div class="flex items-center gap-1.5 flex-wrap">
											<p
												class="font-bold text-slate-900 dark:text-slate-100 {row.depth === 0
													? 'text-sm'
													: 'text-[13px]'}"
											>
												{cat.name}
											</p>

											{#if row.depth === 0}
												<span
													class="text-[10px] font-bold px-2 py-0.5 rounded-md bg-indigo-50 dark:bg-indigo-500/15 text-[#5B4DFF] dark:text-indigo-300 border border-indigo-200/70 dark:border-indigo-500/30"
												>
													Root
												</span>
											{:else}
												<span
													class="text-[10px] font-bold px-2 py-0.5 rounded-md bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border border-emerald-200/70 dark:border-emerald-500/30"
												>
													Level {row.depth + 1}
												</span>
											{/if}

											{#if row.hasChildren}
												<span
													class="text-[10px] font-semibold px-1.5 py-0.5 rounded-md bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300"
												>
													{formatNumber(row.childCount)} sub
												</span>
											{/if}

											{#if cat.master_category_id}
												<span
													class="inline-flex items-center gap-1 text-[10px] font-bold px-2 py-0.5 rounded-md bg-sky-50 dark:bg-sky-500/15 text-sky-700 dark:text-sky-300 border border-sky-200/80 dark:border-sky-500/30"
													title="Auto-synced Master Category from Admin"
												>
													<Globe class="w-2.5 h-2.5" />
													<span>Master</span>
												</span>
											{/if}

											{#if row.isProtected}
												<span
													class="inline-flex items-center gap-1 text-[10px] font-bold px-2 py-0.5 rounded-md bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 border border-amber-200/80 dark:border-amber-500/30"
													title="Category protected by admin"
												>
													<Lock class="w-2.5 h-2.5" />
													<span>Admin Protected</span>
												</span>
											{/if}
										</div>

										{#if cat.name_bn && cat.name_bn !== cat.name}
											<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">{cat.name_bn}</p>
										{/if}
									</div>
								</div>
							</td>

							<!-- Active Status -->
							<td class={td}>
								<button
									type="button"
									disabled={row.isProtected}
									onclick={() => toggleActive(row)}
									title={row.isProtected
										? 'Admin-protected category status cannot be changed'
										: 'Click to activate/deactivate'}
									class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-bold border transition-colors {cat.is_active !==
									false
										? 'bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-200 dark:border-emerald-500/30'
										: 'bg-slate-100 dark:bg-slate-800 text-slate-500 dark:text-slate-400 border-slate-200 dark:border-slate-700'} {row.isProtected
										? 'opacity-80 cursor-default'
										: 'cursor-pointer hover:brightness-95'}"
								>
									<span
										class="w-1.5 h-1.5 rounded-full {cat.is_active !== false
											? 'bg-emerald-500'
											: 'bg-slate-400'}"
									></span>
									<span>{cat.is_active !== false ? 'Active' : 'Inactive'}</span>
								</button>
							</td>

							<!-- Item Count -->
							<td class={td}>
								<a
									href="/merchant/menu?category={cat.id}"
									class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-violet-100 dark:border-violet-500/30 bg-violet-50 dark:bg-violet-500/15 text-[#5B4DFF] dark:text-indigo-300 text-xs font-bold font-mono hover:bg-violet-100 transition-colors"
									title="View {itemPluralLower} in this category"
								>
									<Package class="w-3 h-3" />
									{formatNumber(row.itemCount)} {itemPluralLower}
								</a>
							</td>

							<!-- Actions -->
							<td class="{td} text-right">
								<div class="inline-flex items-center justify-end gap-1.5">
									{#if policy.can_create_subcategory && cat.allow_merchant_subcategories !== false}
										<button
											type="button"
											onclick={() => goto(`/merchant/menu/categories/new?parent=${cat.id}`)}
											class="inline-flex items-center gap-1 px-2.5 h-8 rounded-lg border border-indigo-200/80 dark:border-indigo-500/30 bg-indigo-50/70 dark:bg-indigo-500/15 text-[#5B4DFF] dark:text-indigo-300 hover:bg-indigo-100 text-[11px] font-bold cursor-pointer transition-colors"
											title="Add a subcategory under this category"
										>
											<FolderPlus class="w-3.5 h-3.5" />
											<span>+ Sub</span>
										</button>
									{/if}

									<button
										type="button"
										onclick={() => goto(`/merchant/menu/new?category=${cat.id}`)}
										class="inline-flex items-center gap-1 px-2.5 h-8 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:bg-slate-100 text-[11px] font-bold cursor-pointer transition-colors"
										title="{terminology.addItemLabel} to this category"
									>
										<Plus class="w-3.5 h-3.5" />
										<span>{itemSingularShort}</span>
									</button>

									{#if !row.isProtected}
										<DropdownMenu.Root>
											<DropdownMenu.Trigger
												class="inline-flex items-center justify-center w-8 h-8 rounded-lg text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer disabled:opacity-50"
												aria-label="Actions"
												disabled={deletingId === cat.id}
											>
												<MoreVertical class="w-4 h-4" />
											</DropdownMenu.Trigger>
											<DropdownMenu.Content align="end" class="w-52">
												<DropdownMenu.Item
													onSelect={() => goto(`/merchant/menu/categories/${cat.id}/edit`)}
												>
													<Pencil class="w-3.5 h-3.5" /> Edit
												</DropdownMenu.Item>
												{#if policy.can_create_subcategory && cat.allow_merchant_subcategories !== false}
													<DropdownMenu.Item
														onSelect={() => goto(`/merchant/menu/categories/new?parent=${cat.id}`)}
													>
														<FolderPlus class="w-3.5 h-3.5" /> Create Subcategory
													</DropdownMenu.Item>
												{/if}
												<DropdownMenu.Item
													onSelect={() => goto(`/merchant/menu/new?category=${cat.id}`)}
												>
													<Plus class="w-3.5 h-3.5" /> {terminology.addItemLabel}
												</DropdownMenu.Item>
												<DropdownMenu.Separator />
												<DropdownMenu.Item
													variant="destructive"
													onSelect={() => (deleteTarget = row)}
												>
													<Trash2 class="w-3.5 h-3.5" /> Delete
												</DropdownMenu.Item>
											</DropdownMenu.Content>
										</DropdownMenu.Root>
									{/if}
								</div>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</div>

<!-- Clean In-App Delete Confirmation Dialog -->
<AlertDialog.Root
	open={Boolean(deleteTarget)}
	onOpenChange={(open) => {
		if (!open && !deletingId) deleteTarget = null;
	}}
>
	<AlertDialog.Content class="max-w-md rounded-2xl">
		<AlertDialog.Header>
			<AlertDialog.Title class="flex items-center gap-2 text-base font-black">
				<AlertTriangle class="w-5 h-5 text-rose-600" />
				<span>Delete Category?</span>
			</AlertDialog.Title>
			<AlertDialog.Description class="text-xs leading-relaxed space-y-2 pt-1">
				{#if deleteTarget}
					<p>
						Are you sure you want to delete the category <strong>"{deleteTarget.cat.name}"</strong>?
					</p>
					{#if deleteTarget.childCount > 0}
						<p class="rounded-xl bg-rose-50 dark:bg-rose-500/15 border border-rose-200 dark:border-rose-500/30 p-2.5 text-rose-800 dark:text-rose-200 font-semibold">
							{formatNumber(deleteTarget.childCount)} subcategories under it will also be deleted.
						</p>
					{/if}
					{#if deleteTarget.itemCount > 0}
						<p class="rounded-xl bg-amber-50 dark:bg-amber-500/15 border border-amber-200 dark:border-amber-500/30 p-2.5 text-amber-800 dark:text-amber-200 font-semibold">
							The {formatNumber(deleteTarget.itemCount)} {itemPluralLower} in this category will not be deleted — they will safely remain under "Uncategorized Items".
						</p>
					{/if}
				{/if}
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel disabled={Boolean(deletingId)} class="rounded-xl text-xs font-bold cursor-pointer">
				Cancel
			</AlertDialog.Cancel>
			<Button
				type="button"
				variant="destructive"
				disabled={Boolean(deletingId)}
				onclick={confirmDeleteCategory}
				class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer"
			>
				<Trash2 class="w-3.5 h-3.5" />
				<span>{deletingId ? 'Deleting...' : 'Yes, Delete'}</span>
			</Button>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
