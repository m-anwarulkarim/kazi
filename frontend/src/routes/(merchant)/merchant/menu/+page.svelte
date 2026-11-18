<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import {
		UtensilsCrossed,
		CheckCircle2,
		AlertCircle,
		RotateCw,
		Sparkles,
		Flame,
		Check,
		X,
		ImagePlus,
		RefreshCw,
		Plus,
		Pencil,
		Trash2,
		FolderPlus,
		Search,
		Clock,
		Package,
		Layers,
		Upload
	} from 'lucide-svelte';

	type DietaryType = 'NON_VEG' | 'VEG' | 'SPICY';
	type AvailabilityFilter = 'all' | 'in_stock' | 'out_of_stock';

	interface RawProduct {
		id: string;
		merchant_id?: string;
		category_id?: string | null;
		name?: string;
		name_bn?: string;
		description?: string;
		description_bn?: string;
		price?: number;
		compare_at_price?: number | null;
		image_url?: string;
		image_urls?: string[];
		stock_quantity?: number | null;
		prep_time_min?: number | null;
		dietary_tags?: string[];
		spicy_level?: string;
		is_available?: boolean;
	}

	interface RawCategory {
		id?: string;
		category_id?: string;
		merchant_id?: string;
		restaurant_id?: string;
		name?: string;
		name_bn?: string;
		sort_order?: number;
		is_active?: boolean;
		products?: RawProduct[];
		items?: RawProduct[];
	}

	interface MenuItem {
		id: string;
		restaurant_id: string;
		category_id: string;
		name: string;
		description: string;
		image_url: string;
		base_price: number; // BDT
		compare_at_price: number | null; // BDT or null
		prep_time_min: number | null;
		stock_quantity: number | null;
		dietary_tags: string[];
		food_type: DietaryType;
		spicy_level: string;
		is_available: boolean;
	}

	interface CategoryWithItems {
		id: string;
		restaurant_id: string;
		name: string;
		items: MenuItem[];
	}

	interface ProductFormState {
		name: string;
		description: string;
		price: number;
		compare_at_price: number | '';
		category_id: string;
		image_url: string;
		prep_time_min: number | '';
		stock_quantity: number | '';
		dietary_type: DietaryType;
	}

	let categories = $state<CategoryWithItems[]>([]);
	let loading = $state(true);
	let merchantId = $state<string | null>(null);
	let updatingItemId = $state<string | null>(null);
	let uploadingItemId = $state<string | null>(null);
	let uploadingModalImage = $state(false);
	let generatingItemId = $state<string | null>(null);

	// Search & Filter State
	let searchQuery = $state('');
	let availabilityFilter = $state<AvailabilityFilter>('all');

	// Product CRUD Modal State
	let showProductModal = $state(false);
	let editingProductId = $state<string | null>(null);
	let savingProduct = $state(false);
	let prodForm = $state<ProductFormState>({
		name: '',
		description: '',
		price: 250,
		compare_at_price: '',
		category_id: '',
		image_url: '',
		prep_time_min: 20,
		stock_quantity: 50,
		dietary_type: 'NON_VEG'
	});

	// Category Create / Inline Edit / Delete State
	let showCatModal = $state(false);
	let newCatName = $state('');
	let savingCat = $state(false);
	let editingCatId = $state<string | null>(null);
	let editingCatName = $state('');
	let updatingCatId = $state<string | null>(null);
	let deletingCatId = $state<string | null>(null);

	// Derived Summary KPIs & Filtered View
	let allItems = $derived(categories.flatMap((c) => c.items));
	let totalDishes = $derived(allItems.length);
	let inStockCount = $derived(allItems.filter((i) => i.is_available).length);
	let outOfStockCount = $derived(allItems.filter((i) => !i.is_available).length);
	let realCategories = $derived(categories.filter((c) => c.id !== 'uncategorized'));
	let totalCategoriesCount = $derived(realCategories.length);

	let hasActiveFilter = $derived(searchQuery.trim().length > 0 || availabilityFilter !== 'all');

	let filteredCategories = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return categories
			.map((cat) => {
				const catNameMatches = q.length > 0 && cat.name.toLowerCase().includes(q);
				const items = cat.items.filter((item) => {
					if (availabilityFilter === 'in_stock' && !item.is_available) return false;
					if (availabilityFilter === 'out_of_stock' && item.is_available) return false;
					if (q.length > 0 && !catNameMatches) {
						const nameMatch = item.name.toLowerCase().includes(q);
						const descMatch = (item.description || '').toLowerCase().includes(q);
						const tagMatch = item.dietary_tags.some((t) => t.toLowerCase().includes(q));
						if (!nameMatch && !descMatch && !tagMatch) return false;
					}
					return true;
				});
				return { ...cat, items };
			})
			.filter((cat) => (hasActiveFilter ? cat.items.length > 0 : true));
	});

	function detectDietaryType(tags: string[]): DietaryType {
		const lower = tags.map((t) => t.toLowerCase());
		if (lower.includes('veg') || lower.includes('vegetarian')) return 'VEG';
		if (lower.includes('spicy')) return 'SPICY';
		return 'NON_VEG';
	}

	function dietaryTypeToTags(type: DietaryType): string[] {
		if (type === 'VEG') return ['veg'];
		if (type === 'SPICY') return ['spicy'];
		return ['non_veg'];
	}

	function openAddProduct(defaultCategoryId?: string) {
		editingProductId = null;
		const validDefault =
			defaultCategoryId && defaultCategoryId !== 'uncategorized'
				? defaultCategoryId
				: realCategories[0]?.id || '';
		prodForm = {
			name: '',
			description: '',
			price: 250,
			compare_at_price: '',
			category_id: validDefault,
			image_url: '',
			prep_time_min: 20,
			stock_quantity: 50,
			dietary_type: 'NON_VEG'
		};
		showProductModal = true;
	}

	function openEditProduct(item: MenuItem) {
		editingProductId = item.id;
		prodForm = {
			name: item.name,
			description: item.description || '',
			price: item.base_price,
			compare_at_price: item.compare_at_price ?? '',
			category_id: item.category_id && item.category_id !== 'uncategorized' ? item.category_id : '',
			image_url: item.image_url || '',
			prep_time_min: item.prep_time_min !== null ? item.prep_time_min : '',
			stock_quantity: item.stock_quantity !== null ? item.stock_quantity : '',
			dietary_type: item.food_type
		};
		showProductModal = true;
	}

	async function handleModalImageUpload(event: Event) {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;

		if (file.size > 5 * 1024 * 1024) {
			toast.error('ছবির সাইজ ৫MB এর বেশি হতে পারবে না');
			input.value = '';
			return;
		}

		try {
			uploadingModalImage = true;
			const formData = new FormData();
			formData.append('file', file);
			const uploadRes = await api.upload<{ url: string }>('/upload?folder=menu', formData);
			if (uploadRes.success && uploadRes.data?.url) {
				prodForm.image_url = uploadRes.data.url;
				toast.success('ছবি আপলোড হয়েছে!');
			} else {
				toast.error(uploadRes.error || 'ছবি আপলোড ব্যর্থ');
			}
		} catch {
			toast.error('ছবি আপলোড করতে সার্ভার ত্রুটি');
		} finally {
			uploadingModalImage = false;
			input.value = '';
		}
	}

	async function saveProduct() {
		const priceVal = Number(prodForm.price);
		if (!prodForm.name.trim() || !Number.isFinite(priceVal) || priceVal <= 0) {
			toast.error('ডিশের নাম ও সঠিক মূল্য দিন');
			return;
		}

		const payload: Record<string, unknown> = {
			name: prodForm.name.trim(),
			description: prodForm.description.trim(),
			price: priceVal,
			image_url: prodForm.image_url.trim(),
			dietary_tags: dietaryTypeToTags(prodForm.dietary_type)
		};

		if (prodForm.category_id && prodForm.category_id !== 'uncategorized') {
			payload.category_id = prodForm.category_id;
		}

		if (prodForm.compare_at_price !== '' && prodForm.compare_at_price !== null) {
			const cmpVal = Number(prodForm.compare_at_price);
			if (Number.isFinite(cmpVal) && cmpVal > 0) {
				payload.compare_at_price = cmpVal;
			}
		}

		if (prodForm.prep_time_min !== '' && prodForm.prep_time_min !== null) {
			const prepVal = Number(prodForm.prep_time_min);
			if (Number.isFinite(prepVal) && prepVal >= 0) {
				payload.prep_time_min = Math.round(prepVal);
			}
		}

		if (prodForm.stock_quantity !== '' && prodForm.stock_quantity !== null) {
			const stockVal = Number(prodForm.stock_quantity);
			if (Number.isFinite(stockVal) && stockVal >= 0) {
				payload.stock_quantity = Math.round(stockVal);
			}
		}

		savingProduct = true;
		try {
			const res = editingProductId
				? await api.put(`/restaurants/my/products/${editingProductId}`, payload)
				: await api.post('/restaurants/my/products', payload);
			if (res.success) {
				toast.success(editingProductId ? 'আইটেম আপডেট হয়েছে!' : 'নতুন আইটেম মেনুতে যোগ হয়েছে!');
				showProductModal = false;
				await loadMenu();
			} else {
				toast.error(res.error || 'আইটেম সংরক্ষণ করা যায়নি');
			}
		} catch {
			toast.error('সার্ভার ত্রুটি');
		} finally {
			savingProduct = false;
		}
	}

	async function deleteProduct(item: MenuItem) {
		if (!confirm(`"${item.name}" মেনু থেকে মুছে ফেলতে চান?`)) return;
		try {
			const res = await api.delete(`/restaurants/my/products/${item.id}`);
			if (res.success) {
				toast.success(`"${item.name}" মুছে ফেলা হয়েছে`);
				await loadMenu();
			} else {
				toast.error(res.error || 'মুছে ফেলা যায়নি');
			}
		} catch {
			toast.error('সার্ভার ত্রুটি');
		}
	}

	async function saveCategory() {
		const trimmed = newCatName.trim();
		if (!trimmed) return;
		savingCat = true;
		try {
			const res = await api.post('/restaurants/my/categories', {
				name: trimmed,
				name_bn: trimmed
			});
			if (res.success) {
				toast.success('নতুন ক্যাটাগরি তৈরি হয়েছে!');
				newCatName = '';
				showCatModal = false;
				await loadMenu();
			} else {
				toast.error(res.error || 'ক্যাটাগরি তৈরি করা যায়নি');
			}
		} catch {
			toast.error('সার্ভার ত্রুটি');
		} finally {
			savingCat = false;
		}
	}

	function startEditCategory(cat: CategoryWithItems) {
		if (cat.id === 'uncategorized') return;
		editingCatId = cat.id;
		editingCatName = cat.name;
	}

	function cancelEditCategory() {
		editingCatId = null;
		editingCatName = '';
	}

	async function saveCategoryRename(cat: CategoryWithItems) {
		if (cat.id === 'uncategorized') return;
		const trimmed = editingCatName.trim();
		if (!trimmed) {
			toast.error('ক্যাটাগরির নাম খালি রাখা যাবে না');
			return;
		}
		updatingCatId = cat.id;
		try {
			const res = await api.put(`/restaurants/my/categories/${cat.id}`, {
				name: trimmed,
				name_bn: trimmed
			});
			if (res.success) {
				toast.success('ক্যাটাগরির নাম আপডেট হয়েছে!');
				editingCatId = null;
				editingCatName = '';
				await loadMenu();
			} else {
				toast.error(res.error || 'ক্যাটাগরি আপডেট করা যায়নি');
			}
		} catch {
			toast.error('সার্ভার ত্রুটি');
		} finally {
			updatingCatId = null;
		}
	}

	async function deleteCategory(cat: CategoryWithItems) {
		if (cat.id === 'uncategorized') return;
		const itemNote =
			cat.items.length > 0
				? ` (এই ক্যাটাগরিতে ${cat.items.length}টি ডিশ রয়েছে — সেগুলো আনক্যাটাগরাইজড হয়ে যাবে)`
				: '';
		if (!confirm(`"${cat.name}" ক্যাটাগরি মুছে ফেলতে চান?${itemNote}`)) return;

		deletingCatId = cat.id;
		try {
			const res = await api.delete(`/restaurants/my/categories/${cat.id}`);
			if (res.success) {
				toast.success(`"${cat.name}" ক্যাটাগরি মুছে ফেলা হয়েছে`);
				await loadMenu();
			} else {
				toast.error(res.error || 'ক্যাটাগরি মুছে ফেলা যায়নি');
			}
		} catch {
			toast.error('সার্ভার ত্রুটি');
		} finally {
			deletingCatId = null;
		}
	}

	async function generateAIDescription(item: MenuItem) {
		try {
			generatingItemId = item.id;
			const res = await api.post<{
				description: string;
				tagline?: string;
				suggested_tags?: string[];
			}>('/ai/merchant/menu-gen', {
				item_name: item.name,
				food_type: item.food_type,
				spicy_level: item.spicy_level,
				price: item.base_price,
				language: i18n.locale
			});

			if (res.success && res.data?.description) {
				const newDesc = res.data.description;
				const saveRes = await api.put(`/restaurants/my/products/${item.id}`, {
					description: newDesc
				});
				item.description = newDesc;
				if (saveRes.success) {
					toast.success(`"${item.name}"-এর জন্য AI বিবরণ তৈরি ও সেভ হয়েছে!`);
				} else {
					toast.info('AI বিবরণ তৈরি হয়েছে (লোকাল প্রিভিউ)');
				}
			} else {
				toast.error(res.error || 'AI বিবরণ তৈরি করা যায়নি');
			}
		} catch {
			toast.error('AI সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে');
		} finally {
			generatingItemId = null;
		}
	}

	async function handleItemImageUpload(event: Event, item: MenuItem) {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;

		if (file.size > 5 * 1024 * 1024) {
			toast.error('ছবির সাইজ ৫MB এর বেশি হতে পারবে না');
			input.value = '';
			return;
		}

		try {
			uploadingItemId = item.id;
			const formData = new FormData();
			formData.append('file', file);

			const uploadRes = await api.upload<{ url: string }>('/upload?folder=menu', formData);
			if (!uploadRes.success || !uploadRes.data?.url) {
				toast.error('ছবি আপলোড ব্যর্থ');
				return;
			}

			const updateRes = await api.put(`/restaurants/my/products/${item.id}`, {
				image_url: uploadRes.data.url
			});
			if (updateRes.success) {
				item.image_url = uploadRes.data.url;
				toast.success(`"${item.name}" এর ছবি আপডেট হয়েছে!`);
			} else {
				toast.error('আইটেম আপডেট ব্যর্থ');
			}
		} catch {
			toast.error('সার্ভার এরর');
		} finally {
			uploadingItemId = null;
			input.value = '';
		}
	}

	async function fetchMerchantId() {
		try {
			const res = await api.get<{ id: string }>('/restaurants/my');
			if (res.success && res.data) {
				merchantId = res.data.id;
			}
		} catch (e) {
			console.warn('Failed to fetch merchant profile', e);
		}
	}

	async function loadMenu() {
		try {
			loading = true;
			const res = await api.get<RawCategory[]>('/restaurants/my/menu');
			if (res.success && Array.isArray(res.data)) {
				categories = res.data.map((cat) => {
					const rawCatId = cat.id || cat.category_id || '';
					const catId =
						!rawCatId || rawCatId === '00000000-0000-0000-0000-000000000000'
							? 'uncategorized'
							: rawCatId;
					const rawProducts = cat.products || cat.items || [];
					return {
						id: catId,
						restaurant_id: cat.merchant_id || cat.restaurant_id || merchantId || '',
						name: cat.name || cat.name_bn || (catId === 'uncategorized' ? 'ক্যাটাগরিবিহীন আইটেম' : 'মেনু ক্যাটাগরি'),
						items: rawProducts.map((p) => {
							const tags = Array.isArray(p.dietary_tags) ? p.dietary_tags.map((t) => String(t)) : [];
							const foodType = detectDietaryType(tags);
							const compareAtPaisa = p.compare_at_price;
							const compareAtBdt =
								compareAtPaisa != null && Number(compareAtPaisa) > 0
									? Math.round(Number(compareAtPaisa) / 100)
									: null;
							return {
								id: p.id,
								restaurant_id: p.merchant_id || merchantId || '',
								category_id: p.category_id || catId,
								name: p.name || p.name_bn || '',
								description: p.description_bn || p.description || '',
								image_url:
									p.image_url ||
									(Array.isArray(p.image_urls) && p.image_urls.length > 0 ? p.image_urls[0] : '') ||
									'',
								base_price: Math.round(Number(p.price || 0) / 100),
								compare_at_price: compareAtBdt,
								prep_time_min: p.prep_time_min != null ? Number(p.prep_time_min) : null,
								stock_quantity: p.stock_quantity != null ? Number(p.stock_quantity) : null,
								dietary_tags: tags,
								food_type: foodType,
								spicy_level: p.spicy_level || (foodType === 'SPICY' ? 'SPICY' : ''),
								is_available: p.is_available ?? true
							};
						})
					};
				});
			}
		} catch {
			toast.error('মেনু আইটেম লোড করতে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	async function toggleAvailability(item: MenuItem) {
		const targetMerchantId = merchantId || item.restaurant_id;
		if (!targetMerchantId) {
			toast.error('মার্চেন্ট আইডি পাওয়া যায়নি');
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
					toast.success(`"${item.name}" এখন ইন-স্টক (গ্রাহকরা অর্ডার করতে পারবেন)`);
				} else {
					toast.warning(`"${item.name}" স্টক-আউট করা হয়েছে (গ্রাহকরা দেখতে পাবেন স্টক শেষ)`);
				}
			} else {
				toast.error(res.error || 'স্টক আপডেট ব্যর্থ হয়েছে');
			}
		} catch {
			toast.error('সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে');
		} finally {
			updatingItemId = null;
		}
	}

	onMount(async () => {
		await Promise.all([fetchMerchantId(), loadMenu()]);
	});
</script>

<div class="space-y-6">
	<!-- Page Header -->
	<div class="flex flex-wrap items-center justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
				<UtensilsCrossed class="w-6 h-6 text-[#5B4DFF]" />
				<span>মেনু ও লাইভ স্টক ম্যানেজমেন্ট</span>
			</h1>
			<p class="text-xs text-slate-500 mt-0.5">
				কিচেনে কোনো আইটেম শেষ হয়ে গেলে এক ক্লিকে ইনস্ট্যান্ট স্টক-আউট করুন এবং সহজেই পুনরায় চালু করুন
			</p>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<Button
				size="sm"
				onclick={() => openAddProduct()}
				class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-9 gap-1.5 text-xs font-bold cursor-pointer"
			>
				<Plus class="w-4 h-4" /> নতুন ডিশ যোগ করুন
			</Button>
			<Button
				variant="outline"
				size="sm"
				onclick={() => (showCatModal = !showCatModal)}
				class="rounded-xl border-slate-200 h-9 gap-1.5 text-xs font-bold cursor-pointer"
			>
				<FolderPlus class="w-3.5 h-3.5" /> ক্যাটাগরি
			</Button>
			<Button
				variant="outline"
				size="sm"
				class="rounded-xl border-slate-200 text-slate-700 hover:bg-slate-50 h-9 gap-1.5 cursor-pointer"
				onclick={loadMenu}
				disabled={loading}
			>
				<RotateCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-[#5B4DFF]' : ''}" />
				<span class="text-xs">রিফ্রেশ</span>
			</Button>
		</div>
	</div>

	<!-- Summary KPI Strip -->
	<div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
		<div class="bg-white rounded-2xl border border-slate-200/80 p-4 flex items-center justify-between shadow-xs">
			<div>
				<p class="text-[11px] font-bold text-slate-500">মোট ডিশ</p>
				<p class="text-2xl font-black text-slate-900 font-mono mt-0.5">{totalDishes}</p>
			</div>
			<div class="w-10 h-10 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center">
				<UtensilsCrossed class="w-5 h-5" />
			</div>
		</div>
		<div class="bg-white rounded-2xl border border-slate-200/80 p-4 flex items-center justify-between shadow-xs">
			<div>
				<p class="text-[11px] font-bold text-slate-500">ইন-স্টক</p>
				<p class="text-2xl font-black text-emerald-600 font-mono mt-0.5">{inStockCount}</p>
			</div>
			<div class="w-10 h-10 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
				<CheckCircle2 class="w-5 h-5" />
			</div>
		</div>
		<div class="bg-white rounded-2xl border border-slate-200/80 p-4 flex items-center justify-between shadow-xs">
			<div>
				<p class="text-[11px] font-bold text-slate-500">স্টক-আউট</p>
				<p class="text-2xl font-black text-rose-600 font-mono mt-0.5">{outOfStockCount}</p>
			</div>
			<div class="w-10 h-10 rounded-xl bg-rose-50 text-rose-600 flex items-center justify-center">
				<AlertCircle class="w-5 h-5" />
			</div>
		</div>
		<div class="bg-white rounded-2xl border border-slate-200/80 p-4 flex items-center justify-between shadow-xs">
			<div>
				<p class="text-[11px] font-bold text-slate-500">ক্যাটাগরি</p>
				<p class="text-2xl font-black text-slate-900 font-mono mt-0.5">{totalCategoriesCount}</p>
			</div>
			<div class="w-10 h-10 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center">
				<Layers class="w-5 h-5" />
			</div>
		</div>
	</div>

	<!-- Search Bar & Availability Filter Pills -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 bg-white p-3 rounded-2xl border border-slate-200/80 shadow-xs">
		<div class="relative flex-1 max-w-md">
			<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
			<input
				type="text"
				bind:value={searchQuery}
				placeholder="ডিশের নাম, বিবরণ বা ক্যাটাগরি খুঁজুন..."
				class="w-full h-9 pl-9 pr-8 rounded-xl border border-slate-200 bg-slate-50/70 focus:bg-white focus:border-[#5B4DFF] focus:outline-none text-xs"
			/>
			{#if searchQuery}
				<button
					type="button"
					onclick={() => (searchQuery = '')}
					class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 cursor-pointer"
					title="ক্লিয়ার"
				>
					<X class="w-3.5 h-3.5" />
				</button>
			{/if}
		</div>

		<div class="flex items-center gap-1.5 flex-wrap">
			<button
				type="button"
				onclick={() => (availabilityFilter = 'all')}
				class="px-3 py-1.5 rounded-xl text-xs font-bold transition-colors cursor-pointer {availabilityFilter === 'all'
					? 'bg-[#5B4DFF] text-white shadow-xs'
					: 'bg-slate-100 text-slate-600 hover:bg-slate-200/70'}"
			>
				সব ({totalDishes})
			</button>
			<button
				type="button"
				onclick={() => (availabilityFilter = 'in_stock')}
				class="px-3 py-1.5 rounded-xl text-xs font-bold transition-colors cursor-pointer {availabilityFilter === 'in_stock'
					? 'bg-emerald-600 text-white shadow-xs'
					: 'bg-emerald-50 text-emerald-700 hover:bg-emerald-100'}"
			>
				ইন-স্টক ({inStockCount})
			</button>
			<button
				type="button"
				onclick={() => (availabilityFilter = 'out_of_stock')}
				class="px-3 py-1.5 rounded-xl text-xs font-bold transition-colors cursor-pointer {availabilityFilter === 'out_of_stock'
					? 'bg-rose-600 text-white shadow-xs'
					: 'bg-rose-50 text-rose-700 hover:bg-rose-100'}"
			>
				স্টক-আউট ({outOfStockCount})
			</button>
		</div>
	</div>

	<!-- Add Category Inline Drawer -->
	{#if showCatModal}
		<div class="p-4 rounded-2xl border border-violet-200 bg-violet-50/50 flex flex-wrap items-center gap-3">
			<input
				bind:value={newCatName}
				placeholder="নতুন ক্যাটাগরির নাম (যেমন: বিরিয়ানি, পানীয়)"
				onkeydown={(e) => {
					if (e.key === 'Enter') saveCategory();
				}}
				class="flex-1 min-w-[200px] h-10 px-3 rounded-xl bg-white border border-slate-200 text-xs"
			/>
			<Button
				size="sm"
				onclick={saveCategory}
				disabled={savingCat || !newCatName.trim()}
				class="rounded-xl bg-[#5B4DFF] text-white text-xs font-bold cursor-pointer"
			>
				{savingCat ? 'সংরক্ষণ হচ্ছে...' : 'তৈরি করুন'}
			</Button>
			<Button variant="ghost" size="sm" onclick={() => (showCatModal = false)} class="text-xs cursor-pointer">
				বাতিল
			</Button>
		</div>
	{/if}

	<!-- Add / Edit Product Modal Card -->
	{#if showProductModal}
		<div class="p-6 rounded-3xl border border-violet-200 bg-white shadow-lg space-y-5">
			<div class="flex items-center justify-between pb-3 border-b border-slate-100">
				<h2 class="text-base font-black text-slate-900">
					{editingProductId ? 'ডিশ এডিট করুন' : 'নতুন ডিশ যোগ করুন'}
				</h2>
				<button
					type="button"
					onclick={() => (showProductModal = false)}
					class="text-slate-400 hover:text-slate-700 cursor-pointer"
				>
					<X class="w-5 h-5" />
				</button>
			</div>

			<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
				<div class="lg:col-span-2">
					<label for="pm-name" class="text-xs font-bold text-slate-700 block mb-1">ডিশের নাম *</label>
					<input
						id="pm-name"
						bind:value={prodForm.name}
						placeholder="যেমন: স্পেশাল কাচ্চি বিরিয়ানি"
						class="w-full h-10 px-3 rounded-xl border border-slate-200 text-sm"
					/>
				</div>

				<div>
					<label for="pm-cat" class="text-xs font-bold text-slate-700 block mb-1">ক্যাটাগরি</label>
					<select
						id="pm-cat"
						bind:value={prodForm.category_id}
						class="w-full h-10 px-3 rounded-xl border border-slate-200 text-sm bg-white"
					>
						<option value="">ক্যাটাগরি ছাড়া (Uncategorized)</option>
						{#each realCategories as c}
							<option value={c.id}>{c.name}</option>
						{/each}
					</select>
				</div>

				<div>
					<label for="pm-price" class="text-xs font-bold text-slate-700 block mb-1">বিক্রয় মূল্য (৳ BDT) *</label>
					<input
						id="pm-price"
						type="number"
						min="1"
						bind:value={prodForm.price}
						class="w-full h-10 px-3 rounded-xl border border-slate-200 text-sm font-mono"
					/>
				</div>

				<div>
					<label for="pm-compare" class="text-xs font-bold text-slate-700 block mb-1">
						পূর্বের / কম্পেয়ার মূল্য (৳, ঐচ্ছিক)
					</label>
					<input
						id="pm-compare"
						type="number"
						min="0"
						bind:value={prodForm.compare_at_price}
						placeholder="যেমন: ৩২০"
						class="w-full h-10 px-3 rounded-xl border border-slate-200 text-sm font-mono"
					/>
				</div>

				<div>
					<label for="pm-dietary" class="text-xs font-bold text-slate-700 block mb-1">ডায়েটারি ধরন</label>
					<select
						id="pm-dietary"
						bind:value={prodForm.dietary_type}
						class="w-full h-10 px-3 rounded-xl border border-slate-200 text-sm bg-white"
					>
						<option value="NON_VEG">নন-ভেজ / হালাল (NON_VEG)</option>
						<option value="VEG">ভেজিটেরিয়ান (VEG)</option>
						<option value="SPICY">স্পাইসি / ঝাল (SPICY)</option>
					</select>
				</div>

				<div>
					<label for="pm-prep" class="text-xs font-bold text-slate-700 block mb-1">প্রস্তুতির সময় (মিনিট)</label>
					<input
						id="pm-prep"
						type="number"
						min="0"
						max="240"
						bind:value={prodForm.prep_time_min}
						placeholder="২০"
						class="w-full h-10 px-3 rounded-xl border border-slate-200 text-sm font-mono"
					/>
				</div>

				<div>
					<label for="pm-stock" class="text-xs font-bold text-slate-700 block mb-1">স্টক পরিমাণ (টি)</label>
					<input
						id="pm-stock"
						type="number"
						min="0"
						bind:value={prodForm.stock_quantity}
						placeholder="৫০"
						class="w-full h-10 px-3 rounded-xl border border-slate-200 text-sm font-mono"
					/>
				</div>

				<!-- Image URL + Direct Upload -->
				<div class="md:col-span-2 lg:col-span-3 space-y-2">
					<label for="pm-img" class="text-xs font-bold text-slate-700 block">ছবির URL অথবা ফাইল আপলোড (ঐচ্ছিক)</label>
					<div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-2.5">
						<input
							id="pm-img"
							bind:value={prodForm.image_url}
							placeholder="https://... অথবা পাশের বাটনে ক্লিক করে ছবি আপলোড করুন"
							class="flex-1 h-10 px-3 rounded-xl border border-slate-200 text-sm"
						/>
						<label
							class="inline-flex items-center justify-center gap-1.5 h-10 px-4 rounded-xl border border-violet-200 bg-violet-50 text-[#5B4DFF] hover:bg-violet-100 text-xs font-bold cursor-pointer shrink-0 transition-colors"
						>
							<input
								type="file"
								accept="image/jpeg,image/png,image/webp,image/gif"
								class="hidden"
								disabled={uploadingModalImage}
								onchange={handleModalImageUpload}
							/>
							{#if uploadingModalImage}
								<RefreshCw class="w-3.5 h-3.5 animate-spin" />
								<span>আপলোড হচ্ছে...</span>
							{:else}
								<Upload class="w-3.5 h-3.5" />
								<span>ফাইল আপলোড</span>
							{/if}
						</label>
					</div>
					{#if prodForm.image_url}
						<div class="flex items-center gap-3 pt-1">
							<img
								src={prodForm.image_url}
								alt="প্রিভিউ"
								class="w-16 h-16 rounded-xl object-cover border border-slate-200"
							/>
							<button
								type="button"
								onclick={() => (prodForm.image_url = '')}
								class="text-[11px] font-bold text-rose-600 hover:underline cursor-pointer"
							>
								ছবি সরান
							</button>
						</div>
					{/if}
				</div>

				<div class="md:col-span-2 lg:col-span-3">
					<label for="pm-desc" class="text-xs font-bold text-slate-700 block mb-1">বিবরণ</label>
					<textarea
						id="pm-desc"
						bind:value={prodForm.description}
						rows="2"
						placeholder="খাবারের উপাদান ও স্বাদের বিবরণ"
						class="w-full p-3 rounded-xl border border-slate-200 text-sm"
					></textarea>
				</div>
			</div>

			<div class="flex justify-end gap-2 pt-2 border-t border-slate-100">
				<Button
					variant="outline"
					size="sm"
					onclick={() => (showProductModal = false)}
					class="rounded-xl text-xs cursor-pointer"
				>
					বাতিল
				</Button>
				<Button
					size="sm"
					onclick={saveProduct}
					disabled={savingProduct || uploadingModalImage}
					class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
				>
					{savingProduct ? 'সংরক্ষণ হচ্ছে...' : editingProductId ? 'আপডেট করুন' : 'মেনুতে যোগ করুন'}
				</Button>
			</div>
		</div>
	{/if}

	<!-- Menu List -->
	{#if loading}
		<div class="py-24 text-center bg-white rounded-2xl border border-slate-200/80">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">মেনু লোড হচ্ছে...</p>
		</div>
	{:else if categories.length === 0}
		<div class="p-16 rounded-2xl border border-slate-200/80 bg-white text-center space-y-3 shadow-xs">
			<UtensilsCrossed class="w-12 h-12 text-slate-300 mx-auto" />
			<p class="text-base font-bold text-slate-800">কোনো মেনু ক্যাটাগরি বা ডিশ পাওয়া যায়নি</p>
			<p class="text-xs text-slate-500">উপরের বাটন থেকে প্রথম ক্যাটাগরি বা ডিশ যোগ করে শুরু করুন</p>
		</div>
	{:else if filteredCategories.length === 0}
		<div class="p-14 rounded-2xl border border-slate-200/80 bg-white text-center space-y-3 shadow-xs">
			<Search class="w-10 h-10 text-slate-300 mx-auto" />
			<p class="text-sm font-bold text-slate-800">আপনার সার্চ বা ফিল্টার অনুযায়ী কোনো ডিশ পাওয়া যায়নি</p>
			<Button
				variant="outline"
				size="sm"
				onclick={() => {
					searchQuery = '';
					availabilityFilter = 'all';
				}}
				class="rounded-xl text-xs cursor-pointer"
			>
				ফিল্টার রিসেট করুন
			</Button>
		</div>
	{:else}
		<div class="space-y-8">
			{#each filteredCategories as cat (cat.id)}
				<div class="space-y-4">
					<div class="flex flex-wrap items-center justify-between gap-3">
						<div class="flex items-center gap-2.5 flex-wrap">
							{#if editingCatId === cat.id}
								<div class="flex items-center gap-1.5">
									<input
										type="text"
										bind:value={editingCatName}
										onkeydown={(e) => {
											if (e.key === 'Enter') saveCategoryRename(cat);
											if (e.key === 'Escape') cancelEditCategory();
										}}
										class="h-8 px-2.5 rounded-lg border border-[#5B4DFF] bg-white text-sm font-bold text-slate-800 focus:outline-none"
									/>
									<button
										type="button"
										onclick={() => saveCategoryRename(cat)}
										disabled={updatingCatId === cat.id}
										title="সেভ করুন"
										class="p-1.5 rounded-lg bg-emerald-50 text-emerald-700 hover:bg-emerald-100 cursor-pointer disabled:opacity-50"
									>
										<Check class="w-3.5 h-3.5" />
									</button>
									<button
										type="button"
										onclick={cancelEditCategory}
										title="বাতিল"
										class="p-1.5 rounded-lg bg-slate-100 text-slate-600 hover:bg-slate-200 cursor-pointer"
									>
										<X class="w-3.5 h-3.5" />
									</button>
								</div>
							{:else}
								<h2 class="text-base font-black text-slate-800">{cat.name}</h2>
								<Badge class="bg-violet-50 text-[#5B4DFF] border border-violet-100 text-xs font-mono">
									{cat.items.length} টি ডিশ
								</Badge>
								{#if cat.id !== 'uncategorized'}
									<div class="flex items-center gap-1">
										<button
											type="button"
											onclick={() => startEditCategory(cat)}
											title="ক্যাটাগরি রিনেম করুন"
											class="p-1.5 rounded-lg text-slate-400 hover:text-slate-700 hover:bg-slate-100 transition-colors cursor-pointer"
										>
											<Pencil class="w-3.5 h-3.5" />
										</button>
										<button
											type="button"
											onclick={() => deleteCategory(cat)}
											disabled={deletingCatId === cat.id}
											title="ক্যাটাগরি মুছুন"
											class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 transition-colors cursor-pointer disabled:opacity-50"
										>
											<Trash2 class="w-3.5 h-3.5" />
										</button>
									</div>
								{/if}
							{/if}
						</div>

						<Button
							variant="outline"
							size="sm"
							onclick={() => openAddProduct(cat.id)}
							class="rounded-xl text-xs h-8 gap-1 cursor-pointer"
						>
							<Plus class="w-3.5 h-3.5" /> এই ক্যাটাগরিতে ডিশ যোগ করুন
						</Button>
					</div>

					{#if cat.items.length === 0}
						<div class="p-8 rounded-2xl border border-dashed border-slate-200 bg-white/70 text-center text-xs text-slate-400">
							এই ক্যাটাগরিতে এখনো কোনো ডিশ যোগ করা হয়নি
						</div>
					{:else}
						<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
							{#each cat.items as item (item.id)}
								<div
									class="p-5 rounded-2xl border bg-white transition-all flex flex-col justify-between shadow-xs hover:shadow-md {item.is_available
										? 'border-slate-200/80'
										: 'border-rose-200 bg-rose-50/20 opacity-85'}"
								>
									<div class="space-y-3">
										<!-- Item Image -->
										<label
											class="relative block w-full h-32 rounded-xl overflow-hidden border border-dashed border-slate-200 hover:border-[#5B4DFF] transition-colors group cursor-pointer"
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
												<div class="w-full h-full bg-slate-50 flex flex-col items-center justify-center gap-1">
													<ImagePlus class="w-6 h-6 text-slate-300" />
													<span class="text-[10px] text-slate-400">ছবি আপলোড</span>
												</div>
											{/if}
											<div
												class="absolute inset-0 bg-black/40 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity"
											>
												{#if uploadingItemId === item.id}
													<RefreshCw class="w-5 h-5 text-white animate-spin" />
												{:else}
													<ImagePlus class="w-5 h-5 text-white" />
												{/if}
											</div>
										</label>

										<div class="flex items-start justify-between gap-3">
											<div class="min-w-0 flex-1">
												<h3 class="text-sm font-bold text-slate-900">{item.name}</h3>
												<p class="text-[11px] text-slate-500 line-clamp-3 mt-0.5 leading-relaxed">
													{item.description || 'কোনো বিবরণ নেই — AI দিয়ে এক ক্লিকে লোভনীয় বিবরণ তৈরি করুন'}
												</p>
												<button
													type="button"
													onclick={() => generateAIDescription(item)}
													disabled={generatingItemId === item.id}
													class="mt-2 inline-flex items-center gap-1.5 text-[11px] font-bold px-2.5 py-1 rounded-lg bg-violet-50 text-[#5B4DFF] hover:bg-violet-100 border border-violet-200/80 transition-colors disabled:opacity-50 cursor-pointer"
												>
													{#if generatingItemId === item.id}
														<RefreshCw class="w-3 h-3 animate-spin" />
														<span>AI লিখছে...</span>
													{:else}
														<Sparkles class="w-3 h-3" />
														<span>AI বিবরণ তৈরি</span>
													{/if}
												</button>
											</div>

											<div class="text-right shrink-0">
												<span class="text-sm font-black font-mono text-[#5B4DFF] block">৳{item.base_price}</span>
												{#if item.compare_at_price && item.compare_at_price > item.base_price}
													<span class="text-[11px] font-mono text-slate-400 line-through">
														৳{item.compare_at_price}
													</span>
												{/if}
											</div>
										</div>

										<div class="flex flex-wrap items-center gap-1.5 pt-1">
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

											{#if item.prep_time_min !== null}
												<Badge class="bg-slate-100 text-slate-600 border-slate-200 text-[10px] flex items-center gap-1">
													<Clock class="w-2.5 h-2.5" />
													<span>{item.prep_time_min} মি.</span>
												</Badge>
											{/if}

											{#if item.stock_quantity !== null}
												<Badge class="bg-slate-100 text-slate-600 border-slate-200 text-[10px] flex items-center gap-1">
													<Package class="w-2.5 h-2.5" />
													<span>স্টক: {item.stock_quantity}</span>
												</Badge>
											{/if}
										</div>
									</div>

									<!-- Availability & CRUD Controls -->
									<div class="pt-4 mt-4 border-t border-slate-100 flex items-center justify-between gap-2">
										<div class="flex items-center gap-2">
											{#if item.is_available}
												<span class="w-2 h-2 rounded-full bg-emerald-500"></span>
												<span class="text-xs font-bold text-emerald-700">ইন-স্টক</span>
											{:else}
												<span class="w-2 h-2 rounded-full bg-rose-500"></span>
												<span class="text-xs font-bold text-rose-700">স্টক আউট</span>
											{/if}
										</div>

										<div class="flex items-center gap-2">
											<button
												type="button"
												onclick={() => openEditProduct(item)}
												title="এডিট"
												class="p-1.5 rounded-lg hover:bg-slate-100 text-slate-600 cursor-pointer"
											>
												<Pencil class="w-3.5 h-3.5" />
											</button>
											<button
												type="button"
												onclick={() => deleteProduct(item)}
												title="মুছুন"
												class="p-1.5 rounded-lg hover:bg-rose-50 text-rose-600 cursor-pointer"
											>
												<Trash2 class="w-3.5 h-3.5" />
											</button>
											<Switch
												checked={item.is_available}
												onCheckedChange={() => toggleAvailability(item)}
												disabled={updatingItemId === item.id}
											/>
										</div>
									</div>
								</div>
							{/each}
						</div>
					{/if}
				</div>
			{/each}
		</div>
	{/if}
</div>
