<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import {
		Globe,
		Package,
		ArrowLeft,
		Save,
		Loader2,
		Truck,
		Snowflake,
		Leaf,
		Flame,
		ShieldAlert,
		Check,
		X,
		ChevronDown,
		Search,
		Info,
		Sparkles
	} from 'lucide-svelte';

	// ── State ──
	let loading = $state(true);
	let saving = $state(false);
	let loadingProducts = $state(true);

	// Merchant global settings
	let globalEnabled = $state(false);
	let shippingCountries = $state<string[]>([]);
	let preparationDays = $state<number | ''>(3);
	let shippingPolicy = $state('');

	// Products list
	interface ProductItem {
		id: string;
		name: string;
		name_bn?: string;
		price: number;
		currency: string;
		image_urls?: string[];
		is_available: boolean;
		is_global_shippable: boolean;
		shipping_weight_gram?: number;
		shipping_category?: string;
		shelf_life_days?: number;
		global_price?: number;
		global_currency?: string;
		_saving?: boolean;
	}
	let products = $state<ProductItem[]>([]);
	let productSearch = $state('');
	let expandedProduct = $state<string | null>(null);

	// Country options for multi-select
	let availableCountries = $state<{ code: string; name: string }[]>([]);
	let showCountryDropdown = $state(false);

	const isBn = $derived(i18n.isBangla);

	const shippingCategories = [
		{ value: 'dry', label: 'Dry Goods', labelBn: 'শুকনো খাবার', icon: 'leaf' },
		{ value: 'frozen', label: 'Frozen', labelBn: 'ফ্রোজেন', icon: 'snowflake' },
		{ value: 'ambient', label: 'Ambient', labelBn: 'সাধারণ তাপমাত্রা', icon: 'flame' },
		{ value: 'fragile', label: 'Fragile', labelBn: 'ভঙ্গুর', icon: 'shield' }
	];

	let filteredProducts = $derived(
		products.filter((p) => {
			if (!productSearch) return true;
			const q = productSearch.toLowerCase();
			return (
				p.name.toLowerCase().includes(q) ||
				(p.name_bn && p.name_bn.includes(productSearch))
			);
		})
	);

	onMount(async () => {
		await Promise.all([loadSettings(), loadProducts(), loadCountries()]);
	});

	async function loadSettings() {
		try {
			const res = await api.get<{
				global_shipping_enabled: boolean;
				global_shipping_countries: string[];
				shipping_preparation_days?: number;
				shipping_policy?: string;
			}>('/restaurants/my/global-shipping');
			if (res.success && res.data) {
				globalEnabled = res.data.global_shipping_enabled;
				shippingCountries = res.data.global_shipping_countries || [];
				preparationDays = res.data.shipping_preparation_days ?? 3;
				shippingPolicy = res.data.shipping_policy || '';
			}
		} catch {
			toast.error(isBn ? 'সেটিংস লোড করা যায়নি' : 'Failed to load settings');
		} finally {
			loading = false;
		}
	}

	async function loadProducts() {
		try {
			const res = await api.get<ProductItem[]>('/restaurants/my/global-products');
			if (res.success && Array.isArray(res.data)) {
				products = res.data;
			}
		} catch {
			toast.error(isBn ? 'পণ্য লোড করা যায়নি' : 'Failed to load products');
		} finally {
			loadingProducts = false;
		}
	}

	async function loadCountries() {
		try {
			const res = await api.get<{ code: string; name: string }[]>('/config/countries');
			if (res.success && Array.isArray(res.data)) {
				availableCountries = res.data;
			}
		} catch {
			// fallback
			availableCountries = [
				{ code: 'BD', name: 'Bangladesh' },
				{ code: 'IN', name: 'India' },
				{ code: 'US', name: 'United States' },
				{ code: 'GB', name: 'United Kingdom' },
				{ code: 'AE', name: 'UAE' },
				{ code: 'SA', name: 'Saudi Arabia' },
				{ code: 'MY', name: 'Malaysia' },
				{ code: 'SG', name: 'Singapore' },
				{ code: 'CA', name: 'Canada' },
				{ code: 'AU', name: 'Australia' }
			];
		}
	}

	async function saveSettings() {
		saving = true;
		try {
			const res = await api.put('/restaurants/my/global-shipping', {
				global_shipping_enabled: globalEnabled,
				global_shipping_countries: shippingCountries,
				shipping_preparation_days: Number(preparationDays) || 3,
				shipping_policy: shippingPolicy
			});
			if (res.success) {
				toast.success(isBn ? 'গ্লোবাল শিপিং সেটিংস আপডেট হয়েছে!' : 'Global shipping settings updated!');
			} else {
				toast.error(res.error || (isBn ? 'আপডেট ব্যর্থ' : 'Update failed'));
			}
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'সার্ভার ত্রুটি' : 'Server error'));
		} finally {
			saving = false;
		}
	}

	function toggleCountry(code: string) {
		if (shippingCountries.includes(code)) {
			shippingCountries = shippingCountries.filter((c) => c !== code);
		} else {
			shippingCountries = [...shippingCountries, code];
		}
	}

	async function toggleProductGlobal(product: ProductItem) {
		product._saving = true;
		products = [...products]; // trigger reactivity
		const newVal = !product.is_global_shippable;
		try {
			const res = await api.put(`/restaurants/my/products/${product.id}/global-shipping`, {
				is_global_shippable: newVal
			});
			if (res.success) {
				product.is_global_shippable = newVal;
				toast.success(
					newVal
						? (isBn ? 'গ্লোবাল শিপিং চালু হয়েছে' : 'Global shipping enabled')
						: (isBn ? 'গ্লোবাল শিপিং বন্ধ হয়েছে' : 'Global shipping disabled')
				);
			}
		} catch {
			toast.error(isBn ? 'আপডেট ব্যর্থ' : 'Update failed');
		} finally {
			product._saving = false;
			products = [...products];
		}
	}

	async function saveProductShipping(product: ProductItem) {
		product._saving = true;
		products = [...products];
		try {
			const res = await api.put(`/restaurants/my/products/${product.id}/global-shipping`, {
				is_global_shippable: product.is_global_shippable,
				shipping_weight_gram: product.shipping_weight_gram || null,
				shipping_category: product.shipping_category || null,
				shelf_life_days: product.shelf_life_days || null,
				global_price: product.global_price || null,
				global_currency: product.global_currency || null
			});
			if (res.success) {
				toast.success(isBn ? 'পণ্যের শিপিং সেটিংস আপডেট হয়েছে' : 'Product shipping settings updated');
				expandedProduct = null;
			} else {
				toast.error(res.error || (isBn ? 'আপডেট ব্যর্থ' : 'Update failed'));
			}
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'সার্ভার ত্রুটি' : 'Server error'));
		} finally {
			product._saving = false;
			products = [...products];
		}
	}

	function getCategoryIcon(cat: string) {
		switch (cat) {
			case 'frozen': return Snowflake;
			case 'dry': return Leaf;
			case 'ambient': return Flame;
			case 'fragile': return ShieldAlert;
			default: return Package;
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'গ্লোবাল শিপিং সেটিংস' : 'Global Shipping Settings'} | KAZI</title>
</svelte:head>

<div class="max-w-4xl mx-auto space-y-6 pb-20">
	<!-- Header -->
	<div class="flex items-center gap-3">
		<a href="/merchant/settings" class="p-2 rounded-xl hover:bg-slate-100 dark:hover:bg-white/10 transition-colors">
			<ArrowLeft class="w-5 h-5 text-slate-600 dark:text-slate-300" />
		</a>
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
				<Globe class="w-5 h-5 sm:w-6 sm:h-6 text-[#5B4DFF] dark:text-[#00EB79] shrink-0" />
				<span>{isBn ? 'গ্লোবাল শিপিং' : 'Global Shipping'}</span>
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
				{isBn ? 'আপনার পণ্য বিশ্বব্যাপী বিক্রি করুন' : 'Sell your products worldwide'}
			</p>
		</div>
	</div>

	{#if loading}
		<div class="space-y-4">
			{#each [1, 2, 3] as _}
				<div class="bg-white dark:bg-[#0f2a21] rounded-2xl border border-slate-200/80 dark:border-white/10 p-6 animate-pulse">
					<div class="h-5 w-48 bg-slate-200 dark:bg-white/10 rounded-lg mb-3"></div>
					<div class="h-4 w-72 bg-slate-100 dark:bg-white/5 rounded-lg"></div>
				</div>
			{/each}
		</div>
	{:else}
		<!-- ═══ Master Toggle ═══ -->
		<div class="bg-gradient-to-br {globalEnabled ? 'from-emerald-50 to-teal-50/50 dark:from-emerald-950/40 dark:to-teal-950/30 border-emerald-200/80 dark:border-emerald-500/30' : 'from-white to-slate-50/50 dark:from-[#0f2a21] dark:to-[#0a1f17] border-slate-200/80 dark:border-white/10'} rounded-2xl border p-6 shadow-xs transition-all duration-300">
			<div class="flex items-start justify-between gap-4">
				<div class="flex items-start gap-3">
					<div class="w-11 h-11 rounded-xl {globalEnabled ? 'bg-emerald-500/15 text-emerald-600 dark:text-emerald-400' : 'bg-slate-100 dark:bg-white/10 text-slate-500 dark:text-slate-400'} flex items-center justify-center transition-all">
						<Globe class="w-5.5 h-5.5" />
					</div>
					<div>
						<h2 class="text-base font-black text-slate-900 dark:text-white">
							{isBn ? 'গ্লোবাল শিপিং চালু করুন' : 'Enable Global Shipping'}
						</h2>
						<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5 max-w-md">
							{isBn
								? 'এটি চালু করলে আপনি নির্বাচিত পণ্য বিশ্বের যেকোনো দেশে পাঠাতে পারবেন। প্রতিটি পণ্যের জন্য আলাদাভাবে গ্লোবাল শিপিং সেট করতে হবে।'
								: 'Enable this to ship selected products to customers worldwide. You\'ll need to mark individual products as globally shippable.'}
						</p>
					</div>
				</div>
				<!-- Custom toggle with globe icon -->
				<button
					type="button"
					onclick={() => { globalEnabled = !globalEnabled; }}
					class="relative w-14 h-7 rounded-full transition-all duration-300 cursor-pointer focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] {globalEnabled ? 'bg-emerald-500 shadow-emerald-200 dark:shadow-emerald-900/40 shadow-md' : 'bg-slate-200 dark:bg-white/15'}"
					aria-checked={globalEnabled}
					role="switch"
				>
					<span class="absolute top-0.5 {globalEnabled ? 'left-[30px]' : 'left-0.5'} w-6 h-6 rounded-full bg-white shadow-sm transition-all duration-300 flex items-center justify-center">
						{#if globalEnabled}
							<Globe class="w-3.5 h-3.5 text-emerald-500" />
						{:else}
							<Globe class="w-3.5 h-3.5 text-slate-400" />
						{/if}
					</span>
				</button>
			</div>

			{#if globalEnabled}
				<div class="mt-4 pt-4 border-t border-emerald-200/60 dark:border-emerald-500/20 flex items-center gap-2 text-xs text-emerald-700 dark:text-emerald-400">
					<Sparkles class="w-3.5 h-3.5" />
					<span>{isBn ? 'গ্লোবাল শিপিং সক্রিয় — নিচে আপনার পণ্যগুলো কনফিগার করুন' : 'Global shipping is active — configure your products below'}</span>
				</div>
			{/if}
		</div>

		{#if globalEnabled}
			<!-- ═══ Shipping Configuration ═══ -->
			<div class="bg-white dark:bg-[#0f2a21] rounded-2xl border border-slate-200/80 dark:border-white/10 shadow-xs overflow-hidden">
				<div class="px-6 py-4 border-b border-slate-100 dark:border-white/5">
					<h3 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
						<Truck class="w-4 h-4 text-[#5B4DFF]" />
						{isBn ? 'শিপিং কনফিগারেশন' : 'Shipping Configuration'}
					</h3>
				</div>
				<div class="p-6 space-y-5">
					<!-- Preparation Days -->
					<div>
						<label class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5">
							{isBn ? 'শিপিং প্রস্তুতির সময় (দিন)' : 'Shipping Preparation Time (days)'}
						</label>
						<input
							type="number"
							bind:value={preparationDays}
							min="1"
							max="30"
							class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-white/15 text-sm bg-white dark:bg-[#0a1f17] text-slate-800 dark:text-white focus:border-[#5B4DFF] focus:outline-none"
							placeholder="3"
						/>
						<p class="text-[11px] text-slate-400 mt-1">
							{isBn ? 'কুরিয়ারে হস্তান্তরের আগে আপনার কতদিন প্রস্তুতি লাগবে' : 'How many days you need to prepare before handing to courier'}
						</p>
					</div>

					<!-- Shipping Countries -->
					<div>
						<label class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5">
							{isBn ? 'শিপিং দেশসমূহ' : 'Shipping Destinations'}
						</label>
						<p class="text-[11px] text-slate-400 mb-2">
							{isBn ? 'খালি রাখলে সব দেশে পাঠানো যাবে' : 'Leave empty to ship to all countries'}
						</p>

						<!-- Selected tags -->
						<div class="flex flex-wrap gap-1.5 mb-2">
							{#each shippingCountries as code}
								{@const country = availableCountries.find(c => c.code === code)}
								<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-400 text-xs font-semibold border border-emerald-200/60 dark:border-emerald-500/25">
									{country?.name || code}
									<button
										type="button"
										onclick={() => toggleCountry(code)}
										class="p-0.5 rounded-full hover:bg-emerald-200 dark:hover:bg-emerald-500/30 cursor-pointer"
									>
										<X class="w-3 h-3" />
									</button>
								</span>
							{/each}
						</div>

						<!-- Country dropdown -->
						<div class="relative">
							<button
								type="button"
								onclick={() => (showCountryDropdown = !showCountryDropdown)}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-white/15 text-sm bg-white dark:bg-[#0a1f17] text-left text-slate-500 dark:text-slate-400 flex items-center justify-between cursor-pointer hover:border-[#5B4DFF] transition-colors"
							>
								<span>{isBn ? 'দেশ যোগ করুন...' : 'Add countries...'}</span>
								<ChevronDown class="w-4 h-4" />
							</button>

							{#if showCountryDropdown}
								<div class="absolute z-50 w-full mt-1 max-h-48 overflow-y-auto bg-white dark:bg-[#0f2a21] border border-slate-200 dark:border-white/15 rounded-xl shadow-lg">
									{#each availableCountries.filter(c => !shippingCountries.includes(c.code)) as country}
										<button
											type="button"
											onclick={() => { toggleCountry(country.code); showCountryDropdown = false; }}
											class="w-full px-3 py-2 text-left text-sm text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-white/5 cursor-pointer flex items-center gap-2"
										>
											{#if country.code}
												<span class="inline-flex items-center justify-center px-1.5 py-0.5 rounded bg-slate-100 dark:bg-white/10 border border-slate-200 dark:border-white/15 text-[10px] font-mono font-black tracking-wider text-slate-700 dark:text-slate-200 shrink-0 uppercase">{country.code}</span>
											{:else}
												<Globe class="w-4 h-4 text-slate-400 shrink-0" />
											{/if}
											{country.name}
										</button>
									{/each}
								</div>
							{/if}
						</div>
					</div>

					<!-- Shipping Policy -->
					<div>
						<label class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5">
							{isBn ? 'শিপিং পলিসি (ঐচ্ছিক)' : 'Shipping Policy (optional)'}
						</label>
						<textarea
							bind:value={shippingPolicy}
							rows={3}
							class="w-full px-3 py-2 rounded-xl border border-slate-200 dark:border-white/15 text-sm bg-white dark:bg-[#0a1f17] text-slate-800 dark:text-white focus:border-[#5B4DFF] focus:outline-none resize-none"
							placeholder={isBn ? 'আপনার শিপিং নীতি লিখুন...' : 'Describe your shipping policy...'}
						></textarea>
					</div>

					<!-- Save Button -->
					<Button
						onclick={saveSettings}
						disabled={saving}
						class="w-full h-11 rounded-xl bg-[#5B4DFF] hover:bg-[#4A3DE6] text-white font-bold text-sm shadow-sm"
					>
						{#if saving}
							<Loader2 class="w-4 h-4 animate-spin mr-2" />
						{:else}
							<Save class="w-4 h-4 mr-2" />
						{/if}
						{isBn ? 'সেটিংস সংরক্ষণ করুন' : 'Save Settings'}
					</Button>
				</div>
			</div>

			<!-- ═══ Products Management ═══ -->
			<div class="bg-white dark:bg-[#0f2a21] rounded-2xl border border-slate-200/80 dark:border-white/10 shadow-xs overflow-hidden">
				<div class="px-6 py-4 border-b border-slate-100 dark:border-white/5 flex items-center justify-between">
					<h3 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
						<Package class="w-4 h-4 text-[#5B4DFF]" />
						{isBn ? 'পণ্যের গ্লোবাল শিপিং' : 'Product Global Shipping'}
					</h3>
					<span class="text-xs text-slate-400">
						{filteredProducts.filter(p => p.is_global_shippable).length}/{products.length}
						{isBn ? 'টি সক্রিয়' : ' enabled'}
					</span>
				</div>

				<!-- Search -->
				<div class="px-6 py-3 border-b border-slate-100 dark:border-white/5">
					<div class="flex items-center gap-2 h-9 px-3 rounded-lg bg-slate-50 dark:bg-[#0a1f17] border border-slate-200/80 dark:border-white/10">
						<Search class="w-3.5 h-3.5 text-slate-400" />
						<input
							type="text"
							bind:value={productSearch}
							placeholder={isBn ? 'পণ্য খুঁজুন...' : 'Search products...'}
							class="flex-1 bg-transparent border-0 outline-none text-xs text-slate-700 dark:text-white placeholder:text-slate-400"
						/>
					</div>
				</div>

				{#if loadingProducts}
					<div class="p-6 space-y-3">
						{#each [1, 2, 3, 4] as _}
							<div class="animate-pulse flex items-center gap-3 p-3 rounded-xl bg-slate-50 dark:bg-white/5">
								<div class="w-12 h-12 bg-slate-200 dark:bg-white/10 rounded-lg"></div>
								<div class="flex-1">
									<div class="h-4 w-40 bg-slate-200 dark:bg-white/10 rounded mb-1"></div>
									<div class="h-3 w-24 bg-slate-100 dark:bg-white/5 rounded"></div>
								</div>
							</div>
						{/each}
					</div>
				{:else if filteredProducts.length === 0}
					<div class="p-10 text-center">
						<Package class="w-10 h-10 text-slate-300 dark:text-slate-600 mx-auto mb-2" />
						<p class="text-sm text-slate-500 dark:text-slate-400">
							{productSearch
								? (isBn ? 'কোনো পণ্য পাওয়া যায়নি' : 'No products found')
								: (isBn ? 'কোনো পণ্য নেই' : 'No products yet')}
						</p>
					</div>
				{:else}
					<div class="divide-y divide-slate-100 dark:divide-white/5 max-h-[600px] overflow-y-auto">
						{#each filteredProducts as product (product.id)}
							{@const isExpanded = expandedProduct === product.id}
							<div class="transition-all {product.is_global_shippable ? 'bg-emerald-50/30 dark:bg-emerald-950/20' : ''}">
								<!-- Product Row -->
								<div class="flex items-center gap-3 px-6 py-3">
									<!-- Thumbnail -->
									<div class="w-12 h-12 rounded-lg overflow-hidden bg-slate-100 dark:bg-white/10 flex-shrink-0">
										{#if product.image_urls?.[0]}
											<img src={product.image_urls[0]} alt={product.name} class="w-full h-full object-cover" />
										{:else}
											<div class="w-full h-full flex items-center justify-center">
												<Package class="w-5 h-5 text-slate-300 dark:text-slate-600" />
											</div>
										{/if}
									</div>

									<!-- Name & Price -->
									<div class="flex-1 min-w-0">
										<p class="text-sm font-bold text-slate-800 dark:text-white truncate">
											{isBn && product.name_bn ? product.name_bn : product.name}
										</p>
										<p class="text-xs text-slate-500">
											৳{(product.price / 100).toLocaleString()}
											{#if product.shipping_category}
												<span class="ml-1.5 inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-full bg-slate-100 dark:bg-white/10 text-[10px] font-semibold text-slate-600 dark:text-slate-400">
													{product.shipping_category}
												</span>
											{/if}
										</p>
									</div>

									<!-- Toggle -->
									<div class="flex items-center gap-2">
										{#if product.is_global_shippable}
											<button
												type="button"
												onclick={() => (expandedProduct = isExpanded ? null : product.id)}
												class="text-xs text-[#5B4DFF] font-semibold hover:underline cursor-pointer"
											>
												{isBn ? 'সম্পাদনা' : 'Edit'}
											</button>
										{/if}
										<button
											type="button"
											disabled={product._saving}
											onclick={() => toggleProductGlobal(product)}
											class="relative w-10 h-6 rounded-full transition-all cursor-pointer {product.is_global_shippable ? 'bg-emerald-500' : 'bg-slate-200 dark:bg-white/15'}"
										>
											{#if product._saving}
												<Loader2 class="w-3.5 h-3.5 animate-spin text-white absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2" />
											{:else}
												<span class="absolute top-0.5 {product.is_global_shippable ? 'left-[18px]' : 'left-0.5'} w-5 h-5 rounded-full bg-white shadow transition-all flex items-center justify-center">
													{#if product.is_global_shippable}
														<Check class="w-3 h-3 text-emerald-500" />
													{:else}
														<X class="w-3 h-3 text-slate-400" />
													{/if}
												</span>
											{/if}
										</button>
									</div>
								</div>

								<!-- Expanded Details -->
								{#if isExpanded && product.is_global_shippable}
									<div class="px-6 pb-4 pl-[84px] space-y-3 animate-in slide-in-from-top-2 fade-in duration-200">
										<div class="grid grid-cols-2 gap-3">
											<!-- Weight -->
											<div>
												<label class="text-[11px] font-bold text-slate-600 dark:text-slate-400 block mb-1">
													{isBn ? 'ওজন (গ্রাম)' : 'Weight (grams)'}
												</label>
												<input
													type="number"
													bind:value={product.shipping_weight_gram}
													class="w-full h-9 px-2.5 rounded-lg border border-slate-200 dark:border-white/15 text-xs bg-white dark:bg-[#0a1f17] text-slate-800 dark:text-white focus:border-[#5B4DFF] focus:outline-none"
													placeholder="500"
												/>
											</div>

											<!-- Shelf Life -->
											<div>
												<label class="text-[11px] font-bold text-slate-600 dark:text-slate-400 block mb-1">
													{isBn ? 'শেলফ লাইফ (দিন)' : 'Shelf Life (days)'}
												</label>
												<input
													type="number"
													bind:value={product.shelf_life_days}
													class="w-full h-9 px-2.5 rounded-lg border border-slate-200 dark:border-white/15 text-xs bg-white dark:bg-[#0a1f17] text-slate-800 dark:text-white focus:border-[#5B4DFF] focus:outline-none"
													placeholder="30"
												/>
											</div>

											<!-- Global Price -->
											<div>
												<label class="text-[11px] font-bold text-slate-600 dark:text-slate-400 block mb-1">
													{isBn ? 'গ্লোবাল মূল্য' : 'Global Price'}
												</label>
												<input
													type="number"
													min="0.01"
													step="0.01"
													inputmode="decimal"
													bind:value={product.global_price}
													class="w-full h-9 px-2.5 rounded-lg border border-slate-200 dark:border-white/15 text-xs bg-white dark:bg-[#0a1f17] text-slate-800 dark:text-white focus:border-[#5B4DFF] focus:outline-none"
													placeholder={isBn ? 'ঐচ্ছিক' : 'Optional'}
												/>
											</div>

											<!-- Global Currency -->
											<div>
												<label class="text-[11px] font-bold text-slate-600 dark:text-slate-400 block mb-1">
													{isBn ? 'মুদ্রা' : 'Currency'}
												</label>
												<select
													bind:value={product.global_currency}
													class="w-full h-9 px-2.5 rounded-lg border border-slate-200 dark:border-white/15 text-xs bg-white dark:bg-[#0a1f17] text-slate-800 dark:text-white focus:border-[#5B4DFF] focus:outline-none"
												>
													<option value="">—</option>
													<option value="USD">USD ($)</option>
													<option value="BDT">BDT (৳)</option>
													<option value="EUR">EUR (€)</option>
													<option value="GBP">GBP (£)</option>
													<option value="AED">AED</option>
													<option value="SAR">SAR</option>
													<option value="INR">INR (₹)</option>
												</select>
											</div>
										</div>

										<!-- Shipping Category -->
										<div>
											<label class="text-[11px] font-bold text-slate-600 dark:text-slate-400 block mb-1.5">
												{isBn ? 'শিপিং ক্যাটাগরি' : 'Shipping Category'}
											</label>
											<div class="grid grid-cols-4 gap-1.5">
												{#each shippingCategories as cat}
													{@const selected = product.shipping_category === cat.value}
													<button
														type="button"
														onclick={() => { product.shipping_category = cat.value; products = [...products]; }}
														class="flex flex-col items-center gap-1 p-2 rounded-lg border text-[10px] font-semibold cursor-pointer transition-all {selected ? 'border-[#5B4DFF] bg-[#5B4DFF]/5 text-[#5B4DFF]' : 'border-slate-200 dark:border-white/10 text-slate-500 dark:text-slate-400 hover:border-slate-300'}"
													>
														<svelte:component this={getCategoryIcon(cat.value)} class="w-4 h-4" />
														{isBn ? cat.labelBn : cat.label}
													</button>
												{/each}
											</div>
										</div>

										<!-- Save product btn -->
										<Button
											onclick={() => saveProductShipping(product)}
											disabled={product._saving}
											size="sm"
											class="w-full h-9 rounded-lg bg-[#5B4DFF] hover:bg-[#4A3DE6] text-white text-xs font-bold"
										>
											{#if product._saving}
												<Loader2 class="w-3.5 h-3.5 animate-spin mr-1.5" />
											{/if}
											{isBn ? 'পণ্য সংরক্ষণ করুন' : 'Save Product'}
										</Button>
									</div>
								{/if}
							</div>
						{/each}
					</div>
				{/if}
			</div>

			<!-- Info Banner -->
			<div class="flex items-start gap-3 p-4 rounded-xl bg-blue-50 dark:bg-blue-950/30 border border-blue-100 dark:border-blue-500/20">
				<Info class="w-4.5 h-4.5 text-blue-500 mt-0.5 flex-shrink-0" />
				<div class="text-xs text-blue-700 dark:text-blue-400 space-y-1">
					<p class="font-bold">{isBn ? 'গ্লোবাল শিপিং কিভাবে কাজ করে?' : 'How does global shipping work?'}</p>
					<ul class="list-disc pl-4 space-y-0.5 text-blue-600 dark:text-blue-400/80">
						<li>{isBn ? 'গ্লোবাল শিপিং চালু করুন এবং কোন দেশে পাঠাবেন তা সিলেক্ট করুন' : 'Enable global shipping and select destination countries'}</li>
						<li>{isBn ? 'প্রতিটি পণ্যের জন্য আলাদাভাবে গ্লোবাল শিপিং চালু করুন' : 'Enable global shipping for individual products'}</li>
						<li>{isBn ? 'ওজন, শেলফ লাইফ এবং শিপিং ক্যাটাগরি সেট করুন' : 'Set weight, shelf life, and shipping category'}</li>
						<li>{isBn ? 'কাস্টমাররা "গ্লোবাল" ট্যাবে আপনার পণ্য দেখতে পাবে' : 'Customers will see your products in the "Global" tab'}</li>
					</ul>
				</div>
			</div>
		{/if}
	{/if}
</div>
