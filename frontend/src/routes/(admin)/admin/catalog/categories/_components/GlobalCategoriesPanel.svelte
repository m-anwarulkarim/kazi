<script lang="ts">
  import { onMount } from "svelte";
  import { goto } from "$app/navigation";
  import { api } from "$lib/api";
  import { i18n, t } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import { Ban, CheckCircle2, FolderTree, Store, Lock, Globe, Layers } from "lucide-svelte";
  import * as AlertDialog from "$lib/components/ui/alert-dialog/index.js";
  import * as Tabs from "$lib/components/ui/tabs/index.js";
  import CategoryKpiCards from "$lib/components/admin/category-tree/category-kpi-cards.svelte";
  import CategoryToolbar from "$lib/components/admin/category-tree/category-toolbar.svelte";
  import CategoryTreeTable from "$lib/components/admin/category-tree/category-tree-table.svelte";
  import type { KpiItem, StatusFilter } from "$lib/components/admin/category-tree/types";
  import { collectParentIds, countNodes, filterTree, moveWithinSiblings } from "$lib/utils/category-tree";
  import type { GlobalCategoryItem } from "../_lib/types";

  /**
   * The "Global" tab: the master category tree that stores are listed under. Any number of levels.
   * Create, Add Subcategory, and Edit navigate to dedicated pages under /admin/catalog/categories/global/.
   */
  let { total = $bindable(0) }: { total?: number } = $props();

  const isBn = $derived(i18n.isBangla);

  interface AdminServiceOption {
    id: string;
    slug: string;
    name: string;
  }
  interface AdminVerticalOption {
    id: string;
    slug: string;
    name: string;
    services: AdminServiceOption[];
  }

  let verticalsTree = $state<AdminVerticalOption[]>([]);

  let items = $state<GlobalCategoryItem[]>([]);
  let loading = $state(true);
  let busyId = $state<string | null>(null);
  let search = $state("");
  let status = $state<StatusFilter>("all");
  /** "all" or a vertical UUID / legacy vertical slug */
  let vertical = $state("all");
  let expanded = $state(new Set<string>());

  // delete confirmation
  let deleteTarget = $state<GlobalCategoryItem | null>(null);
  let deleting = $state(false);

  function mapVerticalSlugToLegacy(slug: string): string {
    if (slug.includes("grocery") || slug.includes("retail")) return "grocery_mart";
    if (slug.includes("pharmacy") || slug.includes("health")) return "pharmacy";
    return "food";
  }

  async function loadVerticalsTree() {
    try {
      const res = await api.get<AdminVerticalOption[]>("/admin/verticals-tree");
      if (res.success && Array.isArray(res.data)) {
        verticalsTree = res.data;
      }
    } catch {
      // non-blocking
    }
  }

  async function load() {
    loading = true;
    try {
      const res = await api.get<GlobalCategoryItem[]>("/admin/catalog/global-categories");
      if (res.success && Array.isArray(res.data)) items = res.data;
      else toast.error(res.error || (t('ui_could_not_load_categories')));
    } catch {
      toast.error(t('ui_could_not_load_categories'));
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    void loadVerticalsTree();
    void load();
  });

  /** the real node (the table works on filtered copies) */
  function findNode(id: string, list: GlobalCategoryItem[] = items): GlobalCategoryItem | undefined {
    for (const n of list) {
      if (n.id === id) return n;
      const hit = findNode(id, n.children ?? []);
      if (hit) return hit;
    }
    return undefined;
  }

  function matchesVerticalTab(n: GlobalCategoryItem, tabKey: string): boolean {
    if (tabKey === "all") return true;
    if (n.vertical_id && n.vertical_id === tabKey) return true;
    const matchedV = verticalsTree.find((v) => v.id === tabKey);
    if (matchedV) {
      return (n.vertical || "food") === mapVerticalSlugToLegacy(matchedV.slug);
    }
    return (n.vertical || "food") === tabKey;
  }

  const query = $derived(search.trim().toLowerCase());
  const visible = $derived(
    filterTree(items, (n) => {
      if (!matchesVerticalTab(n, vertical)) return false;
      if (status === "active" && !n.is_active) return false;
      if (status === "inactive" && n.is_active) return false;
      if (!query) return true;
      return n.name.toLowerCase().includes(query) || (n.name_bn || "").toLowerCase().includes(query) || (n.slug || "").toLowerCase().includes(query);
    }),
  );

  const inScope = (n: GlobalCategoryItem) => matchesVerticalTab(n, vertical);
  const totalCount = $derived(countNodes(items, inScope));
  const activeCount = $derived(countNodes(items, (n) => inScope(n) && n.is_active));
  const inactiveCount = $derived(countNodes(items, (n) => inScope(n) && !n.is_active));

  function sumStores(list: GlobalCategoryItem[]): number {
    let sum = 0;
    for (const n of list) {
      if (inScope(n)) sum += n.store_count || 0;
      sum += sumStores(n.children ?? []);
    }
    return sum;
  }
  const linkedStores = $derived(sumStores(items));

  $effect(() => {
    total = countNodes(items);
  });

  const kpis = $derived<KpiItem[]>([
    { key: "all", label: t('ui_total_categories'), value: totalCount, tone: "slate", icon: FolderTree, onclick: () => (status = "all"), active: status === "all" },
    { key: "active", label: t('active'), value: activeCount, tone: "emerald", icon: CheckCircle2, onclick: () => (status = "active"), active: status === "active" },
    { key: "inactive", label: t('inactive'), value: inactiveCount, tone: "rose", icon: Ban, onclick: () => (status = "inactive"), active: status === "inactive" },
    { key: "stores", label: t('ui_linked_stores'), value: linkedStores, tone: "sky", icon: Store },
  ]);

  function openCreateSubcategory(parent: GlobalCategoryItem) {
    void goto(`/admin/catalog/categories/global/new?parent_id=${encodeURIComponent(parent.id)}`);
  }

  function openEditCategory(node: GlobalCategoryItem) {
    void goto(`/admin/catalog/categories/global/${encodeURIComponent(node.id)}/edit`);
  }

  async function toggle(node: GlobalCategoryItem) {
    const real = findNode(node.id);
    if (!real) return;
    const before = real.is_active;
    real.is_active = !before;
    busyId = node.id;
    try {
      const res = await api.put(`/admin/catalog/global-categories/${node.id}/status`, {});
      if (!res.success) {
        real.is_active = before;
        toast.error(res.error || (t('ui_could_not_change_status')));
      }
    } catch {
      real.is_active = before;
      toast.error(t('ui_could_not_change_status'));
    } finally {
      busyId = null;
    }
  }

  /** the items that share a parent with `node` (top level: same vertical) */
  function siblingsOf(node: GlobalCategoryItem): GlobalCategoryItem[] {
    const real = findNode(node.id);
    if (!real) return [];
    if (real.parent_id) return findNode(real.parent_id)?.children ?? [];
    return items.filter((n) => (n.vertical || "food") === (real.vertical || "food"));
  }

  async function move(node: GlobalCategoryItem, delta: -1 | 1) {
    const order = moveWithinSiblings(siblingsOf(node), node.id, delta);
    if (!order) return;
    busyId = node.id;
    try {
      const res = await api.put("/admin/catalog/global-categories/reorder", { items: order });
      if (!res.success) toast.error(res.error || (t('ui_could_not_reorder')));
      else await load();
    } catch {
      toast.error(t('ui_could_not_reorder'));
    } finally {
      busyId = null;
    }
  }

  const deleteChildren = $derived(deleteTarget ? (findNode(deleteTarget.id)?.children?.length ?? 0) : 0);

  async function confirmDelete() {
    if (!deleteTarget) return;
    deleting = true;
    try {
      const res = await api.delete(`/admin/catalog/global-categories/${deleteTarget.id}`);
      if (!res.success) {
        toast.error(res.error || (t('ui_could_not_delete')));
        return;
      }
      toast.success(t('ui_category_deleted'));
      deleteTarget = null;
      await load();
    } catch {
      toast.error(t('ui_could_not_delete'));
    } finally {
      deleting = false;
    }
  }
</script>

<div class="space-y-5">
  <!-- Live Vertical filter tabs (from GET /admin/verticals-tree) -->
  <Tabs.Root value={vertical} onValueChange={(v) => (vertical = v)}>
    <Tabs.List class="flex flex-wrap h-auto gap-1">
      <Tabs.Trigger value="all">All Verticals</Tabs.Trigger>
      {#each verticalsTree as v (v.id)}
        <Tabs.Trigger value={v.id}>{v.name}</Tabs.Trigger>
      {/each}
    </Tabs.List>
  </Tabs.Root>

  <CategoryKpiCards items={kpis} />

  <CategoryToolbar
    bind:search
    bind:status
    {loading}
    {isBn}
    onrefresh={load}
    onexpandall={() => (expanded = collectParentIds(items))}
    oncollapseall={() => (expanded = new Set())}
  />

  <CategoryTreeTable
    nodes={visible}
    {loading}
    bind:expanded
    forceOpen={query.length > 0}
    {busyId}
    canReorder={query.length === 0 && status === "all"}
    {isBn}
    metaHeader="Scope & Auto-Sync"
    onadd={openCreateSubcategory}
    onedit={openEditCategory}
    ondelete={(n) => (deleteTarget = n)}
    ontoggle={toggle}
    onmove={move}
    emptyText={query || status !== "all" ? (t('ui_no_categories_match_the_filters')) : t('ui_no_categories_yet_use_the_button_above_to_')}
  >
    {#snippet meta(node)}
      <div class="flex flex-wrap items-center gap-1.5">
        <span class="inline-flex items-center gap-1 rounded-md bg-slate-100 dark:bg-slate-800 px-1.5 py-0.5 text-[10px] font-bold text-slate-700 dark:text-slate-300">
          <Globe class="size-2.5" aria-hidden="true" />
          {node.country_code || (node.country_id ? "Country" : "Global")}
        </span>
        {#if node.vertical_name || node.service_name}
          <span class="inline-flex items-center gap-1 rounded-md bg-indigo-50 dark:bg-indigo-950/60 px-1.5 py-0.5 text-[10px] font-bold text-indigo-700 dark:text-indigo-300">
            <Layers class="size-2.5" aria-hidden="true" />
            {node.service_name || node.vertical_name}
          </span>
        {/if}
        {#if node.allow_merchant_subcategories === false}
          <span class="inline-flex items-center gap-1 rounded-md bg-rose-50 dark:bg-rose-950/50 px-1.5 py-0.5 text-[10px] font-bold text-rose-700 dark:text-rose-300">
            <Lock class="size-2.5" aria-hidden="true" />
            No Sub-cats
          </span>
        {:else}
          <span class="inline-flex items-center gap-1 rounded-md bg-emerald-50 dark:bg-emerald-950/50 px-1.5 py-0.5 text-[10px] font-bold text-emerald-700 dark:text-emerald-300">
            Sub-cats Allowed
          </span>
        {/if}
        {#if node.is_locked_by_admin !== false}
          <span class="inline-flex items-center gap-0.5 rounded-md bg-amber-50 dark:bg-amber-950/50 px-1.5 py-0.5 text-[10px] font-bold text-amber-700 dark:text-amber-300" title="Locked from merchant rename/delete">
            <Lock class="size-2.5" aria-hidden="true" />
            Locked
          </span>
        {/if}
        <span class="inline-flex items-center gap-1 text-[11px] font-bold text-muted-foreground">
          <Store class="size-3" aria-hidden="true" />
          {node.store_count ?? 0}
        </span>
      </div>
    {/snippet}
  </CategoryTreeTable>
</div>

<AlertDialog.Root open={deleteTarget !== null} onOpenChange={(o) => { if (!o && !deleting) deleteTarget = null; }}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>{t('ui_delete_this_category')}</AlertDialog.Title>
      <AlertDialog.Description>
        <span class="font-bold">{deleteTarget?.name}</span>
        {t('ui_will_be_removed_for_good')}
        {#if deleteChildren > 0}
          {t('ui_its_sub_categories_are_not_deleted_they_mo', { p0: deleteChildren })}
        {/if}
        {#if (deleteTarget?.store_count ?? 0) > 0}
          {` ${deleteTarget?.store_count} stores will be unlinked from it.`}
        {/if}
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel disabled={deleting}>{t('p4_cancel')}</AlertDialog.Cancel>
      <AlertDialog.Action onclick={confirmDelete} disabled={deleting} class="bg-destructive text-white hover:bg-destructive/90">
        {deleting ? (t('deleting')) : t('ui_delete_2')}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
