<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu/index.js';
	import { toast } from 'svelte-sonner';
	import { Layers, Plus, RotateCw, Pencil, Trash2, MoreVertical, Search, UtensilsCrossed, ChevronRight, ChevronDown, FolderPlus } from 'lucide-svelte';
	import MenuTabs from '../../_components/MenuTabs.svelte';
	import { fetchMenu, fetchCategoryTree, UNCATEGORIZED_ID, type MenuCategory, type CategoryTreeItem } from '../../_lib/menu';

	let categories = $state<MenuCategory[]>([]);
	let categoryTree = $state<CategoryTreeItem[]>([]);
	let loading = $state(true);
	let deletingId = $state<string | null>(null);
	let searchQuery = $state('');
	let expandedIds = $state<Set<string>>(new Set());

	interface FlatRow {
		cat: MenuCategory;
		depth: number;
		hasChildren: boolean;
		isExpanded: boolean;
		itemCount: number;
	}

	const itemCountMap = $derived.by(() => {
		const map = new Map<string, number>();
		for (const cat of categories) {
			map.set(cat.id, cat.items.length);
		}
		return map;
	});

	function flattenMenuTree(
		tree: CategoryTreeItem[],
		depth: number,
		expanded: Set<string>,
		catMap: Map<string, MenuCategory>,
		countMap: Map<string, number>,
	): FlatRow[] {
		const rows: FlatRow[] = [];
		for (const node of tree) {
			const cat: MenuCategory = catMap.get(node.id) ?? {
				id: node.id,
				restaurant_id: node.merchant_id,
				parent_id: node.parent_id,
				name: node.name,
				name_bn: node.name_bn || '',
				slug: node.slug,
				sort_order: node.sort_order,
				is_active: node.is_active,
				items: [],
			};
			const hasChildren = (node.children?.length ?? 0) > 0;
			const isExpanded = expanded.has(node.id);
			rows.push({ cat, depth, hasChildren, isExpanded, itemCount: countMap.get(node.id) ?? 0 });
			if (hasChildren && isExpanded) {
				rows.push(...flattenMenuTree(node.children!, depth + 1, expanded, catMap, countMap));
			}
		}
		return rows;
	}

	const categoryMap = $derived.by(() => {
		const map = new Map<string, MenuCategory>();
		for (const cat of categories) map.set(cat.id, cat);
		return map;
	});

	function filterTree(items: CategoryTreeItem[], q: string): CategoryTreeItem[] {
		if (!q) return items;
		const result: CategoryTreeItem[] = [];
		for (const item of items) {
			const filteredChildren = filterTree(item.children ?? [], q);
			const matches = item.name.toLowerCase().includes(q) || (item.name_bn?.toLowerCase().includes(q) ?? false);
			if (filteredChildren.length > 0) {
				result.push({ ...item, children: filteredChildren });
			} else if (matches) {
				result.push({ ...item, children: [] });
			}
		}
		return result;
	}

	let filteredTree = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return filterTree(categoryTree, q);
	});

	let flatRows = $derived(flattenMenuTree(filteredTree, 0, expandedIds, categoryMap, itemCountMap));

	let uncategorized = $derived(categories.find((c) => c.id === UNCATEGORIZED_ID));

	function toggleExpand(id: string) {
		const next = new Set(expandedIds);
		if (next.has(id)) next.delete(id);
		else next.add(id);
		expandedIds = next;
	}

	async function loadCategories() {
		loading = true;
		const [data, tree] = await Promise.all([fetchMenu(), fetchCategoryTree()]);
		if (data) {
			categories = data;
		} else {
			toast.error(t('p4_toast_27f44e33'));
		}
		if (tree) categoryTree = tree;
		loading = false;
	}

	async function deleteCategory(cat: MenuCategory) {
		const itemNote =
			cat.items.length > 0
				? ` (এই ক্যাটাগরিতে ${cat.items.length}টি ডিশ রয়েছে — সেগুলো আনক্যাটাগরাইজড হয়ে যাবে)`
				: '';
		if (!confirm(`"${cat.name}" ক্যাটাগরি মুছে ফেলতে চান?${itemNote}`)) return;

		deletingId = cat.id;
		try {
			const res = await api.delete(`/restaurants/my/categories/${cat.id}`);
			if (res.success) {
				toast.success(`"${cat.name}" ক্যাটাগরি মুছে ফেলা হয়েছে`);
				await loadCategories();
			} else {
				toast.error(res.error || 'ক্যাটাগরি মুছে ফেলা যায়নি');
			}
		} catch {
			toast.error(t('p4_toast_9f10adc3'));
		} finally {
			deletingId = null;
		}
	}

	onMount(loadCategories);

	const th = 'px-4 py-3 text-left text-[11px] font-bold uppercase tracking-wider text-slate-500 bg-slate-50 first:rounded-l-xl last:rounded-r-xl whitespace-nowrap';
	const td = 'px-4 py-3 align-middle bg-white border-y border-slate-200/80 first:border-l first:rounded-l-2xl last:border-r last:rounded-r-2xl';
</script>

<div class="space-y-5">
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
				<Layers class="w-6 h-6 text-[#5B4DFF]" />
				<span>মেনু ক্যাটাগরি</span>
			</h1>
			<p class="text-xs text-slate-500 mt-0.5">ক্যাটাগরি তৈরি, ক্রম ঠিক করা ও এডিট করুন</p>
		</div>
		<div class="flex items-center gap-2 flex-wrap">
			<Button
				size="sm"
				onclick={() => goto('/merchant/menu/categories/new')}
				class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-9 gap-1.5 text-xs font-bold cursor-pointer"
			>
				<Plus class="w-4 h-4" /> নতুন ক্যাটাগরি
			</Button>
			<Button
				variant="outline"
				size="sm"
				class="rounded-xl border-slate-200 text-slate-700 hover:bg-slate-50 h-9 gap-1.5 cursor-pointer"
				onclick={loadCategories}
				disabled={loading}
			>
				<RotateCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-[#5B4DFF]' : ''}" />
				<span class="text-xs">রিফ্রেশ</span>
			</Button>
		</div>
	</div>

	<MenuTabs />

	<div class="relative max-w-md">
		<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
		<input
			type="text"
			bind:value={searchQuery}
			placeholder="ক্যাটাগরি খুঁজুন..."
			class="w-full h-9 pl-9 pr-3 rounded-xl border border-slate-200 bg-white focus:border-[#5B4DFF] focus:outline-none text-xs"
		/>
	</div>

	{#if loading}
		<div class="py-24 text-center bg-white rounded-2xl border border-slate-200/80">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">ক্যাটাগরি লোড হচ্ছে...</p>
		</div>
	{:else if categories.length === 0}
		<div class="p-16 rounded-2xl border border-slate-200/80 bg-white text-center space-y-4 shadow-xs">
			<Layers class="w-12 h-12 text-slate-300 mx-auto" />
			<p class="text-base font-bold text-slate-800">এখনো কোনো ক্যাটাগরি নেই</p>
			<Button
				size="sm"
				onclick={() => goto('/merchant/menu/categories/new')}
				class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
			>
				প্রথম ক্যাটাগরি বানান
			</Button>
		</div>
	{:else if flatRows.length === 0 && !uncategorized}
		<div class="p-14 rounded-2xl border border-slate-200/80 bg-white text-center shadow-xs">
			<p class="text-sm font-bold text-slate-800">কোনো ক্যাটাগরি পাওয়া যায়নি</p>
		</div>
	{:else}
		<div class="overflow-x-auto">
			<table class="w-full min-w-[640px] border-separate border-spacing-y-2 text-sm">
				<thead>
					<tr>
						<th class="{th} w-24">ক্রম</th>
						<th class={th}>ক্যাটাগরির নাম</th>
						<th class={th}>ডিশের সংখ্যা</th>
						<th class="{th} text-right">অ্যাকশন</th>
					</tr>
				</thead>
				<tbody>
					{#if uncategorized}
						<tr>
							<td class="{td} font-mono text-slate-600">—</td>
							<td class={td}>
								<p class="font-bold text-slate-900">{uncategorized.name}</p>
							</td>
							<td class={td}>
								<a
									href="/merchant/menu?category={uncategorized.id}"
									class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-violet-100 bg-violet-50 text-[#5B4DFF] text-xs font-bold font-mono hover:bg-violet-100"
									title="এই ক্যাটাগরির ডিশগুলো দেখুন"
								>
									<UtensilsCrossed class="w-3 h-3" />
									{uncategorized.items.length} টি ডিশ
								</a>
							</td>
							<td class="{td} text-right">
								<span class="text-xs text-slate-400">—</span>
							</td>
						</tr>
					{/if}
					{#each flatRows as row (row.cat.id)}
						{@const cat = row.cat}
						{@const indent = row.depth * 24}
						<tr>
							<td class="{td} font-mono text-slate-600">{cat.sort_order}</td>
							<td class={td}>
								<div class="flex items-center gap-2" style="padding-left: {indent}px">
									{#if row.hasChildren}
										<button
											type="button"
											onclick={() => toggleExpand(cat.id)}
											class="w-6 h-6 rounded-lg flex items-center justify-center text-slate-500 hover:bg-slate-100 hover:text-[#5B4DFF] transition-colors cursor-pointer shrink-0"
											aria-label={row.isExpanded ? 'সংকুচিত' : 'প্রসারিত'}
										>
											{#if row.isExpanded}
												<ChevronDown class="w-4 h-4" />
											{:else}
												<ChevronRight class="w-4 h-4" />
											{/if}
										</button>
									{:else}
										<span class="w-6 shrink-0"></span>
									{/if}
									<div class="min-w-0">
										<div class="flex items-center gap-1.5">
											<p class="font-bold text-slate-900 {row.depth === 0 ? '' : 'text-xs'}">{cat.name}</p>
											{#if row.depth > 0}
												<span class="text-[9px] font-bold px-1.5 py-0 h-4 inline-flex items-center rounded bg-slate-100 text-slate-500 border border-slate-200">
													লেভেল {row.depth + 1}
												</span>
											{/if}
										</div>
										{#if cat.name_bn && cat.name_bn !== cat.name}
											<p class="text-xs text-slate-500 mt-0.5">{cat.name_bn}</p>
										{/if}
									</div>
								</div>
							</td>
							<td class={td}>
								<a
									href="/merchant/menu?category={cat.id}"
									class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-violet-100 bg-violet-50 text-[#5B4DFF] text-xs font-bold font-mono hover:bg-violet-100"
									title="এই ক্যাটাগরির ডিশগুলো দেখুন"
								>
									<UtensilsCrossed class="w-3 h-3" />
									{row.itemCount} টি ডিশ
								</a>
							</td>
							<td class="{td} text-right">
								<div class="inline-flex items-center gap-1">
									<button
										type="button"
										onclick={() => goto(`/merchant/menu/categories/new?parent=${cat.id}`)}
										class="inline-flex items-center justify-center w-8 h-8 rounded-lg text-slate-500 hover:bg-violet-50 hover:text-violet-600 cursor-pointer transition-colors"
										title="সাব-ক্যাটাগরি যোগ করুন"
									>
										<FolderPlus class="w-3.5 h-3.5" />
									</button>
									<DropdownMenu.Root>
										<DropdownMenu.Trigger
											class="inline-flex items-center justify-center w-8 h-8 rounded-lg text-slate-600 hover:bg-slate-100 cursor-pointer disabled:opacity-50"
											aria-label="অ্যাকশন"
											disabled={deletingId === cat.id}
										>
											<MoreVertical class="w-4 h-4" />
										</DropdownMenu.Trigger>
										<DropdownMenu.Content align="end" class="w-52">
											<DropdownMenu.Item onSelect={() => goto(`/merchant/menu/categories/${cat.id}/edit`)}>
												<Pencil class="w-3.5 h-3.5" /> এডিট করুন
											</DropdownMenu.Item>
											<DropdownMenu.Item onSelect={() => goto(`/merchant/menu/new?category=${cat.id}`)}>
												<Plus class="w-3.5 h-3.5" /> এই ক্যাটাগরিতে ডিশ যোগ করুন
											</DropdownMenu.Item>
											<DropdownMenu.Item onSelect={() => goto(`/merchant/menu/categories/new?parent=${cat.id}`)}>
												<FolderPlus class="w-3.5 h-3.5" /> সাব-ক্যাটাগরি তৈরি করুন
											</DropdownMenu.Item>
											<DropdownMenu.Separator />
											<DropdownMenu.Item variant="destructive" onSelect={() => deleteCategory(cat)}>
												<Trash2 class="w-3.5 h-3.5" /> মুছে ফেলুন
											</DropdownMenu.Item>
										</DropdownMenu.Content>
									</DropdownMenu.Root>
								</div>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</div>
