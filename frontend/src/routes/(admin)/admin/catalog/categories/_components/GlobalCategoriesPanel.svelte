<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n, t } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import { Ban, CheckCircle2, FolderTree, Store, Lock, Globe, Layers } from "lucide-svelte";
  import * as AlertDialog from "$lib/components/ui/alert-dialog/index.js";
  import * as Tabs from "$lib/components/ui/tabs/index.js";
  import * as Select from "$lib/components/ui/select/index.js";
  import * as Field from "$lib/components/ui/field/index.js";
  import { Switch } from "$lib/components/ui/switch/index.js";
  import CategoryKpiCards from "$lib/components/admin/category-tree/category-kpi-cards.svelte";
  import CategoryToolbar from "$lib/components/admin/category-tree/category-toolbar.svelte";
  import CategoryTreeTable from "$lib/components/admin/category-tree/category-tree-table.svelte";
  import CategoryFormDialog from "$lib/components/admin/category-tree/category-form-dialog.svelte";
  import { CATEGORY_FIELD_IDS, CATEGORY_FIELD_ORDER, categoryFormSchema } from "$lib/components/admin/category-tree/schema";
  import { emptyCategoryForm, type CategoryFormValues, type KpiItem, type ParentOption, type StatusFilter } from "$lib/components/admin/category-tree/types";
  import { collectParentIds, countNodes, descendantIds, filterTree, moveWithinSiblings, pathLabels } from "$lib/utils/category-tree";
  import { firstInvalid, parseForm, type FormErrors } from "$lib/validation/zod-form";
  import type { GlobalCategoryItem } from "../_lib/types";
  import { country } from "$lib/stores/country.svelte";

  /**
   * The "Global" tab: the master category tree that stores are listed under. Any number of levels.
   * Editing keeps every field the form does not show (colour, cover, description, featured, suggestions),
   * and reordering uses the dedicated reorder call, so neither can wipe data or detach a sub-category.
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

  // create / edit dialog
  let dialogOpen = $state(false);
  let mode = $state<"create" | "edit">("create");
  let editing = $state<GlobalCategoryItem | null>(null);
  let values = $state<CategoryFormValues>(emptyCategoryForm());
  let formVertical = $state("food");
  let formVerticalId = $state("");
  let formServiceId = $state("");
  let formAllowSubs = $state(true);
  let formLockedByAdmin = $state(true);
  /** "global" = visible in every country; "country" requires formCountryId to be set. */
  let formScope = $state<"global" | "country">("global");
  let formCountryId = $state("");
  let errors = $state<FormErrors>({});
  let saving = $state(false);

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

  // ── parent picker: every category except the one being edited and everything under it ──
  const parentOptions = $derived.by<ParentOption[]>(() => {
    const blocked = descendantIds(editing ? findNode(editing.id) : undefined);
    const labels = pathLabels(items, (n) => n.name);
    const out: ParentOption[] = [];
    const walk = (list: GlobalCategoryItem[]) => {
      for (const n of list) {
        if (blocked.has(n.id)) continue;
        out.push({ id: n.id, label: labels.get(n.id) ?? n.name });
        walk(n.children ?? []);
      }
    };
    walk(items);
    return out;
  });

  const parentNode = $derived(values.parent_id ? findNode(values.parent_id) : undefined);
  const selectedVerticalObj = $derived(verticalsTree.find((v) => v.id === (parentNode?.vertical_id || formVerticalId)) ?? null);
  const availableServices = $derived(selectedVerticalObj?.services ?? []);
  const effectiveVertical = $derived(
    parentNode?.vertical || (selectedVerticalObj ? mapVerticalSlugToLegacy(selectedVerticalObj.slug) : formVertical)
  );

  function nextOrder(parent?: GlobalCategoryItem): number {
    const siblings = parent ? (parent.children ?? []) : items.filter((n) => matchesVerticalTab(n, vertical));
    return siblings.reduce((max, s) => Math.max(max, s.sort_order ?? 0), 0) + 1;
  }

  /** open the form; with a parent it creates a sub-category under it, at any depth */
  export function openCreate(parent?: GlobalCategoryItem) {
    const real = parent ? findNode(parent.id) : undefined;
    mode = "create";
    editing = null;
    errors = {};
    values = { ...emptyCategoryForm(), parent_id: real?.id ?? "", sort_order: nextOrder(real) };
    formVerticalId = real?.vertical_id || (vertical !== "all" && verticalsTree.some((v) => v.id === vertical) ? vertical : (verticalsTree[0]?.id ?? ""));
    formServiceId = real?.service_id || "";
    formVertical = real?.vertical || (selectedVerticalObj ? mapVerticalSlugToLegacy(selectedVerticalObj.slug) : "food");
    formAllowSubs = real?.allow_merchant_subcategories ?? true;
    formLockedByAdmin = real?.is_locked_by_admin ?? true;
    // Default to the admin's active country so a category never saves with an ambiguous scope
    // while browsing "All Countries"; the admin can still switch to Global explicitly below.
    if (!country.isGlobalView && country.current) {
      formScope = "country";
      formCountryId = country.current.id;
    } else {
      formScope = "global";
      formCountryId = "";
    }
    dialogOpen = true;
  }

  function openEdit(node: GlobalCategoryItem) {
    const real = findNode(node.id) ?? node;
    mode = "edit";
    editing = real;
    errors = {};
    values = {
      name: real.name,
      name_bn: real.name_bn || "",
      slug: real.slug || "",
      icon_url: real.icon_url || "",
      parent_id: real.parent_id || "",
      sort_order: real.sort_order ?? 0,
      is_active: real.is_active,
    };
    formVertical = real.vertical || "food";
    formVerticalId = real.vertical_id || "";
    formServiceId = real.service_id || "";
    formAllowSubs = real.allow_merchant_subcategories ?? true;
    formLockedByAdmin = real.is_locked_by_admin ?? true;
    if (real.country_id) {
      formScope = "country";
      formCountryId = real.country_id;
    } else {
      formScope = "global";
      formCountryId = "";
    }
    dialogOpen = true;
  }

  async function save() {
    const parsed = parseForm(categoryFormSchema(isBn), { ...values, sort_order: Number(values.sort_order) });
    errors = parsed.errors;
    if (!parsed.ok) {
      const first = firstInvalid([...CATEGORY_FIELD_ORDER], parsed.errors);
      if (first) document.getElementById(CATEGORY_FIELD_IDS[first])?.focus();
      return;
    }
    if (formScope === "country" && !formCountryId) {
      toast.error(t('ui_pick_a_country_or_choose_global') || "Pick a country, or choose Global.");
      return;
    }
    const d = parsed.data;
    const effectiveVertId = parentNode?.vertical_id || formVerticalId || null;
    const effectiveSvcId = parentNode?.service_id || formServiceId || null;
    const payload = {
      // everything the form does not show is sent back as it was, so editing can never wipe it
      cover_url: editing?.cover_url ?? "",
      description: editing?.description ?? "",
      description_bn: editing?.description_bn ?? "",
      color_hex: editing?.color_hex ?? "",
      is_featured: editing?.is_featured ?? false,
      name: d.name,
      name_bn: d.name_bn,
      slug: d.slug,
      icon_url: d.icon_url,
      sort_order: d.sort_order,
      is_active: d.is_active,
      parent_id: d.parent_id || null,
      vertical: effectiveVertical,
      vertical_id: effectiveVertId,
      service_id: effectiveSvcId,
      allow_merchant_subcategories: formAllowSubs,
      is_locked_by_admin: formLockedByAdmin,
      scope: formScope,
      country_id: formScope === "country" ? formCountryId : null,
    };

    saving = true;
    try {
      const res =
        mode === "create"
          ? await api.post<GlobalCategoryItem>("/admin/catalog/global-categories", payload)
          : await api.put<GlobalCategoryItem>(`/admin/catalog/global-categories/${editing!.id}`, payload);
      if (!res.success) {
        toast.error(res.error || res.message || (t('ui_could_not_save')));
        return;
      }
      if (d.parent_id) expanded = new Set([...expanded, d.parent_id]);
      toast.success(mode === "create" ? (t('ui_category_created')) : t('ui_category_updated'));
      dialogOpen = false;
      await load();
    } catch (e) {
      toast.error(e instanceof Error && e.message ? e.message : t('ui_could_not_save'));
    } finally {
      saving = false;
    }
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
      const res = await api.put("/admin/cuisines/reorder", { items: order });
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

  const verticalLabel = $derived(selectedVerticalObj?.name ?? "Select Vertical");
  const serviceLabel = $derived(
    formServiceId
      ? (availableServices.find((s) => s.id === formServiceId)?.name ?? "All services in vertical")
      : "All services in vertical"
  );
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
    onadd={openCreate}
    onedit={openEdit}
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

<CategoryFormDialog
  bind:open={dialogOpen}
  {mode}
  bind:values
  {errors}
  {parentOptions}
  {saving}
  {isBn}
  entityLabel="Master Category"
  onsubmit={save}
>
  {#snippet extra()}
    <Field.Field>
      <Field.Label for="cat-vertical">Vertical (Auto-Sync Target)</Field.Label>
      <Select.Root
        type="single"
        value={parentNode?.vertical_id || formVerticalId}
        disabled={!!values.parent_id}
        onValueChange={(v) => {
          formVerticalId = v;
          formServiceId = "";
          const found = verticalsTree.find((x) => x.id === v);
          if (found) formVertical = mapVerticalSlugToLegacy(found.slug);
        }}
      >
        <Select.Trigger id="cat-vertical" class="w-full">{verticalLabel}</Select.Trigger>
        <Select.Content>
          {#each verticalsTree as v (v.id)}
            <Select.Item value={v.id} label={v.name}>{v.name}</Select.Item>
          {/each}
        </Select.Content>
      </Select.Root>
      {#if values.parent_id}
        <Field.Description>{t('ui_a_sub_category_always_stays_in_its_parent_')}</Field.Description>
      {/if}
    </Field.Field>

    {#if availableServices.length > 0}
      <Field.Field>
        <Field.Label for="cat-service">Specific Service (Optional)</Field.Label>
        <Select.Root
          type="single"
          value={parentNode?.service_id || formServiceId || "__all__"}
          disabled={!!values.parent_id}
          onValueChange={(v) => (formServiceId = v === "__all__" ? "" : v)}
        >
          <Select.Trigger id="cat-service" class="w-full">{serviceLabel}</Select.Trigger>
          <Select.Content>
            <Select.Item value="__all__" label="All services in vertical">All services in vertical</Select.Item>
            {#each availableServices as s (s.id)}
              <Select.Item value={s.id} label={s.name}>{s.name}</Select.Item>
            {/each}
          </Select.Content>
        </Select.Root>
        <Field.Description>
          Leave as "All services in vertical" to sync to every store in this vertical, or target a single service (e.g. Grocery, Pharmacy).
        </Field.Description>
      </Field.Field>
    {/if}

    <Field.Field>
      <Field.Label for="cat-scope">Country Scope</Field.Label>
      <Select.Root
        type="single"
        value={formScope}
        onValueChange={(v) => {
          formScope = v as "global" | "country";
          if (formScope === "global") formCountryId = "";
          else if (!formCountryId && country.current) formCountryId = country.current.id;
        }}
      >
        <Select.Trigger id="cat-scope" class="w-full">
          {formScope === "global" ? "All Countries (Global)" : (country.countries.find((c) => c.id === formCountryId)?.name ?? "Pick a country")}
        </Select.Trigger>
        <Select.Content>
          <Select.Item value="global" label="All Countries (Global)">All Countries (Global)</Select.Item>
          <Select.Item value="country" label="Specific Country">Specific Country</Select.Item>
        </Select.Content>
      </Select.Root>
      <Field.Description>
        Global categories auto-sync to matching stores in every country; country-scoped ones only sync to stores in that country.
      </Field.Description>
    </Field.Field>

    {#if formScope === "country"}
      <Field.Field>
        <Field.Label for="cat-country">Country</Field.Label>
        <Select.Root type="single" value={formCountryId} onValueChange={(v) => (formCountryId = v)}>
          <Select.Trigger id="cat-country" class="w-full">
            {country.countries.find((c) => c.id === formCountryId)?.name ?? "Select a country"}
          </Select.Trigger>
          <Select.Content>
            {#each country.countries as c (c.id)}
              <Select.Item value={c.id} label={c.name}>{c.name} ({c.code})</Select.Item>
            {/each}
          </Select.Content>
        </Select.Root>
      </Field.Field>
    {/if}

    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-1">
      <div class="flex items-center justify-between gap-2 rounded-xl border border-border bg-muted/40 px-3 py-2.5">
        <div>
          <p class="text-xs font-bold text-foreground">Allow Merchant Sub-Categories</p>
          <p class="text-[11px] text-muted-foreground">Merchants can nest sub-categories here</p>
        </div>
        <Switch bind:checked={formAllowSubs} />
      </div>
      <div class="flex items-center justify-between gap-2 rounded-xl border border-border bg-muted/40 px-3 py-2.5">
        <div>
          <p class="text-xs font-bold text-foreground">Lock Master Category</p>
          <p class="text-[11px] text-muted-foreground">Prevent merchants from renaming/deleting</p>
        </div>
        <Switch bind:checked={formLockedByAdmin} />
      </div>
    </div>
  {/snippet}
</CategoryFormDialog>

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
