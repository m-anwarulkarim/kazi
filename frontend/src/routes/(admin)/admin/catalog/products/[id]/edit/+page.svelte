<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Textarea } from '$lib/components/ui/textarea/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Package,
		DollarSign,
		Boxes,
		Tags,
		Save,
		RefreshCw,
		AlertCircle,
		Sparkles,
		Upload,
		ImagePlus,
		X,
		Clock,
		Flame,
		Store,
		TrendingUp,
		Percent,
		CheckCircle2
	} from 'lucide-svelte';

	interface StoreItem {
		id: string;
		business_name: string;
	}

	interface CategoryItem {
		id: string;
		name: string;
		name_bn?: string;
		merchant_id?: string;
	}

	interface ProductData {
		id: string;
		merchant_id: string;
		category_id?: string;
		name: string;
		name_bn?: string;
		description?: string;
		sku?: string;
		price: number;
		compare_at_price?: number;
		cost_price?: number;
		image_urls?: string[];
		stock_quantity?: number;
		track_stock: boolean;
		is_available: boolean;
		is_featured?: boolean;
		prep_time_min?: number;
		dietary_tags?: string[];
		sort_order?: number;
		merchant?: { id: string; business_name: string };
		category?: { id: string; name: string; name_bn?: string };
	}

	let loading = $state(true);
	let saving = $state(false);
	let uploadingImage = $state(false);

	let stores = $state<StoreItem[]>([]);
	let categories = $state<CategoryItem[]>([]);
	let allCuisines = $state<{ id: string; name: string; name_bn?: string }[]>([]);
	let selectedCuisineIds = $state<string[]>([]);

	let productId = $derived(page.params.id);

	// Form values
	let name = $state('');
	let nameBn = $state('');
	let merchantId = $state<string>('');
	let categoryId = $state<string>('');
	let description = $state('');
	let imageUrl = $state('');
	let basePrice = $state<number>(0);
	let compareAtPrice = $state<number>(0);
	let costPrice = $state<number>(0);
	let sku = $state('');
	let stockQuantity = $state<number>(50);
	let trackStock = $state(false);
	let isAvailable = $state(true);
	let isFeatured = $state(false);
	let prepTimeMin = $state<number | ''>(20);
	let foodType = $state('HALAL');
	let sortOrder = $state<number>(0);

	let fileInput = $state<HTMLInputElement | null>(null);

	// Derived metrics
	let discountPct = $derived.by(() => {
		if (compareAtPrice > basePrice && compareAtPrice > 0) {
			return Math.round(((compareAtPrice - basePrice) / compareAtPrice) * 100);
		}
		return 0;
	});

	let profitAmount = $derived.by(() => {
		if (costPrice > 0 && basePrice > costPrice) {
			return basePrice - costPrice;
		}
		return 0;
	});

	let profitMarginPct = $derived.by(() => {
		if (costPrice > 0 && basePrice > 0) {
			return Math.round(((basePrice - costPrice) / basePrice) * 100);
		}
		return 0;
	});

	async function loadProduct() {
		try {
			loading = true;
			const [prodRes, storeRes, catRes, cuiRes, prodCuiRes] = await Promise.all([
				api.get<ProductData>(`/admin/catalog/products/${productId}`),
				api.get<StoreItem[]>('/admin/stores'),
				api.get<CategoryItem[]>('/admin/catalog/categories'),
				api.get<{ id: string; name: string; name_bn?: string }[]>('/admin/cuisines'),
				api.get<{ cuisine_ids: string[] }>(`/admin/catalog/products/${productId}/cuisines`)
			]);

			if (storeRes.success && storeRes.data) stores = storeRes.data;
			if (catRes.success && catRes.data) categories = catRes.data;
			if (cuiRes.success && Array.isArray(cuiRes.data)) allCuisines = cuiRes.data;
			if (prodCuiRes.success && Array.isArray(prodCuiRes.data?.cuisine_ids)) {
				selectedCuisineIds = prodCuiRes.data.cuisine_ids;
			}

			if (prodRes.success && prodRes.data) {
				const p = prodRes.data;
				name = p.name || '';
				nameBn = p.name_bn || '';
				merchantId = p.merchant_id || (stores.length > 0 ? stores[0].id : '');
				categoryId = p.category_id || '';
				description = p.description || '';
				imageUrl = p.image_urls && p.image_urls.length > 0 ? p.image_urls[0] : '';
				// Convert from Paisa to Taka
				basePrice = Math.round((p.price || 0) / 100);
				compareAtPrice = p.compare_at_price ? Math.round(p.compare_at_price / 100) : 0;
				costPrice = p.cost_price ? Math.round(p.cost_price / 100) : 0;
				sku = p.sku || '';
				stockQuantity = p.stock_quantity ?? 50;
				trackStock = Boolean(p.track_stock);
				isAvailable = Boolean(p.is_available);
				isFeatured = Boolean(p.is_featured);
				prepTimeMin = p.prep_time_min ?? 20;
				foodType = p.dietary_tags && p.dietary_tags.length > 0 ? p.dietary_tags[0] : 'HALAL';
				sortOrder = p.sort_order || 0;
			} else {
				toast.error(t('p4_toast_b28de92e'));
			}
		} catch {
			toast.error(t('p4_toast_b01d6cb1'));
		} finally {
			loading = false;
		}
	}

	let availableCategories = $derived.by(() => {
		if (!merchantId) return categories;
		return categories.filter((c) => !c.merchant_id || c.merchant_id === merchantId);
	});

	async function handleImageUpload(e: Event) {
		const target = e.target as HTMLInputElement;
		const file = target.files?.[0];
		if (!file) return;

		if (file.size > 5 * 1024 * 1024) {
			toast.error(t('p4_toast_78d8e9a7'));
			target.value = '';
			return;
		}

		try {
			uploadingImage = true;
			const fd = new FormData();
			fd.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=menu', fd);
			if (res.success && res.data?.url) {
				imageUrl = res.data.url;
				toast.success(t('p4_toast_8386560f'));
			} else {
				toast.error(res.error || 'Image upload failed');
			}
		} catch {
			toast.error(t('p4_toast_a8a3c3da'));
		} finally {
			uploadingImage = false;
			target.value = '';
		}
	}

	async function handleUpdate(e: Event) {
		e.preventDefault();
		if (!name.trim()) {
			toast.error(t('p4_toast_a4a85d4e'));
			return;
		}
		if (!merchantId) {
			toast.error(t('p4_toast_66609f64'));
			return;
		}
		if (basePrice <= 0) {
			toast.error(t('p4_toast_6f23542c'));
			return;
		}

		try {
			saving = true;
			const payload = {
				merchant_id: merchantId,
				category_id: categoryId ? categoryId : null,
				name: name.trim(),
				name_bn: nameBn.trim(),
				description: description.trim(),
				image_url: imageUrl.trim(),
				base_price: Number(basePrice),
				compare_at_price: Number(compareAtPrice) || 0,
				cost_price: Number(costPrice) || 0,
				sku: sku.trim(),
				stock_quantity: trackStock ? Number(stockQuantity) : null,
				track_stock: Boolean(trackStock),
				is_available: Boolean(isAvailable),
				is_featured: Boolean(isFeatured),
				prep_time_min: prepTimeMin !== '' ? Number(prepTimeMin) : null,
				dietary_tags: foodType ? [foodType] : ['HALAL'],
				sort_order: Number(sortOrder) || 0
			};

			const res = await api.put(`/admin/catalog/products/${productId}`, payload);
			if (res.success) {
				await api.put(`/admin/catalog/products/${productId}/cuisines`, { cuisine_ids: selectedCuisineIds }).catch(() => {});
				toast.success(t('p4_toast_b664528b'));
				goto('/admin/catalog/products');
			} else {
				toast.error(res.error || 'Update failed');
			}
		} catch {
			toast.error(t('p4_toast_27456b22'));
		} finally {
			saving = false;
		}
	}

	onMount(() => {
		loadProduct();
	});
</script>

<svelte:head>
	<title>Edit product: {name || `#${(productId || '').slice(0, 8)}`} | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-5xl mx-auto pb-12">
	<!-- Page Header & Breadcrumbs -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200">
		<div class="flex items-center gap-3">
			<a href="/admin/catalog/products">
				<Button variant="outline" size="icon" class="rounded-xl border-slate-200 text-slate-700 hover:text-slate-900 h-10 w-10 cursor-pointer shadow-2xs">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<div class="flex items-center gap-2 text-xs text-slate-500 mb-0.5">
					<a href="/admin/catalog/products" class="hover:text-[#5B4DFF] transition-colors">Catalog / Products</a>
					<span>/</span>
					<span class="text-slate-700 font-medium">Edit</span>
				</div>
				<h1 class="text-xl lg:text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
					<Package class="w-6 h-6 text-[#5B4DFF]" />
					<span>Edit product</span>
					{#if name}
						<span class="text-base font-semibold text-slate-500">({name})</span>
					{/if}
				</h1>
			</div>
		</div>

		<div class="flex items-center gap-2">
			<span class="text-xs font-mono text-slate-400 bg-slate-100 px-2.5 py-1 rounded-lg">
				ID: {(productId || '').slice(0, 8)}...
			</span>
			<Badge variant="outline" class="border-[#5B4DFF]/30 text-[#5B4DFF] bg-[#5B4DFF]/5 text-xs font-semibold px-3 py-1">
				Product Editor
			</Badge>
		</div>
	</div>

	{#if loading}
		<div class="py-24 text-center text-slate-400 bg-white rounded-2xl border border-slate-200/80 shadow-xs">
			<RefreshCw class="w-8 h-8 animate-spin mx-auto text-[#5B4DFF] mb-3" />
			<p class="text-sm font-medium">প্রোডাক্ট তথ্য লোড হচ্ছে...</p>
		</div>
	{:else if !name && basePrice === 0}
		<div class="py-16 text-center bg-white rounded-2xl border border-slate-200/80 shadow-xs p-8 max-w-md mx-auto my-8 space-y-4">
			<div class="w-14 h-14 rounded-2xl bg-rose-50 text-rose-500 border border-rose-200 flex items-center justify-center mx-auto shadow-xs">
				<AlertCircle class="w-7 h-7" />
			</div>
			<div>
				<h2 class="text-base font-bold text-slate-900">প্রোডাক্টটি খুঁজে পাওয়া যায়নি</h2>
				<p class="text-xs text-slate-500 mt-1">অনুরোধকৃত প্রোডাক্ট আইডি সিস্টেমে বিদ্যমান নেই অথবা মুছে ফেলা হয়েছে।</p>
			</div>
			<div class="pt-2 flex items-center justify-center gap-3">
				<Button variant="outline" size="sm" onclick={loadProduct} class="rounded-xl text-xs gap-1.5 cursor-pointer">
					<RefreshCw class="w-3.5 h-3.5" />
					<span>আবার চেষ্টা করুন</span>
				</Button>
				<a href="/admin/catalog/products">
					<Button size="sm" class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs gap-1.5 cursor-pointer">
						<ArrowLeft class="w-3.5 h-3.5" />
						<span>সব প্রোডাক্ট দেখুন</span>
					</Button>
				</a>
			</div>
		</div>
	{:else}
		<!-- Form Layout (2 Columns) -->
		<form onsubmit={handleUpdate} class="grid grid-cols-1 lg:grid-cols-3 gap-6">
			<!-- Left Column: General Info & Pricing (2 Cols) -->
			<div class="lg:col-span-2 space-y-6">
				<!-- General Info Card -->
				<Card class="rounded-2xl border-slate-200 shadow-xs bg-white">
					<CardHeader class="p-6 border-b border-slate-100">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<Package class="w-4 h-4 text-[#5B4DFF]" />
							<span>সাধারণ তথ্য (General Information)</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6 space-y-4">
						<!-- Name Fields (English + Bangla) -->
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
							<div>
								<label for="edit-name" class="text-xs font-bold text-slate-700 block mb-1.5">
									প্রোডাক্টের নাম (English) *
								</label>
								<Input
									id="edit-name"
									placeholder="e.g. Beef Tehari"
									bind:value={name}
									class="h-11 rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
									required
								/>
							</div>

							<div>
								<label for="edit-name-bn" class="text-xs font-bold text-slate-700 block mb-1.5">
									প্রোডাক্টের নাম (বাংলা)
								</label>
								<Input
									id="edit-name-bn"
									placeholder="যেমন: বিফ তেহারি"
									bind:value={nameBn}
									class="h-11 rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
								/>
							</div>
						</div>

						<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
							<div>
								<label for="edit-store" class="text-xs font-bold text-slate-700 block mb-1.5">
									রেস্তোরাঁ / স্টোর *
								</label>
								<select
									id="edit-store"
									bind:value={merchantId}
									class="w-full h-11 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-medium focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
									required
								>
									{#each stores as store}
										<option value={store.id}>{store.business_name || store.id}</option>
									{/each}
								</select>
							</div>

							<div>
								<label for="edit-category" class="text-xs font-bold text-slate-700 block mb-1.5">
									ক্যাটাগরি
								</label>
								<select
									id="edit-category"
									bind:value={categoryId}
									class="w-full h-11 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-medium focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
								>
									<option value="">-- কোনো ক্যাটাগরি নেই --</option>
									{#each availableCategories as cat}
										<option value={cat.id}>{cat.name_bn ? `${cat.name_bn} (${cat.name})` : cat.name}</option>
									{/each}
								</select>
							</div>
						</div>

						<div>
							<label for="edit-desc" class="text-xs font-bold text-slate-700 block mb-1.5">
								বিস্তারিত বর্ণনা (Description)
							</label>
							<Textarea
								id="edit-desc"
								placeholder="আইটেমের উপাদান, স্বাদ বা পরিবেশন সম্পর্কিত বিবরণ লিখুন..."
								bind:value={description}
								rows={3}
								class="rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
							/>
						</div>

						<!-- Product Image Section with Direct Upload & URL -->
						<div class="pt-2 border-t border-slate-100">
							<div class="flex items-center justify-between mb-2">
								<label for="edit-image" class="text-xs font-bold text-slate-700">
									প্রোডাক্টের ছবি (Product Image)
								</label>
								<input
									type="file"
									accept="image/*"
									class="hidden"
									bind:this={fileInput}
									onchange={handleImageUpload}
								/>
								<Button
									type="button"
									variant="outline"
									size="sm"
									class="rounded-xl border-slate-200 text-xs font-semibold text-[#5B4DFF] hover:bg-[#5B4DFF]/10 h-8 gap-1.5 cursor-pointer"
									disabled={uploadingImage}
									onclick={() => fileInput?.click()}
								>
									{#if uploadingImage}
										<RefreshCw class="w-3.5 h-3.5 animate-spin" />
										<span>আপলোড হচ্ছে...</span>
									{:else}
										<Upload class="w-3.5 h-3.5" />
										<span>কম্পিউটার থেকে আপলোড</span>
									{/if}
								</Button>
							</div>

							<Input
								id="edit-image"
								type="url"
								placeholder="বা সরাসরি ইমেজ লিংক পেস্ট করুন (https://...)"
								bind:value={imageUrl}
								class="h-11 rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
							/>

							{#if imageUrl}
								<div class="mt-2.5 flex items-center justify-between p-2.5 bg-slate-50 border border-slate-200 rounded-xl">
									<div class="flex items-center gap-3">
										<img
											src={imageUrl}
											alt="Preview"
											class="w-14 h-14 object-cover rounded-lg border border-slate-200 shadow-2xs"
											onerror={(e) => ((e.currentTarget as HTMLImageElement).src = 'https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=100')}
										/>
										<div>
											<div class="text-xs font-semibold text-slate-800 flex items-center gap-1.5">
												<CheckCircle2 class="w-3.5 h-3.5 text-emerald-500" />
												<span>ছবি প্রিভিউ সক্রিয়</span>
											</div>
											<div class="text-[10px] text-slate-400 font-mono truncate max-w-xs">{imageUrl}</div>
										</div>
									</div>
									<Button
										type="button"
										variant="ghost"
										size="icon"
										class="h-8 w-8 text-rose-500 hover:bg-rose-50 rounded-lg cursor-pointer"
										onclick={() => (imageUrl = '')}
										title="ছবি সরান"
									>
										<X class="w-4 h-4" />
									</Button>
								</div>
							{/if}
						</div>
					</CardContent>
				</Card>

				<!-- Pricing Card with Real-time Profit Margin -->
				<Card class="rounded-2xl border-slate-200 shadow-xs bg-white">
					<CardHeader class="p-6 border-b border-slate-100 flex flex-row items-center justify-between">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<DollarSign class="w-4 h-4 text-[#5B4DFF]" />
							<span>মূল্য ও লাভ মার্জিন (টাকায়)</span>
						</CardTitle>
						<div class="flex items-center gap-2">
							{#if discountPct > 0}
								<Badge class="bg-amber-500/10 text-amber-700 border-amber-300 text-[10px] font-bold">
									{discountPct}% ডিসকাউন্ট
								</Badge>
							{/if}
							{#if profitAmount > 0}
								<Badge class="bg-emerald-500/10 text-emerald-700 border-emerald-300 text-[10px] font-bold">
									লাভ: ৳{profitAmount} ({profitMarginPct}%)
								</Badge>
							{/if}
						</div>
					</CardHeader>
					<CardContent class="p-6 grid grid-cols-1 sm:grid-cols-3 gap-4">
						<div>
							<label for="edit-base-price" class="text-xs font-bold text-slate-700 block mb-1.5">
								বিক্রয়মূল্য (Base Price ৳) *
							</label>
							<Input
								id="edit-base-price"
								type="number"
								min="0.01"
								step="0.01"
								inputmode="decimal"
								bind:value={basePrice}
								class="h-11 rounded-xl bg-slate-50 border-slate-200 font-bold text-xs focus-visible:ring-[#5B4DFF]"
								required
							/>
						</div>

						<div>
							<label for="edit-disc-price" class="text-xs font-bold text-slate-700 block mb-1.5">
								পূর্বমূল্য / কাটা মূল্য (Compare At ৳)
							</label>
							<Input
								id="edit-disc-price"
								type="number"
								min="0"
								step="0.01"
								inputmode="decimal"
								placeholder="0"
								bind:value={compareAtPrice}
								class="h-11 rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
							/>
							<span class="text-[10px] text-slate-400 mt-1 block">ডিসকাউন্ট দেখাতে দিন</span>
						</div>

						<div>
							<label for="edit-cost-price" class="text-xs font-bold text-slate-700 block mb-1.5">
								ক্রয়মূল্য / খরচ (Cost Price ৳)
							</label>
							<Input
								id="edit-cost-price"
								type="number"
								min="0"
								step="0.01"
								inputmode="decimal"
								placeholder="0"
								bind:value={costPrice}
								class="h-11 rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
							/>
							<span class="text-[10px] text-slate-400 mt-1 block">লাভের হিসাবের জন্য</span>
						</div>
					</CardContent>
				</Card>

				<!-- Cuisines (Multi-Select) -->
				<Card class="rounded-2xl border-slate-200 shadow-xs bg-white">
					<CardHeader class="p-6 border-b border-slate-100">
						<CardTitle class="text-sm font-black text-slate-900 flex items-center gap-2">
							<Tags class="w-4 h-4 text-emerald-600" />
							<span>Cuisines (কুইজিন)</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6">
						{#if allCuisines.length === 0}
							<p class="text-xs text-slate-400">No cuisines available</p>
						{:else}
							<div class="flex flex-wrap gap-2">
								{#each allCuisines as c (c.id)}
									{@const active = selectedCuisineIds.includes(c.id)}
									<button
										type="button"
										onclick={() => {
											selectedCuisineIds = active
												? selectedCuisineIds.filter((x) => x !== c.id)
												: [...selectedCuisineIds, c.id];
										}}
										class="px-3 py-1.5 rounded-full text-xs font-bold border transition-colors cursor-pointer {active
											? 'bg-emerald-600 text-white border-emerald-600'
											: 'bg-slate-50 text-slate-700 border-slate-200 hover:border-emerald-400'}"
									>
										{c.name}{c.name_bn ? ` (${c.name_bn})` : ''}
									</button>
								{/each}
							</div>
						{/if}
					</CardContent>
				</Card>
			</div>

			<!-- Right Column: Inventory & Attributes (1 Col) -->
			<div class="space-y-6">
				<!-- Inventory Card -->
				<Card class="rounded-2xl border-slate-200 shadow-xs bg-white">
					<CardHeader class="p-6 border-b border-slate-100">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<Boxes class="w-4 h-4 text-[#5B4DFF]" />
							<span>ইনভেন্টরি ও স্টক নিয়ন্ত্রণ</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6 space-y-4">
						<div>
							<label for="edit-sku" class="text-xs font-bold text-slate-700 block mb-1.5">
								বারকোড / SKU কোড
							</label>
							<Input
								id="edit-sku"
								placeholder="e.g. BF-TEH-01"
								bind:value={sku}
								class="h-10 rounded-xl bg-slate-50 border-slate-200 font-mono text-xs focus-visible:ring-[#5B4DFF]"
							/>
						</div>

						<div class="pt-2 border-t border-slate-100 space-y-3">
							<div class="flex items-center justify-between">
								<div>
									<div class="text-xs font-bold text-slate-800">স্টক ট্র্যাকিং চালু রাখুন</div>
									<div class="text-[10px] text-slate-400">প্রতিটি অর্ডারে স্টক কমবে</div>
								</div>
								<Switch bind:checked={trackStock} />
							</div>

							{#if trackStock}
								<div>
									<label for="edit-stock-qty" class="text-xs font-semibold text-slate-700 block mb-1">
										বর্তমান মজুত স্টক সংখ্যা
									</label>
									<Input
										id="edit-stock-qty"
										type="number"
										min="0"
										bind:value={stockQuantity}
										class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-bold"
									/>
								</div>
							{/if}

							<div class="pt-2 border-t border-slate-100 flex items-center justify-between">
								<div>
									<div class="text-xs font-bold text-slate-800">গ্রাহকদের জন্য সক্রিয় রাখুন</div>
									<div class="text-[10px] text-slate-400">তাত্ক্ষণিক আউট অফ স্টক সুইচ</div>
								</div>
								<Switch bind:checked={isAvailable} />
							</div>

							<div class="pt-2 border-t border-slate-100 flex items-center justify-between">
								<div>
									<div class="text-xs font-bold text-slate-800 flex items-center gap-1.5">
										<Sparkles class="w-3.5 h-3.5 text-amber-500" />
										<span>হোমপেজে ফিচার্ড করুন</span>
									</div>
									<div class="text-[10px] text-slate-400">বিশেষ তালিকায় শীর্ষে দেখাবে</div>
								</div>
								<Switch bind:checked={isFeatured} />
							</div>
						</div>
					</CardContent>
				</Card>

				<!-- Attributes Card -->
				<Card class="rounded-2xl border-slate-200 shadow-xs bg-white">
					<CardHeader class="p-6 border-b border-slate-100">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<Tags class="w-4 h-4 text-[#5B4DFF]" />
							<span>বৈশিষ্ট্য ও ক্যাটাগরি</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6 space-y-4">
						<div>
							<label for="edit-food-type" class="text-xs font-bold text-slate-700 block mb-1.5">
								খাদ্য ধরণ (Dietary Tag)
							</label>
							<select
								id="edit-food-type"
								bind:value={foodType}
								class="w-full h-10 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-medium focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
							>
								<option value="HALAL">১০০% হালাল (HALAL)</option>
								<option value="VEG">নিরামিষ / ভেজিটেরিয়ান (VEG)</option>
								<option value="NON_VEG">নন-ভেজ (NON-VEG)</option>
								<option value="FAST_FOOD">ফাস্ট ফুড (FAST FOOD)</option>
								<option value="BEVERAGE">পানীয় / বেভারেজ</option>
							</select>
						</div>

						<div>
							<label for="edit-prep-time" class="text-xs font-bold text-slate-700 block mb-1.5 flex items-center gap-1.5">
								<Clock class="w-3.5 h-3.5 text-slate-400" />
								<span>প্রস্তুতি সময় (মিনিট / Prep Time)</span>
							</label>
							<Input
								id="edit-prep-time"
								type="number"
								min="1"
								placeholder="20"
								bind:value={prepTimeMin}
								class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs"
							/>
						</div>

						<div>
							<label for="edit-sort-order" class="text-xs font-bold text-slate-700 block mb-1.5">
								সাজানোর ক্রম (Sort Order)
							</label>
							<Input
								id="edit-sort-order"
								type="number"
								bind:value={sortOrder}
								class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs"
							/>
						</div>
					</CardContent>
				</Card>

				<!-- Save Button -->
				<Button
					type="submit"
					class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-12 text-sm font-semibold shadow-md shadow-[#5B4DFF]/25 flex items-center justify-center gap-2 cursor-pointer transition-all"
					disabled={saving}
				>
					{#if saving}
						<RefreshCw class="w-4 h-4 animate-spin" />
						<span>সংরক্ষণ করা হচ্ছে...</span>
					{:else}
						<Save class="w-4 h-4" />
						<span>পরিবর্তন সংরক্ষণ করুন</span>
					{/if}
				</Button>
			</div>
		</form>
	{/if}
</div>
