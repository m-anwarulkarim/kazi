<script lang="ts">
	import LeafletMap, { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
	import { toNum } from '../../_lib/format';
	import type { RiderRequest } from '../shared';

	/**
	 * Where the active deliveries are going. Rider GPS is never sent to merchants (privacy), so this shows
	 * the drop-off points only, with the tracking code on each pin.
	 */
	let { requests, storeLabel }: { requests: RiderRequest[]; storeLabel: string } = $props();

	const markers = $derived.by<MapMarker[]>(() =>
		requests
			.map((r) => ({ r, lat: toNum(r.dropoff_lat, NaN), lng: toNum(r.dropoff_lng, NaN) }))
			.filter((x) => Number.isFinite(x.lat) && Number.isFinite(x.lng))
			.map((x) => ({
				id: x.r.id,
				lat: x.lat,
				lng: x.lng,
				kind: 'customer' as const,
				label: `#${x.r.tracking_code}`,
				popup: `${x.r.receiver_name} · ${x.r.dropoff_address}`
			}))
	);
</script>

{#if markers.length > 0}
	<div class="overflow-hidden rounded-2xl border" aria-label={storeLabel}>
		<LeafletMap zoom={12} {markers} fitBounds live={true} height="h-80" />
	</div>
{/if}
