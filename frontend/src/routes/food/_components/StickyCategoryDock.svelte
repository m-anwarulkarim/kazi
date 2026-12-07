<script lang="ts">
	import { t, formatNumber } from '$lib/i18n/index.svelte.js';
	import {
		ArrowLeft,
		ChevronDown,
		ChevronLeft,
		ChevronRight,
		ExternalLink,
		Layers,
		MapPin,
		X
	} from 'lucide-svelte';
	import SearchField from '$lib/components/shared/search-field.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import type { ApiCuisineTag, RestaurantNearby } from '../_lib/types';

	export interface SliderCategoryItem {
		id: string;
		title: string;
		subtitle: string;
		imageUrl: string;
		colorHex?: string;
		childCount: number;
		node: ApiCuisineTag;
	}

	interface Props {
		activeSliderItems: SliderCategoryItem[];
		categoryPath: ApiCuisineTag[];
		activeLeafCategory: ApiCuisineTag | null;
		canScrollLeft: boolean;
		canScrollRight: boolean;
		checkScrollPosition: (...args: any[]) => any;
		cuisineSliderRef: HTMLDivElement | null;
		currentLocationName: any;
		handleCategoryNodeClick: (node: ApiCuisineTag) => void;
		onCategoryBack: () => void;
		onCategoryBreadcrumbClick: (index: number) => void;
		onCategoryReset: () => void;
		onOpenCategoryPage: (slug: string) => void;
		handleFoodSearchSubmit: (...args: any[]) => any;
		handleSliderMouseDown: (...args: any[]) => any;
		handleSliderMouseLeave: (...args: any[]) => any;
		handleSliderMouseMove: (...args: any[]) => any;
		handleSliderMouseUp: (...args: any[]) => any;
		isBn: any;
		isDragging: boolean;
		isSliderHovered: boolean;
		loading: boolean;
		restaurants: RestaurantNearby[];
		scrollToFoodDiscovery: (...args: any[]) => any;
		searchQuery: string;
		clearSearch: () => void;
		selectedCuisine: string;
		showLocationModal: boolean;
		slideCuisines: (...args: any[]) => any;
	}

	let {
		activeSliderItems,
		categoryPath,
		activeLeafCategory,
		canScrollLeft,
		canScrollRight,
		checkScrollPosition,
		cuisineSliderRef = $bindable(),
		currentLocationName,
		handleCategoryNodeClick,
		onCategoryBack,
		onCategoryBreadcrumbClick,
		onCategoryReset,
		onOpenCategoryPage,
		handleFoodSearchSubmit,
		handleSliderMouseDown,
		handleSliderMouseLeave,
		handleSliderMouseMove,
		handleSliderMouseUp,
		isBn,
		isDragging,
		isSliderHovered = $bindable(),
		loading,
		restaurants,
		scrollToFoodDiscovery,
		searchQuery = $bindable(),
		clearSearch,
		selectedCuisine = $bindable(),
		showLocationModal = $bindable(),
		slideCuisines
	}: Props = $props();

	let currentActiveNode = $derived(
		activeLeafCategory ?? (categoryPath.length > 0 ? categoryPath[categoryPath.length - 1] : null)
	);

	function nodeTitle(n: ApiCuisineTag): string {
		return isBn ? n.name_bn || n.name : n.name || n.name_bn;
	}
</script>

<!-- ========================================================= -->
<!-- 2. MULTI-LEVEL CATEGORY & MINI-SEARCH DOCK                -->
<!-- ========================================================= -->
<section
	id="food-sticky-categories"
	class="relative w-full bg-white/95 dark:bg-[#071913]/95 backdrop-blur-xl border-b border-slate-200/85 dark:border-white/10 shadow-[0_4px_20px_rgba(0,0,0,0.04)] dark:shadow-[0_6px_24px_rgba(0,0,0,0.35)] transition-colors"
>
	<div class="max-w-7xl mx-auto px-3 sm:px-6 lg:px-8 py-3 space-y-2.5">
		<!-- Multi-Level Breadcrumb Bar (visible when drilled into Level 2+ or a leaf is selected) -->
		{#if categoryPath.length > 0 || activeLeafCategory}
			<div
				class="flex items-center justify-between gap-2 flex-wrap px-2.5 py-1.5 rounded-xl bg-emerald-50/80 dark:bg-emerald-950/40 border border-emerald-200/70 dark:border-[#00EB79]/20 text-xs"
			>
				<div class="flex items-center gap-1.5 flex-wrap min-w-0">
					{#if categoryPath.length > 0}
						<button
							type="button"
							onclick={onCategoryBack}
							class="inline-flex items-center gap-1 px-2 py-1 rounded-lg bg-white dark:bg-[#0d281f] border border-emerald-200/80 dark:border-white/10 text-emerald-700 dark:text-[#00EB79] font-bold hover:brightness-95 cursor-pointer transition-all shrink-0"
						>
							<ArrowLeft class="w-3.5 h-3.5" />
							<span>{isBn ? 'পেছনে' : 'Back'}</span>
						</button>
					{/if}

					<nav aria-label="Category breadcrumb" class="flex items-center gap-1 flex-wrap text-[11px] font-bold">
						<button
							type="button"
							onclick={() => onCategoryBreadcrumbClick(-1)}
							class="px-1.5 py-0.5 rounded-md text-slate-600 dark:text-slate-300 hover:text-emerald-700 dark:hover:text-[#00EB79] cursor-pointer transition-colors"
						>
							{isBn ? 'সব ক্যাটাগরি' : 'All Categories'}
						</button>

						{#each categoryPath as crumb, idx (crumb.id)}
							<ChevronRight class="w-3 h-3 text-slate-400 shrink-0" />
							<button
								type="button"
								onclick={() => onCategoryBreadcrumbClick(idx)}
								class="px-1.5 py-0.5 rounded-md cursor-pointer transition-colors {idx ===
									categoryPath.length - 1 && !activeLeafCategory
									? 'bg-emerald-600 dark:bg-[#00EB79] text-white dark:text-[#04110D]'
									: 'text-slate-700 dark:text-slate-200 hover:text-emerald-700 dark:hover:text-[#00EB79]'}"
							>
								{nodeTitle(crumb)}
							</button>
						{/each}

						{#if activeLeafCategory}
							<ChevronRight class="w-3 h-3 text-slate-400 shrink-0" />
							<span class="px-1.5 py-0.5 rounded-md bg-emerald-600 dark:bg-[#00EB79] text-white dark:text-[#04110D]">
								{nodeTitle(activeLeafCategory)}
							</span>
						{/if}
					</nav>
				</div>

				<div class="flex items-center gap-1.5 shrink-0">
					{#if currentActiveNode}
						<button
							type="button"
							onclick={() => onOpenCategoryPage(currentActiveNode!.slug)}
							class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-white/90 dark:bg-white/10 border border-slate-200/80 dark:border-white/10 text-[11px] font-bold text-slate-700 dark:text-slate-200 hover:border-[#00EB79] hover:text-emerald-700 dark:hover:text-[#00EB79] cursor-pointer transition-colors"
						>
							<span>{isBn ? 'পৃষ্ঠা দেখুন' : 'View Page'}</span>
							<ExternalLink class="w-3 h-3" />
						</button>
					{/if}
					<button
						type="button"
						onclick={onCategoryReset}
						aria-label={isBn ? 'রিসেট করুন' : 'Reset'}
						class="inline-flex items-center gap-1 px-2 py-1 rounded-lg text-[11px] font-bold text-rose-600 dark:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-950/40 cursor-pointer transition-colors"
					>
						<X class="w-3.5 h-3.5" />
						<span class="hidden sm:inline">{isBn ? 'রিসেট' : 'Reset'}</span>
					</button>
				</div>
			</div>
		{/if}

		<div class="flex flex-col md:flex-row md:items-center gap-3 md:gap-6">
			<!-- Left Compact Location + Restaurant Search Column -->
			<div class="w-full md:w-64 lg:w-72 shrink-0 flex flex-col gap-1.5">
				<div class="flex items-center justify-between gap-2">
					<button
						type="button"
						onclick={() => (showLocationModal = true)}
						class="inline-flex items-center gap-1.5 text-xs font-extrabold text-slate-800 dark:text-white hover:text-[#00EB79] transition-colors cursor-pointer"
					>
						<MapPin class="w-3.5 h-3.5 text-[#00B860] dark:text-[#00EB79] shrink-0" />
						<span class="truncate max-w-[180px]">{userLocation.areaName || currentLocationName}</span>
						<ChevronDown class="w-3.5 h-3.5 text-slate-400 shrink-0" />
					</button>
				</div>

				<SearchField
					bind:value={searchQuery}
					placeholder={t('search_for_restaurants')}
					onsubmit={() => handleFoodSearchSubmit()}
					onclear={clearSearch}
				/>
			</div>

			<!-- Right Horizontal Scrollable Multi-Level Circular Categories Strip -->
			<div class="flex-1 min-w-0 relative group/slider">
				{#if canScrollLeft}
					<button
						type="button"
						onclick={() => slideCuisines('left')}
						aria-label="Previous categories"
						class="cuisine-nav-btn hidden sm:flex absolute -left-2 top-8 -translate-y-1/2 z-20 w-8 h-8 rounded-full bg-white dark:bg-[#0f2a21] border border-slate-200 dark:border-white/15 items-center justify-center text-slate-700 dark:text-white hover:border-[#00EB79] hover:text-[#00EB79] shadow-md cursor-pointer transition-all"
					>
						<ChevronLeft class="w-4 h-4" />
					</button>
				{/if}

				{#if canScrollRight}
					<button
						type="button"
						onclick={() => slideCuisines('right')}
						aria-label="Next categories"
						class="cuisine-nav-btn hidden sm:flex absolute -right-2 top-8 -translate-y-1/2 z-20 w-8 h-8 rounded-full bg-white dark:bg-[#0f2a21] border border-slate-200 dark:border-white/15 items-center justify-center text-slate-700 dark:text-white hover:border-[#00EB79] hover:text-[#00EB79] shadow-md cursor-pointer transition-all"
					>
						<ChevronRight class="w-4 h-4" />
					</button>
				{/if}

				<div
					bind:this={cuisineSliderRef}
					onscroll={checkScrollPosition}
					onmouseenter={() => (isSliderHovered = true)}
					onmouseleave={handleSliderMouseLeave}
					ontouchstart={() => (isSliderHovered = true)}
					ontouchend={() => (isSliderHovered = false)}
					onmousedown={handleSliderMouseDown}
					onmousemove={handleSliderMouseMove}
					onmouseup={handleSliderMouseUp}
					class="flex items-start gap-3 sm:gap-5 overflow-x-auto no-scrollbar scrollbar-none py-0.5 select-none {isDragging
						? 'cursor-grabbing scroll-auto'
						: 'cursor-grab scroll-smooth'}"
					style="scroll-behavior: {isDragging ? 'auto' : 'smooth'}; -webkit-overflow-scrolling: touch;"
				>
					<!-- Dynamic Multi-Level Circular Categories -->
					{#each activeSliderItems as cat (cat.node.id)}
						{@const isSel = activeLeafCategory?.id === cat.node.id || selectedCuisine === cat.id}
						<button
							type="button"
							onclick={() => handleCategoryNodeClick(cat.node)}
							class="flex flex-col items-center flex-shrink-0 w-[68px] sm:w-[76px] group text-center cursor-pointer transition-transform active:scale-95"
						>
							<div class="relative">
								<div
									class="w-13 h-13 sm:w-14 sm:h-14 rounded-full overflow-hidden border p-0.5 transition-all duration-200 group-hover:scale-105 flex items-center justify-center {isSel
										? 'border-[#00EB79] ring-2 ring-[#00EB79]/45 shadow-sm'
										: 'border-slate-200 dark:border-white/12 bg-slate-50 dark:bg-white/5 group-hover:border-[#00EB79]/60'}"
								>
									{#if cat.imageUrl}
										<img
											src={cat.imageUrl}
											alt={cat.title}
											loading="lazy"
											class="w-full h-full object-cover rounded-full pointer-events-none"
										/>
									{:else}
										<div
											class="w-full h-full rounded-full flex items-center justify-center bg-gradient-to-br from-emerald-500/20 to-teal-500/10 text-emerald-700 dark:text-[#00EB79]"
										>
											<Layers class="w-5 h-5" />
										</div>
									{/if}
								</div>

								{#if cat.childCount > 0}
									<span
										title={isBn
											? `${formatNumber(cat.childCount)}টি সাব-ক্যাটাগরি আছে`
											: `${cat.childCount} sub-categories`}
										class="absolute -bottom-0.5 -right-0.5 min-w-5 h-5 px-1 rounded-full bg-emerald-600 dark:bg-[#00EB79] text-white dark:text-[#04110D] text-[9px] font-black flex items-center justify-center border-2 border-white dark:border-[#071913] shadow-xs"
									>
										+{formatNumber(cat.childCount)}
									</span>
								{/if}
							</div>

							<span
								class="mt-1.5 text-[11px] font-bold leading-tight text-center line-clamp-2 transition-colors {isSel
									? 'text-emerald-700 dark:text-[#00EB79]'
									: 'text-slate-700 dark:text-slate-300 group-hover:text-emerald-600 dark:group-hover:text-[#00EB79]'}"
							>
								{cat.title}
							</span>
						</button>
					{/each}

					<!-- Exclusive Offers Special Badge (shown at Root level) -->
					{#if categoryPath.length === 0}
						<button
							type="button"
							onclick={() => scrollToFoodDiscovery('food-offers-section')}
							class="flex flex-col items-center flex-shrink-0 w-[68px] sm:w-[76px] group text-center cursor-pointer transition-transform active:scale-95"
						>
							<div
								class="w-13 h-13 sm:w-14 sm:h-14 rounded-full bg-cyan-50 dark:bg-emerald-500/15 border border-cyan-200/80 dark:border-[#00EB79]/30 flex items-center justify-center group-hover:border-[#00EB79] group-hover:scale-105 transition-all"
							>
								<span class="text-[11px] font-black text-emerald-700 dark:text-[#00EB79] tracking-tight">
									KAZI+
								</span>
							</div>
							<span
								class="mt-1.5 text-[11px] font-bold leading-tight text-center line-clamp-2 text-slate-700 dark:text-slate-300 group-hover:text-emerald-600 dark:group-hover:text-[#00EB79]"
							>
								{t('exclusive_offers')}
							</span>
						</button>
					{/if}
				</div>
			</div>
		</div>
	</div>
</section>
