<script lang="ts">
  import { Sparkles } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { featuredBrands } from "./featured-brands";

  interface Props {
    handleBrandClick: (...args: any[]) => any;
  }

  let {
    handleBrandClick,
  }: Props = $props();
</script>

			<!-- Brand carousel (always visible) -->
			<div class="p-4 bg-slate-50/50 dark:bg-slate-800/40">
				<div class="text-[11px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider mb-2.5 flex items-center gap-1.5">
					<Sparkles class="w-3.5 h-3.5 text-[#00EB79]" />
					<span>{i18n.isBangla ? 'জনপ্রিয় ব্র্যান্ড ও রেস্তোরাঁ' : 'Popular Brands & Restaurants'}</span>
				</div>
				<div class="flex items-center gap-3 overflow-x-auto pb-1 scrollbar-none">
					{#each featuredBrands as brand (brand.id)}
						<button
							type="button"
							onclick={() => handleBrandClick(brand)}
							class="flex flex-col items-center gap-1.5 shrink-0 group focus:outline-none cursor-pointer"
						>
							<div class="w-14 h-14 sm:w-16 sm:h-16 rounded-full p-0.5 border-2 border-violet-100 dark:border-slate-700 group-hover:border-[#00EB79] transition-all overflow-hidden bg-white dark:bg-slate-800 shadow-2xs">
								<img
									src={brand.logoUrl}
									alt={brand.name}
									class="w-full h-full object-cover rounded-full group-hover:scale-105 transition-transform"
								/>
							</div>
							<span class="text-[11px] font-bold text-slate-700 dark:text-slate-300 group-hover:text-[#00EB79] dark:group-hover:text-emerald-400 transition-colors truncate max-w-[68px] text-center">
								{brand.name}
							</span>
						</button>
					{/each}
				</div>
			</div>
