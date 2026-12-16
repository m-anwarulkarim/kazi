<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { i18n, formatPrice, t} from '$lib/i18n/index.svelte.js';
	import SmartProductImage from '$lib/components/shared/SmartProductImage.svelte';
	import VerticalIcon from '$lib/components/shared/VerticalIcon.svelte';
	import PortalMediaSearchControls from '$lib/components/shared/PortalMediaSearchControls.svelte';
	import FilterDropdown, { type FilterOption } from '$lib/components/admin/FilterDropdown.svelte';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import {
		UtensilsCrossed,
		CheckCircle2,
		AlertCircle,
		RotateCw,
		Sparkles,
		Flame,
		ImagePlus,
		RefreshCw,
		Plus,
		Pencil,
		Trash2,
		Search,
		Clock,
		Layers,
		X,
		MoreVertical,
		ArrowUp,
		ArrowDown,
		ArrowUpDown,
		Globe2
	} from 'lucide-svelte';
	import MenuTabs from '../_components/MenuTabs.svelte';
	import { merchantStore } from '../_lib/merchant.svelte';
	import { pickVerticalText } from '$lib/config/merchant-vertical-config';
	import {
		fetchMenu,
		fetchMerchantId,
		UNCATEGORIZED_ID,
		type MenuCategory,
		type MenuItem
	} from '../_lib/menu';

	type AvailabilityFilter = 'all' | 'in_stock' | 'out_of_stock';
	type SortKey = 'none' | 'name' | 'price' | 'stock';

	const vc = $derived(merchantStore.verticalConfig);
	const isBn = $derived(i18n.isBangla);

	let categories = $state<MenuCategory[]>([]);
	let items = $state<MenuItem[]>([]);
	let loading = $state(true);
	let merchantId = $state<string | null>(null);
	let updatingItemId = $state<string | null>(null);
	let uploadingItemId = $state<string | null>(null);
	let generatingItemId = $state<string | null>(null);
	let confirmTargetItem = $state<MenuItem | null>(null);
	let confirmingState = $state(false);

	// Search, filter & sort
	let searchQuery = $state('');
	let availabilityFilter = $state<AvailabilityFilter>('all');
	let categoryFilter = $state(page.url.searchParams.get('category') ?? '');
	let sortKey = $state<SortKey>('none');
	let sortDir = $state<'asc' | 'desc'>('asc');

	// Summary
	let isPharmacy = $derived(merchantStore.merchant?.business_type === 'pharmacy');
	// Grocery/Retail/Fashion/Electronics stores aren't Food or Pharmacy, so the "Dish"/"Medicine"
	// wording is wrong for them too — fall back to the shared vertical terminology (e.g.
	// "Product"/"Add Product") rather than leaving every non-food, non-pharmacy store seeing
	// food-forward copy. Bangla strings for this generalized case aren't translated yet (tracked
	// as a follow-up); Food and Pharmacy keep their existing, fully-localized strings unchanged.
	let isGenericRetail = $derived(merchantStore.isRetailOrGrocery && !isPharmacy);
	let terms = $derived(merchantStore.terminology);
	let realCategories = $derived(categories.filter((c) => c.id !== UNCATEGORIZED_ID));
	let totalDishes = $derived(items.length);
	let inStockCount = $derived(items.filter((i) => i.is_available).length);
	let outOfStockCount = $derived(items.filter((i) => !i.is_available).length);

	let hasActiveFilter = $derived(
		searchQuery.trim().length > 0 || availabilityFilter !== 'all' || categoryFilter !== ''
	);

	let rows = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		const list = items.filter((item) => {
			if (availabilityFilter === 'in_stock' && !item.is_available) return false;
			if (availabilityFilter === 'out_of_stock' && item.is_available) return false;
			if (categoryFilter && item.category_id !== categoryFilter) return false;
			if (q.length > 0) {
				const hit =
					item.name.toLowerCase().includes(q) ||
					item.name_bn.toLowerCase().includes(q) ||
					item.category_name.toLowerCase().includes(q) ||
					(item.description || '').toLowerCase().includes(q) ||
					item.dietary_tags.some((t) => t.toLowerCase().includes(q));
				if (!hit) return false;
			}
			return true;
		});

		if (sortKey === 'none') return list;
		const dir = sortDir === 'asc' ? 1 : -1;
		return [...list].sort((a, b) => {
			if (sortKey === 'name') return a.name.localeCompare(b.name) * dir;
			if (sortKey === 'price') return (a.base_price - b.base_price) * dir;
			return ((a.stock_quantity ?? -1) - (b.stock_quantity ?? -1)) * dir;
		});
	});

	function toggleSort(key: Exclude<SortKey, 'none'>) {
		if (sortKey !== key) {
			sortKey = key;
			sortDir = 'asc';
		} else if (sortDir === 'asc') {
			sortDir = 'desc';
		} else {
			sortKey = 'none';
			sortDir = 'asc';
		}
	}

	function resetFilters() {
		searchQuery = '';
		availabilityFilter = 'all';
		categoryFilter = '';
	}

	let loadSeq = 0;

	async function loadMenu() {
		const seq = ++loadSeq;
		loading = true;
		const data = await fetchMenu(merchantId);
		if (seq !== loadSeq) return;
		if (data) {
			categories = data;
			items = data.flatMap((c) => c.items);
		} else {
			toast.error(t('p4_failed_to_load_menu_items'));
		}
		loading = false;
	}

	function openStockConfirm(item: MenuItem) {
		confirmTargetItem = item;
	}

	async function confirmStockToggle() {
		if (!confirmTargetItem) return;
		confirmingState = true;
		try {
			await toggleAvailability(confirmTargetItem);
		} finally {
			confirmingState = false;
			confirmTargetItem = null;
		}
	}

	async function toggleAvailability(item: MenuItem) {
		const targetMerchantId = merchantId || item.restaurant_id;
		if (!targetMerchantId) {
			toast.error(t('p4_merchant_id_not_found'));
			return;
		}
		try {
			updatingItemId = item.id;
			const nextState = !item.is_available;
			const res = await api.put(`/restaurants/${targetMerchantId}/products/${item.id}/availability`, {
				is_available: nextState
			});
			if (res.success) {
				item.is_available = nextState;
				if (nextState) {
					toast.success(t('p4_p0_is_now_in_stock_available', { p0: item.name }));
				} else {
					toast.warning(t('p4_p0_marked_out_of_stock_hidden', { p0: item.name }));
				}
			} else {
				toast.error(res.error || (t('p4_failed_to_update_stock_status')));
			}
		} catch {
			toast.error(t('p4_could_not_connect_to_server_2'));
		} finally {
			updatingItemId = null;
		}
	}

	async function deleteProduct(item: MenuItem) {
		if (!confirm(t('p4_are_you_sure_you_want_to', { p0: item.name }))) return;
		try {
			const res = await api.delete(`/restaurants/my/products/${item.id}`);
			if (res.success) {
				items = items.filter((i) => i.id !== item.id);
				categories = categories.map((c) => ({
					...c,
					items: c.items.filter((i) => i.id !== item.id)
				}));
				toast.success(t('p4_p0_deleted_successfully', { p0: item.name }));
				await loadMenu();
			} else {
				toast.error(res.error || (t('p4_could_not_delete_item')));
			}
		} catch {
			toast.error(t('p4_server_error'));
		}
	}

	async function generateAIDescription(item: MenuItem) {
		try {
			generatingItemId = item.id;
			const res = await api.post<{ description: string; tagline?: string; suggested_tags?: string[] }>(
				'/ai/merchant/menu-gen',
				{
					item_name: item.name,
					food_type: item.food_type,
					spicy_level: item.spicy_level,
					price: item.base_price,
					language: i18n.locale
				}
			);
			if (res.success && res.data?.description) {
				const newDesc = res.data.description;
				const saveRes = await api.put(`/restaurants/my/products/${item.id}`, { description: newDesc });
				item.description = newDesc;
				if (saveRes.success) {
					toast.success(t('p4_ai_description_generated_saved_for_p0', { p0: item.name }));
				} else {
					toast.info(t('p4_ai_description_generated_preview'));
				}
			} else {
				toast.error(res.error || (t('p4_could_not_generate_ai_description')));
			}
		} catch {
			toast.error(t('p4_could_not_connect_to_ai_service'));
		} finally {
			generatingItemId = null;
		}
	}

	async function handleItemImageUpload(event: Event, item: MenuItem) {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;

		if (file.size > 5 * 1024 * 1024) {
			toast.error(t('p4_image_size_cannot_exceed_5mb'));
			input.value = '';
			return;
		}

		try {
			uploadingItemId = item.id;
			const formData = new FormData();
			formData.append('file', file);
			const uploadRes = await api.upload<{ url: string }>('/upload?folder=menu', formData);
			if (!uploadRes.success || !uploadRes.data?.url) {
				toast.error(t('p4_image_upload_failed'));
				return;
			}
			const updateRes = await api.put(`/restaurants/my/products/${item.id}`, {
				image_url: uploadRes.data.url
			});
			if (updateRes.success) {
				item.image_url = uploadRes.data.url;
				toast.success(t('p4_photo_updated_for_p0', { p0: item.name }));
			} else {
				toast.error(t('p4_failed_to_update_item'));
			}
		} catch {
			toast.error(t('p4_server_error_2'));
		} finally {
			uploadingItemId = null;
			input.value = '';
		}
	}

	let lastStoreVersion = -1;
	$effect(() => {
		const ver = merchantStore.storeVersion;
		const nextId = merchantStore.profile?.id ?? null;
		if (ver > 0 && ver !== lastStoreVersion) {
			lastStoreVersion = ver;
			if (nextId && nextId !== merchantId) {
				merchantId = nextId;
				categoryFilter = '';
				void loadMenu();
			}
		}
	});

	onMount(async () => {
		lastStoreVersion = merchantStore.storeVersion;
		merchantId = await fetchMerchantId();
		await loadMenu();
	});

	// "Line by line" row styling: every <tr> is a rounded, bordered strip.
	const th = 'px-4 py-3 text-left text-[11px] font-bold uppercase tracking-wider text-muted-foreground bg-muted first:rounded-l-xl last:rounded-r-xl whitespace-nowrap';
	const td = 'px-4 py-3 align-middle border-y border-border/80 first:border-l first:rounded-l-2xl last:border-r last:rounded-r-2xl';
</script>

{#snippet sortBtn(key: Exclude<SortKey, 'none'>, label: string)}
	<button
		type="button"
		onclick={() => toggleSort(key)}
		class="inline-flex items-center gap-1.5 uppercase hover:text-foreground cursor-pointer"
	>
		<span>{label}</span>
		{#if sortKey === key}
			{#if sortDir === 'asc'}
				<ArrowUp class="w-3 h-3 text-primary" />
			{:else}
				<ArrowDown class="w-3 h-3 text-primary" />
			{/if}
		{:else}
			<ArrowUpDown class="w-3 h-3 opacity-40" />
		{/if}
	</button>
{/snippet}

<div class="space-y-5">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-foreground tracking-tight flex items-center gap-2">
				<VerticalIcon key={terms.iconKey} class="w-6 h-6 text-primary" />
				<span>{terms.catalogTitle}</span>
			</h1>
			<p class="text-xs text-muted-foreground mt-0.5">
				{terms.catalogSubtitle}
			</p>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<Button
				size="sm"
				onclick={() => goto('/merchant/menu/new')}
				class="rounded-xl bg-primary hover:bg-primary/90 text-white h-9 gap-1.5 text-xs font-bold cursor-pointer"
			>
				<Plus class="w-4 h-4" /> {terms.addItemLabel}
			</Button>
			<Button
				variant="outline"
				size="sm"
				onclick={() => goto('/merchant/menu/master-catalog')}
				class="rounded-xl border-emerald-200 bg-emerald-50 text-emerald-700 hover:bg-emerald-100 h-9 gap-1.5 text-xs font-bold cursor-pointer"
			>
				<Globe2 class="w-3.5 h-3.5" /> Pick from Master Catalog
			</Button>
			<Button
				variant="outline"
				size="sm"
				onclick={() => goto('/merchant/menu/sourcing')}
				class="rounded-xl border-indigo-200 bg-indigo-50 text-indigo-700 hover:bg-indigo-100 h-9 gap-1.5 text-xs font-bold cursor-pointer"
			>
				<Sparkles class="w-3.5 h-3.5" /> Source External Products
			</Button>
			<Button
				variant="outline"
				size="sm"
				class="rounded-xl border-border text-foreground hover:bg-muted h-9 gap-1.5 cursor-pointer"
				onclick={loadMenu}
				disabled={loading}
			>
				<RotateCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-primary' : ''}" />
				<span class="text-xs">{t('p4_refresh')}</span>
			</Button>
		</div>
	</div>

	<MenuTabs />

	<!-- KPI strip -->
	<div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
		<div class="bg-background rounded-2xl border border-border/80 p-4 flex items-center justify-between shadow-xs">
			<div>
				<p class="text-[11px] font-bold text-muted-foreground">{`Total ${terms.itemPlural}`}</p>
				<p class="text-2xl font-black text-foreground font-mono mt-0.5">{totalDishes}</p>
			</div>
			<div class="w-10 h-10 rounded-xl bg-violet-50 text-primary flex items-center justify-center">
				<VerticalIcon key={terms.iconKey} class="w-5 h-5" />
			</div>
		</div>
		<div class="bg-background rounded-2xl border border-border/80 p-4 flex items-center justify-between shadow-xs">
			<div>
				<p class="text-[11px] font-bold text-muted-foreground">{t('p4_in_stock')}</p>
				<p class="text-2xl font-black text-emerald-600 font-mono mt-0.5">{inStockCount}</p>
			</div>
			<div class="w-10 h-10 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
				<CheckCircle2 class="w-5 h-5" />
			</div>
		</div>
		<div class="bg-background rounded-2xl border border-border/80 p-4 flex items-center justify-between shadow-xs">
			<div>
				<p class="text-[11px] font-bold text-muted-foreground">{t('p4_out_of_stock')}</p>
				<p class="text-2xl font-black text-rose-600 font-mono mt-0.5">{outOfStockCount}</p>
			</div>
			<div class="w-10 h-10 rounded-xl bg-rose-50 text-rose-600 flex items-center justify-center">
				<AlertCircle class="w-5 h-5" />
			</div>
		</div>
		<div class="bg-background rounded-2xl border border-border/80 p-4 flex items-center justify-between shadow-xs">
			<div>
				<p class="text-[11px] font-bold text-muted-foreground">{t('p4_categories')}</p>
				<p class="text-2xl font-black text-foreground font-mono mt-0.5">{realCategories.length}</p>
			</div>
			<div class="w-10 h-10 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center">
				<Layers class="w-5 h-5" />
			</div>
		</div>
	</div>

	<!-- Search & filters -->
	<div class="flex flex-col lg:flex-row lg:items-center justify-between gap-3 bg-background p-3 rounded-2xl border border-border/80 shadow-xs">
		<div class="flex flex-col sm:flex-row gap-2 flex-1">
			<div class="relative flex-1 max-w-md">
				<Search class="w-4 h-4 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
				<input
					type="text"
					bind:value={searchQuery}
					placeholder={t('p4_search_dish_name_description_or_category')}
					class="w-full h-9 pl-9 {searchQuery ? 'pr-22' : 'pr-16'} rounded-xl border border-border bg-muted/70 focus:bg-background focus:border-primary focus:outline-none text-xs"
				/>
				<div class="absolute right-1.5 top-1/2 -translate-y-1/2 inline-flex items-center gap-0.5">
					{#if searchQuery}
						<button
							type="button"
							onclick={() => (searchQuery = '')}
							class="p-1 text-muted-foreground hover:text-muted-foreground cursor-pointer"
							title={t('p4_clear')}
						>
							<X class="w-3.5 h-3.5" />
						</button>
					{/if}
					<PortalMediaSearchControls
						portal="merchant"
						query={searchQuery}
						enableVoice={true}
						enableImage={true}
						compact={true}
						onQuery={(next) => (searchQuery = next)}
					/>
				</div>
			</div>

			<FilterDropdown
				value={categoryFilter || 'ALL'}
				options={categories.map((c): FilterOption => ({
					value: c.id,
					label: i18n.isBangla ? (c.name_bn || c.name) : c.name
				}))}
				allLabel={t('p4_all_categories')}
				placeholder="Search categories..."
				widthClass="w-full sm:w-52"
				menuWidthClass="w-64"
				onchange={(val) => (categoryFilter = val === 'ALL' ? '' : val)}
			/>
		</div>

		<div class="flex items-center gap-1.5 flex-wrap">
			<button
				type="button"
				onclick={() => (availabilityFilter = 'all')}
				class="px-3 py-1.5 rounded-xl text-xs font-bold transition-colors cursor-pointer {availabilityFilter === 'all'
					? 'bg-primary text-white shadow-xs'
					: 'bg-muted text-muted-foreground hover:bg-muted/70'}"
			>
				{t('p4_all')} ({totalDishes})
			</button>
			<button
				type="button"
				onclick={() => (availabilityFilter = 'in_stock')}
				class="px-3 py-1.5 rounded-xl text-xs font-bold transition-colors cursor-pointer {availabilityFilter === 'in_stock'
					? 'bg-emerald-600 text-white shadow-xs'
					: 'bg-emerald-50 text-emerald-700 hover:bg-emerald-100'}"
			>
				{t('p4_in_stock')} ({inStockCount})
			</button>
			<button
				type="button"
				onclick={() => (availabilityFilter = 'out_of_stock')}
				class="px-3 py-1.5 rounded-xl text-xs font-bold transition-colors cursor-pointer {availabilityFilter === 'out_of_stock'
					? 'bg-rose-600 text-white shadow-xs'
					: 'bg-rose-50 text-rose-700 hover:bg-rose-100'}"
			>
				{t('p4_out_of_stock')} ({outOfStockCount})
			</button>
		</div>
	</div>

	<!-- Product list -->
	{#if loading}
		<div class="py-24 text-center bg-background rounded-2xl border border-border/80">
			<div class="w-10 h-10 border-4 border-primary border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-muted-foreground">{t('p4_loading_menu')}</p>
		</div>
	{:else if items.length === 0}
		<div class="p-16 rounded-2xl border border-border/80 bg-background text-center space-y-4 shadow-xs">
			<UtensilsCrossed class="w-12 h-12 text-muted-foreground mx-auto" />
			<p class="text-base font-bold text-foreground">{isGenericRetail ? `No ${terms.itemPlural.toLowerCase()} found` : t('p4_no_dishes_found')}</p>
			<p class="text-xs text-muted-foreground">{t('p4_create_a_category_first_then_add')}</p>
			<div class="flex justify-center gap-2">
				<Button
					variant="outline"
					size="sm"
					onclick={() => goto('/merchant/menu/categories/new')}
					class="rounded-xl text-xs cursor-pointer"
				>
					{t('p4_new_category')}
				</Button>
				<Button
					size="sm"
					onclick={() => goto('/merchant/menu/new')}
					class="rounded-xl bg-primary hover:bg-primary/90 text-white text-xs font-bold cursor-pointer"
				>
					{isGenericRetail ? terms.addItemLabel : t('p4_new_dish')}
				</Button>
			</div>
		</div>
	{:else if rows.length === 0}
		<div class="p-14 rounded-2xl border border-border/80 bg-background text-center space-y-3 shadow-xs">
			<Search class="w-10 h-10 text-muted-foreground mx-auto" />
			<p class="text-sm font-bold text-foreground">{`No ${terms.itemPlural.toLowerCase()} match your search or filters`}</p>
			<Button variant="outline" size="sm" onclick={resetFilters} class="rounded-xl text-xs cursor-pointer">
				{t('p4_reset_filters')}
			</Button>
		</div>
	{:else}
		<div class="overflow-x-auto">
			<table class="w-full min-w-[960px] border-separate border-spacing-y-2 text-sm">
				<thead>
					<tr>
						<th class={th}>{t('p4_photo')}</th>
						<th class={th}>{@render sortBtn('name', `${terms.itemSingular} Name`)}</th>
						<th class={th}>{t('p4_category')}</th>
						<th class={th}>{@render sortBtn('price', t('p4_price'))}</th>
						<th class={th}>{@render sortBtn('stock', t('p4_stock'))}</th>
						<th class={th}>{pickVerticalText(vc.orderLabels.prepTimeColumnLabel, isBn)}</th>
						<th class="{th} text-center min-w-[140px]">{t('p4_live_status')}</th>
						<th class="{th} text-right">{t('p4_action')}</th>
					</tr>
				</thead>
				<tbody>
					{#each rows as item (item.id)}
						<tr class="group">
							<!-- Image -->
							<td class="{td} {item.is_available ? 'bg-background' : 'bg-rose-50/40'} w-[88px]">
								<label
									class="relative block w-14 h-14 rounded-xl overflow-hidden border border-border hover:border-primary cursor-pointer"
									title={t('p4_change_photo_2')}
								>
									<input
										type="file"
										accept="image/jpeg,image/png,image/webp,image/gif"
										class="hidden"
										onchange={(e) => handleItemImageUpload(e, item)}
									/>
									<SmartProductImage
										src={item.image_url || ''}
										alt={item.name}
										mode="smart"
										fallbackIcon={vc.orderLabels.fallbackItemIcon}
										class="w-full h-full"
									/>
									{#if uploadingItemId === item.id}
										<div class="absolute inset-0 bg-black/40 flex items-center justify-center">
											<RefreshCw class="w-4 h-4 text-white animate-spin" />
										</div>
									{/if}
								</label>
							</td>

							<!-- Name -->
							<td class="{td} {item.is_available ? 'bg-background' : 'bg-rose-50/40'} max-w-[280px]">
								<p class="font-bold text-foreground leading-snug">{item.name}</p>
								{#if item.name_bn && item.name_bn !== item.name}
									<p class="text-xs text-muted-foreground mt-0.5">{item.name_bn}</p>
								{/if}
								{#if vc.key === 'food'}
									<div class="flex items-center gap-1.5 mt-1.5">
										{#if item.food_type === 'VEG'}
											<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px]">VEG</Badge>
										{:else if item.food_type === 'SPICY'}
											<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-[10px] flex items-center gap-1">
												<Flame class="w-2.5 h-2.5 text-amber-500" />
												<span>SPICY</span>
											</Badge>
										{:else}
											<Badge class="bg-violet-50 text-primary border-violet-200 text-[10px]">NON-VEG</Badge>
										{/if}
									</div>
								{/if}
							</td>

							<!-- Category -->
							<td class="{td} {item.is_available ? 'bg-background' : 'bg-rose-50/40'} text-xs font-semibold text-foreground uppercase">
								{item.category_name || '—'}
							</td>

							<!-- Price -->
							<td class="{td} {item.is_available ? 'bg-background' : 'bg-rose-50/40'} whitespace-nowrap">
								<span class="font-black font-mono text-primary">{formatPrice(item.base_price, (item as unknown as { currency?: string }).currency || (merchantStore.merchant as unknown as { currency?: string })?.currency || country.current.currency)}</span>
								{#if item.compare_at_price && item.compare_at_price > item.base_price}
									<span class="block text-[11px] font-mono text-muted-foreground line-through">{formatPrice(item.compare_at_price, (item as unknown as { currency?: string }).currency || (merchantStore.merchant as unknown as { currency?: string })?.currency || country.current.currency)}</span>
								{/if}
							</td>

							<!-- Stock pill -->
							<td class="{td} {item.is_available ? 'bg-background' : 'bg-rose-50/40'}">
								{#if item.is_available}
									<span class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-emerald-200 bg-emerald-50 text-emerald-700 text-xs font-bold whitespace-nowrap">
										{t('p4_in_stock')}{#if item.stock_quantity !== null}<span class="font-mono"> · {item.stock_quantity}</span>{/if}
									</span>
								{:else}
									<span class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-rose-200 bg-rose-50 text-rose-700 text-xs font-bold whitespace-nowrap">
										{t('p4_out_of_stock')}
									</span>
								{/if}
							</td>

							<!-- Prep time -->
							<td class="{td} {item.is_available ? 'bg-background' : 'bg-rose-50/40'} whitespace-nowrap">
								{#if item.prep_time_min !== null}
									<span class="inline-flex items-center gap-1 text-xs text-muted-foreground">
										<Clock class="w-3 h-3" />
										{item.prep_time_min} {t('p4_min')}
									</span>
								{:else}
									<span class="text-xs text-muted-foreground">—</span>
								{/if}
							</td>

							<!-- Availability switch / Live stock button -->
							<td class="{td} {item.is_available ? 'bg-background' : 'bg-rose-50/40'} text-center whitespace-nowrap">
								<button
									type="button"
									onclick={() => openStockConfirm(item)}
									disabled={updatingItemId === item.id}
									title={item.is_available ? (t('p4_click_to_mark_out_of_stock')) : (t('p4_click_to_reactivate_in_stock'))}
									class="inline-flex items-center gap-2 px-3 py-1.5 rounded-full border text-xs font-bold transition-all cursor-pointer select-none active:scale-95 disabled:opacity-50 {item.is_available
										? 'bg-emerald-500/10 hover:bg-emerald-500/20 border-emerald-400/40 text-emerald-700 shadow-xs'
										: 'bg-rose-500/10 hover:bg-rose-500/20 border-rose-400/40 text-rose-700 shadow-xs'}"
								>
									<!-- Animated Switch Track & Knob -->
									<div
										class="w-8 h-4.5 rounded-full p-0.5 transition-colors flex items-center {item.is_available ? 'bg-emerald-600 justify-end' : 'bg-muted-foreground/30 justify-start'}"
									>
										<div class="w-3.5 h-3.5 rounded-full bg-background shadow-sm flex items-center justify-center">
											{#if updatingItemId === item.id}
												<RefreshCw class="w-2 h-2 text-muted-foreground animate-spin" />
											{/if}
										</div>
									</div>

									<!-- Clear Label with Live Pulse Beacon -->
									<div class="flex items-center gap-1.5 text-left">
										{#if item.is_available}
											<span class="relative flex h-2 w-2">
												<span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-75"></span>
												<span class="relative inline-flex rounded-full h-2 w-2 bg-emerald-500"></span>
											</span>
											<span class="text-xs font-bold text-emerald-800">{t('p4_active_2')}</span>
										{:else}
											<span class="inline-flex rounded-full h-2 w-2 bg-rose-500"></span>
											<span class="text-xs font-bold text-rose-800">{t('p4_inactive')}</span>
										{/if}
									</div>
								</button>
							</td>

							<!-- Actions -->
							<td class="{td} {item.is_available ? 'bg-background' : 'bg-rose-50/40'} text-right">
								<DropdownMenu.Root>
									<DropdownMenu.Trigger
										class="inline-flex items-center justify-center w-8 h-8 rounded-lg text-muted-foreground hover:bg-muted cursor-pointer"
										aria-label={t('p4_action')}
									>
										{#if generatingItemId === item.id}
											<RefreshCw class="w-4 h-4 animate-spin text-primary" />
										{:else}
											<MoreVertical class="w-4 h-4" />
										{/if}
									</DropdownMenu.Trigger>
									<DropdownMenu.Content align="end" class="w-48">
										<DropdownMenu.Item onSelect={() => goto(`/merchant/menu/${item.id}/edit`)}>
											<Pencil class="w-3.5 h-3.5" /> {t('p4_edit_dish')}
										</DropdownMenu.Item>
										<DropdownMenu.Item
											onSelect={() => generateAIDescription(item)}
											disabled={generatingItemId === item.id}
										>
											<Sparkles class="w-3.5 h-3.5" /> {t('p4_generate_ai_description')}
										</DropdownMenu.Item>
										<DropdownMenu.Separator />
										<DropdownMenu.Item variant="destructive" onSelect={() => deleteProduct(item)}>
											<Trash2 class="w-3.5 h-3.5" /> {t('p4_delete_dish')}
										</DropdownMenu.Item>
									</DropdownMenu.Content>
								</DropdownMenu.Root>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>

		<p class="text-[11px] text-muted-foreground">
			{t('p4_showing_p0_p2_p3', { p0: rows.length, p1: hasActiveFilter ? ` (out of ${totalDishes})` : '', p2: (rows.length === 1 ? terms.itemSingular : terms.itemPlural).toLowerCase(), p3: hasActiveFilter ? ` (out of ${totalDishes})` : '' })}
		</p>
	{/if}
</div>

<!-- Live Stock Toggle Confirmation Modal -->
<Dialog.Root
	open={confirmTargetItem !== null}
	onOpenChange={(open) => {
		if (!open && !confirmingState) confirmTargetItem = null;
	}}
>
	<Dialog.Content class="sm:max-w-md rounded-3xl p-6 bg-background border border-border shadow-2xl">
		{#if confirmTargetItem}
			{@const isTurningOff = confirmTargetItem.is_available}
			<Dialog.Header>
				<Dialog.Title class="flex items-center gap-3 text-base font-black text-foreground">
					{#if isTurningOff}
						<span class="w-10 h-10 rounded-2xl bg-rose-100/80 text-rose-600 flex items-center justify-center shrink-0">
							<AlertCircle class="w-5 h-5" />
						</span>
						<span>{t('p4_mark_dish_as_out_of_stock')}</span>
					{:else}
						<span class="w-10 h-10 rounded-2xl bg-emerald-100/80 text-emerald-600 flex items-center justify-center shrink-0">
							<CheckCircle2 class="w-5 h-5" />
						</span>
						<span>{t('p4_reactivate_dish_to_in_stock')}</span>
					{/if}
				</Dialog.Title>
				<Dialog.Description class="text-xs text-muted-foreground pt-3 leading-relaxed">
					<!-- Dish Preview Card -->
					<div class="flex items-center gap-3 p-3 my-2 rounded-2xl border {isTurningOff ? 'bg-rose-50/50 border-rose-200/80' : 'bg-emerald-50/50 border-emerald-200/80'}">
						{#if confirmTargetItem.image_url}
							<img src={confirmTargetItem.image_url} alt={confirmTargetItem.name} class="w-12 h-12 rounded-xl object-cover border border-border" />
						{:else}
							<div class="w-12 h-12 rounded-xl bg-background flex items-center justify-center border border-border text-muted-foreground">
								<UtensilsCrossed class="w-5 h-5" />
							</div>
						{/if}
						<div class="min-w-0 flex-1">
							<p class="font-bold text-foreground truncate">{confirmTargetItem.name}</p>
							{#if confirmTargetItem.name_bn && confirmTargetItem.name_bn !== confirmTargetItem.name}
								<p class="text-[11px] text-muted-foreground truncate">{confirmTargetItem.name_bn}</p>
							{/if}
							<p class="text-xs font-mono font-bold text-primary mt-0.5">{formatPrice(confirmTargetItem.base_price, country.current.currency)}</p>
						</div>
						<div class="text-right shrink-0">
							{#if isTurningOff}
								<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[11px] font-bold bg-rose-100 text-rose-700">
									{t('p4_will_be_out_of_stock')}
								</span>
							{:else}
								<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[11px] font-bold bg-emerald-100 text-emerald-700">
									{t('p4_will_be_in_stock')}
								</span>
							{/if}
						</div>
					</div>

					<p class="text-muted-foreground mt-2 text-xs">
						{#if isTurningOff}
							{t('p4_marking_this_dish_out_of_stock')}
						{:else}
							{t('p4_reactivating_this_dish_will_make_it')}
						{/if}
					</p>
				</Dialog.Description>
			</Dialog.Header>

			<Dialog.Footer class="flex sm:justify-end gap-2 pt-4 border-t border-border">
				<Button
					type="button"
					variant="outline"
					size="sm"
					disabled={confirmingState}
					onclick={() => (confirmTargetItem = null)}
					class="rounded-xl text-xs font-semibold cursor-pointer px-4"
				>
					{t('p4_cancel')}
				</Button>
				<Button
					type="button"
					size="sm"
					disabled={confirmingState}
					onclick={confirmStockToggle}
					class="rounded-xl text-xs font-bold cursor-pointer px-5 gap-1.5 shadow-sm {isTurningOff
						? 'bg-rose-600 hover:bg-rose-700 text-white shadow-rose-500/20'
						: 'bg-emerald-600 hover:bg-emerald-700 text-white shadow-emerald-500/20'}"
				>
					{#if confirmingState}
						<RefreshCw class="w-3.5 h-3.5 animate-spin" />
						<span>{t('p4_updating')}</span>
					{:else if isTurningOff}
						<span>{t('p4_yes_mark_out_of_stock')}</span>
					{:else}
						<span>{t('p4_yes_make_in_stock')}</span>
					{/if}
				</Button>
			</Dialog.Footer>
		{/if}
	</Dialog.Content>
</Dialog.Root>
