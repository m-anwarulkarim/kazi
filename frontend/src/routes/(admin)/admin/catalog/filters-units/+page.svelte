<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import {
    SlidersHorizontal,
    Layers,
    Plus,
    Trash2,
    CheckCircle2,
    Circle,
    Loader2,
  } from "lucide-svelte";

  interface CatalogFilter {
    id: string;
    slug: string;
    label: string;
    label_bn?: string;
    filter_type: string;
    tag_value: string;
    icon_name: string;
    sort_order: number;
    is_active: boolean;
  }

  interface UnitItem {
    id: string;
    group_id: string;
    code: string;
    label: string;
    label_bn?: string;
    sort_order: number;
    is_active: boolean;
  }

  interface UnitGroup {
    id: string;
    slug: string;
    name: string;
    name_bn?: string;
    sort_order: number;
    is_active: boolean;
    units: UnitItem[];
  }

  let isBn = $derived(i18n.isBangla);
  let activeTab = $state<"filters" | "units">("filters");
  let loading = $state(true);

  let filters = $state<CatalogFilter[]>([]);
  let unitGroups = $state<UnitGroup[]>([]);

  // New filter form
  let fLabel = $state("");
  let fLabelBn = $state("");
  let fType = $state<"dietary" | "attribute" | "sort">("dietary");
  let fTagValue = $state("");
  let fSaving = $state(false);

  // New unit group / unit forms
  let gName = $state("");
  let gNameBn = $state("");
  let gSaving = $state(false);

  let uGroupId = $state("");
  let uCode = $state("");
  let uLabel = $state("");
  let uLabelBn = $state("");
  let uSaving = $state(false);

  async function loadAll() {
    loading = true;
    try {
      const [fRes, uRes] = await Promise.all([
        api.get<CatalogFilter[]>("/admin/catalog-meta/filters"),
        api.get<UnitGroup[]>("/admin/catalog-meta/unit-groups"),
      ]);
      if (fRes.success && Array.isArray(fRes.data)) filters = fRes.data;
      if (uRes.success && Array.isArray(uRes.data)) {
        unitGroups = uRes.data;
        if (!uGroupId && unitGroups.length > 0) uGroupId = unitGroups[0].id;
      }
    } finally {
      loading = false;
    }
  }

  async function createFilter(e: SubmitEvent) {
    e.preventDefault();
    if (!fLabel.trim()) return;
    fSaving = true;
    try {
      const res = await api.post<CatalogFilter>("/admin/catalog-meta/filters", {
        label: fLabel.trim(),
        label_bn: fLabelBn.trim(),
        filter_type: fType,
        tag_value: fTagValue.trim(),
        sort_order: (filters.length + 1) * 10,
      });
      if (res.success) {
        toast.success(isBn ? "ফিল্টার যোগ হয়েছে" : "Filter added");
        fLabel = "";
        fLabelBn = "";
        fTagValue = "";
        await loadAll();
      } else {
        toast.error(res.error || "Failed to create filter");
      }
    } finally {
      fSaving = false;
    }
  }

  async function toggleFilter(f: CatalogFilter) {
    const res = await api.put(`/admin/catalog-meta/filters/${f.id}`, {
      is_active: !f.is_active,
    });
    if (res.success) {
      f.is_active = !f.is_active;
      filters = [...filters];
    }
  }

  async function deleteFilter(id: string) {
    const res = await api.delete(`/admin/catalog-meta/filters/${id}`);
    if (res.success) {
      filters = filters.filter((f) => f.id !== id);
      toast.success(isBn ? "ফিল্টার মুছে ফেলা হয়েছে" : "Filter deleted");
    }
  }

  async function createUnitGroup(e: SubmitEvent) {
    e.preventDefault();
    if (!gName.trim()) return;
    gSaving = true;
    try {
      const res = await api.post("/admin/catalog-meta/unit-groups", {
        name: gName.trim(),
        name_bn: gNameBn.trim(),
        sort_order: (unitGroups.length + 1) * 10,
      });
      if (res.success) {
        toast.success(isBn ? "ইউনিট গ্রুপ তৈরি হয়েছে" : "Unit group created");
        gName = "";
        gNameBn = "";
        await loadAll();
      } else {
        toast.error(res.error || "Failed");
      }
    } finally {
      gSaving = false;
    }
  }

  async function createUnit(e: SubmitEvent) {
    e.preventDefault();
    if (!uGroupId || !uCode.trim() || !uLabel.trim()) return;
    uSaving = true;
    try {
      const res = await api.post("/admin/catalog-meta/units", {
        group_id: uGroupId,
        code: uCode.trim(),
        label: uLabel.trim(),
        label_bn: uLabelBn.trim(),
      });
      if (res.success) {
        toast.success(isBn ? "ইউনিট যোগ হয়েছে" : "Unit added");
        uCode = "";
        uLabel = "";
        uLabelBn = "";
        await loadAll();
      } else {
        toast.error(res.error || "Failed");
      }
    } finally {
      uSaving = false;
    }
  }

  async function deleteUnit(id: string) {
    const res = await api.delete(`/admin/catalog-meta/units/${id}`);
    if (res.success) {
      await loadAll();
      toast.success(isBn ? "ইউনিট মুছে ফেলা হয়েছে" : "Unit deleted");
    }
  }

  onMount(loadAll);
</script>

<svelte:head>
  <title>{isBn ? "ফিল্টার ও ইউনিট ম্যানেজার" : "Filters & Units Manager"} | KAZI Admin</title>
</svelte:head>

<div class="p-4 sm:p-6 max-w-6xl mx-auto space-y-5">
  <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
    <div>
      <h1 class="text-xl font-black text-slate-900 dark:text-white">
        {isBn ? "ডাইনামিক ফিল্টার ও ইউনিট ম্যানেজার" : "Dynamic Filters & Unit Groups"}
      </h1>
      <p class="text-xs text-slate-500 mt-0.5">
        {isBn
          ? "কোড পরিবর্তন ছাড়াই অ্যাডমিন প্যানেল থেকে ডায়েটারি ফিল্টার ও প্রোডাক্ট ইউনিট নিয়ন্ত্রণ করুন"
          : "Manage storefront dietary/sort filters and grouped product units without code changes"}
      </p>
    </div>

    <div class="inline-flex p-1 rounded-xl bg-slate-100 dark:bg-slate-800 border border-slate-200 dark:border-slate-700">
      <button
        type="button"
        onclick={() => (activeTab = "filters")}
        class="px-3.5 py-1.5 rounded-lg text-xs font-bold flex items-center gap-1.5 cursor-pointer {activeTab ===
        'filters'
          ? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-xs'
          : 'text-slate-600 dark:text-slate-300'}"
      >
        <SlidersHorizontal class="w-3.5 h-3.5" />
        {isBn ? "স্টোর ফিল্টার" : "Store Filters"} ({filters.length})
      </button>
      <button
        type="button"
        onclick={() => (activeTab = "units")}
        class="px-3.5 py-1.5 rounded-lg text-xs font-bold flex items-center gap-1.5 cursor-pointer {activeTab ===
        'units'
          ? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-xs'
          : 'text-slate-600 dark:text-slate-300'}"
      >
        <Layers class="w-3.5 h-3.5" />
        {isBn ? "ইউনিট গ্রুপ" : "Unit Groups"} ({unitGroups.length})
      </button>
    </div>
  </div>

  {#if loading}
    <div class="py-16 flex items-center justify-center text-slate-400 gap-2 text-xs font-bold">
      <Loader2 class="w-4 h-4 animate-spin" />
      {isBn ? "লোড হচ্ছে..." : "Loading..."}
    </div>
  {:else if activeTab === "filters"}
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-5">
      <!-- Add Filter Form -->
      <form
        onsubmit={createFilter}
        class="lg:col-span-4 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-4 space-y-3 h-fit"
      >
        <h2 class="text-sm font-black text-slate-900 dark:text-white">
          {isBn ? "নতুন ফিল্টার যোগ করুন" : "Add New Filter"}
        </h2>
        <div class="space-y-1">
          <label for="f-label" class="text-[11px] font-bold text-slate-600">Label (English)</label>
          <input
            id="f-label"
            type="text"
            required
            bind:value={fLabel}
            placeholder="e.g. Halal, Kosher, Gluten-Free"
            class="w-full h-9 px-3 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700"
          />
        </div>
        <div class="space-y-1">
          <label for="f-label-bn" class="text-[11px] font-bold text-slate-600">Label (Bangla)</label>
          <input
            id="f-label-bn"
            type="text"
            bind:value={fLabelBn}
            placeholder="যেমন: হালাল"
            class="w-full h-9 px-3 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700"
          />
        </div>
        <div class="grid grid-cols-2 gap-2">
          <div class="space-y-1">
            <label for="f-type" class="text-[11px] font-bold text-slate-600">Type</label>
            <select
              id="f-type"
              bind:value={fType}
              class="w-full h-9 px-2.5 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700"
            >
              <option value="dietary">Dietary</option>
              <option value="attribute">Attribute</option>
              <option value="sort">Sort</option>
            </select>
          </div>
          <div class="space-y-1">
            <label for="f-tag" class="text-[11px] font-bold text-slate-600">Tag Value</label>
            <input
              id="f-tag"
              type="text"
              bind:value={fTagValue}
              placeholder="halal / rating"
              class="w-full h-9 px-3 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700"
            />
          </div>
        </div>
        <button
          type="submit"
          disabled={fSaving}
          class="w-full h-9 rounded-xl bg-slate-900 dark:bg-[#00EB79] text-white dark:text-[#04110D] text-xs font-black flex items-center justify-center gap-1.5 cursor-pointer"
        >
          <Plus class="w-3.5 h-3.5" />
          {isBn ? "ফিল্টার সেভ করুন" : "Save Filter"}
        </button>
      </form>

      <!-- Filters List -->
      <div class="lg:col-span-8 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 divide-y divide-slate-100 dark:divide-slate-800">
        {#each filters as f}
          <div class="p-3.5 flex items-center justify-between gap-3">
            <div class="min-w-0">
              <p class="text-xs font-black text-slate-900 dark:text-white flex items-center gap-2">
                <span>{f.label}</span>
                {#if f.label_bn}
                  <span class="text-slate-400 font-semibold">({f.label_bn})</span>
                {/if}
                <span class="px-2 py-0.5 rounded-md bg-slate-100 dark:bg-slate-800 text-[10px] font-bold uppercase text-slate-500">
                  {f.filter_type}
                </span>
              </p>
              <p class="text-[11px] text-slate-400 mt-0.5">
                slug: <code>{f.slug}</code> · tag: <code>{f.tag_value}</code>
              </p>
            </div>
            <div class="flex items-center gap-2 shrink-0">
              <button
                type="button"
                onclick={() => toggleFilter(f)}
                class="px-2.5 py-1 rounded-lg text-[11px] font-bold flex items-center gap-1 cursor-pointer {f.is_active
                  ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
                  : 'bg-slate-100 dark:bg-slate-800 text-slate-500'}"
              >
                {#if f.is_active}
                  <CheckCircle2 class="w-3.5 h-3.5" /> Active
                {:else}
                  <Circle class="w-3.5 h-3.5" /> Hidden
                {/if}
              </button>
              <button
                type="button"
                onclick={() => deleteFilter(f.id)}
                class="p-1.5 rounded-lg text-slate-400 hover:text-rose-500 hover:bg-rose-50 dark:hover:bg-rose-950/40 cursor-pointer"
                aria-label="Delete filter"
              >
                <Trash2 class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        {/each}
      </div>
    </div>
  {:else}
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-5">
      <!-- Add Group & Unit Forms -->
      <div class="lg:col-span-4 space-y-4">
        <form
          onsubmit={createUnitGroup}
          class="rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-4 space-y-3"
        >
          <h2 class="text-sm font-black text-slate-900 dark:text-white">
            {isBn ? "নতুন ইউনিট গ্রুপ" : "Add Unit Group"}
          </h2>
          <input
            type="text"
            required
            bind:value={gName}
            placeholder="Group Name (e.g. Weight, Meal & Set)"
            class="w-full h-9 px-3 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700"
          />
          <input
            type="text"
            bind:value={gNameBn}
            placeholder="বাংলা নাম (যেমন: ওজন)"
            class="w-full h-9 px-3 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700"
          />
          <button
            type="submit"
            disabled={gSaving}
            class="w-full h-9 rounded-xl bg-slate-900 dark:bg-[#00EB79] text-white dark:text-[#04110D] text-xs font-black flex items-center justify-center gap-1.5 cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5" />
            {isBn ? "গ্রুপ যোগ করুন" : "Create Group"}
          </button>
        </form>

        <form
          onsubmit={createUnit}
          class="rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-4 space-y-3"
        >
          <h2 class="text-sm font-black text-slate-900 dark:text-white">
            {isBn ? "গ্রুপে সাব-ইউনিট যোগ করুন" : "Add Sub-Unit"}
          </h2>
          <select
            bind:value={uGroupId}
            class="w-full h-9 px-3 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700"
          >
            {#each unitGroups as g}
              <option value={g.id}>{g.name}</option>
            {/each}
          </select>
          <div class="grid grid-cols-2 gap-2">
            <input
              type="text"
              required
              bind:value={uCode}
              placeholder="Code (g, kg, pcs)"
              class="w-full h-9 px-3 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700"
            />
            <input
              type="text"
              required
              bind:value={uLabel}
              placeholder="Label (Gram)"
              class="w-full h-9 px-3 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700"
            />
          </div>
          <input
            type="text"
            bind:value={uLabelBn}
            placeholder="বাংলা লেবেল (যেমন: গ্রাম)"
            class="w-full h-9 px-3 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700"
          />
          <button
            type="submit"
            disabled={uSaving}
            class="w-full h-9 rounded-xl bg-emerald-600 text-white text-xs font-black flex items-center justify-center gap-1.5 cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5" />
            {isBn ? "ইউনিট যোগ করুন" : "Add Unit"}
          </button>
        </form>
      </div>

      <!-- Unit Groups Grid -->
      <div class="lg:col-span-8 grid grid-cols-1 sm:grid-cols-2 gap-4">
        {#each unitGroups as g}
          <div class="rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-4 space-y-3">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-sm font-black text-slate-900 dark:text-white">{g.name}</h3>
                {#if g.name_bn}
                  <p class="text-[11px] text-slate-400">{g.name_bn}</p>
                {/if}
              </div>
              <span class="text-[10px] font-bold px-2 py-0.5 rounded-md bg-slate-100 dark:bg-slate-800 text-slate-500">
                {g.units?.length || 0} units
              </span>
            </div>
            <div class="flex flex-wrap gap-1.5">
              {#each g.units || [] as u}
                <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-xs font-bold text-slate-700 dark:text-slate-200">
                  <span>{u.label}</span>
                  <code class="text-[10px] text-slate-400">({u.code})</code>
                  <button
                    type="button"
                    onclick={() => deleteUnit(u.id)}
                    class="text-slate-400 hover:text-rose-500 cursor-pointer"
                    aria-label="Delete unit"
                  >
                    <Trash2 class="w-3 h-3" />
                  </button>
                </span>
              {/each}
            </div>
          </div>
        {/each}
      </div>
    </div>
  {/if}
</div>
