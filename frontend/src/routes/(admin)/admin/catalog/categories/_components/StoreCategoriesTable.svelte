<script lang="ts">
  import { t, i18n, formatNumber } from "$lib/i18n/index.svelte.js";
  import { Card } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import * as Table from "$lib/components/ui/table/index.js";
  import { Layers, Plus, Edit3, RefreshCw, Store, Trash2, ChevronLeft, ChevronRight, Minus, ExternalLink, GitBranch } from "lucide-svelte";

  import type { CategoryItem, StoreItem } from '../_lib/types.js';

  interface Props {
    loading: boolean;
    categories: CategoryItem[];
    stores: StoreItem[];
    currentPage: number;
    pageSize: number;
    togglingId: string | null;
    sortingId: string | null;
    deletingId: string | null;
    getStoreName: (merchantId: string) => string;
    filteredCategories: CategoryItem[];
    totalPages: number;
    paginatedCategories: CategoryItem[];
    handleToggleStatus: (cat: CategoryItem) => void;
    handleQuickSortStore: (cat: CategoryItem, delta: number) => void;
    openDeleteStoreModal: (cat: CategoryItem) => void;
  }

  let { loading, categories, stores, currentPage = $bindable(), pageSize, togglingId, sortingId, deletingId, getStoreName, filteredCategories, totalPages, paginatedCategories, handleToggleStatus, handleQuickSortStore, openDeleteStoreModal }: Props = $props();

  const categoryById = $derived.by(() => {
    const map = new Map<string, CategoryItem>();
    for (const c of categories) {
      map.set(c.id, c);
    }
    return map;
  });

  function getCategoryHierarchy(cat: CategoryItem): { depth: number; parentPath: string } {
    const ancestors: string[] = [];
    const seen = new Set<string>([cat.id]);
    let curPid = cat.parent_id;
    let guard = 0;
    while (curPid && guard < 10) {
      if (seen.has(curPid)) break;
      seen.add(curPid);
      const parent = categoryById.get(curPid);
      if (!parent) break;
      ancestors.unshift(i18n.locale === "bn" && parent.name_bn ? parent.name_bn : parent.name);
      curPid = parent.parent_id;
      guard++;
    }
    return {
      depth: ancestors.length,
      parentPath: ancestors.join(" › ")
    };
  }

  const depthBorderColors = [
    "",
    "border-l-2 border-l-[#5B4DFF]/50",
    "border-l-2 border-l-emerald-500/60",
    "border-l-2 border-l-amber-500/60"
  ];
</script>

<!-- 3. Categories Table Card -->
<Card
  class="rounded-2xl border-slate-200/90 dark:border-slate-800 shadow-2xs bg-white dark:bg-slate-900 overflow-hidden"
>
  <div class="overflow-x-auto">
    <Table.Root>
      <Table.Header
        class="bg-slate-50/80 dark:bg-slate-800/60 border-b border-slate-200/80 dark:border-slate-800"
      >
        <Table.Row class="hover:bg-transparent">
          <Table.Head
            class="font-bold text-slate-700 dark:text-slate-300 text-xs py-3.5 pl-4"
            >{t("admin_col_cat_name")}</Table.Head
          >
          <Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs"
            >{t("admin_col_store")}</Table.Head
          >
          <Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs"
            >{t("admin_col_item_count")}</Table.Head
          >
          <Table.Head
            class="font-bold text-slate-700 dark:text-slate-300 text-xs text-center"
            >{t("admin_col_sort_order")}</Table.Head
          >
          <Table.Head
            class="font-bold text-slate-700 dark:text-slate-300 text-xs text-center"
            >{t("admin_col_live_status")}</Table.Head
          >
          <Table.Head
            class="font-bold text-slate-700 dark:text-slate-300 text-xs text-right pr-4"
            >{t("admin_col_action")}</Table.Head
          >
        </Table.Row>
      </Table.Header>

      <Table.Body>
        {#if loading}
          <Table.Row>
            <Table.Cell
              colspan={6}
              class="text-center py-16 text-slate-400 text-xs"
            >
              <RefreshCw
                class="w-6 h-6 animate-spin mx-auto mb-2 text-[#5B4DFF]"
              />
              <span class="font-medium">{t("loading")}</span>
            </Table.Cell>
          </Table.Row>
        {:else if paginatedCategories.length > 0}
          {#each paginatedCategories as cat (cat.id)}
            {@const hierarchy = getCategoryHierarchy(cat)}
            {@const indentPx = Math.min(hierarchy.depth, 3) * 22}
            {@const borderClass = depthBorderColors[Math.min(hierarchy.depth, depthBorderColors.length - 1)]}
            <Table.Row
              class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40 border-slate-100 dark:border-slate-800/80 transition-colors {borderClass}"
            >
              <!-- 1. Category Name, Tree Indent & Breadcrumb -->
              <Table.Cell class="text-xs pl-4 py-3.5">
                <div class="flex items-center gap-2.5" style="padding-left: {indentPx}px">
                  <div
                    class="{hierarchy.depth > 0 ? 'w-8 h-8 rounded-lg' : 'w-9 h-9 rounded-xl'} bg-violet-50 dark:bg-violet-500/15 text-[#5B4DFF] dark:text-indigo-300 border border-violet-100 dark:border-violet-500/20 flex items-center justify-center shrink-0 font-bold"
                  >
                    {#if hierarchy.depth > 0}
                      <GitBranch class="w-3.5 h-3.5" />
                    {:else}
                      <Layers class="w-4 h-4" />
                    {/if}
                  </div>
                  <div class="min-w-0">
                    <div class="flex items-center gap-1.5 flex-wrap">
                      <span
                        class="font-bold text-slate-900 dark:text-slate-100 {hierarchy.depth > 0 ? 'text-xs' : 'text-sm'} line-clamp-1"
                      >
                        {i18n.locale === "bn" && cat.name_bn
                          ? cat.name_bn
                          : cat.name}
                      </span>
                      {#if hierarchy.depth > 0}
                        <span
                          class="inline-flex items-center px-1.5 py-0.5 rounded-md text-[10px] font-bold bg-indigo-50 dark:bg-indigo-500/15 text-indigo-700 dark:text-indigo-300 border border-indigo-200/70 dark:border-indigo-500/30 shrink-0"
                        >
                          Level {hierarchy.depth + 1}
                        </span>
                      {/if}
                    </div>
                    {#if hierarchy.parentPath}
                      <div class="text-[10px] text-indigo-600/90 dark:text-indigo-400 font-semibold line-clamp-1 mt-0.5">
                        {hierarchy.parentPath} › {i18n.locale === "bn" && cat.name_bn ? cat.name_bn : cat.name}
                      </div>
                    {/if}
                    {#if i18n.locale === "bn" && cat.name_bn}
                      <div
                        class="text-[11px] text-slate-500 dark:text-slate-400 font-medium line-clamp-1"
                      >
                        {cat.name}
                      </div>
                    {:else if i18n.locale === "en" && cat.name_bn}
                      <div
                        class="text-[11px] text-slate-500 dark:text-slate-400 font-medium line-clamp-1"
                      >
                        {cat.name_bn}
                      </div>
                    {/if}
                  </div>
                </div>
              </Table.Cell>

              <!-- 2. Store / Merchant (Clickable Link to /admin/stores) -->
              <Table.Cell class="text-xs">
                <a
                  href="/admin/stores"
                  class="group inline-flex items-center gap-1.5 font-bold text-slate-800 dark:text-slate-200 hover:text-[#5B4DFF] dark:hover:text-indigo-400 transition-colors max-w-[220px]"
                >
                  <Store
                    class="w-3.5 h-3.5 text-slate-400 group-hover:text-[#5B4DFF] dark:group-hover:text-indigo-400 shrink-0"
                  />
                  <span class="truncate">
                    {cat.merchant?.business_name ||
                      getStoreName(cat.merchant_id)}
                  </span>
                  <ExternalLink
                    class="w-3 h-3 opacity-0 group-hover:opacity-100 transition-opacity shrink-0"
                  />
                </a>
                <div
                  class="text-[10px] text-slate-400 dark:text-slate-500 font-mono mt-0.5"
                >
                  ID: {cat.merchant_id.substring(0, 8)}...
                </div>
              </Table.Cell>

              <!-- 3. Included Products Count -->
              <Table.Cell class="text-xs">
                {#if cat.products && cat.products.length > 0}
                  <Badge
                    variant="outline"
                    class="bg-indigo-50/80 dark:bg-indigo-500/15 text-indigo-700 dark:text-indigo-300 border-indigo-200 dark:border-indigo-500/30 text-[11px] font-bold"
                  >
                    {t("admin_cat_prod_count", {
                      count: formatNumber(cat.products.length),
                    })}
                  </Badge>
                {:else}
                  <Badge
                    variant="outline"
                    class="bg-amber-50/70 dark:bg-amber-500/10 text-amber-700 dark:text-amber-300 border-amber-200/80 dark:border-amber-500/30 text-[11px] font-semibold"
                  >
                    {t("admin_cat_no_prods")}
                  </Badge>
                {/if}
              </Table.Cell>

              <!-- 4. Inline Quick Sort Order +/- -->
              <Table.Cell class="text-xs text-center">
                <div
                  class="inline-flex items-center gap-1 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/80 dark:bg-slate-800/70 p-0.5"
                >
                  <button
                    type="button"
                    onclick={() => handleQuickSortStore(cat, -1)}
                    disabled={cat.sort_order <= 0 || sortingId === cat.id}
                    aria-label="Move up"
                    title="Show earlier (-1)"
                    class="w-6 h-6 rounded-lg flex items-center justify-center text-slate-600 dark:text-slate-300 hover:bg-white dark:hover:bg-slate-700 hover:text-[#5B4DFF] disabled:opacity-35 disabled:cursor-not-allowed transition-colors cursor-pointer"
                  >
                    <Minus class="w-3 h-3" />
                  </button>

                  <span
                    class="min-w-[2.25rem] text-center font-mono font-bold text-slate-700 dark:text-slate-200 text-xs"
                  >
                    {#if sortingId === cat.id}
                      <RefreshCw
                        class="w-3 h-3 animate-spin mx-auto text-[#5B4DFF]"
                      />
                    {:else}
                      #{formatNumber(cat.sort_order)}
                    {/if}
                  </span>

                  <button
                    type="button"
                    onclick={() => handleQuickSortStore(cat, 1)}
                    disabled={sortingId === cat.id}
                    aria-label="Move down"
                    title="Show later (+1)"
                    class="w-6 h-6 rounded-lg flex items-center justify-center text-slate-600 dark:text-slate-300 hover:bg-white dark:hover:bg-slate-700 hover:text-[#5B4DFF] disabled:opacity-35 disabled:cursor-not-allowed transition-colors cursor-pointer"
                  >
                    <Plus class="w-3 h-3" />
                  </button>
                </div>
              </Table.Cell>

              <!-- 5. Instant 1-Click Status Toggle -->
              <Table.Cell class="text-center">
                <button
                  type="button"
                  onclick={() => handleToggleStatus(cat)}
                  disabled={togglingId === cat.id}
                  class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-[11px] font-bold border transition-all cursor-pointer {cat.is_active
                    ? 'bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-200 dark:border-emerald-500/30 hover:bg-emerald-100 dark:hover:bg-emerald-500/25'
                    : 'bg-rose-50 dark:bg-rose-500/15 text-rose-700 dark:text-rose-300 border-rose-200 dark:border-rose-500/30 hover:bg-rose-100 dark:hover:bg-rose-500/25'}"
                >
                  {#if togglingId === cat.id}
                    <RefreshCw
                      class="w-3 h-3 animate-spin text-slate-600 dark:text-slate-300"
                    />
                  {:else}
                    <span
                      class="w-2 h-2 rounded-full {cat.is_active
                        ? 'bg-emerald-500'
                        : 'bg-rose-500'}"
                    ></span>
                  {/if}
                  <span
                    >{cat.is_active
                      ? t("admin_status_active")
                      : t("admin_status_disabled")}</span
                  >
                </button>
              </Table.Cell>

              <!-- 6. Actions (+ Subcategory, Edit & Delete) -->
              <Table.Cell class="text-right pr-4">
                <div class="inline-flex items-center gap-1.5">
                  <a
                    href="/admin/catalog/categories/create?parent={cat.id}"
                    class="inline-flex items-center justify-center rounded-xl border border-indigo-200/80 dark:border-indigo-500/30 bg-indigo-50/70 dark:bg-indigo-500/15 text-indigo-700 dark:text-indigo-300 hover:bg-indigo-100 dark:hover:bg-indigo-500/25 h-8 px-2.5 text-xs font-semibold transition-colors shadow-2xs"
                    title="Add Subcategory"
                  >
                    <Plus class="w-3.5 h-3.5 mr-1" />
                    <span>Subcategory</span>
                  </a>

                  <a
                    href="/admin/catalog/categories/{cat.id}/edit"
                    class="inline-flex items-center justify-center rounded-xl border border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF] dark:hover:border-indigo-400 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:text-[#5B4DFF] dark:hover:text-indigo-300 h-8 px-2.5 text-xs font-semibold transition-colors shadow-2xs"
                    title={t("admin_edit")}
                  >
                    <Edit3 class="w-3.5 h-3.5 mr-1" />
                    <span>{t("admin_edit")}</span>
                  </a>

                  <button
                    type="button"
                    onclick={() => openDeleteStoreModal(cat)}
                    disabled={deletingId === cat.id}
                    class="inline-flex items-center justify-center rounded-xl border border-slate-200 dark:border-slate-700 hover:border-rose-300 dark:hover:border-rose-500/50 bg-white dark:bg-slate-800 text-slate-500 dark:text-slate-400 hover:text-rose-600 dark:hover:text-rose-400 h-8 w-8 transition-colors shadow-2xs cursor-pointer"
                    title={t("admin_delete")}
                  >
                    <Trash2
                      class="w-3.5 h-3.5 {deletingId === cat.id
                        ? 'animate-spin text-rose-500'
                        : ''}"
                    />
                  </button>
                </div>
              </Table.Cell>
            </Table.Row>
          {/each}
        {:else}
          <Table.Row>
            <Table.Cell
              colspan={6}
              class="text-center py-16 text-slate-400 text-xs"
            >
              <Layers
                class="w-8 h-8 text-slate-300 dark:text-slate-600 mx-auto mb-2"
              />
              <p class="font-bold text-slate-600 dark:text-slate-300 text-sm">
                {t("admin_no_cats_found")}
              </p>
              <p class="text-slate-400 dark:text-slate-500 mt-1">
                {t("admin_change_filter_retry")}
              </p>
            </Table.Cell>
          </Table.Row>
        {/if}
      </Table.Body>
    </Table.Root>
  </div>

  <!-- 4. Table Pagination Footer -->
  {#if filteredCategories.length > 0}
    <div
      class="p-3.5 sm:p-4 border-t border-slate-100 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-900/70 flex flex-col sm:flex-row items-center justify-between gap-3 text-xs text-slate-600 dark:text-slate-400"
    >
      <div>
        <span
          >{t("admin_pagination_showing", {
            total: formatNumber(filteredCategories.length),
            from: formatNumber((currentPage - 1) * pageSize + 1),
            to: formatNumber(
              Math.min(currentPage * pageSize, filteredCategories.length),
            ),
          })}</span
        >
      </div>

      <div class="flex items-center gap-2">
        <Button
          variant="outline"
          size="sm"
          class="h-8 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 cursor-pointer"
          disabled={currentPage <= 1}
          onclick={() => (currentPage = Math.max(1, currentPage - 1))}
        >
          <ChevronLeft class="w-3.5 h-3.5 mr-1" />
          <span>{t("admin_prev")}</span>
        </Button>

        <span class="px-2 font-bold text-slate-700 dark:text-slate-200">
          {t("admin_page_of", {
            current: formatNumber(currentPage),
            total: formatNumber(totalPages),
          })}
        </span>

        <Button
          variant="outline"
          size="sm"
          class="h-8 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 cursor-pointer"
          disabled={currentPage >= totalPages}
          onclick={() =>
            (currentPage = Math.min(totalPages, currentPage + 1))}
        >
          <span>{t("admin_next")}</span>
          <ChevronRight class="w-3.5 h-3.5 ml-1" />
        </Button>
      </div>
    </div>
  {/if}
</Card>
