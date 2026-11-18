<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import LeafletMap, {
    type MapCircle,
    type MapMarker,
  } from "$lib/components/map/leaflet-map.svelte";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { toast } from "svelte-sonner";
  import { Flame, Navigation, RefreshCw, Zap, MapPin } from "lucide-svelte";

  interface HeatmapPoint {
    lat: number;
    lng: number;
    zone_name?: string;
    demand_score: number;
    demand_level?: string;
    active_orders: number;
    active_drivers: number;
    surge_multiplier: number;
    distance_km?: number;
    estimated_wait_min?: number;
    recommended_action?: string;
  }

  let loading = $state(true);
  let zones = $state<HeatmapPoint[]>([]);
  let myPos = $state<[number, number]>([23.7465, 90.3742]);
  let selectedZone = $state<HeatmapPoint | null>(null);

  let circles = $derived<MapCircle[]>(
    zones.map((z, i) => {
      const isHigh = z.demand_level === "high" || z.demand_score >= 70;
      const isMed = z.demand_level === "medium" || z.demand_score >= 40;
      const color = isHigh ? "#EF4444" : isMed ? "#F59E0B" : "#10B981";
      return {
        id: `zone-${i}`,
        lat: z.lat,
        lng: z.lng,
        radius: isHigh ? 850 : isMed ? 650 : 450,
        color,
        fillColor: color,
        fillOpacity: isHigh ? 0.34 : 0.22,
        popup: `<div style="font-size:12px;min-width:160px;">
					<div style="font-weight:700;">🔥 ${z.zone_name || (i18n.isBangla ? "হটস্পট জোন" : "Hotspot Zone")}</div>
					<div>${i18n.isBangla ? "সার্জ" : "Surge"}: <b>${(z.surge_multiplier ?? 1).toFixed(2)}x</b></div>
					<div>${i18n.isBangla ? "অর্ডার" : "Orders"}: ${z.active_orders} | ${i18n.isBangla ? "রাইডার" : "Riders"}: ${z.active_drivers}</div>
					<div>${i18n.isBangla ? "সম্ভাব্য অপেক্ষা" : "Est. Wait"}: ~${z.estimated_wait_min || 4} ${i18n.isBangla ? "মি." : "min"}</div>
				</div>`,
      };
    }),
  );

  let markers = $derived<MapMarker[]>([
    {
      id: "me",
      lat: myPos[0],
      lng: myPos[1],
      kind: "rider",
      label: i18n.isBangla ? "আপনি" : "You",
      popup: i18n.isBangla
        ? "<b>আপনার বর্তমান অবস্থান</b>"
        : "<b>Your current location</b>",
    },
    ...zones
      .filter((z) => z.demand_level === "high" || z.surge_multiplier >= 1.2)
      .map((z, i) => ({
        id: `hot-${i}`,
        lat: z.lat,
        lng: z.lng,
        kind: "hot" as const,
        label: `${z.zone_name || "Hot"} (${(z.surge_multiplier ?? 1).toFixed(1)}x)`,
        popup: `<b>${z.zone_name || (i18n.isBangla ? "হাই ডিমান্ড জোন" : "High Demand Zone")}</b><br/>${z.recommended_action || (i18n.isBangla ? "দ্রুত এই জোনে যান" : "Move to this zone")}`,
      })),
  ]);

  async function loadHeatmap() {
    loading = true;
    try {
      const res = await api.get<HeatmapPoint[]>(
        `/logistics/drivers/heatmap?lat=${myPos[0]}&lng=${myPos[1]}`,
      );
      if (res.success && Array.isArray(res.data)) {
        zones = res.data.sort((a, b) => b.demand_score - a.demand_score);
        if (zones.length > 0 && !selectedZone) selectedZone = zones[0];
      }
    } catch {
      toast.error(
        i18n.isBangla
          ? "ডিমান্ড হিটম্যাপ লোড করতে সমস্যা হয়েছে"
          : "Failed to load demand heatmap",
      );
    } finally {
      loading = false;
    }
  }

  function openGoogleMaps(lat: number, lng: number) {
    window.open(
      `https://www.google.com/maps/dir/?api=1&destination=${lat},${lng}`,
      "_blank",
    );
  }

  onMount(() => {
    if (typeof navigator !== "undefined" && navigator.geolocation) {
      navigator.geolocation.getCurrentPosition(
        (pos) => {
          myPos = [pos.coords.latitude, pos.coords.longitude];
          loadHeatmap();
        },
        () => loadHeatmap(),
        { timeout: 3000 },
      );
    } else {
      loadHeatmap();
    }
  });
</script>

<svelte:head>
  <title
    >{i18n.isBangla ? "এআই ডিমান্ড হিটম্যাপ" : "AI Demand Heatmap"} | KAZI Rider</title
  >
</svelte:head>

<div class="space-y-6 max-w-6xl mx-auto">
  <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
    <div>
      <h1 class="text-2xl font-black text-slate-900 flex items-center gap-2">
        <Flame class="w-6 h-6 text-rose-500" />
        <span
          >{i18n.isBangla
            ? "এআই ডিমান্ড হিটম্যাপ ও সার্জ জোন"
            : "AI Demand Heatmap & Surge Zones"}</span
        >
      </h1>
      <p class="text-xs text-slate-500 mt-1">
        {i18n.isBangla
          ? "বেশি অর্ডার ও সার্জ বোনাস আছে এমন এলাকাগুলো রিয়েল-টাইম ম্যাপে দেখুন"
          : "View high-demand zones with live surge bonuses on the real-time map"}
      </p>
    </div>
    <Button
      variant="outline"
      size="sm"
      onclick={loadHeatmap}
      disabled={loading}
      class="rounded-xl text-xs font-bold border-slate-200/80 cursor-pointer"
    >
      <RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
      {i18n.isBangla ? "রিফ্রেশ করুন" : "Refresh"}
    </Button>
  </div>

  <Card class="rounded-3xl border-slate-200/80 overflow-hidden shadow-xs">
    <CardContent class="p-3">
      <LeafletMap
        center={myPos}
        zoom={12}
        {markers}
        {circles}
        height="h-[420px]"
        fitBounds={zones.length > 0}
      />
    </CardContent>
  </Card>

  <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
    {#each zones as zone}
      <Card
        class="rounded-2xl border-slate-200/80 hover:border-violet-300 transition-all"
      >
        <CardContent class="p-4 space-y-3">
          <div class="flex items-start justify-between gap-2">
            <div>
              <h3
                class="font-bold text-sm text-slate-900 flex items-center gap-1.5"
              >
                <MapPin class="w-4 h-4 text-rose-500" />
                {zone.zone_name ||
                  (i18n.isBangla ? "ঢাকা হটস্পট" : "Dhaka Hotspot")}
              </h3>
              <p class="text-[11px] text-slate-500 mt-0.5">
                {zone.recommended_action ||
                  (i18n.isBangla ? "অর্ডার ঘনত্ব বেশি" : "High order density")}
              </p>
            </div>
            <Badge
              class={(zone.surge_multiplier ?? 1) >= 1.25
                ? "bg-rose-100 text-rose-700 font-bold"
                : "bg-amber-100 text-amber-700 font-bold"}
            >
              <Zap class="w-3 h-3 mr-0.5" />
              {(zone.surge_multiplier ?? 1).toFixed(2)}x
            </Badge>
          </div>

          <div
            class="grid grid-cols-3 gap-2 text-center bg-slate-50 rounded-xl p-2"
          >
            <div>
              <div class="text-[10px] text-slate-500">
                {i18n.isBangla ? "সক্রিয় অর্ডার" : "Active Orders"}
              </div>
              <div class="text-xs font-black text-slate-900">
                {zone.active_orders}
              </div>
            </div>
            <div>
              <div class="text-[10px] text-slate-500">
                {i18n.isBangla ? "দূরত্ব" : "Distance"}
              </div>
              <div class="text-xs font-black text-slate-900">
                {(zone.distance_km || 0).toFixed(1)} km
              </div>
            </div>
            <div>
              <div class="text-[10px] text-slate-500">
                {i18n.isBangla ? "অপেক্ষা" : "Est. Wait"}
              </div>
              <div class="text-xs font-black text-emerald-600">
                ~{zone.estimated_wait_min || 3}
                {i18n.isBangla ? "মি." : "min"}
              </div>
            </div>
          </div>

          <Button
            size="sm"
            onclick={() => openGoogleMaps(zone.lat, zone.lng)}
            class="w-full rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer"
          >
            <Navigation class="w-3.5 h-3.5 mr-1.5" />
            {i18n.isBangla ? "এই জোনে নেভিগেট করুন" : "Navigate to Zone"}
          </Button>
        </CardContent>
      </Card>
    {/each}
  </div>
</div>
