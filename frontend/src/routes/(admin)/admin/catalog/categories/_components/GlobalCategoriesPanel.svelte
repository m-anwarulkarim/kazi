<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import { Ban, CheckCircle2, FolderTree, Store } from "lucide-svelte";
  import * as AlertDialog from "$lib/components/ui/alert-dialog/index.js";
  import * as Tabs from "$lib/components/ui/tabs/index.js";
  import * as Select from "$lib/components/ui/select/index.js";
  import * as Field from "$lib/components/ui/field/index.js";
  import CategoryKpiCards from "$lib/components/admin/category-tree/category-kpi-cards.svelte";
  import CategoryToolbar from "$lib/components/admin/category-tree/category-toolbar.svelte";
  import CategoryTreeTable from "$lib/components/admin/category-tree/category-tree-table.svelte";
  import CategoryFormDialog from "$lib/components/admin/category-tree/category-form-dialog.svelte";
  import { CATEGORY_FIELD_IDS, CATEGORY_FIELD_ORDER, categoryFormSchema } from "$lib/components/admin/category-tree/schema";
  import { emptyCategoryForm, type CategoryFormValues, type KpiItem, type ParentOption, type StatusFilter } from "$lib/components/admin/category-tree/types";
  import { collectParentIds, countNodes, descendantIds, filterTree, moveWithinSiblings, pathLabels } from "$lib/utils/category-tree";
  import { firstInvalid, parseForm, type FormErrors } from "$lib/validation/zod-form";
  import type { GlobalCategoryItem } from "../_lib/types";

  /**
   * The "Global" tab: the master category tree that stores are listed under. Any number of levels.
   * Editing keeps every field the form does not show (colour, cover, description, featured, suggestions),
   * and reordering uses the dedicated reorder call, so neither can wipe data or detach a sub-category.
   */
  let { total = $bindable(0) }: { total?: number } = $props();

  const isBn = $derived(i18n.isBangla);

  const VERTICALS = [
    { key: "all", en: "All", bn: "সব" },
    { key: "food", en: "Food & Cuisines", bn: "খাবার ও কুইজিন" },
    { key: "grocery_mart", en: "Turbo Mart", bn: "টার্বো মার্ট" },
    { key: "pharmacy", en: "Pharmacy", bn: "ফার্মেসি" },
  ];
  const VERTICAL_CHOICES = VERTICALS.filter((v) => v.key !== "all");

  let items = $state<GlobalCategoryItem[]>([]);
  let loading = $state(true);
  let busyId = $state<string | null>(null);
  let search = $state("");
  let status = $state<StatusFilter>("all");
  let vertical = $state("all");
  let expanded = $state(new Set<string>());

  // create / edit dialog
  let dialogOpen = $state(false);
  let mode = $state<"create" | "edit">("create");
  let editing = $state<GlobalCategoryItem | null>(null);
  let values = $state<CategoryFormValues>(emptyCategoryForm());
  let formVertical = $state("food");
  let errors = $state<FormErrors>({});
  let saving = $state(false);

  // delete confirmation
  let deleteTarget = $state<GlobalCategoryItem | null>(null);
  let deleting = $state(false);

  async function load() {
    loading = true;
    try {
      const res = await api.get<GlobalCategoryItem[]>("/admin/catalog/global-categories");
      if (res.success && Array.isArray(res.data)) items = res.data;
      else toast.error(res.error || (isBn ? "ক্যাটাগরি লোড করা যায়নি" : "Could not load categories"));
    } catch {
      toast.error(isBn ? "ক্যাটাগরি লোড করা যায়নি" : "Could not load categories");
    } finally {
      loading = false;
    }
  }

  onMount(load);

  /** the real node (the table works on filtered copies) */
  function findNode(id: string, list: GlobalCategoryItem[] = items): GlobalCategoryItem | undefined {
    for (const n of list) {
      if (n.id === id) return n;
      const hit = findNode(id, n.children ?? []);
      if (hit) return hit;
    }
    return undefined;
  }

  const query = $derived(search.trim().toLowerCase());
  const visible = $derived(
    filterTree(items, (n) => {
      if (vertical !== "all" && (n.vertical || "food") !== vertical) return false;
      if (status === "active" && !n.is_active) return false;
      if (status === "inactive" && n.is_active) return false;
      if (!query) return true;
      return n.name.toLowerCase().includes(query) || (n.name_bn || "").toLowerCase().includes(query) || (n.slug || "").toLowerCase().includes(query);
    }),
  );

  const inScope = (n: GlobalCategoryItem) => vertical === "all" || (n.vertical || "food") === vertical;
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
    { key: "all", label: isBn ? "মোট ক্যাটাগরি" : "Total categories", value: totalCount, tone: "slate", icon: FolderTree, onclick: () => (status = "all"), active: status === "all" },
    { key: "active", label: isBn ? "সক্রিয়" : "Active", value: activeCount, tone: "emerald", icon: CheckCircle2, onclick: () => (status = "active"), active: status === "active" },
    { key: "inactive", label: isBn ? "নিষ্ক্রিয়" : "Inactive", value: inactiveCount, tone: "rose", icon: Ban, onclick: () => (status = "inactive"), active: status === "inactive" },
    { key: "stores", label: isBn ? "লিংকড স্টোর" : "Linked stores", value: linkedStores, tone: "sky", icon: Store },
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
  const effectiveVertical = $derived(parentNode?.vertical || formVertical);

  function nextOrder(parent?: GlobalCategoryItem): number {
    const siblings = parent ? (parent.children ?? []) : items.filter((n) => (n.vertical || "food") === (vertical === "all" ? "food" : vertical));
    return siblings.reduce((max, s) => Math.max(max, s.sort_order ?? 0), 0) + 1;
  }

  /** open the form; with a parent it creates a sub-category under it, at any depth */
  export function openCreate(parent?: GlobalCategoryItem) {
    const real = parent ? findNode(parent.id) : undefined;
    mode = "create";
    editing = null;
    errors = {};
    values = { ...emptyCategoryForm(), parent_id: real?.id ?? "", sort_order: nextOrder(real) };
    formVertical = real?.vertical || (vertical === "all" ? "food" : vertical);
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
    const d = parsed.data;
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
    };

    saving = true;
    try {
      const res =
        mode === "create"
          ? await api.post<GlobalCategoryItem>("/admin/catalog/global-categories", payload)
          : await api.put<GlobalCategoryItem>(`/admin/catalog/global-categories/${editing!.id}`, payload);
      if (!res.success) {
        toast.error(res.error || res.message || (isBn ? "সংরক্ষণ ব্যর্থ হয়েছে" : "Could not save"));
        return;
      }
      if (d.parent_id) expanded = new Set([...expanded, d.parent_id]);
      toast.success(mode === "create" ? (isBn ? "ক্যাটাগরি তৈরি হয়েছে" : "Category created") : isBn ? "ক্যাটাগরি আপডেট হয়েছে" : "Category updated");
      dialogOpen = false;
      await load();
    } catch (e) {
      toast.error(e instanceof Error && e.message ? e.message : isBn ? "সংরক্ষণ ব্যর্থ হয়েছে" : "Could not save");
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
        toast.error(res.error || (isBn ? "স্ট্যাটাস বদলানো যায়নি" : "Could not change status"));
      }
    } catch {
      real.is_active = before;
      toast.error(isBn ? "স্ট্যাটাস বদলানো যায়নি" : "Could not change status");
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
      if (!res.success) toast.error(res.error || (isBn ? "ক্রম বদলানো যায়নি" : "Could not reorder"));
      else await load();
    } catch {
      toast.error(isBn ? "ক্রম বদলানো যায়নি" : "Could not reorder");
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
        toast.error(res.error || (isBn ? "ডিলিট করা যায়নি" : "Could not delete"));
        return;
      }
      toast.success(isBn ? "ক্যাটাগরি ডিলিট হয়েছে" : "Category deleted");
      deleteTarget = null;
      await load();
    } catch {
      toast.error(isBn ? "ডিলিট করা যায়নি" : "Could not delete");
    } finally {
      deleting = false;
    }
  }

  const verticalLabel = $derived.by(() => {
    const v = VERTICAL_CHOICES.find((x) => x.key === effectiveVertical);
    return v ? (isBn ? v.bn : v.en) : effectiveVertical;
  });
</script>

<div class="space-y-5">
  <!-- Vertical tabs: each storefront reads its own tree -->
  <Tabs.Root value={vertical} onValueChange={(v) => (vertical = v)}>
    <Tabs.List>
      {#each VERTICALS as v (v.key)}
        <Tabs.Trigger value={v.key}>{isBn ? v.bn : v.en}</Tabs.Trigger>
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
    metaHeader={isBn ? "লিংকড স্টোর" : "Linked stores"}
    onadd={openCreate}
    onedit={openEdit}
    ondelete={(n) => (deleteTarget = n)}
    ontoggle={toggle}
    onmove={move}
    emptyText={query || status !== "all" ? (isBn ? "ফিল্টারের সাথে মেলে এমন ক্যাটাগরি নেই" : "No categories match the filters") : isBn ? "এখনো কোনো ক্যাটাগরি নেই। উপরের বোতামে চেপে প্রথমটি বানান।" : "No categories yet. Use the button above to create the first one."}
  >
    {#snippet meta(node)}
      <span class="inline-flex items-center gap-1 text-xs font-bold text-muted-foreground">
        <Store class="size-3.5" aria-hidden="true" />
        {node.store_count ?? 0}
      </span>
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
  entityLabel={isBn ? "ক্যাটাগরি" : "category"}
  onsubmit={save}
>
  {#snippet extra()}
    <Field.Field>
      <Field.Label for="cat-vertical">{isBn ? 'কোন সেকশনে দেখাবে' : 'Shown in'}</Field.Label>
      <Select.Root type="single" value={effectiveVertical} disabled={!!values.parent_id} onValueChange={(v) => (formVertical = v)}>
        <Select.Trigger id="cat-vertical" class="w-full">{verticalLabel}</Select.Trigger>
        <Select.Content>
          {#each VERTICAL_CHOICES as v (v.key)}
            <Select.Item value={v.key} label={isBn ? v.bn : v.en}>{isBn ? v.bn : v.en}</Select.Item>
          {/each}
        </Select.Content>
      </Select.Root>
      {#if values.parent_id}
        <Field.Description>{isBn ? 'সাব-ক্যাটাগরি প্যারেন্টের সেকশনেই থাকে।' : 'A sub-category always stays in its parent’s section.'}</Field.Description>
      {/if}
    </Field.Field>
  {/snippet}
</CategoryFormDialog>

<AlertDialog.Root open={deleteTarget !== null} onOpenChange={(o) => { if (!o && !deleting) deleteTarget = null; }}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>{isBn ? 'ক্যাটাগরি ডিলিট করবেন?' : 'Delete this category?'}</AlertDialog.Title>
      <AlertDialog.Description>
        <span class="font-bold">{deleteTarget?.name}</span>
        {isBn ? ' চিরতরে মুছে যাবে।' : ' will be removed for good.'}
        {#if deleteChildren > 0}
          {isBn
            ? ` এর ${deleteChildren}টি সাব-ক্যাটাগরি মুছবে না; সেগুলো এক ধাপ উপরে উঠে যাবে।`
            : ` Its ${deleteChildren} sub-categories are not deleted; they move up one level.`}
        {/if}
        {#if (deleteTarget?.store_count ?? 0) > 0}
          {isBn ? ` ${deleteTarget?.store_count}টি স্টোরের সাথে এর লিংক খুলে যাবে।` : ` ${deleteTarget?.store_count} stores will be unlinked from it.`}
        {/if}
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel disabled={deleting}>{isBn ? 'বাতিল' : 'Cancel'}</AlertDialog.Cancel>
      <AlertDialog.Action onclick={confirmDelete} disabled={deleting} class="bg-destructive text-white hover:bg-destructive/90">
        {deleting ? (isBn ? 'ডিলিট হচ্ছে...' : 'Deleting...') : isBn ? 'ডিলিট করুন' : 'Delete'}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
