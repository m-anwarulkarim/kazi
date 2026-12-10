<script lang="ts">
  import LeafletMap from "$lib/components/map/leaflet-map.svelte";
  import { t, formatNumber } from "$lib/i18n/index.svelte.js";
  import GlassPanel from "$lib/components/admin/viz/glass-panel.svelte";
  import type { FleetDriver } from "./dashboard-types";

  interface Props {
    drivers: FleetDriver[];
    loaded: boolean;
  }
  let { drivers, loaded }: Props = $props();

  const located = $derived(drivers.filter((d) => d.current_location && Number.isFinite(d.current_location.lat) && Number.isFinite(d.current_location.lng) && (d.current_location.lat !== 0 || d.current_location.lng !== 0)));
  const count = (s: string) => drivers.filter((d) => d.status === s).length;
  const colorOf = (s: string) => (s === "busy" ? "#f59e0b" : s === "online" ? "#10b981" : "#94a3b8");
  const markers = $derived(
    located
      .filter((d) => d.status !== "offline")
      .map((d) => ({ id: d.id, lat: d.current_location!.lat, lng: d.current_location!.lng, kind: "rider" as const, color: colorOf(d.status), label: d.user?.full_name ?? "" })),
  );
  const legend = $derived([
    { key: "online", label: t("dash_fleet_online"), n: count("online"), color: colorOf("online") },
    { key: "busy", label: t("dash_fleet_busy"), n: count("busy"), color: colorOf("busy") },
    { key: "offline", label: t("dash_fleet_offline"), n: count("offline"), color: colorOf("offline") },
  ]);
</script>

<GlassPanel title={t("dash_live_fleet")} subtitle={t("dash_live_fleet_sub")} bodyClass="p-3 sm:p-4">
  {#snippet actions()}
    <a href="/admin/fleet" class="text-xs font-semibold text-[#5B4DFF] hover:underline">{t("dash_open")}</a>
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
