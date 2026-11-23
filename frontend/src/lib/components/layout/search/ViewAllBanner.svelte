<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { ArrowRight } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";

  interface Props {
    handleSearchSubmit: (...args: any[]) => any;
    hasResults: any;
    searchQuery: string;
  }

  let {
    handleSearchSubmit,
    hasResults,
    searchQuery,
  }: Props = $props();
</script>

				{#if hasResults}
					<!-- ── View all results banner ── -->
					<div class="p-3 bg-slate-50 dark:bg-slate-800/60 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between gap-3">
						<span class="text-xs text-slate-500 dark:text-slate-400 truncate">
							{i18n.isBangla ? `"${searchQuery}" এর সম্পূর্ণ মেনু ও ফলাফল` : `View full menu & results for "${searchQuery}"`}
						</span>
						<button
							type="button"
							onclick={() => handleSearchSubmit()}
							class="py-1.5 px-3 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#081C15] font-black text-xs flex items-center gap-1.5 shrink-0 transition-all cursor-pointer shadow-xs"
						>
							<span>{t('view_all')}</span>
							<ArrowRight class="w-3.5 h-3.5" />
						</button>
					</div>
				{/if}
