<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n, formatNumber } from "$lib/i18n/index.svelte.js";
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
  } from "lucide-svelte";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Switch } from "$lib/components/ui/switch/index.js";
  import type {
    CategoryGovernanceOverview,
    CategoryGovernancePolicy,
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

  const isBn = $derived(i18n.isBangla);

  let loading = $state(true);
  let savingPolicy = $state(false);
  let savingMerchantId = $state<string | null>(null);

  let policy = $state<CategoryGovernancePolicy>({
    default_merchant_mode: "full_access",
    protect_admin_roots: true,
    allow_merchant_reorder: true,
    allow_merchant_icon_upload: true,
  });

  let merchants = $state<MerchantCategoryGovernanceItem[]>([]);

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
    name_bn: string;
  }

  const PRESET_TEMPLATES: Record<string, { labelBn: string; labelEn: string; items: SeedChip[] }> = {
    food: {
      labelBn: "ফুড ও রেস্তোরাঁ সেট (৬টি রুট)",
      labelEn: "Restaurant & Food Set (6 Roots)",
      items: [
        { name: "Popular & Bestsellers", name_bn: "জনপ্রিয় ও বেস্টসেলার" },
        { name: "Main Course & Rice", name_bn: "মেইন কোর্স ও বিরিয়ানি" },
        { name: "Starters & Snacks", name_bn: "স্টার্টার ও স্ন্যাকস" },
        { name: "Combos & Family Deals", name_bn: "কম্বো ও ফ্যামিলি ডিল" },
        { name: "Desserts & Sweets", name_bn: "ডেজার্ট ও মিষ্টি" },
        { name: "Drinks & Beverages", name_bn: "পানীয় ও জুস" },
      ],
    },
    grocery_mart: {
      labelBn: "টার্বো মার্ট ও গ্রোসারি সেট (৬টি রুট)",
      labelEn: "Grocery & Mart Set (6 Roots)",
      items: [
        { name: "Fresh Produce", name_bn: "তাজা শাকসবজি ও ফল" },
        { name: "Dairy, Bread & Eggs", name_bn: "ডেইরি, ব্রেড ও ডিম" },
        { name: "Rice, Oil & Staples", name_bn: "চাল, তেল ও নিত্যপণ্য" },
        { name: "Snacks & Beverages", name_bn: "স্ন্যাকস ও পানীয়" },
        { name: "Personal Care", name_bn: "ব্যক্তিগত যত্ন" },
        { name: "Home & Cleaning", name_bn: "হোম ও ক্লিনিং" },
      ],
    },
    pharmacy: {
      labelBn: "ফার্মেসি ও হেলথ সেট (৫টি রুট)",
      labelEn: "Pharmacy & Health Set (5 Roots)",
      items: [
        { name: "OTC & Fever Care", name_bn: "সাধারণ ওষুধ ও জ্বর-সর্দি" },
        { name: "Prescription Medicines", name_bn: "প্রেসক্রিপশন ওষুধ" },
        { name: "Vitamins & Supplements", name_bn: "ভিটামিন ও সাপ্লিমেন্ট" },
        { name: "Baby & Mother Care", name_bn: "মা ও শিশু যত্ন" },
        { name: "Medical Devices & First Aid", name_bn: "মেডিকেল ডিভাইস ও ফার্স্ট এইড" },
      ],
    },
  };

  let seedList = $state<SeedChip[]>([...PRESET_TEMPLATES.food.items]);
  let customRootEn = $state("");
  let customRootBn = $state("");

  async function loadGovernance() {
    loading = true;
    try {
      const res = await api.get<CategoryGovernanceOverview>(
        "/admin/catalog/category-governance",
      );
      if (res.success && res.data) {
        policy = res.data.policy;
        policyMode = res.data.policy.default_merchant_mode;
        merchants = res.data.merchants || [];
        if (!targetMerchantId && merchants.length > 0) {
          targetMerchantId = merchants[0].merchant_id;
        }
      }
    } catch {
      toast.error(
        isBn
          ? "ক্যাটাগরি গভর্ন্যান্স ডাটা লোড করা যায়নি"
          : "Could not load category governance",
      );
    } finally {
      loading = false;
    }
  }

  onMount(loadGovernance);

  async function saveGlobalPolicy(nextPatch?: Partial<CategoryGovernancePolicy>) {
    const next: CategoryGovernancePolicy = { ...policy, ...nextPatch };
    policy = next;
    policyMode = next.default_merchant_mode;
    savingPolicy = true;
    try {
      const res = await api.put<CategoryGovernancePolicy>(
        "/admin/catalog/category-governance",
        next,
      );
      if (res.success) {
        // Refresh effective modes locally
        merchants = merchants.map((m) => ({
          ...m,
          effective_mode:
            m.override_mode === "inherit"
              ? next.default_merchant_mode
              : (m.override_mode as MerchantCategoryMode),
        }));
        toast.success(
          isBn
            ? "ক্যাটাগরি পারমিশন পলিসি সংরক্ষিত হয়েছে"
            : "Category governance policy saved",
        );
      } else {
        toast.error(res.error || (isBn ? "সংরক্ষণ ব্যর্থ" : "Save failed"));
      }
    } catch {
      toast.error(isBn ? "সার্ভার ত্রুটি" : "Server error");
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
          isBn
            ? `"${m.business_name}"-এর ক্যাটাগরি পারমিশন আপডেট হয়েছে`
            : `Updated category permission for "${m.business_name}"`,
        );
      } else {
        m.override_mode = prevOverride;
        m.effective_mode = prevEffective;
        toast.error(res.error || (isBn ? "আপডেট ব্যর্থ" : "Update failed"));
      }
    } catch {
      m.override_mode = prevOverride;
      m.effective_mode = prevEffective;
      toast.error(isBn ? "আপডেট ব্যর্থ" : "Update failed");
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
    const en = customRootEn.trim();
    const bn = customRootBn.trim();
    if (en.length < 2) {
      toast.error(
        isBn
          ? "রুট ক্যাটাগরির ইংরেজি নাম অন্তত ২ অক্ষরের দিন"
          : "Enter at least 2 characters for the category name",
      );
      return;
    }
    if (seedList.some((s) => s.name.toLowerCase() === en.toLowerCase())) {
      toast.error(isBn ? "এই নামটি ইতিমধ্যে তালিকায় আছে" : "Already in list");
      return;
    }
    seedList = [...seedList, { name: en, name_bn: bn || en }];
    customRootEn = "";
    customRootBn = "";
  }

  function removeSeed(idx: number) {
    seedList = seedList.filter((_, i) => i !== idx);
  }

  async function pushRootsNow(overrideSingleMerchantId?: string) {
    if (seedList.length === 0) {
      toast.error(
        isBn
          ? "অন্তত একটি রুট ক্যাটাগরি সিলেক্ট বা যোগ করুন"
          : "Add at least one root category",
      );
      return;
    }
    const scope = overrideSingleMerchantId ? "single" : targetScope;
    const mid = overrideSingleMerchantId || targetMerchantId;
    if (scope === "single" && !mid) {
      toast.error(isBn ? "একটি স্টোর নির্বাচন করুন" : "Select a store");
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
          isBn
            ? `${formatNumber(res.data.stores_targeted)}টি স্টোরে ${formatNumber(res.data.created_count)}টি নতুন রুট ক্যাটাগরি তৈরি হয়েছে!`
            : `Pushed ${res.data.created_count} root categories across ${res.data.stores_targeted} stores!`,
        );
        await loadGovernance();
        await onRootsPushed?.();
      } else {
        toast.error(res.error || (isBn ? "পুশ ব্যর্থ হয়েছে" : "Failed to push roots"));
      }
    } catch {
      toast.error(isBn ? "পুশ ব্যর্থ হয়েছে" : "Failed to push roots");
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
    titleBn: string;
    titleEn: string;
    descBn: string;
    descEn: string;
    tagBn: string;
    tagEn: string;
    icon: any;
    accent: string;
  }> = [
    {
      mode: "full_access",
      titleBn: "ফুল পারমিশন (রুট + সাব-ক্যাটাগরি)",
      titleEn: "Full Access (Root + Sub-Categories)",
      descBn:
        "মার্চেন্ট নিজের স্টোরে রুট ক্যাটাগরি এবং সাব-ক্যাটাগরি দুটোই তৈরি, এডিট ও ডিলিট করতে পারবে (অ্যাডমিন লকড ক্যাটাগরি ব্যতীত)।",
      descEn:
        "Merchants can freely create, edit, and delete both root and sub-categories in their store (except admin-locked categories).",
      tagBn: "স্বাধীন মোড",
      tagEn: "Self-Service",
      icon: Unlock,
      accent: "emerald",
    },
    {
      mode: "subcategories_only",
      titleBn: "রুট অ্যাডমিন · সাব-ক্যাটাগরি মার্চেন্ট",
      titleEn: "Admin Roots Only · Merchant Sub-Categories",
      descBn:
        "শুধুমাত্র অ্যাডমিন রুট ক্যাটাগরি বানাবে। মার্চেন্ট রুট ক্যাটাগরি বানাতে বা মুছতে পারবে না — শুধু রুটের আন্ডারে সাব-ক্যাটাগরি বানাতে পারবে!",
      descEn:
        "Only Admins create root categories. Merchants cannot create, edit, or delete roots, but can freely create sub-categories under them!",
      tagBn: "স্মার্ট হাইব্রিড (রেকমেন্ডেড)",
      tagEn: "Smart Hybrid",
      icon: GitBranch,
      accent: "indigo",
    },
    {
      mode: "read_only",
      titleBn: "ক্যাটাগরি তৈরি বন্ধ (শুধু অ্যাডমিন)",
      titleEn: "Admin Controlled (Merchant Read-Only)",
      descBn:
        "মার্চেন্ট কোনো ক্যাটাগরি বা সাব-ক্যাটাগরি তৈরি/পরিবর্তন করতে পারবে না। শুধুমাত্র অ্যাডমিনের দেওয়া ক্যাটাগরিতে ডিশ যোগ করতে পারবে।",
      descEn:
        "Merchants cannot create or modify any category. They can only assign dishes/products to categories created by Admin.",
      tagBn: "স্ট্রিক্ট লকড",
      tagEn: "Strict Lock",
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
            {isBn
              ? "মাস্টার ক্যাটাগরি পারমিশন পলিসি (সকল মার্চেন্টের ডিফল্ট নিয়ম)"
              : "Master Category Permission Policy (Default for All Merchants)"}
          </h2>
          <p class="text-xs text-slate-500 dark:text-slate-400">
            {isBn
              ? "এক ক্লিকে ঠিক করুন মার্চেন্টরা রুট ক্যাটাগরি ও সাব-ক্যাটাগরি বানাতে পারবে কিনা"
              : "Choose whether merchants can create root categories, sub-categories only, or neither"}
          </p>
        </div>
      </div>

      <Button
        type="button"
        variant="outline"
        size="sm"
        onclick={loadGovernance}
        disabled={loading || savingPolicy}
        class="rounded-xl h-9 text-xs gap-1.5 cursor-pointer"
      >
        <RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
        <span>{isBn ? "রিফ্রেশ" : "Refresh"}</span>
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
                  {isBn ? card.tagBn : card.tagEn}
                </Badge>
              </div>

              <div>
                <h3 class="text-sm font-black text-slate-900 dark:text-white">
                  {isBn ? card.titleBn : card.titleEn}
                </h3>
                <p class="text-xs text-slate-500 dark:text-slate-400 mt-1.5 leading-relaxed">
                  {isBn ? card.descBn : card.descEn}
                </p>
              </div>
            </div>

            <div class="flex items-center justify-between pt-3 border-t border-slate-100 dark:border-slate-800 text-xs font-bold">
              {#if selected}
                <span class="text-[#5B4DFF] dark:text-indigo-300 inline-flex items-center gap-1.5">
                  <CheckCircle2 class="w-4 h-4" />
                  {isBn ? "বর্তমানে সক্রিয় পলিসি" : "Currently Active"}
                </span>
              {:else}
                <span class="text-slate-400">
                  {isBn ? "সক্রিয় করতে ক্লিক করুন" : "Click to activate"}
                </span>
              {/if}
            </div>
          </button>
        {/each}
      </div>

      <!-- Fine-grained Protection Toggles -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-3 pt-2">
        <div
          class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-800/40 p-4 flex items-center justify-between gap-3"
        >
          <div class="space-y-0.5">
            <p class="text-xs font-bold text-slate-900 dark:text-white">
              {isBn
                ? "অ্যাডমিন রুট ক্যাটাগরি সুরক্ষা"
                : "Protect Admin-Created Roots"}
            </p>
            <p class="text-[11px] text-slate-500 dark:text-slate-400">
              {isBn
                ? "অ্যাডমিনের বানানো রুট ক্যাটাগরি মার্চেন্ট মুছতে বা রিনেম করতে পারবে না"
                : "Merchants cannot rename or delete roots created by Admin"}
            </p>
          </div>
          <Switch
            checked={policy.protect_admin_roots}
            disabled={savingPolicy}
            onCheckedChange={(v) => saveGlobalPolicy({ protect_admin_roots: v })}
          />
        </div>

        <div
          class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-800/40 p-4 flex items-center justify-between gap-3"
        >
          <div class="space-y-0.5">
            <p class="text-xs font-bold text-slate-900 dark:text-white">
              {isBn
                ? "মার্চেন্ট ক্রম (Reorder) পারমিশন"
                : "Allow Merchant Reordering"}
            </p>
            <p class="text-[11px] text-slate-500 dark:text-slate-400">
              {isBn
                ? "মার্চেন্ট সাব-ক্যাটাগরির সাজানোর ক্রম উপর/নিচ করতে পারবে"
                : "Allow merchants to reorder their categories"}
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
              {isBn
                ? "মার্চেন্ট আইকন/ছবি আপলোড"
                : "Allow Category Icon Upload"}
            </p>
            <p class="text-[11px] text-slate-500 dark:text-slate-400">
              {isBn
                ? "মার্চেন্ট সাব-ক্যাটাগরিতে ছবি বা আইকন যুক্ত করতে পারবে"
                : "Allow merchants to attach icons to categories"}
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
              {isBn
                ? "১-ক্লিক স্মার্ট রুট ক্যাটাগরি পুশ (Bulk Root Template Push)"
                : "1-Click Smart Root Category Push"}
            </h3>
            <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
              {isBn
                ? "যখন 'শুধু সাব-ক্যাটাগরি' মোড চালু থাকে, তখন এক ক্লিকেই যেকোনো স্টোরে বা পুরো ভার্টিকেলের সব স্টোরে স্ট্যান্ডার্ড রুট ক্যাটাগরি তৈরি করে দিন — যাতে মার্চেন্টরা সাথে সাথে তার নিচে সাব-ক্যাটাগরি বানাতে পারে।"
                : "Instantly push locked standard root categories to one store, a vertical, or all stores so merchants can immediately add sub-categories under them."}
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
              {isBn ? tpl.labelBn : tpl.labelEn}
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
              <span>{item.name_bn ? `${item.name_bn} (${item.name})` : item.name}</span>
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
          <div class="sm:col-span-5">
            <Input
              bind:value={customRootEn}
              placeholder={isBn ? "নতুন রুট নাম (English, e.g. Bakery)" : "Root Name (English)"}
              class="h-9 text-xs rounded-xl"
            />
          </div>
          <div class="sm:col-span-5">
            <Input
              bind:value={customRootBn}
              placeholder={isBn ? "বাংলা নাম (যেমন: বেকারি ও কেক)" : "Bangla Name (optional)"}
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
              <span>{isBn ? "যোগ করুন" : "Add"}</span>
            </Button>
          </div>
        </div>
      </div>

      <!-- Target Scope & Push Trigger -->
      <div class="grid grid-cols-1 md:grid-cols-12 gap-3 items-center">
        <div class="md:col-span-3">
          <select
            bind:value={targetScope}
            class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold"
          >
            <option value="vertical">
              {isBn ? "ভার্টিকেল অনুযায়ী সব স্টোর" : "All Stores in Vertical"}
            </option>
            <option value="single">
              {isBn ? "নির্দিষ্ট একটি স্টোর" : "Single Specific Store"}
            </option>
            <option value="all">
              {isBn ? "প্ল্যাটফর্মের সব স্টোর" : "Every Store on Platform"}
            </option>
          </select>
        </div>

        <div class="md:col-span-4">
          {#if targetScope === "vertical"}
            <select
              bind:value={targetVertical}
              class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold"
            >
              <option value="food">{isBn ? "ফুড ও রেস্তোরাঁ স্টোরসমূহ" : "Food & Restaurants"}</option>
              <option value="grocery_mart">{isBn ? "টার্বো মার্ট ও গ্রোসারি স্টোরসমূহ" : "Turbo Mart & Grocery"}</option>
              <option value="pharmacy">{isBn ? "ফার্মেসি স্টোরসমূহ" : "Pharmacies"}</option>
            </select>
          {:else if targetScope === "single"}
            <select
              bind:value={targetMerchantId}
              class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold"
            >
              {#each merchants as m (m.merchant_id)}
                <option value={m.merchant_id}>{m.business_name}</option>
              {/each}
            </select>
          {:else}
            <div class="h-10 px-3 rounded-xl border border-dashed border-slate-300 dark:border-slate-700 flex items-center text-xs font-semibold text-slate-500">
              {isBn
                ? `মোট ${formatNumber(merchants.length)}টি স্টোরে ডুপ্লিকেট ছাড়া পুশ হবে`
                : `Will push idempotently to all ${merchants.length} stores`}
            </div>
          {/if}
        </div>

        <div class="md:col-span-2 flex items-center gap-2">
          <Switch
            checked={lockPushedRoots}
            onCheckedChange={(v) => (lockPushedRoots = v)}
          />
          <span class="text-xs font-bold text-slate-700 dark:text-slate-300">
            {isBn ? "অ্যাডমিন লকসহ" : "Lock Roots"}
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
              <span>{isBn ? "পুশ হচ্ছে..." : "Pushing..."}</span>
            {:else}
              <Send class="w-4 h-4" />
              <span>{isBn ? "রুট ক্যাটাগরি পুশ করুন" : "Push Root Categories"}</span>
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
            {isBn
              ? "স্টোরভিত্তিক আলাদা পারমিশন ওভাররাইড (Per-Merchant Control)"
              : "Per-Merchant Permission Overrides"}
          </span>
        </h3>
        <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
          {isBn
            ? "গ্লোবাল নিয়মের বাইরে গিয়ে নির্দিষ্ট কোনো মার্চেন্টকে বিশেষ পারমিশন দিন অথবা ক্যাটাগরি তৈরি বন্ধ করুন"
            : "Grant or restrict category creation for individual stores"}
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <div class="relative w-56">
          <Search
            class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
          />
          <Input
            bind:value={merchantSearch}
            placeholder={isBn ? "স্টোর খুঁজুন..." : "Search store..."}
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
            {isBn ? `সব (${formatNumber(merchants.length)})` : `All (${merchants.length})`}
          </button>
          <button
            type="button"
            onclick={() => (merchantFilter = "overridden")}
            class="px-2.5 py-1.5 rounded-lg cursor-pointer {merchantFilter === 'overridden'
              ? 'bg-white dark:bg-slate-900 text-[#5B4DFF] shadow-2xs'
              : 'text-slate-500'}"
          >
            {isBn
              ? `ওভাররাইড (${formatNumber(overriddenCount)})`
              : `Custom (${overriddenCount})`}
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
              {isBn
                ? `রুট নেই (${formatNumber(missingRootsStoresCount)})`
                : `0 Roots (${missingRootsStoresCount})`}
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
              {isBn ? "স্টোর / মার্চেন্ট" : "Store"}
            </th>
            <th class="text-left font-bold text-slate-600 dark:text-slate-300 px-4 py-3">
              {isBn ? "বর্তমান ক্যাটাগরি সংখ্যা" : "Categories"}
            </th>
            <th class="text-left font-bold text-slate-600 dark:text-slate-300 px-4 py-3">
              {isBn ? "কার্যকরী মোড" : "Effective Rule"}
            </th>
            <th class="text-right font-bold text-slate-600 dark:text-slate-300 px-5 py-3">
              {isBn ? "পারমিশন সেট করুন" : "Permission Mode"}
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
                    {formatNumber(m.root_count)} {isBn ? "রুট" : "roots"}
                  </Badge>
                  <Badge variant="outline" class="text-[11px] text-sky-700 dark:text-sky-300 border-sky-200 dark:border-sky-500/30">
                    {formatNumber(m.sub_count)} {isBn ? "সাব" : "subs"}
                  </Badge>
                  {#if needsRoots}
                    <button
                      type="button"
                      disabled={pushingRoots}
                      onclick={() => pushRootsNow(m.merchant_id)}
                      class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-amber-100 dark:bg-amber-500/20 text-amber-800 dark:text-amber-300 text-[10px] font-bold hover:bg-amber-200 cursor-pointer"
                      title={isBn ? "এই স্টোরে উপরের রুট টেমপ্লেট পুশ করুন" : "Push root template to this store"}
                    >
                      <AlertTriangle class="w-3 h-3" />
                      <span>{isBn ? "+ রুট পুশ করুন" : "+ Push Roots"}</span>
                    </button>
                  {/if}
                </div>
              </td>

              <td class="px-4 py-3.5">
                {#if m.effective_mode === "full_access"}
                  <Badge class="bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-500/30 text-[11px] font-bold gap-1">
                    <Unlock class="w-3 h-3" />
                    {isBn ? "ফুল পারমিশন" : "Full Access"}
                  </Badge>
                {:else if m.effective_mode === "subcategories_only"}
                  <Badge class="bg-indigo-500/15 text-indigo-700 dark:text-indigo-300 border-indigo-500/30 text-[11px] font-bold gap-1">
                    <GitBranch class="w-3 h-3" />
                    {isBn ? "শুধু সাব-ক্যাটাগরি" : "Sub-Categories Only"}
                  </Badge>
                {:else}
                  <Badge class="bg-rose-500/15 text-rose-700 dark:text-rose-300 border-rose-500/30 text-[11px] font-bold gap-1">
                    <Lock class="w-3 h-3" />
                    {isBn ? "ক্যাটাগরি বন্ধ (লকড)" : "Read-Only"}
                  </Badge>
                {/if}
              </td>

              <td class="px-5 py-3.5 text-right">
                <div
                  class="inline-flex flex-wrap items-center gap-1 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/80 p-1"
                >
                  {#each [
                    { k: "inherit", bn: "ডিফল্ট", en: "Default" },
                    { k: "full_access", bn: "ফুল", en: "Full" },
                    { k: "subcategories_only", bn: "শুধু সাব", en: "Sub Only" },
                    { k: "read_only", bn: "বন্ধ", en: "Locked" },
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
                      {isBn ? opt.bn : opt.en}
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
