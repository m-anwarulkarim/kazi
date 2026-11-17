<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { cart, type CartAddon } from '$lib/stores/cart.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Store,
		Star,
		Clock,
		MapPin,
		Plus,
		Minus,
		ShoppingBag,
		CheckCircle2,
		Sparkles,
		Flame,
		ShieldCheck,
		Search,
		UtensilsCrossed,
		SlidersHorizontal
	} from 'lucide-svelte';

	interface AddonOption {
		id: string;
		addon_group_id: string;
		name: string;
		price: number;
		is_available: boolean;
	}

	interface AddonGroup {
		id: string;
		menu_item_id: string;
		name: string;
		min_selection: number;
		max_selection: number;
		is_required: boolean;
		options: AddonOption[];
	}

	interface MenuItem {
		id: string;
		merchant_id: string;
		category_id: string;
		name: string;
		description: string;
		price: number;
		compare_at_price?: number;
		image_urls?: string[];
		is_available: boolean;
		addon_groups?: AddonGroup[];
	}

	interface CategoryWithItems {
		id: string;
		merchant_id: string;
		name: string;
		slug: string;
		products?: MenuItem[];
	}

	interface RestaurantInfo {
		id: string;
		business_name: string;
		business_type: string;
		description: string;
		full_address: string;
		rating_avg: number;
		prep_time_avg: number;
		banner_url?: string;
		logo_url?: string;
	}

	let loading = $state(true);
	let categories = $state<CategoryWithItems[]>([]);
	let restaurant = $state<RestaurantInfo | null>(null);
	let inShopSearch = $state('');
	let activeCategoryTab = $state<string | null>(null);

	// Active selected addon states per item
	let selectedAddons = $state<Record<string, CartAddon[]>>({});
	let itemQuantities = $state<Record<string, number>>({});

	let restId = $derived(page.params.id ?? '');

	function toBengaliNum(num: number): string {
		const bengaliDigits = ['০', '১', '২', '৩', '৪', '৫', '৬', '৭', '৮', '৯'];
		return String(num)
			.split('')
			.map((d) => bengaliDigits[Number(d)] ?? d)
			.join('');
	}

	function getItemImage(item: MenuItem): string {
		if (item.image_urls?.[0]) return item.image_urls[0];
		const name = item.name.toLowerCase();
		if (name.includes('কাচ্চি') || name.includes('বিরিয়ানি') || name.includes('পোলাও')) {
			return 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=600&auto=format&fit=crop&q=80';
		}
		if (name.includes('বার্গার')) {
			return 'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=600&auto=format&fit=crop&q=80';
		}
		if (name.includes('রেজালা') || name.includes('মাংস') || name.includes('কারি')) {
			return 'https://images.unsplash.com/photo-1546833999-b9f581a1996d?w=600&auto=format&fit=crop&q=80';
		}
		if (name.includes('মিষ্টি') || name.includes('ডেজার্ট') || name.includes('কেক')) {
			return 'https://images.unsplash.com/photo-1578985545062-69928b1d9587?w=600&auto=format&fit=crop&q=80';
		}
		return 'https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=600&auto=format&fit=crop&q=80';
	}

	function priceTaka(paisa: number): number { return Math.round(paisa / 100); }

	function getFilteredItems(items?: MenuItem[]): MenuItem[] {
		if (!items) return [];
		if (!inShopSearch.trim()) return items;
		const q = inShopSearch.toLowerCase();
		return items.filter(
			(i) => i.name.toLowerCase().includes(q) || (i.description && i.description.toLowerCase().includes(q))
		);
	}

	function scrollToCategory(catId: string) {
		activeCategoryTab = catId;
		const el = document.getElementById(`category-${catId}`);
		if (el) {
			const yOffset = -80;
			const y = el.getBoundingClientRect().top + window.pageYOffset + yOffset;
			window.scrollTo({ top: y, behavior: 'smooth' });
		}
	}

	async function loadMenu() {
		try {
			loading = true;
			const [menuRes, nearbyRes] = await Promise.all([
				api.get<CategoryWithItems[]>(`/restaurants/${restId}/menu`).catch(() => null),
				api.get<(RestaurantInfo & { id: string; slug?: string })[]>(`/restaurants/nearby?lat=23.7461&lng=90.3742&radius_km=20`).catch(() => null)
			]);

			if (menuRes?.success && menuRes.data) {
				categories = menuRes.data;
				if (categories.length > 0) {
					activeCategoryTab = categories[0].id;
				}
				// Initialize quantities
				categories.forEach((c) => {
					c.products?.forEach((i) => {
						itemQuantities[i.id] = 1;
						selectedAddons[i.id] = [];
					});
				});
			}

			if (nearbyRes?.success && nearbyRes.data) {
				const found = nearbyRes.data.find((r) => r.id === restId || r.slug === restId);
				if (found) restaurant = found;
			}
			// fallback: load restaurant directly if not found in nearby
			if (!restaurant) {
				const restRes = await api.get<RestaurantInfo & { id: string }>(`/restaurants/${restId}`).catch(() => null);
				if (restRes?.success && restRes.data) restaurant = restRes.data;
			}
		} catch (err) {
			console.warn('loadMenu failed:', err);
		} finally {
			loading = false;
		}
	}

	function toggleAddon(itemId: string, opt: AddonOption) {
		const current = selectedAddons[itemId] || [];
		const exists = current.some((a) => a.id === opt.id);
		if (exists) {
			selectedAddons[itemId] = current.filter((a) => a.id !== opt.id);
		} else {
			selectedAddons[itemId] = [
				...current,
				{ id: opt.id, name: opt.name, price: opt.price }
			];
		}
	}

	function changeQty(itemId: string, delta: number) {
		const curr = itemQuantities[itemId] || 1;
		const next = Math.max(1, curr + delta);
		itemQuantities[itemId] = next;
	}

	function handleAddToCart(item: MenuItem) {
		const pricePaisa = item.compare_at_price && item.compare_at_price > 0 ? item.compare_at_price : item.price;
		const price = priceTaka(pricePaisa);
		const qty = itemQuantities[item.id] || 1;
		const addons = selectedAddons[item.id] || [];

		const ok = cart.addItem(
			restId,
			restaurant?.business_name || 'রেস্তোরাঁ',
			{ id: item.id, name: item.name, price },
			qty,
			addons
		);

		if (ok) {
			toast.success(`"${item.name}" কার্টে যুক্ত করা হয়েছে!`);
			itemQuantities[item.id] = 1;
			selectedAddons[item.id] = [];
		}
	}

	onMount(() => {
		loadMenu();
	});
</script>

<svelte:head>
	<title>{restaurant?.business_name || 'রেস্তোরাঁ মেনু'} | KAZI SuperApp</title>
</svelte:head>

<div class="space-y-6 pb-36 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-5">
	<!-- Top Navigation Header -->
	<div class="flex items-center justify-between gap-4">
		<div class="flex items-center gap-3">
			<a href="/">
				<Button
					variant="outline"
					size="icon"
					class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:text-slate-900 dark:text-white h-10 w-10 cursor-pointer shadow-2xs"
				>
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
					<span>{restaurant?.business_name || 'রেস্তোরাঁ মেনু'}</span>
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5 flex items-center gap-1.5">
					<MapPin class="w-3.5 h-3.5 text-rose-500" />
					<span>{restaurant?.full_address || 'ঢাকা, বাংলাদেশ'}</span>
				</p>
			</div>
		</div>

		{#if cart.totalCount > 0}
			<a href="/cart">
				<Button class="bg-[#5B4DFF] hover:bg-indigo-600 text-white rounded-xl text-xs font-bold h-10 px-4 shadow-sm flex items-center gap-2 cursor-pointer">
					<ShoppingBag class="w-4 h-4" />
					<span>কার্ট ({toBengaliNum(cart.totalCount)})</span>
				</Button>
			</a>
		{/if}
	</div>

	<!-- Store Banner Card -->
	<div class="bg-gradient-to-r from-slate-900 via-indigo-950 to-slate-900 text-white rounded-3xl p-6 sm:p-8 shadow-xl border border-slate-800 relative overflow-hidden">
		<!-- Background Glow -->
		<div class="absolute -right-20 -bottom-20 w-80 h-80 rounded-full bg-white dark:bg-slate-900/5 blur-3xl pointer-events-none"></div>

		<div class="relative z-10 flex flex-col md:flex-row md:items-center justify-between gap-6">
			<div class="space-y-3 max-w-2xl">
				<div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-white dark:bg-slate-900/10 backdrop-blur-md text-emerald-400 text-xs font-bold border border-white/10">
					<span class="w-2 h-2 rounded-full bg-emerald-400 animate-pulse"></span>
					<span>লাইভ অর্ডার গ্রহণের জন্য উন্মুক্ত</span>
				</div>

				<h2 class="text-2xl sm:text-3xl font-black text-white">{restaurant?.business_name}</h2>
				<p class="text-xs sm:text-sm text-slate-300 leading-relaxed">{restaurant?.description}</p>

				<div class="flex flex-wrap items-center gap-3 text-xs font-semibold pt-1">
					<div class="flex items-center gap-1.5 text-amber-400 bg-white dark:bg-slate-900/10 px-3 py-1.5 rounded-xl border border-white/10">
						<Star class="w-3.5 h-3.5 fill-amber-400" />
						<span>{toBengaliNum(restaurant?.rating_avg || 4.8)} রেটিং</span>
					</div>
					<div class="flex items-center gap-1.5 text-slate-200 bg-white dark:bg-slate-900/10 px-3 py-1.5 rounded-xl border border-white/10">
						<Clock class="w-3.5 h-3.5 text-emerald-400" />
						<span>{toBengaliNum(restaurant?.prep_time_avg || 25)} মিনিট গড় ডেলিভারি সময়</span>
					</div>
					<div class="flex items-center gap-1.5 text-white bg-[#5B4DFF]/80 px-3 py-1.5 rounded-xl border border-indigo-400/30">
						<ShieldCheck class="w-3.5 h-3.5" />
						<span>১০০% হালাল সার্টিফাইড</span>
					</div>
				</div>
			</div>
		</div>
	</div>

	<!-- Sticky Sub-Categories & In-Shop Search Navigation Bar -->
	{#if categories.length > 0}
		<div class="sticky top-0 z-30 bg-white dark:bg-slate-900/95 backdrop-blur-md border-y border-slate-200/80 -mx-4 sm:-mx-6 lg:-mx-8 px-4 sm:px-6 lg:px-8 py-3 shadow-2xs">
			<div class="max-w-7xl mx-auto flex flex-col sm:flex-row sm:items-center justify-between gap-3">
				<!-- Category Tabs (1-Click Smooth Jump) -->
				<div class="flex items-center gap-2 overflow-x-auto no-scrollbar py-0.5">
					{#each categories as cat}
						{@const itemCount = cat.products?.length || 0}
						{#if itemCount > 0}
							<button
								onclick={() => scrollToCategory(cat.id)}
								class="px-3.5 py-1.5 rounded-xl text-xs font-bold transition-all whitespace-nowrap cursor-pointer border flex items-center gap-1.5 {activeCategoryTab === cat.id
									? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-xs'
									: 'bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-100 dark:bg-slate-800'}"
							>
								<span>{cat.name}</span>
								<span class="text-[10px] px-1.5 py-0.2 rounded-full {activeCategoryTab === cat.id ? 'bg-white dark:bg-slate-900/20 text-white' : 'bg-slate-200 text-slate-600 dark:text-slate-400'}">
									{toBengaliNum(itemCount)}
								</span>
							</button>
						{/if}
					{/each}
				</div>

				<!-- In-Shop Live Search -->
				<div class="relative w-full sm:w-64 shrink-0">
					<Search class="absolute left-3 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400 dark:text-slate-500" />
					<input
						type="text"
						bind:value={inShopSearch}
						placeholder="এই মেনুর খাবার খুঁজুন..."
						class="w-full pl-8 pr-3 py-1.5 text-xs rounded-xl border border-slate-200 dark:border-slate-700 focus:outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20 bg-slate-50/80 text-slate-900 dark:text-white transition-all"
					/>
				</div>
			</div>
		</div>
	{/if}

	<!-- Menu Categories & Food Items Section with Serial Order -->
	{#if loading}
		<div class="py-24 text-center space-y-3">
			<div class="w-8 h-8 border-3 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto"></div>
			<p class="text-xs text-slate-500 dark:text-slate-400 font-medium">মেনু ও খাবার তালিকা লোড হচ্ছে...</p>
		</div>
	{:else if categories.length > 0}
		<div class="space-y-10">
			{#each categories as category}
				{@const filteredItems = getFilteredItems(category.products)}
				{#if filteredItems.length > 0}
					<div id="category-{category.id}" class="space-y-4 scroll-mt-24">
						<!-- Category Title Header with Counter -->
						<div class="flex items-center justify-between border-b border-slate-200/80 pb-3">
							<div class="flex items-center gap-2.5">
								<UtensilsCrossed class="w-4 h-4 text-[#5B4DFF]" />
								<h3 class="text-lg font-black text-slate-900 dark:text-white">
									{category.name}
								</h3>
							</div>
							<Badge variant="outline" class="border-slate-200 dark:border-slate-700 text-slate-500 dark:text-slate-400 text-xs font-bold">
								{toBengaliNum(filteredItems.length)} টি প্রোডাক্ট
							</Badge>
						</div>

						<!-- Grid of Items in Serial Order (#১, #২, #৩...) -->
						<div class="grid grid-cols-1 md:grid-cols-2 gap-5">
							{#each filteredItems as item, idx}
								{@const finalPrice = priceTaka(item.price)}
								{@const qty = itemQuantities[item.id] || 1}
								{@const dishImg = getItemImage(item)}

								<Card class="rounded-2xl border-slate-200/80 shadow-2xs bg-white dark:bg-slate-900 hover:border-[#5B4DFF]/40 hover:shadow-md transition-all overflow-hidden flex flex-col justify-between group">
									<CardContent class="p-4 sm:p-5 space-y-3.5">
										<!-- Top Row: Thumbnail + Serial + Info + Price -->
										<div class="flex items-start gap-3.5">
											<!-- Dish Image with Serial Badge -->
											<div class="relative w-20 h-20 sm:w-24 sm:h-24 rounded-xl overflow-hidden bg-slate-100 dark:bg-slate-800 shrink-0 border border-slate-200/80">
												<img
													src={dishImg}
													alt={item.name}
													class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
												/>
												<!-- Serial Number Badge -->
												<div class="absolute top-1 left-1 z-10">
													<div class="px-1.5 py-0.5 rounded-md bg-slate-950/85 backdrop-blur-md text-amber-400 border border-amber-400/40 text-[10px] font-black tracking-wide shadow-xs">
														#{toBengaliNum(idx + 1)}
													</div>
												</div>
											</div>

											<!-- Dish Info & Pricing -->
											<div class="flex-1 min-w-0">
												<div class="flex items-start justify-between gap-2">
													<div>
														<div class="flex items-center gap-1.5 flex-wrap">
															<h4 class="font-bold text-slate-900 dark:text-white text-sm group-hover:text-[#5B4DFF] transition-colors leading-snug">
																{item.name}
															</h4>
															{#if (item as any).food_type === 'VEG'}
																<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[9px] px-1.5 py-0">VEG</Badge>
															{:else}
																<Badge class="bg-violet-50 text-[#5B4DFF] border-violet-200 text-[9px] px-1.5 py-0">HALAL</Badge>
															{/if}
														</div>
														<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-1 line-clamp-2 leading-relaxed">
															{item.description}
														</p>
													</div>

													<!-- Price Display -->
													<div class="text-right shrink-0">
														<div class="text-base font-black text-slate-900 dark:text-white">৳{toBengaliNum(finalPrice)}</div>
														{#if item.compare_at_price && item.compare_at_price > 0}
															<div class="text-[11px] text-slate-400 dark:text-slate-500 line-through">৳{toBengaliNum(priceTaka(item.price))}</div>
														{/if}
													</div>
												</div>
											</div>
										</div>

										<!-- Addon Groups if available -->
										{#if item.addon_groups && item.addon_groups.length > 0}
											<div class="pt-2.5 border-t border-slate-100 dark:border-slate-800 space-y-2">
												{#each item.addon_groups as group}
													<div>
														<div class="text-[11px] font-bold text-slate-700 dark:text-slate-300 flex items-center justify-between">
															<span>{group.name}:</span>
															<span class="text-slate-400 dark:text-slate-500 font-normal text-[10px]">পছন্দমতো নিন</span>
														</div>
														<div class="grid grid-cols-1 sm:grid-cols-2 gap-1.5 mt-1.5">
															{#each group.options as opt}
																{@const isSelected = (selectedAddons[item.id] || []).some((a) => a.id === opt.id)}
																<button
																	type="button"
																	onclick={() => toggleAddon(item.id, opt)}
																	class="p-1.5 rounded-lg text-[11px] font-semibold transition-all border text-left flex items-center justify-between cursor-pointer {isSelected
																		? 'bg-violet-50 border-[#5B4DFF] text-[#5B4DFF]'
																		: 'bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:bg-slate-800'}"
																>
																	<span class="truncate">{opt.name}</span>
																	<span class="font-bold shrink-0 ml-1 text-[10px]">+৳{toBengaliNum(opt.price)}</span>
																</button>
															{/each}
														</div>
													</div>
												{/each}
											</div>
										{/if}

										<!-- Quantity Stepper & Add to Cart Controls -->
										<div class="pt-2.5 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between gap-3">
											<!-- Quantity Stepper -->
											<div class="flex items-center gap-1.5 bg-slate-100 dark:bg-slate-800 p-1 rounded-xl">
												<button
													type="button"
													onclick={() => changeQty(item.id, -1)}
													class="w-6 h-6 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-300 hover:bg-slate-200 transition-colors shadow-2xs font-bold cursor-pointer"
												>
													<Minus class="w-3 h-3" />
												</button>
												<span class="w-5 text-center text-xs font-bold text-slate-900 dark:text-white">{toBengaliNum(qty)}</span>
												<button
													type="button"
													onclick={() => changeQty(item.id, 1)}
													class="w-6 h-6 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-300 hover:bg-slate-200 transition-colors shadow-2xs font-bold cursor-pointer"
												>
													<Plus class="w-3 h-3" />
												</button>
											</div>

											<!-- Add to Cart Button -->
											<Button
												class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold h-9 px-4 shadow-sm flex items-center gap-1.5 cursor-pointer active:scale-95 transition-all"
												onclick={() => handleAddToCart(item)}
											>
												<Plus class="w-3.5 h-3.5" />
												<span>কার্টে যোগ করুন</span>
											</Button>
										</div>
									</CardContent>
								</Card>
							{/each}
						</div>
					</div>
				{/if}
			{/each}
		</div>
	{:else}
		<div class="py-20 text-center bg-white dark:bg-slate-900 rounded-3xl border border-slate-200/80 text-slate-500 dark:text-slate-400">
			এই রেস্তোরাঁর মেনু আইটেম প্রস্তুত করা হচ্ছে
		</div>
	{/if}

	<!-- Floating Bottom Bar When Cart Has Items -->
	{#if cart.totalCount > 0}
		<div class="fixed bottom-20 lg:bottom-6 inset-x-4 max-w-2xl mx-auto z-40">
			<div class="bg-[#0F172A] text-white p-4 rounded-2xl shadow-2xl flex items-center justify-between border border-slate-700 gap-4">
				<div class="flex items-center gap-3">
					<div class="w-10 h-10 rounded-xl bg-[#5B4DFF] flex items-center justify-center text-white font-bold shrink-0">
						<ShoppingBag class="w-5 h-5" />
					</div>
					<div>
						<div class="text-xs text-slate-400 dark:text-slate-500">
							{toBengaliNum(cart.totalCount)} টি আইটেম ({cart.restaurantName})
						</div>
						<div class="text-base font-black text-white">
							৳{toBengaliNum(cart.itemsTotal)}
						</div>
					</div>
				</div>

				<a href="/cart">
					<Button class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold h-10 px-5 shadow-lg shadow-[#5B4DFF]/30 cursor-pointer">
						<span>কার্ট দেখুন ও অর্ডার করুন →</span>
					</Button>
				</a>
			</div>
		</div>
	{/if}
</div>
