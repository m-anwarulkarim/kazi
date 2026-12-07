<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { ArrowRight, Plus, Search, Sparkles, Tag, UtensilsCrossed } from "lucide-svelte";
  import { goto } from "$app/navigation";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { PLACEHOLDER_IMG } from "$lib/utils/placeholder";
  import type { DishItem, TrendingDish } from "./types";

  interface Props {
    fallbackCategories: any;
    handleClose: (...args: any[]) => any;
    handleSearchSubmit: (...args: any[]) => any;
    searchQuery: string;
    showNoResults: any;
    triggerImageUpload: (...args: any[]) => any;
    dishes?: DishItem[];
    trendingDishes?: TrendingDish[];
    handleAddToCart?: (dish: DishItem) => void;
  }

  let {
    fallbackCategories,
    handleClose,
    handleSearchSubmit,
    searchQuery,
    showNoResults,
    triggerImageUpload,
    dishes = [],
    trendingDishes = [],
    handleAddToCart,
  }: Props = $props();

  const suggestedPicks = $derived.by(() => {
    const seen = new Set<string>();
    const combined: DishItem[] = [];

    // Prioritize discounted items from loaded dishes
    const discounted = dishes.filter((d) => d.discountPrice > 0 && d.discountPrice < d.basePrice);
    for (const d of discounted) {
      if (!seen.has(d.id)) {
        seen.add(d.id);
        combined.push(d);
      }
    }

    // Add trending dishes mapped to DishItem
    for (const td of trendingDishes) {
      if (!seen.has(td.product_id)) {
        seen.add(td.product_id);
        combined.push({
          id: td.product_id,
          restaurantId: td.merchant_id || '',
          restaurantName: td.merchant_name || t('restaurant'),
          name: td.name,
          basePrice: td.price / 100,
          discountPrice: 0,
          currency: td.currency,
          imageUrl: td.image_url || PLACEHOLDER_IMG,
        });
      }
    }

    // Fill remaining from general loaded dishes
    for (const d of dishes) {
      if (combined.length >= 6) break;
      if (!seen.has(d.id)) {
        seen.add(d.id);
        combined.push(d);
      }
    }

    return combined.slice(0, 6);
  });
</script>

				<!-- ── Smart Fallback: No results ── -->
				{#if showNoResults}
					<div class="p-6 space-y-4">
						<div class="text-center space-y-2">
							<div class="w-14 h-14 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center mx-auto text-2xl">
								<Search class="h-6 w-6" strokeWidth={1.8} aria-hidden="true" />
							</div>
							<h3 class="text-sm font-bold text-slate-800 dark:text-white">
								{i18n.isBangla ? `"${searchQuery}" এর জন্য কিছু পাওয়া যায়নি` : `No results found for "${searchQuery}"`}
							</h3>
							<p class="text-xs text-slate-400">
								{t('it_may_not_be_available_in_your_area_view_all_matc')}
							</p>

							<!-- Direct navigation button to Search page -->
							<div class="pt-2">
								<button
									type="button"
									onclick={() => handleSearchSubmit()}
									class="w-full py-2.5 px-4 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#081C15] font-black text-xs sm:text-sm flex items-center justify-center gap-2 shadow-md shadow-[#00EB79]/20 transition-all cursor-pointer"
								>
									<Search class="w-4 h-4" />
									<span>{i18n.isBangla ? `"${searchQuery}" এর সম্পূর্ণ সার্চ পেজে যান` : `View all results for "${searchQuery}"`}</span>
									<ArrowRight class="w-4 h-4" />
								</button>
							</div>
						</div>

						<!-- Smart Alternative Suggestions Banner & Picks -->
						{#if suggestedPicks.length > 0}
							<div class="rounded-2xl bg-gradient-to-br from-emerald-50 to-teal-50/70 dark:from-emerald-950/30 dark:to-teal-950/20 border border-emerald-200/70 dark:border-emerald-800/40 p-3.5 space-y-3">
								<div class="flex items-start gap-2">
									<Tag class="w-4 h-4 text-emerald-600 dark:text-emerald-400 mt-0.5 shrink-0" />
									<p class="text-xs font-bold text-emerald-900 dark:text-emerald-200 leading-snug">
										{i18n.isBangla
											? "দুঃখিত, এটি পাওয়া যায়নি — তবে আপনার পছন্দ ও চলমান অফার অনুযায়ী এগুলো দেখতে পারেন"
											: "Not found — here are some popular & offer picks for you"}
									</p>
								</div>
								<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
									{#each suggestedPicks as item}
										{@const finalPrice = item.discountPrice > 0 ? item.discountPrice : item.basePrice}
										<div class="flex items-center gap-2.5 p-2 rounded-xl bg-white dark:bg-slate-900/80 border border-emerald-100 dark:border-slate-800 shadow-2xs">
											<a
												href="/restaurants/{item.restaurantId}"
												onclick={handleClose}
												class="w-11 h-11 rounded-lg overflow-hidden bg-slate-100 dark:bg-slate-800 shrink-0 block"
											>
												<img src={item.imageUrl || PLACEHOLDER_IMG} alt={item.name} class="w-full h-full object-cover" />
											</a>
											<div class="min-w-0 flex-1">
												<a
													href="/restaurants/{item.restaurantId}"
													onclick={handleClose}
													class="text-xs font-bold text-slate-900 dark:text-white truncate block hover:text-[#00EB79]"
												>
													{item.name}
												</a>
												<div class="text-[10px] text-slate-400 truncate">{item.restaurantName}</div>
												<div class="flex items-center gap-1.5 mt-0.5">
													<span class="text-xs font-black text-emerald-700 dark:text-emerald-400">{i18n.formatPrice(finalPrice, item.currency)}</span>
													{#if item.discountPrice > 0}
														<span class="text-[10px] text-slate-400 line-through">{i18n.formatPrice(item.basePrice, item.currency)}</span>
													{/if}
												</div>
											</div>
											{#if handleAddToCart}
												<button
													type="button"
													onclick={() => handleAddToCart(item)}
													class="w-7 h-7 rounded-full bg-[#00EB79]/15 hover:bg-[#00EB79] text-[#00B860] hover:text-[#04110D] flex items-center justify-center transition-colors shrink-0 cursor-pointer"
													aria-label="Add to cart"
												>
													<Plus class="w-3.5 h-3.5" />
												</button>
											{/if}
										</div>
									{/each}
								</div>
							</div>
						{/if}

						<!-- Fallback category chips -->
						<div>
							<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider mb-2">
								{t('you_might_like')}
							</div>
							<div class="flex flex-wrap gap-2">
								{#each fallbackCategories as cat}
									<button
										type="button"
										onclick={() => {
											handleClose();
											goto(`/search?q=${encodeURIComponent(cat.query)}`);
										}}
										class="flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-slate-100 dark:bg-slate-800 hover:bg-[#00EB79]/10 hover:text-[#00EB79] text-slate-700 dark:text-slate-300 text-xs font-semibold transition-colors cursor-pointer"
									>
										<UtensilsCrossed class="h-4 w-4" strokeWidth={2} aria-hidden="true" />
										<span>{cat.label}</span>
									</button>
								{/each}
							</div>
						</div>

						<!-- Tip for image/voice -->
						<div class="bg-violet-50 rounded-2xl p-3 flex items-start gap-2.5">
							<Sparkles class="w-4 h-4 text-[#00EB79] mt-0.5 shrink-0" />
							<div class="text-xs text-slate-600">
								{#if i18n.isBangla}
									<span class="font-bold text-[#00EB79]">AI টিপস:</span>
									খাবারের ছবি তুলে
									<button type="button" onclick={triggerImageUpload} class="font-bold text-[#00EB79] underline underline-offset-2">
										ক্যামেরা আইকনে
									</button>
									দিন অথবা মাইক চেপে মুখে বলুন — AI খুঁজে দেবে!
								{:else}
									<span class="font-bold text-[#00EB79]">AI Tip:</span>
									Tap the
									<button type="button" onclick={triggerImageUpload} class="font-bold text-[#00EB79] underline underline-offset-2">
										camera icon
									</button>
									to upload a dish photo or use the mic to search by voice!
								{/if}
							</div>
						</div>
					</div>
				{/if}
