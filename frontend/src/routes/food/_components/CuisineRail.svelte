<script lang="ts">
  import { UtensilsCrossed } from "lucide-svelte";
  import { t } from "$lib/i18n/index.svelte.js";

  interface Props {
    cuisines: any;
    filterByCuisine: (...args: any[]) => any;
    selectedCuisine: string;
  }

  let {
    cuisines,
    filterByCuisine,
    selectedCuisine,
  }: Props = $props();
</script>

<!-- ========================================== -->
<!-- RAPPI CIRCULAR CUISINE TAXONOMY RAIL       -->
<!-- ========================================== -->
<section class="space-y-2.5">
  <div
    class="flex flex-col sm:flex-row sm:items-center justify-between gap-1"
  >
    <div class="flex items-center gap-2">
      <UtensilsCrossed
        class="w-4 h-4 text-violet-600 dark:text-violet-400"
      />
      <h2
        class="text-base font-black text-slate-900 dark:text-white tracking-tight"
      >
        {t("popular_cuisines_title")}
      </h2>
    </div>
    <span class="text-[11px] sm:text-xs text-slate-500 dark:text-slate-400"
      >{t("popular_categories")}</span
    >
  </div>

  <div
    class="flex items-center gap-2 overflow-x-auto no-scrollbar scrollbar-none py-1 select-none"
  >
    {#each cuisines as c}
      {@const IconComp = c.icon}
      <button
        onclick={() => filterByCuisine(c.id)}
        class="flex items-center gap-1.5 px-3.5 py-1.5 rounded-full text-xs font-bold whitespace-nowrap transition-all border cursor-pointer shrink-0 active:scale-95 shadow-2xs dark:shadow-none {selectedCuisine ===
        c.id
          ? 'bg-gradient-to-r from-violet-600 to-cyan-500 text-white border-transparent shadow-sm dark:shadow-[0_0_15px_rgba(139,92,246,0.3)]'
          : 'bg-white dark:bg-white/[0.05] text-slate-700 dark:text-slate-300 border-slate-200 dark:border-white/[0.08] hover:border-violet-400/40 hover:bg-slate-50 dark:hover:bg-white/[0.08] hover:text-violet-600 dark:hover:text-violet-400'}"
      >
        <IconComp
          class="w-3.5 h-3.5 {selectedCuisine === c.id
            ? 'text-white'
            : 'text-violet-500 dark:text-violet-400'}"
        />
        <span>{c.name}</span>
      </button>
    {/each}
  </div>
</section>

