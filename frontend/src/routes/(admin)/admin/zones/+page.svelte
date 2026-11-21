<script lang="ts">
  import { onMount } from "svelte";
  import { i18n } from "$lib/i18n";

  let isBn = $derived(i18n.isBangla);
  import { api } from "$lib/api";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Switch } from "$lib/components/ui/switch/index.js";
  import LeafletMap, {
    type MapCircle,
    type MapMarker,
  } from "$lib/components/map/leaflet-map.svelte";
  import { toast } from "svelte-sonner";
  import {
    MapPin,
    Plus,
    Trash2,
    RefreshCw,
    Pencil,
    Search,
    X,
    Store,
    Bike,
    Globe,
    CheckCircle2,
    PauseCircle,
    Map as MapIcon,
    EyeOff,
    Navigation,
    AlertTriangle,
    Loader2,
    Building2,
    Crosshair,
  } from "lucide-svelte";

  interface CityRow {
    id: string;
    name: string;
    slug?: string;
    is_active?: boolean;
  }

  interface ZoneRow {
    id: string;
    city_id: string;
    city_name: string;
    name: string;
    type: string;
    is_active: boolean;
    store_count?: number;
    driver_count?: number;
    lat?: number | null;
    lng?: number | null;
    created_at?: string;
  }

  type StatusFilter = "all" | "active" | "inactive";

  const ZONE_TYPES: {
    value: string;
    bn: string;
    en: string;
    radius: number;
  }[] = [
    { value: "area", bn: "এলাকা", en: "Area", radius: 1600 },
    { value: "district", bn: "জেলা", en: "District", radius: 3200 },
    { value: "micro_zone", bn: "মাইক্রো জোন", en: "Micro Zone", radius: 900 },
    { value: "delivery_hex", bn: "হেক্স জোন", en: "Delivery Hex", radius: 600 },
  ];

  const CITY_CENTER_PRESETS: Record<string, [number, number]> = {
    dhaka: [23.8103, 90.4125],
    nilphamari: [25.9318, 88.8561],
    rangpur: [25.7439, 89.2752],
    chattogram: [22.3569, 91.7832],
    chittagong: [22.3569, 91.7832],
    sylhet: [24.8949, 91.8687],
    rajshahi: [24.3745, 88.6042],
    khulna: [22.8456, 89.5403],
    barishal: [22.701, 90.3535],
    mymensingh: [24.7471, 90.4203],
    saidpur: [25.7785, 88.8976],
  };

  let cities = $state<CityRow[]>([]);
  let zones = $state<ZoneRow[]>([]);
  let loading = $state(true);
  let loadError = $state<string | null>(null);

  let showMap = $state(true);
  let searchQuery = $state("");
  let selectedCityFilter = $state("all");
  let statusFilter = $state<StatusFilter>("all");
  let togglingId = $state<string | null>(null);
  let pickedCoords = $state<{ lat: number; lng: number } | null>(null);

  // Create / Edit Modal
  let zoneModalOpen = $state(false);
  let modalMode = $state<"create" | "edit">("create");
  let editingZoneId = $state<string | null>(null);
  let formCityId = $state("");
  let formName = $state("");
  let formType = $state("area");
  let formLat = $state("");
  let formLng = $state("");
  let formActive = $state(true);
  let saving = $state(false);

  // Delete Confirmation Modal
  let deleteTarget = $state<ZoneRow | null>(null);
  let deleting = $state(false);

  function escapeHtml(text: string): string {
    return text
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;")
      .replace(/'/g, "&#39;");
  }

  function getTypeMeta(type: string | undefined) {
    return (
      ZONE_TYPES.find((t) => t.value === type) || {
        value: type || "area",
        bn: "এলাকা",
        en: type || "Area",
        radius: 1500,
      }
    );
  }

  function hasValidCoords(z: ZoneRow): boolean {
    return (
      typeof z.lat === "number" &&
      typeof z.lng === "number" &&
      Number.isFinite(z.lat) &&
      Number.isFinite(z.lng) &&
      !(Math.abs(z.lat) < 0.0001 && Math.abs(z.lng) < 0.0001)
    );
  }

  function getCityPresetCoords(cityId: string): [number, number] | null {
    const city = cities.find((c) => c.id === cityId);
    if (!city) return null;
    const key = (city.slug || city.name || "").trim().toLowerCase();
    for (const [k, coords] of Object.entries(CITY_CENTER_PRESETS)) {
      if (key.includes(k)) return coords;
    }
    return null;
  }

  async function loadData() {
    loading = true;
    loadError = null;
    try {
      const [citiesRes, zonesRes] = await Promise.allSettled([
        api.get<CityRow[]>("/admin/cities"),
        api.get<ZoneRow[]>("/admin/zones"),
      ]);

      const errs: string[] = [];

      if (
        citiesRes.status === "fulfilled" &&
        citiesRes.value.success &&
        Array.isArray(citiesRes.value.data)
      ) {
        cities = citiesRes.value.data;
      } else if (citiesRes.status === "rejected") {
        errs.push(isBn ? "সিটি তালিকা" : "City list");
      }

      if (
        zonesRes.status === "fulfilled" &&
        zonesRes.value.success &&
        Array.isArray(zonesRes.value.data)
      ) {
        zones = zonesRes.value.data;
      } else if (zonesRes.status === "rejected") {
        errs.push(isBn ? "জোন তালিকা" : "Zone list");
      }

      if (errs.length > 0) {
        loadError = isBn
          ? `${errs.join(" ও ")} লোড করা যায়নি। পুনরায় চেষ্টা করুন।`
          : `Failed to load ${errs.join(" and ")}. Please try again.`;
        toast.error(loadError);
      }
    } catch (err) {
      loadError =
        err instanceof Error
          ? err.message
          : isBn
            ? "জোন ডেটা লোড করা যায়নি"
            : "Failed to load zone data";
      toast.error(loadError);
    } finally {
      loading = false;
    }
  }

  // City filter options combining /admin/cities and any city_name present in zones
  const cityFilterOptions = $derived.by(() => {
    const map = new Map<string, string>();
    for (const c of cities) {
      if (c.name) map.set(c.name, c.name);
    }
    for (const z of zones) {
      if (z.city_name) map.set(z.city_name, z.city_name);
    }
    return Array.from(map.values()).sort((a, b) => a.localeCompare(b));
  });

  const activeZonesCount = $derived(zones.filter((z) => z.is_active).length);
  const inactiveZonesCount = $derived(zones.filter((z) => !z.is_active).length);
  const totalStoresCount = $derived(
    zones.reduce((sum, z) => sum + (Number(z.store_count) || 0), 0),
  );
  const totalDriversCount = $derived(
    zones.reduce((sum, z) => sum + (Number(z.driver_count) || 0), 0),
  );
  const uniqueCitiesCount = $derived(
    Math.max(
      cities.length,
      new Set(zones.map((z) => z.city_name).filter(Boolean)).size,
    ),
  );

  const filteredZones = $derived.by(() => {
    const q = searchQuery.trim().toLowerCase();
    return zones.filter((z) => {
      if (selectedCityFilter !== "all" && z.city_name !== selectedCityFilter)
        return false;
      if (statusFilter === "active" && !z.is_active) return false;
      if (statusFilter === "inactive" && z.is_active) return false;
      if (!q) return true;
      const meta = getTypeMeta(z.type);
      return (
        (z.name || "").toLowerCase().includes(q) ||
        (z.city_name || "").toLowerCase().includes(q) ||
        (z.type || "").toLowerCase().includes(q) ||
        meta.bn.toLowerCase().includes(q)
      );
    });
  });

  const mappedZones = $derived(filteredZones.filter(hasValidCoords));

  const mapCircles = $derived<MapCircle[]>(
    mappedZones.map((z) => {
      const meta = getTypeMeta(z.type);
      const color = z.is_active ? "#10B981" : "#64748B";
      const stores = Number(z.store_count) || 0;
      const drivers = Number(z.driver_count) || 0;
      const statusLabel = z.is_active
        ? isBn
          ? "সক্রিয়"
          : "Active"
        : isBn
          ? "নিষ্ক্রিয়"
          : "Inactive";
      const popupHtml = `<div style="font-family:inherit;min-width:170px;line-height:1.45;">
				<div style="font-weight:800;font-size:13px;color:#0f172a;">${escapeHtml(z.name)}</div>
				<div style="font-size:11px;color:#475569;margin-top:2px;">${escapeHtml(z.city_name)} · ${escapeHtml(meta.bn)} (${escapeHtml(meta.en)})</div>
				<div style="margin-top:6px;display:flex;gap:6px;flex-wrap:wrap;font-size:11px;font-weight:700;">
					<span style="padding:2px 7px;border-radius:999px;background:${z.is_active ? "#dcfce7" : "#e2e8f0"};color:${z.is_active ? "#15803d" : "#475569"};">${statusLabel}</span>
					<span style="padding:2px 7px;border-radius:999px;background:#ede9fe;color:#5b4dff;">${isBn ? "স্টোর:" : "Stores:"} ${stores}</span>
					<span style="padding:2px 7px;border-radius:999px;background:#fef3c7;color:#b45309;">${isBn ? "রাইডার:" : "Riders:"} ${drivers}</span>
				</div>
			</div>`;
      return {
        id: `circle-${z.id}`,
        lat: z.lat as number,
        lng: z.lng as number,
        radius: meta.radius,
        color,
        fillColor: color,
        fillOpacity: z.is_active ? 0.24 : 0.16,
        popup: popupHtml,
      };
    }),
  );

  const mapMarkers = $derived<MapMarker[]>(
    mappedZones.map((z) => {
      const meta = getTypeMeta(z.type);
      const stores = Number(z.store_count) || 0;
      const drivers = Number(z.driver_count) || 0;
      const statusLabel = z.is_active
        ? isBn
          ? "সক্রিয়"
          : "Active"
        : isBn
          ? "নিষ্ক্রিয়"
          : "Inactive";
      const popupHtml = `<div style="font-family:inherit;min-width:175px;line-height:1.45;">
				<div style="font-weight:800;font-size:13px;color:#0f172a;">${escapeHtml(z.name)}</div>
				<div style="font-size:11px;color:#475569;margin-top:2px;">${isBn ? "সিটি:" : "City:"} <strong>${escapeHtml(z.city_name)}</strong></div>
				<div style="font-size:11px;color:#475569;">${isBn ? "ধরন:" : "Type:"} ${escapeHtml(isBn ? meta.bn : meta.en)}</div>
				<div style="margin-top:6px;display:flex;gap:6px;flex-wrap:wrap;font-size:11px;font-weight:700;">
					<span style="padding:2px 7px;border-radius:999px;background:${z.is_active ? "#dcfce7" : "#e2e8f0"};color:${z.is_active ? "#15803d" : "#475569"};">${statusLabel}</span>
					<span style="padding:2px 7px;border-radius:999px;background:#ede9fe;color:#5b4dff;">${isBn ? "স্টোর:" : "Stores:"} ${stores}</span>
					<span style="padding:2px 7px;border-radius:999px;background:#fef3c7;color:#b45309;">${isBn ? "রাইডার:" : "Riders:"} ${drivers}</span>
				</div>
			</div>`;
      return {
        id: `marker-${z.id}`,
        lat: z.lat as number,
        lng: z.lng as number,
        label: z.name,
        kind: "pin",
        color: z.is_active ? "#10B981" : "#64748B",
        popup: popupHtml,
      };
    }),
  );

  const selectedCityNameForModal = $derived(
    cities.find((c) => c.id === formCityId)?.name ||
      (isBn ? "নির্বাচিত সিটি" : "Selected City"),
  );

  function openCreateModal(prefill?: { lat: number; lng: number }) {
    modalMode = "create";
    editingZoneId = null;
    formCityId = cities[0]?.id || "";
    formName = "";
    formType = "area";
    formLat = prefill ? prefill.lat.toFixed(5) : "";
    formLng = prefill ? prefill.lng.toFixed(5) : "";
    formActive = true;
    zoneModalOpen = true;
  }

  function openEditModal(z: ZoneRow) {
    modalMode = "edit";
    editingZoneId = z.id;
    formCityId =
      z.city_id ||
      cities.find((c) => c.name === z.city_name)?.id ||
      cities[0]?.id ||
      "";
    formName = z.name;
    formType = z.type || "area";
    formLat = hasValidCoords(z) ? String(z.lat) : "";
    formLng = hasValidCoords(z) ? String(z.lng) : "";
    formActive = z.is_active;
    zoneModalOpen = true;
  }

  function closeModals() {
    if (saving || deleting) return;
    zoneModalOpen = false;
    deleteTarget = null;
  }

  function handleKeydown(e: KeyboardEvent) {
    if (e.key === "Escape" && (zoneModalOpen || deleteTarget)) {
      closeModals();
    }
  }

  function applyCityCenterToForm() {
    const coords = getCityPresetCoords(formCityId);
    if (!coords) {
      toast.info(
        isBn
          ? "এই সিটির ডিফল্ট কো-অর্ডিনেট সার্ভার থেকে স্বয়ংক্রিয়ভাবে নির্ধারিত হবে"
          : "Default city coordinates will be assigned automatically by server",
      );
      return;
    }
    formLat = coords[0].toFixed(5);
    formLng = coords[1].toFixed(5);
    toast.success(
      isBn
        ? `${selectedCityNameForModal}-এর কেন্দ্রের কো-অর্ডিনেট বসানো হয়েছে`
        : `Center coordinates set for ${selectedCityNameForModal}`,
    );
  }

  async function saveZone(e: SubmitEvent) {
    e.preventDefault();
    const trimmedName = formName.trim();
    if (!trimmedName) {
      toast.error(isBn ? "জোনের নাম আবশ্যক" : "Zone name is required");
      return;
    }
    if (cities.length > 0 && !formCityId) {
      toast.error(
        isBn ? "অনুগ্রহ করে একটি সিটি নির্বাচন করুন" : "Please select a city",
      );
      return;
    }

    const latTrim = formLat.trim();
    const lngTrim = formLng.trim();
    let parsedLat: number | undefined;
    let parsedLng: number | undefined;

    if (latTrim || lngTrim) {
      const latNum = Number(latTrim);
      const lngNum = Number(lngTrim);
      if (
        !Number.isFinite(latNum) ||
        !Number.isFinite(lngNum) ||
        latNum < -90 ||
        latNum > 90 ||
        lngNum < -180 ||
        lngNum > 180
      ) {
        toast.error(
          isBn
            ? "সঠিক অক্ষাংশ (Lat) ও দ্রাঘিমাংশ (Lng) লিখুন অথবা দুটোই ফাঁকা রাখুন"
            : "Enter valid latitude and longitude or leave both empty",
        );
        return;
      }
      parsedLat = latNum;
      parsedLng = lngNum;
    }

    const payload: Record<string, unknown> = {
      name: trimmedName,
      type: formType,
      is_active: formActive,
    };
    if (formCityId) payload.city_id = formCityId;
    if (parsedLat !== undefined && parsedLng !== undefined) {
      payload.lat = parsedLat;
      payload.lng = parsedLng;
    }

    saving = true;
    try {
      if (modalMode === "create") {
        const res = await api.post("/admin/zones", payload);
        if (!res.success) {
          toast.error(
            res.error ||
              res.message ||
              (isBn ? "নতুন জোন তৈরি করা যায়নি" : "Failed to create new zone"),
          );
          return;
        }
        toast.success(
          isBn
            ? `"${trimmedName}" জোন সফলভাবে যুক্ত হয়েছে!`
            : `Zone "${trimmedName}" added successfully!`,
        );
      } else if (editingZoneId) {
        const res = await api.put(`/admin/zones/${editingZoneId}`, payload);
        if (!res.success) {
          toast.error(
            res.error ||
              res.message ||
              (isBn ? "জোন আপডেট করা যায়নি" : "Failed to update zone"),
          );
          return;
        }
        toast.success(
          isBn
            ? `"${trimmedName}" জোন সফলভাবে আপডেট হয়েছে!`
            : `Zone "${trimmedName}" updated successfully!`,
        );
      }
      zoneModalOpen = false;
      pickedCoords = null;
      await loadData();
    } catch (err) {
      toast.error(
        err instanceof Error
          ? err.message
          : isBn
            ? "জোন সংরক্ষণ ব্যর্থ হয়েছে"
            : "Failed to save zone",
      );
    } finally {
      saving = false;
    }
  }

  async function toggleZone(z: ZoneRow, nextState: boolean) {
    const prevState = z.is_active;
    if (prevState === nextState) return;

    togglingId = z.id;
    zones = zones.map((item) =>
      item.id === z.id ? { ...item, is_active: nextState } : item,
    );

    try {
      const res = await api.put(`/admin/zones/${z.id}`, {
        is_active: nextState,
      });
      if (!res.success) {
        zones = zones.map((item) =>
          item.id === z.id ? { ...item, is_active: prevState } : item,
        );
        toast.error(
          res.error ||
            res.message ||
            (isBn
              ? "জোন স্ট্যাটাস আপডেট করা যায়নি"
              : "Failed to update zone status"),
        );
        return;
      }
      toast.success(
        isBn
          ? `${z.name} এখন ${nextState ? "সক্রিয়" : "নিষ্ক্রিয়"}`
          : `${z.name} is now ${nextState ? "active" : "inactive"}`,
      );
    } catch (err) {
      zones = zones.map((item) =>
        item.id === z.id ? { ...item, is_active: prevState } : item,
      );
      toast.error(
        err instanceof Error
          ? err.message
          : isBn
            ? "স্ট্যাটাস আপডেট ব্যর্থ হয়েছে"
            : "Status update failed",
      );
    } finally {
      togglingId = null;
    }
  }

  async function confirmDeleteZone() {
    if (!deleteTarget) return;
    deleting = true;
    const target = deleteTarget;
    try {
      const res = await api.delete(`/admin/zones/${target.id}`);
      if (!res.success) {
        toast.error(
          res.error ||
            res.message ||
            (isBn ? "জোনটি মুছা যায়নি" : "Failed to delete zone"),
        );
        return;
      }
      zones = zones.filter((z) => z.id !== target.id);
      deleteTarget = null;
      toast.success(
        isBn
          ? `"${target.name}" জোন মুছে ফেলা হয়েছে`
          : `Zone "${target.name}" deleted successfully`,
      );
    } catch (err) {
      toast.error(
        err instanceof Error
          ? err.message
          : isBn
            ? "ব্যবহৃত জোন মুছা যায়নি"
            : "Cannot delete zone in use",
      );
    } finally {
      deleting = false;
    }
  }

  function resetFilters() {
    searchQuery = "";
    selectedCityFilter = "all";
    statusFilter = "all";
  }

  onMount(loadData);
</script>

<svelte:head
  ><title>{isBn ? "জিও জোন ম্যানেজার" : "Geo Zone Manager"} | KAZI Admin</title
  ></svelte:head
>
<svelte:window onkeydown={handleKeydown} />

<div class="max-w-7xl mx-auto space-y-6 pb-10">
  <!-- Header -->
  <div class="flex items-start sm:items-center justify-between flex-wrap gap-3">
    <div>
      <h1
        class="text-2xl font-black text-slate-900 dark:text-white flex items-center gap-2.5"
      >
        <span
          class="w-10 h-10 rounded-2xl bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-violet-400 flex items-center justify-center shrink-0"
        >
          <MapPin class="w-5 h-5" />
        </span>
        {isBn
          ? "সার্ভিস জোন ও কভারেজ ম্যানেজার"
          : "Service Zone & Coverage Manager"}
      </h1>
      <p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
        {isBn
          ? "শহরভিত্তিক ডেলিভারি জোন, লাইভ কভারেজ ম্যাপ, সংযুক্ত স্টোর ও রাইডার পরিচালনা করুন"
          : "Manage city-level delivery zones, live coverage map, connected stores, and active riders"}
      </p>
    </div>

    <div class="flex items-center flex-wrap gap-2">
      <Button
        variant="outline"
        size="sm"
        onclick={() => (showMap = !showMap)}
        class="rounded-xl text-xs font-semibold cursor-pointer border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800"
      >
        {#if showMap}
          <EyeOff class="w-3.5 h-3.5 mr-1.5" />
          {isBn ? "ম্যাপ লুকান" : "Hide Map"}
        {:else}
          <MapIcon class="w-3.5 h-3.5 mr-1.5" />
          {isBn ? "ম্যাপ দেখুন" : "Show Map"}
        {/if}
      </Button>
      <Button
        variant="outline"
        size="sm"
        onclick={loadData}
        disabled={loading}
        class="rounded-xl text-xs font-semibold cursor-pointer border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800"
      >
        <RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
        {isBn ? "রিফ্রেশ" : "Refresh"}
      </Button>
      <Button
        size="sm"
        onclick={() => openCreateModal()}
        class="rounded-xl bg-[#5B4DFF] hover:bg-[#4c3ee6] text-white text-xs font-bold cursor-pointer shadow-xs"
      >
        <Plus class="w-4 h-4 mr-1" />
        {isBn ? "নতুন জোন যোগ করুন" : "Add New Zone"}
      </Button>
    </div>
  </div>

  {#if loadError}
    <div
      class="rounded-2xl border border-rose-200 dark:border-rose-500/30 bg-rose-50 dark:bg-rose-500/10 px-4 py-3 flex items-center justify-between gap-3 text-xs text-rose-700 dark:text-rose-300"
    >
      <div class="flex items-center gap-2">
        <AlertTriangle class="w-4 h-4 shrink-0" />
        <span>{loadError}</span>
      </div>
      <button
        type="button"
        onclick={loadData}
        class="font-bold underline hover:no-underline cursor-pointer shrink-0"
      >
        {isBn ? "পুনরায় চেষ্টা" : "Retry"}
      </button>
    </div>
  {/if}

  <!-- 4 Clickable KPI Cards -->
  <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
    <button
      type="button"
      onclick={resetFilters}
      class="text-left group rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 shadow-xs hover:shadow-md hover:border-slate-300 dark:hover:border-slate-700 transition-all cursor-pointer {statusFilter ===
        'all' && selectedCityFilter === 'all'
        ? 'ring-2 ring-[#5B4DFF]/25'
        : ''}"
    >
      <div class="flex items-center justify-between">
        <span class="text-xs font-semibold text-slate-500 dark:text-slate-400"
          >{isBn ? "মোট জোন" : "Total Zones"}</span
        >
        <Globe class="w-4 h-4 text-[#5B4DFF] dark:text-violet-400" />
      </div>
      <p class="text-2xl font-black text-slate-900 dark:text-white mt-2">
        {zones.length}
      </p>
      <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
        {isBn ? "সব জোন ও ফিল্টার রিসেট" : "All zones & reset filters"}
      </p>
    </button>

    <button
      type="button"
      onclick={() => (statusFilter = "active")}
      class="text-left group rounded-2xl border border-emerald-200/80 dark:border-emerald-500/25 bg-emerald-50/50 dark:bg-emerald-500/10 p-4 shadow-xs hover:shadow-md hover:border-emerald-300 dark:hover:border-emerald-500/40 transition-all cursor-pointer {statusFilter ===
      'active'
        ? 'ring-2 ring-emerald-500/40'
        : ''}"
    >
      <div class="flex items-center justify-between">
        <span
          class="text-xs font-semibold text-emerald-700 dark:text-emerald-300"
          >{isBn ? "সক্রিয় জোন" : "Active Zones"}</span
        >
        <CheckCircle2 class="w-4 h-4 text-emerald-600 dark:text-emerald-400" />
      </div>
      <p
        class="text-2xl font-black text-emerald-700 dark:text-emerald-300 mt-2"
      >
        {activeZonesCount}
      </p>
      <p class="text-[11px] text-emerald-700/80 dark:text-emerald-400/80 mt-1">
        {isBn ? "লাইভ ডেলিভারি চালু আছে" : "Live delivery active"}
      </p>
    </button>

    <button
      type="button"
      onclick={() => (statusFilter = "inactive")}
      class="text-left group rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/70 p-4 shadow-xs hover:shadow-md hover:border-slate-300 dark:hover:border-slate-700 transition-all cursor-pointer {statusFilter ===
      'inactive'
        ? 'ring-2 ring-slate-400/50'
        : ''}"
    >
      <div class="flex items-center justify-between">
        <span class="text-xs font-semibold text-slate-600 dark:text-slate-400"
          >{isBn ? "নিষ্ক্রিয় জোন" : "Inactive Zones"}</span
        >
        <PauseCircle class="w-4 h-4 text-slate-500 dark:text-slate-400" />
      </div>
      <p class="text-2xl font-black text-slate-800 dark:text-slate-200 mt-2">
        {inactiveZonesCount}
      </p>
      <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
        {isBn ? "সাময়িকভাবে বন্ধ আছে" : "Temporarily paused"}
      </p>
    </button>

    <button
      type="button"
      onclick={() => (showMap = true)}
      class="text-left group rounded-2xl border border-violet-200/80 dark:border-violet-500/25 bg-violet-50/40 dark:bg-violet-500/10 p-4 shadow-xs hover:shadow-md hover:border-violet-300 dark:hover:border-violet-500/40 transition-all cursor-pointer"
    >
      <div class="flex items-center justify-between">
        <span
          class="text-xs font-semibold text-violet-800 dark:text-violet-300"
        >
          {isBn ? "মোট সিটি ও সংযুক্ত স্টোর" : "Total Cities & Stores"}
        </span>
        <Building2 class="w-4 h-4 text-[#5B4DFF] dark:text-violet-400" />
      </div>
      <p class="text-xl font-black text-[#5B4DFF] dark:text-violet-300 mt-2">
        {uniqueCitiesCount}
        {isBn ? "টি সিটি" : "Cities"} · {totalStoresCount}
        {isBn ? "টি স্টোর" : "Stores"}
      </p>
      <p class="text-[11px] text-violet-700/80 dark:text-violet-400/80 mt-1">
        {isBn
          ? `মোট সংযুক্ত রাইডার: ${totalDriversCount} জন`
          : `Connected Riders: ${totalDriversCount}`}
      </p>
    </button>
  </div>

  <!-- Collapsible Live Coverage Map -->
  {#if showMap}
    <Card
      class="rounded-3xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-xs"
    >
      <div
        class="px-5 py-3.5 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between flex-wrap gap-3"
      >
        <div class="flex items-center gap-2">
          <MapIcon class="w-4 h-4 text-[#5B4DFF] dark:text-violet-400" />
          <h2 class="text-sm font-bold text-slate-900 dark:text-white">
            {isBn ? "লাইভ সার্ভিস কভারেজ ম্যাপ" : "Live Service Coverage Map"}
          </h2>
          <Badge
            variant="outline"
            class="text-[10px] font-bold border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300"
          >
            {mappedZones.length}/{filteredZones.length}
            {isBn ? "জোন ম্যাপে প্রদর্শিত" : "zones displayed on map"}
          </Badge>
        </div>
        <div
          class="flex items-center gap-4 text-[11px] font-semibold text-slate-600 dark:text-slate-400"
        >
          <span class="inline-flex items-center gap-1.5">
            <span class="w-2.5 h-2.5 rounded-full bg-emerald-500"></span>
            {isBn ? "সক্রিয় জোন" : "Active Zone"}
          </span>
          <span class="inline-flex items-center gap-1.5">
            <span class="w-2.5 h-2.5 rounded-full bg-slate-500"></span>
            {isBn ? "নিষ্ক্রিয় জোন" : "Inactive Zone"}
          </span>
        </div>
      </div>

      <CardContent class="p-4 space-y-3">
        <LeafletMap
          center={[23.8103, 90.4125]}
          zoom={11}
          markers={mapMarkers}
          circles={mapCircles}
          fitBounds={true}
          height="h-[360px]"
          onMapClick={(lat, lng) => {
            pickedCoords = { lat, lng };
          }}
        />

        {#if pickedCoords}
          <div
            class="flex items-center justify-between flex-wrap gap-2 px-3.5 py-2.5 rounded-xl bg-violet-50 dark:bg-violet-500/15 border border-violet-200/80 dark:border-violet-500/30 text-xs"
          >
            <div
              class="flex items-center gap-2 text-violet-900 dark:text-violet-200 font-semibold"
            >
              <Crosshair
                class="w-4 h-4 text-[#5B4DFF] dark:text-violet-400 shrink-0"
              />
              <span>
                {isBn ? "নির্বাচিত ম্যাপ পয়েন্ট:" : "Selected Map Point:"}
                <strong class="font-mono"
                  >{pickedCoords.lat.toFixed(5)}, {pickedCoords.lng.toFixed(
                    5,
                  )}</strong
                >
              </span>
            </div>
            <div class="flex items-center gap-2">
              <Button
                size="sm"
                onclick={() => pickedCoords && openCreateModal(pickedCoords)}
                class="h-8 rounded-lg bg-[#5B4DFF] hover:bg-[#4c3ee6] text-white text-[11px] font-bold cursor-pointer"
              >
                <Plus class="w-3.5 h-3.5 mr-1" />
                {isBn ? "এখানে নতুন জোন যোগ করুন" : "Add New Zone Here"}
              </Button>
              <button
                type="button"
                onclick={() => (pickedCoords = null)}
                aria-label={isBn ? "পয়েন্ট মুছুন" : "Clear Point"}
                class="p-1 rounded-lg text-violet-600 dark:text-violet-300 hover:bg-violet-100 dark:hover:bg-violet-500/20 cursor-pointer"
              >
                <X class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        {:else}
          <p class="text-[11px] text-slate-500 dark:text-slate-400">
            {isBn
              ? "টিপস: যেকোনো জোনের মার্কার বা সার্কেলে ক্লিক করে স্টোর ও রাইডার সংখ্যা দেখুন, অথবা ম্যাপের যেকোনো স্থানে ক্লিক করে নতুন জোনের কো-অর্ডিনেট নিন।"
              : "Tip: Click any zone marker or circle to view store & rider counts, or click anywhere on the map to set new zone coordinates."}
          </p>
        {/if}
      </CardContent>
    </Card>
  {/if}

  <!-- Search + City Filter + Status Filter Toolbar -->
  <Card
    class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs"
  >
    <CardContent
      class="p-4 flex flex-col lg:flex-row lg:items-center justify-between gap-3"
    >
      <div class="flex flex-col sm:flex-row sm:items-center gap-2.5 flex-1">
        <!-- Search -->
        <div class="relative flex-1 max-w-md">
          <Search
            class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
          />
          <input
            type="text"
            bind:value={searchQuery}
            placeholder={isBn
              ? "জোন বা সিটির নাম খুঁজুন..."
              : "Search by zone or city name..."}
            class="w-full h-10 pl-9 pr-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-900 dark:text-slate-100 placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF]"
          />
          {#if searchQuery.trim()}
            <button
              type="button"
              onclick={() => (searchQuery = "")}
              aria-label={isBn ? "সার্চ মুছুন" : "Clear search"}
              class="absolute right-2.5 top-1/2 -translate-y-1/2 p-1 rounded-lg text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-200/70 dark:hover:bg-slate-800 cursor-pointer"
            >
              <X class="w-3.5 h-3.5" />
            </button>
          {/if}
        </div>

        <!-- City Filter -->
        <select
          bind:value={selectedCityFilter}
          aria-label={isBn ? "সিটি ফিল্টার" : "City filter"}
          class="h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-semibold text-slate-800 dark:text-slate-200 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF]"
        >
          <option value="all"
            >{isBn ? "সব সিটি" : "All Cities"} ({cityFilterOptions.length})</option
          >
          {#each cityFilterOptions as cityName (cityName)}
            <option value={cityName}>{cityName}</option>
          {/each}
        </select>
      </div>

      <!-- Status Filter Chips -->
      <div class="flex items-center flex-wrap gap-1.5">
        <button
          type="button"
          onclick={() => (statusFilter = "all")}
          class="px-3 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {statusFilter ===
          'all'
            ? 'bg-[#5B4DFF] text-white border-[#5B4DFF]'
            : 'bg-white dark:bg-slate-950 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800'}"
        >
          {isBn ? "সব" : "All"} ({zones.length})
        </button>
        <button
          type="button"
          onclick={() => (statusFilter = "active")}
          class="px-3 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {statusFilter ===
          'active'
            ? 'bg-emerald-600 text-white border-emerald-600'
            : 'bg-white dark:bg-slate-950 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800'}"
        >
          {isBn ? "সক্রিয়" : "Active"} ({activeZonesCount})
        </button>
        <button
          type="button"
          onclick={() => (statusFilter = "inactive")}
          class="px-3 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {statusFilter ===
          'inactive'
            ? 'bg-slate-700 text-white border-slate-700 dark:bg-slate-200 dark:text-slate-900 dark:border-slate-200'
            : 'bg-white dark:bg-slate-950 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800'}"
        >
          {isBn ? "নিষ্ক্রিয়" : "Inactive"} ({inactiveZonesCount})
        </button>
      </div>
    </CardContent>
  </Card>

  <!-- Zone Cards Grid -->
  {#if loading && zones.length === 0}
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      {#each [1, 2, 3, 4, 5, 6] as i (i)}
        <div
          class="h-44 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 animate-pulse space-y-3"
        >
          <div class="h-4 w-36 bg-slate-200 dark:bg-slate-800 rounded"></div>
          <div class="flex gap-2">
            <div
              class="h-5 w-16 bg-slate-100 dark:bg-slate-800 rounded-full"
            ></div>
            <div
              class="h-5 w-24 bg-slate-100 dark:bg-slate-800 rounded-full"
            ></div>
          </div>
          <div
            class="h-8 w-full bg-slate-100 dark:bg-slate-800/70 rounded-xl mt-4"
          ></div>
        </div>
      {/each}
    </div>
  {:else if filteredZones.length === 0}
    <Card
      class="rounded-3xl border-dashed border-slate-300 dark:border-slate-700 bg-white/60 dark:bg-slate-900/50"
    >
      <CardContent class="py-16 px-6 text-center space-y-3">
        <MapPin class="w-10 h-10 mx-auto text-slate-300 dark:text-slate-700" />
        <p class="text-sm font-bold text-slate-700 dark:text-slate-300">
          {isBn ? "কোনো সার্ভিস জোন পাওয়া যায়নি" : "No service zones found"}
        </p>
        <p class="text-xs text-slate-400 dark:text-slate-500">
          {isBn
            ? "ফিল্টার রিসেট করুন অথবা নতুন একটি সার্ভিস জোন যোগ করুন"
            : "Reset filters or add a new service zone"}
        </p>
        <div class="flex items-center justify-center gap-2 pt-1">
          {#if searchQuery || selectedCityFilter !== "all" || statusFilter !== "all"}
            <Button
              variant="outline"
              size="sm"
              onclick={resetFilters}
              class="rounded-xl text-xs font-bold cursor-pointer dark:border-slate-700"
            >
              {isBn ? "ফিল্টার রিসেট" : "Reset Filters"}
            </Button>
          {/if}
          <Button
            size="sm"
            onclick={() => openCreateModal()}
            class="rounded-xl bg-[#5B4DFF] hover:bg-[#4c3ee6] text-white text-xs font-bold cursor-pointer"
          >
            <Plus class="w-3.5 h-3.5 mr-1" />
            {isBn ? "নতুন জোন যোগ করুন" : "Add New Zone"}
          </Button>
        </div>
      </CardContent>
    </Card>
  {:else}
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      {#each filteredZones as z (z.id)}
        {@const typeMeta = getTypeMeta(z.type)}
        {@const storeCount = Number(z.store_count) || 0}
        {@const driverCount = Number(z.driver_count) || 0}
        {@const isInUse = storeCount > 0 || driverCount > 0}
        <Card
          class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 hover:shadow-md hover:border-slate-300 dark:hover:border-slate-700 transition-all overflow-hidden"
        >
          <CardContent class="p-4 flex flex-col justify-between gap-4 h-full">
            <div class="space-y-3">
              <!-- Top row: Name + status badge -->
              <div class="flex items-start justify-between gap-2">
                <div class="min-w-0">
                  <div class="flex items-center gap-2">
                    <span
                      class="w-2.5 h-2.5 rounded-full shrink-0 {z.is_active
                        ? 'bg-emerald-500 shadow-[0_0_8px_rgba(16,185,129,0.6)]'
                        : 'bg-slate-400 dark:bg-slate-600'}"
                    ></span>
                    <h3
                      class="font-bold text-sm text-slate-900 dark:text-white truncate"
                    >
                      {z.name}
                    </h3>
                  </div>
                  <div class="flex items-center flex-wrap gap-1.5 mt-2">
                    <Badge
                      variant="outline"
                      class="text-[10px] font-bold border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 bg-slate-50 dark:bg-slate-800"
                    >
                      {z.city_name}
                    </Badge>
                    <Badge
                      variant="outline"
                      class="text-[10px] font-semibold border-violet-200 dark:border-violet-500/30 bg-violet-50 dark:bg-violet-500/15 text-[#5B4DFF] dark:text-violet-300"
                    >
                      {typeMeta.bn} ({typeMeta.en})
                    </Badge>
                  </div>
                </div>
                <Badge
                  variant="outline"
                  class="text-[10px] font-bold shrink-0 {z.is_active
                    ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/30'
                    : 'bg-slate-100 text-slate-600 border-slate-200 dark:bg-slate-800 dark:text-slate-400 dark:border-slate-700'}"
                >
                  z.is_active ? (isBn ? 'সক্রিয়' : 'Active') : (isBn ?
                  'নিষ্ক্রিয়' : 'Inactive')
                </Badge>
              </div>

              <!-- Stats Pills: Stores, Drivers, GPS -->
              <div class="flex items-center flex-wrap gap-2">
                <span
                  class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-xl bg-indigo-50/80 dark:bg-indigo-500/15 text-indigo-700 dark:text-indigo-300 text-[11px] font-bold"
                >
                  <Store class="w-3.5 h-3.5" />
                  {isBn ? "স্টোর:" : "Stores:"}
                  {storeCount}
                  {isBn ? "টি" : ""}
                </span>
                <span
                  class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-xl bg-amber-50/80 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 text-[11px] font-bold"
                >
                  <Bike class="w-3.5 h-3.5" />
                  {isBn ? "রাইডার:" : "Riders:"}
                  {driverCount}
                  {isBn ? "জন" : ""}
                </span>
              </div>

              <div class="flex items-center gap-1.5">
                <span
                  class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-slate-100 dark:bg-slate-800 text-[10px] font-mono text-slate-600 dark:text-slate-400"
                >
                  <Navigation class="w-3 h-3 text-slate-400" />
                  {#if hasValidCoords(z)}
                    {(z.lat as number).toFixed(4)}, {(z.lng as number).toFixed(
                      4,
                    )}
                  {:else}
                    {isBn ? "কো-অর্ডিনেট সেট করা নেই" : "Coordinates not set"}
                  {/if}
                </span>
              </div>
            </div>

            <!-- Card Footer Controls -->
            <div
              class="pt-3 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between gap-2"
            >
              <div class="flex items-center gap-2">
                <Switch
                  checked={z.is_active}
                  disabled={togglingId === z.id}
                  onCheckedChange={(checked) => toggleZone(z, Boolean(checked))}
                  aria-label={isBn
                    ? `${z.name} সক্রিয়/নিষ্ক্রিয় টগল`
                    : `Toggle ${z.name} active status`}
                />
                <span
                  class="text-[11px] font-semibold text-slate-600 dark:text-slate-400"
                >
                  {#if togglingId === z.id}
                    {isBn ? "আপডেট হচ্ছে..." : "Updating..."}
                  {:else}
                    z.is_active ? (isBn ? 'চালু' : 'Active') : (isBn ? 'বন্ধ' :
                    'Inactive')
                  {/if}
                </span>
              </div>

              <div class="flex items-center gap-1.5">
                <Button
                  size="sm"
                  variant="outline"
                  onclick={() => openEditModal(z)}
                  class="h-8 px-2.5 rounded-xl text-[11px] font-bold cursor-pointer border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800"
                >
                  <Pencil class="w-3.5 h-3.5 mr-1" />
                  {isBn ? "এডিট" : "Edit"}
                </Button>
                <button
                  type="button"
                  disabled={isInUse}
                  onclick={() => {
                    if (!isInUse) deleteTarget = z;
                  }}
                  title={isInUse
                    ? isBn
                      ? `এই জোনে ${storeCount}টি স্টোর ও ${driverCount}জন রাইডার সংযুক্ত থাকায় মুছা যাবে না`
                      : `Cannot delete zone with ${storeCount} stores and ${driverCount} riders connected`
                    : isBn
                      ? "জোনটি মুছুন"
                      : "Delete zone"}
                  aria-label={isBn
                    ? `${z.name} ডিলিট করুন`
                    : `Delete ${z.name}`}
                  class="h-8 w-8 inline-flex items-center justify-center rounded-xl border transition-colors {isInUse
                    ? 'border-slate-200 dark:border-slate-800 text-slate-300 dark:text-slate-600 cursor-not-allowed bg-slate-50 dark:bg-slate-900/60'
                    : 'border-rose-200 dark:border-rose-500/30 text-rose-500 dark:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-500/15 cursor-pointer'}"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </CardContent>
        </Card>
      {/each}
    </div>
  {/if}
</div>

<!-- Create / Edit Zone Modal -->
{#if zoneModalOpen}
  <div class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <button
      type="button"
      aria-label={isBn ? "মডাল বন্ধ করুন" : "Close modal"}
      onclick={closeModals}
      class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
    ></button>
    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="zone-modal-title"
      class="relative z-10 w-full max-w-lg rounded-3xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden"
    >
      <div
        class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between"
      >
        <div>
          <h2
            id="zone-modal-title"
            class="text-base font-black text-slate-900 dark:text-white"
          >
            modalMode === 'create' ? (isBn ? 'নতুন সার্ভিস জোন যোগ করুন' : 'Add
            New Service Zone') : (isBn ? 'সার্ভিস জোন এডিট করুন' : 'Edit Service
            Zone')
          </h2>
          <p class="text-[11px] text-slate-500 dark:text-slate-400">
            {isBn
              ? "সিটি, জোনের নাম, ধরন এবং ঐচ্ছিক GPS কেন্দ্র নির্ধারণ করুন"
              : "Set city, zone name, type, and optional GPS center"}
          </p>
        </div>
        <button
          type="button"
          onclick={closeModals}
          aria-label={isBn ? "বন্ধ করুন" : "Close"}
          class="p-1.5 rounded-xl text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <form onsubmit={saveZone} class="p-5 space-y-4">
        <!-- City Selector -->
        <div class="space-y-1.5">
          <label
            for="zone-city-select"
            class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
          >
            {isBn ? "সিটি নির্বাচন করুন" : "Select City"}
            <span class="text-rose-500">*</span>
          </label>
          <select
            id="zone-city-select"
            bind:value={formCityId}
            required={cities.length > 0}
            class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF]"
          >
            {#if cities.length === 0}
              <option value=""
                >{isBn ? "ডিফল্ট সিটি (Dhaka)" : "Default City (Dhaka)"}</option
              >
            {:else}
              {#each cities as city (city.id)}
                <option value={city.id}>
                  {city.name}{city.is_active === false
                    ? isBn
                      ? " (নিষ্ক্রিয়)"
                      : " (Inactive)"
                    : ""}
                </option>
              {/each}
            {/if}
          </select>
        </div>

        <!-- Zone Name -->
        <div class="space-y-1.5">
          <label
            for="zone-name-input"
            class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
          >
            {isBn ? "জোনের নাম" : "Zone Name"}
            <span class="text-rose-500">*</span>
          </label>
          <input
            id="zone-name-input"
            type="text"
            bind:value={formName}
            required
            placeholder={isBn
              ? "যেমন: বনানী, উত্তরা সেক্টর ৭, নীলফামারী সদর"
              : "e.g. Banani, Uttara Sector 7, Nilphamari Sadar"}
            class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm text-slate-900 dark:text-white placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF]"
          />
        </div>

        <!-- Zone Type -->
        <div class="space-y-1.5">
          <label
            for="zone-type-select"
            class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
          >
            {isBn ? "জোনের ধরন" : "Zone Type"}
          </label>
          <select
            id="zone-type-select"
            bind:value={formType}
            class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF]"
          >
            {#each ZONE_TYPES as zt (zt.value)}
              <option value={zt.value}>{zt.bn} ({zt.en})</option>
            {/each}
          </select>
        </div>

        <!-- Optional Lat/Lng -->
        <div class="space-y-2">
          <div class="flex items-center justify-between gap-2">
            <span class="text-xs font-bold text-slate-700 dark:text-slate-300">
              {isBn
                ? "কেন্দ্রের অক্ষাংশ ও দ্রাঘিমাংশ (ঐচ্ছিক)"
                : "Center Coordinates (Optional)"}
            </span>
            <button
              type="button"
              onclick={applyCityCenterToForm}
              class="inline-flex items-center gap-1 text-[11px] font-bold text-[#5B4DFF] dark:text-violet-400 hover:underline cursor-pointer"
            >
              <Crosshair class="w-3 h-3" />
              {isBn ? "সিটির কেন্দ্র বসান" : "Set City Center"}
            </button>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label
                for="zone-lat-input"
                class="text-[11px] text-slate-500 dark:text-slate-400 block mb-1"
              >
                {isBn ? "অক্ষাংশ (Latitude)" : "Latitude"}
              </label>
              <input
                id="zone-lat-input"
                type="number"
                step="any"
                bind:value={formLat}
                placeholder="23.8103"
                class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-mono text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF]"
              />
            </div>
            <div>
              <label
                for="zone-lng-input"
                class="text-[11px] text-slate-500 dark:text-slate-400 block mb-1"
              >
                {isBn ? "দ্রাঘিমাংশ (Longitude)" : "Longitude"}
              </label>
              <input
                id="zone-lng-input"
                type="number"
                step="any"
                bind:value={formLng}
                placeholder="90.4125"
                class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-mono text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF]"
              />
            </div>
          </div>
          <p
            class="text-[11px] text-slate-500 dark:text-slate-400 bg-slate-50 dark:bg-slate-800/70 rounded-xl px-3 py-2 border border-slate-200/70 dark:border-slate-700/70"
          >
            {isBn
              ? `নোট: অক্ষাংশ/দ্রাঘিমাংশ ফাঁকা রাখলে নির্বাচিত সিটি (${selectedCityNameForModal}) অনুযায়ী কেন্দ্রের কো-অর্ডিনেট স্বয়ংক্রিয়ভাবে সেট হবে।`
              : `Note: Leaving coordinates empty will default to the center of ${selectedCityNameForModal}.`}
          </p>
        </div>

        <!-- Active Toggle -->
        <div
          class="flex items-center justify-between gap-3 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 px-4 py-3"
        >
          <div>
            <p class="text-xs font-bold text-slate-900 dark:text-white">
              {isBn ? "জোনটি সক্রিয় রাখুন" : "Keep Zone Active"}
            </p>
            <p class="text-[11px] text-slate-500 dark:text-slate-400">
              {isBn
                ? "চালু থাকলে এই জোনে কাস্টমার ও রাইডার সার্ভিস সচল থাকবে"
                : "When enabled, customer ordering and rider dispatch will operate in this zone"}
            </p>
          </div>
          <Switch
            bind:checked={formActive}
            aria-label={isBn ? "জোন সক্রিয় রাখুন" : "Keep zone active"}
          />
        </div>

        <div class="flex items-center justify-end gap-2 pt-2">
          <Button
            type="button"
            variant="outline"
            onclick={closeModals}
            disabled={saving}
            class="rounded-xl text-xs font-bold cursor-pointer dark:border-slate-700"
          >
            {isBn ? "বাতিল" : "Cancel"}
          </Button>
          <Button
            type="submit"
            disabled={saving}
            class="rounded-xl bg-[#5B4DFF] hover:bg-[#4c3ee6] text-white text-xs font-bold cursor-pointer"
          >
            {#if saving}
              <Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
            {:else if modalMode === "create"}
              <Plus class="w-3.5 h-3.5 mr-1" />
            {:else}
              <CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />
            {/if}
            modalMode === 'create' ? (isBn ? 'জোন তৈরি করুন' : 'Create Zone') : (isBn
            ? 'পরিবর্তন সংরক্ষণ করুন' : 'Save Changes')
          </Button>
        </div>
      </form>
    </div>
  </div>
{/if}

<!-- Delete Zone Confirmation Modal -->
{#if deleteTarget}
  <div class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <button
      type="button"
      aria-label={isBn ? "মডাল বন্ধ করুন" : "Close modal"}
      onclick={closeModals}
      class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
    ></button>
    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="delete-zone-modal-title"
      class="relative z-10 w-full max-w-md rounded-3xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden"
    >
      <div
        class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between"
      >
        <div class="flex items-center gap-2">
          <AlertTriangle class="w-5 h-5 text-rose-500" />
          <h2
            id="delete-zone-modal-title"
            class="text-base font-black text-slate-900 dark:text-white"
          >
            {isBn ? "জোন মুছে ফেলতে চান?" : "Delete Zone?"}
          </h2>
        </div>
        <button
          type="button"
          onclick={closeModals}
          aria-label={isBn ? "বন্ধ করুন" : "Close"}
          class="p-1.5 rounded-xl text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <div class="p-5 space-y-4">
        <div
          class="rounded-2xl border border-rose-200/80 dark:border-rose-500/25 bg-rose-50/50 dark:bg-rose-500/10 p-4 text-xs text-rose-800 dark:text-rose-200 space-y-1"
        >
          <p class="font-bold text-sm">{deleteTarget.name}</p>
          <p>
            {isBn ? "সিটি:" : "City:"} <strong>{deleteTarget.city_name}</strong>
            · {isBn ? "ধরন:" : "Type:"}
            {isBn
              ? getTypeMeta(deleteTarget.type).bn
              : getTypeMeta(deleteTarget.type).en}
          </p>
        </div>
        <p class="text-xs text-slate-600 dark:text-slate-400">
          {isBn
            ? "জোনটি মুছে ফেলা হলে এটি আর পুনরুদ্ধার করা যাবে না। আপনি কি নিশ্চিত?"
            : "Once deleted, this zone cannot be recovered. Are you sure?"}
        </p>

        <div class="flex items-center justify-end gap-2 pt-2">
          <Button
            type="button"
            variant="outline"
            onclick={closeModals}
            disabled={deleting}
            class="rounded-xl text-xs font-bold cursor-pointer dark:border-slate-700"
          >
            {isBn ? "না, ফিরে যান" : "No, Cancel"}
          </Button>
          <Button
            type="button"
            onclick={confirmDeleteZone}
            disabled={deleting}
            class="rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold cursor-pointer"
          >
            {#if deleting}
              <Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
            {:else}
              <Trash2 class="w-3.5 h-3.5 mr-1.5" />
            {/if}
            {isBn ? "হ্যাঁ, মুছে ফেলুন" : "Yes, Delete"}
          </Button>
        </div>
      </div>
    </div>
  </div>
{/if}
