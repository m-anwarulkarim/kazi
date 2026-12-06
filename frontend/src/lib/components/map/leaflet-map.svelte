<script lang="ts">
	import { userLocation } from '$lib/stores/location.svelte';
	import { onMount, onDestroy } from 'svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';

	export interface MapMarker {
		id: string;
		lat: number;
		lng: number;
		label?: string;
		popup?: string;
		kind?: 'restaurant' | 'customer' | 'rider' | 'pin' | 'hot';
		color?: string;
		draggable?: boolean;
	}

	export interface MapCircle {
		id: string;
		lat: number;
		lng: number;
		radius: number;
		color?: string;
		fillColor?: string;
		fillOpacity?: number;
		popup?: string;
	}

	export interface MapPolygon {
		id: string;
		points: [number, number][];
		color?: string;
		fillColor?: string;
		fillOpacity?: number;
		dashArray?: string;
		popup?: string;
	}

	let {
		center = [userLocation.lat, userLocation.lng] as [number, number],
		zoom = 13,
		markers = [] as MapMarker[],
		polyline = [] as [number, number][],
		circles = [] as MapCircle[],
		polygons = [] as MapPolygon[],
		fitBounds = true,
		height = 'h-80',
		onMapClick,
		onMarkerDragEnd
	}: {
		center?: [number, number];
		zoom?: number;
		markers?: MapMarker[];
		polyline?: [number, number][];
		circles?: MapCircle[];
		polygons?: MapPolygon[];
		fitBounds?: boolean;
		height?: string;
		onMapClick?: (lat: number, lng: number) => void;
		onMarkerDragEnd?: (id: string, lat: number, lng: number) => void;
	} = $props();

	let mapEl: HTMLDivElement;
	let L: any = null;
	let map: any = null;
	let markerLayer: any = null;
	let overlayLayer: any = null;
	let mapReady = $state(false);

	function buildIcon(m: MapMarker) {
		if (!L) return undefined;
		// Leaflet builds markers from an HTML string, so Svelte components
		// can't be used here — these are the Lucide glyph paths inlined.
		const svg = (paths: string) =>
			`<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#ffffff" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">${paths}</svg>`;

		const GLYPH = {
			utensils: svg('<path d="M3 2v7c0 1.1.9 2 2 2h0a2 2 0 0 0 2-2V2"/><path d="M7 2v20"/><path d="M21 15V2a5 5 0 0 0-3 9v11"/>'),
			house: svg('<path d="M15 21v-8a1 1 0 0 0-1-1h-4a1 1 0 0 0-1 1v8"/><path d="M3 10a2 2 0 0 1 .709-1.528l7-5.999a2 2 0 0 1 2.582 0l7 5.999A2 2 0 0 1 21 10v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>'),
			bike: svg('<circle cx="18.5" cy="17.5" r="3.5"/><circle cx="5.5" cy="17.5" r="3.5"/><circle cx="15" cy="5" r="1"/><path d="M12 17.5V14l-3-3 4-3 2 3h2"/>'),
			flame: svg('<path d="M8.5 14.5A2.5 2.5 0 0 0 11 12c0-1.38-.5-2-1-3-1.072-2.143-.224-4.054 2-6 .5 2.5 2 4.9 4 6.5 2 1.6 3 3.5 3 5.5a7 7 0 1 1-14 0c0-1.153.433-2.294 1-3a2.5 2.5 0 0 0 2.5 2.5z"/>'),
			pin: svg('<path d="M20 10c0 4.993-5.539 10.193-7.399 11.799a1 1 0 0 1-1.202 0C9.539 20.193 4 14.993 4 10a8 8 0 0 1 16 0"/><circle cx="12" cy="10" r="3"/>')
		};

		const palette: Record<string, { bg: string; emoji: string }> = {
			restaurant: { bg: '#00EB79', emoji: GLYPH.utensils },
			customer: { bg: '#10B981', emoji: GLYPH.house },
			rider: { bg: '#F59E0B', emoji: GLYPH.bike },
			hot: { bg: '#EF4444', emoji: GLYPH.flame },
			pin: { bg: '#3B82F6', emoji: GLYPH.pin }
		};
		const style = palette[m.kind || 'pin'] || palette.pin;
		const bg = m.color || style.bg;

		const labelHtml = m.label
			? `<div style="margin-top:4px;background:rgba(255,255,255,0.96);color:#0f172a;font-size:11px;font-weight:700;padding:2px 8px;border-radius:999px;box-shadow:0 2px 6px rgba(0,0,0,0.18);white-space:nowrap;border:1px solid #e2e8f0;">${m.label}</div>`
			: '';

		return L.divIcon({
			className: 'kazi-custom-marker',
			html: `<div style="display:flex;flex-direction:column;align-items:center;transform:translate(-50%,-50%);">
				<div style="width:36px;height:36px;border-radius:9999px;background:${bg};border:3px solid #ffffff;box-shadow:0 4px 12px rgba(0,0,0,0.28);display:flex;align-items:center;justify-content:center;">${style.emoji}</div>
				${labelHtml}
			</div>`,
			iconSize: [36, 36],
			iconAnchor: [18, 18]
		});
	}

	function renderLayers() {
		if (!L || !map || !markerLayer || !overlayLayer) return;

		markerLayer.clearLayers();
		overlayLayer.clearLayers();

		const boundsPoints: [number, number][] = [];

		for (const c of circles) {
			if (!Number.isFinite(c.lat) || !Number.isFinite(c.lng)) continue;
			const circle = L.circle([c.lat, c.lng], {
				radius: c.radius || 500,
				color: c.color || '#EF4444',
				fillColor: c.fillColor || c.color || '#EF4444',
				fillOpacity: c.fillOpacity ?? 0.28,
				weight: 2
			});
			if (c.popup) circle.bindPopup(c.popup);
			circle.addTo(overlayLayer);
			boundsPoints.push([c.lat, c.lng]);
		}

		if (polyline && polyline.length >= 2) {
			const validLine = polyline.filter(([lat, lng]) => Number.isFinite(lat) && Number.isFinite(lng));
			if (validLine.length >= 2) {
				L.polyline(validLine, {
					color: '#00EB79',
					weight: 4,
					opacity: 0.85,
					dashArray: '8, 6'
				}).addTo(overlayLayer);
				for (const pt of validLine) boundsPoints.push(pt);
			}
		}

		for (const poly of polygons) {
			const validPts = (poly.points || []).filter(([lat, lng]) => Number.isFinite(lat) && Number.isFinite(lng));
			if (validPts.length < 3) continue;
			const polygon = L.polygon(validPts, {
				color: poly.color || '#00EB79',
				fillColor: poly.fillColor || poly.color || '#00EB79',
				fillOpacity: poly.fillOpacity ?? 0.22,
				weight: 2.5,
				dashArray: poly.dashArray
			});
			if (poly.popup) polygon.bindPopup(poly.popup);
			polygon.addTo(overlayLayer);
			for (const pt of validPts) boundsPoints.push(pt);
		}

		for (const m of markers) {
			if (!Number.isFinite(m.lat) || !Number.isFinite(m.lng)) continue;
			const marker = L.marker([m.lat, m.lng], {
				icon: buildIcon(m),
				draggable: Boolean(m.draggable)
			});
			if (m.popup) marker.bindPopup(m.popup);
			if (m.draggable && onMarkerDragEnd) {
				marker.on('dragend', (ev: any) => {
					const pos = ev.target.getLatLng();
					onMarkerDragEnd(m.id, pos.lat, pos.lng);
				});
			}
			marker.addTo(markerLayer);
			boundsPoints.push([m.lat, m.lng]);
		}

		if (fitBounds && boundsPoints.length >= 2) {
			try {
				map.fitBounds(L.latLngBounds(boundsPoints), { padding: [44, 44], maxZoom: 16 });
			} catch {
				// ignore bounds edge case
			}
		} else if (boundsPoints.length === 1) {
			map.setView(boundsPoints[0], zoom);
		}
	}

	onMount(async () => {
		const leafletMod = await import('leaflet');
		await import('leaflet/dist/leaflet.css');
		L = leafletMod.default || leafletMod;

		if (!mapEl) return;

		map = L.map(mapEl, {
			center,
			zoom,
			zoomControl: true,
			scrollWheelZoom: false
		});

		L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
			maxZoom: 19,
			attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
		}).addTo(map);

		overlayLayer = L.layerGroup().addTo(map);
		markerLayer = L.layerGroup().addTo(map);

		if (onMapClick) {
			map.on('click', (e: any) => {
				onMapClick(e.latlng.lat, e.latlng.lng);
			});
		}

		mapReady = true;
		renderLayers();

		setTimeout(() => map?.invalidateSize(), 150);
	});

	$effect(() => {
		// Track reactive props
		const _m = markers;
		const _p = polyline;
		const _c = circles;
		const _pg = polygons;
		const _center = center;
		if (mapReady) {
			renderLayers();
			if (_m.length === 0 && _c.length === 0 && _p.length === 0 && _pg.length === 0 && _center) {
				map?.setView(_center, zoom);
			}
		}
	});

	onDestroy(() => {
		if (map) {
			map.remove();
			map = null;
		}
	});
</script>

<div class="relative w-full {height} rounded-2xl overflow-hidden border border-slate-200 dark:border-slate-800 bg-slate-100 dark:bg-slate-900 z-0">
	<div bind:this={mapEl} class="w-full h-full z-0"></div>
	{#if !mapReady}
		<div class="absolute inset-0 flex items-center justify-center bg-slate-100/80 dark:bg-slate-900/80 text-xs font-semibold text-slate-500">
			{t('loading_map')}
		</div>
	{/if}
</div>

<style>
	:global(.kazi-custom-marker) {
		background: transparent !important;
		border: none !important;
	}
</style>
