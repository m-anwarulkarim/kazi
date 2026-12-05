<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { PLACEHOLDER_IMG } from "$lib/utils/placeholder";
  import { Check, Plus, Sparkles, UtensilsCrossed } from "lucide-svelte";
  import { cart } from "$lib/stores/cart.svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import type { ApiProductHit, DishItem } from "./types";

  interface Props {
    apiProducts: ApiProductHit[];
    detectedFoods: string[];
    filteredDishes: any;
    handleAddToCart: (...args: any[]) => any;
    handleProductClick: (...args: any[]) => any;
    selectedIds?: Record<string, boolean>;
    onToggleSelect?: (item: DishItem) => void;
  }

  let {
    apiProducts,
    detectedFoods,
    filteredDishes,
    handleAddToCart,
    handleProductClick,
    selectedIds = {},
    onToggleSelect,
  }: Props = $props();
</script>

				<!-- ── API Products (Meilisearch) ── -->
				{#if apiProducts.length > 0}
					<div class="p-4 space-y-3">
						<div class="text-xs font-bold text-slate-500 uppercase tracking-wider flex items-center gap-1.5">
							<Sparkles class="w-4 h-4 text-emerald-600" />
							<span>
								{detectedFoods.length > 0
									? (t('aidetected_items'))
									: (t('menu_items'))}
								({apiProducts.length})
							</span>
						</div>
						<div class="divide-y divide-slate-100 dark:divide-slate-800">
							{#each apiProducts.slice(0, 10) as product}
								{@const thumbUrl = product.image_url || product.image_urls?.[0] || ''}
								{@const isSelected = !!selectedIds[product.id]}
								<div class="py-3 flex items-center justify-between gap-3 group">
									{#if onToggleSelect}
										<button
											type="button"
											onclick={(e) => {
												e.stopPropagation();
												onToggleSelect({
													id: product.id,
													restaurantId: product.merchant_id || '',
													restaurantName: product.merchant_name || t('restaurant'),
													name: product.name,
													basePrice: Math.round(product.price / 100),
													discountPrice: 0,
													imageUrl: thumbUrl
												});
											}}
											class="w-6 h-6 rounded-md border flex items-center justify-center shrink-0 transition-all cursor-pointer {isSelected ? 'bg-[#00EB79] border-[#00EB79] text-[#04110D]' : 'border-slate-300 dark:border-slate-600 hover:border-[#00EB79]'}"
											aria-label={isSelected ? 'Deselect item' : 'Select item'}
										>
											{#if isSelected}
												<Check class="w-3.5 h-3.5 stroke-[2.5]" />
											{/if}
										</button>
									{/if}
									<button
										type="button"
										onclick={() => handleProductClick(product)}
										class="flex items-center gap-3 min-w-0 flex-1 text-left cursor-pointer group-hover:opacity-90 transition-opacity"
									>
										<div class="w-12 h-12 rounded-xl bg-slate-100 dark:bg-slate-800 overflow-hidden shrink-0 border border-slate-200/60 dark:border-slate-700 flex items-center justify-center text-xl">
											{#if thumbUrl}
												<img src={thumbUrl} alt={product.name} class="w-full h-full object-cover group-hover:scale-105 transition-transform" />
											{:else}
												<UtensilsCrossed class="h-5 w-5 text-slate-400" strokeWidth={1.8} aria-hidden="true" />
											{/if}
										</div>
										<div class="min-w-0">
											<h4 class="text-xs font-bold text-slate-900 dark:text-white truncate group-hover:text-[#00EB79] dark:group-hover:text-emerald-400 transition-colors">
												{product.name}
											</h4>
											{#if product.merchant_name}
												<div class="text-[11px] font-medium text-emerald-600 dark:text-emerald-400 truncate">
													{product.merchant_name}{product.distance_km ? ` • ${product.distance_km} km` : ''}
												</div>
											{:else if product.description}
												<div class="text-[11px] text-slate-400 truncate">{product.description}</div>
											{/if}
											<div class="text-xs font-black text-slate-900 dark:text-white mt-0.5">
												{i18n.formatMinorPrice(product.price, product.currency)}
											</div>
										</div>
									</button>
									<button
										type="button"
										onclick={(e) => {
											e.stopPropagation();
											handleAddToCart({
												id: product.id,
												restaurantId: product.merchant_id || '',
												restaurantName: product.merchant_name || t('restaurant'),
												name: product.name,
												basePrice: Math.round(product.price / 100),
												discountPrice: 0,
												imageUrl: thumbUrl
											});
										}}
										class="w-8 h-8 rounded-full bg-[#00EB79]/10 dark:bg-emerald-950/60 hover:bg-[#00EB79] text-[#00EB79] dark:text-emerald-300 hover:text-[#04110D] flex items-center justify-center transition-all shrink-0 cursor-pointer shadow-2xs"
										aria-label="Add to cart"
										title={t('add_to_cart_6')}
									>
										<Plus class="w-4 h-4" />
									</button>
								</div>
							{/each}
						</div>
					</div>
				{/if}

				<!-- ── Local dish filter (from props) ── -->
				{#if filteredDishes.length > 0}
					<div class="p-4 space-y-3">
						<div class="text-xs font-bold text-slate-500 uppercase tracking-wider flex items-center gap-1.5">
							<Sparkles class="w-4 h-4 text-emerald-600" />
							<span>{t('dishes')} ({filteredDishes.length})</span>
						</div>
						<div class="divide-y divide-slate-100 dark:divide-slate-800">
							{#each filteredDishes.slice(0, 8) as dish}
								{@const isSelected = !!selectedIds[dish.id]}
								<div class="py-3 flex items-center justify-between gap-3 group">
									{#if onToggleSelect}
										<button
											type="button"
											onclick={(e) => {
												e.stopPropagation();
												onToggleSelect(dish);
											}}
											class="w-6 h-6 rounded-md border flex items-center justify-center shrink-0 transition-all cursor-pointer {isSelected ? 'bg-[#00EB79] border-[#00EB79] text-[#04110D]' : 'border-slate-300 dark:border-slate-600 hover:border-[#00EB79]'}"
											aria-label={isSelected ? 'Deselect item' : 'Select item'}
										>
											{#if isSelected}
												<Check class="w-3.5 h-3.5 stroke-[2.5]" />
											{/if}
										</button>
									{/if}
									<button
										type="button"
										onclick={() => handleProductClick(dish)}
										class="flex items-center gap-3 min-w-0 flex-1 text-left cursor-pointer group-hover:opacity-90 transition-opacity"
									>
										<div class="w-12 h-12 rounded-xl bg-slate-100 overflow-hidden shrink-0 border border-slate-200/60">
											<img
												src={dish.imageUrl ||
													PLACEHOLDER_IMG}
												alt={dish.name}
												class="w-full h-full object-cover group-hover:scale-105 transition-transform"
											/>
										</div>
										<div class="min-w-0">
											<h4 class="text-xs font-bold text-slate-900 truncate group-hover:text-[#00EB79] transition-colors">{dish.name}</h4>
											<div class="text-[11px] text-slate-400 truncate">{dish.restaurantName}</div>
											<div class="text-xs font-black text-slate-900 mt-0.5">
												{i18n.formatPrice(dish.discountPrice > 0 ? dish.discountPrice : dish.basePrice, dish.currency)}
												{#if dish.discountPrice > 0}
													<span class="text-[10px] text-slate-400 line-through font-normal ml-1">
														{i18n.formatPrice(dish.basePrice, dish.currency)}
													</span>
												{/if}
											</div>
										</div>
									</button>
									<button
										type="button"
										onclick={(e) => {
											e.stopPropagation();
											handleAddToCart(dish);
										}}
										class="w-8 h-8 rounded-full bg-[#00EB79]/10 hover:bg-[#00EB79] text-[#00EB79] hover:text-[#04110D] flex items-center justify-center transition-all shrink-0 cursor-pointer"
										aria-label="Add to cart"
									>
										<Plus class="w-4 h-4" />
									</button>
								</div>
							{/each}
						</div>
					</div>
				{/if}
