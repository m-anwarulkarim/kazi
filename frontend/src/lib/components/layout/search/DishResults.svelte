<script lang="ts">
  import { Plus, Sparkles } from "lucide-svelte";
  import { cart } from "$lib/stores/cart.svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import type { ApiProductHit } from "./types";

  interface Props {
    apiProducts: ApiProductHit[];
    detectedFoods: string[];
    filteredDishes: any;
    handleAddToCart: (...args: any[]) => any;
    handleProductClick: (...args: any[]) => any;
  }

  let {
    apiProducts,
    detectedFoods,
    filteredDishes,
    handleAddToCart,
    handleProductClick,
  }: Props = $props();
</script>

				<!-- ── API Products (Meilisearch) ── -->
				{#if apiProducts.length > 0}
					<div class="p-4 space-y-3">
						<div class="text-xs font-bold text-slate-500 uppercase tracking-wider flex items-center gap-1.5">
							<Sparkles class="w-4 h-4 text-emerald-600" />
							<span>
								{detectedFoods.length > 0
									? (i18n.isBangla ? 'AI-পাওয়া আইটেমস' : 'AI-Detected Items')
									: (i18n.isBangla ? 'খাবার আইটেমস' : 'Menu Items')}
								({apiProducts.length})
							</span>
						</div>
						<div class="divide-y divide-slate-100 dark:divide-slate-800">
							{#each apiProducts.slice(0, 10) as product}
								<div class="py-3 flex items-center justify-between gap-3 group">
									<button
										type="button"
										onclick={() => handleProductClick(product)}
										class="flex items-center gap-3 min-w-0 flex-1 text-left cursor-pointer group-hover:opacity-90 transition-opacity"
									>
										<div class="w-12 h-12 rounded-xl bg-slate-100 dark:bg-slate-800 overflow-hidden shrink-0 border border-slate-200/60 dark:border-slate-700 flex items-center justify-center text-xl">
											{#if product.image_urls && product.image_urls.length > 0}
												<img src={product.image_urls[0]} alt={product.name} class="w-full h-full object-cover group-hover:scale-105 transition-transform" />
											{:else}
												🍽️
											{/if}
										</div>
										<div class="min-w-0">
											<h4 class="text-xs font-bold text-slate-900 dark:text-white truncate group-hover:text-[#00EB79] dark:group-hover:text-emerald-400 transition-colors">
												{product.name}
											</h4>
											{#if product.description}
												<div class="text-[11px] text-slate-400 truncate">{product.description}</div>
											{/if}
											<div class="text-xs font-black text-slate-900 dark:text-white mt-0.5">
												৳{Math.round(product.price / 100).toLocaleString()}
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
												restaurantName: i18n.isBangla ? 'রেস্তোরাঁ' : 'Restaurant',
												name: product.name,
												basePrice: Math.round(product.price / 100),
												discountPrice: 0,
												imageUrl: product.image_urls?.[0]
											});
										}}
										class="w-8 h-8 rounded-full bg-[#00EB79]/10 dark:bg-emerald-950/60 hover:bg-[#00EB79] text-[#00EB79] dark:text-emerald-300 hover:text-[#04110D] flex items-center justify-center transition-all shrink-0 cursor-pointer shadow-2xs"
										aria-label="Add to cart"
										title={i18n.isBangla ? 'কার্টে যোগ করুন' : 'Add to cart'}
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
							<span>{i18n.isBangla ? 'খাবার' : 'Dishes'} ({filteredDishes.length})</span>
						</div>
						<div class="divide-y divide-slate-100 dark:divide-slate-800">
							{#each filteredDishes.slice(0, 8) as dish}
								<div class="py-3 flex items-center justify-between gap-3 group">
									<button
										type="button"
										onclick={() => handleProductClick(dish)}
										class="flex items-center gap-3 min-w-0 flex-1 text-left cursor-pointer group-hover:opacity-90 transition-opacity"
									>
										<div class="w-12 h-12 rounded-xl bg-slate-100 overflow-hidden shrink-0 border border-slate-200/60">
											<img
												src={dish.imageUrl ||
													'https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=120&auto=format&fit=crop&q=80'}
												alt={dish.name}
												class="w-full h-full object-cover group-hover:scale-105 transition-transform"
											/>
										</div>
										<div class="min-w-0">
											<h4 class="text-xs font-bold text-slate-900 truncate group-hover:text-[#00EB79] transition-colors">{dish.name}</h4>
											<div class="text-[11px] text-slate-400 truncate">{dish.restaurantName}</div>
											<div class="text-xs font-black text-slate-900 mt-0.5">
												৳{(dish.discountPrice > 0 ? dish.discountPrice : dish.basePrice).toLocaleString()}
												{#if dish.discountPrice > 0}
													<span class="text-[10px] text-slate-400 line-through font-normal ml-1">
														৳{dish.basePrice.toLocaleString()}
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
