<script lang="ts">
  import { t, i18n, formatNumber } from "$lib/i18n/index.svelte.js";
  import { Card } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import * as Table from "$lib/components/ui/table/index.js";
  import {
    Plus,
    Edit3,
    RefreshCw,
    Trash2,
    Globe,
    Minus,
    Tag,
    ChevronRight,
    ChevronDown,
    FolderPlus,
  } from "lucide-svelte";

  import type { GlobalCategoryItem } from "../_lib/types.js";

  let {
    loading,
    failedIconIds = $bindable(),
    globalSearchQuery,
    globalStatusFilter,
    togglingId,
    sortingId,
    deletingId,
    filteredGlobalCategories,
    resetGlobalFilters,
    handleToggleGlobalStatus,
    handleQuickSortGlobal,
    openDeleteGlobalModal,
    openEditGlobalModal,
    openCreateSubGlobalModal,
  }: {
    loading: boolean;
    failedIconIds: Record<string, boolean>;
    globalSearchQuery: string;
    globalStatusFilter: string;
    togglingId: string | null;
    sortingId: string | null;
    deletingId: string | null;
    filteredGlobalCategories: GlobalCategoryItem[];
    resetGlobalFilters: () => void;
    handleToggleGlobalStatus: (cat: GlobalCategoryItem) => void;
    handleQuickSortGlobal: (cat: GlobalCategoryItem, delta: number) => void;
    openDeleteGlobalModal: (cat: GlobalCategoryItem) => void;
    openEditGlobalModal: (cat: GlobalCategoryItem) => void;
    openCreateSubGlobalModal: (cat: GlobalCategoryItem) => void;
  } = $props();

  let expandedIds = $state<Set<string>>(new Set());

  function toggleExpand(id: string) {
    const next = new Set(expandedIds);
    if (next.has(id)) {
      next.delete(id);
    } else {
      next.add(id);
    }
    expandedIds = next;
  }

  interface FlatRow {
    item: GlobalCategoryItem;
    depth: number;
    hasChildren: boolean;
    isExpanded: boolean;
  }

  function flattenTree(
    items: GlobalCategoryItem[],
    depth: number,
    expanded: Set<string>,
  ): FlatRow[] {
    const rows: FlatRow[] = [];
    for (const item of items) {
      const hasChildren = (item.children?.length ?? 0) > 0;
      const isExpanded = expanded.has(item.id);
      rows.push({ item, depth, hasChildren, isExpanded });
      if (hasChildren && isExpanded) {
        rows.push(...flattenTree(item.children!, depth + 1, expanded));
      }
    }
    return rows;
  }

  let flatRows = $derived(
    flattenTree(filteredGlobalCategories, 0, expandedIds),
  );

  const depthColors = [
    "border-l-violet-400",
    "border-l-blue-400",
    "border-l-teal-400",
    "border-l-amber-400",
    "border-l-pink-400",
  ];
</script>

<!-- Global Categories Table -->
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
            >আইকন ও নাম</Table.Head
          >
          <Table.Head
            class="font-bold text-slate-700 dark:text-slate-300 text-xs"
            >স্লাগ (Slug)</Table.Head
          >
          <Table.Head
            class="font-bold text-slate-700 dark:text-slate-300 text-xs"
            >সংযুক্ত স্টোর</Table.Head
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
        {:else if flatRows.length > 0}
          {#each flatRows as row (row.item.id)}
            {@const item = row.item}
            {@const indent = row.depth * 28}
            {@const borderColor = depthColors[row.depth % depthColors.length]}
            <Table.Row
              class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40 border-slate-100 dark:border-slate-800/80 transition-colors {row.depth > 0 ? `border-l-2 ${borderColor}` : ''}"
            >
              <!-- Icon + Name with tree indent -->
              <Table.Cell class="text-xs pl-4 py-3.5">
                <div class="flex items-center gap-2" style="padding-left: {indent}px">
                  <!-- Expand/Collapse toggle -->
                  {#if row.hasChildren}
                    <button
                      type="button"
                      onclick={() => toggleExpand(item.id)}
                      class="w-6 h-6 rounded-lg flex items-center justify-center text-slate-500 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 hover:text-[#5B4DFF] dark:hover:text-indigo-300 transition-colors cursor-pointer shrink-0"
                      aria-label={row.isExpanded ? "সংকুচিত করুন" : "প্রসারিত করুন"}
                    >
                      {#if row.isExpanded}
                        <ChevronDown class="w-4 h-4" />
                      {:else}
                        <ChevronRight class="w-4 h-4" />
                      {/if}
                    </button>
                  {:else}
                    <span class="w-6 shrink-0"></span>
                  {/if}

                  <!-- Icon -->
                  <div
                    class="w-9 h-9 rounded-xl bg-violet-50 dark:bg-violet-500/15 border border-violet-100 dark:border-violet-500/20 flex items-center justify-center shrink-0 overflow-hidden text-[#5B4DFF] dark:text-indigo-300 {row.depth > 0 ? 'w-8 h-8 rounded-lg' : ''}"
                  >
                    {#if item.icon_url && !failedIconIds[item.id]}
                      <img
                        src={item.icon_url}
                        alt={item.name}
                        class="w-full h-full object-cover"
                        onerror={() => {
                          failedIconIds = {
                            ...failedIconIds,
                            [item.id]: true,
                          };
                        }}
                      />
                    {:else}
                      <Tag class="w-3.5 h-3.5" />
                    {/if}
                  </div>

                  <!-- Name -->
                  <div class="min-w-0">
                    <div class="flex items-center gap-1.5">
                      <span
                        class="font-bold text-slate-900 dark:text-slate-100 line-clamp-1 {row.depth === 0 ? 'text-sm' : 'text-xs'}"
                      >
                        {i18n.locale === "bn" && item.name_bn
                          ? item.name_bn
                          : item.name}
                      </span>
                      {#if row.depth > 0}
                        <Badge
                          variant="outline"
                          class="text-[9px] font-bold px-1.5 py-0 h-4 bg-slate-50 dark:bg-slate-800 text-slate-500 dark:text-slate-400 border-slate-200 dark:border-slate-700"
                        >
                          লেভেল {row.depth + 1}
                        </Badge>
                      {/if}
                    </div>
                    {#if i18n.locale === "bn" && item.name_bn}
                      <div
                        class="text-[11px] text-slate-500 dark:text-slate-400 font-medium line-clamp-1"
                      >
                        {item.name}
                      </div>
                    {:else if i18n.locale === "en" && item.name_bn}
                      <div
                        class="text-[11px] text-slate-500 dark:text-slate-400 font-medium line-clamp-1"
                      >
                        {item.name_bn}
                      </div>
                    {/if}
                  </div>
                </div>
              </Table.Cell>

              <!-- Slug Badge -->
              <Table.Cell class="text-xs">
                <span
                  class="inline-flex items-center px-2.5 py-1 rounded-lg bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border border-slate-200/80 dark:border-slate-700 font-mono text-[11px] font-semibold"
                >
                  /{item.slug}
                </span>
              </Table.Cell>

              <!-- Linked Store Count -->
              <Table.Cell class="text-xs">
                {#if item.store_count > 0}
                  <Badge
                    variant="outline"
                    class="bg-blue-50/80 dark:bg-blue-500/15 text-blue-700 dark:text-blue-300 border-blue-200 dark:border-blue-500/30 text-[11px] font-bold"
                  >
                    {formatNumber(item.store_count)}টি স্টোর
                  </Badge>
                {:else}
                  <span
                    class="text-slate-400 dark:text-slate-500 text-[11px] font-medium"
                    >০টি স্টোর</span
                  >
                {/if}
              </Table.Cell>

              <!-- Inline Quick Sort Order +/- -->
              <Table.Cell class="text-xs text-center">
                <div
                  class="inline-flex items-center gap-1 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/80 dark:bg-slate-800/70 p-0.5"
                >
                  <button
                    type="button"
                    onclick={() => handleQuickSortGlobal(item, -1)}
                    disabled={item.sort_order <= 0 || sortingId === item.id}
                    aria-label="ক্রম কমান"
                    title="আগে দেখান (-1)"
                    class="w-6 h-6 rounded-lg flex items-center justify-center text-slate-600 dark:text-slate-300 hover:bg-white dark:hover:bg-slate-700 hover:text-[#5B4DFF] disabled:opacity-35 disabled:cursor-not-allowed transition-colors cursor-pointer"
                  >
                    <Minus class="w-3 h-3" />
                  </button>

                  <span
                    class="min-w-[2.25rem] text-center font-mono font-bold text-slate-700 dark:text-slate-200 text-xs"
                  >
                    {#if sortingId === item.id}
                      <RefreshCw
                        class="w-3 h-3 animate-spin mx-auto text-[#5B4DFF]"
                      />
                    {:else}
                      #{formatNumber(item.sort_order)}
                    {/if}
                  </span>

                  <button
                    type="button"
                    onclick={() => handleQuickSortGlobal(item, 1)}
                    disabled={sortingId === item.id}
                    aria-label="ক্রম বাড়ান"
                    title="পরে দেখান (+1)"
                    class="w-6 h-6 rounded-lg flex items-center justify-center text-slate-600 dark:text-slate-300 hover:bg-white dark:hover:bg-slate-700 hover:text-[#5B4DFF] disabled:opacity-35 disabled:cursor-not-allowed transition-colors cursor-pointer"
                  >
                    <Plus class="w-3 h-3" />
                  </button>
                </div>
              </Table.Cell>

              <!-- 1-Click Status Toggle -->
              <Table.Cell class="text-center">
                <button
                  type="button"
                  onclick={() => handleToggleGlobalStatus(item)}
                  disabled={togglingId === item.id}
                  class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-[11px] font-bold border transition-all cursor-pointer {item.is_active
                    ? 'bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-200 dark:border-emerald-500/30 hover:bg-emerald-100 dark:hover:bg-emerald-500/25'
                    : 'bg-rose-50 dark:bg-rose-500/15 text-rose-700 dark:text-rose-300 border-rose-200 dark:border-rose-500/30 hover:bg-rose-100 dark:hover:bg-rose-500/25'}"
                >
                  {#if togglingId === item.id}
                    <RefreshCw
                      class="w-3 h-3 animate-spin text-slate-600 dark:text-slate-300"
                    />
                  {:else}
                    <span
                      class="w-2 h-2 rounded-full {item.is_active
                        ? 'bg-emerald-500'
                        : 'bg-rose-500'}"
                    ></span>
                  {/if}
                  <span
                    >{item.is_active
                      ? t("admin_status_active")
                      : t("admin_status_disabled")}</span
                  >
                </button>
              </Table.Cell>

              <!-- Actions -->
              <Table.Cell class="text-right pr-4">
                <div class="inline-flex items-center gap-1.5">
                  <!-- Add Sub-category -->
                  <button
                    type="button"
                    onclick={() => openCreateSubGlobalModal(item)}
                    class="inline-flex items-center justify-center rounded-xl border border-slate-200 dark:border-slate-700 hover:border-violet-300 dark:hover:border-violet-500/50 bg-white dark:bg-slate-800 text-slate-500 dark:text-slate-400 hover:text-violet-600 dark:hover:text-violet-300 h-8 w-8 transition-colors shadow-2xs cursor-pointer"
                    title="সাব-ক্যাটাগরি যোগ করুন"
                  >
                    <FolderPlus class="w-3.5 h-3.5" />
                  </button>

                  <!-- Edit -->
                  <button
                    type="button"
                    onclick={() => openEditGlobalModal(item)}
                    class="inline-flex items-center justify-center rounded-xl border border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF] dark:hover:border-indigo-400 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:text-[#5B4DFF] dark:hover:text-indigo-300 h-8 px-2.5 text-xs font-semibold transition-colors shadow-2xs cursor-pointer"
                    title={t("admin_edit")}
                  >
                    <Edit3 class="w-3.5 h-3.5 mr-1" />
                    <span>{t("admin_edit")}</span>
                  </button>

                  <!-- Delete -->
                  <button
                    type="button"
                    onclick={() => openDeleteGlobalModal(item)}
                    disabled={deletingId === item.id}
                    class="inline-flex items-center justify-center rounded-xl border border-slate-200 dark:border-slate-700 hover:border-rose-300 dark:hover:border-rose-500/50 bg-white dark:bg-slate-800 text-slate-500 dark:text-slate-400 hover:text-rose-600 dark:hover:text-rose-400 h-8 w-8 transition-colors shadow-2xs cursor-pointer"
                    title={t("admin_delete")}
                  >
                    <Trash2
                      class="w-3.5 h-3.5 {deletingId === item.id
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
              <Globe
                class="w-8 h-8 text-slate-300 dark:text-slate-600 mx-auto mb-2"
              />
              <p class="font-bold text-slate-600 dark:text-slate-300 text-sm">
                কোনো গ্লোবাল ক্যাটাগরি পাওয়া যায়নি
              </p>
              {#if globalSearchQuery || globalStatusFilter !== "ALL"}
                <button
                  type="button"
                  onclick={resetGlobalFilters}
                  class="mt-3 text-xs font-bold text-[#5B4DFF] dark:text-indigo-400 hover:underline cursor-pointer"
                >
                  ফিল্টার রিসেট করুন
                </button>
              {/if}
            </Table.Cell>
          </Table.Row>
        {/if}
      </Table.Body>
    </Table.Root>
  </div>
</Card>
