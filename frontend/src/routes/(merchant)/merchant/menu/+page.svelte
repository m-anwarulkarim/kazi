<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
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
		ArrowUpDown
	} from 'lucide-svelte';
	import MenuTabs from '../_components/MenuTabs.svelte';
	import {
		fetchMenu,
		fetchMerchantId,
		UNCATEGORIZED_ID,
		type MenuCategory,
		type MenuItem
	} from '../_lib/menu';

	type AvailabilityFilter = 'all' | 'in_stock' | 'out_of_stock';
	type SortKey = 'none' | 'name' | 'price' | 'stock';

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

	async function loadMenu() {
		loading = true;
		const data = await fetchMenu(merchantId);
		if (data) {
			categories = data;
			items = data.flatMap((c) => c.items);
		} else {
			toast.error(i18n.isBangla ? 'মেনু আইটেম লোড করতে সমস্যা হয়েছে' : 'Failed to load menu items');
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
			toast.error(i18n.isBangla ? 'মার্চেন্ট আইডি পাওয়া যায়নি' : 'Merchant ID not found');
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
					toast.success(i18n.isBangla ? `"${item.name}" এখন ইন-স্টক (গ্রাহকরা অর্ডার করতে পারবেন)` : `"${item.name}" is now In Stock (available for customers)`);
				} else {
					toast.warning(i18n.isBangla ? `"${item.name}" স্টক-আউট করা হয়েছে (গ্রাহকরা দেখতে পাবেন স্টক শেষ)` : `"${item.name}" marked Out of Stock (hidden from customers)`);
				}
			} else {
				toast.error(res.error || (i18n.isBangla ? 'স্টক আপডেট ব্যর্থ হয়েছে' : 'Failed to update stock status'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে' : 'Could not connect to server');
		} finally {
			updatingItemId = null;
		}
	}

	async function deleteProduct(item: MenuItem) {
		if (!confirm(i18n.isBangla ? `"${item.name}" মেনু থেকে মুছে ফেলতে চান?` : `Are you sure you want to delete "${item.name}"?`)) return;
		try {
			const res = await api.delete(`/restaurants/my/products/${item.id}`);
			if (res.success) {
				toast.success(i18n.isBangla ? `"${item.name}" মুছে ফেলা হয়েছে` : `"${item.name}" deleted successfully`);
				await loadMenu();
			} else {
				toast.error(res.error || (i18n.isBangla ? 'মুছে ফেলা যায়নি' : 'Could not delete item'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভার ত্রুটি' : 'Server error');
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
					toast.success(i18n.isBangla ? `"${item.name}"-এর জন্য AI বিবরণ তৈরি ও সেভ হয়েছে!` : `AI description generated & saved for "${item.name}"!`);
				} else {
					toast.info(i18n.isBangla ? 'AI বিবরণ তৈরি হয়েছে (লোকাল প্রিভিউ)' : 'AI description generated (preview)');
				}
			} else {
				toast.error(res.error || (i18n.isBangla ? 'AI বিবরণ তৈরি করা যায়নি' : 'Could not generate AI description'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'AI সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে' : 'Could not connect to AI service');
		} finally {
			generatingItemId = null;
		}
	}

	async function handleItemImageUpload(event: Event, item: MenuItem) {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;

		if (file.size > 5 * 1024 * 1024) {
			toast.error(i18n.isBangla ? 'ছবির সাইজ ৫MB এর বেশি হতে পারবে না' : 'Image size cannot exceed 5MB');
			input.value = '';
			return;
		}

		try {
			uploadingItemId = item.id;
			const formData = new FormData();
			formData.append('file', file);
			const uploadRes = await api.upload<{ url: string }>('/upload?folder=menu', formData);
			if (!uploadRes.success || !uploadRes.data?.url) {
				toast.error(i18n.isBangla ? 'ছবি আপলোড ব্যর্থ' : 'Image upload failed');
				return;
			}
			const updateRes = await api.put(`/restaurants/my/products/${item.id}`, {
				image_url: uploadRes.data.url
			});
			if (updateRes.success) {
				item.image_url = uploadRes.data.url;
				toast.success(i18n.isBangla ? `"${item.name}" এর ছবি আপডেট হয়েছে!` : `Photo updated for "${item.name}"!`);
			} else {
				toast.error(i18n.isBangla ? 'আইটেম আপডেট ব্যর্থ' : 'Failed to update item');
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভার এরর' : 'Server error');
		} finally {
			uploadingItemId = null;
			input.value = '';
		}
	}

	onMount(async () => {
		merchantId = await fetchMerchantId();
		await loadMenu();
	});

	// "Line by line" row styling: every <tr> is a rounded, bordered strip.
	const th = 'px-4 py-3 text-left text-[11px] font-bold uppercase tracking-wider text-slate-500 bg-slate-50 first:rounded-l-xl last:rounded-r-xl whitespace-nowrap';
	const td = 'px-4 py-3 align-middle border-y border-slate-200/80 first:border-l first:rounded-l-2xl last:border-r last:rounded-r-2xl';
</script>

{#snippet sortBtn(key: Exclude<SortKey, 'none'>, label: string)}
	<button
		type="button"
		onclick={() => toggleSort(key)}
		class="inline-flex items-center gap-1.5 uppercase hover:text-slate-800 cursor-pointer"
	>
		<span>{label}</span>
		{#if sortKey === key}
			{#if sortDir === 'asc'}
				<ArrowUp class="w-3 h-3 text-[#5B4DFF]" />
			{:else}
				<ArrowDown class="w-3 h-3 text-[#5B4DFF]" />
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
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
				<UtensilsCrossed class="w-6 h-6 text-[#5B4DFF]" />
				<span>{i18n.isBangla ? 'মেনু ও লাইভ স্টক ম্যানেজমেন্ট' : 'Menu & Live Stock Management'}</span>
			</h1>
			<p class="text-xs text-slate-500 mt-0.5">
				{i18n.isBangla ? 'কিচেনে কোনো আইটেম শেষ হয়ে গেলে এক ক্লিকে ইনস্ট্যান্ট স্টক-আউট করুন এবং সহজেই পুনরায় চালু করুন' : 'Instant 1-click stock-out when kitchen items run out, and easily reactivate when ready'}
			</p>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<Button
				size="sm"
				onclick={() => goto('/merchant/menu/new')}
				class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-9 gap-1.5 text-xs font-bold cursor-pointer"
			>
				<Plus class="w-4 h-4" /> {i18n.isBangla ? 'নতুন ডিশ যোগ করুন' : 'Add New Dish'}
			</Button>
			<Button
				variant="outline"
				size="sm"
				class="rounded-xl border-slate-200 text-slate-700 hover:bg-slate-50 h-9 gap-1.5 cursor-pointer"
				onclick={loadMenu}
				disabled={loading}
			>
				<RotateCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-[#5B4DFF]' : ''}" />
				<span class="text-xs">{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}</span>
			</Button>
		</div>
	</div>

	<MenuTabs />

	<!-- KPI strip -->
	<div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
		<div class="bg-white rounded-2xl border border-slate-200/80 p-4 flex items-center justify-between shadow-xs">
			<div>
				<p class="text-[11px] font-bold text-slate-500">{i18n.isBangla ? 'মোট ডিশ' : 'Total Dishes'}</p>
				<p class="text-2xl font-black text-slate-900 font-mono mt-0.5">{totalDishes}</p>
			</div>
			<div class="w-10 h-10 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center">
				<UtensilsCrossed class="w-5 h-5" />
			</div>
		</div>
		<div class="bg-white rounded-2xl border border-slate-200/80 p-4 flex items-center justify-between shadow-xs">
			<div>
				<p class="text-[11px] font-bold text-slate-500">{i18n.isBangla ? 'ইন-স্টক' : 'In Stock'}</p>
				<p class="text-2xl font-black text-emerald-600 font-mono mt-0.5">{inStockCount}</p>
			</div>
			<div class="w-10 h-10 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
				<CheckCircle2 class="w-5 h-5" />
			</div>
		</div>
		<div class="bg-white rounded-2xl border border-slate-200/80 p-4 flex items-center justify-between shadow-xs">
			<div>
				<p class="text-[11px] font-bold text-slate-500">{i18n.isBangla ? 'স্টক-আউট' : 'Out of Stock'}</p>
				<p class="text-2xl font-black text-rose-600 font-mono mt-0.5">{outOfStockCount}</p>
			</div>
			<div class="w-10 h-10 rounded-xl bg-rose-50 text-rose-600 flex items-center justify-center">
				<AlertCircle class="w-5 h-5" />
			</div>
		</div>
		<div class="bg-white rounded-2xl border border-slate-200/80 p-4 flex items-center justify-between shadow-xs">
			<div>
				<p class="text-[11px] font-bold text-slate-500">{i18n.isBangla ? 'ক্যাটাগরি' : 'Categories'}</p>
				<p class="text-2xl font-black text-slate-900 font-mono mt-0.5">{realCategories.length}</p>
			</div>
			<div class="w-10 h-10 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center">
				<Layers class="w-5 h-5" />
			</div>
		</div>
	</div>

	<!-- Search & filters -->
	<div class="flex flex-col lg:flex-row lg:items-center justify-between gap-3 bg-white p-3 rounded-2xl border border-slate-200/80 shadow-xs">
		<div class="flex flex-col sm:flex-row gap-2 flex-1">
			<div class="relative flex-1 max-w-md">
				<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
				<input
					type="text"
					bind:value={searchQuery}
					placeholder={i18n.isBangla ? 'ডিশের নাম, বিবরণ বা ক্যাটাগরি খুঁজুন...' : 'Search dish name, description, or category...'}
					class="w-full h-9 pl-9 pr-8 rounded-xl border border-slate-200 bg-slate-50/70 focus:bg-white focus:border-[#5B4DFF] focus:outline-none text-xs"
				/>
				{#if searchQuery}
					<button
						type="button"
						onclick={() => (searchQuery = '')}
						class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 cursor-pointer"
						title={i18n.isBangla ? 'ক্লিয়ার' : 'Clear'}
					>
						<X class="w-3.5 h-3.5" />
					</button>
				{/if}
			</div>

			<select
				bind:value={categoryFilter}
				class="h-9 px-3 rounded-xl border border-slate-200 bg-white text-xs font-semibold text-slate-700 focus:border-[#5B4DFF] focus:outline-none"
			>
				<option value="">{i18n.isBangla ? 'সব ক্যাটাগরি' : 'All Categories'}</option>
				{#each categories as c (c.id)}
					<option value={c.id}>{i18n.isBangla ? (c.name_bn || c.name) : c.name}</option>
				{/each}
			</select>
		</div>

		<div class="flex items-center gap-1.5 flex-wrap">
			<button
				type="button"
				onclick={() => (availabilityFilter = 'all')}
				class="px-3 py-1.5 rounded-xl text-xs font-bold transition-colors cursor-pointer {availabilityFilter === 'all'
					? 'bg-[#5B4DFF] text-white shadow-xs'
					: 'bg-slate-100 text-slate-600 hover:bg-slate-200/70'}"
			>
				{i18n.isBangla ? 'সব' : 'All'} ({totalDishes})
			</button>
			<button
				type="button"
				onclick={() => (availabilityFilter = 'in_stock')}
				class="px-3 py-1.5 rounded-xl text-xs font-bold transition-colors cursor-pointer {availabilityFilter === 'in_stock'
					? 'bg-emerald-600 text-white shadow-xs'
					: 'bg-emerald-50 text-emerald-700 hover:bg-emerald-100'}"
			>
				{i18n.isBangla ? 'ইন-স্টক' : 'In Stock'} ({inStockCount})
			</button>
			<button
				type="button"
				onclick={() => (availabilityFilter = 'out_of_stock')}
				class="px-3 py-1.5 rounded-xl text-xs font-bold transition-colors cursor-pointer {availabilityFilter === 'out_of_stock'
					? 'bg-rose-600 text-white shadow-xs'
					: 'bg-rose-50 text-rose-700 hover:bg-rose-100'}"
			>
				{i18n.isBangla ? 'স্টক-আউট' : 'Out of Stock'} ({outOfStockCount})
			</button>
		</div>
	</div>

	<!-- Product list -->
	{#if loading}
		<div class="py-24 text-center bg-white rounded-2xl border border-slate-200/80">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">{i18n.isBangla ? 'মেনু লোড হচ্ছে...' : 'Loading menu...'}</p>
		</div>
	{:else if items.length === 0}
		<div class="p-16 rounded-2xl border border-slate-200/80 bg-white text-center space-y-4 shadow-xs">
			<UtensilsCrossed class="w-12 h-12 text-slate-300 mx-auto" />
			<p class="text-base font-bold text-slate-800">{i18n.isBangla ? 'কোনো ডিশ পাওয়া যায়নি' : 'No dishes found'}</p>
			<p class="text-xs text-slate-500">{i18n.isBangla ? 'প্রথমে একটি ক্যাটাগরি বানান, তারপর ডিশ যোগ করুন' : 'Create a category first, then add dishes to your menu'}</p>
			<div class="flex justify-center gap-2">
				<Button
					variant="outline"
					size="sm"
					onclick={() => goto('/merchant/menu/categories/new')}
					class="rounded-xl text-xs cursor-pointer"
				>
					{i18n.isBangla ? 'নতুন ক্যাটাগরি' : 'New Category'}
				</Button>
				<Button
					size="sm"
					onclick={() => goto('/merchant/menu/new')}
					class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
				>
					{i18n.isBangla ? 'নতুন ডিশ' : 'New Dish'}
				</Button>
			</div>
		</div>
	{:else if rows.length === 0}
		<div class="p-14 rounded-2xl border border-slate-200/80 bg-white text-center space-y-3 shadow-xs">
			<Search class="w-10 h-10 text-slate-300 mx-auto" />
			<p class="text-sm font-bold text-slate-800">{i18n.isBangla ? 'আপনার সার্চ বা ফিল্টার অনুযায়ী কোনো ডিশ পাওয়া যায়নি' : 'No dishes match your search or filter'}</p>
			<Button variant="outline" size="sm" onclick={resetFilters} class="rounded-xl text-xs cursor-pointer">
				{i18n.isBangla ? 'ফিল্টার রিসেট করুন' : 'Reset Filters'}
			</Button>
		</div>
	{:else}
		<div class="overflow-x-auto">
			<table class="w-full min-w-[960px] border-separate border-spacing-y-2 text-sm">
				<thead>
					<tr>
						<th class={th}>{i18n.isBangla ? 'ছবি' : 'Photo'}</th>
						<th class={th}>{@render sortBtn('name', i18n.isBangla ? 'ডিশের নাম' : 'Dish Name')}</th>
						<th class={th}>{i18n.isBangla ? 'ক্যাটাগরি' : 'Category'}</th>
						<th class={th}>{@render sortBtn('price', i18n.isBangla ? 'মূল্য' : 'Price')}</th>
						<th class={th}>{@render sortBtn('stock', i18n.isBangla ? 'স্টক' : 'Stock')}</th>
						<th class={th}>{i18n.isBangla ? 'প্রস্তুতি' : 'Prep Time'}</th>
						<th class="{th} text-center min-w-[140px]">{i18n.isBangla ? 'লাইভ স্টক' : 'Live Status'}</th>
						<th class="{th} text-right">{i18n.isBangla ? 'অ্যাকশন' : 'Action'}</th>
					</tr>
				</thead>
				<tbody>
					{#each rows as item (item.id)}
						<tr class="group">
							<!-- Image -->
							<td class="{td} {item.is_available ? 'bg-white' : 'bg-rose-50/40'} w-[88px]">
								<label
									class="relative block w-14 h-14 rounded-xl overflow-hidden border border-slate-200 hover:border-[#5B4DFF] cursor-pointer"
									title={i18n.isBangla ? 'ছবি বদলান' : 'Change photo'}
								>
									<input
										type="file"
										accept="image/jpeg,image/png,image/webp,image/gif"
										class="hidden"
										onchange={(e) => handleItemImageUpload(e, item)}
									/>
									{#if item.image_url}
										<img src={item.image_url} alt={item.name} class="w-full h-full object-cover" />
									{:else}
										<div class="w-full h-full bg-slate-50 flex items-center justify-center">
											<ImagePlus class="w-5 h-5 text-slate-300" />
										</div>
									{/if}
									{#if uploadingItemId === item.id}
										<div class="absolute inset-0 bg-black/40 flex items-center justify-center">
											<RefreshCw class="w-4 h-4 text-white animate-spin" />
										</div>
									{/if}
								</label>
							</td>

							<!-- Name -->
							<td class="{td} {item.is_available ? 'bg-white' : 'bg-rose-50/40'} max-w-[280px]">
								<p class="font-bold text-slate-900 leading-snug">{item.name}</p>
								{#if item.name_bn && item.name_bn !== item.name}
									<p class="text-xs text-slate-500 mt-0.5">{item.name_bn}</p>
								{/if}
								<div class="flex items-center gap-1.5 mt-1.5">
									{#if item.food_type === 'VEG'}
										<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px]">VEG</Badge>
									{:else if item.food_type === 'SPICY'}
										<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-[10px] flex items-center gap-1">
											<Flame class="w-2.5 h-2.5 text-amber-500" />
											<span>SPICY</span>
										</Badge>
									{:else}
										<Badge class="bg-violet-50 text-[#5B4DFF] border-violet-200 text-[10px]">NON-VEG</Badge>
									{/if}
								</div>
							</td>

							<!-- Category -->
							<td class="{td} {item.is_available ? 'bg-white' : 'bg-rose-50/40'} text-xs font-semibold text-slate-700 uppercase">
								{item.category_name || '—'}
							</td>

							<!-- Price -->
							<td class="{td} {item.is_available ? 'bg-white' : 'bg-rose-50/40'} whitespace-nowrap">
								<span class="font-black font-mono text-[#5B4DFF]">৳{item.base_price}</span>
								{#if item.compare_at_price && item.compare_at_price > item.base_price}
									<span class="block text-[11px] font-mono text-slate-400 line-through">৳{item.compare_at_price}</span>
								{/if}
							</td>

							<!-- Stock pill -->
							<td class="{td} {item.is_available ? 'bg-white' : 'bg-rose-50/40'}">
								{#if item.is_available}
									<span class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-emerald-200 bg-emerald-50 text-emerald-700 text-xs font-bold whitespace-nowrap">
										{i18n.isBangla ? 'ইন-স্টক' : 'In Stock'}{#if item.stock_quantity !== null}<span class="font-mono"> · {item.stock_quantity}</span>{/if}
									</span>
								{:else}
									<span class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-rose-200 bg-rose-50 text-rose-700 text-xs font-bold whitespace-nowrap">
										{i18n.isBangla ? 'স্টক-আউট' : 'Out of Stock'}
									</span>
								{/if}
							</td>

							<!-- Prep time -->
							<td class="{td} {item.is_available ? 'bg-white' : 'bg-rose-50/40'} whitespace-nowrap">
								{#if item.prep_time_min !== null}
									<span class="inline-flex items-center gap-1 text-xs text-slate-600">
										<Clock class="w-3 h-3" />
										{item.prep_time_min} {i18n.isBangla ? 'মি.' : 'min'}
									</span>
								{:else}
									<span class="text-xs text-slate-400">—</span>
								{/if}
							</td>

							<!-- Availability switch / Live stock button -->
							<td class="{td} {item.is_available ? 'bg-white' : 'bg-rose-50/40'} text-center whitespace-nowrap">
								<button
									type="button"
									onclick={() => openStockConfirm(item)}
									disabled={updatingItemId === item.id}
									title={item.is_available ? (i18n.isBangla ? 'ক্লিক করলে স্টক-আউট কনফার্মেশন আসবে' : 'Click to mark Out of Stock') : (i18n.isBangla ? 'ক্লিক করলে লাইভ চালু কনফার্মেশন আসবে' : 'Click to reactivate In Stock')}
									class="inline-flex items-center gap-2 px-3 py-1.5 rounded-full border text-xs font-bold transition-all cursor-pointer select-none active:scale-95 disabled:opacity-50 {item.is_available
										? 'bg-emerald-500/10 hover:bg-emerald-500/20 border-emerald-400/40 text-emerald-700 shadow-xs'
										: 'bg-rose-500/10 hover:bg-rose-500/20 border-rose-400/40 text-rose-700 shadow-xs'}"
								>
									<!-- Animated Switch Track & Knob -->
									<div
										class="w-8 h-4.5 rounded-full p-0.5 transition-colors flex items-center {item.is_available ? 'bg-emerald-600 justify-end' : 'bg-slate-300 justify-start'}"
									>
										<div class="w-3.5 h-3.5 rounded-full bg-white shadow-sm flex items-center justify-center">
											{#if updatingItemId === item.id}
												<RefreshCw class="w-2 h-2 text-slate-500 animate-spin" />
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
											<span class="text-xs font-bold text-emerald-800">{i18n.isBangla ? 'চালু' : 'Active'}</span>
										{:else}
											<span class="inline-flex rounded-full h-2 w-2 bg-rose-500"></span>
											<span class="text-xs font-bold text-rose-800">{i18n.isBangla ? 'বন্ধ' : 'Inactive'}</span>
										{/if}
									</div>
								</button>
							</td>

							<!-- Actions -->
							<td class="{td} {item.is_available ? 'bg-white' : 'bg-rose-50/40'} text-right">
								<DropdownMenu.Root>
									<DropdownMenu.Trigger
										class="inline-flex items-center justify-center w-8 h-8 rounded-lg text-slate-600 hover:bg-slate-100 cursor-pointer"
										aria-label={i18n.isBangla ? 'অ্যাকশন' : 'Action'}
									>
										{#if generatingItemId === item.id}
											<RefreshCw class="w-4 h-4 animate-spin text-[#5B4DFF]" />
										{:else}
											<MoreVertical class="w-4 h-4" />
										{/if}
									</DropdownMenu.Trigger>
									<DropdownMenu.Content align="end" class="w-48">
										<DropdownMenu.Item onSelect={() => goto(`/merchant/menu/${item.id}/edit`)}>
											<Pencil class="w-3.5 h-3.5" /> {i18n.isBangla ? 'এডিট করুন' : 'Edit Dish'}
										</DropdownMenu.Item>
										<DropdownMenu.Item
											onSelect={() => generateAIDescription(item)}
											disabled={generatingItemId === item.id}
										>
											<Sparkles class="w-3.5 h-3.5" /> {i18n.isBangla ? 'AI বিবরণ তৈরি' : 'Generate AI Description'}
										</DropdownMenu.Item>
										<DropdownMenu.Separator />
										<DropdownMenu.Item variant="destructive" onSelect={() => deleteProduct(item)}>
											<Trash2 class="w-3.5 h-3.5" /> {i18n.isBangla ? 'মুছে ফেলুন' : 'Delete Dish'}
										</DropdownMenu.Item>
									</DropdownMenu.Content>
								</DropdownMenu.Root>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>

		<p class="text-[11px] text-slate-500">
			{i18n.isBangla
				? `${rows.length} টি ডিশ দেখানো হচ্ছে${hasActiveFilter ? ` (মোট ${totalDishes} টির মধ্যে)` : ''}`
				: `Showing ${rows.length} ${rows.length === 1 ? 'dish' : 'dishes'}${hasActiveFilter ? ` (out of ${totalDishes})` : ''}`}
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
	<Dialog.Content class="sm:max-w-md rounded-3xl p-6 bg-white border border-slate-200 shadow-2xl">
		{#if confirmTargetItem}
			{@const isTurningOff = confirmTargetItem.is_available}
			<Dialog.Header>
				<Dialog.Title class="flex items-center gap-3 text-base font-black text-slate-900">
					{#if isTurningOff}
						<span class="w-10 h-10 rounded-2xl bg-rose-100/80 text-rose-600 flex items-center justify-center shrink-0">
							<AlertCircle class="w-5 h-5" />
						</span>
						<span>{i18n.isBangla ? 'ডিশটি স্টক-আউট করতে চান?' : 'Mark dish as Out of Stock?'}</span>
					{:else}
						<span class="w-10 h-10 rounded-2xl bg-emerald-100/80 text-emerald-600 flex items-center justify-center shrink-0">
							<CheckCircle2 class="w-5 h-5" />
						</span>
						<span>{i18n.isBangla ? 'ডিশটি লাইভ চালু করতে চান?' : 'Reactivate dish to In Stock?'}</span>
					{/if}
				</Dialog.Title>
				<Dialog.Description class="text-xs text-slate-600 pt-3 leading-relaxed">
					<!-- Dish Preview Card -->
					<div class="flex items-center gap-3 p-3 my-2 rounded-2xl border {isTurningOff ? 'bg-rose-50/50 border-rose-200/80' : 'bg-emerald-50/50 border-emerald-200/80'}">
						{#if confirmTargetItem.image_url}
							<img src={confirmTargetItem.image_url} alt={confirmTargetItem.name} class="w-12 h-12 rounded-xl object-cover border border-slate-200" />
						{:else}
							<div class="w-12 h-12 rounded-xl bg-white flex items-center justify-center border border-slate-200 text-slate-400">
								<UtensilsCrossed class="w-5 h-5" />
							</div>
						{/if}
						<div class="min-w-0 flex-1">
							<p class="font-bold text-slate-900 truncate">{confirmTargetItem.name}</p>
							{#if confirmTargetItem.name_bn && confirmTargetItem.name_bn !== confirmTargetItem.name}
								<p class="text-[11px] text-slate-500 truncate">{confirmTargetItem.name_bn}</p>
							{/if}
							<p class="text-xs font-mono font-bold text-[#5B4DFF] mt-0.5">৳{confirmTargetItem.base_price}</p>
						</div>
						<div class="text-right shrink-0">
							{#if isTurningOff}
								<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[11px] font-bold bg-rose-100 text-rose-700">
									{i18n.isBangla ? 'স্টক-আউট হবে' : 'Will be Out of Stock'}
								</span>
							{:else}
								<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[11px] font-bold bg-emerald-100 text-emerald-700">
									{i18n.isBangla ? 'ইন-স্টক হবে' : 'Will be In Stock'}
								</span>
							{/if}
						</div>
					</div>

					<p class="text-slate-600 mt-2 text-xs">
						{#if isTurningOff}
							{i18n.isBangla
								? 'স্টক-আউট নিশ্চিত করলে ডিশটি তাৎক্ষণিকভাবে অ্যাপে "স্টক শেষ" হিসেবে দেখাবে এবং গ্রাহকরা এটি নতুন করে অর্ডার করতে পারবেন না।'
								: 'Marking this dish out of stock will immediately hide it from customer orders on the live app.'}
						{:else}
							{i18n.isBangla
								? 'লাইভ চালু করলে ডিশটি তাৎক্ষণিকভাবে অ্যাপে "ইন-স্টক" হিসেবে সবার সামনে চলে আসবে এবং গ্রাহকরা সরাসরি অর্ডার করতে পারবেন।'
								: 'Reactivating this dish will make it immediately available for customers to order on the live app.'}
						{/if}
					</p>
				</Dialog.Description>
			</Dialog.Header>

			<Dialog.Footer class="flex sm:justify-end gap-2 pt-4 border-t border-slate-100">
				<Button
					type="button"
					variant="outline"
					size="sm"
					disabled={confirmingState}
					onclick={() => (confirmTargetItem = null)}
					class="rounded-xl text-xs font-semibold cursor-pointer px-4"
				>
					{i18n.isBangla ? 'বাতিল' : 'Cancel'}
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
						<span>{i18n.isBangla ? 'আপডেট হচ্ছে...' : 'Updating...'}</span>
					{:else if isTurningOff}
						<span>{i18n.isBangla ? 'হ্যাঁ, স্টক-আউট করুন' : 'Yes, Mark Out of Stock'}</span>
					{:else}
						<span>{i18n.isBangla ? 'হ্যাঁ, লাইভ চালু করুন' : 'Yes, Make In Stock'}</span>
					{/if}
				</Button>
			</Dialog.Footer>
		{/if}
	</Dialog.Content>
</Dialog.Root>
