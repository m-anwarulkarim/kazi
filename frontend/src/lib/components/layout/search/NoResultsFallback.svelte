<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { ArrowRight, Search, Sparkles, UtensilsCrossed } from "lucide-svelte";
  import { goto } from "$app/navigation";
  import { i18n } from "$lib/i18n/index.svelte.js";

  interface Props {
    fallbackCategories: any;
    handleClose: (...args: any[]) => any;
    handleSearchSubmit: (...args: any[]) => any;
    searchQuery: string;
    showNoResults: any;
    triggerImageUpload: (...args: any[]) => any;
  }

  let {
    fallbackCategories,
    handleClose,
    handleSearchSubmit,
    searchQuery,
    showNoResults,
    triggerImageUpload,
  }: Props = $props();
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
