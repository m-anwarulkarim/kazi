<script lang="ts">
  import { ArrowRight, Search } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";

  interface Props {
    handleSearchSubmit: (...args: any[]) => any;
    searchQuery: string;
  }

  let {
    handleSearchSubmit,
    searchQuery,
  }: Props = $props();
</script>

				<!-- ── Top Instant Navigation Bar ── -->
				<button
					type="button"
					onclick={() => handleSearchSubmit()}
					class="w-full p-3 sm:p-3.5 bg-gradient-to-r from-[#00EB79]/20 via-[#00EB79]/10 to-transparent hover:from-[#00EB79]/30 hover:via-[#00EB79]/20 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between gap-3 text-left transition-all cursor-pointer group"
				>
					<div class="flex items-center gap-2.5 min-w-0">
						<div class="w-8 h-8 rounded-xl bg-[#00EB79] text-[#081C15] flex items-center justify-center shrink-0 shadow-xs group-hover:scale-105 transition-transform">
							<Search class="w-4 h-4" />
						</div>
						<div class="min-w-0">
							<div class="text-xs sm:text-sm font-black text-slate-900 dark:text-white truncate flex items-center gap-1.5">
								<span>{i18n.isBangla ? `"${searchQuery}" এর সম্পূর্ণ ফলাফল দেখুন` : `View all results for "${searchQuery}"`}</span>
							</div>
							<p class="text-[10px] text-slate-500 dark:text-slate-400">
								{i18n.isBangla ? 'ক্লিক করলে বিস্তারিত মেনু ও ফলাফল পেজে নিয়ে যাবে' : 'Click to open full results page'}
							</p>
						</div>
					</div>
					<div class="flex items-center gap-1 px-3 py-1.5 rounded-xl bg-[#00EB79] text-[#081C15] font-black text-xs shrink-0 shadow-2xs group-hover:bg-[#00d66c] transition-colors">
						<span>{i18n.isBangla ? 'যান' : 'Go'}</span>
						<ArrowRight class="w-3.5 h-3.5" />
					</div>
				</button>
