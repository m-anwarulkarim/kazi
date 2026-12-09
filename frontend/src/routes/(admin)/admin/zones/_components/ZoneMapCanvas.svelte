<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { getMapDefaults } from '$lib/utils/formatters';
	import type { ZoneStudioStore } from '../_lib/zones-store.svelte';
	import { ZONE_TYPES, type MapStyleKey } from '../_lib/types';
	import {
		circleToLatLngs,
		computeCentroid,
		parseGeoJSONToLatLngs,
		simplifyPoints
	} from '../_lib/geo';
	import ZoneDrawingToolbar from './ZoneDrawingToolbar.svelte';
	import {
		Search,
		Plus,
		Minus,
		Crosshair,
		Maximize2,
		Minimize2,
		Layers,
		Compass,
		AlertTriangle,
		X,
		Loader2,
		MapPin
	} from 'lucide-svelte';

	let {
		store,
		onToggleFullscreen,
		isFullscreen = false
	}: {
		store: ZoneStudioStore;
		onToggleFullscreen?: () => void;
		isFullscreen?: boolean;
	} = $props();

	let isBn = $derived(i18n.locale === 'bn');

	let mapEl: HTMLDivElement;
	let L: any = null;
	let map: any = null;
	let baseLayer: any = null;
	let labelsOverlay: any = null;
	let zonesLayer: any = null;
	let draftLayer: any = null;
	let activeEditPoly: any = null;
	let pinsLayer: any = null;
	let mapReady = $state(false);

	// Freehand drawing state
	let freehandActive = false;
	let freehandRaw: [number, number][] = [];
	let freehandPreview: any = null;

	// Place search state (Nominatim Bangladesh)
	let placeQuery = $state('');
	let placeResults = $state<{ display_name: string; lat: number; lon: number }[]>([]);
	let searchingPlace = $state(false);
	let searchOpen = $state(false);
	let searchTimer: ReturnType<typeof setTimeout> | null = null;

	// Style picker popover
	let styleMenuOpen = $state(false);

	const TILE_URLS: Record<
		MapStyleKey,
		{ url: string; attr: string; subdomains?: string | string[]; labels?: string; maxNativeZoom?: number; className?: string }
	> = {
		street: {
			url: 'https://mt{s}.google.com/vt/lyrs=m&hl=en&scale=2&x={x}&y={y}&z={z}',
			subdomains: ['0', '1', '2', '3'],
			attr: '&copy; Google Maps',
			maxNativeZoom: 20
		},
		hybrid: {
			url: 'https://mt{s}.google.com/vt/lyrs=y&hl=en&scale=2&x={x}&y={y}&z={z}',
			subdomains: ['0', '1', '2', '3'],
			attr: '&copy; Google Maps',
			maxNativeZoom: 20
		},
		satellite: {
			url: 'https://mt{s}.google.com/vt/lyrs=s&scale=2&x={x}&y={y}&z={z}',
			subdomains: ['0', '1', '2', '3'],
			attr: '&copy; Google Maps',
			maxNativeZoom: 20
		},
		dark: {
			url: 'https://{s}.basemaps.cartocdn.com/dark_all/{z}/{x}/{y}@2x.png',
			subdomains: 'abcd',
			attr: '&copy; OpenStreetMap &copy; CARTO',
			maxNativeZoom: 20
		}
	};

	function zoneColor(type: string, isActive: boolean): string {
		if (!isActive) return '#64748b';
		return ZONE_TYPES.find((t) => t.value === type)?.color ?? '#10b981';
	}

	function applyTileLayer(style: MapStyleKey) {
		if (!L || !map) return;
		if (baseLayer) map.removeLayer(baseLayer);
		if (labelsOverlay) {
			map.removeLayer(labelsOverlay);
			labelsOverlay = null;
		}
		const cfg = TILE_URLS[style] || TILE_URLS.street;
		baseLayer = L.tileLayer(cfg.url, {
			maxZoom: 21,
			maxNativeZoom: cfg.maxNativeZoom ?? 20,
			subdomains: cfg.subdomains ?? 'abc',
			attribution: cfg.attr,
			className: cfg.className ?? ''
		}).addTo(map);
		if (cfg.labels) {
			labelsOverlay = L.tileLayer(cfg.labels, {
				maxZoom: 21,
				maxNativeZoom: cfg.maxNativeZoom ?? 20,
				pane: 'overlayPane'
			}).addTo(map);
		}
	}

	function extractLatLngRing(layer: any): [number, number][] {
		const raw = layer.getLatLngs();
		const ring = Array.isArray(raw[0]) ? raw[0] : raw;
		return ring.map((ll: any) => [ll.lat, ll.lng] as [number, number]);
	}

	function renderAllZones() {
		if (!L || !map || !zonesLayer) return;
		zonesLayer.clearLayers();

		for (const z of store.filteredZones) {
			// Skip selected zone because it's rendered on the interactive draftLayer
			if (z.id === store.selectedZoneId) continue;

			const pts = parseGeoJSONToLatLngs(z.boundary_geojson);
			const color = zoneColor(z.type, z.is_active);
			const tooltipHtml = `<div style="font-weight:700;font-size:12px;">${z.name}</div><div style="font-size:10px;opacity:0.75;">${z.city_name} • ${z.is_active ? 'Active' : 'Paused'}</div>`;

			if (pts.length >= 3) {
				const poly = L.polygon(pts, {
					color,
					fillColor: color,
					fillOpacity: z.is_active ? 0.18 : 0.08,
					weight: 2,
					dashArray: z.is_active ? undefined : '5, 5'
				});
				poly.bindTooltip(tooltipHtml, { sticky: true, direction: 'top' });
				poly.on('click', (e: any) => {
					if (store.activeTool === 'select') {
						L.DomEvent.stopPropagation(e);
						store.selectZone(z, true);
					}
				});
				poly.addTo(zonesLayer);
			} else if (typeof z.lat === 'number' && typeof z.lng === 'number' && Number.isFinite(z.lat) && Number.isFinite(z.lng)) {
				const circle = L.circle([z.lat, z.lng], {
					radius: Math.max(500, (z.avg_radius_km || 1.5) * 1000),
					color,
					fillColor: color,
					fillOpacity: 0.16,
					weight: 2
				});
				circle.bindTooltip(tooltipHtml, { sticky: true });
				circle.on('click', (e: any) => {
					if (store.activeTool === 'select') {
						L.DomEvent.stopPropagation(e);
						store.selectZone(z, true);
					}
				});
				circle.addTo(zonesLayer);
			}
		}
	}

	function renderDraftLayer() {
		if (!L || !map || !draftLayer) return;
		if (activeEditPoly && activeEditPoly.pm) {
			try {
				activeEditPoly.pm.disable();
			} catch {
				// ignore
			}
		}
		activeEditPoly = null;
		draftLayer.clearLayers();

		const draft = store.draftShape;
		if (!draft || draft.points.length < 3) return;

		const poly = L.polygon(draft.points, {
			color: '#059669',
			fillColor: '#10b981',
			fillOpacity: 0.28,
			weight: 3
		}).addTo(draftLayer);

		activeEditPoly = poly;

		if (store.activeTool === 'edit' && poly.pm) {
			poly.pm.enable({
				allowSelfIntersection: false,
				snappable: true,
				snapDistance: 15
			});
			poly.on('pm:edit', () => {
				const updated = extractLatLngRing(poly);
				if (updated.length >= 3) {
					store.setDraftShape({ points: updated, circle: null }, true);
				}
			});
		}
	}

	function renderReturnPointPins() {
		if (!L || !map || !pinsLayer) return;
		pinsLayer.clearLayers();
		if (!store.selectedZoneId) return;

		for (const rp of store.returnPoints) {
			if (!Number.isFinite(rp.lat) || !Number.isFinite(rp.lng)) continue;
			const icon = L.divIcon({
				className: 'kazi-rp-pin',
				html: `<div style="display:flex;flex-direction:column;align-items:center;transform:translate(-50%,-50%);">
					<div style="width:28px;height:28px;border-radius:9999px;background:#f59e0b;border:2.5px solid #ffffff;box-shadow:0 3px 10px rgba(0,0,0,0.3);display:flex;align-items:center;justify-content:center;color:#fff;font-size:11px;font-weight:800;">${rp.assigned_drivers?.length || 0}</div>
					<div style="margin-top:2px;background:rgba(15,23,42,0.88);color:#fff;font-size:10px;font-weight:600;padding:1px 6px;border-radius:999px;white-space:nowrap;">${rp.name}</div>
				</div>`,
				iconSize: [28, 28],
				iconAnchor: [14, 14]
			});
			const marker = L.marker([rp.lat, rp.lng], { icon, draggable: true }).addTo(pinsLayer);
			marker.on('dragend', () => {
				const ll = marker.getLatLng();
				void store.moveReturnPoint(rp.id, ll.lat, ll.lng, isBn);
			});
		}
	}

	function syncDrawingTool() {
		if (!L || !map || !map.pm) return;

		// Disable any active Geoman draw modes
		try {
			map.pm.disableDraw();
		} catch {
			// ignore
		}
		if (activeEditPoly && activeEditPoly.pm) {
			try {
				activeEditPoly.pm.disable();
			} catch {
				// ignore
			}
		}

		// Reset map dragging & cursor
		map.dragging.enable();
		const container = map.getContainer();
		container.style.cursor = '';

		const tool = store.activeTool;
		if (tool === 'circle') {
			map.pm.enableDraw('Circle', {
				snappable: true,
				templineStyle: { color: '#059669', weight: 2.5 },
				hintlineStyle: { color: '#10b981', dashArray: [5, 5] },
				pathOptions: { color: '#059669', fillColor: '#10b981', fillOpacity: 0.25 }
			});
		} else if (tool === 'rectangle') {
			map.pm.enableDraw('Rectangle', {
				snappable: true,
				pathOptions: { color: '#059669', fillColor: '#10b981', fillOpacity: 0.25 }
			});
		} else if (tool === 'polygon') {
			map.pm.enableDraw('Polygon', {
				snappable: true,
				snapDistance: 15,
				allowSelfIntersection: false,
				templineStyle: { color: '#059669', weight: 2.5 },
				hintlineStyle: { color: '#10b981', dashArray: [5, 5] },
				pathOptions: { color: '#059669', fillColor: '#10b981', fillOpacity: 0.25 }
			});
		} else if (tool === 'freehand') {
			map.dragging.disable();
			container.style.cursor = 'crosshair';
		} else if (tool === 'edit') {
			renderDraftLayer();
		}
	}

	function fitAllZones() {
		if (!L || !map) return;
		const pts: [number, number][] = [];
		for (const z of store.filteredZones) {
			const ring = parseGeoJSONToLatLngs(z.boundary_geojson);
			if (ring.length >= 3) {
				pts.push(...ring);
			} else if (typeof z.lat === 'number' && typeof z.lng === 'number' && Number.isFinite(z.lat) && Number.isFinite(z.lng)) {
				pts.push([z.lat, z.lng]);
			}
		}
		if (pts.length >= 2) {
			map.fitBounds(L.latLngBounds(pts), { padding: [50, 50], maxZoom: 14 });
		} else if (pts.length === 1) {
			map.setView(pts[0], 13);
		}
	}

	function locateMe() {
		if (!map || typeof navigator === 'undefined' || !navigator.geolocation) return;
		navigator.geolocation.getCurrentPosition(
			(pos) => {
				map.flyTo([pos.coords.latitude, pos.coords.longitude], 15, { duration: 0.8 });
			},
			() => {
				// ignore denied
			}
		);
	}

	function handlePlaceInput() {
		if (searchTimer) clearTimeout(searchTimer);
		const q = placeQuery.trim();
		if (q.length < 2) {
			placeResults = [];
			searchOpen = false;
			return;
		}
		searchTimer = setTimeout(async () => {
			searchingPlace = true;
			try {
				const url = `https://nominatim.openstreetmap.org/search?format=json&countrycodes=bd&limit=5&q=${encodeURIComponent(q)}`;
				const resp = await fetch(url, { headers: { 'Accept-Language': isBn ? 'bn,en' : 'en' } });
				if (resp.ok) {
					const data = await resp.json();
					placeResults = (Array.isArray(data) ? data : []).map((d: any) => ({
						display_name: String(d.display_name || ''),
						lat: Number(d.lat),
						lon: Number(d.lon)
					}));
					searchOpen = placeResults.length > 0;
				}
			} catch {
				placeResults = [];
			} finally {
				searchingPlace = false;
			}
		}, 350);
	}

	function pickPlace(p: { display_name: string; lat: number; lon: number }) {
		searchOpen = false;
		placeQuery = p.display_name.split(',')[0] || p.display_name;
		if (map && Number.isFinite(p.lat) && Number.isFinite(p.lon)) {
			map.flyTo([p.lat, p.lon], 15, { duration: 0.85 });
		}
	}

	/** onMount ignores a cleanup returned by an async function, so run it here when the component goes. */
	function onMountAsync(setup: () => Promise<(() => void) | void>) {
		onMount(() => {
			let gone = false;
			let dispose: (() => void) | void;
			void setup().then((fn) => {
				if (gone) fn?.();
				else dispose = fn;
			});
			return () => {
				gone = true;
				dispose?.();
			};
		});
	}

	onMountAsync(async () => {
		const leafletMod = await import('leaflet');
		await import('leaflet/dist/leaflet.css');
		await import('@geoman-io/leaflet-geoman-free');
		await import('@geoman-io/leaflet-geoman-free/dist/leaflet-geoman.css');
		L = leafletMod.default ?? leafletMod;

		// Country-aware starting center — never a hardcoded Dhaka coordinate — so a
		// brand-new country with no zones yet still opens on its own map default.
		const startCenter = getMapDefaults(country.current);
		map = L.map(mapEl, {
			center: [startCenter.lat, startCenter.lng],
			zoom: startCenter.zoom,
			zoomControl: false,
			attributionControl: false
		});

		zonesLayer = L.layerGroup().addTo(map);
		draftLayer = L.layerGroup().addTo(map);
		pinsLayer = L.layerGroup().addTo(map);

		applyTileLayer(store.mapStyle);

		// Handle Geoman shape creation (Circle, Rectangle, Polygon)
		map.on('pm:create', (e: any) => {
			const layer = e.layer;
			const shape = e.shape;
			// Remove Geoman's temporary layer — our reactive draftLayer owns the rendering
			map.removeLayer(layer);

			if (shape === 'Circle') {
				const center = layer.getLatLng();
				const radius = Math.max(150, layer.getRadius());
				const pts = circleToLatLngs([center.lat, center.lng], radius, 48);
				store.setDraftShape({
					points: pts,
					circle: { center: [center.lat, center.lng], radiusMeters: radius }
				});
			} else {
				const pts = extractLatLngRing(layer);
				if (pts.length >= 3) {
					store.setDraftShape({ points: pts, circle: null });
				}
			}
			// Switch to edit mode right after drawing so user can fine-tune vertices immediately
			store.activeTool = 'edit';
		});

		// Freehand drawing pointer handlers (works seamlessly with both mouse & touch/finger)
		const container = map.getContainer();
		const onPointerDown = (ev: PointerEvent) => {
			if (store.activeTool !== 'freehand') return;
			if (ev.button !== 0 && ev.pointerType === 'mouse') return;
			ev.preventDefault();
			freehandActive = true;
			freehandRaw = [];
			const rect = container.getBoundingClientRect();
			const pt = map.containerPointToLatLng([ev.clientX - rect.left, ev.clientY - rect.top]);
			freehandRaw.push([pt.lat, pt.lng]);
			if (freehandPreview) {
				map.removeLayer(freehandPreview);
				freehandPreview = null;
			}
			freehandPreview = L.polyline(freehandRaw, {
				color: '#059669',
				weight: 3,
				dashArray: '6, 4'
			}).addTo(map);
		};

		const onPointerMove = (ev: PointerEvent) => {
			if (!freehandActive || store.activeTool !== 'freehand') return;
			ev.preventDefault();
			const rect = container.getBoundingClientRect();
			const pt = map.containerPointToLatLng([ev.clientX - rect.left, ev.clientY - rect.top]);
			freehandRaw.push([pt.lat, pt.lng]);
			if (freehandPreview) {
				freehandPreview.setLatLngs(freehandRaw);
			}
		};

		const finishFreehand = () => {
			if (!freehandActive) return;
			freehandActive = false;
			if (freehandPreview) {
				map.removeLayer(freehandPreview);
				freehandPreview = null;
			}
			if (freehandRaw.length >= 5) {
				const simplified = simplifyPoints(freehandRaw, 0.00022);
				if (simplified.length >= 3) {
					store.setDraftShape({ points: simplified, circle: null });
					store.activeTool = 'edit';
				}
			}
			freehandRaw = [];
		};

		container.addEventListener('pointerdown', onPointerDown, { passive: false });
		window.addEventListener('pointermove', onPointerMove, { passive: false });
		window.addEventListener('pointerup', finishFreehand);
		window.addEventListener('pointercancel', finishFreehand);

		mapReady = true;
		renderAllZones();
		renderDraftLayer();
		renderReturnPointPins();
		setTimeout(() => {
			map?.invalidateSize();
			fitAllZones();
		}, 150);

		return () => {
			container.removeEventListener('pointerdown', onPointerDown);
			window.removeEventListener('pointermove', onPointerMove);
			window.removeEventListener('pointerup', finishFreehand);
			window.removeEventListener('pointercancel', finishFreehand);
		};
	});

	onDestroy(() => {
		if (searchTimer) clearTimeout(searchTimer);
		if (map) {
			map.remove();
			map = null;
		}
	});

	$effect(() => {
		const style = store.mapStyle;
		if (mapReady) applyTileLayer(style);
	});

	$effect(() => {
		// Track reactive zone list & selection
		const _zones = store.filteredZones;
		const _sel = store.selectedZoneId;
		if (mapReady) {
			void _zones;
			void _sel;
			renderAllZones();
		}
	});

	$effect(() => {
		const _draft = store.draftShape;
		const _tool = store.activeTool;
		if (mapReady) {
			void _draft;
			void _tool;
			renderDraftLayer();
			syncDrawingTool();
		}
	});

	$effect(() => {
		const _rps = store.returnPoints;
		const _sel = store.selectedZoneId;
		if (mapReady) {
			void _rps;
			void _sel;
			renderReturnPointPins();
		}
	});

	$effect(() => {
		const target = store.focusTarget;
		if (mapReady && map && target) {
			map.flyTo([target.lat, target.lng], target.zoom ?? 14, { duration: 0.75 });
		}
	});

	$effect(() => {
		const trig = store.fitAllTrigger;
		if (mapReady && trig > 0) {
			fitAllZones();
		}
	});

	// Resize Leaflet cleanly when inspector opens/closes or fullscreen toggles
	$effect(() => {
		const _open = store.inspectorOpen;
		const _fs = isFullscreen;
		if (mapReady && map) {
			void _open;
			void _fs;
			setTimeout(() => map?.invalidateSize(), 260);
		}
	});
</script>

<div class="relative h-full w-full overflow-hidden bg-slate-100 dark:bg-slate-950">
	<!-- Leaflet Map Root -->
	<div bind:this={mapEl} class="h-full w-full z-0"></div>

	<!-- Top Bar: Place Search + Drawing Toolbar (non-overlapping flex layout) -->
	<div class="pointer-events-none absolute top-3 right-3 left-3 z-[450] flex flex-wrap items-start justify-between gap-2">
		<div class="pointer-events-auto relative w-full max-w-[220px] sm:max-w-[240px]">
			<Search class="pointer-events-none absolute top-1/2 left-3 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
			<input
				type="text"
				bind:value={placeQuery}
				oninput={handlePlaceInput}
				onfocus={() => placeResults.length > 0 && (searchOpen = true)}
				placeholder={t('ui_search_area_road_thana')}
				class="w-full rounded-xl border border-slate-200/90 bg-white/95 py-2 pr-8 pl-8.5 text-xs font-medium text-slate-900 shadow-md backdrop-blur-md placeholder:text-slate-400 focus:border-emerald-500 focus:outline-none dark:border-slate-700/90 dark:bg-slate-900/95 dark:text-white"
			/>
			{#if searchingPlace}
				<Loader2 class="absolute top-1/2 right-2.5 h-3.5 w-3.5 -translate-y-1/2 animate-spin text-emerald-500" />
			{:else if placeQuery}
				<button
					type="button"
					onclick={() => {
						placeQuery = '';
						placeResults = [];
						searchOpen = false;
					}}
					class="absolute top-1/2 right-2 -translate-y-1/2 rounded-md p-0.5 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200"
				>
					<X class="h-3.5 w-3.5" />
				</button>
			{/if}

			{#if searchOpen && placeResults.length > 0}
				<div class="mt-1 overflow-hidden rounded-xl border border-slate-200 bg-white/98 shadow-xl dark:border-slate-700 dark:bg-slate-900/98">
					{#each placeResults as p}
						<button
							type="button"
							onclick={() => pickPlace(p)}
							class="flex w-full items-start gap-2 border-b border-slate-100 px-3 py-2 text-left text-xs text-slate-700 transition last:border-b-0 hover:bg-emerald-50 dark:border-slate-800 dark:text-slate-200 dark:hover:bg-slate-800"
						>
							<MapPin class="mt-0.5 h-3.5 w-3.5 shrink-0 text-emerald-500" />
							<span class="line-clamp-2">{p.display_name}</span>
						</button>
					{/each}
				</div>
			{/if}
		</div>

		<ZoneDrawingToolbar {store} />
	</div>

	<!-- Bottom-Left: Live Area, Active Tool Hint & Overlap Warning -->
	<div class="pointer-events-none absolute bottom-3 left-3 z-[440] flex flex-wrap items-center gap-2">
		{#if store.activeTool === 'freehand'}
			<div class="pointer-events-auto flex items-center gap-1.5 rounded-xl bg-emerald-600/95 px-3 py-1.5 text-xs font-semibold text-white shadow-md backdrop-blur-md">
				<Compass class="h-3.5 w-3.5" />
				{t('ui_hold_drag_with_mouse_or_finger_to_sketch_z')}
			</div>
		{/if}

		{#if store.draftShape && store.draftShape.points.length >= 3}
			<div class="pointer-events-auto flex items-center gap-2 rounded-xl border border-slate-200/90 bg-white/95 px-3 py-1.5 text-xs font-semibold text-slate-800 shadow-md backdrop-blur-md dark:border-slate-700 dark:bg-slate-900/95 dark:text-slate-100">
				<span>{t('ui_area')} <strong>{store.draftAreaKm2.toFixed(2)} km²</strong></span>
				<span class="text-slate-300 dark:text-slate-600">|</span>
				<span>{store.draftShape.points.length} {t('ui_pts')}</span>
			</div>
		{/if}

		{#if store.overlappingZones.length > 0}
			<div class="pointer-events-auto flex items-center gap-1.5 rounded-xl border border-amber-300 bg-amber-50/95 px-3 py-1.5 text-xs font-semibold text-amber-800 shadow-md backdrop-blur-md dark:border-amber-800 dark:bg-amber-950/90 dark:text-amber-200">
				<AlertTriangle class="h-3.5 w-3.5 shrink-0" />
				<span>
					{`Overlaps: ${store.overlappingZones.map((z) => z.name).slice(0, 2).join(', ')}`}
				</span>
			</div>
		{/if}

		<!-- Always-Visible 1-Click HD Map Style Switcher (Street | Hybrid | Satellite | Dark) -->
		<div class="pointer-events-auto flex items-center gap-0.5 rounded-xl border border-slate-200/90 bg-white/95 p-1 shadow-md backdrop-blur-md dark:border-slate-700/90 dark:bg-slate-900/95">
			{#each [
				{ key: 'street', en: 'Map', bn: '' },
				{ key: 'hybrid', en: 'Hybrid', bn: '' },
				{ key: 'satellite', en: 'Satellite', bn: '' },
				{ key: 'dark', en: 'Dark', bn: '' }
			] as st}
				<button
					type="button"
					onclick={() => (store.mapStyle = st.key as MapStyleKey)}
					class="rounded-lg px-2.5 py-1 text-[11px] font-bold transition cursor-pointer {store.mapStyle === st.key
						? 'bg-emerald-600 text-white shadow-2xs'
						: 'text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800'}"
				>
					{isBn ? st.bn : st.en}
				</button>
			{/each}
		</div>
	</div>

	<!-- Bottom-Right: Google-Maps-Style Zoom, Locate, Fullscreen & Layer Switcher -->
	<div class="pointer-events-auto absolute right-3 bottom-3 z-[440] flex flex-col items-end gap-2">
		{#if styleMenuOpen}
			<div class="flex items-center gap-1 rounded-xl border border-slate-200 bg-white/95 p-1 shadow-lg backdrop-blur-md dark:border-slate-700 dark:bg-slate-900/95">
				{#each [
					{ key: 'street', en: 'Street', bn: '' },
					{ key: 'satellite', en: 'Satellite', bn: '' },
					{ key: 'hybrid', en: 'Hybrid', bn: '' },
					{ key: 'dark', en: 'Dark', bn: '' }
				] as st}
					<button
						type="button"
						onclick={() => {
							store.mapStyle = st.key as MapStyleKey;
							styleMenuOpen = false;
						}}
						class="rounded-lg px-2.5 py-1 text-xs font-semibold transition {store.mapStyle === st.key
							? 'bg-emerald-600 text-white'
							: 'text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800'}"
					>
						{isBn ? st.bn : st.en}
					</button>
				{/each}
			</div>
		{/if}

		<div class="flex flex-col overflow-hidden rounded-xl border border-slate-200/90 bg-white/95 shadow-lg backdrop-blur-md dark:border-slate-700/90 dark:bg-slate-900/95">
			<button
				type="button"
				onclick={() => map?.zoomIn()}
				title={t('ui_zoom_in_2')}
				class="flex h-8 w-8 items-center justify-center border-b border-slate-100 text-slate-700 hover:bg-slate-100 dark:border-slate-800 dark:text-slate-200 dark:hover:bg-slate-800"
			>
				<Plus class="h-4 w-4" />
			</button>
			<button
				type="button"
				onclick={() => map?.zoomOut()}
				title={t('ui_zoom_out')}
				class="flex h-8 w-8 items-center justify-center border-b border-slate-100 text-slate-700 hover:bg-slate-100 dark:border-slate-800 dark:text-slate-200 dark:hover:bg-slate-800"
			>
				<Minus class="h-4 w-4" />
			</button>
			<button
				type="button"
				onclick={fitAllZones}
				title={t('ui_fit_all_zones')}
				class="flex h-8 w-8 items-center justify-center border-b border-slate-100 text-slate-700 hover:bg-slate-100 dark:border-slate-800 dark:text-slate-200 dark:hover:bg-slate-800"
			>
				<Compass class="h-4 w-4" />
			</button>
			<button
				type="button"
				onclick={locateMe}
				title={t('ui_my_location')}
				class="flex h-8 w-8 items-center justify-center border-b border-slate-100 text-slate-700 hover:bg-slate-100 dark:border-slate-800 dark:text-slate-200 dark:hover:bg-slate-800"
			>
				<Crosshair class="h-4 w-4" />
			</button>
			<button
				type="button"
				onclick={() => (styleMenuOpen = !styleMenuOpen)}
				title={t('ui_map_layers')}
				class="flex h-8 w-8 items-center justify-center border-b border-slate-100 text-slate-700 hover:bg-slate-100 dark:border-slate-800 dark:text-slate-200 dark:hover:bg-slate-800 {styleMenuOpen ? 'bg-emerald-50 text-emerald-600 dark:bg-emerald-950/60 dark:text-emerald-400' : ''}"
			>
				<Layers class="h-4 w-4" />
			</button>
			{#if onToggleFullscreen}
				<button
					type="button"
					onclick={onToggleFullscreen}
					title={t('ui_toggle_fullscreen')}
					class="flex h-8 w-8 items-center justify-center text-slate-700 hover:bg-slate-100 dark:text-slate-200 dark:hover:bg-slate-800"
				>
					{#if isFullscreen}
						<Minimize2 class="h-4 w-4" />
					{:else}
						<Maximize2 class="h-4 w-4" />
					{/if}
				</button>
			{/if}
		</div>
	</div>
</div>

<style>
	:global(.kazi-dark-tiles) {
		filter: invert(100%) hue-rotate(180deg) brightness(95%) contrast(90%);
	}
</style>
