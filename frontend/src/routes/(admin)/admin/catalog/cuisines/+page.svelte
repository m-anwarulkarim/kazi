<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Switch } from "$lib/components/ui/switch/index.js";
  import {
    UtensilsCrossed,
    Plus,
    Search,
    Star,
    Pencil,
    Trash2,
    ArrowUp,
    ArrowDown,
    X,
    Save,
    Store,
    Sparkles,
    CheckCircle2,
    RefreshCw,
    Package,
  } from "lucide-svelte";

  interface SuggestionItem {
    category_name: string;
    category_name_bn: string;
    sort_order: number;
  }

  interface CuisineItem {
    id: string;
    parent_id?: string | null;
    name: string;
    name_bn: string;
    slug: string;
    icon_url: string;
    cover_url: string;
    description: string;
    description_bn: string;
    color_hex: string;
    sort_order: number;
    is_active: boolean;
    is_featured: boolean;
    store_count: number;
    suggested_categories?: SuggestionItem[];
    children?: CuisineItem[];
  }

  let cuisines = $state<CuisineItem[]>([]);
  let loading = $state(true);
  let searchQuery = $state("");
  let filterMode = $state<"all" | "active" | "featured">("all");
  let reordering = $state(false);

  // Modal state
  let modalOpen = $state(false);
  let modalMode = $state<"create" | "edit">("create");
  let editingId = $state<string | null>(null);
  let saving = $state(false);

  let fName = $state("");
  let fNameBn = $state("");
  let fSlug = $state("");
  let fIconUrl = $state("");
  let fCoverUrl = $state("");
  let fDescription = $state("");
  let fDescriptionBn = $state("");
  let fColorHex = $state("#2E7D32");
  let fSortOrder = $state(0);
  let fIsActive = $state(true);
  let fIsFeatured = $state(false);
  let fSuggestions = $state<SuggestionItem[]>([]);
  let newSugEn = $state("");
  let newSugBn = $state("");

  // Manage Cuisine Products modal state
  let prodModalOpen = $state(false);
  let prodCuisine = $state<CuisineItem | null>(null);
  let prodLoading = $state(false);
  let prodSaving = $state(false);
  let allProducts = $state<{ id: string; name: string; store_name?: string; image_url?: string }[]>([]);
  let selectedProdIds = $state<string[]>([]);
  let prodSearch = $state("");

  const filteredModalProducts = $derived.by(() => {
    const q = prodSearch.trim().toLowerCase();
    if (!q) return allProducts;
    return allProducts.filter(
      (p) => p.name.toLowerCase().includes(q) || (p.store_name || "").toLowerCase().includes(q)
    );
  });

  async function openProductsModal(c: CuisineItem) {
    prodCuisine = c;
    prodSearch = "";
    prodModalOpen = true;
    prodLoading = true;
    try {
      const res = await api.get<{
        product_ids: string[];
        products: { id: string; name: string; store_name?: string; image_url?: string }[];
      }>(`/admin/cuisines/${c.id}/products`);
      if (res.data) {
        selectedProdIds = res.data.product_ids || [];
        allProducts = res.data.products || [];
      }
    } catch (err: any) {
      toast.error(err?.message || "Failed to load cuisine products");
    } finally {
      prodLoading = false;
    }
  }

  async function saveCuisineProducts() {
    if (!prodCuisine) return;
    prodSaving = true;
    try {
      await api.put(`/admin/cuisines/${prodCuisine.id}/products`, {
        product_ids: selectedProdIds,
      });
      toast.success(isBn ? "কুইজিনের প্রোডাক্ট আপডেট হয়েছে" : "Cuisine products updated");
      prodModalOpen = false;
    } catch (err: any) {
      toast.error(err?.message || "Failed to save cuisine products");
    } finally {
      prodSaving = false;
    }
  }

  const isBn = $derived(i18n.isBangla);

  function flattenCuisines(list: CuisineItem[]): CuisineItem[] {
    const out: CuisineItem[] = [];
    for (const item of list) {
      out.push(item);
      if (item.children?.length) {
        out.push(...flattenCuisines(item.children));
      }
    }
    return out;
  }

  const flatCuisines = $derived(flattenCuisines(cuisines));
  const totalCount = $derived(flatCuisines.length);
  const activeCount = $derived(flatCuisines.filter((c) => c.is_active).length);
  const featuredCount = $derived(flatCuisines.filter((c) => c.is_featured).length);

  const filteredCuisines = $derived.by(() => {
    const q = searchQuery.trim().toLowerCase();
    return flatCuisines.filter((c) => {
      if (filterMode === "active" && !c.is_active) return false;
      if (filterMode === "featured" && !c.is_featured) return false;
      if (!q) return true;
      return (
        c.name.toLowerCase().includes(q) ||
        (c.name_bn || "").toLowerCase().includes(q) ||
        c.slug.toLowerCase().includes(q)
      );
    });
  });

  async function fetchCuisines() {
    loading = true;
    try {
      const res = await api.get<CuisineItem[]>("/admin/cuisines");
      cuisines = Array.isArray(res.data) ? res.data : [];
    } catch (e: any) {
      toast.error(e?.message || "Failed to load cuisines");
    } finally {
      loading = false;
    }
  }

  onMount(fetchCuisines);

  function openCreate() {
    modalMode = "create";
    editingId = null;
    fName = "";
    fNameBn = "";
    fSlug = "";
    fIconUrl = "";
    fCoverUrl = "";
    fDescription = "";
    fDescriptionBn = "";
    fColorHex = "#2E7D32";
    fSortOrder = flatCuisines.length + 1;
    fIsActive = true;
    fIsFeatured = false;
    fSuggestions = [];
    newSugEn = "";
    newSugBn = "";
    modalOpen = true;
  }

  function openEdit(c: CuisineItem) {
    modalMode = "edit";
    editingId = c.id;
    fName = c.name;
    fNameBn = c.name_bn || "";
    fSlug = c.slug || "";
    fIconUrl = c.icon_url || "";
    fCoverUrl = c.cover_url || "";
    fDescription = c.description || "";
    fDescriptionBn = c.description_bn || "";
    fColorHex = c.color_hex || "#2E7D32";
    fSortOrder = c.sort_order ?? 0;
    fIsActive = c.is_active;
    fIsFeatured = c.is_featured;
    fSuggestions = c.suggested_categories ? c.suggested_categories.map((s) => ({ ...s })) : [];
    newSugEn = "";
    newSugBn = "";
    modalOpen = true;
  }

  function addSuggestion() {
    const en = newSugEn.trim();
    if (!en) return;
    if (fSuggestions.some((s) => s.category_name.toLowerCase() === en.toLowerCase())) {
      toast.error(isBn ? "এই ক্যাটাগরিটি ইতিমধ্যে যুক্ত আছে" : "Already added");
      return;
    }
    fSuggestions = [
      ...fSuggestions,
      {
        category_name: en,
        category_name_bn: newSugBn.trim(),
        sort_order: fSuggestions.length + 1,
      },
    ];
    newSugEn = "";
    newSugBn = "";
  }

  function removeSuggestion(idx: number) {
    fSuggestions = fSuggestions.filter((_, i) => i !== idx);
  }

  async function saveCuisine(e: Event) {
    e.preventDefault();
    if (fName.trim().length < 2) {
      toast.error(isBn ? "কুইজিনের নাম কমপক্ষে ২ অক্ষরের হতে হবে" : "Cuisine name must be at least 2 characters");
      return;
    }
    saving = true;
    const payload = {
      name: fName.trim(),
      name_bn: fNameBn.trim(),
      slug: fSlug.trim(),
      icon_url: fIconUrl.trim(),
      cover_url: fCoverUrl.trim(),
      description: fDescription.trim(),
      description_bn: fDescriptionBn.trim(),
      color_hex: fColorHex.trim(),
      sort_order: Number(fSortOrder) || 0,
      is_active: fIsActive,
      is_featured: fIsFeatured,
      suggested_categories: fSuggestions,
    };
    try {
      if (modalMode === "create") {
        await api.post("/admin/cuisines", payload);
        toast.success(isBn ? "নতুন কুইজিন তৈরি হয়েছে" : "Cuisine created");
      } else if (editingId) {
        await api.put(`/admin/cuisines/${editingId}`, payload);
        toast.success(isBn ? "কুইজিন আপডেট হয়েছে" : "Cuisine updated");
      }
      modalOpen = false;
      await fetchCuisines();
    } catch (err: any) {
      toast.error(err?.message || "Failed to save cuisine");
    } finally {
      saving = false;
    }
  }

  async function toggleStatus(c: CuisineItem) {
    try {
      await api.put(`/admin/catalog/global-categories/${c.id}/status`, {});
      c.is_active = !c.is_active;
      cuisines = [...cuisines];
    } catch (err: any) {
      toast.error(err?.message || "Failed to update status");
    }
  }

  async function toggleFeatured(c: CuisineItem) {
    try {
      await api.patch(`/admin/cuisines/${c.id}/featured`, {});
      c.is_featured = !c.is_featured;
      cuisines = [...cuisines];
    } catch (err: any) {
      toast.error(err?.message || "Failed to toggle featured");
    }
  }

  async function deleteCuisine(c: CuisineItem) {
    if (!confirm(isBn ? `"${c.name}" কুইজিনটি ডিলিট করতে চান?` : `Delete cuisine "${c.name}"?`)) return;
    try {
      await api.delete(`/admin/cuisines/${c.id}`);
      toast.success(isBn ? "কুইজিন ডিলিট করা হয়েছে" : "Cuisine deleted");
      await fetchCuisines();
    } catch (err: any) {
      toast.error(err?.message || "Failed to delete cuisine");
    }
  }

  async function moveOrder(index: number, delta: -1 | 1) {
    const list = [...flatCuisines];
    const target = index + delta;
    if (target < 0 || target >= list.length) return;
    const temp = list[index];
    list[index] = list[target];
    list[target] = temp;
    const items = list.map((item, idx) => ({ id: item.id, sort_order: idx + 1 }));
    reordering = true;
    try {
      await api.put("/admin/cuisines/reorder", { items });
      await fetchCuisines();
    } catch (err: any) {
      toast.error(err?.message || "Failed to reorder");
    } finally {
      reordering = false;
    }
  }
</script>

<svelte:head>
  <title>{isBn ? "কুইজিন ম্যানেজমেন্ট | KAZI Admin" : "Cuisine Management | KAZI Admin"}</title>
</svelte:head>

<div class="p-4 sm:p-6 max-w-7xl mx-auto space-y-6">
  <!-- Header -->
  <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
    <div class="flex items-center gap-3">
      <div class="w-11 h-11 rounded-2xl bg-gradient-to-br from-emerald-500 to-teal-600 text-white flex items-center justify-center shadow-lg shadow-emerald-500/20">
        <UtensilsCrossed class="w-5 h-5" />
      </div>
      <div>
        <h1 class="text-xl font-black text-slate-900 dark:text-white">
          {isBn ? "কুইজিন ম্যানেজমেন্ট" : "Cuisine Management"}
        </h1>
        <p class="text-xs text-slate-500 dark:text-slate-400">
          {isBn
            ? "মাস্টার কুইজিন তালিকা পরিচালনা করুন — মার্চেন্ট ও কাস্টমাররা এখান থেকেই কুইজিন ব্যবহার করবে"
            : "Manage master cuisines used by merchants and customers across KAZI"}
        </p>
      </div>
    </div>

    <div class="flex items-center gap-2">
      <Button variant="outline" size="sm" onclick={fetchCuisines} disabled={loading}>
        <RefreshCw class="w-4 h-4 mr-1.5 {loading ? 'animate-spin' : ''}" />
        {isBn ? "রিফ্রেশ" : "Refresh"}
      </Button>
      <Button size="sm" onclick={openCreate} class="bg-emerald-600 hover:bg-emerald-700 text-white font-bold">
        <Plus class="w-4 h-4 mr-1.5" />
        {isBn ? "নতুন কুইজিন" : "New Cuisine"}
      </Button>
    </div>
  </div>

  <!-- KPI Cards -->
  <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
    <div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 flex items-center gap-3">
      <div class="w-10 h-10 rounded-xl bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-200 flex items-center justify-center">
        <UtensilsCrossed class="w-5 h-5" />
      </div>
      <div>
        <p class="text-xs text-slate-500 dark:text-slate-400">{isBn ? "মোট কুইজিন" : "Total Cuisines"}</p>
        <p class="text-2xl font-black text-slate-900 dark:text-white">{totalCount}</p>
      </div>
    </div>

    <div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 flex items-center gap-3">
      <div class="w-10 h-10 rounded-xl bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 flex items-center justify-center">
        <CheckCircle2 class="w-5 h-5" />
      </div>
      <div>
        <p class="text-xs text-slate-500 dark:text-slate-400">{isBn ? "সক্রিয় কুইজিন" : "Active"}</p>
        <p class="text-2xl font-black text-emerald-600 dark:text-emerald-400">{activeCount}</p>
      </div>
    </div>

    <div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 flex items-center gap-3">
      <div class="w-10 h-10 rounded-xl bg-amber-500/10 text-amber-500 flex items-center justify-center">
        <Sparkles class="w-5 h-5" />
      </div>
      <div>
        <p class="text-xs text-slate-500 dark:text-slate-400">{isBn ? "ফিচার্ড (হোমপেজ)" : "Featured"}</p>
        <p class="text-2xl font-black text-amber-500">{featuredCount}</p>
      </div>
    </div>
  </div>

  <!-- Search & Filter Toolbar -->
  <div class="flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-3">
    <div class="relative flex-1 max-w-md">
      <Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
      <Input
        bind:value={searchQuery}
        placeholder={isBn ? "কুইজিনের নাম বা স্লাগ দিয়ে খুঁজুন..." : "Search cuisines by name or slug..."}
        class="pl-9 rounded-xl"
      />
    </div>
    <div class="flex items-center gap-1.5 bg-slate-100 dark:bg-slate-800/70 p-1 rounded-xl">
      {#each [
        { key: "all", label: isBn ? "সব" : "All" },
        { key: "active", label: isBn ? "সক্রিয়" : "Active" },
        { key: "featured", label: isBn ? "ফিচার্ড" : "Featured" },
      ] as tab}
        <button
          type="button"
          onclick={() => (filterMode = tab.key as "all" | "active" | "featured")}
          class="px-3 py-1.5 rounded-lg text-xs font-bold transition-colors cursor-pointer {filterMode === tab.key
            ? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-xs'
            : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
        >
          {tab.label}
        </button>
      {/each}
    </div>
  </div>

  <!-- Table -->
  <div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-xs">
    <div class="overflow-x-auto">
      <table class="w-full text-left border-collapse">
        <thead>
          <tr class="border-b border-slate-100 dark:border-slate-800 text-[11px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400 bg-slate-50/70 dark:bg-slate-800/40">
            <th class="py-3 px-4">{isBn ? "ক্রম" : "Order"}</th>
            <th class="py-3 px-4">{isBn ? "কুইজিন" : "Cuisine"}</th>
            <th class="py-3 px-4">{isBn ? "কালার" : "Color"}</th>
            <th class="py-3 px-4">{isBn ? "সাজেস্টেড ক্যাটাগরি" : "Suggested Categories"}</th>
            <th class="py-3 px-4">{isBn ? "মার্চেন্ট" : "Merchants"}</th>
            <th class="py-3 px-4">{isBn ? "স্ট্যাটাস" : "Status"}</th>
            <th class="py-3 px-4 text-right">{isBn ? "অ্যাকশন" : "Actions"}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100 dark:divide-slate-800 text-sm">
          {#if loading}
            <tr>
              <td colspan="7" class="py-12 text-center text-slate-400 text-xs">
                {isBn ? "লোড হচ্ছে..." : "Loading cuisines..."}
              </td>
            </tr>
          {:else if filteredCuisines.length === 0}
            <tr>
              <td colspan="7" class="py-12 text-center text-slate-400 text-xs">
                {isBn ? "কোনো কুইজিন পাওয়া যায়নি" : "No cuisines found"}
              </td>
            </tr>
          {:else}
            {#each filteredCuisines as c, idx (c.id)}
              <tr class="hover:bg-slate-50/70 dark:hover:bg-slate-800/30 transition-colors">
                <td class="py-3 px-4">
                  <div class="flex items-center gap-1">
                    <span class="font-mono text-xs text-slate-500 w-6">#{c.sort_order}</span>
                    {#if filterMode === "all" && !searchQuery.trim()}
                      <button
                        type="button"
                        disabled={idx === 0 || reordering}
                        onclick={() => moveOrder(idx, -1)}
                        class="p-1 rounded hover:bg-slate-200 dark:hover:bg-slate-700 disabled:opacity-30 cursor-pointer"
                        title="Move up"
                      >
                        <ArrowUp class="w-3.5 h-3.5" />
                      </button>
                      <button
                        type="button"
                        disabled={idx === filteredCuisines.length - 1 || reordering}
                        onclick={() => moveOrder(idx, 1)}
                        class="p-1 rounded hover:bg-slate-200 dark:hover:bg-slate-700 disabled:opacity-30 cursor-pointer"
                        title="Move down"
                      >
                        <ArrowDown class="w-3.5 h-3.5" />
                      </button>
                    {/if}
                  </div>
                </td>
                <td class="py-3 px-4">
                  <div class="flex items-center gap-3">
                    <div
                      class="w-10 h-10 rounded-xl flex items-center justify-center shrink-0 overflow-hidden border border-slate-200 dark:border-slate-700"
                      style="background-color: {c.color_hex ? c.color_hex + '1A' : '#10b9811A'}"
                    >
                      {#if c.icon_url}
                        <img src={c.icon_url} alt={c.name} class="w-full h-full object-cover" />
                      {:else}
                        <UtensilsCrossed class="w-4 h-4" style="color: {c.color_hex || '#10b981'}" />
                      {/if}
                    </div>
                    <div class="min-w-0">
                      <p class="font-bold text-slate-900 dark:text-white truncate">{c.name}</p>
                      <p class="text-xs text-slate-500 dark:text-slate-400 truncate">
                        {c.name_bn || "—"} · <span class="font-mono text-[11px]">{c.slug}</span>
                      </p>
                    </div>
                  </div>
                </td>
                <td class="py-3 px-4">
                  <div class="inline-flex items-center gap-1.5 px-2 py-1 rounded-lg border border-slate-200 dark:border-slate-700 text-xs font-mono">
                    <span class="w-3 h-3 rounded-full" style="background-color: {c.color_hex || '#10b981'}"></span>
                    <span>{c.color_hex || "—"}</span>
                  </div>
                </td>
                <td class="py-3 px-4">
                  <div class="flex flex-wrap gap-1 max-w-xs">
                    {#if c.suggested_categories?.length}
                      {#each c.suggested_categories.slice(0, 3) as s}
                        <span class="px-2 py-0.5 rounded-full bg-slate-100 dark:bg-slate-800 text-[11px] font-medium text-slate-700 dark:text-slate-300">
                          {isBn && s.category_name_bn ? s.category_name_bn : s.category_name}
                        </span>
                      {/each}
                      {#if c.suggested_categories.length > 3}
                        <span class="text-[11px] text-slate-400">+{c.suggested_categories.length - 3}</span>
                      {/if}
                    {:else}
                      <span class="text-xs text-slate-400">—</span>
                    {/if}
                  </div>
                </td>
                <td class="py-3 px-4">
                  <span class="inline-flex items-center gap-1 text-xs font-bold text-slate-700 dark:text-slate-300">
                    <Store class="w-3.5 h-3.5 text-slate-400" />
                    {c.store_count}
                  </span>
                </td>
                <td class="py-3 px-4">
                  <div class="flex items-center gap-2">
                    <Switch checked={c.is_active} onCheckedChange={() => toggleStatus(c)} />
                    <button
                      type="button"
                      onclick={() => toggleFeatured(c)}
                      title={isBn ? "ফিচার্ড টগল" : "Toggle featured"}
                      class="p-1.5 rounded-lg transition-colors cursor-pointer {c.is_featured
                        ? 'text-amber-500 bg-amber-500/10'
                        : 'text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800'}"
                    >
                      <Star class="w-4 h-4 {c.is_featured ? 'fill-amber-500' : ''}" />
                    </button>
                  </div>
                </td>
                <td class="py-3 px-4 text-right">
                  <div class="inline-flex items-center gap-1">
                    <button
                      type="button"
                      onclick={() => openProductsModal(c)}
                      class="px-2.5 py-1.5 rounded-xl text-xs font-bold text-emerald-700 dark:text-emerald-400 bg-emerald-500/10 hover:bg-emerald-500/20 transition-colors cursor-pointer inline-flex items-center gap-1"
                      title={isBn ? "প্রোডাক্ট যোগ করুন" : "Manage Products"}
                    >
                      <Package class="w-3.5 h-3.5" />
                      <span>{isBn ? "প্রোডাক্ট" : "Products"}</span>
                    </button>
                    <button
                      type="button"
                      onclick={() => openEdit(c)}
                      class="p-2 rounded-xl text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors cursor-pointer"
                      title={isBn ? "এডিট" : "Edit"}
                    >
                      <Pencil class="w-4 h-4" />
                    </button>
                    <button
                      type="button"
                      onclick={() => deleteCuisine(c)}
                      class="p-2 rounded-xl text-rose-500 hover:bg-rose-500/10 transition-colors cursor-pointer"
                      title={isBn ? "ডিলিট" : "Delete"}
                    >
                      <Trash2 class="w-4 h-4" />
                    </button>
                  </div>
                </td>
              </tr>
            {/each}
          {/if}
        </tbody>
      </table>
    </div>
  </div>
</div>

<!-- Create / Edit Cuisine Modal -->
{#if modalOpen}
  <div class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <button
      type="button"
      aria-label="Close modal"
      class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
      onclick={() => (modalOpen = false)}
    ></button>

    <div class="relative z-10 w-full max-w-2xl rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden max-h-[92vh] flex flex-col">
      <div class="px-6 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between">
        <h2 class="text-base font-black text-slate-900 dark:text-white">
          {modalMode === "create"
            ? isBn ? "নতুন কুইজিন তৈরি করুন" : "Create Cuisine"
            : isBn ? "কুইজিন এডিট করুন" : "Edit Cuisine"}
        </h2>
        <button
          type="button"
          onclick={() => (modalOpen = false)}
          class="p-1.5 rounded-xl text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <form onsubmit={saveCuisine} class="p-6 space-y-4 overflow-y-auto">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label for="c-name" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
              Name (English) *
            </label>
            <Input id="c-name" bind:value={fName} placeholder="e.g. Bangladeshi" required />
          </div>
          <div>
            <label for="c-name-bn" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
              Name (বাংলা)
            </label>
            <Input id="c-name-bn" bind:value={fNameBn} placeholder="যেমন: বাংলাদেশী" />
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label for="c-icon" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
              Icon URL (WebP)
            </label>
            <Input id="c-icon" bind:value={fIconUrl} placeholder="https://.../icon.webp" />
          </div>
          <div>
            <label for="c-cover" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
              Cover Banner URL (WebP)
            </label>
            <Input id="c-cover" bind:value={fCoverUrl} placeholder="https://.../cover.webp" />
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label for="c-desc" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
              Description (English)
            </label>
            <Input id="c-desc" bind:value={fDescription} placeholder="Authentic traditional flavors..." />
          </div>
          <div>
            <label for="c-desc-bn" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
              Description (বাংলা)
            </label>
            <Input id="c-desc-bn" bind:value={fDescriptionBn} placeholder="ঐতিহ্যবাহী স্বাদ ও রান্না..." />
          </div>
        </div>

        <div class="grid grid-cols-2 sm:grid-cols-4 gap-4 items-end">
          <div>
            <label for="c-color" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
              Color Hex
            </label>
            <div class="flex items-center gap-2">
              <input id="c-color" type="color" bind:value={fColorHex} class="w-10 h-9 rounded-lg border border-slate-200 cursor-pointer" />
              <Input bind:value={fColorHex} class="font-mono text-xs" />
            </div>
          </div>
          <div>
            <label for="c-sort" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
              Sort Order
            </label>
            <Input id="c-sort" type="number" bind:value={fSortOrder} />
          </div>
          <div class="flex items-center gap-2 pb-2">
            <Switch checked={fIsActive} onCheckedChange={(v) => (fIsActive = v)} />
            <span class="text-xs font-bold text-slate-700 dark:text-slate-300">Active</span>
          </div>
          <div class="flex items-center gap-2 pb-2">
            <Switch checked={fIsFeatured} onCheckedChange={(v) => (fIsFeatured = v)} />
            <span class="text-xs font-bold text-slate-700 dark:text-slate-300">Featured</span>
          </div>
        </div>

        <!-- Suggested Categories -->
        <div class="pt-2 border-t border-slate-100 dark:border-slate-800 space-y-2">
          <p class="text-xs font-bold text-slate-700 dark:text-slate-300">
            {isBn ? "সাজেস্টেড ক্যাটাগরি (মার্চেন্টদের অটো-সাজেস্ট দেখাবে)" : "Suggested Categories (Auto-suggested to merchants)"}
          </p>
          <div class="flex flex-wrap gap-1.5">
            {#each fSuggestions as sug, i}
              <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 text-xs font-bold">
                <span>{sug.category_name}{sug.category_name_bn ? ` (${sug.category_name_bn})` : ""}</span>
                <button type="button" onclick={() => removeSuggestion(i)} class="hover:text-rose-500 cursor-pointer">
                  <X class="w-3 h-3" />
                </button>
              </span>
            {/each}
          </div>
          <div class="flex flex-col sm:flex-row gap-2">
            <Input bind:value={newSugEn} placeholder="Category EN (e.g. Biryani)" class="flex-1" />
            <Input bind:value={newSugBn} placeholder="বাংলা (যেমন: বিরিয়ানি)" class="flex-1" />
            <Button type="button" variant="outline" size="sm" onclick={addSuggestion}>
              <Plus class="w-4 h-4 mr-1" /> {isBn ? "যোগ" : "Add"}
            </Button>
          </div>
        </div>

        <div class="pt-4 border-t border-slate-100 dark:border-slate-800 flex justify-end gap-2">
          <Button type="button" variant="outline" onclick={() => (modalOpen = false)}>
            {isBn ? "বাতিল" : "Cancel"}
          </Button>
          <Button type="submit" disabled={saving} class="bg-emerald-600 hover:bg-emerald-700 text-white font-bold">
            <Save class="w-4 h-4 mr-1.5" />
            {saving ? (isBn ? "সেভ হচ্ছে..." : "Saving...") : (isBn ? "সংরক্ষণ করুন" : "Save Cuisine")}
          </Button>
        </div>
      </form>
    </div>
  </div>
{/if}

<!-- Manage Cuisine Products Modal -->
{#if prodModalOpen && prodCuisine}
  <div class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <button
      type="button"
      aria-label="Close products modal"
      class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
      onclick={() => (prodModalOpen = false)}
    ></button>

    <div class="relative z-10 w-full max-w-xl rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden max-h-[88vh] flex flex-col">
      <div class="px-6 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between">
        <div>
          <h2 class="text-base font-black text-slate-900 dark:text-white">
            {isBn ? `"${prodCuisine.name}" কুইজিনে প্রোডাক্ট যোগ করুন` : `Assign Products to "${prodCuisine.name}"`}
          </h2>
          <p class="text-xs text-slate-500">{selectedProdIds.length} {isBn ? "টি সিলেক্টেড" : "selected"}</p>
        </div>
        <button type="button" onclick={() => (prodModalOpen = false)} class="p-1.5 rounded-xl text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer">
          <X class="w-4 h-4" />
        </button>
      </div>

      <div class="p-4 border-b border-slate-100 dark:border-slate-800">
        <Input bind:value={prodSearch} placeholder={isBn ? "প্রোডাক্ট বা স্টোরের নাম দিয়ে খুঁজুন..." : "Search products or stores..."} />
      </div>

      <div class="p-4 overflow-y-auto flex-1 space-y-2">
        {#if prodLoading}
          <p class="py-8 text-center text-xs text-slate-400">{isBn ? "লোড হচ্ছে..." : "Loading products..."}</p>
        {:else if filteredModalProducts.length === 0}
          <p class="py-8 text-center text-xs text-slate-400">{isBn ? "কোনো প্রোডাক্ট পাওয়া যায়নি" : "No products found"}</p>
        {:else}
          {#each filteredModalProducts as p (p.id)}
            {@const checked = selectedProdIds.includes(p.id)}
            <label class="flex items-center gap-3 p-2.5 rounded-xl border cursor-pointer transition-colors {checked ? 'border-emerald-500 bg-emerald-500/5' : 'border-slate-200 dark:border-slate-800'}">
              <input
                type="checkbox"
                {checked}
                onchange={() => {
                  selectedProdIds = checked
                    ? selectedProdIds.filter((x) => x !== p.id)
                    : [...selectedProdIds, p.id];
                }}
                class="w-4 h-4 accent-emerald-600"
              />
              <div class="w-9 h-9 rounded-lg bg-slate-100 dark:bg-slate-800 overflow-hidden shrink-0">
                {#if p.image_url}
                  <img src={p.image_url} alt={p.name} class="w-full h-full object-cover" />
                {/if}
              </div>
              <div class="min-w-0 flex-1">
                <p class="text-xs font-bold text-slate-900 dark:text-white truncate">{p.name}</p>
                {#if p.store_name}
                  <p class="text-[11px] text-slate-500 truncate">{p.store_name}</p>
                {/if}
              </div>
            </label>
          {/each}
        {/if}
      </div>

      <div class="px-6 py-4 border-t border-slate-100 dark:border-slate-800 flex justify-end gap-2">
        <Button type="button" variant="outline" onclick={() => (prodModalOpen = false)}>
          {isBn ? "বাতিল" : "Cancel"}
        </Button>
        <Button type="button" onclick={saveCuisineProducts} disabled={prodSaving} class="bg-emerald-600 hover:bg-emerald-700 text-white font-bold">
          <Save class="w-4 h-4 mr-1.5" />
          {prodSaving ? (isBn ? "সেভ হচ্ছে..." : "Saving...") : (isBn ? "সংরক্ষণ করুন" : "Save Products")}
        </Button>
      </div>
    </div>
  </div>
{/if}
