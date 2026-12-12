<script lang="ts">
	import { Search, ChevronRight, Star, Check, X, FolderTree } from 'lucide-svelte';

	export interface CategoryTreeNode {
		id: string;
		name: string;
		name_bn?: string | null;
		parent_id?: string | null;
		children?: CategoryTreeNode[];
		is_master?: boolean;
		master_category_id?: string | null;
		vertical?: string | null;
	}

	interface Props {
		/** Accepts either a flat list (with parent_id) or pre-nested tree (with children). */
		categories: CategoryTreeNode[];
		/** Multi-select mode (default true). When false, selecting a category replaces selection. */
		multi?: boolean;
		/** Selected category IDs (bindable). */
		selectedIds?: string[];
		/** Primary category ID (bindable). Automatically synced when selectedIds changes. */
		primaryId?: string;
		/** Optional vertical label shown as a hint badge (e.g. 'food', 'grocery', 'pharmacy'). */
		verticalLabel?: string;
		/** Optional empty-state text. */
		emptyText?: string;
		/** Optional callback when selection changes. */
		onchange?: (primaryId: string, selectedIds: string[]) => void;
	}

	let {
		categories = [],
		multi = true,
		selectedIds = $bindable<string[]>([]),
		primaryId = $bindable<string>(''),
		verticalLabel = '',
		emptyText = 'No categories available for this store yet.',
		onchange
	}: Props = $props();

	let searchQuery = $state('');
	/** Active drill-down path: activePath[0] = selected L1 parent ID, activePath[1] = L2 child ID, etc. */
	let activePath = $state<string[]>([]);

	interface NormalizedNode {
		id: string;
		name: string;
		parentId: string | null;
		children: NormalizedNode[];
		pathLabel: string;
		depth: number;
		isMaster: boolean;
	}

	// Normalize either flat or nested input into a clean N-level tree + flat index
	const treeData = $derived.by(() => {
		const rawMap = new Map<string, CategoryTreeNode>();
		const collect = (list: CategoryTreeNode[], inheritedParent: string | null = null) => {
			for (const item of list) {
				if (!item?.id) continue;
				const existing = rawMap.get(item.id);
				const pid = item.parent_id ?? inheritedParent ?? existing?.parent_id ?? null;
				rawMap.set(item.id, { ...existing, ...item, parent_id: pid });
				if (Array.isArray(item.children) && item.children.length > 0) {
					collect(item.children, item.id);
				}
			}
		};
		collect(categories);

		const allRaw = Array.from(rawMap.values());
		const flatById = new Map<string, NormalizedNode>();

		const buildNode = (
			raw: CategoryTreeNode,
			parentPath: string,
			depth: number,
			seen: Set<string>
		): NormalizedNode => {
			const label = parentPath ? `${parentPath} › ${raw.name}` : raw.name;
			const nextSeen = new Set(seen);
			nextSeen.add(raw.id);
			const kids = allRaw
				.filter((c) => c.parent_id === raw.id && !nextSeen.has(c.id))
				.map((c) => buildNode(c, label, depth + 1, nextSeen));

			const node: NormalizedNode = {
				id: raw.id,
				name: raw.name,
				parentId: raw.parent_id ?? null,
				children: kids,
				pathLabel: label,
				depth,
				isMaster: Boolean(raw.is_master || raw.master_category_id)
			};
			flatById.set(node.id, node);
			return node;
		};

		const roots = allRaw
			.filter((c) => !c.parent_id || !rawMap.has(c.parent_id))
			.map((c) => buildNode(c, '', 0, new Set()));

		return {
			roots,
			flatList: Array.from(flatById.values()),
			flatById
		};
	});

	// Build cascading columns from activePath: Column 0 = roots, Column k = children of activePath[k-1]
	const columns = $derived.by(() => {
		const cols: { level: number; parentName: string; nodes: NormalizedNode[] }[] = [
			{ level: 0, parentName: 'Parent Category', nodes: treeData.roots }
		];
		let currentNodes = treeData.roots;
		for (let i = 0; i < activePath.length; i++) {
			const picked = currentNodes.find((n) => n.id === activePath[i]);
			if (!picked || picked.children.length === 0) break;
			cols.push({
				level: i + 1,
				parentName: picked.name,
				nodes: picked.children
			});
			currentNodes = picked.children;
		}
		return cols;
	});

	const searchResults = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return [];
		return treeData.flatList.filter(
			(n) => n.name.toLowerCase().includes(q) || n.pathLabel.toLowerCase().includes(q)
		);
	});

	// Keep activePath synced to primaryId on first load if empty
	$effect(() => {
		if (activePath.length === 0 && primaryId && treeData.flatById.has(primaryId)) {
			const chain: string[] = [];
			let cur: NormalizedNode | undefined = treeData.flatById.get(primaryId);
			let guard = 0;
			while (cur && guard < 50) {
				chain.unshift(cur.id);
				cur = cur.parentId ? treeData.flatById.get(cur.parentId) : undefined;
				guard++;
			}
			if (chain.length > 0) activePath = chain;
		}
	});

	function emitChange(nextPrimary: string, nextSelected: string[]) {
		primaryId = nextPrimary;
		selectedIds = nextSelected;
		onchange?.(nextPrimary, nextSelected);
	}

	function toggleSelect(nodeId: string) {
		if (!multi) {
			emitChange(nodeId, [nodeId]);
			return;
		}
		const exists = selectedIds.includes(nodeId);
		if (exists) {
			const next = selectedIds.filter((id) => id !== nodeId);
			const nextPrimary = primaryId === nodeId ? (next[0] ?? '') : primaryId;
			emitChange(nextPrimary, next);
		} else {
			const next = [...selectedIds, nodeId];
			const nextPrimary = primaryId || nodeId;
			emitChange(nextPrimary, next);
		}
	}

	function setPrimary(nodeId: string) {
		const next = selectedIds.includes(nodeId) ? selectedIds : [...selectedIds, nodeId];
		emitChange(nodeId, next);
	}

	function handleNodeClick(colLevel: number, node: NormalizedNode) {
		// Drill down into children if available
		const nextPath = activePath.slice(0, colLevel);
		nextPath.push(node.id);
		activePath = nextPath;

		// If leaf node (or single-select), toggle/select immediately
		if (node.children.length === 0 || !multi) {
			toggleSelect(node.id);
		}
	}

	const desktopContainerClass = $derived(
		columns.length > 3
			? 'hidden md:flex md:overflow-x-auto gap-2.5 pb-1'
			: columns.length <= 1
				? 'hidden md:grid md:grid-cols-1 gap-2.5'
				: columns.length === 2
					? 'hidden md:grid md:grid-cols-2 gap-2.5'
					: 'hidden md:grid md:grid-cols-3 gap-2.5'
	);

	const activeMobileCol = $derived(columns[columns.length - 1] ?? columns[0]);

	function navigateBreadcrumb(targetLevel: number) {
		activePath = activePath.slice(0, targetLevel);
	}

	function removeChip(nodeId: string) {
		const next = selectedIds.filter((id) => id !== nodeId);
		const nextPrimary = primaryId === nodeId ? (next[0] ?? '') : primaryId;
		emitChange(nextPrimary, next);
	}
</script>

<div class="min-w-0 w-full rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden space-y-3 p-3.5">
	<!-- Top bar: Search + Vertical badge -->
	<div class="flex flex-wrap items-center justify-between gap-2">
		<div class="relative flex-1 min-w-0">
			<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
			<input
				type="text"
				bind:value={searchQuery}
				placeholder="Search parent, child, or sub-category..."
				class="w-full h-9 pl-8 pr-8 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-800 dark:text-slate-100 placeholder:text-slate-400 focus:bg-white dark:focus:bg-slate-900 focus:outline-none focus:ring-2 focus:ring-indigo-500/25"
			/>
			{#if searchQuery}
				<button
					type="button"
					onclick={() => (searchQuery = '')}
					class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-700 cursor-pointer"
				>
					<X class="w-3.5 h-3.5" />
				</button>
			{/if}
		</div>
		{#if verticalLabel}
			<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-indigo-50 dark:bg-indigo-950/60 text-indigo-700 dark:text-indigo-300 text-[10px] font-bold uppercase tracking-wider">
				<FolderTree class="w-3 h-3" />
				{verticalLabel}
			</span>
		{/if}
	</div>

	<!-- Selected Breadcrumb Chips -->
	{#if selectedIds.length > 0}
		<div class="flex flex-wrap items-center gap-1.5">
			{#each selectedIds as cid (cid)}
				{@const node = treeData.flatById.get(cid)}
				{@const isPrimary = primaryId === cid}
				{#if node}
					<span
						class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-bold border {isPrimary
							? 'bg-indigo-600 text-white border-indigo-600'
							: 'bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-200 border-slate-200 dark:border-slate-700'}"
					>
						{#if multi}
							<button
								type="button"
								title={isPrimary ? 'Primary Category' : 'Set as Primary Category'}
								onclick={() => setPrimary(cid)}
								class="cursor-pointer hover:scale-110 transition-transform"
							>
								<Star class="w-3 h-3 {isPrimary ? 'fill-amber-300 text-amber-300' : 'text-slate-400'}" />
							</button>
						{/if}
						<span class="max-w-[240px] truncate">{node.pathLabel}</span>
						<button
							type="button"
							onclick={() => removeChip(cid)}
							class="cursor-pointer opacity-75 hover:opacity-100"
							aria-label="Remove {node.name}"
						>
							<X class="w-3 h-3" />
						</button>
					</span>
				{/if}
			{/each}
		</div>
	{/if}

	<!-- Body: Search Results OR Cascading Columns -->
	{#if treeData.roots.length === 0}
		<div class="py-8 text-center text-xs text-slate-400">{emptyText}</div>
	{:else if searchQuery.trim()}
		<div class="max-h-60 overflow-y-auto divide-y divide-slate-100 dark:divide-slate-800 rounded-xl border border-slate-200 dark:border-slate-800">
			{#if searchResults.length === 0}
				<div class="py-6 text-center text-xs text-slate-400">No categories match "{searchQuery}"</div>
			{:else}
				{#each searchResults as node (node.id)}
					{@const isSelected = selectedIds.includes(node.id)}
					{@const isPrimary = primaryId === node.id}
					<div class="flex items-center justify-between gap-2 px-3 py-2 hover:bg-slate-50 dark:hover:bg-slate-800/60">
						<button
							type="button"
							onclick={() => toggleSelect(node.id)}
							class="flex items-center gap-2 text-left flex-1 min-w-0 cursor-pointer"
						>
							<span
								class="w-4 h-4 rounded border flex items-center justify-center shrink-0 {isSelected
									? 'bg-indigo-600 border-indigo-600 text-white'
									: 'border-slate-300 dark:border-slate-600'}"
							>
								{#if isSelected}<Check class="w-3 h-3" />{/if}
							</span>
							<span class="text-xs font-semibold text-slate-800 dark:text-slate-100 truncate">
								{node.pathLabel}
							</span>
						</button>
						{#if multi && isSelected}
							<button
								type="button"
								onclick={() => setPrimary(node.id)}
								class="text-[10px] font-bold px-2 py-0.5 rounded-full cursor-pointer {isPrimary
									? 'bg-amber-100 text-amber-800'
									: 'bg-slate-100 text-slate-500 hover:bg-amber-50'}"
							>
								{isPrimary ? '★ Primary' : 'Set Primary'}
							</button>
						{/if}
					</div>
				{/each}
			{/if}
		</div>
	{:else}
		<!-- Mobile (< md): Breadcrumb Drill-Down showing 1 active level at a time -->
		<div class="md:hidden space-y-2 min-w-0">
			<div class="flex flex-wrap items-center gap-1 text-[11px] font-semibold text-slate-500">
				<button
					type="button"
					onclick={() => navigateBreadcrumb(0)}
					class="px-2 py-0.5 rounded-md cursor-pointer transition-colors {columns.length === 1
						? 'bg-indigo-50 text-indigo-700 font-bold dark:bg-indigo-950/60 dark:text-indigo-300'
						: 'hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-600 dark:text-slate-300'}"
				>
					All Categories
				</button>
				{#each columns.slice(1) as crumb (crumb.level)}
					<ChevronRight class="w-3 h-3 text-slate-400 shrink-0" />
					<button
						type="button"
						onclick={() => navigateBreadcrumb(crumb.level)}
						class="px-2 py-0.5 rounded-md truncate max-w-[140px] cursor-pointer transition-colors {crumb.level === columns.length - 1
							? 'bg-indigo-50 text-indigo-700 font-bold dark:bg-indigo-950/60 dark:text-indigo-300'
							: 'hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-600 dark:text-slate-300'}"
					>
						{crumb.parentName}
					</button>
				{/each}
			</div>

			{#if activeMobileCol}
				<div class="min-w-0 rounded-xl border border-slate-200/90 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-950/40 overflow-hidden flex flex-col">
					<div class="px-3 py-2 border-b border-slate-200/80 dark:border-slate-800 bg-slate-100/70 dark:bg-slate-900 flex items-center justify-between gap-2">
						<span class="text-[10px] font-extrabold uppercase tracking-wider text-slate-500 truncate">
							{activeMobileCol.level === 0
								? 'Level 1 · Parent'
								: `Level ${activeMobileCol.level + 1} · ${activeMobileCol.parentName}`}
						</span>
						<span class="text-[10px] font-mono text-slate-400 shrink-0">{activeMobileCol.nodes.length}</span>
					</div>
					<div class="max-h-60 overflow-y-auto divide-y divide-slate-100 dark:divide-slate-800/80">
						{#each activeMobileCol.nodes as node (node.id)}
							{@const isActiveBranch = activePath[activeMobileCol.level] === node.id}
							{@const isSelected = selectedIds.includes(node.id)}
							{@const hasKids = node.children.length > 0}
							<div
								class="flex items-center gap-2 px-3 py-2.5 text-xs transition-colors {isActiveBranch
									? 'bg-indigo-50/90 dark:bg-indigo-950/40 text-indigo-800 dark:text-indigo-200 font-bold'
									: 'hover:bg-white dark:hover:bg-slate-900 text-slate-700 dark:text-slate-200'}"
							>
								<button
									type="button"
									onclick={() => toggleSelect(node.id)}
									title={isSelected ? 'Unselect category' : 'Select category'}
									class="w-4 h-4 rounded border flex items-center justify-center shrink-0 cursor-pointer {isSelected
										? 'bg-indigo-600 border-indigo-600 text-white'
										: 'border-slate-300 dark:border-slate-600 bg-white dark:bg-slate-900'}"
								>
									{#if isSelected}<Check class="w-3 h-3" />{/if}
								</button>
								<button
									type="button"
									onclick={() => handleNodeClick(activeMobileCol.level, node)}
									class="flex-1 flex items-center justify-between gap-1.5 min-w-0 text-left cursor-pointer"
								>
									<span class="truncate">{node.name}</span>
									{#if hasKids}
										<span class="inline-flex items-center gap-0.5 text-[10px] text-slate-400 shrink-0">
											<span>{node.children.length}</span>
											<ChevronRight class="w-3.5 h-3.5" />
										</span>
									{/if}
								</button>
							</div>
						{/each}
					</div>
				</div>
			{/if}
		</div>

		<!-- Desktop (md+): Adaptive Cascading Multi-Level Columns (1 → 2 → 3 cols, horizontal scroll for 4+ levels) -->
		<div class={desktopContainerClass}>
			{#each columns as col (col.level)}
				<div class="min-w-0 {columns.length > 3 ? 'min-w-[220px] flex-1 shrink-0' : ''} rounded-xl border border-slate-200/90 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-950/40 overflow-hidden flex flex-col">
					<div class="px-3 py-2 border-b border-slate-200/80 dark:border-slate-800 bg-slate-100/70 dark:bg-slate-900 flex items-center justify-between gap-2">
						<span class="text-[10px] font-extrabold uppercase tracking-wider text-slate-500 truncate">
							{col.level === 0 ? 'Level 1 · Parent' : `Level ${col.level + 1} · ${col.parentName}`}
						</span>
						<span class="text-[10px] font-mono text-slate-400 shrink-0">{col.nodes.length}</span>
					</div>
					<div class="max-h-56 overflow-y-auto divide-y divide-slate-100 dark:divide-slate-800/80">
						{#each col.nodes as node (node.id)}
							{@const isActiveBranch = activePath[col.level] === node.id}
							{@const isSelected = selectedIds.includes(node.id)}
							{@const hasKids = node.children.length > 0}
							<div
								class="flex items-center gap-1.5 px-2.5 py-2 text-xs transition-colors {isActiveBranch
									? 'bg-indigo-50/90 dark:bg-indigo-950/40 text-indigo-800 dark:text-indigo-200 font-bold'
									: 'hover:bg-white dark:hover:bg-slate-900 text-slate-700 dark:text-slate-200'}"
							>
								<!-- Explicit select checkbox -->
								<button
									type="button"
									onclick={() => toggleSelect(node.id)}
									title={isSelected ? 'Unselect category' : 'Select category'}
									class="w-4 h-4 rounded border flex items-center justify-center shrink-0 cursor-pointer {isSelected
										? 'bg-indigo-600 border-indigo-600 text-white'
										: 'border-slate-300 dark:border-slate-600 bg-white dark:bg-slate-900'}"
								>
									{#if isSelected}<Check class="w-3 h-3" />{/if}
								</button>

								<!-- Label + drill-down trigger -->
								<button
									type="button"
									onclick={() => handleNodeClick(col.level, node)}
									class="flex-1 flex items-center justify-between gap-1.5 min-w-0 text-left cursor-pointer"
								>
									<span class="truncate">{node.name}</span>
									{#if hasKids}
										<span class="inline-flex items-center gap-0.5 text-[10px] text-slate-400 shrink-0">
											<span>{node.children.length}</span>
											<ChevronRight class="w-3.5 h-3.5" />
										</span>
									{/if}
								</button>
							</div>
						{/each}
					</div>
				</div>
			{/each}
		</div>
		<p class="text-[11px] text-slate-400">
			Click a parent category to drill into child & sub-child categories. Check one or more categories and star the primary category.
		</p>
	{/if}
</div>
