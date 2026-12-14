<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { UtensilsCrossed, Check } from "lucide-svelte";
  import { t, i18n } from "$lib/i18n/index.svelte.js";

  interface ApiCuisine {
    id: string;
    name: string;
    name_bn?: string;
    slug: string;
    icon_url?: string;
    color_hex?: string;
    merchant_count?: number;
    is_featured?: boolean;
    children_count?: number;
  }

  interface Props {
    cuisines: any[];
    filterByCuisine: (idOrSlug: string) => void;
    selectedCuisine?: string;
    selectedCuisines?: string[];
  }

  let {
    cuisines,
    filterByCuisine,
    selectedCuisine = "ALL",
    selectedCuisines = [],
  }: Props = $props();

  let apiCuisines = $state<ApiCuisine[]>([]);
  const isBn = $derived(i18n.isBangla);

  onMount(async () => {
    if (Array.isArray(cuisines) && cuisines.length > 0) return;
    try {
      const res = await api.get<ApiCuisine[]>("/restaurants/cuisines?vertical=food");
      if (Array.isArray(res.data) && res.data.length > 0) {
        apiCuisines = res.data;
      }
    } catch {
      /* fallback to static cuisines prop */
    }
  });

  const activeSet = $derived(
    selectedCuisines.length > 0
      ? selectedCuisines
      : selectedCuisine && selectedCuisine !== "ALL"
      ? [selectedCuisine]
      : []
  );

  const displayList = $derived(apiCuisines.length > 0 ? apiCuisines : cuisines);

  // ── Nested cuisines (unlimited depth) ──
  // Selecting a cuisine that has sub-cuisines reveals them in a row underneath; selecting one of
  // those can reveal the next level, and so on. Children are loaded lazily from the real API.
  let childrenMap = $state<Record<string, ApiCuisine[]>>({});
  const requested = new Set<string>();

  function findNode(key: string): ApiCuisine | undefined {
    const all: ApiCuisine[] = [...displayList, ...Object.values(childrenMap).flat()];
    return all.find((x) => (x.slug || x.id) === key || x.id === key);
  }

  $effect(() => {
    for (const key of activeSet) {
      const node = findNode(key);
      if (!node || !(node.children_count && node.children_count > 0) || requested.has(node.slug)) continue;
      requested.add(node.slug);
      api
        .get<ApiCuisine[]>(`/restaurants/cuisines?parent=${encodeURIComponent(node.slug)}`)
        .then((res) => {
          if (Array.isArray(res.data) && res.data.length > 0) {
            childrenMap = { ...childrenMap, [node.slug]: res.data };
          }
        })
        .catch(() => requested.delete(node.slug));
    }
  });

  /** Selected cuisines that have a loaded child list, in selection order. */
  const openParents = $derived(
    activeSet
      .map((k) => findNode(k))
      .filter((n): n is ApiCuisine => !!n && !!childrenMap[n.slug]?.length)
  );
</script>

<!-- ========================================== -->
<!-- MULTI-SELECT CIRCULAR CUISINE RAIL         -->
<!-- ========================================== -->
<section class="space-y-3">
  <div class="flex items-center justify-between gap-2">
    <div class="flex items-center gap-2">
      <UtensilsCrossed class="w-4 h-4 text-emerald-500 dark:text-emerald-400" />
      <h2 class="text-base font-black text-slate-900 dark:text-white tracking-tight">
        {t("popular_cuisines_title")}
      </h2>
      {#if activeSet.length > 0}
        <span class="px-2 py-0.5 rounded-full bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 text-[11px] font-bold">
          {activeSet.length} {t('ui_selected_4')}
        </span>
      {/if}
    </div>
    <span class="text-[11px] text-slate-500 dark:text-slate-400">
      {t('ui_tap_to_multi_select')}
    </span>
  </div>

  <div class="flex items-start gap-3 overflow-x-auto no-scrollbar scrollbar-none py-1.5 select-none">
    {#each displayList as c (c.id)}
      {@const key = c.slug || c.id}
      {@const isSelected = activeSet.includes(key) || activeSet.includes(c.id)}
      {@const IconComp = c.icon}
      <button
        type="button"
        onclick={() => filterByCuisine(key)}
        class="group relative flex flex-col items-center gap-1.5 shrink-0 w-[74px] sm:w-[86px] cursor-pointer transition-transform active:scale-95"
      >
        <div
          class="relative w-16 h-16 sm:w-[72px] sm:h-[72px] rounded-full flex items-center justify-center overflow-hidden border-2 transition-all {isSelected
            ? 'border-emerald-500 ring-2 ring-emerald-500/30 ring-offset-2 ring-offset-white dark:ring-offset-[#04110D] scale-105 shadow-md'
            : 'border-slate-200 dark:border-white/10 group-hover:scale-105 group-hover:border-emerald-400/50'}"
          style="background: linear-gradient(135deg, {(c.color_hex || '#10b981')}22, {(c.color_hex || '#10b981')}08);"
        >
          {#if c.icon_url}
            <img
              src={c.icon_url}
              alt={c.name}
              loading="lazy"
              class="w-full h-full object-cover"
              onerror={(e) => ((e.currentTarget as HTMLImageElement).style.display = "none")}
            />
          {:else if IconComp}
            <IconComp class="w-6 h-6 {isSelected ? 'text-emerald-600 dark:text-emerald-400' : 'text-slate-700 dark:text-slate-200'}" />
          {:else}
            <UtensilsCrossed class="w-6 h-6" style="color: {c.color_hex || '#10b981'}" aria-hidden="true" />
          {/if}

          {#if isSelected}
            <span class="absolute bottom-0.5 right-0.5 w-5 h-5 rounded-full bg-emerald-500 text-white flex items-center justify-center shadow">
              <Check class="w-3 h-3" />
            </span>
          {/if}
        </div>

        <span
          class="text-[11px] sm:text-xs text-center leading-tight line-clamp-1 {isSelected
            ? 'font-black text-emerald-600 dark:text-emerald-400'
            : 'font-bold text-slate-700 dark:text-slate-300'}"
        >
          {isBn && c.name_bn ? c.name_bn : c.name}
        </span>
        {#if typeof c.merchant_count === "number" && c.merchant_count > 0}
          <span class="text-[10px] text-slate-400 dark:text-slate-500 -mt-1">
            {c.merchant_count}{""}
          </span>
        {/if}
      </button>
    {/each}
  </div>

  {#each openParents as parent (parent.id)}
    <div class="rounded-2xl border border-emerald-500/20 bg-emerald-500/5 p-3 space-y-2">
      <p class="text-[11px] font-bold text-emerald-700 dark:text-emerald-300">
        {isBn && parent.name_bn ? parent.name_bn : parent.name} →
        {t('ui_sub_categories_3')}
      </p>
      <div class="flex items-start gap-2 overflow-x-auto no-scrollbar py-0.5">
        {#each childrenMap[parent.slug] as child (child.id)}
          {@const childKey = child.slug || child.id}
          {@const on = activeSet.includes(childKey) || activeSet.includes(child.id)}
          <button
            type="button"
            onclick={() => filterByCuisine(childKey)}
            class="shrink-0 flex items-center gap-2 rounded-full border px-3 py-1.5 text-xs font-bold transition-all cursor-pointer {on
              ? 'border-emerald-500 bg-emerald-500 text-white shadow'
              : 'border-slate-200 bg-white text-slate-700 hover:border-emerald-400 dark:border-white/10 dark:bg-white/5 dark:text-slate-200'}"
          >
            {#if child.icon_url}
              <img src={child.icon_url} alt="" loading="lazy" class="h-5 w-5 rounded-full object-cover" />
            {/if}
            <span>{isBn && child.name_bn ? child.name_bn : child.name}</span>
            {#if child.children_count}<span class="opacity-70">›</span>{/if}
          </button>
        {/each}
      </div>
    </div>
  {/each}
</section>
