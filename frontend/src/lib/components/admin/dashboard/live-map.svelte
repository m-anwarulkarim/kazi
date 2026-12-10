<script lang="ts">
  import LeafletMap from "$lib/components/map/leaflet-map.svelte";
  import {
    FLEET_TYPE_META,
    RIDER_STATUS_META,
    normalizeFleetType,
    resolveRiderLiveStatus,
  } from "$lib/components/map/rider-status";
  import { t, formatNumber } from "$lib/i18n/index.svelte.js";
  import GlassPanel from "$lib/components/admin/viz/glass-panel.svelte";
  import type { FleetDriver } from "./dashboard-types";

  interface Props {
    drivers: FleetDriver[];
    loaded: boolean;
  }
  let { drivers, loaded }: Props = $props();

  let showOffline = $state(false);

  const located = $derived(
    drivers.filter(
      (d) =>
        d.current_location &&
        Number.isFinite(d.current_location.lat) &&
        Number.isFinite(d.current_location.lng) &&
        (d.current_location.lat !== 0 || d.current_location.lng !== 0),
    ),
  );

  const counts = $derived.by(() => {
    let free = 0;
    let engaged = 0;
    let offline = 0;
    for (const d of drivers) {
      const s = resolveRiderLiveStatus(d);
      if (s === "free") free++;
      else if (s === "engaged") engaged++;
      else offline++;
    }
    return { free, engaged, offline };
  });

  const markers = $derived(
    located
      .filter((d) => showOffline || resolveRiderLiveStatus(d) !== "offline")
      .map((d) => {
        const liveStatus = resolveRiderLiveStatus(d);
        const fleetMeta = FLEET_TYPE_META[normalizeFleetType(d.fleet_type)];
        return {
          id: d.id,
          lat: d.current_location!.lat,
          lng: d.current_location!.lng,
          kind: "rider" as const,
          color: RIDER_STATUS_META[liveStatus].hex,
          ringColor: fleetMeta.ringHex,
          label: d.user?.full_name ?? "",
        };
      }),
  );

  const legend = $derived([
    {
      key: "free",
      label: t("dash_fleet_online"),
      n: counts.free,
      color: RIDER_STATUS_META.free.hex,
    },
    {
      key: "engaged",
      label: t("dash_fleet_busy"),
      n: counts.engaged,
      color: RIDER_STATUS_META.engaged.hex,
    },
    {
      key: "offline",
      label: t("dash_fleet_offline"),
      n: counts.offline,
      color: RIDER_STATUS_META.offline.hex,
    },
  ]);
</script>

<GlassPanel title={t("dash_live_fleet")} subtitle={t("dash_live_fleet_sub")} bodyClass="p-3 sm:p-4">
  {#snippet actions()}
    <div class="flex items-center gap-3">
      <label class="inline-flex items-center gap-1.5 text-[11px] font-semibold text-slate-600 cursor-pointer select-none">
        <input type="checkbox" bind:checked={showOffline} class="rounded border-slate-300" />
        <span>Show Offline</span>
      </label>
      <a href="/admin/fleet" class="text-xs font-semibold text-[#5B4DFF] hover:underline">{t("dash_open")}</a>
    </div>
  {/snippet}
  <div class="kz-map overflow-hidden rounded-xl border border-slate-200/70">
    {#if markers.length > 0}
      <LeafletMap {markers} height="h-72" zoom={12} live={true} />
    {:else}
      <div class="grid h-72 place-items-center px-6 text-center text-xs text-slate-500">
        {loaded ? t("dash_fleet_no_location") : t("loading")}
      </div>
    {/if}
  </div>
  <div class="mt-3 flex flex-wrap gap-x-5 gap-y-1.5">
    {#each legend as l (l.key)}
      <span class="inline-flex items-center gap-1.5 text-xs font-medium text-slate-600">
        <span class="w-2.5 h-2.5 rounded-full" style="background: {l.color}"></span>{l.label}
        <b class="tabular-nums text-slate-900">{formatNumber(l.n)}</b>
      </span>
    {/each}
  </div>
</GlassPanel>
