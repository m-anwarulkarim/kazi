<script lang="ts">
	import { userLocation } from '$lib/stores/location.svelte';
	import { onMount, onDestroy } from 'svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';

	export interface MapMarker {
		id: string;
		lat: number;
		lng: number;
		label?: string;
		popup?: string;
		kind?: 'restaurant' | 'customer' | 'rider' | 'pin' | 'hot';
		color?: string;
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

	let {
		center = [userLocation.lat, userLocation.lng] as [number, number],
		zoom = 13,
		markers = [] as MapMarker[],
		polyline = [] as [number, number][],
		circles = [] as MapCircle[],
		fitBounds = true,
		height = 'h-80',
		onMapClick
	}: {
		center?: [number, number];
		zoom?: number;
		markers?: MapMarker[];
		polyline?: [number, number][];
		circles?: MapCircle[];
		fitBounds?: boolean;
		height?: string;
		onMapClick?: (lat: number, lng: number) => void;
	} = $props();

	let mapEl: HTMLDivElement;
	let L: any = null;
	let map: any = null;
	let markerLayer: any = null;
	let overlayLayer: any = null;
	let mapReady = $state(false);

	function buildIcon(m: MapMarker) {
		if (!L) return undefined;
		const palette: Record<string, { bg: string; emoji: string }> = {
			restaurant: { bg: '#00EB79', emoji: '🍽️' },
			customer: { bg: '#10B981', emoji: '🏠' },
			rider: { bg: '#F59E0B', emoji: '🏍️' },
			hot: { bg: '#EF4444', emoji: '🔥' },
			pin: { bg: '#3B82F6', emoji: '📍' }
		};
		const style = palette[m.kind || 'pin'] || palette.pin;
		const bg = m.color || style.bg;

		const labelHtml = m.label
			? `<div style="margin-top:4px;background:rgba(255,255,255,0.96);color:#0f172a;font-size:11px;font-weight:700;padding:2px 8px;border-radius:999px;box-shadow:0 2px 6px rgba(0,0,0,0.18);white-space:nowrap;border:1px solid #e2e8f0;">${m.label}</div>`
			: '';

		return L.divIcon({
			className: 'kazi-custom-marker',
			html: `<div style="display:flex;flex-direction:column;align-items:center;transform:translate(-50%,-50%);">
				<div style="width:36px;height:36px;border-radius:9999px;background:${bg};border:3px solid #ffffff;box-shadow:0 4px 12px rgba(0,0,0,0.28);display:flex;align-items:center;justify-content:center;font-size:16px;">${style.emoji}</div>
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

		for (const m of markers) {
			if (!Number.isFinite(m.lat) || !Number.isFinite(m.lng)) continue;
			const marker = L.marker([m.lat, m.lng], { icon: buildIcon(m) });
			if (m.popup) marker.bindPopup(m.popup);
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
		const _center = center;
		if (mapReady) {
			renderLayers();
			if (_m.length === 0 && _c.length === 0 && _p.length === 0 && _center) {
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
			{i18n.isBangla ? 'ম্যাপ লোড হচ্ছে...' : 'Loading map...'}
		</div>
	{/if}
</div>

<style>
	:global(.kazi-custom-marker) {
		background: transparent !important;
		border: none !important;
	}
</style>
