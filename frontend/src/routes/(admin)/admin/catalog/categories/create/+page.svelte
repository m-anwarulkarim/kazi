<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { formatNumber, i18n, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import ImageUploadField from '$lib/components/admin/category-tree/image-upload-field.svelte';
	import { buildTree, pathLabels } from '$lib/utils/category-tree';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Layers,
		Save,
		Store,
		SlidersHorizontal,
		PlusCircle,
		Search,
		X,
		RefreshCw,
		GitBranch,
		Lock
	} from 'lucide-svelte';

	interface StoreItem {
		id: string;
		business_name: string;
	}

	interface CategoryRecord {
		id: string;
		merchant_id: string;
		parent_id?: string | null;
		name: string;
		name_bn?: string;
		sort_order: number;
	}

	let saving = $state(false);
	let savingMode = $state<'exit' | 'another' | null>(null);
	let loading = $state(true);
	let stores = $state<StoreItem[]>([]);
	let allCategories = $state<CategoryRecord[]>([]);
	let storeSearch = $state('');
	let parentSearch = $state('');
	let parentDropdownOpen = $state(false);

	// Form values
	let name = $state('');
	let merchantId = $state<string>('');
	let parentId = $state<string>('');
	let iconUrl = $state<string>('');
	let sortOrder = $state<number>(0);
	let isActive = $state(true);
	let isLockedByAdmin = $state(false);
	let createdCount = $state(0);

	let filteredStores = $derived.by(() => {
		const q = storeSearch.trim().toLowerCase();
		if (!q) return stores;
		return stores.filter((s) => s.business_name.toLowerCase().includes(q));
	});

	let storeParentOptions = $derived.by(() => {
		if (!merchantId) return [];
		const scoped = allCategories.filter((c) => c.merchant_id === merchantId);
		const tree = buildTree(scoped);
		const labels = pathLabels(tree, (n) => (i18n.isBangla ? n.name_bn || n.name : n.name));
		const out: Array<{ id: string; name: string; label: string; depth: number }> = [];
		const walk = (nodes: typeof tree, depth = 0) => {
			for (const n of nodes) {
				const displayName = i18n.isBangla ? n.name_bn || n.name : n.name;
				out.push({ id: n.id, name: displayName, label: labels.get(n.id) ?? displayName, depth });
				if (n.children?.length) walk(n.children, depth + 1);
			}
		};
		walk(tree, 0);
		return out;
	});

	let filteredStoreParentOptions = $derived.by(() => {
		const q = parentSearch.trim().toLowerCase();
		if (!q) return storeParentOptions;
		return storeParentOptions.filter(
			(opt) => opt.name.toLowerCase().includes(q) || opt.label.toLowerCase().includes(q)
		);
	});

	let selectedStoreParentLabel = $derived.by(() => {
		if (!parentId) return '— Root Category (Top Level) —';
		return storeParentOptions.find((o) => o.id === parentId)?.label ?? '— Root Category (Top Level) —';
	});

	async function loadInitial() {
		try {
			loading = true;
			const params = page.url.searchParams;
			const qMerchant = params.get('merchant') || '';
			const qParent = params.get('parent') || params.get('parent_id') || '';

			const [storeRes, catRes] = await Promise.all([
				api.get<StoreItem[]>('/admin/stores'),
				api.get<CategoryRecord[]>('/admin/catalog/categories')
			]);

			if (storeRes.success && storeRes.data) {
				stores = storeRes.data;
				if (qMerchant && stores.some((s) => s.id === qMerchant)) {
					merchantId = qMerchant;
				} else if (stores.length > 0) {
					merchantId = stores[0].id;
				}
			}

			if (catRes.success && catRes.data) {
				allCategories = catRes.data;
				if (qParent) {
					const found = catRes.data.find((c) => c.id === qParent);
					if (found) {
						merchantId = found.merchant_id;
						parentId = found.id;
					}
				}
			}
		} catch {
			toast.error(t('p4_toast_9e3376f7'));
		} finally {
			loading = false;
		}
	}

	function handleStoreChange() {
		if (parentId && !allCategories.some((c) => c.id === parentId && c.merchant_id === merchantId)) {
			parentId = '';
		}
	}

	async function submitCategory(addAnother: boolean) {
		if (!name.trim()) {
			toast.error(t('p4_toast_c484690d'));
			return;
		}
		if (!merchantId) {
			toast.error(t('p4_toast_14fedb1c'));
			return;
		}

		try {
			saving = true;
			savingMode = addAnother ? 'another' : 'exit';

			const payload = {
				merchant_id: merchantId,
				parent_id: parentId || null,
				name: name.trim(),
				icon_url: iconUrl.trim() || undefined,
				sort_order: Math.max(0, Number(sortOrder) || 0),
				is_active: Boolean(isActive),
				is_locked_by_admin: Boolean(isLockedByAdmin)
			};

			const res = await api.post('/admin/catalog/categories', payload);
			if (res.success) {
				if (addAnother) {
					createdCount += 1;
					toast.success(
						`"${name.trim()}" created! Now add the next category.`
					);
					const catRes = await api.get<CategoryRecord[]>('/admin/catalog/categories');
					if (catRes.success && catRes.data) allCategories = catRes.data;
					name = '';
					iconUrl = '';
					sortOrder = Math.max(0, (Number(sortOrder) || 0) + 1);
					const nameEl = document.getElementById('category-name');
					nameEl?.focus();
				} else {
					toast.success(t('p4_toast_ca774842'));
					goto('/admin/catalog/categories');
				}
			} else {
				toast.error(res.error || 'Failed to create category');
			}
		} catch {
			toast.error(t('p4_toast_27456b22'));
		} finally {
			saving = false;
			savingMode = null;
		}
	}

	function handleSubmit(e: Event) {
		e.preventDefault();
		submitCategory(false);
	}

	onMount(() => {
		loadInitial();
	});
</script>

<svelte:head>
	<title>Create Category | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-4xl mx-auto pb-12">
	<!-- Page Header -->
	<div
		class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 pb-4 border-b border-slate-200 dark:border-slate-800"
	>
		<div class="flex items-center gap-3">
			<a href="/admin/catalog/categories">
				<Button
					variant="outline"
					size="icon"
					class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:text-slate-900 dark:hover:text-white h-10 w-10 cursor-pointer shadow-2xs"
				>
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<h1
					class="text-xl lg:text-2xl font-black text-slate-900 dark:text-slate-100 tracking-tight flex items-center gap-2"
				>
					<Layers class="w-6 h-6 text-[#5B4DFF]" />
					<span>Create Category</span>
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					Create root or sub-categories at any level and manage admin protection
				</p>
			</div>
		</div>

		<div class="flex items-center gap-2">
			{#if createdCount > 0}
				<Badge
					variant="outline"
					class="border-emerald-200 dark:border-emerald-500/30 text-emerald-700 dark:text-emerald-300 bg-emerald-50 dark:bg-emerald-500/15 text-xs font-bold px-3 py-1"
				>
					Created this session: {formatNumber(createdCount)}
				</Badge>
			{/if}
			<Badge
				variant="outline"
				class="border-[#5B4DFF]/30 dark:border-indigo-500/40 text-[#5B4DFF] dark:text-indigo-300 bg-[#5B4DFF]/5 dark:bg-indigo-500/15 text-xs font-semibold px-3 py-1"
			>
				Category Tree Creator
			</Badge>
		</div>
	</div>

	<!-- Form Layout -->
	<form onsubmit={handleSubmit} class="grid grid-cols-1 md:grid-cols-3 gap-6">
		<!-- Left Column: Primary Details (2 Cols) -->
		<div class="md:col-span-2 space-y-6">
			<Card
				class="rounded-2xl border-slate-200 dark:border-slate-800 shadow-xs bg-white dark:bg-slate-900"
			>
				<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800">
					<CardTitle
						class="text-sm font-bold text-slate-900 dark:text-slate-100 flex items-center gap-2"
					>
						<Layers class="w-4 h-4 text-[#5B4DFF]" />
						<span>Category Details & Tree Position</span>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-6 space-y-4">
					<div class="space-y-2">
						<div class="flex items-center justify-between gap-2">
							<label
								for="store-select"
								class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center gap-1.5"
							>
								<Store class="w-3.5 h-3.5 text-[#5B4DFF]" />
								<span>Restaurant / Store *</span>
							</label>
							<Badge
								variant="outline"
								class="bg-slate-50 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 text-[11px] font-bold"
							>
								{#if loading}
									Loading...
								{:else if storeSearch.trim()}
									{formatNumber(filteredStores.length)} / {formatNumber(stores.length)} stores
								{:else}
									Total {formatNumber(stores.length)} stores
								{/if}
							</Badge>
						</div>

						<div class="relative">
							<Search
								class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
							/>
							<Input
								bind:value={storeSearch}
								placeholder="Search stores by name..."
								disabled={loading}
								class="pl-9 pr-8 h-9 rounded-xl bg-slate-50/70 dark:bg-slate-800/50 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 text-xs focus-visible:ring-[#5B4DFF]"
							/>
							{#if storeSearch}
								<button
									type="button"
									onclick={() => (storeSearch = '')}
									aria-label="Clear store search"
									class="absolute right-2 top-1/2 -translate-y-1/2 w-5 h-5 rounded-md flex items-center justify-center text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 cursor-pointer"
								>
									<X class="w-3.5 h-3.5" />
								</button>
							{/if}
						</div>

						<select
							id="store-select"
							bind:value={merchantId}
							onchange={handleStoreChange}
							disabled={loading || filteredStores.length === 0}
							class="w-full h-11 px-3 rounded-xl bg-slate-50 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 text-xs font-semibold text-slate-800 dark:text-slate-100 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none disabled:opacity-60"
							required
						>
							{#if loading}
								<option value="">Loading store list...</option>
							{:else if filteredStores.length === 0}
								<option value="">No stores found</option>
							{:else}
								{#each filteredStores as store (store.id)}
									<option value={store.id}>{store.business_name}</option>
								{/each}
							{/if}
						</select>
					</div>

					<div class="relative">
						<label
							for="parent-search"
							class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center gap-1.5 mb-1.5"
						>
							<GitBranch class="w-3.5 h-3.5 text-[#5B4DFF]" />
							<span>Parent Category (Optional)</span>
						</label>
						<button
							type="button"
							disabled={loading || !merchantId}
							onclick={() => (parentDropdownOpen = !parentDropdownOpen)}
							class="flex w-full h-11 px-3 items-center justify-between gap-2 rounded-xl bg-slate-50 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 text-xs font-semibold text-slate-800 dark:text-slate-100 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none disabled:opacity-60 cursor-pointer"
						>
							<span class="truncate">{selectedStoreParentLabel}</span>
							<span class="text-[10px] font-bold text-slate-400 shrink-0">
								{parentDropdownOpen ? 'Close' : 'Choose'}
							</span>
						</button>

						{#if parentDropdownOpen && merchantId}
							<div class="mt-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 shadow-lg overflow-hidden">
								<div class="p-2 border-b border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 relative">
									<Search class="w-3.5 h-3.5 text-slate-400 absolute left-4 top-1/2 -translate-y-1/2 pointer-events-none" />
									<input
										id="parent-search"
										type="text"
										bind:value={parentSearch}
										placeholder="Search parent or sub-category..."
										class="h-8 w-full pl-8 pr-7 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-xs text-slate-900 dark:text-slate-100 outline-none focus:border-[#5B4DFF]"
									/>
									{#if parentSearch}
										<button
											type="button"
											onclick={() => (parentSearch = '')}
											class="absolute right-3.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 cursor-pointer"
										>
											<X class="w-3.5 h-3.5" />
										</button>
									{/if}
								</div>
								<div class="max-h-60 overflow-y-auto divide-y divide-slate-100 dark:divide-slate-800">
									<button
										type="button"
										onclick={() => {
											parentId = '';
											parentDropdownOpen = false;
											parentSearch = '';
										}}
										class="flex w-full items-center justify-between px-3 py-2 text-left text-xs font-bold cursor-pointer {!parentId
											? 'bg-indigo-50 dark:bg-indigo-500/15 text-[#5B4DFF] dark:text-indigo-300'
											: 'text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800/60'}"
									>
										<span>— Root Category (Top Level) —</span>
										<span class="text-[10px] font-mono text-slate-400">L1</span>
									</button>
									{#each filteredStoreParentOptions as opt (opt.id)}
										<button
											type="button"
											onclick={() => {
												parentId = opt.id;
												parentDropdownOpen = false;
												parentSearch = '';
											}}
											class="flex w-full flex-col gap-0.5 px-3 py-2 text-left cursor-pointer {parentId === opt.id
												? 'bg-indigo-50 dark:bg-indigo-500/15 text-[#5B4DFF] dark:text-indigo-300'
												: 'text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800/60'}"
										>
											<div class="flex items-center justify-between gap-2">
												<span class="text-xs font-semibold truncate">
													{'— '.repeat(opt.depth)}{opt.name}
												</span>
												<span class="text-[10px] font-mono text-slate-400 shrink-0">L{opt.depth + 1}</span>
											</div>
											{#if opt.depth > 0}
												<span class="text-[10px] text-slate-400 truncate">{opt.label}</span>
											{/if}
										</button>
									{:else}
										<div class="px-3 py-4 text-center text-xs text-slate-400">
											No matching categories found.
										</div>
									{/each}
								</div>
							</div>
						{/if}
						<span class="text-[11px] text-slate-400 dark:text-slate-500 mt-1 block">
							Select any category or sub-category in this store to nest arbitrarily deep
						</span>
					</div>

					<div>
						<label
							for="category-name"
							class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5"
						>
							Category Name *
						</label>
						<Input
							id="category-name"
							bind:value={name}
							placeholder="e.g. Traditional Biryani, Dairy & Eggs"
							class="h-11 rounded-xl bg-slate-50 dark:bg-slate-800/70 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 text-xs font-semibold focus-visible:ring-[#5B4DFF]"
							required
						/>
					</div>

					<div class="pt-1">
						<ImageUploadField
							id="category-icon"
							label="Category Icon or Image (Optional)"
							bind:value={iconUrl}
							folder="categories"
							isBn={i18n.isBangla}
						/>
					</div>
				</CardContent>
			</Card>
		</div>

		<!-- Right Column: Settings & Submit (1 Col) -->
		<div class="space-y-6">
			<Card
				class="rounded-2xl border-slate-200 dark:border-slate-800 shadow-xs bg-white dark:bg-slate-900"
			>
				<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800">
					<CardTitle
						class="text-sm font-bold text-slate-900 dark:text-slate-100 flex items-center gap-2"
					>
						<SlidersHorizontal class="w-4 h-4 text-[#5B4DFF]" />
						<span>Display & Protection</span>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-6 space-y-4">
					<div>
						<label
							for="sort-order"
							class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5"
						>
							Sort Order
						</label>
						<Input
							id="sort-order"
							type="number"
							min="0"
							bind:value={sortOrder}
							placeholder="0"
							class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/70 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 text-xs font-mono font-bold focus-visible:ring-[#5B4DFF]"
						/>
						<span class="text-[11px] text-slate-400 dark:text-slate-500 mt-1 block">
							Lower numbers appear first (e.g. 0, 1, 2...)
						</span>
					</div>

					<div
						class="pt-3 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between gap-3"
					>
						<div>
							<div class="text-xs font-bold text-slate-800 dark:text-slate-200">
								Keep Category Active
							</div>
							<div class="text-[11px] text-slate-400 dark:text-slate-500">
								Visible on app menu
							</div>
						</div>
						<Switch bind:checked={isActive} />
					</div>

					<div
						class="pt-3 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between gap-3"
					>
						<div>
							<div class="text-xs font-bold text-slate-800 dark:text-slate-200 flex items-center gap-1.5">
								<Lock class="w-3.5 h-3.5 text-amber-500" />
								<span>Admin Lock</span>
							</div>
							<div class="text-[11px] text-slate-400 dark:text-slate-500">
								Merchants cannot edit or delete this
							</div>
						</div>
						<Switch bind:checked={isLockedByAdmin} />
					</div>
				</CardContent>
			</Card>

			<!-- Submit Buttons -->
			<div class="space-y-2.5">
				<Button
					type="submit"
					class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-12 text-sm font-semibold shadow-md shadow-[#5B4DFF]/25 flex items-center justify-center gap-2 cursor-pointer transition-all active:scale-95"
					disabled={saving || loading}
				>
					{#if saving && savingMode === 'exit'}
						<RefreshCw class="w-4 h-4 animate-spin" />
						<span>Saving...</span>
					{:else}
						<Save class="w-4 h-4" />
						<span>Save Category</span>
					{/if}
				</Button>

				<Button
					type="button"
					variant="outline"
					onclick={() => submitCategory(true)}
					disabled={saving || loading}
					class="w-full rounded-xl h-11 text-xs font-bold border-[#5B4DFF]/30 dark:border-indigo-500/40 bg-white dark:bg-slate-900 text-[#5B4DFF] dark:text-indigo-300 hover:bg-[#5B4DFF]/5 dark:hover:bg-indigo-500/15 flex items-center justify-center gap-2 cursor-pointer transition-all"
				>
					{#if saving && savingMode === 'another'}
						<RefreshCw class="w-4 h-4 animate-spin" />
						<span>Saving...</span>
					{:else}
						<PlusCircle class="w-4 h-4" />
						<span>Save & Create Another</span>
					{/if}
				</Button>
			</div>
		</div>
	</form>
</div>
