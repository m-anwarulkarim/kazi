<script lang="ts">
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { searchModal } from '$lib/stores/search-modal.svelte';
	import { getDeliveryEstimate } from '$lib/utils/delivery-eta';
	import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { countryFlag, countryName } from '$lib/data/countries';
	import ProductImage from '$lib/components/food/product-image.svelte';
	import SearchField from '$lib/components/shared/search-field.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		ChevronLeft,
		ChevronRight,
		Clock,
		MapPin,
		Minus,
		Plus,
		ShoppingBag,
		Sparkles,
		Star,
		Store,
		UtensilsCrossed
	} from 'lucide-svelte';

	interface CuisineBreadcrumb {
		id: string;
		name: string;
		name_bn?: string;
		slug: string;
	}

	interface ChildCuisine {
		id: string;
		parent_id?: string | null;
		name: string;
		name_bn?: string;
		slug: string;
		icon_url?: string;
		cover_url?: string;
		merchant_count?: number;
		children_count?: number;
	}

	interface CuisineDetailPayload {
		cuisine: ChildCuisine;
		ancestors: CuisineBreadcrumb[];
		children: ChildCuisine[];
		restaurants: any[];
		dishes: CategoryDish[];
	}

	interface CategoryDish {
		id: string;
		merchant_id: string;
		merchant_name: string;
		merchant_slug: string;
		name: string;
		name_bn?: string;
		description?: string;
		price: number; // minor units (paisa/cents)
		compare_at_price?: number | null;
		currency: string;
		country_of_origin?: string | null;
		image_url: string;
		rating_avg: number;
		rating_count: number;
		prep_time_avg: number;
		distance_km?: number | null;
	}

	let slug = $derived(page.params.slug || 'chinese');
	let isBn = $derived(i18n.isBangla);

	let loading = $state(true);
	let cuisine = $state<ChildCuisine | null>(null);
	let ancestors = $state<CuisineBreadcrumb[]>([]);
	let children = $state<ChildCuisine[]>([]);
	let dishes = $state<CategoryDish[]>([]);
	let searchQuery = $state('');
	let sortBy = $state<'recommended' | 'price_asc' | 'price_desc' | 'rating'>('recommended');
	let subStripEl = $state<HTMLDivElement | null>(null);

	function labelOf(item?: { name?: string; name_bn?: string } | null, fallback = ''): string {
		if (!item) return fallback;
		if (isBn && item.name_bn && item.name_bn.trim()) return item.name_bn.trim();
		return item.name?.trim() || fallback;
	}

	let fallbackTitle = $derived(
		slug
			.split('-')
			.map((w) => w.charAt(0).toUpperCase() + w.slice(1))
			.join(' ')
	);

	let currentTitle = $derived(labelOf(cuisine, fallbackTitle));

	let parentHref = $derived.by(() => {
		if (ancestors.length >= 2) {
			return `/category/${ancestors[ancestors.length - 2].slug}`;
		}
		return '/food';
	});

	let filteredDishes = $derived.by(() => {
		let list = [...dishes];
		const q = searchQuery.trim().toLowerCase();
		if (q) {
			list = list.filter(
				(d) =>
					d.name.toLowerCase().includes(q) ||
					(d.name_bn || '').toLowerCase().includes(q) ||
					(d.description || '').toLowerCase().includes(q) ||
					d.merchant_name.toLowerCase().includes(q)
			);
		}
		if (sortBy === 'price_asc') {
			list.sort((a, b) => a.price - b.price);
		} else if (sortBy === 'price_desc') {
			list.sort((a, b) => b.price - a.price);
		} else if (sortBy === 'rating') {
			list.sort((a, b) => (b.rating_avg || 0) - (a.rating_avg || 0));
		}
		return list;
	});

	let activeLocationLabel = $derived.by(() => {
		const addr = userLocation.address?.trim();
		if (!addr) return isBn ? 'আপনার এলাকা' : 'Your area';
		return addr.split(',')[0].trim() || addr;
	});

	async function loadCuisine(targetSlug: string, lat: number, lng: number) {
		loading = true;
		searchQuery = '';
		try {
			const qs = lat && lng ? `?lat=${encodeURIComponent(lat)}&lng=${encodeURIComponent(lng)}` : '';
			const res = await api.get<CuisineDetailPayload>(
				`/restaurants/cuisines/${encodeURIComponent(targetSlug)}${qs}`
			);

			if (res.success && res.data && res.data.cuisine) {
				cuisine = res.data.cuisine;
				ancestors =
					res.data.ancestors && res.data.ancestors.length > 0
						? res.data.ancestors
						: [
								{
									id: res.data.cuisine.id,
									name: res.data.cuisine.name,
									name_bn: res.data.cuisine.name_bn,
									slug: res.data.cuisine.slug
								}
							];
				children = res.data.children || [];
				dishes = (res.data.dishes || []).map((d) => ({
					...d,
					currency: d.currency || 'BDT',
					image_url: d.image_url || PLACEHOLDER_IMG,
					prep_time_avg: d.prep_time_avg || 25
				}));
				return;
			}

			// Graceful fallback for legacy non-cuisine category slugs
			cuisine = {
				id: targetSlug,
				name: fallbackTitle,
				slug: targetSlug
			};
			ancestors = [{ id: targetSlug, name: fallbackTitle, slug: targetSlug }];
			children = [];
			dishes = [];
		} catch {
			cuisine = {
				id: targetSlug,
				name: fallbackTitle,
				slug: targetSlug
			};
			ancestors = [{ id: targetSlug, name: fallbackTitle, slug: targetSlug }];
			children = [];
			dishes = [];
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		const targetSlug = slug;
		const lat = userLocation.lat;
		const lng = userLocation.lng;
		loadCuisine(targetSlug, lat, lng);
	});

	function scrollSubStrip(dir: -1 | 1) {
		if (!subStripEl) return;
		subStripEl.scrollBy({ left: dir * 280, behavior: 'smooth' });
	}

	function handleSearchSubmit(q: string) {
		if (!q) return;
		// If user presses Enter and wants full AI search across the platform (or 0 local hits), open AI search modal
		if (filteredDishes.length === 0) {
			searchModal.open(q);
		}
	}

	function openAiSearch() {
		searchModal.open(searchQuery.trim() || currentTitle);
	}

	function getCartQty(dishId: string): number {
		const item = cart.items.find((i) => i.menuItemId === dishId);
		return item ? item.quantity : 0;
	}

	function handleAddToCart(e: MouseEvent, dish: CategoryDish) {
		e.preventDefault();
		e.stopPropagation();
		const displayName = labelOf(dish, dish.name);
		const majorPrice = (dish.price || 0) / 100;
		const added = cart.addItem(
			dish.merchant_id,
			dish.merchant_name,
			{
				id: dish.id,
				name: displayName,
				price: majorPrice,
				image: dish.image_url,
				currency: dish.currency
			},
			1,
			[]
		);
		if (added) {
			toast.success(
				isBn ? `"${displayName}" কার্টে যোগ করা হয়েছে` : `Added "${displayName}" to cart`
			);
		}
	}

	function handleUpdateQty(e: MouseEvent, dishId: string, delta: number) {
		e.preventDefault();
		e.stopPropagation();
		const item = cart.items.find((i) => i.menuItemId === dishId);
		if (item) {
			cart.updateQuantity(item.id, delta);
		}
	}

	function formatDistance(km?: number | null): string {
		if (km == null || !Number.isFinite(km)) return '';
		return km < 1 ? `${Math.round(km * 1000)} m` : `${km.toFixed(1)} km`;
	}
</script>

<svelte:head>
	<title>{currentTitle} | KAZI Food</title>
</svelte:head>

<div class="min-h-screen bg-background pb-24">
	<!-- 1. Compact Nested Breadcrumb Bar directly below Navbar -->
	<div class="border-b border-border/60 bg-background/95 backdrop-blur-md">
		<div class="mx-auto flex max-w-7xl items-center justify-between gap-3 px-4 py-3 sm:px-6">
			<div class="flex min-w-0 items-center gap-2.5">
				<button
					type="button"
					onclick={() => goto(parentHref)}
					class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full border border-border bg-card text-foreground transition-colors hover:border-primary/50 hover:bg-primary/10 hover:text-primary"
					aria-label={isBn ? 'পেছনে যান' : 'Go back'}
				>
					<ArrowLeft class="h-4 w-4" />
				</button>

				<nav aria-label="Breadcrumb" class="flex min-w-0 items-center overflow-x-auto scrollbar-none">
					<ol class="flex items-center gap-1 text-sm sm:text-[15px] whitespace-nowrap">
						<li>
							<a
								href="/food"
								class="font-medium text-muted-foreground transition-colors hover:text-primary"
							>
								{isBn ? 'ফুড' : 'Food'}
							</a>
						</li>
						{#each ancestors as anc, idx (anc.id || anc.slug)}
							{@const isLast = idx === ancestors.length - 1}
							<li class="flex items-center gap-1">
								<ChevronRight class="h-4 w-4 shrink-0 text-muted-foreground/60" aria-hidden="true" />
								{#if isLast}
									<span class="font-bold text-primary" aria-current="page">
										{labelOf(anc, anc.name)}
									</span>
								{:else}
									<a
										href={`/category/${anc.slug}`}
										class="font-medium text-muted-foreground transition-colors hover:text-primary"
									>
										{labelOf(anc, anc.name)}
									</a>
								{/if}
							</li>
						{/each}
					</ol>
				</nav>
			</div>

			<div class="hidden shrink-0 items-center gap-3 text-xs text-muted-foreground sm:flex">
				<span class="inline-flex items-center gap-1 rounded-full border border-border/70 bg-card/60 px-2.5 py-1">
					<MapPin class="h-3.5 w-3.5 text-primary" />
					<span class="max-w-[140px] truncate font-medium text-foreground/80">{activeLocationLabel}</span>
				</span>
				{#if !loading}
					<span class="rounded-full bg-primary/10 px-2.5 py-1 font-semibold text-primary">
						{filteredDishes.length} {isBn ? 'টি আইটেম' : filteredDishes.length === 1 ? 'item' : 'items'}
					</span>
				{/if}
			</div>
		</div>
	</div>

	<div class="mx-auto max-w-7xl space-y-6 px-4 pt-5 sm:px-6">
		<!-- 2. Circular Sub-Cuisine / Sub-Category Row (auto-hides on leaf nodes) -->
		{#if !loading && children.length > 0}
			<section aria-label={isBn ? 'সাব-ক্যাটাগরি' : 'Sub-categories'} class="relative">
				<div class="relative flex items-center">
					<button
						type="button"
						onclick={() => scrollSubStrip(-1)}
						class="hidden md:flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-border bg-card/90 text-muted-foreground shadow-sm transition-colors hover:border-primary/50 hover:text-primary mr-2"
						aria-label={isBn ? 'বামে স্ক্রল করুন' : 'Scroll left'}
					>
						<ChevronLeft class="h-4 w-4" />
					</button>

					<div
						bind:this={subStripEl}
						class="flex flex-1 items-start gap-4 overflow-x-auto py-1.5 scrollbar-none sm:gap-6"
					>
						{#each children as child (child.id)}
							<a
								href={`/category/${child.slug}`}
								data-sveltekit-preload-data="hover"
								class="group flex w-[76px] shrink-0 flex-col items-center gap-2 text-center sm:w-[86px]"
							>
								<div
									class="relative h-[66px] w-[66px] overflow-hidden rounded-full border-2 border-border/80 bg-card shadow-sm transition-all duration-200 group-hover:scale-105 group-hover:border-primary group-hover:shadow-md group-hover:shadow-primary/20 sm:h-[74px] sm:w-[74px]"
								>
									<img
										src={child.icon_url || child.cover_url || PLACEHOLDER_IMG}
										alt={labelOf(child, child.name)}
										loading="lazy"
										class="h-full w-full object-cover transition-transform duration-300 group-hover:scale-110"
									/>
									{#if (child.children_count || 0) > 0}
										<span
											class="absolute bottom-0.5 right-0.5 flex h-4 min-w-[16px] items-center justify-center rounded-full bg-primary px-1 text-[9px] font-black text-primary-foreground shadow"
											title={isBn ? 'আরও সাব-ক্যাটাগরি আছে' : 'Has sub-categories'}
										>
											+{child.children_count}
										</span>
									{/if}
								</div>
								<span
									class="line-clamp-2 text-xs font-semibold leading-tight text-foreground/90 transition-colors group-hover:text-primary"
								>
									{labelOf(child, child.name)}
								</span>
							</a>
						{/each}
					</div>

					<button
						type="button"
						onclick={() => scrollSubStrip(1)}
						class="hidden md:flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-border bg-card/90 text-muted-foreground shadow-sm transition-colors hover:border-primary/50 hover:text-primary ml-2"
						aria-label={isBn ? 'ডানে স্ক্রল করুন' : 'Scroll right'}
					>
						<ChevronRight class="h-4 w-4" />
					</button>
				</div>
			</section>
		{/if}

		<!-- 3. Full AI Search Bar (Text + Voice + Camera + Paste + Drag & Drop) + Sort Pills -->
		<section class="flex flex-col gap-3 rounded-2xl border border-border/70 bg-card/60 p-3 backdrop-blur-md lg:flex-row lg:items-center lg:justify-between">
			<div class="flex flex-1 items-center gap-2">
				<SearchField
					bind:value={searchQuery}
					placeholder={isBn
						? `${currentTitle}-এ খুঁজুন, ছবি দিন বা ভয়েসে বলুন...`
						: `Search in ${currentTitle}, drop an image, or use voice...`}
					onsubmit={handleSearchSubmit}
					class="flex-1"
					inputClass="bg-background/80 border-border/80 focus-visible:ring-primary/40"
				/>
				<Button
					type="button"
					variant="outline"
					size="sm"
					onclick={openAiSearch}
					class="hidden shrink-0 gap-1.5 rounded-xl border-primary/40 bg-primary/10 px-3 text-xs font-bold text-primary hover:bg-primary/20 sm:inline-flex"
				>
					<Sparkles class="h-3.5 w-3.5" />
					{isBn ? 'AI সার্চ' : 'AI Search'}
				</Button>
			</div>

			<div class="flex items-center gap-1.5 overflow-x-auto scrollbar-none pb-0.5 lg:pb-0">
				{#each [
					{ id: 'recommended', en: 'Recommended', bn: 'জনপ্রিয়' },
					{ id: 'price_asc', en: 'Price: Low–High', bn: 'দাম: কম → বেশি' },
					{ id: 'price_desc', en: 'Price: High–Low', bn: 'দাম: বেশি → কম' },
					{ id: 'rating', en: 'Top Rated', bn: 'সেরা রেটিং' }
				] as opt (opt.id)}
					<button
						type="button"
						onclick={() => (sortBy = opt.id as typeof sortBy)}
						class="shrink-0 rounded-full px-3.5 py-1.5 text-xs font-semibold transition-all {sortBy === opt.id
							? 'bg-primary text-primary-foreground shadow-sm'
							: 'border border-border/70 bg-background/70 text-muted-foreground hover:border-primary/40 hover:text-foreground'}"
					>
						{isBn ? opt.bn : opt.en}
					</button>
				{/each}
			</div>
		</section>

		<!-- 4. Homepage-Style Responsive Product Grid -->
		{#if loading}
			<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
				{#each Array(8) as _}
					<div class="overflow-hidden rounded-[1.25rem] border border-border/60 bg-card/60 animate-pulse">
						<div class="aspect-[4/3] w-full bg-muted/60"></div>
						<div class="space-y-2.5 p-3.5">
							<div class="h-4 w-3/4 rounded bg-muted/60"></div>
							<div class="h-3 w-1/2 rounded bg-muted/50"></div>
							<div class="flex items-center justify-between pt-2">
								<div class="h-5 w-16 rounded bg-muted/60"></div>
								<div class="h-8 w-20 rounded-full bg-muted/60"></div>
							</div>
						</div>
					</div>
				{/each}
			</div>
		{:else if filteredDishes.length === 0}
			<div class="flex flex-col items-center justify-center rounded-3xl border border-dashed border-border bg-card/40 px-6 py-16 text-center">
				<div class="mb-4 flex h-14 w-14 items-center justify-center rounded-2xl bg-primary/10 text-primary">
					<UtensilsCrossed class="h-7 w-7" />
				</div>
				<h2 class="text-lg font-bold text-foreground">
					{isBn ? 'এই ক্যাটাগরিতে কোনো খাবার পাওয়া যায়নি' : `No dishes found in ${currentTitle}`}
				</h2>
				<p class="mt-1 max-w-md text-sm text-muted-foreground">
					{isBn
						? 'অন্য সাব-ক্যাটাগরি বেছে নিন অথবা KAZI AI সার্চ দিয়ে পুরো প্ল্যাটফর্মে খুঁজুন।'
						: 'Try another sub-category above or let KAZI AI search across all nearby and global kitchens.'}
				</p>
				<div class="mt-5 flex flex-wrap items-center justify-center gap-2.5">
					{#if searchQuery.trim()}
						<Button variant="outline" size="sm" class="rounded-full" onclick={() => (searchQuery = '')}>
							{isBn ? 'ফিল্টার মুছুন' : 'Clear filter'}
						</Button>
					{/if}
					<Button size="sm" class="rounded-full gap-1.5" onclick={openAiSearch}>
						<Sparkles class="h-4 w-4" />
						{isBn ? 'KAZI AI দিয়ে খুঁজুন' : 'Search with KAZI AI'}
					</Button>
				</div>
			</div>
		{:else}
			<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
				{#each filteredDishes as dish (dish.id)}
					{@const displayName = labelOf(dish, dish.name)}
					{@const qty = getCartQty(dish.id)}
					{@const hasDiscount = dish.compare_at_price != null && dish.compare_at_price > dish.price}
					{@const discountPct = hasDiscount
						? Math.round(((dish.compare_at_price! - dish.price) / dish.compare_at_price!) * 100)
						: 0}
					{@const eta = getDeliveryEstimate({ distanceKm: dish.distance_km, prepTimeMin: dish.prep_time_avg })}
					{@const kmText = formatDistance(dish.distance_km)}

					<a
						href={`/restaurants/${dish.merchant_slug || dish.merchant_id}?product=${dish.id}`}
						data-sveltekit-preload-data="hover"
						class="category-product-card group flex flex-col overflow-hidden rounded-[1.25rem]"
					>
						<!-- Product Image -->
						<div class="relative overflow-hidden">
							<ProductImage src={dish.image_url} alt={displayName} ratio="4 / 3" />

							<!-- Top-left ETA / Distance badges -->
							<div class="absolute left-2.5 top-2.5 flex flex-wrap items-center gap-1.5">
								{#if kmText}
									<span class="inline-flex items-center gap-1 rounded-full bg-black/65 px-2 py-0.5 text-[10px] font-bold text-white backdrop-blur-sm">
										<MapPin class="h-3 w-3 text-primary" />
										{kmText}
									</span>
								{/if}
								{#if eta?.etaShortText}
									<span class="inline-flex items-center gap-1 rounded-full bg-black/65 px-2 py-0.5 text-[10px] font-bold text-white backdrop-blur-sm">
										<Clock class="h-3 w-3 text-primary" />
										{eta.etaShortText}
									</span>
								{/if}
							</div>

							<!-- Top-right Discount badge -->
							{#if hasDiscount && discountPct > 0}
								<span class="absolute right-2.5 top-2.5 rounded-full bg-primary px-2 py-0.5 text-[10px] font-extrabold text-primary-foreground shadow">
									-{discountPct}%
								</span>
							{/if}
						</div>

						<!-- Card Body -->
						<div class="flex flex-1 flex-col justify-between gap-2.5 p-3.5">
							<div class="space-y-1">
								<div class="flex items-start justify-between gap-2">
									<h3 class="line-clamp-1 text-sm font-extrabold text-foreground transition-colors group-hover:text-primary">
										{displayName}
									</h3>
									{#if dish.rating_avg > 0}
										<span class="inline-flex shrink-0 items-center gap-0.5 text-xs font-bold text-foreground">
											<Star class="h-3 w-3 fill-amber-400 text-amber-400" />
											{dish.rating_avg.toFixed(1)}
										</span>
									{/if}
								</div>

								<p class="flex items-center gap-1.5 text-xs text-muted-foreground">
									<Store class="h-3 w-3 shrink-0" />
									<span class="line-clamp-1">{dish.merchant_name}</span>
								</p>

								{#if dish.country_of_origin}
									<p class="text-[11px] text-muted-foreground">
										{countryFlag(dish.country_of_origin)} {isBn ? 'তৈরি:' : 'Made in'} {countryName(dish.country_of_origin, isBn ? 'bn' : 'en')}
									</p>
								{/if}
							</div>

							<!-- Price + Add to Cart -->
							<div class="flex items-center justify-between gap-2 pt-1">
								<div class="flex items-baseline gap-1.5">
									<span class="text-base font-black text-foreground">
										{i18n.formatMinorPrice(dish.price, dish.currency)}
									</span>
									{#if hasDiscount}
										<span class="text-xs text-muted-foreground line-through">
											{i18n.formatMinorPrice(dish.compare_at_price!, dish.currency)}
										</span>
									{/if}
								</div>

								{#if qty > 0}
									<div
										class="inline-flex items-center gap-1.5 rounded-full border border-primary/40 bg-primary/15 px-1.5 py-1"
										role="group"
										aria-label={isBn ? 'পরিমাণ পরিবর্তন করুন' : 'Change quantity'}
									>
										<button
											type="button"
											onclick={(e) => handleUpdateQty(e, dish.id, -1)}
											class="flex h-6 w-6 items-center justify-center rounded-full bg-background/80 text-foreground transition-colors hover:bg-primary hover:text-primary-foreground"
											aria-label={isBn ? 'কমান' : 'Decrease'}
										>
											<Minus class="h-3.5 w-3.5" />
										</button>
										<span class="min-w-[18px] text-center text-xs font-extrabold text-foreground">
											{qty}
										</span>
										<button
											type="button"
											onclick={(e) => handleUpdateQty(e, dish.id, 1)}
											class="flex h-6 w-6 items-center justify-center rounded-full bg-primary text-primary-foreground transition-transform hover:scale-105"
											aria-label={isBn ? 'বাড়ান' : 'Increase'}
										>
											<Plus class="h-3.5 w-3.5" />
										</button>
									</div>
								{:else}
									<button
										type="button"
										onclick={(e) => handleAddToCart(e, dish)}
										class="inline-flex items-center gap-1 rounded-full bg-primary px-3 py-1.5 text-xs font-extrabold text-primary-foreground shadow-sm transition-all hover:brightness-110 active:scale-95"
									>
										<Plus class="h-3.5 w-3.5" />
										{isBn ? 'যোগ' : 'Add'}
									</button>
								{/if}
							</div>
						</div>
					</a>
				{/each}
			</div>
		{/if}
	</div>

	<!-- Floating Cart Shortcut -->
	{#if cart.totalCount > 0}
		<div class="fixed bottom-5 left-1/2 z-40 -translate-x-1/2">
			<a
				href="/cart"
				class="inline-flex items-center gap-3 rounded-full bg-primary px-5 py-3 text-sm font-extrabold text-primary-foreground shadow-xl shadow-primary/30 transition-transform hover:scale-[1.02]"
			>
				<ShoppingBag class="h-4 w-4" />
				<span>{cart.totalCount} {isBn ? 'টি আইটেম' : 'items'}</span>
				<span class="opacity-70">•</span>
				<span>{isBn ? 'কার্ট দেখুন' : 'View Cart'}</span>
			</a>
		</div>
	{/if}
</div>

<style>
	.category-product-card {
		color: var(--color-card-foreground);
		background: var(--glass-fill, var(--color-card));
		border: 1px solid var(--glass-line, var(--color-border));
		box-shadow: var(--glass-sheen, 0 1px 2px rgb(0 0 0 / 0.04));
		transition: transform 0.25s ease, border-color 0.25s ease, box-shadow 0.25s ease;
	}
	.category-product-card:hover {
		transform: translate3d(0, -3px, 0);
		border-color: color-mix(in oklab, var(--color-primary) 50%, transparent);
		box-shadow: 0 12px 28px color-mix(in oklab, var(--color-primary) 18%, transparent);
	}
	.scrollbar-none {
		-ms-overflow-style: none;
		scrollbar-width: none;
	}
	.scrollbar-none::-webkit-scrollbar {
		display: none;
	}
</style>
