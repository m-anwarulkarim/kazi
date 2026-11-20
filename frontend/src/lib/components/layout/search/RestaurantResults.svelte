<script lang="ts">
  import { Star, Store } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import type { ApiMerchantHit } from "./types";

  interface Props {
    apiMerchants: ApiMerchantHit[];
    filteredRestaurants: any;
    getRestaurantName: (...args: any[]) => any;
    getRestaurantPrepTime: (...args: any[]) => any;
    getRestaurantRating: (...args: any[]) => any;
    handleRestaurantClick: (...args: any[]) => any;
  }

  let {
    apiMerchants,
    filteredRestaurants,
    getRestaurantName,
    getRestaurantPrepTime,
    getRestaurantRating,
    handleRestaurantClick,
  }: Props = $props();
</script>

				<!-- ── API Restaurants (Meilisearch) ── -->
				{#if apiMerchants.length > 0}
					<div class="p-4 space-y-3">
						<div class="text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider flex items-center gap-1.5">
							<Store class="w-4 h-4 text-[#00EB79]" />
							<span>{i18n.isBangla ? 'রেস্তোরাঁ' : 'Restaurants'} ({apiMerchants.length})</span>
						</div>
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
							{#each apiMerchants.slice(0, 4) as r}
								<button
									type="button"
									onclick={() => handleRestaurantClick(r)}
									class="p-2.5 rounded-2xl bg-white dark:bg-slate-800/80 border border-slate-200/80 dark:border-slate-700 hover:border-[#00EB79]/40 hover:shadow-xs transition-all flex items-center gap-3 group text-left cursor-pointer"
								>
									<div class="w-12 h-12 rounded-xl bg-violet-50 dark:bg-slate-700 overflow-hidden shrink-0">
										<img
											src={r.banner_url || 'https://images.unsplash.com/photo-1555396273-367ea4eb4db5?w=120&auto=format&fit=crop&q=80'}
											alt={r.business_name || ''}
											class="w-full h-full object-cover group-hover:scale-105 transition-transform"
										/>
									</div>
									<div class="min-w-0 flex-1">
										<h4 class="text-xs font-bold text-slate-900 dark:text-white truncate group-hover:text-[#00EB79] dark:group-hover:text-violet-400 transition-colors">
											{r.business_name || ''}
										</h4>
										{#if r.rating_avg}
											<div class="flex items-center gap-1 text-[10px] text-amber-600 dark:text-amber-400 font-bold mt-0.5">
												<Star class="w-3 h-3 fill-amber-500 text-amber-500" />
												{r.rating_avg.toFixed(1)}
											</div>
										{/if}
									</div>
								</button>
							{/each}
						</div>
					</div>
				{/if}

				<!-- ── Local filtered restaurants (from props, while API loads) ── -->
				{#if filteredRestaurants.length > 0 && apiMerchants.length === 0}
					<div class="p-4 space-y-3">
						<div class="text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider flex items-center gap-1.5">
							<Store class="w-4 h-4 text-[#00EB79]" />
							<span>{i18n.isBangla ? 'রেস্তোরাঁ' : 'Restaurants'} ({filteredRestaurants.length})</span>
						</div>
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
							{#each filteredRestaurants.slice(0, 4) as r}
								<button
									type="button"
									onclick={() => handleRestaurantClick(r)}
									class="p-2.5 rounded-2xl bg-white dark:bg-slate-800/80 border border-slate-200/80 dark:border-slate-700 hover:border-[#00EB79]/40 hover:shadow-xs transition-all flex items-center gap-3 group text-left cursor-pointer"
								>
									<div class="w-12 h-12 rounded-xl bg-violet-50 dark:bg-slate-700 overflow-hidden shrink-0">
										<img
											src={r.banner_url || 'https://images.unsplash.com/photo-1555396273-367ea4eb4db5?w=120&auto=format&fit=crop&q=80'}
											alt={getRestaurantName(r)}
											class="w-full h-full object-cover group-hover:scale-105 transition-transform"
										/>
									</div>
									<div class="min-w-0 flex-1">
										<h4 class="text-xs font-bold text-slate-900 dark:text-white truncate group-hover:text-[#00EB79] dark:group-hover:text-violet-400 transition-colors">
											{getRestaurantName(r)}
										</h4>
										<div class="flex items-center gap-2 text-[10px] text-slate-500 dark:text-slate-400 mt-0.5">
											{#if getRestaurantRating(r)}
												<span class="flex items-center text-amber-600 dark:text-amber-400 font-bold">
													<Star class="w-3 h-3 fill-amber-500 text-amber-500 mr-0.5" />
													{getRestaurantRating(r).toFixed(1)}
												</span>
												<span>•</span>
											{/if}
											{#if getRestaurantPrepTime(r)}
												<span>{getRestaurantPrepTime(r)} {i18n.isBangla ? 'মিনিট' : 'min'}</span>
											{/if}
										</div>
									</div>
								</button>
							{/each}
						</div>
					</div>
				{/if}
