<script lang="ts">
  import { api } from "$lib/api";
  import { i18n, formatNumber } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import {
    FolderTree,
    Layers,
    GitBranch,
    Lock,
    Unlock,
    Package,
    Store,
    Plus,
    Pencil,
    Trash2,
    ArrowUp,
    ArrowDown,
    ChevronRight,
    CornerDownRight,
    Search,
    RefreshCw,
    ChevronsUpDown,
    ChevronsDownUp,
    ShieldCheck,
    X,
  } from "lucide-svelte";
  import * as AlertDialog from "$lib/components/ui/alert-dialog/index.js";
  import * as Table from "$lib/components/ui/table/index.js";
  import * as Field from "$lib/components/ui/field/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Switch } from "$lib/components/ui/switch/index.js";
  import { Skeleton } from "$lib/components/ui/skeleton/index.js";
  import CategoryKpiCards from "$lib/components/admin/category-tree/category-kpi-cards.svelte";
  import CategoryFormDialog from "$lib/components/admin/category-tree/category-form-dialog.svelte";
  import {
    CATEGORY_FIELD_IDS,
    CATEGORY_FIELD_ORDER,
    categoryFormSchema,
  } from "$lib/components/admin/category-tree/schema";
  import {
    emptyCategoryForm,
    type CategoryFormValues,
    type KpiItem,
    type ParentOption,
  } from "$lib/components/admin/category-tree/types";
  import {
    buildTree,
    collectParentIds,
    descendantIds,
    filterTree,
    flattenVisible,
    indentFor,
    moveWithinSiblings,
    pathLabels,
  } from "$lib/utils/category-tree";
  import { firstInvalid, parseForm, type FormErrors } from "$lib/validation/zod-form";
  import type { CategoryItem, StoreItem } from "../_lib/types";

  let {
    categories = $bindable<CategoryItem[]>([]),
    stores = [] as StoreItem[],
    loading = false,
    onReload,
  }: {
    categories: CategoryItem[];
    stores: StoreItem[];
    loading: boolean;
    onReload: () => Promise<void> | void;
  } = $props();

  const isBn = $derived(i18n.isBangla);

  // Filters
  let selectedStore = $state<string>("ALL");
  let storeSearch = $state("");
  let search = $state("");
  let quickFilter = $state<"all" | "roots" | "subs" | "locked" | "empty">("all");
  let statusFilter = $state<"all" | "active" | "inactive">("all");
  let expanded = $state<Set<string>>(new Set());
  let busyId = $state<string | null>(null);

  // Create / Edit modal state
  let dialogOpen = $state(false);
  let mode = $state<"create" | "edit">("create");
  let editing = $state<CategoryItem | null>(null);
  let formMerchantId = $state<string>("");
  let formLocked = $state<boolean>(false);
  let values = $state<CategoryFormValues>(emptyCategoryForm());
  let errors = $state<FormErrors>({});
  let saving = $state(false);

  // Delete confirmation modal
  let deleteTarget = $state<CategoryItem | null>(null);
  let deleting = $state(false);

  function getStoreName(merchantId: string): string {
    return (
      stores.find((s) => s.id === merchantId)?.business_name ||
      (isBn ? "স্টোর পাওয়া যায়নি" : "Unknown Store")
    );
  }

  // Scoped flat list for the selected store (or all stores)
  const storeScopedFlat = $derived(
    selectedStore === "ALL"
      ? categories
      : categories.filter((c) => c.merchant_id === selectedStore),
  );

  // Build hierarchical tree per store so cross-store categories stay cleanly grouped
  const fullTree = $derived.by<CategoryItem[]>(() => {
    if (selectedStore !== "ALL") {
      return buildTree(storeScopedFlat) as CategoryItem[];
    }
    const byMerchant = new Map<string, CategoryItem[]>();
    for (const cat of categories) {
      const list = byMerchant.get(cat.merchant_id) ?? [];
      list.push(cat);
      byMerchant.set(cat.merchant_id, list);
    }
    const sortedMerchantIds = [...byMerchant.keys()].sort((a, b) =>
      getStoreName(a).localeCompare(getStoreName(b)),
    );
    const out: CategoryItem[] = [];
    for (const mid of sortedMerchantIds) {
      out.push(...(buildTree(byMerchant.get(mid) ?? []) as CategoryItem[]));
    }
    return out;
  });

  // KPI metrics on store-scoped categories
  const totalCount = $derived(storeScopedFlat.length);
  const rootCount = $derived(storeScopedFlat.filter((c) => !c.parent_id).length);
  const subCount = $derived(storeScopedFlat.filter((c) => !!c.parent_id).length);
  const lockedCount = $derived(
    storeScopedFlat.filter((c) => !!c.is_locked_by_admin).length,
  );
  const emptyCount = $derived(
    storeScopedFlat.filter((c) => !c.products || c.products.length === 0).length,
  );

  const kpis = $derived<KpiItem[]>([
    {
      key: "all",
      label: isBn ? "মোট ক্যাটাগরি" : "Total Categories",
      value: totalCount,
      tone: "slate",
      icon: FolderTree,
      onclick: () => (quickFilter = "all"),
      active: quickFilter === "all",
    },
    {
      key: "roots",
      label: isBn ? "রুট ক্যাটাগরি" : "Root Categories",
      value: rootCount,
      tone: "emerald",
      icon: Layers,
      onclick: () => (quickFilter = quickFilter === "roots" ? "all" : "roots"),
      active: quickFilter === "roots",
    },
    {
      key: "subs",
      label: isBn ? "সাব-ক্যাটাগরি" : "Sub-Categories",
      value: subCount,
      tone: "sky",
      icon: GitBranch,
      onclick: () => (quickFilter = quickFilter === "subs" ? "all" : "subs"),
      active: quickFilter === "subs",
    },
    {
      key: "locked",
      label: isBn ? "অ্যাডমিন লকড" : "Admin Locked",
      value: lockedCount,
      tone: "amber",
      icon: Lock,
      onclick: () => (quickFilter = quickFilter === "locked" ? "all" : "locked"),
      active: quickFilter === "locked",
    },
  ]);

  const query = $derived(search.trim().toLowerCase());

  const visibleTree = $derived(
    filterTree(fullTree, (n) => {
      if (statusFilter === "active" && !n.is_active) return false;
      if (statusFilter === "inactive" && n.is_active) return false;
      if (quickFilter === "roots" && !!n.parent_id) return false;
      if (quickFilter === "subs" && !n.parent_id) return false;
      if (quickFilter === "locked" && !n.is_locked_by_admin) return false;
      if (quickFilter === "empty" && n.products && n.products.length > 0) return false;
      if (!query) return true;
      return (
        n.name.toLowerCase().includes(query) ||
        (n.name_bn || "").toLowerCase().includes(query) ||
        (n.slug || "").toLowerCase().includes(query) ||
        getStoreName(n.merchant_id).toLowerCase().includes(query)
      );
    }),
  );

  const forceOpen = $derived(
    query.length > 0 || quickFilter === "subs" || quickFilter === "locked",
  );
  const rows = $derived(flattenVisible(visibleTree, expanded, forceOpen));

  // Filtered stores for quick store selector
  const filteredStoreChoices = $derived.by(() => {
    const q = storeSearch.trim().toLowerCase();
    if (!q) return stores;
    return stores.filter((s) => s.business_name.toLowerCase().includes(q));
  });

  function findTreeNode(id: string, list: CategoryItem[] = fullTree): CategoryItem | undefined {
    for (const n of list) {
      if (n.id === id) return n;
      const hit = findTreeNode(id, n.children ?? []);
      if (hit) return hit;
    }
    return undefined;
  }

  // Parent options inside the dialog: strictly within formMerchantId, excluding self + descendants
  const dialogStoreTree = $derived(
    buildTree(categories.filter((c) => c.merchant_id === formMerchantId)) as CategoryItem[],
  );

  const parentOptions = $derived.by<ParentOption[]>(() => {
    if (!formMerchantId) return [];
    const editingInTree = editing ? findTreeNode(editing.id, dialogStoreTree) : undefined;
    const blocked = descendantIds(editingInTree);
    const labels = pathLabels(dialogStoreTree, (n) =>
      isBn && n.name_bn ? `${n.name_bn} (${n.name})` : n.name,
    );
    const out: ParentOption[] = [];
    const walk = (list: CategoryItem[]) => {
      for (const n of list) {
        if (blocked.has(n.id)) continue;
        out.push({ id: n.id, label: labels.get(n.id) ?? n.name });
        walk(n.children ?? []);
      }
    };
    walk(dialogStoreTree);
    return out;
  });

  function nextOrderFor(merchantId: string, parentId: string): number {
    const siblings = categories.filter(
      (c) => c.merchant_id === merchantId && (c.parent_id || "") === (parentId || ""),
    );
    return siblings.reduce((max, s) => Math.max(max, s.sort_order ?? 0), 0) + 1;
  }

  export function openCreate(parent?: CategoryItem) {
    mode = "create";
    editing = null;
    errors = {};
    const targetMerchant =
      parent?.merchant_id ||
      (selectedStore !== "ALL" ? selectedStore : stores[0]?.id || "");
    formMerchantId = targetMerchant;
    const parentId = parent?.id || "";
    formLocked = !parentId; // Default lock ON when Admin creates a Root category!
    values = {
      ...emptyCategoryForm(),
      parent_id: parentId,
      sort_order: nextOrderFor(targetMerchant, parentId),
    };
    dialogOpen = true;
  }

  function openEdit(node: CategoryItem) {
    mode = "edit";
    editing = node;
    errors = {};
    formMerchantId = node.merchant_id;
    formLocked = !!node.is_locked_by_admin;
    values = {
      name: node.name,
      name_bn: node.name_bn || "",
      slug: node.slug || "",
      icon_url: node.icon_url || "",
      parent_id: node.parent_id || "",
      sort_order: node.sort_order ?? 0,
      is_active: node.is_active,
    };
    dialogOpen = true;
  }

  function handleMerchantSelectChange(newMid: string) {
    formMerchantId = newMid;
    // Reset parent if changing to another store
    values.parent_id = "";
    if (mode === "create") {
      values.sort_order = nextOrderFor(newMid, "");
    }
  }

  async function saveCategory() {
    if (!formMerchantId) {
      toast.error(isBn ? "অনুগ্রহ করে একটি স্টোর নির্বাচন করুন" : "Please select a store");
      return;
    }
    const parsed = parseForm(categoryFormSchema(isBn), {
      ...values,
      sort_order: Number(values.sort_order),
    });
    errors = parsed.errors;
    if (!parsed.ok) {
      const first = firstInvalid([...CATEGORY_FIELD_ORDER], parsed.errors);
      if (first) document.getElementById(CATEGORY_FIELD_IDS[first])?.focus();
      return;
    }

    const d = parsed.data;
    const payload = {
      merchant_id: formMerchantId,
      parent_id: d.parent_id || null,
      name: d.name,
      name_bn: d.name_bn,
      slug: d.slug,
      icon_url: d.icon_url,
      sort_order: d.sort_order,
      is_active: d.is_active,
      is_locked_by_admin: formLocked,
    };

    saving = true;
    try {
      const res =
        mode === "create"
          ? await api.post<CategoryItem>("/admin/catalog/categories", payload)
          : await api.put<CategoryItem>(`/admin/catalog/categories/${editing!.id}`, payload);

      if (!res.success) {
        toast.error(res.error || (isBn ? "সংরক্ষণ ব্যর্থ হয়েছে" : "Failed to save category"));
        return;
      }
      if (d.parent_id) {
        expanded = new Set([...expanded, d.parent_id]);
      }
      toast.success(
        mode === "create"
          ? isBn
            ? "নতুন ক্যাটাগরি তৈরি হয়েছে"
            : "Category created"
          : isBn
            ? "ক্যাটাগরি আপডেট হয়েছে"
            : "Category updated",
      );
      dialogOpen = false;
      await onReload();
    } catch (e: any) {
      toast.error(e?.message || (isBn ? "সংরক্ষণ ব্যর্থ হয়েছে" : "Failed to save"));
    } finally {
      saving = false;
    }
  }

  async function toggleStatus(node: CategoryItem) {
    busyId = node.id;
    const prev = node.is_active;
    node.is_active = !prev;
    try {
      const res = await api.put(`/admin/catalog/categories/${node.id}/status`, {});
      if (!res.success) {
        node.is_active = prev;
        toast.error(res.error || (isBn ? "স্ট্যাটাস আপডেট ব্যর্থ" : "Could not toggle status"));
      } else {
        await onReload();
      }
    } catch {
      node.is_active = prev;
      toast.error(isBn ? "সার্ভার ত্রুটি" : "Server error");
    } finally {
      busyId = null;
    }
  }

  async function toggleLock(node: CategoryItem) {
    busyId = node.id;
    try {
      const res = await api.put<CategoryItem>(`/admin/catalog/categories/${node.id}/lock`, {});
      if (res.success) {
        const lockedNow = res.data?.is_locked_by_admin ?? !node.is_locked_by_admin;
        toast.success(
          lockedNow
            ? isBn
              ? `"${node.name_bn || node.name}" লক করা হয়েছে — মার্চেন্ট ডিলিট/এডিট করতে পারবে না`
              : `"${node.name}" locked from merchant edits`
            : isBn
              ? `"${node.name_bn || node.name}" আনলক করা হয়েছে`
              : `"${node.name}" unlocked`,
        );
        await onReload();
      } else {
        toast.error(res.error || (isBn ? "লক পরিবর্তন করা যায়নি" : "Failed to update lock"));
      }
    } catch {
      toast.error(isBn ? "লক পরিবর্তন করা যায়নি" : "Failed to update lock");
    } finally {
      busyId = null;
    }
  }

  function siblingsOf(node: CategoryItem): CategoryItem[] {
    return categories.filter(
      (c) =>
        c.merchant_id === node.merchant_id &&
        (c.parent_id || "") === (node.parent_id || ""),
    );
  }

  async function moveNode(node: CategoryItem, delta: -1 | 1) {
    const order = moveWithinSiblings(siblingsOf(node), node.id, delta);
    if (!order) return;
    busyId = node.id;
    try {
      const res = await api.put("/admin/catalog/categories/reorder", { items: order });
      if (!res.success) {
        toast.error(res.error || (isBn ? "ক্রম পরিবর্তন ব্যর্থ" : "Could not reorder"));
      } else {
        await onReload();
      }
    } catch {
      toast.error(isBn ? "ক্রম পরিবর্তন ব্যর্থ" : "Could not reorder");
    } finally {
      busyId = null;
    }
  }

  function toggleRowExpand(id: string) {
    const next = new Set(expanded);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    expanded = next;
  }

  const deleteChildrenCount = $derived(
    deleteTarget
      ? categories.filter((c) => c.parent_id === deleteTarget!.id).length
      : 0,
  );
  const deleteProductsCount = $derived(deleteTarget?.products?.length ?? 0);

  async function confirmDelete() {
    if (!deleteTarget) return;
    deleting = true;
    try {
      const res = await api.delete(`/admin/catalog/categories/${deleteTarget.id}`);
      if (!res.success) {
        toast.error(res.error || (isBn ? "ডিলিট করা যায়নি" : "Could not delete"));
        return;
      }
      toast.success(isBn ? "ক্যাটাগরি মুছে ফেলা হয়েছে" : "Category deleted");
      deleteTarget = null;
      await onReload();
    } catch {
      toast.error(isBn ? "ডিলিট করা যায়নি" : "Could not delete");
    } finally {
      deleting = false;
    }
  }

  const canReorder = $derived(
    query.length === 0 && quickFilter === "all" && statusFilter === "all",
  );
</script>

<div class="space-y-5">
  <!-- KPI Filter Cards -->
  <CategoryKpiCards items={kpis} />

  <!-- Smart Store Picker + Search + Tree Controls Bar -->
  <div
    class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 shadow-2xs space-y-3"
  >
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-3 items-center">
      <!-- Store Filter -->
      <div class="lg:col-span-4 flex items-center gap-2">
        <div
          class="w-9 h-9 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] dark:text-indigo-300 flex items-center justify-center shrink-0"
        >
          <Store class="w-4 h-4" />
        </div>
        <select
          bind:value={selectedStore}
          class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-bold text-slate-800 dark:text-slate-100 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
        >
          <option value="ALL">
            {isBn
              ? `সব স্টোর একসাথে (${formatNumber(stores.length)}টি স্টোর)`
              : `All Stores (${stores.length})`}
          </option>
          {#each stores as st (st.id)}
            <option value={st.id}>{st.business_name}</option>
          {/each}
        </select>
      </div>

      <!-- Search Input -->
      <div class="lg:col-span-4 relative">
        <Search
          class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
        />
        <Input
          bind:value={search}
          placeholder={isBn
            ? "ক্যাটাগরি, সাব-ক্যাটাগরি বা স্টোরের নাম খুঁজুন..."
            : "Search category, sub-category, or store..."}
          class="h-10 pl-9 pr-8 rounded-xl text-xs"
        />
        {#if search}
          <button
            type="button"
            onclick={() => (search = "")}
            class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-700 cursor-pointer"
            aria-label="Clear search"
          >
            <X class="w-3.5 h-3.5" />
          </button>
        {/if}
      </div>

      <!-- Status & Tree Expand/Collapse Buttons -->
      <div class="lg:col-span-4 flex flex-wrap items-center justify-end gap-1.5">
        <div
          class="inline-flex rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 p-0.5 text-[11px] font-bold"
        >
          {#each [
            { k: "all", bn: "সব", en: "All" },
            { k: "active", bn: "সক্রিয়", en: "Active" },
            { k: "inactive", bn: "নিষ্ক্রিয়", en: "Inactive" },
          ] as st (st.k)}
            <button
              type="button"
              onclick={() => (statusFilter = st.k as any)}
              class="px-2.5 py-1.5 rounded-lg transition-colors cursor-pointer {statusFilter ===
              st.k
                ? 'bg-white dark:bg-slate-900 text-[#5B4DFF] dark:text-indigo-300 shadow-2xs'
                : 'text-slate-500 hover:text-slate-800 dark:hover:text-slate-200'}"
            >
              {isBn ? st.bn : st.en}
            </button>
          {/each}
        </div>

        <Button
          type="button"
          variant="outline"
          size="sm"
          class="h-9 rounded-xl text-xs gap-1 cursor-pointer"
          onclick={() => (expanded = collectParentIds(fullTree))}
          title={isBn ? "সব সাব-ক্যাটাগরি প্রসারিত করুন" : "Expand all"}
        >
          <ChevronsUpDown class="w-3.5 h-3.5" />
          <span class="hidden sm:inline">{isBn ? "সব খুলুন" : "Expand"}</span>
        </Button>

        <Button
          type="button"
          variant="outline"
          size="sm"
          class="h-9 rounded-xl text-xs gap-1 cursor-pointer"
          onclick={() => (expanded = new Set())}
          title={isBn ? "সব সংকুচিত করুন" : "Collapse all"}
        >
          <ChevronsDownUp class="w-3.5 h-3.5" />
        </Button>

        <Button
          type="button"
          variant="outline"
          size="sm"
          class="h-9 rounded-xl text-xs cursor-pointer"
          onclick={() => onReload()}
          disabled={loading}
          aria-label="Refresh"
        >
          <RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-[#5B4DFF]' : ''}" />
        </Button>
      </div>
    </div>

    {#if emptyCount > 0}
      <div class="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-slate-100 dark:border-slate-800 text-xs">
        <span class="text-slate-500 dark:text-slate-400">
          {isBn
            ? `${formatNumber(emptyCount)}টি ক্যাটাগরিতে এখনো কোনো পণ্য যুক্ত নেই`
            : `${emptyCount} categories currently have 0 products`}
        </span>
        <button
          type="button"
          onclick={() => (quickFilter = quickFilter === "empty" ? "all" : "empty")}
          class="font-bold text-[#5B4DFF] dark:text-indigo-300 hover:underline cursor-pointer"
        >
          {quickFilter === "empty"
            ? isBn
              ? "সব ক্যাটাগরি দেখান"
              : "Show all categories"
            : isBn
              ? "শুধু খালি ক্যাটাগরি দেখুন"
              : "Filter empty categories"}
        </button>
      </div>
    {/if}
  </div>

  <!-- Multi-Level Store Category Tree Table -->
  <div
    class="overflow-hidden rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs"
  >
    <div class="overflow-x-auto">
      <Table.Root>
        <Table.Header>
          <Table.Row class="bg-slate-50/80 dark:bg-slate-800/60 hover:bg-slate-50/80">
            <Table.Head class="w-28 text-[11px] font-bold uppercase tracking-wider">
              {isBn ? "ক্রম" : "Order"}
            </Table.Head>
            <Table.Head class="text-[11px] font-bold uppercase tracking-wider">
              {isBn ? "ক্যাটাগরি ও সাব-ক্যাটাগরি ট্রি" : "Category Hierarchy"}
            </Table.Head>
            <Table.Head class="text-[11px] font-bold uppercase tracking-wider">
              {isBn ? "স্টোর" : "Store"}
            </Table.Head>
            <Table.Head class="text-[11px] font-bold uppercase tracking-wider">
              {isBn ? "পণ্য ও সুরক্ষা" : "Items & Lock"}
            </Table.Head>
            <Table.Head class="w-24 text-[11px] font-bold uppercase tracking-wider text-center">
              {isBn ? "স্ট্যাটাস" : "Status"}
            </Table.Head>
            <Table.Head class="text-right text-[11px] font-bold uppercase tracking-wider pr-4">
              {isBn ? "অ্যাকশন" : "Actions"}
            </Table.Head>
          </Table.Row>
        </Table.Header>

        <Table.Body>
          {#if loading}
            {#each [0, 1, 2, 3, 4] as i (i)}
              <Table.Row class="hover:bg-transparent">
                <Table.Cell colspan={6}>
                  <Skeleton class="h-11 w-full rounded-xl" />
                </Table.Cell>
              </Table.Row>
            {/each}
          {:else if rows.length === 0}
            <Table.Row class="hover:bg-transparent">
              <Table.Cell colspan={6} class="py-16 text-center">
                <div class="mx-auto flex max-w-sm flex-col items-center gap-2.5 text-slate-400">
                  <FolderTree class="w-9 h-9 opacity-45" />
                  <p class="text-sm font-bold text-slate-700 dark:text-slate-200">
                    {isBn ? "কোনো ক্যাটাগরি পাওয়া যায়নি" : "No categories found"}
                  </p>
                  <p class="text-xs text-slate-500">
                    {isBn
                      ? "নতুন রুট ক্যাটাগরি তৈরি করুন অথবা পারমিশন ট্যাব থেকে এক ক্লিকে রুট টেমপ্লেট পুশ করুন।"
                      : "Create a root category or push root templates from the Governance tab."}
                  </p>
                  <Button
                    type="button"
                    size="sm"
                    onclick={() => openCreate()}
                    class="mt-1 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold gap-1.5 cursor-pointer"
                  >
                    <Plus class="w-3.5 h-3.5" />
                    <span>{isBn ? "প্রথম ক্যাটাগরি তৈরি করুন" : "Create Category"}</span>
                  </Button>
                </div>
              </Table.Cell>
            </Table.Row>
          {:else}
            {#each rows as row (row.node.id)}
              {@const node = row.node}
              {@const prodCount = node.products?.length ?? 0}
              <Table.Row
                class="group border-slate-100 dark:border-slate-800/80 {row.depth > 0
                  ? 'bg-slate-50/45 dark:bg-slate-800/25'
                  : 'hover:bg-slate-50/70 dark:hover:bg-slate-800/40'}"
              >
                <!-- 1. Order + Up/Down -->
                <Table.Cell>
                  <div class="flex items-center gap-1">
                    <span class="w-7 font-mono text-xs font-bold text-slate-500">
                      #{formatNumber(node.sort_order ?? 0)}
                    </span>
                    {#if canReorder}
                      <Button
                        type="button"
                        variant="ghost"
                        size="icon-xs"
                        disabled={busyId === node.id}
                        onclick={() => moveNode(node, -1)}
                        aria-label={isBn ? "উপরে সরান" : "Move up"}
                      >
                        <ArrowUp />
                      </Button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="icon-xs"
                        disabled={busyId === node.id}
                        onclick={() => moveNode(node, 1)}
                        aria-label={isBn ? "নিচে সরান" : "Move down"}
                      >
                        <ArrowDown />
                      </Button>
                    {/if}
                  </div>
                </Table.Cell>

                <!-- 2. Indented Tree Name + Sub Count -->
                <Table.Cell>
                  <div
                    class="flex min-w-0 items-center gap-2"
                    style="padding-left: {indentFor(row.depth)}px"
                  >
                    {#if row.hasChildren}
                      <Button
                        type="button"
                        variant="ghost"
                        size="icon-xs"
                        class="shrink-0"
                        onclick={() => toggleRowExpand(node.id)}
                        aria-expanded={row.isOpen}
                        aria-label={row.isOpen ? "Collapse" : "Expand"}
                      >
                        <ChevronRight
                          class="transition-transform {row.isOpen ? 'rotate-90 text-[#5B4DFF]' : ''}"
                        />
                      </Button>
                    {:else}
                      <span
                        class="flex size-6 shrink-0 items-center justify-center text-slate-400"
                      >
                        {#if row.depth > 0}
                          <CornerDownRight class="size-3.5" />
                        {/if}
                      </span>
                    {/if}

                    <div
                      class="relative flex size-9 shrink-0 items-center justify-center overflow-hidden rounded-xl border border-slate-200 dark:border-slate-700 bg-violet-50/70 dark:bg-violet-500/10 text-[#5B4DFF] dark:text-indigo-300"
                    >
                      <Layers class="size-4" />
                      {#if node.icon_url}
                        <img
                          src={node.icon_url}
                          alt=""
                          loading="lazy"
                          class="absolute inset-0 size-full object-cover"
                          onerror={(e) =>
                            ((e.currentTarget as HTMLImageElement).style.display = "none")}
                        />
                      {/if}
                    </div>

                    <div class="min-w-0">
                      <div class="flex items-center gap-1.5 flex-wrap">
                        <p
                          class="truncate font-bold text-slate-900 dark:text-slate-100 {row.depth === 0
                            ? 'text-sm'
                            : 'text-xs'}"
                        >
                          {isBn && node.name_bn ? node.name_bn : node.name}
                        </p>
                        {#if row.depth === 0}
                          <Badge
                            variant="outline"
                            class="text-[10px] px-1.5 py-0 font-bold border-emerald-200 dark:border-emerald-500/30 bg-emerald-50/80 dark:bg-emerald-500/10 text-emerald-700 dark:text-emerald-300"
                          >
                            {isBn ? "রুট" : "Root"}
                          </Badge>
                        {:else}
                          <Badge
                            variant="outline"
                            class="text-[10px] px-1.5 py-0 font-semibold text-slate-500"
                          >
                            {isBn ? `লেভেল ${row.depth + 1}` : `L${row.depth + 1}`}
                          </Badge>
                        {/if}
                        {#if row.hasChildren && !row.isOpen}
                          <button
                            type="button"
                            onclick={() => toggleRowExpand(node.id)}
                            class="px-1.5 py-0.5 rounded-md text-[10px] font-bold bg-[#5B4DFF]/10 text-[#5B4DFF] dark:text-indigo-300 hover:bg-[#5B4DFF]/20 cursor-pointer"
                          >
                            +{node.children?.length} {isBn ? "সাব" : "sub"}
                          </button>
                        {/if}
                      </div>
                      <p class="truncate text-[11px] text-slate-500 dark:text-slate-400">
                        {isBn && node.name_bn ? node.name : node.name_bn || "—"}
                        {#if node.slug}
                          · <span class="font-mono text-[10px]">{node.slug}</span>
                        {/if}
                      </p>
                    </div>
                  </div>
                </Table.Cell>

                <!-- 3. Store Pill -->
                <Table.Cell class="text-xs">
                  <button
                    type="button"
                    onclick={() =>
                      (selectedStore =
                        selectedStore === node.merchant_id ? "ALL" : node.merchant_id)}
                    class="inline-flex items-center gap-1.5 font-bold text-slate-700 dark:text-slate-200 hover:text-[#5B4DFF] dark:hover:text-indigo-300 max-w-[190px] cursor-pointer text-left"
                    title={isBn ? "এই স্টোরে ফিল্টার করুন" : "Filter by this store"}
                  >
                    <Store class="w-3.5 h-3.5 text-slate-400 shrink-0" />
                    <span class="truncate">
                      {node.merchant?.business_name || getStoreName(node.merchant_id)}
                    </span>
                  </button>
                </Table.Cell>

                <!-- 4. Products & Admin Lock Badge -->
                <Table.Cell class="text-xs">
                  <div class="flex flex-wrap items-center gap-1.5">
                    <Badge
                      variant="outline"
                      class={prodCount > 0
                        ? "bg-indigo-50/80 dark:bg-indigo-500/15 text-indigo-700 dark:text-indigo-300 border-indigo-200 dark:border-indigo-500/30 text-[11px] font-bold gap-1"
                        : "bg-slate-50 dark:bg-slate-800 text-slate-500 border-slate-200 dark:border-slate-700 text-[11px] gap-1"}
                    >
                      <Package class="w-3 h-3" />
                      <span>{formatNumber(prodCount)}</span>
                    </Badge>

                    {#if node.is_locked_by_admin}
                      <Badge
                        variant="outline"
                        class="bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 border-amber-200 dark:border-amber-500/30 text-[10px] font-bold gap-1"
                      >
                        <Lock class="w-2.5 h-2.5" />
                        <span>{isBn ? "লকড" : "Locked"}</span>
                      </Badge>
                    {:else if node.created_by_role === "admin"}
                      <Badge
                        variant="outline"
                        class="bg-emerald-50/70 dark:bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 border-emerald-200 dark:border-emerald-500/30 text-[10px] font-semibold gap-1"
                      >
                        <ShieldCheck class="w-2.5 h-2.5" />
                        <span>Admin</span>
                      </Badge>
                    {/if}
                  </div>
                </Table.Cell>

                <!-- 5. Active Switch -->
                <Table.Cell class="text-center">
                  <Switch
                    checked={node.is_active}
                    disabled={busyId === node.id}
                    onCheckedChange={() => toggleStatus(node)}
                    aria-label="Toggle active status"
                  />
                </Table.Cell>

                <!-- 6. Row Actions: +Sub, Lock/Unlock, Edit, Delete -->
                <Table.Cell class="text-right pr-4">
                  <div class="inline-flex items-center gap-1">
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      class="h-8 px-2.5 rounded-xl bg-sky-500/10 font-bold text-sky-700 hover:bg-sky-500/20 dark:text-sky-300 text-xs cursor-pointer"
                      onclick={() => openCreate(node)}
                      title={isBn ? "এর আন্ডারে সাব-ক্যাটাগরি যোগ করুন" : "Add sub-category"}
                    >
                      <Plus class="w-3.5 h-3.5" />
                      <span>{isBn ? "সাব" : "Sub"}</span>
                    </Button>

                    <Button
                      type="button"
                      variant="ghost"
                      size="icon-sm"
                      disabled={busyId === node.id}
                      onclick={() => toggleLock(node)}
                      class={node.is_locked_by_admin
                        ? "text-amber-600 dark:text-amber-400 hover:bg-amber-500/10 cursor-pointer"
                        : "text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 cursor-pointer"}
                      title={node.is_locked_by_admin
                        ? isBn
                          ? "মার্চেন্টের জন্য আনলক করুন"
                          : "Unlock for merchant"
                        : isBn
                          ? "লক করুন (মার্চেন্ট ডিলিট/এডিট করতে পারবে না)"
                          : "Lock from merchant edit/delete"}
                    >
                      {#if node.is_locked_by_admin}
                        <Lock class="w-3.5 h-3.5" />
                      {:else}
                        <Unlock class="w-3.5 h-3.5" />
                      {/if}
                    </Button>

                    <Button
                      type="button"
                      variant="ghost"
                      size="icon-sm"
                      class="cursor-pointer"
                      onclick={() => openEdit(node)}
                      aria-label={isBn ? "এডিট" : "Edit"}
                    >
                      <Pencil class="w-3.5 h-3.5" />
                    </Button>

                    <Button
                      type="button"
                      variant="ghost"
                      size="icon-sm"
                      class="text-rose-600 hover:bg-rose-500/10 hover:text-rose-600 cursor-pointer"
                      onclick={() => (deleteTarget = node)}
                      aria-label={isBn ? "ডিলিট" : "Delete"}
                    >
                      <Trash2 class="w-3.5 h-3.5" />
                    </Button>
                  </div>
                </Table.Cell>
              </Table.Row>
            {/each}
          {/if}
        </Table.Body>
      </Table.Root>
    </div>
  </div>
</div>

<!-- Create / Edit Store Category Tree Modal -->
<CategoryFormDialog
  bind:open={dialogOpen}
  {mode}
  bind:values
  {errors}
  {parentOptions}
  {saving}
  {isBn}
  entityLabel={isBn ? "স্টোর ক্যাটাগরি" : "store category"}
  onsubmit={saveCategory}
>
  {#snippet top()}
    <Field.Field>
      <Field.Label for="cat-store-select">
        {isBn ? "রেস্তোরাঁ / স্টোর নির্বাচন করুন *" : "Target Store *"}
      </Field.Label>
      <div class="space-y-2">
        {#if stores.length > 8}
          <Input
            bind:value={storeSearch}
            placeholder={isBn ? "স্টোরের নাম লিখে খুঁজুন..." : "Filter stores..."}
            class="h-8 text-xs"
          />
        {/if}
        <select
          id="cat-store-select"
          value={formMerchantId}
          onchange={(e) => handleMerchantSelectChange(e.currentTarget.value)}
          class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold text-slate-800 dark:text-slate-100 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
        >
          {#each filteredStoreChoices as st (st.id)}
            <option value={st.id}>{st.business_name}</option>
          {/each}
        </select>
      </div>
    </Field.Field>
  {/snippet}

  {#snippet extra()}
    <div
      class="rounded-xl border border-amber-200/80 dark:border-amber-500/30 bg-amber-50/60 dark:bg-amber-500/10 p-3 flex items-center justify-between gap-3"
    >
      <div class="space-y-0.5">
        <p class="text-xs font-bold text-slate-900 dark:text-slate-100 flex items-center gap-1.5">
          <Lock class="w-3.5 h-3.5 text-amber-600 dark:text-amber-400" />
          <span>
            {isBn
              ? "অ্যাডমিন প্রোটেকশন লক (Merchant Lock)"
              : "Lock from Merchant Edit/Delete"}
          </span>
        </p>
        <p class="text-[11px] text-slate-500 dark:text-slate-400">
          {isBn
            ? "চালু থাকলে মার্চেন্ট এই ক্যাটাগরি মুছতে বা রিনেম করতে পারবে না, তবে এর নিচে সাব-ক্যাটাগরি ও ডিশ যোগ করতে পারবে।"
            : "Prevents the merchant from deleting or renaming this category while allowing sub-categories & dishes under it."}
        </p>
      </div>
      <Switch
        checked={formLocked}
        onCheckedChange={(v) => (formLocked = v)}
        aria-label="Lock category"
      />
    </div>
  {/snippet}
</CategoryFormDialog>

<!-- Safe Tree Delete Modal -->
<AlertDialog.Root
  open={deleteTarget !== null}
  onOpenChange={(o) => {
    if (!o && !deleting) deleteTarget = null;
  }}
>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>
        {isBn ? "ক্যাটাগরি মুছে ফেলবেন?" : "Delete this category?"}
      </AlertDialog.Title>
      <AlertDialog.Description class="space-y-2 text-xs leading-relaxed">
        <p>
          <span class="font-bold text-slate-900 dark:text-white">
            "{deleteTarget?.name_bn || deleteTarget?.name}"
          </span>
          {isBn ? " মুছে ফেলা হবে।" : " will be permanently deleted."}
        </p>
        {#if deleteChildrenCount > 0}
          <p class="text-sky-700 dark:text-sky-300 font-semibold">
            {isBn
              ? `এর অধীনে থাকা ${formatNumber(deleteChildrenCount)}টি সাব-ক্যাটাগরি মুছবে না — সেগুলো স্বয়ংক্রিয়ভাবে এক ধাপ উপরে উঠে যাবে।`
              : `Its ${deleteChildrenCount} sub-categories will safely move up one level without being deleted.`}
          </p>
        {/if}
        {#if deleteProductsCount > 0}
          <p class="text-amber-700 dark:text-amber-300 font-semibold">
            {isBn
              ? `সংযুক্ত ${formatNumber(deleteProductsCount)}টি পণ্য নিরাপদে আনক্যাটাগরাইজড অবস্থায় থাকবে।`
              : `${deleteProductsCount} linked products will remain safe as uncategorized items.`}
          </p>
        {/if}
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel disabled={deleting}>
        {isBn ? "বাতিল" : "Cancel"}
      </AlertDialog.Cancel>
      <AlertDialog.Action
        onclick={confirmDelete}
        disabled={deleting}
        class="bg-rose-600 text-white hover:bg-rose-700"
      >
        {deleting
          ? isBn
            ? "মুছে ফেলা হচ্ছে..."
            : "Deleting..."
          : isBn
            ? "হ্যাঁ, মুছে ফেলুন"
            : "Delete"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
