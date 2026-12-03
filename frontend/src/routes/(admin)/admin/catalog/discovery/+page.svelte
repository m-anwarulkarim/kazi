<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Switch } from "$lib/components/ui/switch/index.js";
  import {
    Sparkles,
    Pin,
    Trash2,
    Save,
    RefreshCw,
    Eye,
    Flame,
    Crown,
    Heart,
    TrendingUp,
    Store,
    Package,
  } from "lucide-svelte";

  interface PinRow {
    id: string;
    section_key: string;
    item_type: "product" | "merchant";
    item_id: string;
    position: number;
    is_active: boolean;
    item_name: string;
    store_name: string;
    image_url: string;
  }

  interface CatalogOption {
    id: string;
    name: string;
    store_name?: string;
    image_url?: string;
  }

  interface DiscoverySettings {
    show_sold_badge: boolean;
    show_views_badge: boolean;
    enable_recommended: boolean;
    enable_premium_picks: boolean;
    enable_top_trending: boolean;
    enable_popular: boolean;
    enable_favourite_brands: boolean;
    trending_window_hours: number;
  }

  const isBn = $derived(i18n.isBangla);

  let loading = $state(true);
  let savingSettings = $state(false);
  let savingPin = $state(false);

  let settings = $state<DiscoverySettings>({
    show_sold_badge: true,
    show_views_badge: true,
    enable_recommended: true,
    enable_premium_picks: true,
    enable_top_trending: true,
    enable_popular: true,
    enable_favourite_brands: true,
    trending_window_hours: 48,
  });

  let pins = $state<PinRow[]>([]);
  let merchants = $state<CatalogOption[]>([]);
  let products = $state<CatalogOption[]>([]);

  const SECTIONS = [
    { key: "premium_picks", labelEn: "Premium Picks (Admin-Only)", labelBn: "প্রিমিয়াম পিকস (শুধু অ্যাডমিন)" },
    { key: "recommended_for_you", labelEn: "Recommended for You (#1 Pin)", labelBn: "রেকমেন্ডেড ফর ইউ (#১ পিন)" },
    { key: "top_trending", labelEn: "Top Trending (48h + Pin)", labelBn: "টপ ট্রেন্ডিং (৪৮ ঘণ্টা + পিন)" },
    { key: "popular_restaurants", labelEn: "Popular Restaurants (All-Time + Pin)", labelBn: "পপুলার রেস্টুরেন্ট (সর্বকালের + পিন)" },
    { key: "favourite_brands", labelEn: "Favourite Brands (#1 Pin)", labelBn: "ফেভারিট ব্র্যান্ডস (#১ পিন)" },
  ];

  let activeSection = $state("premium_picks");
  let pinItemType = $state<"merchant" | "product">("merchant");
  let pinSearch = $state("");
  let pinItemId = $state("");
  let pinPosition = $state(1);

  const sectionPins = $derived(
    pins
      .filter((p) => p.section_key === activeSection)
      .sort((a, b) => a.position - b.position)
  );

  const catalogOptions = $derived.by(() => {
    const list = pinItemType === "product" ? products : merchants;
    const q = pinSearch.trim().toLowerCase();
    if (!q) return list.slice(0, 60);
    return list
      .filter(
        (x) =>
          x.name.toLowerCase().includes(q) ||
          (x.store_name || "").toLowerCase().includes(q)
      )
      .slice(0, 60);
  });

  async function loadControl() {
    loading = true;
    try {
      const res = await api.get<{
        settings: DiscoverySettings;
        pins: PinRow[];
        merchants: CatalogOption[];
        products: CatalogOption[];
      }>("/admin/discovery");
      if (res.data) {
        settings = { ...settings, ...(res.data.settings || {}) };
        pins = res.data.pins || [];
        merchants = res.data.merchants || [];
        products = res.data.products || [];
        if (!pinItemId && merchants.length > 0 && pinItemType === "merchant") {
          pinItemId = merchants[0].id;
        }
      }
    } catch (err: any) {
      toast.error(err?.message || "Failed to load discovery control");
    } finally {
      loading = false;
    }
  }

  onMount(loadControl);

  async function saveSettings() {
    savingSettings = true;
    try {
      await api.put("/admin/discovery/settings", settings);
      toast.success(isBn ? "ডিসকভারি সেটিংস সংরক্ষিত হয়েছে" : "Discovery settings saved");
    } catch (err: any) {
      toast.error(err?.message || "Failed to save settings");
    } finally {
      savingSettings = false;
    }
  }

  async function addPin(e: Event) {
    e.preventDefault();
    if (!pinItemId) {
      toast.error(isBn ? "একটি মার্চেন্ট বা প্রোডাক্ট সিলেক্ট করুন" : "Select a merchant or product");
      return;
    }
    savingPin = true;
    try {
      await api.post("/admin/discovery/pins", {
        section_key: activeSection,
        item_type: pinItemType,
        item_id: pinItemId,
        position: Number(pinPosition) || 1,
      });
      toast.success(isBn ? "পিন সংরক্ষিত হয়েছে" : "Pin saved");
      await loadControl();
    } catch (err: any) {
      toast.error(err?.message || "Failed to save pin");
    } finally {
      savingPin = false;
    }
  }

  async function removePin(id: string) {
    try {
      await api.delete(`/admin/discovery/pins/${id}`);
      toast.success(isBn ? "পিন সরানো হয়েছে" : "Pin removed");
      pins = pins.filter((p) => p.id !== id);
    } catch (err: any) {
      toast.error(err?.message || "Failed to delete pin");
    }
  }
</script>

<svelte:head>
  <title>{isBn ? "ডিসকভারি ও মার্চেন্ডাইজিং কন্ট্রোল | KAZI Admin" : "Discovery & Merchandising Control | KAZI Admin"}</title>
</svelte:head>

<div class="p-4 sm:p-6 max-w-7xl mx-auto space-y-6">
  <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
    <div class="flex items-center gap-3">
      <div class="w-11 h-11 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 text-white flex items-center justify-center shadow-lg shadow-[#5B4DFF]/20">
        <Sparkles class="w-5 h-5" />
      </div>
      <div>
        <h1 class="text-xl font-black text-slate-900 dark:text-white">
          {isBn ? "ডিসকভারি ও মার্চেন্ডাইজিং কন্ট্রোল" : "Discovery & Merchandising Control"}
        </h1>
        <p class="text-xs text-slate-500 dark:text-slate-400">
          {isBn
            ? "প্রতিটি সেকশনে #১ প্রোডাক্ট/মার্চেন্ট পিন করুন, Premium Picks নিয়ন্ত্রণ করুন এবং Sold/Views ব্যাজ অন-অফ করুন"
            : "Pin #1 products/merchants per section, manage Admin-only Premium Picks, and toggle Sold/Views badges"}
        </p>
      </div>
    </div>

    <Button variant="outline" size="sm" onclick={loadControl} disabled={loading}>
      <RefreshCw class="w-4 h-4 mr-1.5 {loading ? 'animate-spin' : ''}" />
      {isBn ? "রিফ্রেশ" : "Refresh"}
    </Button>
  </div>

  <!-- Settings & Badges Control -->
  <section class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-5 shadow-xs">
    <div class="flex items-center justify-between gap-3">
      <h2 class="text-sm font-black text-slate-900 dark:text-white">
        {isBn ? "ব্যাজ ও সেকশন ভিজিবিলিটি কন্ট্রোল" : "Badges & Section Visibility Control"}
      </h2>
      <Button size="sm" onclick={saveSettings} disabled={savingSettings} class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-bold">
        <Save class="w-4 h-4 mr-1.5" />
        {savingSettings ? (isBn ? "সেভ হচ্ছে..." : "Saving...") : (isBn ? "সেটিংস সেভ করুন" : "Save Settings")}
      </Button>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
      <div class="flex items-center justify-between p-3.5 rounded-xl border border-slate-200 dark:border-slate-800">
        <div class="flex items-center gap-2.5">
          <Flame class="w-4 h-4 text-orange-500" />
          <div>
            <p class="text-xs font-bold text-slate-900 dark:text-white">{isBn ? "Sold Count ব্যাজ" : "Show Sold Count Badge"}</p>
            <p class="text-[11px] text-slate-500">{isBn ? "কতগুলো বিক্রি হয়েছে তা দেখাবে" : "Displays total/recent sold badge"}</p>
          </div>
        </div>
        <Switch checked={settings.show_sold_badge} onCheckedChange={(v) => (settings.show_sold_badge = v)} />
      </div>

      <div class="flex items-center justify-between p-3.5 rounded-xl border border-slate-200 dark:border-slate-800">
        <div class="flex items-center gap-2.5">
          <Eye class="w-4 h-4 text-cyan-500" />
          <div>
            <p class="text-xs font-bold text-slate-900 dark:text-white">{isBn ? "Visitor / Views ব্যাজ" : "Show Views Count Badge"}</p>
            <p class="text-[11px] text-slate-500">{isBn ? "কতজন ভিজিট করেছে তা দেখাবে" : "Displays visitor/view count badge"}</p>
          </div>
        </div>
        <Switch checked={settings.show_views_badge} onCheckedChange={(v) => (settings.show_views_badge = v)} />
      </div>

      <div class="flex items-center justify-between p-3.5 rounded-xl border border-slate-200 dark:border-slate-800">
        <div>
          <p class="text-xs font-bold text-slate-900 dark:text-white">{isBn ? "Trending সময়সীমা (ঘণ্টা)" : "Trending Window (Hours)"}</p>
          <p class="text-[11px] text-slate-500">{isBn ? "যেমন: ২৪ বা ৪৮ ঘণ্টা" : "e.g. 24 or 48 hours"}</p>
        </div>
        <Input
          type="number"
          min="1"
          max="720"
          bind:value={settings.trending_window_hours}
          class="w-20 h-9 text-center font-mono text-xs"
        />
      </div>

      <div class="flex items-center justify-between p-3.5 rounded-xl border border-slate-200 dark:border-slate-800">
        <div class="flex items-center gap-2">
          <Sparkles class="w-4 h-4 text-violet-500" />
          <span class="text-xs font-bold text-slate-900 dark:text-white">Recommended for You</span>
        </div>
        <Switch checked={settings.enable_recommended} onCheckedChange={(v) => (settings.enable_recommended = v)} />
      </div>

      <div class="flex items-center justify-between p-3.5 rounded-xl border border-slate-200 dark:border-slate-800">
        <div class="flex items-center gap-2">
          <Crown class="w-4 h-4 text-amber-500" />
          <span class="text-xs font-bold text-slate-900 dark:text-white">Premium Picks (Admin-Only)</span>
        </div>
        <Switch checked={settings.enable_premium_picks} onCheckedChange={(v) => (settings.enable_premium_picks = v)} />
      </div>

      <div class="flex items-center justify-between p-3.5 rounded-xl border border-slate-200 dark:border-slate-800">
        <div class="flex items-center gap-2">
          <TrendingUp class="w-4 h-4 text-rose-500" />
          <span class="text-xs font-bold text-slate-900 dark:text-white">Top Trending (48h)</span>
        </div>
        <Switch checked={settings.enable_top_trending} onCheckedChange={(v) => (settings.enable_top_trending = v)} />
      </div>

      <div class="flex items-center justify-between p-3.5 rounded-xl border border-slate-200 dark:border-slate-800">
        <div class="flex items-center gap-2">
          <Store class="w-4 h-4 text-emerald-500" />
          <span class="text-xs font-bold text-slate-900 dark:text-white">Popular Restaurants (All-Time)</span>
        </div>
        <Switch checked={settings.enable_popular} onCheckedChange={(v) => (settings.enable_popular = v)} />
      </div>

      <div class="flex items-center justify-between p-3.5 rounded-xl border border-slate-200 dark:border-slate-800">
        <div class="flex items-center gap-2">
          <Heart class="w-4 h-4 text-pink-500" />
          <span class="text-xs font-bold text-slate-900 dark:text-white">Favourite Brands (Top 10)</span>
        </div>
        <Switch checked={settings.enable_favourite_brands} onCheckedChange={(v) => (settings.enable_favourite_brands = v)} />
      </div>
    </div>
  </section>

  <!-- Section Pinning & Premium Picks Manager -->
  <section class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-5 shadow-xs">
    <div>
      <h2 class="text-sm font-black text-slate-900 dark:text-white">
        {isBn ? "সেকশন অনুযায়ী #১ পিন ও Premium Picks ম্যানেজার" : "Section Pinning (#1 Position) & Premium Picks Manager"}
      </h2>
      <p class="text-xs text-slate-500 dark:text-slate-400">
        {isBn
          ? "প্রিমিয়াম পিকস-এ শুধুমাত্র আপনার পিন করা আইটেমগুলোই দেখাবে; অন্য সেকশনগুলোতে আপনার পিন করা আইটেম #১-এ থাকবে"
          : "Premium Picks displays ONLY items pinned here; other sections place your pinned items at position #1"}
      </p>
    </div>

    <!-- Section Tabs -->
    <div class="flex flex-wrap gap-2">
      {#each SECTIONS as sec}
        <button
          type="button"
          onclick={() => (activeSection = sec.key)}
          class="px-3.5 py-2 rounded-xl text-xs font-bold border transition-colors cursor-pointer {activeSection === sec.key
            ? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-xs'
            : 'bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-100'}"
        >
          {isBn ? sec.labelBn : sec.labelEn}
        </button>
      {/each}
    </div>

    <!-- Add Pin Form -->
    <form onsubmit={addPin} class="grid grid-cols-1 sm:grid-cols-12 gap-3 items-end bg-slate-50 dark:bg-slate-800/40 p-4 rounded-2xl border border-slate-200 dark:border-slate-800">
      <div class="sm:col-span-2">
        <span class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
          {isBn ? "ধরন" : "Type"}
        </span>
        <div class="grid grid-cols-2 gap-1 bg-white dark:bg-slate-900 p-1 rounded-xl border border-slate-200 dark:border-slate-700">
          <button
            type="button"
            onclick={() => {
              pinItemType = "merchant";
              pinItemId = merchants[0]?.id || "";
            }}
            class="py-1.5 rounded-lg text-[11px] font-bold flex items-center justify-center gap-1 cursor-pointer {pinItemType === 'merchant'
              ? 'bg-[#5B4DFF] text-white'
              : 'text-slate-600 dark:text-slate-300'}"
          >
            <Store class="w-3 h-3" /> Store
          </button>
          <button
            type="button"
            onclick={() => {
              pinItemType = "product";
              pinItemId = products[0]?.id || "";
            }}
            class="py-1.5 rounded-lg text-[11px] font-bold flex items-center justify-center gap-1 cursor-pointer {pinItemType === 'product'
              ? 'bg-[#5B4DFF] text-white'
              : 'text-slate-600 dark:text-slate-300'}"
          >
            <Package class="w-3 h-3" /> Dish
          </button>
        </div>
      </div>

      <div class="sm:col-span-3">
        <label for="pin-search" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
          {isBn ? "সার্চ ফিল্টার" : "Filter"}
        </label>
        <Input id="pin-search" bind:value={pinSearch} placeholder={isBn ? "নাম দিয়ে খুঁজুন..." : "Filter by name..."} />
      </div>

      <div class="sm:col-span-4">
        <label for="pin-select" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
          {pinItemType === "product" ? (isBn ? "প্রোডাক্ট বাছুন" : "Select Product") : (isBn ? "মার্চেন্ট বাছুন" : "Select Merchant")}
        </label>
        <select
          id="pin-select"
          bind:value={pinItemId}
          class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs text-slate-900 dark:text-white"
        >
          {#each catalogOptions as opt (opt.id)}
            <option value={opt.id}>
              {opt.name}{opt.store_name ? ` — (${opt.store_name})` : ""}
            </option>
          {/each}
        </select>
      </div>

      <div class="sm:col-span-1">
        <label for="pin-pos" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
          {isBn ? "ক্রম" : "Pos"}
        </label>
        <Input id="pin-pos" type="number" min="1" bind:value={pinPosition} class="font-mono text-center" />
      </div>

      <div class="sm:col-span-2">
        <Button type="submit" disabled={savingPin} class="w-full bg-emerald-600 hover:bg-emerald-700 text-white font-bold">
          <Pin class="w-3.5 h-3.5 mr-1.5" />
          {savingPin ? "..." : (isBn ? "পিন করুন" : "Pin Item")}
        </Button>
      </div>
    </form>

    <!-- Current Pins List -->
    <div class="divide-y divide-slate-100 dark:divide-slate-800 rounded-2xl border border-slate-200 dark:border-slate-800 overflow-hidden">
      {#if sectionPins.length === 0}
        <div class="py-10 text-center text-xs text-slate-400">
          {isBn ? "এই সেকশনে এখনো কোনো আইটেম পিন করা হয়নি" : "No items pinned in this section yet"}
        </div>
      {:else}
        {#each sectionPins as p (p.id)}
          <div class="flex items-center justify-between gap-3 p-3.5 hover:bg-slate-50 dark:hover:bg-slate-800/30">
            <div class="flex items-center gap-3 min-w-0">
              <span class="w-7 h-7 rounded-lg bg-[#5B4DFF]/10 text-[#5B4DFF] font-mono text-xs font-black flex items-center justify-center shrink-0">
                #{p.position}
              </span>
              <div class="w-10 h-10 rounded-xl bg-slate-100 dark:bg-slate-800 overflow-hidden shrink-0">
                {#if p.image_url}
                  <img src={p.image_url} alt={p.item_name} class="w-full h-full object-cover" />
                {/if}
              </div>
              <div class="min-w-0">
                <p class="text-xs font-bold text-slate-900 dark:text-white truncate">{p.item_name}</p>
                <p class="text-[11px] text-slate-500 truncate">
                  {p.item_type === "product" ? "Product" : "Merchant"}{p.store_name ? ` · ${p.store_name}` : ""}
                </p>
              </div>
            </div>

            <button
              type="button"
              onclick={() => removePin(p.id)}
              class="p-2 rounded-xl text-rose-500 hover:bg-rose-500/10 cursor-pointer"
              title="Remove pin"
            >
              <Trash2 class="w-4 h-4" />
            </button>
          </div>
        {/each}
      {/if}
    </div>
  </section>
</div>
