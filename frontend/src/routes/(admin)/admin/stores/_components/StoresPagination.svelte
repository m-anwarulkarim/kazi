<script lang="ts">
  import { t, formatNumber } from "$lib/i18n/index.svelte.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { ChevronLeft, ChevronRight } from "lucide-svelte";

  let { loading, currentPage = $bindable(), pageSize = $bindable(), filteredStores, totalPages, safePage, rangeStart, rangeEnd, visiblePageNumbers }: { loading: any; currentPage: any; pageSize: any; filteredStores: any; totalPages: any; safePage: any; rangeStart: any; rangeEnd: any; visiblePageNumbers: any } = $props();
</script>

<!-- Pagination Footer -->
{#if !loading && filteredStores.length > 0}
  <div
    class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 px-4 py-3 border-t border-slate-100 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-950/40"
  >
    <div
      class="flex items-center gap-3 text-xs text-slate-500 dark:text-slate-400"
    >
      <span>
        মোট <strong class="text-slate-800 dark:text-slate-200"
          >{formatNumber(filteredStores.length)}</strong
        >টি স্টোরের মধ্যে
        <strong class="text-slate-800 dark:text-slate-200"
          >{formatNumber(rangeStart)}–{formatNumber(rangeEnd)}</strong
        > দেখানো হচ্ছে
      </span>

      <select
        bind:value={pageSize}
        aria-label="প্রতি পেজে সারি"
        class="h-8 px-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 text-xs font-semibold"
      >
        <option value={10}>{formatNumber(10)} / পেজ</option>
        <option value={12}>{formatNumber(12)} / পেজ</option>
        <option value={25}>{formatNumber(25)} / পেজ</option>
        <option value={50}>{formatNumber(50)} / পেজ</option>
      </select>
    </div>

    {#if totalPages > 1}
      <div class="flex items-center gap-1.5">
        <Button
          variant="outline"
          size="sm"
          disabled={safePage <= 1}
          onclick={() => (currentPage = Math.max(1, safePage - 1))}
          class="h-8 px-2.5 rounded-lg text-xs font-bold border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 cursor-pointer"
        >
          <ChevronLeft class="w-4 h-4" />
          <span class="hidden sm:inline ml-0.5">পূর্ববর্তী</span>
        </Button>

        {#each visiblePageNumbers as p}
          <button
            type="button"
            onclick={() => (currentPage = p)}
            class="w-8 h-8 rounded-lg text-xs font-bold transition-colors cursor-pointer {p ===
            safePage
              ? 'bg-[#5B4DFF] text-white shadow-xs'
              : 'border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800'}"
          >
            {formatNumber(p)}
          </button>
        {/each}

        <Button
          variant="outline"
          size="sm"
          disabled={safePage >= totalPages}
          onclick={() =>
            (currentPage = Math.min(totalPages, safePage + 1))}
          class="h-8 px-2.5 rounded-lg text-xs font-bold border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 cursor-pointer"
        >
          <span class="hidden sm:inline mr-0.5">পরবর্তী</span>
          <ChevronRight class="w-4 h-4" />
        </Button>
      </div>
    {/if}
  </div>
{/if}
