<script lang="ts">
	import { t, i18n } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { onMount } from 'svelte';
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
		CheckCircle2,
		AlertCircle,
		Sparkles
	} from 'lucide-svelte';

	interface StoreItem {
		id: string;
		business_name: string;
		currency?: string;
		country?: { currency?: string; currency_code?: string };
	}

	interface CategoryItem {
		id: string;
		name: string;
		name_bn?: string;
		merchant_id?: string;
	}

	let saving = $state(false);
	let loading = $state(true);

	let stores = $state<StoreItem[]>([]);
	let categories = $state<CategoryItem[]>([]);

	// Form values
	let name = $state('');
	let nameBn = $state('');
	let merchantId = $state<string>('');
	let categoryId = $state<string>('');
	let description = $state('');
	let imageUrl = $state('');
	let unit = $state('');
	let basePrice = $state<number>(0);
	let compareAtPrice = $state<number>(0);
	let costPrice = $state<number>(0);
	let sku = $state('');
	let stockQuantity = $state<number>(50);
	let trackStock = $state(false);
	let isAvailable = $state(true);
	let isFeatured = $state(false);
	let foodType = $state('HALAL');
	let sortOrder = $state<number>(0);

	async function loadDependencies() {
		try {
			loading = true;
			const [storeRes, catRes] = await Promise.all([
				api.get<StoreItem[]>('/admin/stores'),
				api.get<CategoryItem[]>('/admin/catalog/categories')
			]);

			if (storeRes.success && storeRes.data) {
				stores = storeRes.data;
				if (stores.length > 0) merchantId = stores[0].id;
			}
			if (catRes.success && catRes.data) {
				categories = catRes.data;
				if (categories.length > 0) categoryId = categories[0].id;
			}
		} catch (err) {
			toast.error(t('p4_toast_ae409ecc'));
		} finally {
			loading = false;
		}
	}

	let availableCategories = $derived.by(() => {
		if (!merchantId) return categories;
		return categories.filter((c) => !c.merchant_id || c.merchant_id === merchantId);
	});

	let selectedStoreCurrency = $derived.by(() => {
		const store = stores.find((s) => s.id === merchantId);
		return (
			store?.currency ||
			store?.country?.currency ||
			store?.country?.currency_code ||
			i18n.currency ||
			country.current.currency
		).toUpperCase();
	});

	let selectedCurrencySymbol = $derived(
		i18n.fxRates[selectedStoreCurrency]?.symbol ?? selectedStoreCurrency
	);

	async function handleSubmit(e: Event) {
		e.preventDefault();
		if (!name.trim()) {
			toast.error(t('p4_toast_d064b413'));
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
				category_id: categoryId ? categoryId : undefined,
				name: name.trim(),
				name_bn: nameBn.trim() || undefined,
				description: description.trim() || undefined,
				image_url: imageUrl.trim() || undefined,
				base_price: Number(basePrice),
				compare_at_price: Number(compareAtPrice) || 0,
				cost_price: Number(costPrice) || 0,
				currency: selectedStoreCurrency,
				sku: sku.trim() || undefined,
				stock_quantity: trackStock ? Number(stockQuantity) : null,
				track_stock: Boolean(trackStock),
				is_available: Boolean(isAvailable),
				is_featured: Boolean(isFeatured),
				dietary_tags: foodType ? [foodType] : ['HALAL'],
				sort_order: Number(sortOrder) || 0
			};

			const res = await api.post('/admin/catalog/products', payload);
			if (res.success) {
				toast.success(t('p4_toast_895c49b5'));
				goto('/admin/catalog/products');
			} else {
				toast.error(res.error || 'প্রোডাক্ট সংরক্ষণ ব্যর্থ হয়েছে');
			}
		} catch (err) {
			toast.error(t('p4_toast_76fee99d'));
		} finally {
			saving = false;
		}
	}

	onMount(() => {
		loadDependencies();
	});
</script>

<svelte:head>
	<title>নতুন প্রোডাক্ট যোগ করুন | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-5xl mx-auto pb-12">
	<!-- Page Header -->
	<div class="flex items-center justify-between pb-4 border-b border-slate-200">
		<div class="flex items-center gap-3">
			<a href="/admin/catalog/products">
				<Button variant="outline" size="icon" class="rounded-xl border-slate-200 text-slate-700 hover:text-slate-900 h-10 w-10 cursor-pointer shadow-2xs">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<h1 class="text-xl lg:text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
					<Package class="w-6 h-6 text-[#5B4DFF]" />
					<span>নতুন প্রোডাক্ট যুক্ত করুন (Add Product)</span>
				</h1>
				<p class="text-xs text-slate-400 mt-0.5 font-medium">
					খাবার বা গ্রোসারি পণ্যের সঠিক বিবরণ, মূল্য (টাকায়) ও ইনভেন্টরি কনফিগারেশন
				</p>
			</div>
		</div>

		<Badge variant="outline" class="border-[#5B4DFF]/30 text-[#5B4DFF] bg-[#5B4DFF]/5 text-xs font-bold px-3 py-1">
			ক্যাটালগ ক্রিয়েটর
		</Badge>
	</div>

	<!-- Form Layout (2 Columns) -->
	<form onsubmit={handleSubmit} class="grid grid-cols-1 lg:grid-cols-3 gap-6">
		<!-- Left Column: General Info & Pricing (2 Cols) -->
		<div class="lg:col-span-2 space-y-6">
			<!-- General Info Card -->
			<Card class="rounded-2xl border-slate-200/90 shadow-2xs bg-white">
				<CardHeader class="p-5 sm:p-6 border-b border-slate-100">
					<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
						<Package class="w-4 h-4 text-[#5B4DFF]" />
						<span>সাধারণ তথ্য (General Details)</span>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-5 sm:p-6 space-y-4">
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
						<div>
							<label for="product-name" class="text-xs font-bold text-slate-700 block mb-1.5">
								প্রোডাক্টের নাম (ইংরেজি) *
							</label>
							<Input
								id="product-name"
								bind:value={name}
								placeholder="e.g. Basmati Mutton Kacchi Biryani"
								class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-semibold focus-visible:ring-[#5B4DFF]"
								required
							/>
						</div>

						<div>
							<label for="product-name-bn" class="text-xs font-bold text-slate-700 block mb-1.5">
								প্রোডাক্টের নাম (বাংলা)
							</label>
							<Input
								id="product-name-bn"
								bind:value={nameBn}
								placeholder="e.g. বাসমতী খাসির কাচ্চি বিরিয়ানি"
								class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-semibold focus-visible:ring-[#5B4DFF]"
							/>
						</div>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
						<div>
							<label for="restaurant-select" class="text-xs font-bold text-slate-700 block mb-1.5">
								রেস্তোরাঁ / স্টোর নির্বাচন করুন *
							</label>
							<select
								id="restaurant-select"
								bind:value={merchantId}
								class="w-full h-10 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-semibold text-slate-800 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
								required
							>
								{#each stores as store}
									<option value={store.id}>{store.business_name}</option>
								{/each}
							</select>
						</div>

						<div>
							<label for="category-select" class="text-xs font-bold text-slate-700 block mb-1.5">
								ক্যাটাগরি নির্বাচন করুন
							</label>
							<select
								id="category-select"
								bind:value={categoryId}
								class="w-full h-10 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-semibold text-slate-800 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
							>
								<option value="">জেনারেল / ক্যাটাগরি ছাড়া</option>
								{#each availableCategories as cat}
									<option value={cat.id}>{cat.name_bn || cat.name}</option>
								{/each}
							</select>
						</div>
					</div>

					<div>
						<label for="product-description" class="text-xs font-bold text-slate-700 block mb-1.5">
							বিস্তারিত বর্ণনা (Description)
						</label>
						<Textarea
							id="product-description"
							bind:value={description}
							rows={3}
							placeholder="উপকরণ, রান্নার ধরণ, পরিমাণ ও বিশেষত্ব লিখুন..."
							class="rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
						/>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
						<div class="sm:col-span-2">
							<label for="product-image" class="text-xs font-bold text-slate-700 block mb-1.5">
								প্রোডাক্ট ইমেজ URL (Image URL)
							</label>
							<Input
								id="product-image"
								type="url"
								bind:value={imageUrl}
								placeholder="https://images.unsplash.com/photo-..."
								class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
							/>
						</div>

						<div>
							<label for="product-unit" class="text-xs font-bold text-slate-700 block mb-1.5">
								পরিমাপ একক (Unit)
							</label>
							<Input
								id="product-unit"
								bind:value={unit}
								placeholder="e.g. ১ প্যাক / ১ কেজি"
								class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
							/>
						</div>
					</div>
				</CardContent>
			</Card>

			<!-- Pricing Card -->
			<Card class="rounded-2xl border-slate-200/90 shadow-2xs bg-white">
				<CardHeader class="p-5 sm:p-6 border-b border-slate-100">
					<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
						<DollarSign class="w-4 h-4 text-[#5B4DFF]" />
						<span>মূল্য নির্ধারণ ({selectedStoreCurrency})</span>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-5 sm:p-6 grid grid-cols-1 sm:grid-cols-3 gap-4">
					<div>
						<label for="base-price" class="text-xs font-bold text-slate-700 block mb-1.5">
							বিক্রয়মূল্য (Selling Price {selectedCurrencySymbol}) *
						</label>
						<Input
							id="base-price"
							type="number"
							min="0.01"
							step="0.01"
							inputmode="decimal"
							bind:value={basePrice}
							placeholder="290"
							class="h-10 rounded-xl bg-slate-50 border-slate-200 font-black text-slate-900 text-sm focus-visible:ring-[#5B4DFF]"
							required
						/>
					</div>

					<div>
						<label for="compare-price" class="text-xs font-bold text-slate-700 block mb-1.5">
							পূর্বের / আসল মূল্য (Compare Price {selectedCurrencySymbol})
						</label>
						<Input
							id="compare-price"
							type="number"
							min="0"
							step="0.01"
							inputmode="decimal"
							bind:value={compareAtPrice}
							placeholder="340"
							class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-semibold focus-visible:ring-[#5B4DFF]"
						/>
						<span class="text-[10px] text-slate-400 mt-1 block">ডিসকাউন্ট দেখাতে আসল দাম লিখুন</span>
					</div>

					<div>
						<label for="cost-price" class="text-xs font-bold text-slate-700 block mb-1.5">
							ক্রয়মূল্য / খরচ (Cost Price {selectedCurrencySymbol})
						</label>
						<Input
							id="cost-price"
							type="number"
							min="0"
							step="0.01"
							inputmode="decimal"
							bind:value={costPrice}
							placeholder="190"
							class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-semibold focus-visible:ring-[#5B4DFF]"
						/>
						<span class="text-[10px] text-slate-400 mt-1 block">লাভ হিসাবের জন্য ঐচ্ছিক</span>
					</div>
				</CardContent>
			</Card>
		</div>

		<!-- Right Column: Inventory & Attributes (1 Col) -->
		<div class="space-y-6">
			<!-- Inventory & Stock Control Card -->
			<Card class="rounded-2xl border-slate-200/90 shadow-2xs bg-white">
				<CardHeader class="p-5 sm:p-6 border-b border-slate-100">
					<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
						<Boxes class="w-4 h-4 text-[#5B4DFF]" />
						<span>ইনভেন্টরি ও স্টক নিয়ন্ত্রণ</span>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-5 sm:p-6 space-y-4">
					<div>
						<label for="product-sku" class="text-xs font-bold text-slate-700 block mb-1.5">
							বারকোড / SKU কোড
						</label>
						<Input
							id="product-sku"
							bind:value={sku}
							placeholder="e.g. KB-KACHI-01"
							class="h-10 rounded-xl bg-slate-50 border-slate-200 font-mono text-xs focus-visible:ring-[#5B4DFF]"
						/>
					</div>

					<div class="pt-2 border-t border-slate-100 space-y-3">
						<div class="flex items-center justify-between">
							<div>
								<div class="text-xs font-bold text-slate-800">স্টক ট্র্যাকিং চালু করুন</div>
								<div class="text-[10px] text-slate-400">প্রতিটি অর্ডারে স্টক স্বয়ংক্রিয় কমবে</div>
							</div>
							<Switch bind:checked={trackStock} />
						</div>

						{#if trackStock}
							<div>
								<label for="stock-qty" class="text-xs font-bold text-slate-700 block mb-1">
									বর্তমান মজুত স্টক সংখ্যা
								</label>
								<Input
									id="stock-qty"
									type="number"
									bind:value={stockQuantity}
									class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-bold"
								/>
							</div>
						{/if}

						<div class="pt-2 border-t border-slate-100 flex items-center justify-between">
							<div>
								<div class="text-xs font-bold text-slate-800">গ্রাহকদের জন্য সক্রিয় রাখুন</div>
								<div class="text-[10px] text-slate-400">ইন-স্টক লাইভ স্ট্যাটাস</div>
							</div>
							<Switch bind:checked={isAvailable} />
						</div>

						<div class="pt-2 border-t border-slate-100 flex items-center justify-between">
							<div>
								<div class="text-xs font-bold text-slate-800">ফিচার্ড প্রোডাক্ট হিসেবে চিহ্নিত করুন</div>
								<div class="text-[10px] text-slate-400">হোমপেজের টপে দেখাবে</div>
							</div>
							<Switch bind:checked={isFeatured} />
						</div>
					</div>
				</CardContent>
			</Card>

			<!-- Attributes Card -->
			<Card class="rounded-2xl border-slate-200/90 shadow-2xs bg-white">
				<CardHeader class="p-5 sm:p-6 border-b border-slate-100">
					<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
						<Tags class="w-4 h-4 text-[#5B4DFF]" />
						<span>বৈশিষ্ট্য ও প্রেফারেন্স</span>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-5 sm:p-6 space-y-4">
					<div>
						<label for="food-type-select" class="text-xs font-bold text-slate-700 block mb-1.5">
							খাদ্য টাইপ (Dietary Tag)
						</label>
						<select
							id="food-type-select"
							bind:value={foodType}
							class="w-full h-10 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-semibold focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
						>
							<option value="HALAL">১০০% হালাল (HALAL)</option>
							<option value="VEG">নিরামিষ / ভেজিটেরিয়ান (VEG)</option>
							<option value="NON_VEG">নন-ভেজ (NON-VEG)</option>
							<option value="ORGANIC">অর্গানিক / তাজা (ORGANIC)</option>
						</select>
					</div>

					<div>
						<label for="sort-order" class="text-xs font-bold text-slate-700 block mb-1.5">
							প্রদর্শন অগ্রাধিকার (Sort Order)
						</label>
						<Input
							id="sort-order"
							type="number"
							bind:value={sortOrder}
							placeholder="0"
							class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs"
						/>
					</div>
				</CardContent>
			</Card>

			<!-- Submit Button Card -->
			<Button
				type="submit"
				class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-12 text-xs font-bold shadow-sm shadow-[#5B4DFF]/30 flex items-center justify-center gap-2 cursor-pointer transition-all active:scale-95"
				disabled={saving}
			>
				<Save class="w-4 h-4" />
				<span>{saving ? 'প্রোডাক্ট সংরক্ষণ করা হচ্ছে...' : 'প্রোডাক্ট সংরক্ষণ করুন'}</span>
			</Button>
		</div>
	</form>
</div>
