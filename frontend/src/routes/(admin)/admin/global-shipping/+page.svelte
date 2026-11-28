<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n } from "$lib/i18n";
  import { toast } from "svelte-sonner";
  import {
    Globe, Plus, Pencil, Trash2, Package, Truck, ArrowRight,
    BarChart3, Store, ShoppingBag, TrendingUp, Loader2, X,
    Search, ChevronDown, DollarSign, Clock, MapPin
  } from "lucide-svelte";

  let isBn = $derived(i18n.isBangla);

  // --- Shipping Zones ---
  interface ShippingZone {
    id: string;
    from_country_id: string;
    to_country_id: string;
    base_rate: number;
    per_kg_rate: number;
    currency: string;
    estimated_days?: number;
    carrier_name?: string;
    is_active: boolean;
    from_country?: { id: string; name: string; code: string };
    to_country?: { id: string; name: string; code: string };
    created_at: string;
    updated_at: string;
  }

  interface Country {
    id: string;
    name: string;
    code: string;
  }

  interface GlobalStats {
    total_global_merchants: number;
    total_global_products: number;
    total_shipping_zones: number;
    active_shipping_zones: number;
  }

  let zones = $state<ShippingZone[]>([]);
  let countries = $state<Country[]>([]);
  let stats = $state<GlobalStats>({ total_global_merchants: 0, total_global_products: 0, total_shipping_zones: 0, active_shipping_zones: 0 });
  let loading = $state(true);
  let loadingStats = $state(true);
  let searchQuery = $state("");

  // Form state
  let showForm = $state(false);
  let editingZone = $state<ShippingZone | null>(null);
  let saving = $state(false);
  let form = $state({
    from_country_id: "",
    to_country_id: "",
    base_rate: 0,
    per_kg_rate: 0,
    currency: "USD",
    estimated_days: 5,
    carrier_name: "",
    is_active: true,
  });

  function resetForm() {
    form = {
      from_country_id: "",
      to_country_id: "",
      base_rate: 0,
      per_kg_rate: 0,
      currency: "USD",
      estimated_days: 5,
      carrier_name: "",
      is_active: true,
    };
    editingZone = null;
  }

  function openCreate() {
    resetForm();
    showForm = true;
  }

  function openEdit(zone: ShippingZone) {
    editingZone = zone;
    form = {
      from_country_id: zone.from_country_id,
      to_country_id: zone.to_country_id,
      base_rate: zone.base_rate / 100,
      per_kg_rate: zone.per_kg_rate / 100,
      currency: zone.currency,
      estimated_days: zone.estimated_days ?? 5,
      carrier_name: zone.carrier_name ?? "",
      is_active: zone.is_active,
    };
    showForm = true;
  }

  function closeForm() {
    showForm = false;
    resetForm();
  }

  async function loadZones() {
    try {
      loading = true;
      const res = await api.get<ShippingZone[]>("/admin/shipping-zones");
      if (res?.success && Array.isArray(res.data)) {
        zones = res.data;
      }
    } catch (err) {
      console.warn("Failed to load shipping zones:", err);
      toast.error(isBn ? "শিপিং জোন লোড করতে সমস্যা" : "Failed to load shipping zones");
    } finally {
      loading = false;
    }
  }

  async function loadStats() {
    try {
      loadingStats = true;
      const res = await api.get<GlobalStats>("/admin/global-shipping/stats");
      if (res?.success && res.data) {
        stats = res.data;
      }
    } catch {
      // stats are optional
    } finally {
      loadingStats = false;
    }
  }

  async function loadCountries() {
    try {
      const res = await api.get<Country[]>("/countries");
      if (res?.success && Array.isArray(res.data)) {
        countries = res.data;
      }
    } catch {
      // fallback if no countries endpoint
    }
  }

  async function saveZone() {
    if (!form.from_country_id || !form.to_country_id) {
      toast.error(isBn ? "দেশ নির্বাচন করুন" : "Please select both countries");
      return;
    }
    if (form.base_rate <= 0) {
      toast.error(isBn ? "বেস রেট দিন" : "Base rate is required");
      return;
    }

    const payload = {
      from_country_id: form.from_country_id,
      to_country_id: form.to_country_id,
      base_rate: Math.round(form.base_rate * 100),
      per_kg_rate: Math.round(form.per_kg_rate * 100),
      currency: form.currency,
      estimated_days: form.estimated_days || null,
      carrier_name: form.carrier_name || null,
      is_active: form.is_active,
    };

    try {
      saving = true;
      if (editingZone) {
        const res = await api.put(`/admin/shipping-zones/${editingZone.id}`, payload);
        if (res?.success) {
          toast.success(isBn ? "শিপিং জোন আপডেট হয়েছে" : "Shipping zone updated");
          closeForm();
          loadZones();
          loadStats();
        } else {
          toast.error(res?.error || "Update failed");
        }
      } else {
        const res = await api.post("/admin/shipping-zones", payload);
        if (res?.success) {
          toast.success(isBn ? "শিপিং জোন তৈরি হয়েছে" : "Shipping zone created");
          closeForm();
          loadZones();
          loadStats();
        } else {
          toast.error(res?.error || "Create failed");
        }
      }
    } catch (err) {
      toast.error(isBn ? "সেভ করতে সমস্যা" : "Failed to save");
    } finally {
      saving = false;
    }
  }

  async function deleteZone(zone: ShippingZone) {
    const name = `${zone.from_country?.name || '?'} → ${zone.to_country?.name || '?'}`;
    if (!confirm(isBn ? `"${name}" মুছে ফেলতে চান?` : `Delete shipping zone "${name}"?`)) return;

    try {
      const res = await api.delete(`/admin/shipping-zones/${zone.id}`);
      if (res?.success) {
        toast.success(isBn ? "মুছে ফেলা হয়েছে" : "Deleted");
        loadZones();
        loadStats();
      }
    } catch {
      toast.error(isBn ? "মুছতে সমস্যা" : "Delete failed");
    }
  }

  async function toggleZoneActive(zone: ShippingZone) {
    try {
      const res = await api.put(`/admin/shipping-zones/${zone.id}`, {
        ...zone,
        is_active: !zone.is_active,
      });
      if (res?.success) {
        zone.is_active = !zone.is_active;
        toast.success(zone.is_active
          ? (isBn ? "সক্রিয় করা হয়েছে" : "Activated")
          : (isBn ? "নিষ্ক্রিয় করা হয়েছে" : "Deactivated"));
        loadZones();
      }
    } catch {
      toast.error(isBn ? "স্ট্যাটাস পরিবর্তন করতে সমস্যা" : "Failed to toggle status");
    }
  }

  let filteredZones = $derived.by(() => {
    if (!searchQuery.trim()) return zones;
    const q = searchQuery.toLowerCase();
    return zones.filter(z =>
      z.from_country?.name?.toLowerCase().includes(q) ||
      z.to_country?.name?.toLowerCase().includes(q) ||
      z.from_country?.code?.toLowerCase().includes(q) ||
      z.to_country?.code?.toLowerCase().includes(q) ||
      z.carrier_name?.toLowerCase().includes(q)
    );
  });

  function formatMoney(cents: number, currency: string = 'USD'): string {
    return new Intl.NumberFormat(isBn ? 'bn-BD' : 'en-US', {
      style: 'currency',
      currency,
      minimumFractionDigits: 2,
    }).format(cents / 100);
  }

  onMount(() => {
    loadZones();
    loadStats();
    loadCountries();
  });
</script>

<svelte:head>
  <title>{isBn ? 'গ্লোবাল শিপিং ম্যানেজমেন্ট' : 'Global Shipping Management'} | KAZI Admin</title>
</svelte:head>

<div class="min-h-screen bg-gray-50 dark:bg-[#04110D] p-4 sm:p-6 lg:p-8">
  <div class="max-w-7xl mx-auto space-y-6">

    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-gray-900 dark:text-white flex items-center gap-2">
          <Globe class="w-7 h-7 text-violet-600" />
          {isBn ? 'গ্লোবাল শিপিং ম্যানেজমেন্ট' : 'Global Shipping Management'}
        </h1>
        <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">
          {isBn ? 'শিপিং জোন, রেট এবং গ্লোবাল ডেলিভারি ম্যানেজ করুন' : 'Manage shipping zones, rates, and global delivery'}
        </p>
      </div>
      <button
        type="button"
        onclick={openCreate}
        class="inline-flex items-center gap-2 px-4 py-2.5 bg-gradient-to-r from-violet-600 to-indigo-600 hover:from-violet-700 hover:to-indigo-700 text-white rounded-xl text-sm font-semibold shadow-lg shadow-violet-500/25 transition-all"
      >
        <Plus class="w-4 h-4" />
        {isBn ? 'নতুন শিপিং জোন' : 'New Shipping Zone'}
      </button>
    </div>

    <!-- Stats Cards -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
      {#each [
        { label: isBn ? 'গ্লোবাল মার্চেন্ট' : 'Global Merchants', value: stats.total_global_merchants, icon: Store, color: 'from-violet-500 to-purple-600', bg: 'bg-violet-50 dark:bg-violet-900/20' },
        { label: isBn ? 'গ্লোবাল পণ্য' : 'Global Products', value: stats.total_global_products, icon: ShoppingBag, color: 'from-indigo-500 to-blue-600', bg: 'bg-indigo-50 dark:bg-indigo-900/20' },
        { label: isBn ? 'মোট শিপিং জোন' : 'Total Zones', value: stats.total_shipping_zones, icon: Globe, color: 'from-emerald-500 to-teal-600', bg: 'bg-emerald-50 dark:bg-emerald-900/20' },
        { label: isBn ? 'সক্রিয় জোন' : 'Active Zones', value: stats.active_shipping_zones, icon: TrendingUp, color: 'from-amber-500 to-orange-600', bg: 'bg-amber-50 dark:bg-amber-900/20' },
      ] as stat}
        <div class="relative overflow-hidden rounded-2xl {stat.bg} border border-gray-200/50 dark:border-gray-800 p-5">
          <div class="flex items-start justify-between">
            <div>
              <p class="text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">{stat.label}</p>
              {#if loadingStats}
                <div class="h-8 w-16 bg-gray-200 dark:bg-gray-700 rounded mt-2 animate-pulse"></div>
              {:else}
                <p class="text-2xl font-bold text-gray-900 dark:text-white mt-1">{stat.value}</p>
              {/if}
            </div>
            <div class="w-10 h-10 rounded-xl bg-gradient-to-br {stat.color} flex items-center justify-center shadow-lg">
              <svelte:component this={stat.icon} class="w-5 h-5 text-white" />
            </div>
          </div>
        </div>
      {/each}
    </div>

    <!-- Search Bar -->
    <div class="relative max-w-md">
      <Search class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-400" />
      <input
        type="text"
        bind:value={searchQuery}
        placeholder={isBn ? "দেশ বা ক্যারিয়ার দিয়ে খুঁজুন..." : "Search by country or carrier..."}
        class="w-full pl-10 pr-4 py-2.5 rounded-xl border border-gray-200 dark:border-gray-700 bg-white dark:bg-[#0D1F17] text-sm text-gray-900 dark:text-white placeholder-gray-400 focus:ring-2 focus:ring-violet-500/40 focus:border-violet-500 outline-none transition"
      />
    </div>

    <!-- Shipping Zones Table -->
    {#if loading}
      <div class="flex items-center justify-center py-20">
        <Loader2 class="w-8 h-8 text-violet-500 animate-spin" />
      </div>
    {:else if filteredZones.length === 0}
      <div class="flex flex-col items-center justify-center py-20 text-center">
        <div class="w-20 h-20 rounded-full bg-violet-100 dark:bg-violet-900/30 flex items-center justify-center mb-4">
          <Globe class="w-10 h-10 text-violet-500" />
        </div>
        <h3 class="text-lg font-semibold text-gray-800 dark:text-gray-200 mb-2">
          {isBn ? 'কোনো শিপিং জোন নেই' : 'No shipping zones yet'}
        </h3>
        <p class="text-sm text-gray-500 dark:text-gray-400 max-w-sm mb-4">
          {isBn ? 'গ্লোবাল ডেলিভারি চালু করতে শিপিং জোন তৈরি করুন' : 'Create shipping zones to enable global delivery between countries'}
        </p>
        <button
          type="button"
          onclick={openCreate}
          class="inline-flex items-center gap-2 px-4 py-2 bg-violet-600 hover:bg-violet-700 text-white rounded-lg text-sm font-medium transition"
        >
          <Plus class="w-4 h-4" />
          {isBn ? 'প্রথম জোন তৈরি করুন' : 'Create First Zone'}
        </button>
      </div>
    {:else}
      <div class="bg-white dark:bg-[#0D1F17] rounded-2xl border border-gray-200/60 dark:border-emerald-900/30 overflow-hidden shadow-sm">
        <div class="overflow-x-auto">
          <table class="w-full">
            <thead>
              <tr class="border-b border-gray-100 dark:border-gray-800">
                <th class="text-left px-5 py-3.5 text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">{isBn ? 'রুট' : 'Route'}</th>
                <th class="text-left px-5 py-3.5 text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">{isBn ? 'বেস রেট' : 'Base Rate'}</th>
                <th class="text-left px-5 py-3.5 text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">{isBn ? 'প্রতি কেজি' : 'Per KG'}</th>
                <th class="text-left px-5 py-3.5 text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">{isBn ? 'সময়' : 'Est. Days'}</th>
                <th class="text-left px-5 py-3.5 text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">{isBn ? 'ক্যারিয়ার' : 'Carrier'}</th>
                <th class="text-left px-5 py-3.5 text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">{isBn ? 'স্ট্যাটাস' : 'Status'}</th>
                <th class="text-right px-5 py-3.5 text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">{isBn ? 'অ্যাকশন' : 'Actions'}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-50 dark:divide-gray-800/50">
              {#each filteredZones as zone (zone.id)}
                <tr class="hover:bg-gray-50/50 dark:hover:bg-emerald-950/30 transition-colors">
                  <!-- Route -->
                  <td class="px-5 py-4">
                    <div class="flex items-center gap-2">
                      <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-blue-50 dark:bg-blue-900/30 text-xs font-semibold text-blue-700 dark:text-blue-300">
                        {zone.from_country?.code || '??'}
                      </span>
                      <ArrowRight class="w-3.5 h-3.5 text-gray-400" />
                      <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-green-50 dark:bg-green-900/30 text-xs font-semibold text-green-700 dark:text-green-300">
                        {zone.to_country?.code || '??'}
                      </span>
                      <span class="text-xs text-gray-400 dark:text-gray-500 hidden sm:inline">
                        {zone.from_country?.name || ''} → {zone.to_country?.name || ''}
                      </span>
                    </div>
                  </td>
                  <!-- Base Rate -->
                  <td class="px-5 py-4">
                    <span class="text-sm font-semibold text-gray-900 dark:text-white">{formatMoney(zone.base_rate, zone.currency)}</span>
                  </td>
                  <!-- Per KG -->
                  <td class="px-5 py-4">
                    <span class="text-sm text-gray-600 dark:text-gray-300">{formatMoney(zone.per_kg_rate, zone.currency)}/kg</span>
                  </td>
                  <!-- Estimated Days -->
                  <td class="px-5 py-4">
                    {#if zone.estimated_days}
                      <span class="inline-flex items-center gap-1 text-xs text-gray-600 dark:text-gray-300">
                        <Clock class="w-3 h-3" />
                        {zone.estimated_days} {isBn ? 'দিন' : 'days'}
                      </span>
                    {:else}
                      <span class="text-xs text-gray-400">—</span>
                    {/if}
                  </td>
                  <!-- Carrier -->
                  <td class="px-5 py-4">
                    {#if zone.carrier_name}
                      <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-gray-100 dark:bg-gray-800 text-xs font-medium text-gray-700 dark:text-gray-300">
                        <Truck class="w-3 h-3" />
                        {zone.carrier_name}
                      </span>
                    {:else}
                      <span class="text-xs text-gray-400">—</span>
                    {/if}
                  </td>
                  <!-- Status -->
                  <td class="px-5 py-4">
                    <button
                      type="button"
                      onclick={() => toggleZoneActive(zone)}
                      class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold transition-colors cursor-pointer
                        {zone.is_active
                          ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300 hover:bg-emerald-200'
                          : 'bg-gray-100 text-gray-500 dark:bg-gray-800 dark:text-gray-400 hover:bg-gray-200'}"
                    >
                      <span class="w-1.5 h-1.5 rounded-full {zone.is_active ? 'bg-emerald-500' : 'bg-gray-400'}"></span>
                      {zone.is_active ? (isBn ? 'সক্রিয়' : 'Active') : (isBn ? 'নিষ্ক্রিয়' : 'Inactive')}
                    </button>
                  </td>
                  <!-- Actions -->
                  <td class="px-5 py-4 text-right">
                    <div class="flex items-center justify-end gap-1">
                      <button
                        type="button"
                        onclick={() => openEdit(zone)}
                        class="p-2 rounded-lg text-gray-400 hover:text-violet-600 hover:bg-violet-50 dark:hover:bg-violet-900/30 transition"
                        title={isBn ? 'সম্পাদনা' : 'Edit'}
                      >
                        <Pencil class="w-4 h-4" />
                      </button>
                      <button
                        type="button"
                        onclick={() => deleteZone(zone)}
                        class="p-2 rounded-lg text-gray-400 hover:text-red-600 hover:bg-red-50 dark:hover:bg-red-900/30 transition"
                        title={isBn ? 'মুছুন' : 'Delete'}
                      >
                        <Trash2 class="w-4 h-4" />
                      </button>
                    </div>
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      </div>
    {/if}
  </div>
</div>

<!-- Create / Edit Modal -->
{#if showForm}
  <div class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <!-- Backdrop -->
    <button type="button" class="absolute inset-0 bg-black/50 backdrop-blur-sm" onclick={closeForm}></button>

    <!-- Modal -->
    <div class="relative w-full max-w-lg bg-white dark:bg-[#0D1F17] rounded-2xl shadow-2xl border border-gray-200 dark:border-emerald-900/40 overflow-hidden">
      <!-- Header -->
      <div class="flex items-center justify-between px-6 py-4 border-b border-gray-100 dark:border-gray-800">
        <h2 class="text-lg font-bold text-gray-900 dark:text-white flex items-center gap-2">
          <Globe class="w-5 h-5 text-violet-600" />
          {editingZone
            ? (isBn ? 'শিপিং জোন সম্পাদনা' : 'Edit Shipping Zone')
            : (isBn ? 'নতুন শিপিং জোন' : 'New Shipping Zone')}
        </h2>
        <button type="button" onclick={closeForm} class="p-1.5 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-800 transition">
          <X class="w-5 h-5 text-gray-400" />
        </button>
      </div>

      <!-- Form Body -->
      <form onsubmit={(e) => { e.preventDefault(); saveZone(); }} class="p-6 space-y-5">
        <!-- Route: From → To -->
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="block text-xs font-semibold text-gray-600 dark:text-gray-300 mb-1.5">{isBn ? 'থেকে (দেশ)' : 'From Country'}</label>
            <select
              bind:value={form.from_country_id}
              class="w-full px-3 py-2.5 rounded-xl border border-gray-200 dark:border-gray-700 bg-white dark:bg-[#071510] text-sm text-gray-900 dark:text-white focus:ring-2 focus:ring-violet-500/40 outline-none"
            >
              <option value="">{isBn ? 'নির্বাচন করুন' : 'Select...'}</option>
              {#each countries as c}
                <option value={c.id}>{c.name} ({c.code})</option>
              {/each}
            </select>
          </div>
          <div>
            <label class="block text-xs font-semibold text-gray-600 dark:text-gray-300 mb-1.5">{isBn ? 'পর্যন্ত (দেশ)' : 'To Country'}</label>
            <select
              bind:value={form.to_country_id}
              class="w-full px-3 py-2.5 rounded-xl border border-gray-200 dark:border-gray-700 bg-white dark:bg-[#071510] text-sm text-gray-900 dark:text-white focus:ring-2 focus:ring-violet-500/40 outline-none"
            >
              <option value="">{isBn ? 'নির্বাচন করুন' : 'Select...'}</option>
              {#each countries as c}
                <option value={c.id}>{c.name} ({c.code})</option>
              {/each}
            </select>
          </div>
        </div>

        <!-- Rates -->
        <div class="grid grid-cols-3 gap-4">
          <div>
            <label class="block text-xs font-semibold text-gray-600 dark:text-gray-300 mb-1.5">{isBn ? 'বেস রেট' : 'Base Rate'}</label>
            <div class="relative">
              <DollarSign class="absolute left-3 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-gray-400" />
              <input
                type="number"
                step="0.01"
                min="0.01"
                inputmode="decimal"
                bind:value={form.base_rate}
                class="w-full pl-8 pr-3 py-2.5 rounded-xl border border-gray-200 dark:border-gray-700 bg-white dark:bg-[#071510] text-sm text-gray-900 dark:text-white focus:ring-2 focus:ring-violet-500/40 outline-none"
              />
            </div>
          </div>
          <div>
            <label class="block text-xs font-semibold text-gray-600 dark:text-gray-300 mb-1.5">{isBn ? 'প্রতি কেজি' : 'Per KG Rate'}</label>
            <div class="relative">
              <DollarSign class="absolute left-3 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-gray-400" />
              <input
                type="number"
                step="0.01"
                min="0"
                inputmode="decimal"
                bind:value={form.per_kg_rate}
                class="w-full pl-8 pr-3 py-2.5 rounded-xl border border-gray-200 dark:border-gray-700 bg-white dark:bg-[#071510] text-sm text-gray-900 dark:text-white focus:ring-2 focus:ring-violet-500/40 outline-none"
              />
            </div>
          </div>
          <div>
            <label class="block text-xs font-semibold text-gray-600 dark:text-gray-300 mb-1.5">{isBn ? 'মুদ্রা' : 'Currency'}</label>
            <select
              bind:value={form.currency}
              class="w-full px-3 py-2.5 rounded-xl border border-gray-200 dark:border-gray-700 bg-white dark:bg-[#071510] text-sm text-gray-900 dark:text-white focus:ring-2 focus:ring-violet-500/40 outline-none"
            >
              <option value="USD">USD</option>
              <option value="BDT">BDT</option>
              <option value="EUR">EUR</option>
              <option value="GBP">GBP</option>
              <option value="INR">INR</option>
              <option value="SAR">SAR</option>
              <option value="AED">AED</option>
            </select>
          </div>
        </div>

        <!-- Estimated Days + Carrier -->
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="block text-xs font-semibold text-gray-600 dark:text-gray-300 mb-1.5">{isBn ? 'আনুমানিক দিন' : 'Estimated Days'}</label>
            <div class="relative">
              <Clock class="absolute left-3 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-gray-400" />
              <input
                type="number"
                min="1"
                max="90"
                bind:value={form.estimated_days}
                class="w-full pl-8 pr-3 py-2.5 rounded-xl border border-gray-200 dark:border-gray-700 bg-white dark:bg-[#071510] text-sm text-gray-900 dark:text-white focus:ring-2 focus:ring-violet-500/40 outline-none"
              />
            </div>
          </div>
          <div>
            <label class="block text-xs font-semibold text-gray-600 dark:text-gray-300 mb-1.5">{isBn ? 'ক্যারিয়ার নাম' : 'Carrier Name'}</label>
            <div class="relative">
              <Truck class="absolute left-3 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-gray-400" />
              <input
                type="text"
                bind:value={form.carrier_name}
                placeholder={isBn ? 'যেমন: DHL, FedEx' : 'e.g. DHL, FedEx'}
                class="w-full pl-8 pr-3 py-2.5 rounded-xl border border-gray-200 dark:border-gray-700 bg-white dark:bg-[#071510] text-sm text-gray-900 dark:text-white placeholder-gray-400 focus:ring-2 focus:ring-violet-500/40 outline-none"
              />
            </div>
          </div>
        </div>

        <!-- Active Toggle -->
        <label class="flex items-center gap-3 cursor-pointer">
          <div class="relative">
            <input type="checkbox" bind:checked={form.is_active} class="sr-only peer" />
            <div class="w-11 h-6 bg-gray-200 dark:bg-gray-700 rounded-full peer-checked:bg-violet-600 transition-colors"></div>
            <div class="absolute left-0.5 top-0.5 w-5 h-5 bg-white rounded-full shadow peer-checked:translate-x-5 transition-transform"></div>
          </div>
          <span class="text-sm font-medium text-gray-700 dark:text-gray-300">
            {isBn ? 'সক্রিয়' : 'Active'}
          </span>
        </label>

        <!-- Actions -->
        <div class="flex items-center justify-end gap-3 pt-2">
          <button
            type="button"
            onclick={closeForm}
            class="px-4 py-2.5 rounded-xl text-sm font-medium text-gray-600 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-800 transition"
          >
            {isBn ? 'বাতিল' : 'Cancel'}
          </button>
          <button
            type="submit"
            disabled={saving}
            class="inline-flex items-center gap-2 px-5 py-2.5 bg-gradient-to-r from-violet-600 to-indigo-600 hover:from-violet-700 hover:to-indigo-700 text-white rounded-xl text-sm font-semibold shadow-lg shadow-violet-500/25 transition-all disabled:opacity-50"
          >
            {#if saving}
              <Loader2 class="w-4 h-4 animate-spin" />
            {/if}
            {editingZone
              ? (isBn ? 'আপডেট করুন' : 'Update Zone')
              : (isBn ? 'তৈরি করুন' : 'Create Zone')}
          </button>
        </div>
      </form>
    </div>
  </div>
{/if}
