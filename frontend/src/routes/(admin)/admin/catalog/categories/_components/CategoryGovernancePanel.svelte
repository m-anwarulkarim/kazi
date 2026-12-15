<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { country } from "$lib/stores/country.svelte";
  import { formatNumber, t } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import {
    ShieldCheck,
    Unlock,
    GitBranch,
    Lock,
    CheckCircle2,
    Sparkles,
    Send,
    Search,
    Store,
    AlertTriangle,
    Plus,
    X,
    RefreshCw,
    Layers,
    Globe,
    MapPin,
    RotateCcw,
  } from "lucide-svelte";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Switch } from "$lib/components/ui/switch/index.js";
  import * as Select from "$lib/components/ui/select/index.js";
  import type {
    AdminRootProtection,
    CategoryGovernanceOverview,
    CategoryGovernancePolicy,
    CountryCategoryPolicySummary,
    MerchantCategoryGovernanceItem,
    MerchantCategoryMode,
    MerchantOverrideMode,
  } from "../_lib/types";

  let {
    policyMode = $bindable<MerchantCategoryMode>("full_access"),
    onRootsPushed,
  }: {
    policyMode?: MerchantCategoryMode;
    onRootsPushed?: () => Promise<void> | void;
  } = $props();

  let loading = $state(true);
  let savingPolicy = $state(false);
  let savingMerchantId = $state<string | null>(null);

  let policy = $state<CategoryGovernancePolicy>({
    default_merchant_mode: "full_access",
    admin_root_protection: "lock_both",
    protect_admin_roots: true,
    allow_merchant_reorder: true,
    allow_merchant_icon_upload: true,
  });

  let selectedCountryScope = $state<string>("global"); // "global" | country UUID
  let countryPolicies = $state<CountryCategoryPolicySummary[]>([]);
  let merchants = $state<MerchantCategoryGovernanceItem[]>([]);

  let availableCountries = $derived(
    country.countries.filter((c) => c.id && c.id.length > 0),
  );
  let selectedCountryLabel = $derived.by(() => {
    if (selectedCountryScope === "global") return "Global Fallback (All Markets)";
    const found = availableCountries.find((c) => c.id === selectedCountryScope);
    return found ? `${found.name} (${found.code})` : "Global Fallback (All Markets)";
  });
  let currentRootProtection = $derived<AdminRootProtection>(
    policy.admin_root_protection ||
      (policy.protect_admin_roots ? "lock_both" : "unlocked"),
  );

  // Per-merchant filter state
  let merchantSearch = $state("");
  let merchantFilter = $state<"all" | "overridden" | "missing_roots">("all");

  // Smart Root Seeder state
  let targetScope = $state<"single" | "vertical" | "all">("vertical");
  let targetVertical = $state<"food" | "grocery_mart" | "pharmacy">("food");
  let targetMerchantId = $state<string>("");
  let lockPushedRoots = $state(true);
  let pushingRoots = $state(false);

  interface SeedChip {
    name: string;
    name_bn?: string;
  }

  const PRESET_TEMPLATES: Record<string, { label: string; items: SeedChip[] }> = {
    food: {
      label: "Restaurant & Food Set (6 Roots)",
      items: [
        { name: "Popular & Bestsellers" },
        { name: "Main Course & Rice" },
        { name: "Starters & Snacks" },
        { name: "Combos & Family Deals" },
        { name: "Desserts & Sweets" },
        { name: "Drinks & Beverages" },
      ],
    },
    grocery_mart: {
      label: "Grocery & Mart Set (6 Roots)",
      items: [
        { name: "Fresh Produce" },
        { name: "Dairy, Bread & Eggs" },
        { name: "Rice, Oil & Staples" },
        { name: "Snacks & Beverages" },
        { name: "Personal Care" },
        { name: "Home & Cleaning" },
      ],
    },
    pharmacy: {
      label: "Pharmacy & Health Set (5 Roots)",
      items: [
        { name: "OTC & Fever Care" },
        { name: "Prescription Medicines" },
        { name: "Vitamins & Supplements" },
        { name: "Baby & Mother Care" },
        { name: "Medical Devices & First Aid" },
      ],
    },
  };

  let seedList = $state<SeedChip[]>([...PRESET_TEMPLATES.food.items]);
  let customRootName = $state("");

  async function loadGovernance(scopeOverride?: string) {
    const scope = scopeOverride ?? selectedCountryScope;
    loading = true;
    try {
      const qs =
        scope && scope !== "global"
          ? `?country_id=${encodeURIComponent(scope)}`
          : "";
      const res = await api.get<CategoryGovernanceOverview>(
        `/admin/catalog/category-governance${qs}`,
      );
      if (res.success && res.data) {
        policy = {
          ...res.data.policy,
          admin_root_protection:
            res.data.policy.admin_root_protection ||
            (res.data.policy.protect_admin_roots ? "lock_both" : "unlocked"),
        };
        policyMode = res.data.policy.default_merchant_mode;
        countryPolicies = res.data.country_policies || [];
        merchants = res.data.merchants || [];
        if (!targetMerchantId && merchants.length > 0) {
          targetMerchantId = merchants[0].merchant_id;
        }
      }
    } catch {
      toast.error(
        t('ui_could_not_load_category_governance'),
      );
    } finally {
      loading = false;
    }
  }

  onMount(async () => {
    await country.init();
    const active = availableCountries.find((c) => c.code === country.current?.code);
    if (active?.id) {
      selectedCountryScope = active.id;
    }
    await loadGovernance(selectedCountryScope);
  });

  async function saveGlobalPolicy(nextPatch?: Partial<CategoryGovernancePolicy>) {
    const mergedProtection: AdminRootProtection =
      nextPatch?.admin_root_protection ??
      (nextPatch?.protect_admin_roots !== undefined
        ? nextPatch.protect_admin_roots
          ? "lock_both"
          : "unlocked"
        : currentRootProtection);
    const next: CategoryGovernancePolicy = {
      ...policy,
      ...nextPatch,
      admin_root_protection: mergedProtection,
      protect_admin_roots: mergedProtection !== "unlocked",
      country_id: selectedCountryScope !== "global" ? selectedCountryScope : null,
    };
    policy = next;
    policyMode = next.default_merchant_mode;
    savingPolicy = true;
    try {
      const res = await api.put<CategoryGovernancePolicy>(
        "/admin/catalog/category-governance",
        next,
      );
      if (res.success) {
        if (res.data) {
          policy = {
            ...res.data,
            admin_root_protection:
              res.data.admin_root_protection ||
              (res.data.protect_admin_roots ? "lock_both" : "unlocked"),
          };
        }
        await loadGovernance(selectedCountryScope);
        toast.success(
          next.reset_to_global
            ? "Country policy reset to Global Fallback"
            : t('ui_category_governance_policy_saved'),
        );
      } else {
        toast.error(res.error || (t('save_failed')));
      }
    } catch {
      toast.error(t('p4_server_error'));
    } finally {
      savingPolicy = false;
    }
  }

  async function setMerchantOverride(
    m: MerchantCategoryGovernanceItem,
    mode: MerchantOverrideMode,
  ) {
    savingMerchantId = m.merchant_id;
    const prevOverride = m.override_mode;
    const prevEffective = m.effective_mode;

    m.override_mode = mode;
    m.effective_mode =
      mode === "inherit" ? policy.default_merchant_mode : mode;

    try {
      const res = await api.put(
        `/admin/catalog/category-governance/merchants/${m.merchant_id}`,
        { mode, note: m.note || "" },
      );
      if (res.success) {
        toast.success(
          t('ui_updated_category_permission_for', { p0: m.business_name }),
        );
      } else {
        m.override_mode = prevOverride;
        m.effective_mode = prevEffective;
        toast.error(res.error || (t('ui_update_failed_2')));
      }
    } catch {
      m.override_mode = prevOverride;
      m.effective_mode = prevEffective;
      toast.error(t('ui_update_failed_2'));
    } finally {
      savingMerchantId = null;
    }
  }

  function applyPreset(key: string) {
    const p = PRESET_TEMPLATES[key];
    if (p) {
      seedList = [...p.items];
      if (key === "food" || key === "grocery_mart" || key === "pharmacy") {
        targetVertical = key;
      }
    }
  }

  function addCustomSeed() {
    const name = customRootName.trim();
    if (name.length < 2) {
      toast.error(
        t('ui_enter_at_least_2_characters_for_the_catego'),
      );
      return;
    }
    if (seedList.some((s) => s.name.toLowerCase() === name.toLowerCase())) {
      toast.error(t('ui_already_in_list'));
      return;
    }
    seedList = [...seedList, { name }];
    customRootName = "";
  }

  function removeSeed(idx: number) {
    seedList = seedList.filter((_, i) => i !== idx);
  }

  async function pushRootsNow(overrideSingleMerchantId?: string) {
    if (seedList.length === 0) {
      toast.error(
        t('ui_add_at_least_one_root_category'),
      );
      return;
    }
    const scope = overrideSingleMerchantId ? "single" : targetScope;
    const mid = overrideSingleMerchantId || targetMerchantId;
    if (scope === "single" && !mid) {
      toast.error(t('ui_select_a_store'));
      return;
    }

    pushingRoots = true;
    try {
      const res = await api.post<{
        stores_targeted: number;
        created_count: number;
        skipped_count: number;
      }>("/admin/catalog/category-governance/push-roots", {
        target_scope: scope,
        merchant_id: scope === "single" ? mid : undefined,
        vertical: scope === "vertical" ? targetVertical : undefined,
        lock_roots: lockPushedRoots,
        categories: seedList,
      });

      if (res.success && res.data) {
        toast.success(
          t('ui_pushed_root_categories_across_stores', { p0: res.data.stores_targeted, p1: res.data.created_count }),
        );
        await loadGovernance();
        await onRootsPushed?.();
      } else {
        toast.error(res.error || (t('ui_failed_to_push_roots')));
      }
    } catch {
      toast.error(t('ui_failed_to_push_roots'));
    } finally {
      pushingRoots = false;
    }
  }

  const missingRootsStoresCount = $derived(
    merchants.filter(
      (m) => m.effective_mode === "subcategories_only" && m.root_count === 0,
    ).length,
  );
  const overriddenCount = $derived(
    merchants.filter((m) => m.override_mode !== "inherit").length,
  );

  const filteredMerchants = $derived.by(() => {
    let list = merchants;
    if (merchantFilter === "overridden") {
      list = list.filter((m) => m.override_mode !== "inherit");
    } else if (merchantFilter === "missing_roots") {
      list = list.filter(
        (m) => m.effective_mode === "subcategories_only" && m.root_count === 0,
      );
    }
    const q = merchantSearch.trim().toLowerCase();
    if (q) {
      list = list.filter(
        (m) =>
          m.business_name.toLowerCase().includes(q) ||
          m.business_type.toLowerCase().includes(q),
      );
    }
    return list;
  });

  const MODE_CARDS: Array<{
    mode: MerchantCategoryMode;
    title: string;
    desc: string;
    tag: string;
    icon: any;
    accent: string;
  }> = [
    {
      mode: "full_access",
      title: "Full Access (Root + Sub-Categories)",
      desc:
        "Merchants can freely create, edit, and delete both root and sub-categories in their store (except admin-locked categories).",
      tag: "Self-Service",
      icon: Unlock,
      accent: "emerald",
    },
    {
      mode: "subcategories_only",
      title: "Admin Roots Only · Merchant Sub-Categories",
      desc:
        "Only Admins create root categories. Merchants cannot create, edit, or delete roots, but can freely create sub-categories under them!",
      tag: "Smart Hybrid",
      icon: GitBranch,
      accent: "indigo",
    },
    {
      mode: "read_only",
      title: "Admin Controlled (Merchant Read-Only)",
      desc:
        "Merchants cannot create or modify any category. They can only assign items to categories created by Admin.",
      tag: "Strict Lock",
      icon: Lock,
      accent: "amber",
    },
  ];
</script>

<div class="space-y-6">
  <!-- 1. Global Master Mode Cards -->
  <Card
    class="rounded-3xl border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs overflow-hidden"
  >
    <div
      class="px-6 py-5 border-b border-slate-100 dark:border-slate-800 flex flex-wrap items-center justify-between gap-3 bg-gradient-to-r from-slate-50 via-white to-emerald-50/40 dark:from-slate-900 dark:via-slate-900 dark:to-emerald-950/20"
    >
      <div class="flex items-center gap-3">
        <div
          class="w-10 h-10 rounded-2xl bg-emerald-500/15 text-emerald-600 dark:text-[#00EB79] flex items-center justify-center shrink-0"
        >
          <ShieldCheck class="w-5 h-5" />
        </div>
        <div>
          <h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">
            {t('ui_master_category_permission_policy_default_')}
          </h2>
          <p class="text-xs text-slate-500 dark:text-slate-400">
            {t('ui_choose_whether_merchants_can_create_root_c')}
          </p>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <div class="w-60">
          <Select.Root
            type="single"
            value={selectedCountryScope}
            onValueChange={(v) => {
              selectedCountryScope = v || "global";
              void loadGovernance(selectedCountryScope);
            }}
          >
            <Select.Trigger class="h-9 w-full rounded-xl text-xs font-bold">
              <span class="flex items-center gap-1.5 truncate">
                {#if selectedCountryScope === "global"}
                  <Globe class="w-3.5 h-3.5 text-indigo-500 shrink-0" />
                {:else}
                  <MapPin class="w-3.5 h-3.5 text-emerald-500 shrink-0" />
                {/if}
                <span class="truncate">{selectedCountryLabel}</span>
              </span>
            </Select.Trigger>
            <Select.Content class="max-h-72 overflow-y-auto">
              <Select.Item value="global" label="Global Fallback (All Markets)">
                Global Fallback (All Markets)
              </Select.Item>
              {#each availableCountries as c (c.id)}
                {@const hasOverride = countryPolicies.some((cp) => cp.country_id === c.id)}
                <Select.Item value={c.id} label="{c.name} ({c.code})">
                  {c.name} ({c.code}){hasOverride ? " • Custom" : ""}
                </Select.Item>
              {/each}
            </Select.Content>
          </Select.Root>
        </div>

        {#if selectedCountryScope !== "global" && !policy.inherited_from_global}
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={savingPolicy}
            onclick={() => saveGlobalPolicy({ reset_to_global: true })}
            class="h-9 rounded-xl text-xs gap-1.5 cursor-pointer"
            title="Remove country override and inherit Global Fallback"
          >
            <RotateCcw class="w-3.5 h-3.5" />
            Reset to Global
          </Button>
        {:else if selectedCountryScope !== "global" && policy.inherited_from_global}
          <span class="rounded-full bg-slate-100 dark:bg-slate-800 px-2.5 py-1 text-[11px] font-bold text-slate-600 dark:text-slate-300">
            Inheriting Global
          </span>
        {/if}

        <Button
          type="button"
          variant="outline"
          size="sm"
        onclick={() => loadGovernance()}
        disabled={loading || savingPolicy}
        class="rounded-xl h-9 text-xs gap-1.5 cursor-pointer"
      >
        <RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
        <span>{t('refresh')}</span>
      </Button>
    </div>

    <CardContent class="p-6 space-y-6">
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
        {#each MODE_CARDS as card (card.mode)}
          {@const Icon = card.icon}
          {@const selected = policy.default_merchant_mode === card.mode}
          <button
            type="button"
            disabled={savingPolicy}
            onclick={() => saveGlobalPolicy({ default_merchant_mode: card.mode })}
            class="text-left rounded-2xl p-5 border-2 transition-all cursor-pointer relative flex flex-col justify-between gap-4 {selected
              ? 'border-[#5B4DFF] bg-[#5B4DFF]/[0.04] dark:bg-[#5B4DFF]/10 shadow-md shadow-[#5B4DFF]/10'
              : 'border-slate-200 dark:border-slate-800 hover:border-slate-300 dark:hover:border-slate-700 bg-white dark:bg-slate-900/60'}"
          >
            <div class="space-y-3">
              <div class="flex items-center justify-between gap-2">
                <div
                  class="w-10 h-10 rounded-xl flex items-center justify-center {selected
                    ? 'bg-[#5B4DFF] text-white'
                    : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300'}"
                >
                  <Icon class="w-5 h-5" />
                </div>
                <Badge
                  variant="outline"
                  class="text-[10px] font-bold {selected
                    ? 'border-[#5B4DFF]/40 bg-[#5B4DFF]/10 text-[#5B4DFF] dark:text-indigo-300'
                    : 'text-slate-500'}"
                >
                  {card.tag}
                </Badge>
              </div>

              <div>
                <h3 class="text-sm font-black text-slate-900 dark:text-white">
                  {card.title}
                </h3>
                <p class="text-xs text-slate-500 dark:text-slate-400 mt-1.5 leading-relaxed">
                  {card.desc}
                </p>
              </div>
            </div>

            <div class="flex items-center justify-between pt-3 border-t border-slate-100 dark:border-slate-800 text-xs font-bold">
              {#if selected}
                <span class="text-[#5B4DFF] dark:text-indigo-300 inline-flex items-center gap-1.5">
                  <CheckCircle2 class="w-4 h-4" />
                  {t('ui_currently_active')}
                </span>
              {:else}
                <span class="text-slate-400">
                  {t('ui_click_to_activate')}
                </span>
              {/if}
            </div>
          </button>
        {/each}
      </div>

      <!-- Fine-grained Protection Controls -->
      <div class="space-y-3 pt-2">
        <div
          class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-800/40 p-4 space-y-2.5"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <p class="text-xs font-bold text-slate-900 dark:text-white">
                Admin-Created Root Protection
              </p>
              <p class="text-[11px] text-slate-500 dark:text-slate-400">
                Choose whether merchants can rename/edit or delete Admin-created root categories.
              </p>
            </div>
          </div>
          <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
            {#each [
              { id: "lock_both" as const, label: "Lock Edit & Delete", desc: "Merchants cannot rename or delete Admin roots" },
              { id: "lock_delete_only" as const, label: "Lock Delete Only (Allow Edit)", desc: "Merchants may edit/rename roots, but never delete" },
              { id: "unlocked" as const, label: "Unlocked", desc: "Merchants can edit and delete Admin roots" }
            ] as opt (opt.id)}
              {@const active = currentRootProtection === opt.id}
              <button
                type="button"
                disabled={savingPolicy}
                onclick={() => saveGlobalPolicy({ admin_root_protection: opt.id, protect_admin_roots: opt.id !== "unlocked" })}
                class="rounded-xl border p-3 text-left transition-all cursor-pointer {active
                  ? 'border-[#5B4DFF] bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 ring-1 ring-[#5B4DFF]'
                  : 'border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 hover:border-slate-300'}"
              >
                <p class="text-xs font-bold text-slate-900 dark:text-white">{opt.label}</p>
                <p class="text-[10px] text-slate-500 dark:text-slate-400 mt-0.5">{opt.desc}</p>
              </button>
            {/each}
          </div>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
          <div
            class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-800/40 p-4 flex items-center justify-between gap-3"
          >
            <div class="space-y-0.5">
              <p class="text-xs font-bold text-slate-900 dark:text-white">
                {t('ui_allow_merchant_reordering')}
              </p>
              <p class="text-[11px] text-slate-500 dark:text-slate-400">
                {t('ui_allow_merchants_to_reorder_their_categorie')}
              </p>
            </div>
            <Switch
              checked={policy.allow_merchant_reorder}
              disabled={savingPolicy}
              onCheckedChange={(v) => saveGlobalPolicy({ allow_merchant_reorder: v })}
            />
          </div>

          <div
            class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-800/40 p-4 flex items-center justify-between gap-3"
          >
            <div class="space-y-0.5">
              <p class="text-xs font-bold text-slate-900 dark:text-white">
                {t('ui_allow_category_icon_upload')}
              </p>
              <p class="text-[11px] text-slate-500 dark:text-slate-400">
                {t('ui_allow_merchants_to_attach_icons_to_categor')}
              </p>
            </div>
            <Switch
              checked={policy.allow_merchant_icon_upload}
              disabled={savingPolicy}
              onCheckedChange={(v) =>
                saveGlobalPolicy({ allow_merchant_icon_upload: v })}
            />
          </div>
        </div>
      </div>
    </CardContent>
  </Card>

  <!-- 2. Smart 1-Click Root Category Template Seeder -->
  <Card
    class="rounded-3xl border-indigo-200/80 dark:border-indigo-500/25 bg-gradient-to-br from-indigo-50/50 via-white to-violet-50/40 dark:from-slate-900 dark:via-slate-900 dark:to-indigo-950/20 shadow-xs"
  >
    <CardContent class="p-6 space-y-5">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div class="flex items-start gap-3">
          <div
            class="w-10 h-10 rounded-2xl bg-[#5B4DFF] text-white flex items-center justify-center shrink-0 shadow-sm"
          >
            <Sparkles class="w-5 h-5" />
          </div>
          <div>
            <h3 class="text-base font-black text-slate-900 dark:text-white">
              {t('ui_lbl_1_click_smart_root_category_push')}
            </h3>
            <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
              {t('ui_instantly_push_locked_standard_root_catego')}
            </p>
          </div>
        </div>

        <!-- Preset Quick Loaders -->
        <div class="flex flex-wrap items-center gap-1.5">
          {#each Object.entries(PRESET_TEMPLATES) as [key, tpl] (key)}
            <button
              type="button"
              onclick={() => applyPreset(key)}
              class="px-3 py-1.5 rounded-xl text-[11px] font-bold border border-indigo-200 dark:border-indigo-500/30 bg-white dark:bg-slate-800 text-[#5B4DFF] dark:text-indigo-300 hover:bg-[#5B4DFF]/10 transition-colors cursor-pointer"
            >
              {tpl.label}
            </button>
          {/each}
        </div>
      </div>

      <!-- Editable Seed Chips -->
      <div
        class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 space-y-3"
      >
        <div class="flex flex-wrap gap-2">
          {#each seedList as item, idx (item.name)}
            <span
              class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-violet-50 dark:bg-violet-500/15 border border-violet-200 dark:border-violet-500/30 text-xs font-bold text-slate-800 dark:text-slate-100"
            >
              <Layers class="w-3.5 h-3.5 text-[#5B4DFF]" />
              <span>{item.name}</span>
              <button
                type="button"
                onclick={() => removeSeed(idx)}
                class="ml-0.5 text-slate-400 hover:text-rose-600 cursor-pointer"
                aria-label="Remove"
              >
                <X class="w-3.5 h-3.5" />
              </button>
            </span>
          {/each}
        </div>

        <!-- Add Custom Root Chip -->
        <div class="grid grid-cols-1 sm:grid-cols-12 gap-2 pt-2 border-t border-slate-100 dark:border-slate-800">
          <div class="sm:col-span-10">
            <Input
              bind:value={customRootName}
              placeholder="Root category name"
              class="h-9 text-xs rounded-xl"
            />
          </div>
          <div class="sm:col-span-2">
            <Button
              type="button"
              variant="outline"
              onclick={addCustomSeed}
              class="w-full h-9 rounded-xl text-xs font-bold gap-1 cursor-pointer"
            >
              <Plus class="w-3.5 h-3.5" />
              <span>{t('co_add')}</span>
            </Button>
          </div>
        </div>
      </div>

      <!-- Target Scope & Push Trigger -->
      <div class="grid grid-cols-1 md:grid-cols-12 gap-3 items-center">
        <div class="md:col-span-3">
          <Select.Root
            type="single"
            value={targetScope}
            onValueChange={(v) => {
              if (v === "vertical" || v === "single" || v === "all") targetScope = v;
            }}
          >
            <Select.Trigger class="w-full h-10 rounded-xl text-xs font-bold">
              {targetScope === "vertical"
                ? t('ui_all_stores_in_vertical')
                : targetScope === "single"
                  ? t('ui_single_specific_store')
                  : t('ui_every_store_on_platform')}
            </Select.Trigger>
            <Select.Content>
              <Select.Item value="vertical" label={t('ui_all_stores_in_vertical')}>
                {t('ui_all_stores_in_vertical')}
              </Select.Item>
              <Select.Item value="single" label={t('ui_single_specific_store')}>
                {t('ui_single_specific_store')}
              </Select.Item>
              <Select.Item value="all" label={t('ui_every_store_on_platform')}>
                {t('ui_every_store_on_platform')}
              </Select.Item>
            </Select.Content>
          </Select.Root>
        </div>

        <div class="md:col-span-4">
          {#if targetScope === "vertical"}
            <Select.Root
              type="single"
              value={targetVertical}
              onValueChange={(v) => {
                if (v === "food" || v === "grocery_mart" || v === "pharmacy") targetVertical = v;
              }}
            >
              <Select.Trigger class="w-full h-10 rounded-xl text-xs font-bold">
                {targetVertical === "food"
                  ? t('ui_food_restaurants')
                  : targetVertical === "grocery_mart"
                    ? t('ui_turbo_mart_grocery')
                    : t('ui_pharmacies')}
              </Select.Trigger>
              <Select.Content>
                <Select.Item value="food" label={t('ui_food_restaurants')}>
                  {t('ui_food_restaurants')}
                </Select.Item>
                <Select.Item value="grocery_mart" label={t('ui_turbo_mart_grocery')}>
                  {t('ui_turbo_mart_grocery')}
                </Select.Item>
                <Select.Item value="pharmacy" label={t('ui_pharmacies')}>
                  {t('ui_pharmacies')}
                </Select.Item>
              </Select.Content>
            </Select.Root>
          {:else if targetScope === "single"}
            <Select.Root
              type="single"
              value={targetMerchantId}
              onValueChange={(v) => (targetMerchantId = v || "")}
            >
              <Select.Trigger class="w-full h-10 rounded-xl text-xs font-bold">
                {merchants.find((m) => m.merchant_id === targetMerchantId)?.business_name || t('ui_select_a_store')}
              </Select.Trigger>
              <Select.Content class="max-h-72 overflow-y-auto">
                {#each merchants as m (m.merchant_id)}
                  <Select.Item value={m.merchant_id} label={m.business_name}>
                    {m.business_name}
                  </Select.Item>
                {/each}
              </Select.Content>
            </Select.Root>
          {:else}
            <div class="h-10 px-3 rounded-xl border border-dashed border-slate-300 dark:border-slate-700 flex items-center text-xs font-semibold text-slate-500">
              {t('ui_will_push_idempotently_to_all_stores', { p0: merchants.length })}
            </div>
          {/if}
        </div>

        <div class="md:col-span-2 flex items-center gap-2">
          <Switch
            checked={lockPushedRoots}
            onCheckedChange={(v) => (lockPushedRoots = v)}
          />
          <span class="text-xs font-bold text-slate-700 dark:text-slate-300">
            {t('ui_lock_roots')}
          </span>
        </div>

        <div class="md:col-span-3">
          <Button
            type="button"
            disabled={pushingRoots || seedList.length === 0}
            onclick={() => pushRootsNow()}
            class="w-full h-10 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-black gap-2 shadow-sm cursor-pointer"
          >
            {#if pushingRoots}
              <RefreshCw class="w-4 h-4 animate-spin" />
              <span>{t('ui_pushing')}</span>
            {:else}
              <Send class="w-4 h-4" />
              <span>{t('ui_push_root_categories')}</span>
            {/if}
          </Button>
        </div>
      </div>
    </CardContent>
  </Card>

  <!-- 3. Per-Merchant Override Table -->
  <Card
    class="rounded-3xl border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs overflow-hidden"
  >
    <div
      class="px-6 py-5 border-b border-slate-100 dark:border-slate-800 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
    >
      <div>
        <h3 class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
          <Store class="w-4.5 h-4.5 text-[#5B4DFF]" />
          <span>
            {t('ui_per_merchant_permission_overrides')}
          </span>
        </h3>
        <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
          {t('ui_grant_or_restrict_category_creation_for_in')}
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <div class="relative w-56">
          <Search
            class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
          />
          <Input
            bind:value={merchantSearch}
            placeholder={t('ui_search_store')}
            class="h-9 pl-8 text-xs rounded-xl"
          />
        </div>

        <div
          class="inline-flex rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 p-0.5 text-[11px] font-bold"
        >
          <button
            type="button"
            onclick={() => (merchantFilter = "all")}
            class="px-2.5 py-1.5 rounded-lg cursor-pointer {merchantFilter === 'all'
              ? 'bg-white dark:bg-slate-900 text-[#5B4DFF] shadow-2xs'
              : 'text-slate-500'}"
          >
            {t('ui_all_2', { p0: merchants.length })}
          </button>
          <button
            type="button"
            onclick={() => (merchantFilter = "overridden")}
            class="px-2.5 py-1.5 rounded-lg cursor-pointer {merchantFilter === 'overridden'
              ? 'bg-white dark:bg-slate-900 text-[#5B4DFF] shadow-2xs'
              : 'text-slate-500'}"
          >
            {t('ui_custom', { p0: overriddenCount })}
          </button>
          {#if missingRootsStoresCount > 0}
            <button
              type="button"
              onclick={() => (merchantFilter = "missing_roots")}
              class="px-2.5 py-1.5 rounded-lg cursor-pointer text-amber-600 dark:text-amber-400 {merchantFilter ===
              'missing_roots'
                ? 'bg-white dark:bg-slate-900 shadow-2xs'
                : ''}"
            >
              {t('ui_lbl_0_roots', { p0: missingRootsStoresCount })}
            </button>
          {/if}
        </div>
      </div>
    </div>

    <div class="overflow-x-auto">
      <table class="w-full text-xs">
        <thead class="bg-slate-50/80 dark:bg-slate-800/60 border-b border-slate-200/80 dark:border-slate-800">
          <tr>
            <th class="text-left font-bold text-slate-600 dark:text-slate-300 px-5 py-3">
              {t('ui_store')}
            </th>
            <th class="text-left font-bold text-slate-600 dark:text-slate-300 px-4 py-3">
              {t('ui_categories')}
            </th>
            <th class="text-left font-bold text-slate-600 dark:text-slate-300 px-4 py-3">
              {t('ui_effective_rule')}
            </th>
            <th class="text-right font-bold text-slate-600 dark:text-slate-300 px-5 py-3">
              {t('ui_permission_mode')}
            </th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100 dark:divide-slate-800">
          {#each filteredMerchants as m (m.merchant_id)}
            {@const needsRoots =
              m.effective_mode === "subcategories_only" && m.root_count === 0}
            <tr class="hover:bg-slate-50/60 dark:hover:bg-slate-800/30">
              <td class="px-5 py-3.5">
                <div class="font-bold text-sm text-slate-900 dark:text-white">
                  {m.business_name}
                </div>
                <div class="text-[11px] text-slate-400 capitalize">
                  {m.business_type.replace("_", " ")} · {m.status}
                </div>
              </td>

              <td class="px-4 py-3.5">
                <div class="flex flex-wrap items-center gap-1.5">
                  <Badge variant="outline" class="text-[11px] font-bold">
                    {formatNumber(m.root_count)} {t('ui_roots')}
                  </Badge>
                  <Badge variant="outline" class="text-[11px] text-sky-700 dark:text-sky-300 border-sky-200 dark:border-sky-500/30">
                    {formatNumber(m.sub_count)} {t('ui_subs')}
                  </Badge>
                  {#if needsRoots}
                    <button
                      type="button"
                      disabled={pushingRoots}
                      onclick={() => pushRootsNow(m.merchant_id)}
                      class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-amber-100 dark:bg-amber-500/20 text-amber-800 dark:text-amber-300 text-[10px] font-bold hover:bg-amber-200 cursor-pointer"
                      title={t('ui_push_root_template_to_this_store')}
                    >
                      <AlertTriangle class="w-3 h-3" />
                      <span>{t('ui_push_roots')}</span>
                    </button>
                  {/if}
                </div>
              </td>

              <td class="px-4 py-3.5">
                {#if m.effective_mode === "full_access"}
                  <Badge class="bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-500/30 text-[11px] font-bold gap-1">
                    <Unlock class="w-3 h-3" />
                    {t('ui_full_access')}
                  </Badge>
                {:else if m.effective_mode === "subcategories_only"}
                  <Badge class="bg-indigo-500/15 text-indigo-700 dark:text-indigo-300 border-indigo-500/30 text-[11px] font-bold gap-1">
                    <GitBranch class="w-3 h-3" />
                    {t('ui_sub_categories_only')}
                  </Badge>
                {:else}
                  <Badge class="bg-rose-500/15 text-rose-700 dark:text-rose-300 border-rose-500/30 text-[11px] font-bold gap-1">
                    <Lock class="w-3 h-3" />
                    {t('ui_read_only')}
                  </Badge>
                {/if}
              </td>

              <td class="px-5 py-3.5 text-right">
                <div
                  class="inline-flex flex-wrap items-center gap-1 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/80 p-1"
                >
                  {#each [
                    { k: "inherit", label: "Default" },
                    { k: "full_access", label: "Full" },
                    { k: "subcategories_only", label: "Sub Only" },
                    { k: "read_only", label: "Locked" },
                  ] as opt (opt.k)}
                    <button
                      type="button"
                      disabled={savingMerchantId === m.merchant_id}
                      onclick={() =>
                        setMerchantOverride(m, opt.k as MerchantOverrideMode)}
                      class="px-2.5 py-1 rounded-lg text-[11px] font-bold transition-all cursor-pointer {m.override_mode ===
                      opt.k
                        ? 'bg-[#5B4DFF] text-white shadow-2xs'
                        : 'text-slate-600 dark:text-slate-300 hover:bg-white dark:hover:bg-slate-700'}"
                    >
                      {opt.label}
                    </button>
                  {/each}
                </div>
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </Card>
</div>
