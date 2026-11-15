<script lang="ts">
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
		RefreshCw
	} from 'lucide-svelte';

	interface StoreItem {
		id: number;
		name: string;
	}

	interface CategoryItem {
		id: number;
		name: string;
		restaurant_id: number;
	}

	interface ProductData {
		id: number;
		restaurant_id: number;
		category_id: number;
		name: string;
		description: string;
		image_url: string;
		base_price: number;
		discount_price: number;
		cost_price: number;
		sku: string;
		stock_quantity: number;
		track_stock: boolean;
		is_available: boolean;
		food_type: string;
		spicy_level: string;
		priority: number;
	}

	let loading = $state(true);
	let saving = $state(false);

	let stores = $state<StoreItem[]>([]);
	let categories = $state<CategoryItem[]>([]);

	let productId = $derived(page.params.id);

	// Form values
	let name = $state('');
	let restaurantId = $state<number>(1);
	let categoryId = $state<number>(1);
	let description = $state('');
	let imageUrl = $state('');
	let basePrice = $state<number>(0);
	let discountPrice = $state<number>(0);
	let costPrice = $state<number>(0);
	let sku = $state('');
	let stockQuantity = $state<number>(0);
	let trackStock = $state(false);
	let isAvailable = $state(true);
	let foodType = $state('HALAL');
	let spicyLevel = $state('MEDIUM');
	let priority = $state<number>(0);

	async function loadProduct() {
		try {
			loading = true;
			const [prodRes, storeRes, catRes] = await Promise.all([
				api.get<ProductData>(`/admin/catalog/products/${productId}`),
				api.get<StoreItem[]>('/admin/stores'),
				api.get<CategoryItem[]>('/admin/catalog/categories')
			]);

			if (storeRes.success && storeRes.data) stores = storeRes.data;
			if (catRes.success && catRes.data) categories = catRes.data;

			if (prodRes.success && prodRes.data) {
				const p = prodRes.data;
				name = p.name;
				restaurantId = p.restaurant_id;
				categoryId = p.category_id;
				description = p.description || '';
				imageUrl = p.image_url || '';
				basePrice = p.base_price;
				discountPrice = p.discount_price || 0;
				costPrice = p.cost_price || 0;
				sku = p.sku || '';
				stockQuantity = p.stock_quantity || 0;
				trackStock = Boolean(p.track_stock);
				isAvailable = Boolean(p.is_available);
				foodType = p.food_type || 'HALAL';
				spicyLevel = p.spicy_level || 'MEDIUM';
				priority = p.priority || 0;
			} else {
				toast.error('প্রোডাক্ট ডাটা পাওয়া যায়নি');
			}
		} catch (err) {
			toast.error('লোড করার সময় ত্রুটি হয়েছে');
		} finally {
			loading = false;
		}
	}

	let availableCategories = $derived.by(() => {
		if (restaurantId <= 0) return categories;
		return categories.filter((c) => c.restaurant_id === restaurantId);
	});

	async function handleUpdate(e: Event) {
		e.preventDefault();
		if (!name.trim()) {
			toast.error('প্রোডাক্ট নাম খালি রাখা যাবে না');
			return;
		}

		try {
			saving = true;
			const payload = {
				restaurant_id: Number(restaurantId),
				category_id: Number(categoryId),
				name: name.trim(),
				description: description.trim(),
				image_url: imageUrl.trim(),
				base_price: Number(basePrice),
				discount_price: Number(discountPrice),
				cost_price: Number(costPrice),
				sku: sku.trim(),
				stock_quantity: Number(stockQuantity),
				track_stock: Boolean(trackStock),
				is_available: Boolean(isAvailable),
				food_type: foodType,
				spicy_level: spicyLevel,
				priority: Number(priority)
			};

			const res = await api.put(`/admin/catalog/products/${productId}`, payload);
			if (res.success) {
				toast.success('প্রোডাক্ট সফলভাবে আপডেট হয়েছে!');
				goto('/admin/catalog/products');
			} else {
				toast.error(res.error || 'আপডেট ব্যর্থ হয়েছে');
			}
		} catch (err) {
			toast.error('সার্ভারে যোগাযোগে সমস্যা হয়েছে');
		} finally {
			saving = false;
		}
	}

	onMount(() => {
		loadProduct();
	});
</script>

<svelte:head>
	<title>প্রোডাক্ট এডিট #{productId} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-5xl mx-auto">
	<!-- Page Header -->
	<div class="flex items-center justify-between pb-4 border-b border-slate-200/80">
		<div class="flex items-center gap-3">
			<a href="/admin/catalog/products">
				<Button variant="outline" size="icon" class="rounded-xl border-slate-200 text-slate-700 hover:text-slate-900 h-10 w-10">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<h1 class="text-xl lg:text-2xl font-bold text-slate-900 tracking-tight flex items-center gap-2">
					<Package class="w-6 h-6 text-[#5B4DFF]" />
					<span>প্রোডাক্ট এডিট করুন (Edit Product #{productId})</span>
				</h1>
				<p class="text-xs text-slate-400 mt-0.5">
					খাবার বা গ্রোসারি পণ্যের মূল্য ও স্টক সংশোধন
				</p>
			</div>
		</div>

		<Badge variant="outline" class="border-[#5B4DFF]/30 text-[#5B4DFF] bg-[#5B4DFF]/5 text-xs font-semibold px-2.5 py-1">
			100% Dedicated Full Page
		</Badge>
	</div>

	{#if loading}
		<div class="py-24 text-center text-slate-400">
			<RefreshCw class="w-8 h-8 animate-spin mx-auto text-[#5B4DFF] mb-3" />
			<p class="text-sm">প্রোডাক্ট তথ্য লোড হচ্ছে...</p>
		</div>
	{:else}
		<!-- Form Layout (2 Columns) -->
		<form onsubmit={handleUpdate} class="grid grid-cols-1 lg:grid-cols-3 gap-6">
			<!-- Left Column: General Info & Pricing (2 Cols) -->
			<div class="lg:col-span-2 space-y-6">
				<!-- General Info Card -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
					<CardHeader class="p-6 border-b border-slate-100">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<Package class="w-4 h-4 text-[#5B4DFF]" />
							<span>সাধারণ তথ্য</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6 space-y-4">
						<div>
							<label for="edit-name" class="text-xs font-bold text-slate-700 block mb-1.5">
								প্রোডাক্টের নাম *
							</label>
							<Input
								id="edit-name"
								bind:value={name}
								class="h-11 rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
								required
							/>
						</div>

						<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
							<div>
								<label for="edit-store" class="text-xs font-bold text-slate-700 block mb-1.5">
									রেস্তোরাঁ / স্টোর
								</label>
								<select
									id="edit-store"
									bind:value={restaurantId}
									class="w-full h-11 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-medium focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
								>
									{#each stores as store}
										<option value={store.id}>{store.name}</option>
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
									{#each availableCategories as cat}
										<option value={cat.id}>{cat.name}</option>
									{/each}
								</select>
							</div>
						</div>

						<div>
							<label for="edit-desc" class="text-xs font-bold text-slate-700 block mb-1.5">
								বিস্তারিত বর্ণনা
							</label>
							<Textarea
								id="edit-desc"
								bind:value={description}
								rows={3}
								class="rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
							/>
						</div>

						<div>
							<label for="edit-image" class="text-xs font-bold text-slate-700 block mb-1.5">
								প্রোডাক্ট ইমেজ URL
							</label>
							<Input
								id="edit-image"
								type="url"
								bind:value={imageUrl}
								class="h-11 rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
							/>
						</div>
					</CardContent>
				</Card>

				<!-- Pricing Card -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
					<CardHeader class="p-6 border-b border-slate-100">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<DollarSign class="w-4 h-4 text-[#5B4DFF]" />
							<span>মূল্য ও প্রফিট মার্জিন</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6 grid grid-cols-1 sm:grid-cols-3 gap-4">
						<div>
							<label for="edit-base-price" class="text-xs font-bold text-slate-700 block mb-1.5">
								বিক্রয়মূল্য (Base Price ৳)
							</label>
							<Input
								id="edit-base-price"
								type="number"
								bind:value={basePrice}
								class="h-11 rounded-xl bg-slate-50 border-slate-200 font-bold text-xs focus-visible:ring-[#5B4DFF]"
								required
							/>
						</div>

						<div>
							<label for="edit-disc-price" class="text-xs font-bold text-slate-700 block mb-1.5">
								অফার মূল্য (Discount ৳)
							</label>
							<Input
								id="edit-disc-price"
								type="number"
								bind:value={discountPrice}
								class="h-11 rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
							/>
						</div>

						<div>
							<label for="edit-cost-price" class="text-xs font-bold text-slate-700 block mb-1.5">
								ক্রয়মূল্য (Cost Price ৳)
							</label>
							<Input
								id="edit-cost-price"
								type="number"
								bind:value={costPrice}
								class="h-11 rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
							/>
						</div>
					</CardContent>
				</Card>
			</div>

			<!-- Right Column: Inventory & Attributes (1 Col) -->
			<div class="space-y-6">
				<!-- Inventory Card -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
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
										bind:value={stockQuantity}
										class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-bold"
									/>
								</div>
							{/if}

							<div class="pt-2 border-t border-slate-100 flex items-center justify-between">
								<div>
									<div class="text-xs font-bold text-slate-800">গ্রাহকদের জন্য সক্রিয় রাখুন</div>
									<div class="text-[10px] text-slate-400">তাত্ক্ষণিক আউট অফ স্টক সুইচ</div>
								</div>
								<Switch bind:checked={isAvailable} />
							</div>
						</div>
					</CardContent>
				</Card>

				<!-- Attributes Card -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
					<CardHeader class="p-6 border-b border-slate-100">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<Tags class="w-4 h-4 text-[#5B4DFF]" />
							<span>বৈশিষ্ট্য</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6 space-y-4">
						<div>
							<label for="edit-food-type" class="text-xs font-bold text-slate-700 block mb-1.5">
								খাদ্য টাইপ
							</label>
							<select
								id="edit-food-type"
								bind:value={foodType}
								class="w-full h-10 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-medium focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
							>
								<option value="HALAL">১০০% হালাল (HALAL)</option>
								<option value="VEG">নিরামিষ / ভেজিটেরিয়ান (VEG)</option>
								<option value="NON_VEG">নন-ভেজ (NON-VEG)</option>
							</select>
						</div>

						<div>
							<label for="edit-spicy-level" class="text-xs font-bold text-slate-700 block mb-1.5">
								ঝালের মাত্রা
							</label>
							<select
								id="edit-spicy-level"
								bind:value={spicyLevel}
								class="w-full h-10 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-medium focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
							>
								<option value="MILD">হালকা ঝাল (MILD)</option>
								<option value="MEDIUM">মাঝারি ঝাল (MEDIUM)</option>
								<option value="HOT">ঝাল / স্পাইসি (HOT)</option>
							</select>
						</div>

						<div>
							<label for="edit-priority" class="text-xs font-bold text-slate-700 block mb-1.5">
								প্রদর্শন অগ্রাধিকার
							</label>
							<Input
								id="edit-priority"
								type="number"
								bind:value={priority}
								class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs"
							/>
						</div>
					</CardContent>
				</Card>

				<!-- Save Button -->
				<Button
					type="submit"
					class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-12 text-sm font-semibold shadow-md shadow-[#5B4DFF]/25 flex items-center justify-center gap-2"
					disabled={saving}
				>
					<Save class="w-4 h-4" />
					<span>{saving ? 'আপডেট করা হচ্ছে...' : 'পরিবর্তন সংরক্ষণ করুন'}</span>
				</Button>
			</div>
		</form>
	{/if}
</div>
