<script lang="ts">
  import { TrendingUp } from "lucide-svelte";
  import { goto } from "$app/navigation";
  import { i18n } from "$lib/i18n/index.svelte.js";

  interface Props {
    handleClose: (...args: any[]) => any;
    trendingSearches: any;
  }

  let {
    handleClose,
    trendingSearches,
  }: Props = $props();
</script>

				<!-- ── Default: Trending Searches ── -->
				<div class="p-4 space-y-2.5">
					<div class="text-xs font-bold text-slate-900 dark:text-white tracking-tight flex items-center gap-1.5 pb-1">
						<TrendingUp class="w-4 h-4 text-rose-500" />
						<span>{i18n.isBangla ? 'জনপ্রিয় অনুসন্ধান' : 'Trending Searches'}</span>
					</div>
					<div class="divide-y divide-slate-100 dark:divide-slate-800">
						{#each trendingSearches as item}
							<button
								type="button"
								onclick={() => {
									handleClose();
									goto(`/search?q=${encodeURIComponent(item.query)}`);
								}}
								class="w-full py-3 flex items-center justify-between text-left hover:bg-slate-50/80 dark:hover:bg-slate-800/50 px-2 rounded-xl transition-colors group cursor-pointer"
							>
								<div class="flex items-center gap-3">
									<span class="text-xl shrink-0 group-hover:scale-110 transition-transform">
										{item.icon}
									</span>
									<div>
										<div class="text-xs sm:text-sm font-bold text-slate-800 dark:text-white group-hover:text-[#00EB79] transition-colors">
											{item.name}
										</div>
										<div class="text-[10px] text-slate-400">{item.category}</div>
									</div>
								</div>
								<span class="text-[11px] font-semibold text-slate-400 group-hover:text-[#00EB79] transition-colors">
									{item.count}
								</span>
							</button>
						{/each}
					</div>
				</div>
