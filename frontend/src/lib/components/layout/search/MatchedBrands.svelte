<script lang="ts">
  import { ArrowRight, Sparkles } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";

  interface Props {
    filteredBrands: any;
    handleBrandClick: (...args: any[]) => any;
  }

  let {
    filteredBrands,
    handleBrandClick,
  }: Props = $props();
</script>

				<!-- ── Matched Brands ── -->
				{#if filteredBrands.length > 0}
					<div class="p-4 space-y-3 bg-emerald-50/50 dark:bg-emerald-950/20 border-b border-slate-100 dark:border-slate-800">
						<div class="text-xs font-bold text-emerald-800 dark:text-emerald-300 uppercase tracking-wider flex items-center gap-1.5">
							<Sparkles class="w-4 h-4 text-[#00EB79]" />
							<span>{i18n.isBangla ? 'ব্র্যান্ড কালেকশন' : 'Brand Match'} ({filteredBrands.length})</span>
						</div>
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
							{#each filteredBrands as brand (brand.id)}
								<button
									type="button"
									onclick={() => handleBrandClick(brand)}
									class="p-3 rounded-2xl bg-white dark:bg-slate-800 border-2 border-[#00EB79]/40 hover:border-[#00EB79] shadow-xs hover:shadow-md transition-all flex items-center justify-between gap-3 text-left group cursor-pointer"
								>
									<div class="flex items-center gap-3 min-w-0">
										<div class="w-12 h-12 rounded-xl p-0.5 border border-[#00EB79]/30 overflow-hidden shrink-0 bg-white dark:bg-slate-700">
											<img src={brand.logoUrl} alt={brand.name} class="w-full h-full object-cover rounded-lg group-hover:scale-105 transition-transform" />
										</div>
										<div class="min-w-0">
											<h4 class="text-xs sm:text-sm font-black text-slate-900 dark:text-white truncate group-hover:text-[#00EB79] transition-colors">
												{brand.name}
											</h4>
											<p class="text-[10px] text-slate-500 dark:text-slate-400">
												{i18n.isBangla ? 'অফিশিয়াল ব্র্যান্ড পেজে যান' : 'Go to brand page'}
											</p>
										</div>
									</div>
									<div class="w-7 h-7 rounded-lg bg-[#00EB79]/15 text-[#00EB79] group-hover:bg-[#00EB79] group-hover:text-[#081C15] flex items-center justify-center shrink-0 transition-colors">
										<ArrowRight class="w-3.5 h-3.5" />
									</div>
								</button>
							{/each}
						</div>
					</div>
				{/if}
