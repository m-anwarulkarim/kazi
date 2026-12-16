<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { i18n, formatMinorPrice, t } from '$lib/i18n/index.svelte.js';
	import {
		createMapBaseLayer,
		fetchVpsRoute,
		MAP_STYLE_CHANGE_EVENT,
		saveMapStyle
	} from '$lib/utils/vps-map';
	import MapStyleSwitcher from '$lib/components/map/MapStyleSwitcher.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { getMapDefaults } from '$lib/utils/formatters';
	import type { ZoneStudioStore } from '../_lib/zones-store.svelte';
	import { ZONE_TYPES, type MapStyleKey } from '../_lib/types';
	import { api } from '$lib/api';
	import { callStore } from '$lib/stores/call.svelte';
	import { toast } from 'svelte-sonner';
	import {
		circleToLatLngs,
		computeCentroid,
		parseGeoJSONToLatLngs,
		pointInPolygon,
		simplifyPoints
	} from '../_lib/geo';
	import ZoneDrawingToolbar from './ZoneDrawingToolbar.svelte';
	import PlaceOnMapBanner from '$lib/components/admin/fleet/PlaceOnMapBanner.svelte';
	import ChainModeBanner from '$lib/components/admin/fleet/ChainModeBanner.svelte';
	import {
		buildRiderRouteStops,
		createRouteAnimator,
		type RouteAnimator
	} from '$lib/components/admin/fleet/route-animator';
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
		MapPin,
		Bike,
		Store,
		Route,
		Home,
		MousePointerClick,
		Info,
		Package,
		PackagePlus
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
	let storesLayer: any = null;
	let storeMarkers: any[] = [];
	let ridersLayer: any = null;
	let routesLayer: any = null;
	let animatedRouteLayer: any = null;
	let pendingLayer: any = null;
	let routeAnimator: RouteAnimator | null = null;
	let lastPlayRouteTs = 0;
	let addressesLayer: any = null;
	let zoneLabelsLayer: any = null;
	let transferLayer: any = null;
	let transferRafId: number | null = null;
	let inspectMarker: any = null;
	let mapReady = $state(false);
	let currentZoom = $state(12);
	let showLegend = $state(false);

	// Click-any-house reverse geocode inspector state
	let inspectedHouse = $state<{
		lat: number;
		lng: number;
		label: string;
		postcode: string;
		entryType: 'building' | 'road' | 'area' | 'postcode';
		loading: boolean;
	} | null>(null);
	let addingInspected = $state(false);

	let onlineRiderCount = $derived(store.liveRiders.filter((r) => r.is_online).length);
	let busyRiderCount = $derived(
		store.liveRiders.filter((r) => Boolean(r.order_id) || r.status === 'busy').length
	);
	let chainingRider = $derived(
		store.chainingRiderId ? store.liveRiders.find((r) => r.id === store.chainingRiderId) ?? null : null
	);
	let isDrawing = $derived(
		store.activeTool === 'circle' ||
			store.activeTool === 'rectangle' ||
			store.activeTool === 'polygon' ||
			store.activeTool === 'freehand'
	);
	let isReshaping = $derived(store.activeTool === 'edit' || store.activeTool === 'move');
	let canDragStores = $derived(!isDrawing && !isReshaping);
	let totalIndexedAddresses = $derived(
		store.zoneAddresses.filter((a) => typeof a.lat === 'number' && typeof a.lng === 'number').length +
			store.postcodeRules.filter((p) => typeof p.lat === 'number' && typeof p.lng === 'number').length
	);

	// Freehand & fallback native draw state
	let freehandActive = false;
	let freehandRaw: [number, number][] = [];
	let freehandPreview: any = null;
	let nativeDragStart: [number, number] | null = null;
	let nativePreview: any = null;
	let nativePolyPts: [number, number][] = [];
	let nativePolyPreview: any = null;
	let lastFocusTs = 0;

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

	let baseLayerGen = 0;

	async function applyTileLayer(style: MapStyleKey) {
		if (!L || !map) return;
		const gen = ++baseLayerGen;
		const nextLayer = await createMapBaseLayer(L, style, {
			countryCode: country.code,
			lang: i18n.isBangla ? 'bn' : 'en',
			preferVpsVector: false
		});
		if (gen !== baseLayerGen || !map || !nextLayer) return;

		const clearBaseAndLabels = () => {
			if (baseLayer && map) {
				try {
					map.removeLayer(baseLayer);
				} catch {
					// ignore
				}
				baseLayer = null;
			}
			if (labelsOverlay && map) {
				try {
					map.removeLayer(labelsOverlay);
				} catch {
					// ignore
				}
				labelsOverlay = null;
			}
		};

		const attachWithFallback = (layer: any, fallbackChain: Array<() => { base: any; labels?: any }>) => {
			if (gen !== baseLayerGen || !map || !L) return;
			clearBaseAndLabels();
			baseLayer = layer;
			let errCount = 0;
			let switched = false;
			if (fallbackChain.length > 0 && typeof baseLayer.on === 'function') {
				baseLayer.on('tileerror', () => {
					errCount += 1;
					if (switched || errCount < 2 || gen !== baseLayerGen || !map || !L) return;
					switched = true;
					const [nextFactory, ...rest] = fallbackChain;
					const next = nextFactory();
					if (next?.base) {
						attachWithFallback(next.base, rest);
						if (next.labels && gen === baseLayerGen && map) {
							labelsOverlay = next.labels;
							labelsOverlay.addTo(map);
						}
					}
				});
			}
			baseLayer.addTo(map);
			if (typeof baseLayer.bringToBack === 'function') {
				baseLayer.bringToBack();
			}
			map.invalidateSize({ pan: false });
		};

		const fallbacks: Array<() => { base: any; labels?: any }> = [];
		if (style === 'hybrid' || style === 'satellite') {
			fallbacks.push(() => ({
				base: L.tileLayer(
					'https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}',
					{
						maxZoom: 20,
						maxNativeZoom: 18,
						attribution: '&copy; Esri World Imagery'
					}
				),
				labels:
					style === 'hybrid'
						? L.tileLayer(
								'https://{s}.basemaps.cartocdn.com/rastertiles/voyager_only_labels/{z}/{x}/{y}@2x.png',
								{
									maxZoom: 20,
									maxNativeZoom: 20,
									subdomains: 'abcd',
									pane: 'tilePane',
									zIndex: 5
								}
							)
						: undefined
			}));
		}
		fallbacks.push(() => ({
			base: L.tileLayer(
				style === 'dark'
					? 'https://{s}.basemaps.cartocdn.com/dark_all/{z}/{x}/{y}@2x.png'
					: 'https://{s}.basemaps.cartocdn.com/rastertiles/voyager/{z}/{x}/{y}@2x.png',
				{
					maxZoom: 20,
					maxNativeZoom: 20,
					subdomains: 'abcd',
					attribution: '&copy; OpenStreetMap &copy; CARTO'
				}
			)
		}));
		fallbacks.push(() => ({
			base: L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
				maxZoom: 20,
				maxNativeZoom: 19,
				attribution: '&copy; OpenStreetMap contributors'
			})
		}));

		attachWithFallback(nextLayer, fallbacks);
	}

	function handleExternalStyleChange(ev: Event) {
		const next = (ev as CustomEvent<MapStyleKey>).detail;
		if (!next || next === store.mapStyle) return;
		store.mapStyle = next;
	}

	function extractLatLngRing(layer: any): [number, number][] {
		const raw = layer.getLatLngs();
		const ring = Array.isArray(raw[0]) ? raw[0] : raw;
		return ring.map((ll: any) => [ll.lat, ll.lng] as [number, number]);
	}

	function renderAllZones() {
		if (!L || !map || !zonesLayer) return;
		zonesLayer.clearLayers();
		if (zoneLabelsLayer) zoneLabelsLayer.clearLayers();

		// Render largest zones first so smaller micro-zones sit on top and remain clickable
		const orderedZones = [...store.filteredZones].sort(
			(a, b) => (b.avg_radius_km || 0) - (a.avg_radius_km || 0)
		);

		for (const z of orderedZones) {
			if (z.id === store.selectedZoneId) continue;

			const pts = parseGeoJSONToLatLngs(z.boundary_geojson);
			const color = zoneColor(z.type, z.is_active);
			const onlineInZone = store.liveRiders.filter((r) => r.zone_id === z.id && r.is_online).length;
			const tooltipHtml = `<div style="font-weight:700;font-size:12px;">${z.name}</div><div style="font-size:10px;opacity:0.75;">${z.city_name} • ${z.is_active ? 'Active' : 'Paused'}</div>`;

			let centroid: [number, number] | null = null;

			if (pts.length >= 3) {
				centroid = computeCentroid(pts);
				const poly = L.polygon(pts, {
					color,
					fillColor: color,
					fillOpacity: z.is_active ? 0.18 : 0.08,
					weight: 2,
					dashArray: z.is_active ? undefined : '5, 5'
				});
				poly.bindTooltip(tooltipHtml, { sticky: true, direction: 'top' });
				poly.on('click', (e: any) => {
					// When Inspect House, 2-Click Rider Placement, or Chain/Waypoint Mode is active, let click fall through to map.on('click')
					if (store.inspectAddressMode || store.placingDriver || store.chainingRiderId) return;
					if (store.activeTool === 'select') {
						L.DomEvent.stopPropagation(e);
						// Never hijack/teleport camera on map click — select in place
						store.selectZone(z, false);
					}
				});
				poly.on('contextmenu', (e: any) => {
					L.DomEvent.stopPropagation(e);
					L.DomEvent.preventDefault(e);
					const containerPoint = map.latLngToContainerPoint(e.latlng);
					store.contextMenu = { x: containerPoint.x, y: containerPoint.y, type: 'zone', zoneId: z.id };
				});
				poly.addTo(zonesLayer);
			} else if (typeof z.lat === 'number' && typeof z.lng === 'number' && Number.isFinite(z.lat) && Number.isFinite(z.lng)) {
				centroid = [z.lat, z.lng];
				const circle = L.circle([z.lat, z.lng], {
					radius: Math.max(500, (z.avg_radius_km || 1.5) * 1000),
					color,
					fillColor: color,
					fillOpacity: 0.16,
					weight: 2
				});
				circle.bindTooltip(tooltipHtml, { sticky: true });
				circle.on('click', (e: any) => {
					if (store.inspectAddressMode || store.placingDriver || store.chainingRiderId) return;
					if (store.activeTool === 'select') {
						L.DomEvent.stopPropagation(e);
						store.selectZone(z, false);
					}
				});
				circle.addTo(zonesLayer);
			}

			if (centroid && zoneLabelsLayer) {
				const riderBadge = onlineInZone > 0
					? `<span style="margin-left:4px;background:${color};color:#fff;font-size:9px;font-weight:800;padding:0 4px;border-radius:999px;vertical-align:middle;">&#x1F6E9; ${onlineInZone}</span>`
					: '';
				const labelIcon = L.divIcon({
					className: 'kazi-zone-label',
					html: `<div style="display:flex;align-items:center;gap:3px;background:rgba(15,23,42,0.78);color:#fff;font-size:10px;font-weight:700;padding:2px 8px;border-radius:999px;white-space:nowrap;border:1.5px solid ${color};backdrop-filter:blur(4px);pointer-events:none;">${escapeHtml(z.name)}${riderBadge}</div>`,
					iconSize: [0, 0],
					iconAnchor: [0, 0]
				});
				L.marker(centroid, { icon: labelIcon, interactive: false, zIndexOffset: -100 }).addTo(zoneLabelsLayer);
			}
		}
	}

	function renderDraftLayer() {
		if (!L || !map || !draftLayer) return;
		if (activeEditPoly && activeEditPoly.pm) {
			try {
				activeEditPoly.pm.disable();
				activeEditPoly.pm.disableLayerDrag();
			} catch {
				// ignore
			}
		}
		activeEditPoly = null;
		draftLayer.clearLayers();

		const draft = store.draftShape;
		if (!draft || draft.points.length < 3) return;

		// Outer white halo so the selected zone shape (circle/box/polygon) pops clearly on any basemap
		L.polygon(draft.points, {
			color: '#ffffff',
			weight: 7,
			opacity: 0.85,
			fill: false,
			interactive: false
		}).addTo(draftLayer);

		const poly = L.polygon(draft.points, {
			color: '#059669',
			fillColor: '#10b981',
			fillOpacity: 0.24,
			weight: 3.5,
			interactive: store.activeTool === 'edit' || store.activeTool === 'move'
		}).addTo(draftLayer);

		activeEditPoly = poly;

		// Floating selected-zone badge at centroid so it's unmistakable which zone is framed
		const draftCentroid = computeCentroid(draft.points);
		if (draftCentroid && store.activeTool !== 'edit' && store.activeTool !== 'move') {
			const zoneTitle = store.formName.trim() || store.selectedZone?.name || 'New Zone';
			const areaLabel = store.draftAreaKm2 > 0 ? `${store.draftAreaKm2.toFixed(1)} km²` : '';
			const badgeIcon = L.divIcon({
				className: 'kazi-selected-zone-label',
				html: `<div style="transform:translate(-50%,-50%);display:inline-flex;align-items:center;gap:6px;background:rgba(5,150,105,0.95);color:#fff;font-size:11px;font-weight:800;padding:4px 10px;border-radius:999px;white-space:nowrap;border:2px solid #ffffff;box-shadow:0 4px 14px rgba(0,0,0,0.28);pointer-events:none;"><span>${escapeHtml(zoneTitle)}</span>${areaLabel ? `<span style="opacity:0.88;font-weight:600;font-size:10px;">• ${areaLabel}</span>` : ''}</div>`,
				iconSize: [0, 0],
				iconAnchor: [0, 0]
			});
			L.marker(draftCentroid, { icon: badgeIcon, interactive: false, zIndexOffset: 200 }).addTo(draftLayer);
		}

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
		} else if (store.activeTool === 'move' && poly.pm) {
			poly.pm.enableLayerDrag();
			let dragStartCenter: [number, number] | null = null;
			poly.on('pm:dragstart', () => {
				const c = computeCentroid(draft.points);
				dragStartCenter = c;
			});
			poly.on('pm:dragend', () => {
				const updated = extractLatLngRing(poly);
				if (updated.length >= 3 && dragStartCenter) {
					const newCenter = computeCentroid(updated);
					if (newCenter) {
						store.setDraftShape({ points: updated, circle: null }, true);
					}
				}
				dragStartCenter = null;
			});
		}
	}

	function escapeHtml(raw: string): string {
		return String(raw || '')
			.replace(/&/g, '&amp;')
			.replace(/</g, '&lt;')
			.replace(/>/g, '&gt;')
			.replace(/"/g, '&quot;');
	}

	let activeRouteGen = 0;

	function renderLiveRidersAndRoutes() {
		if (!L || !map || !ridersLayer || !routesLayer) return;
		ridersLayer.clearLayers();
		routesLayer.clearLayers();

		if (!store.showLiveRiders) return;

		const renderCycleGen = ++activeRouteGen;
		// Cap live OSRM road-polyline lookups per render cycle to protect VPS CPU & bandwidth
		let osrmRouteBudget = 16;

		// Track stationed (no-GPS) riders per zone so multiple riders spread neatly around zone center
		const stationedCountByZone = new Map<string, number>();

		// Render selected rider first so it always gets OSRM road-polyline priority
		const orderedRiders = [...store.liveRiders].sort((a, b) => {
			if (a.id === store.selectedRiderId) return -1;
			if (b.id === store.selectedRiderId) return 1;
			return 0;
		});

		// Precompute zone centroid screen points so riders sitting on a zone centroid (e.g. at Z9) never hide under the zone pill
		const zoneCentroidScreenPts: Array<{ id: string; lat: number; lng: number; pt: { x: number; y: number } }> = [];
		for (const z of store.filteredZones) {
			const pts = parseGeoJSONToLatLngs(z.boundary_geojson);
			const c =
				pts.length >= 3
					? computeCentroid(pts)
					: typeof z.lat === 'number' && typeof z.lng === 'number' && Number.isFinite(z.lat) && Number.isFinite(z.lng) && (z.lat !== 0 || z.lng !== 0)
						? ([z.lat, z.lng] as [number, number])
						: null;
			if (c) {
				const pt = map.latLngToContainerPoint(c);
				zoneCentroidScreenPts.push({ id: z.id, lat: c[0], lng: c[1], pt });
			}
		}
		const centroidOverlapCount = new Map<string, number>();

		for (const r of orderedRiders) {
			// While this rider is riding over in an active transfer animation, hide the static pin
			if (store.reassigningTransfer?.driverId === r.id) continue;

			const hasCoords =
				typeof r.lat === 'number' &&
				typeof r.lng === 'number' &&
				Number.isFinite(r.lat) &&
				Number.isFinite(r.lng) &&
				(r.lat !== 0 || r.lng !== 0);

			const hasExplicitPin =
				typeof r.assigned_lat === 'number' &&
				typeof r.assigned_lng === 'number' &&
				Number.isFinite(r.assigned_lat) &&
				Number.isFinite(r.assigned_lng) &&
				(r.assigned_lat !== 0 || r.assigned_lng !== 0);

			let pinLat: number | null = hasCoords ? (r.lat as number) : null;
			let pinLng: number | null = hasCoords ? (r.lng as number) : null;

			// If rider has no coords at all, fall back to their assigned zone's center
			if (!hasCoords && r.zone_id) {
				const assignedZone = store.zones.find((z) => z.id === r.zone_id);
				if (assignedZone) {
					const pts = parseGeoJSONToLatLngs(assignedZone.boundary_geojson);
					const center = pts.length >= 3
						? computeCentroid(pts)
						: (typeof assignedZone.lat === 'number' && typeof assignedZone.lng === 'number' && Number.isFinite(assignedZone.lat) && Number.isFinite(assignedZone.lng) && (assignedZone.lat !== 0 || assignedZone.lng !== 0)
							? ([assignedZone.lat, assignedZone.lng] as [number, number])
							: null);
					if (center) {
						pinLat = center[0];
						pinLng = center[1];
					}
				}
			}

			if (pinLat === null || pinLng === null) continue;

			// Screen-space de-overlap: when a non-custom-pinned rider sits right under a zone centroid badge (even at Z9!), shift 34px below badge
			let displayLat = pinLat;
			let displayLng = pinLng;
			if (!hasExplicitPin) {
				const riderScreenPt = map.latLngToContainerPoint([pinLat, pinLng]);
				const nearZone = zoneCentroidScreenPts.find(
					(zc) => Math.hypot(riderScreenPt.x - zc.pt.x, riderScreenPt.y - zc.pt.y) < 30
				);
				if (nearZone) {
					const idx = centroidOverlapCount.get(nearZone.id) ?? 0;
					centroidOverlapCount.set(nearZone.id, idx + 1);
					const spreadX = idx === 0 ? 0 : (idx % 2 === 1 ? 1 : -1) * Math.ceil(idx / 2) * 42;
					const shifted = map.containerPointToLatLng([nearZone.pt.x + spreadX, nearZone.pt.y + 42]);
					displayLat = shifted.lat;
					displayLng = shifted.lng;
				}
			}

			const riderJobs = store.driverActiveJobs[r.id] || [];
			const activeCount = Math.max(riderJobs.length, r.active_order_count ?? (r.order_id ? 1 : 0));
			const maxCap = r.max_capacity ?? 3;
			const isBusy = activeCount > 0 || Boolean(r.order_id) || r.status === 'busy';
			const isOnline = Boolean(r.is_online);
			const isSelected = store.selectedRiderId === r.id;
			const bg = isBusy ? '#ef4444' : isOnline ? '#10b981' : '#6366f1';
			const ring = isBusy
				? 'rgba(239,68,68,0.32)'
				: isOnline
					? 'rgba(16,185,129,0.32)'
					: 'rgba(99,102,241,0.32)';
			const statusLabel = isBusy ? `On Delivery (${activeCount}/${maxCap})` : isOnline ? 'Online' : hasExplicitPin ? 'Pinned Standby' : 'Assigned • Stationed';

			const heading = typeof r.heading === 'number' && Number.isFinite(r.heading) ? r.heading : null;
			const speedKmh = typeof r.speed === 'number' && Number.isFinite(r.speed) ? Math.round(r.speed) : null;
			const headingArrow = heading !== null
				? `<div style="position:absolute;top:-7px;left:50%;transform:translateX(-50%) rotate(${heading}deg);width:0;height:0;border-left:5px solid transparent;border-right:5px solid transparent;border-bottom:8px solid ${bg};filter:drop-shadow(0 1px 2px rgba(0,0,0,0.3));"></div>`
				: '';
			const speedBadge = speedKmh !== null && speedKmh > 0 && (isBusy || isOnline)
				? `<span style="position:absolute;top:-4px;right:-8px;background:#0f172a;color:#fff;font-size:8px;font-weight:800;padding:0 3px;border-radius:999px;border:1px solid ${bg};line-height:14px;">${speedKmh}</span>`
				: activeCount > 0
					? `<span style="position:absolute;top:-5px;right:-6px;background:#0f172a;color:#fff;font-size:9px;font-weight:900;padding:0 4px;border-radius:999px;border:1.5px solid #fff;line-height:14px;">${activeCount}</span>`
					: '';
			const pulseAnim = isSelected ? 'animation:kazi-pulse 1.5s ease-in-out infinite;' : '';
			const size = isSelected ? 38 : isBusy ? 34 : 32;

			// Pixel-accurate hit-box: iconSize [size, size] + iconAnchor [size/2, size/2] with NO extra translate(-50%,-50%)
			const icon = L.divIcon({
				className: 'kazi-live-rider-pin',
				html: `<div style="position:relative;width:${size}px;height:${size}px;">
					${headingArrow}
					<div style="position:relative;width:${size}px;height:${size}px;border-radius:9999px;background:${bg};border:2.5px solid #ffffff;box-shadow:0 0 0 ${isOnline || isBusy ? 5 : 3}px ${ring}, 0 4px 14px rgba(0,0,0,0.4);display:flex;align-items:center;justify-content:center;color:#fff;font-size:10px;font-weight:800;${pulseAnim}transition:transform 0.2s ease;cursor:grab;">
						<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><circle cx="18.5" cy="17.5" r="3.5"/><circle cx="5.5" cy="17.5" r="3.5"/><circle cx="15" cy="5" r="1"/><path d="M12 17.5V14l-3-3 4-3 2 3h2"/></svg>
						${speedBadge}
					</div>
					<div style="position:absolute;top:${size + 3}px;left:50%;transform:translateX(-50%);background:rgba(15,23,42,0.94);color:#fff;font-size:9.5px;font-weight:800;padding:1.5px 7px;border-radius:999px;white-space:nowrap;border:1.5px solid ${bg};max-width:116px;overflow:hidden;text-overflow:ellipsis;box-shadow:0 2px 6px rgba(0,0,0,0.3);pointer-events:none;">${escapeHtml(r.name)}</div>
				</div>`,
				iconSize: [size, size],
				iconAnchor: [size / 2, size / 2]
			});

			const jobsPopupHtml =
				riderJobs.length > 0
					? `<div style="margin-top:6px;padding-top:6px;border-top:1px solid #e2e8f0;font-size:10.5px;color:#0f172a;">
							<div style="font-weight:800;color:#4f46e5;margin-bottom:3px;">Active Route (${riderJobs.length}/${maxCap} stops)</div>
							${riderJobs
								.slice(0, 3)
								.map(
									(j, idx) =>
										`<div style="padding:3px 0;border-bottom:1px dashed #f1f5f9;">
											<span style="font-weight:800;color:#0f172a;">#${idx + 1} ${escapeHtml(j.ref)}</span>
											<div style="color:#475569;font-size:10px;">${escapeHtml(j.pickup_label)} → ${escapeHtml(j.dropoff_label)}</div>
										</div>`
								)
								.join('')}
						</div>`
					: r.order_id
						? `<div style="margin-top:6px;padding-top:6px;border-top:1px solid #e2e8f0;font-size:10.5px;color:#0f172a;">
								<div style="font-weight:700;color:#ef4444;">Active Order ${r.order_number ? `#${escapeHtml(r.order_number)} ` : ''}(${escapeHtml(r.order_status || 'in_progress')})</div>
								${r.pickup_name ? `<div style="color:#2563eb;margin-top:2px;">Pickup: ${escapeHtml(r.pickup_name)}</div>` : ''}
								${r.dropoff_address ? `<div style="color:#e11d48;margin-top:2px;">Dropoff: ${escapeHtml(r.dropoff_address)}</div>` : ''}
							</div>`
						: '';

			const popupHtml = `<div style="min-width:215px;font-family:system-ui,sans-serif;">
				<div style="display:flex;align-items:center;justify-content:space-between;gap:8px;margin-bottom:4px;">
					<strong style="font-size:12.5px;color:#0f172a;">${escapeHtml(r.name)}</strong>
					<span style="font-size:10px;font-weight:700;padding:1px 6px;border-radius:999px;background:${bg};color:#fff;">${statusLabel}</span>
				</div>
				<div style="font-size:11px;color:#475569;">${escapeHtml(r.phone || '')}${r.vehicle_type ? ` • ${escapeHtml(r.vehicle_type)}` : ''}</div>
				${r.zone_name ? `<div style="font-size:10.5px;color:#64748b;margin-top:2px;">Zone: <strong>${escapeHtml(r.zone_name)}</strong></div>` : `<div style="font-size:10.5px;color:#d97706;margin-top:2px;"><strong>Pinned Out-of-Zone</strong></div>`}
				${r.assigned_label ? `<div style="font-size:10px;color:#4f46e5;margin-top:2px;">Standby Pin: ${escapeHtml(r.assigned_label)}</div>` : ''}
				${jobsPopupHtml}
				<div style="margin-top:8px;padding-top:7px;border-top:1px solid #e2e8f0;display:grid;grid-template-columns:1fr 1fr;gap:5px;">
					<button type="button" onclick="window.__zonePlaceRiderOnMap('${escapeHtml(r.id)}')" style="padding:5px 7px;border-radius:8px;border:1px solid #cbd5e1;background:#f8fafc;color:#0f172a;font-size:10.5px;font-weight:800;cursor:pointer;">Place on Map</button>
					<button type="button" onclick="window.__zoneChainOrderForRider('${escapeHtml(r.id)}')" style="padding:5px 7px;border-radius:8px;border:none;background:${activeCount > 0 ? '#4f46e5' : '#059669'};color:#ffffff;font-size:10.5px;font-weight:800;cursor:pointer;">${activeCount > 0 ? '+ Chain Order' : '+ Assign Order'}</button>
					<button type="button" onclick="window.__zoneInspectRider('${escapeHtml(r.id)}')" style="grid-column:1 / -1;padding:5px 8px;border-radius:8px;border:1px solid #c7d2fe;background:#eef2ff;color:#3730a3;font-size:10.5px;font-weight:800;cursor:pointer;">Inspect &amp; Cargo</button>
				</div>
				<div style="margin-top:6px;display:flex;align-items:center;justify-content:space-between;">
					<span style="font-size:9.5px;color:#64748b;">Or drag pin anywhere</span>
					<a href="/admin/riders/${encodeURIComponent(r.id)}" style="font-size:10.5px;font-weight:700;color:#5B4DFF;text-decoration:none;">Profile →</a>
				</div>
			</div>`;

			const marker = L.marker([displayLat, displayLng], {
				icon,
				pane: 'kaziRidersPane',
				zIndexOffset: isBusy ? 500 : 350,
				draggable: true
			}).addTo(ridersLayer);
			marker.bindPopup(popupHtml);
			marker.on('click', () => {
				store.openRiderInspector(r.id, false);
			});
			marker.on('contextmenu', (e: any) => {
				L.DomEvent.stopPropagation(e);
				L.DomEvent.preventDefault(e);
				const containerPoint = map.latLngToContainerPoint(e.latlng);
				store.contextMenu = { x: containerPoint.x, y: containerPoint.y, type: 'rider', riderId: r.id };
			});
			marker.on('dragend', () => {
				const pos = marker.getLatLng();
				let targetZone: string | null = null;
				const candidates = [...store.filteredZones].sort(
					(a, b) => (a.avg_radius_km || 999) - (b.avg_radius_km || 999)
				);
				for (const z of candidates) {
					const pts = parseGeoJSONToLatLngs(z.boundary_geojson);
					if (pts.length >= 3 && pointInPolygon([pos.lat, pos.lng], pts)) {
						targetZone = z.id;
						break;
					}
				}
				void store.pinpointDriverPosition(r.id, r.name, pos.lat, pos.lng, targetZone);
			});

			// Build multi-stop chained route (Rider -> P1 -> D1 -> P2 -> D2...) with animated flow overlay
			const isAnimatedFocusRider =
				r.id === store.inspectedRiderId || r.id === store.chainingRiderId;
			if (!isAnimatedFocusRider && (store.showActiveRoutes || isSelected)) {
				const currentRoutesLayer = routesLayer;
				const riderCoords: [number, number] = [displayLat, displayLng];

				const normalizedJobs =
					riderJobs.length > 0
						? riderJobs
						: r.order_id
							? [
									{
										id: r.order_id,
										ref: r.order_number || 'Order',
										status: r.order_status || 'assigned',
										pickup_label: r.pickup_name || 'Merchant',
										dropoff_label: r.dropoff_address || 'Customer',
										pickup_lat: r.pickup_lat,
										pickup_lng: r.pickup_lng,
										dropoff_lat: r.dropoff_lat,
										dropoff_lng: r.dropoff_lng
									}
								]
							: [];

				const waypoints: Array<{ pt: [number, number]; label: string; tag: string; isDrop: boolean }> = [];
				normalizedJobs.forEach((job, idx) => {
					const n = idx + 1;
					const st = (job.status || '').toLowerCase();
					const pickedUp = ['picked_up', 'on_the_way', 'in_transit', 'arrived_dropoff'].includes(st);
					if (
						!pickedUp &&
						typeof job.pickup_lat === 'number' &&
						typeof job.pickup_lng === 'number' &&
						Number.isFinite(job.pickup_lat) &&
						Number.isFinite(job.pickup_lng) &&
						(job.pickup_lat !== 0 || job.pickup_lng !== 0)
					) {
						waypoints.push({
							pt: [job.pickup_lat, job.pickup_lng],
							label: `P${n} · ${job.pickup_label} (${job.ref})`,
							tag: `P${n}`,
							isDrop: false
						});
					}
					if (
						typeof job.dropoff_lat === 'number' &&
						typeof job.dropoff_lng === 'number' &&
						Number.isFinite(job.dropoff_lat) &&
						Number.isFinite(job.dropoff_lng) &&
						(job.dropoff_lat !== 0 || job.dropoff_lng !== 0)
					) {
						waypoints.push({
							pt: [job.dropoff_lat, job.dropoff_lng],
							label: `D${n} · ${job.dropoff_label} (${job.ref})`,
							tag: `D${n}`,
							isDrop: true
						});
					}
				});

				if (waypoints.length > 0) {
					let prevPt = riderCoords;
					waypoints.forEach((wp, legIdx) => {
						const legColor = legIdx === 0 ? '#00EB79' : '#6366F1';
						const casing = L.polyline([prevPt, wp.pt], {
							color: '#0f172a',
							weight: 7,
							opacity: 0.42,
							lineCap: 'round',
							interactive: false
						}).addTo(currentRoutesLayer);
						const line = L.polyline([prevPt, wp.pt], {
							color: legColor,
							weight: 4,
							opacity: 0.95,
							lineCap: 'round'
						}).addTo(currentRoutesLayer);
						const flow = L.polyline([prevPt, wp.pt], {
							color: '#ffffff',
							weight: 2.2,
							opacity: 0.88,
							dashArray: '9, 13',
							className: 'kazi-route-flow',
							interactive: false
						}).addTo(currentRoutesLayer);

						const stopIcon = L.divIcon({
							className: 'kazi-live-rider-pin',
							html: `<div style="width:22px;height:22px;border-radius:999px;background:${wp.isDrop ? '#059669' : '#d97706'};border:2px solid #fff;color:#fff;font-size:9.5px;font-weight:900;display:flex;align-items:center;justify-content:center;box-shadow:0 2px 6px rgba(0,0,0,0.32);">${wp.tag}</div>`,
							iconSize: [22, 22],
							iconAnchor: [11, 11]
						});
						L.marker(wp.pt, { icon: stopIcon, interactive: true })
							.bindTooltip(escapeHtml(wp.label), { direction: 'top' })
							.addTo(currentRoutesLayer);

						const segFrom = prevPt;
						const segTo = wp.pt;
						prevPt = wp.pt;

						if (osrmRouteBudget > 0) {
							osrmRouteBudget--;
							void fetchVpsRoute(segFrom, segTo).then((res) => {
								if (renderCycleGen !== activeRouteGen) return;
								if (!currentRoutesLayer || !currentRoutesLayer.hasLayer(line)) return;
								if (res.source === 'vps-osrm' && res.coordinates.length > 1) {
									casing.setLatLngs(res.coordinates);
									line.setLatLngs(res.coordinates);
									flow.setLatLngs(res.coordinates);
									line.bindTooltip(`${escapeHtml(wp.label)} · ${res.distanceKm} km · ~${res.durationMin} min`, {
										sticky: true
									});
								}
							});
						}
					});
				} else if (
					hasExplicitPin &&
					(Math.abs(pinLat - (r.assigned_lat as number)) > 0.0002 ||
						Math.abs(pinLng - (r.assigned_lng as number)) > 0.0002)
				) {
					const standbyDest: [number, number] = [r.assigned_lat as number, r.assigned_lng as number];
					L.polyline([riderCoords, standbyDest], {
						color: '#6366F1',
						weight: 3.5,
						dashArray: '8, 6',
						opacity: 0.9,
						className: 'kazi-route-flow'
					})
						.bindTooltip(`Standby Pin: ${escapeHtml(r.assigned_label || 'Assigned Pin')}`, { sticky: true })
						.addTo(currentRoutesLayer);
				}
			}
		}
	}

	function resolveRiderCoords(riderId: string): [number, number] | null {
		const r = store.liveRiders.find((x) => x.id === riderId);
		if (!r) return null;
		if (
			typeof r.lat === 'number' &&
			typeof r.lng === 'number' &&
			Number.isFinite(r.lat) &&
			Number.isFinite(r.lng) &&
			(r.lat !== 0 || r.lng !== 0)
		) {
			return [r.lat, r.lng];
		}
		if (r.zone_id) {
			const z = store.zones.find((item) => item.id === r.zone_id);
			if (z) {
				const pts = parseGeoJSONToLatLngs(z.boundary_geojson);
				const c = pts.length >= 3 ? computeCentroid(pts) : null;
				if (c) return c;
				if (typeof z.lat === 'number' && typeof z.lng === 'number' && Number.isFinite(z.lat) && Number.isFinite(z.lng)) {
					return [z.lat, z.lng];
				}
			}
		}
		return null;
	}

	function renderPendingJobPins() {
		if (!L || !map || !pendingLayer) return;
		pendingLayer.clearLayers();
		if (!store.showPendingJobs) return;

		const targetRiderId = store.chainingRiderId ?? store.inspectedRiderId ?? store.selectedRiderId;
		const targetRider = targetRiderId ? store.liveRiders.find((r) => r.id === targetRiderId) ?? null : null;

		for (const job of store.pendingJobs) {
			const hasPickup =
				typeof job.pickup_lat === 'number' &&
				typeof job.pickup_lng === 'number' &&
				Number.isFinite(job.pickup_lat) &&
				Number.isFinite(job.pickup_lng) &&
				(job.pickup_lat !== 0 || job.pickup_lng !== 0);
			const hasDrop =
				typeof job.dropoff_lat === 'number' &&
				typeof job.dropoff_lng === 'number' &&
				Number.isFinite(job.dropoff_lat) &&
				Number.isFinite(job.dropoff_lng) &&
				(job.dropoff_lat !== 0 || job.dropoff_lng !== 0);
			if (!hasPickup && !hasDrop) continue;

			const lat = hasPickup ? (job.pickup_lat as number) : (job.dropoff_lat as number);
			const lng = hasPickup ? (job.pickup_lng as number) : (job.dropoff_lng as number);
			const isRide = job.kind === 'ride';
			const bg = isRide ? '#ea580c' : '#f59e0b';
			const svgPath = isRide
				? '<path d="M19 17h2c.6 0 1-.4 1-1v-3c0-.9-.7-1.7-1.5-1.9C18.7 10.6 16 10 16 10s-1.3-1.4-2.2-2.3c-.5-.4-1.1-.7-1.8-.7H5c-.6 0-1.1.4-1.4.9l-1.4 2.9A3.7 3.7 0 0 0 2 12v4c0 .6.4 1 1 1h2"/><circle cx="7" cy="17" r="2"/><path d="M9 17h6"/><circle cx="17" cy="17" r="2"/>'
				: '<path d="M11 21.73a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73z"/><path d="M12 22V12"/><path d="m3.3 7 7.703 4.734a2 2 0 0 0 1.994 0L20.7 7"/>';

			const icon = L.divIcon({
				className: 'kazi-pending-job-pin',
				html: `<div style="position:relative;width:32px;height:32px;display:flex;align-items:center;justify-content:center;">
					<span style="position:absolute;inset:-4px;border-radius:9999px;background:rgba(245,158,11,0.38);animation:kazi-target-ping 1.5s cubic-bezier(0,0,0.2,1) infinite;"></span>
					<div style="position:relative;width:30px;height:30px;border-radius:10px;background:${bg};border:2.5px solid #ffffff;box-shadow:0 4px 12px rgba(245,158,11,0.5);display:flex;align-items:center;justify-content:center;color:#ffffff;cursor:pointer;">
						<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.3" stroke-linecap="round" stroke-linejoin="round">${svgPath}</svg>
					</div>
				</div>`,
				iconSize: [32, 32],
				iconAnchor: [16, 16]
			});

			const marker = L.marker([lat, lng], {
				icon,
				pane: 'kaziRidersPane',
				zIndexOffset: 620
			}).addTo(pendingLayer);

			const amtText = formatMinorPrice(job.total_amount, job.currency);
			const kindLabel = isRide ? 'Pending Ride' : 'Pending Order';
			const tipText = store.chainingRiderId && targetRider
				? `Click to chain #${escapeHtml(job.order_number)} onto ${escapeHtml(targetRider.name)}`
				: `${kindLabel} #${escapeHtml(job.order_number)} · ${escapeHtml(job.merchant_name)} · ${escapeHtml(amtText)}`;
			marker.bindTooltip(tipText, { direction: 'top', offset: [0, -14] });

			const assignBtn = targetRider
				? `<button type="button" onclick="window.__zoneAssignPendingJob('${escapeHtml(job.id)}','${escapeHtml(targetRider.id)}')" style="margin-top:8px;width:100%;padding:6px 10px;border-radius:8px;border:none;background:#4f46e5;color:#ffffff;font-size:11px;font-weight:800;cursor:pointer;">Assign to ${escapeHtml(targetRider.name)}</button>`
				: `<div style="margin-top:6px;font-size:10px;color:#64748b;">Select a rider to 1-click assign</div>`;

			marker.bindPopup(`<div style="min-width:205px;font-family:system-ui,sans-serif;">
				<div style="display:flex;align-items:center;justify-content:space-between;gap:6px;margin-bottom:4px;">
					<span style="font-size:9.5px;font-weight:800;padding:1px 6px;border-radius:999px;background:${bg};color:#fff;text-transform:uppercase;">${kindLabel}</span>
					<strong style="font-size:11.5px;color:#059669;">${escapeHtml(amtText)}</strong>
				</div>
				<div style="font-weight:800;font-size:12.5px;color:#0f172a;">#${escapeHtml(job.order_number)}</div>
				<div style="font-size:11px;color:#334155;margin-top:2px;"><strong>${escapeHtml(job.merchant_name)}</strong></div>
				<div style="font-size:10.5px;color:#64748b;margin-top:2px;">${escapeHtml(job.delivery_address || job.customer_name)}</div>
				${assignBtn}
			</div>`);

			marker.on('click', (ev: any) => {
				if (store.chainingRiderId) {
					L.DomEvent.stopPropagation(ev);
					marker.closePopup();
					void store.assignPendingJobToRider(job, store.chainingRiderId);
				}
			});
		}
	}

	function renderAddressPins() {
		if (!L || !map || !addressesLayer) return;
		addressesLayer.clearLayers();

		// Strict performance guard: house & address pins ONLY render at zoom >= 16 and inside viewport bounds
		if (!store.showAddresses || currentZoom < 16) return;

		const bounds = map.getBounds();
		const MAX_PINS = 250;
		let count = 0;

		const typeColors: Record<string, string> = {
			building: '#6366f1',
			road: '#0ea5e9',
			area: '#f59e0b',
			postcode: '#10b981'
		};

		for (const item of store.zoneAddresses) {
			if (count >= MAX_PINS) break;
			if (
				typeof item.lat !== 'number' ||
				typeof item.lng !== 'number' ||
				!Number.isFinite(item.lat) ||
				!Number.isFinite(item.lng)
			) {
				continue;
			}
			if (!bounds.contains([item.lat, item.lng])) continue;

			const color = typeColors[item.entry_type || 'road'] || '#0ea5e9';
			const tip = `<div style="font-weight:700;font-size:11px;">${escapeHtml(item.road_name)}</div><div style="font-size:10px;opacity:0.8;">${escapeHtml(item.entry_type || 'road')}${item.postcode ? ` • ${escapeHtml(item.postcode)}` : ''}</div>`;

			L.circleMarker([item.lat, item.lng], {
				radius: item.entry_type === 'building' ? 5 : 6,
				color: '#ffffff',
				weight: 1.5,
				fillColor: color,
				fillOpacity: 0.92
			})
				.bindTooltip(tip, { direction: 'top' })
				.addTo(addressesLayer);
			count++;
		}

		for (const rule of store.postcodeRules) {
			if (count >= MAX_PINS) break;
			if (
				typeof rule.lat !== 'number' ||
				typeof rule.lng !== 'number' ||
				!Number.isFinite(rule.lat) ||
				!Number.isFinite(rule.lng)
			) {
				continue;
			}
			if (!bounds.contains([rule.lat, rule.lng])) continue;

			const fill = rule.rule_type === 'exclude' ? '#ef4444' : '#10b981';
			const tip = `<div style="font-weight:700;font-size:11px;">${escapeHtml(rule.postcode)}</div><div style="font-size:10px;opacity:0.8;">${escapeHtml(rule.address_label || rule.rule_type)}</div>`;

			L.circleMarker([rule.lat, rule.lng], {
				radius: 6,
				color: '#ffffff',
				weight: 1.5,
				fillColor: fill,
				fillOpacity: 0.92
			})
				.bindTooltip(tip, { direction: 'top' })
				.addTo(addressesLayer);
			count++;
		}
	}

	async function inspectHouseAt(lat: number, lng: number) {
		if (!L || !map) return;
		if (inspectMarker) {
			map.removeLayer(inspectMarker);
			inspectMarker = null;
		}
		inspectMarker = L.circleMarker([lat, lng], {
			radius: 8,
			color: '#ffffff',
			weight: 2.5,
			fillColor: '#6366f1',
			fillOpacity: 1
		}).addTo(map);

		inspectedHouse = {
			lat,
			lng,
			label: 'Looking up address...',
			postcode: '',
			entryType: 'building',
			loading: true
		};

		try {
			const res = await api.get<{
				address?: string;
				house_number?: string;
				road?: string;
				suburb?: string;
				city?: string;
				postcode?: string;
			}>(`/logistics/geocode/reverse?lat=${encodeURIComponent(lat)}&lng=${encodeURIComponent(lng)}`);
			if (!res.success || !res.data) throw new Error('Reverse geocode failed');
			const addr = res.data;
			const parts: string[] = [];
			if (addr.house_number) parts.push(`House ${addr.house_number}`);
			if (addr.road && !parts.includes(addr.road)) parts.push(String(addr.road));
			if (addr.suburb && parts.length < 3) parts.push(String(addr.suburb));
			else if (addr.city && parts.length < 3) parts.push(String(addr.city));

			const label =
				parts.join(', ') ||
				String(addr.address || '')
					.split(',')
					.slice(0, 3)
					.join(',')
					.trim() ||
				`${lat.toFixed(5)}, ${lng.toFixed(5)}`;
			const postcode = String(addr.postcode || '').trim();
			const entryType: 'building' | 'road' | 'area' | 'postcode' = addr.house_number
				? 'building'
				: addr.road
					? 'road'
					: postcode
						? 'postcode'
						: 'area';

			inspectedHouse = {
				lat,
				lng,
				label,
				postcode,
				entryType,
				loading: false
			};
		} catch {
			inspectedHouse = {
				lat,
				lng,
				label: `${lat.toFixed(5)}, ${lng.toFixed(5)}`,
				postcode: '',
				entryType: 'building',
				loading: false
			};
		}
	}

	function closeInspectedHouse() {
		inspectedHouse = null;
		if (inspectMarker && map) {
			map.removeLayer(inspectMarker);
			inspectMarker = null;
		}
	}

	async function saveInspectedHouseToZone() {
		if (!inspectedHouse || !store.selectedZoneId) return;
		addingInspected = true;
		try {
			await store.addZoneAddress({
				road_name: inspectedHouse.label,
				entry_type: inspectedHouse.entryType,
				postcode: inspectedHouse.postcode,
				lat: inspectedHouse.lat,
				lng: inspectedHouse.lng
			});
			closeInspectedHouse();
		} finally {
			addingInspected = false;
		}
	}

	function renderStorePins() {
		if (!L || !map || !storesLayer) return;
		storesLayer.clearLayers();
		storeMarkers = [];

		if (!store.showStores) return;

		for (const st of store.stores) {
			if (!Number.isFinite(st.lat) || !Number.isFinite(st.lng)) continue;

			const origLat = st.lat;
			const origLng = st.lng;
			const draggableNow = canDragStores;

			const icon = L.divIcon({
				className: 'kazi-store-pin',
				html: `<div style="display:flex;flex-direction:column;align-items:center;transform:translate(-50%,-50%);">
					<div style="width:28px;height:28px;border-radius:10px;background:#5B4DFF;border:2.5px solid #ffffff;box-shadow:0 3px 10px rgba(91,77,255,0.42),0 2px 6px rgba(0,0,0,0.28);display:flex;align-items:center;justify-content:center;color:#fff;">
						<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="m2 7 4.41-4.41A2 2 0 0 1 7.83 2h8.34a2 2 0 0 1 1.42.59L22 7"/><path d="M4 12v8a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-8"/><path d="M15 22v-4a2 2 0 0 0-2-2h-2a2 2 0 0 0-2 2v4"/><path d="M2 7h20"/><path d="M22 7v3a2 2 0 0 1-2 2a2.7 2.7 0 0 1-1.59-.63.7.7 0 0 0-.82 0A2.7 2.7 0 0 1 16 12a2.7 2.7 0 0 1-1.59-.63.7.7 0 0 0-.82 0A2.7 2.7 0 0 1 12 12a2.7 2.7 0 0 1-1.59-.63.7.7 0 0 0-.82 0A2.7 2.7 0 0 1 8 12a2.7 2.7 0 0 1-1.59-.63.7.7 0 0 0-.82 0A2.7 2.7 0 0 1 4 12a2 2 0 0 1-2-2V7"/></svg>
					</div>
				</div>`,
				iconSize: [28, 28],
				iconAnchor: [14, 14]
			});

			const zoneHint = st.zone_name ? `Zone: ${escapeHtml(st.zone_name)}` : 'Unassigned zone';
			const tooltipHtml = `<div style="font-weight:700;font-size:11.5px;">${escapeHtml(st.business_name)}</div><div style="font-size:10px;opacity:0.8;">${zoneHint}${draggableNow ? ' · Drag to reassign' : ''}</div>`;

			const marker = L.marker([origLat, origLng], {
				icon,
				draggable: draggableNow,
				zIndexOffset: 400
			}).addTo(storesLayer);

			marker.bindTooltip(tooltipHtml, { direction: 'top', offset: [0, -12] });
			const safePhone = st.phone ? st.phone.replace(/[^+\d]/g, '') : '';
			const ownerRow = st.owner_name
				? `<div style="font-size:11px;color:#475569;margin-bottom:2px;">Manager: <strong>${escapeHtml(st.owner_name)}</strong></div>`
				: '';
			const phoneRow = st.phone
				? `<div style="font-size:11px;color:#475569;margin-bottom:6px;font-family:ui-monospace,monospace;">${escapeHtml(st.phone)}</div>`
				: '';
			const callButtons = `<div style="display:flex;flex-wrap:wrap;gap:6px;margin-bottom:8px;">
				<button type="button" data-voip-store="${escapeHtml(st.id)}" style="display:inline-flex;align-items:center;gap:4px;padding:4px 8px;border-radius:6px;border:none;background:#10b981;color:#fff;font-size:11px;font-weight:700;cursor:pointer;">VoIP Call</button>
				${safePhone ? `<a href="tel:${escapeHtml(safePhone)}" style="display:inline-flex;align-items:center;gap:4px;padding:4px 8px;border-radius:6px;border:1px solid #cbd5e1;background:#f8fafc;color:#0f172a;font-size:11px;font-weight:700;text-decoration:none;">Dial Phone</a>` : ''}
			</div>`;
			marker.bindPopup(`<div style="min-width:205px;font-family:system-ui,sans-serif;">
				<div style="font-weight:800;font-size:12.5px;color:#0f172a;margin-bottom:2px;">${escapeHtml(st.business_name)}</div>
				<div style="font-size:11px;color:#64748b;margin-bottom:4px;">${zoneHint}</div>
				${ownerRow}
				${phoneRow}
				${callButtons}
				<div style="display:flex;align-items:center;gap:10px;flex-wrap:wrap;">
					<a href="/admin/stores/${encodeURIComponent(st.id)}" style="display:inline-flex;align-items:center;gap:4px;font-size:11px;font-weight:700;color:#5B4DFF;text-decoration:none;">Open Store Profile →</a>
					<a href="/merchant?manage_merchant_id=${encodeURIComponent(st.id)}" style="display:inline-flex;align-items:center;gap:4px;font-size:11px;font-weight:700;color:#059669;text-decoration:none;">Merchant Panel →</a>
				</div>
			</div>`);
			marker.on('popupopen', (ev: any) => {
				const popupEl = ev?.popup?.getElement?.() as HTMLElement | null;
				const btn = popupEl?.querySelector?.(`[data-voip-store="${st.id}"]`) as HTMLButtonElement | null;
				if (btn) {
					btn.onclick = (clickEv) => {
						clickEv.preventDefault();
						clickEv.stopPropagation();
						void callStore.startCall({
							caller_role: 'admin',
							target_type: 'merchant',
							target_merchant_id: st.id,
							target_user_id: st.user_id || undefined,
							target_name: st.business_name,
							topic: `Zone Ops · ${st.zone_name || 'Store'}`
						});
					};
				}
			});

			marker.on('dragend', async () => {
				if (!canDragStores) {
					marker.setLatLng([origLat, origLng]);
					return;
				}
				const pos = marker.getLatLng();
				const activeZones = store.zones
					.filter((z) => z.is_active)
					.sort((a, b) => (a.avg_radius_km || 999) - (b.avg_radius_km || 999));

				let targetZone: (typeof activeZones)[number] | null = null;
				for (const z of activeZones) {
					const pts = parseGeoJSONToLatLngs(z.boundary_geojson);
					if (pts.length >= 3 && pointInPolygon([pos.lat, pos.lng], pts)) {
						targetZone = z;
						break;
					}
				}

				if (!targetZone) {
					marker.setLatLng([origLat, origLng]);
					toast.error(`Dropped outside any active zone — reverted "${st.business_name}"`);
					return;
				}

				if (targetZone.id === st.zone_id) {
					marker.setLatLng([origLat, origLng]);
					toast.info(`"${st.business_name}" is already in ${targetZone.name}`);
					return;
				}

				const ok = await store.moveStoreToZone(st, targetZone.id, pos.lat, pos.lng);
				if (!ok) {
					marker.setLatLng([origLat, origLng]);
				}
			});

			storeMarkers.push(marker);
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

	function clearNativeFallbackDraw() {
		nativeDragStart = null;
		nativePolyPts = [];
		if (nativePreview && map) {
			map.removeLayer(nativePreview);
			nativePreview = null;
		}
		if (nativePolyPreview && map) {
			map.removeLayer(nativePolyPreview);
			nativePolyPreview = null;
		}
	}

	function syncDrawingTool() {
		if (!L || !map) return;

		// Disable any active Geoman draw modes (only if Geoman is attached)
		if (map.pm) {
			try {
				map.pm.disableDraw();
			} catch {
				// ignore
			}
		}
		clearNativeFallbackDraw();

		// Reset map dragging & cursor
		map.dragging.enable();
		const container = map.getContainer();
		container.style.cursor = store.inspectAddressMode && store.activeTool === 'select' ? 'crosshair' : '';

		const tool = store.activeTool;
		if (tool === 'circle') {
			if (map.pm) {
				map.pm.enableDraw('Circle', {
					snappable: true,
					templineStyle: { color: '#059669', weight: 2.5 },
					hintlineStyle: { color: '#10b981', dashArray: [5, 5] },
					pathOptions: { color: '#059669', fillColor: '#10b981', fillOpacity: 0.25 }
				});
			} else {
				map.dragging.disable();
				container.style.cursor = 'crosshair';
			}
		} else if (tool === 'rectangle') {
			if (map.pm) {
				map.pm.enableDraw('Rectangle', {
					snappable: true,
					pathOptions: { color: '#059669', fillColor: '#10b981', fillOpacity: 0.25 }
				});
			} else {
				map.dragging.disable();
				container.style.cursor = 'crosshair';
			}
		} else if (tool === 'polygon') {
			if (map.pm) {
				map.pm.enableDraw('Polygon', {
					snappable: true,
					snapDistance: 15,
					allowSelfIntersection: false,
					templineStyle: { color: '#059669', weight: 2.5 },
					hintlineStyle: { color: '#10b981', dashArray: [5, 5] },
					pathOptions: { color: '#059669', fillColor: '#10b981', fillOpacity: 0.25 }
				});
			} else {
				container.style.cursor = 'crosshair';
			}
		} else if (tool === 'freehand') {
			map.dragging.disable();
			container.style.cursor = 'crosshair';
		} else if (tool === 'move') {
			container.style.cursor = 'grab';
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
				const cc = (country.current?.code || 'bd').toLowerCase();
				const results: { display_name: string; lat: number; lon: number }[] = [];

				// For UK / UK-postcode-shaped queries, check our fast offline/cached postcode API first
				if (cc === 'gb' || /^[a-z]{1,2}\d[a-z\d]?\s*\d?[a-z]{0,2}$/i.test(q)) {
					try {
						const pcRes = await api.get<Array<{ postcode: string; lat: number; lng: number; district?: string; town?: string }>>(
							`/geo/postcode/search?q=${encodeURIComponent(q)}`
						);
						if (pcRes.success && Array.isArray(pcRes.data)) {
							for (const p of pcRes.data) {
								if (Number.isFinite(p.lat) && Number.isFinite(p.lng)) {
									const label = [p.postcode, p.town, p.district].filter(Boolean).join(', ');
									results.push({ display_name: label, lat: p.lat, lon: p.lng });
								}
							}
						}
					} catch {
						// fall through to Nominatim
					}
				}

				// Worldwide Google-Maps-grade search via unified backend geocoder (soft country bias, never hard-locked)
				const params = new URLSearchParams({ q });
				if (cc && cc !== 'all') {
					params.set('country', cc.toUpperCase());
				}
				if (map) {
					const c = map.getCenter?.();
					if (c && Number.isFinite(c.lat) && Number.isFinite(c.lng)) {
						params.set('lat', String(c.lat));
						params.set('lng', String(c.lng));
					}
				}
				if (isBn) {
					params.set('lang', 'bn,en;q=0.8');
				}
				const geoRes = await api.get<Array<{ display_name?: string; lat?: number; lng?: number }>>(
					`/logistics/geocode?${params.toString()}`
				);
				if (geoRes.success && Array.isArray(geoRes.data)) {
					for (const d of geoRes.data) {
						const lat = Number(d.lat);
						const lon = Number(d.lng);
						if (!Number.isFinite(lat) || !Number.isFinite(lon) || (lat === 0 && lon === 0)) continue;
						const label = String(d.display_name || '').trim();
						if (!label) continue;
						const dup = results.some(
							(r) => Math.abs(r.lat - lat) < 0.001 && Math.abs(r.lon - lon) < 0.001
						);
						if (!dup) {
							results.push({ display_name: label, lat, lon });
						}
					}
				}
				placeResults = results.slice(0, 8);
				searchOpen = placeResults.length > 0;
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
		L = leafletMod.default ?? leafletMod;
		// Attach L globally BEFORE importing leaflet-geoman-free so Geoman patches this exact Leaflet instance in Vite prod builds
		(window as any).L = L;
		await import('leaflet/dist/leaflet.css');
		await import('@geoman-io/leaflet-geoman-free');
		await import('@geoman-io/leaflet-geoman-free/dist/leaflet-geoman.css');

		// Country-aware starting center — never a hardcoded Dhaka coordinate — so a
		// brand-new country with no zones yet still opens on its own map default.
		const startCenter = getMapDefaults(country.current);
		map = L.map(mapEl, {
			center: [startCenter.lat, startCenter.lng],
			zoom: startCenter.zoom,
			zoomControl: false,
			attributionControl: false
		});

		// Dedicated top pane for fleet riders so pins sit above zone polygons, draft shapes & centroid labels at every zoom
		const ridersPane = map.createPane('kaziRidersPane');
		ridersPane.style.zIndex = '680';

		zonesLayer = L.layerGroup().addTo(map);
		draftLayer = L.layerGroup().addTo(map);
		addressesLayer = L.layerGroup().addTo(map);
		routesLayer = L.layerGroup().addTo(map);
		animatedRouteLayer = L.layerGroup().addTo(map);
		pinsLayer = L.layerGroup().addTo(map);
		storesLayer = L.layerGroup().addTo(map);
		zoneLabelsLayer = L.layerGroup().addTo(map);
		pendingLayer = L.layerGroup().addTo(map);
		ridersLayer = L.layerGroup().addTo(map);
		transferLayer = L.layerGroup().addTo(map);
		routeAnimator = createRouteAnimator(L, map, animatedRouteLayer);

		if (typeof window !== 'undefined') {
			(window as any).__zonePlaceRiderOnMap = (riderId: string) => {
				const found = store.liveRiders.find((x) => x.id === riderId);
				if (found) {
					map?.closePopup();
					store.startPlaceDriverOnMap({ id: found.id, name: found.name, zone_name: found.zone_name });
				}
			};
			(window as any).__zoneChainOrderForRider = (riderId: string) => {
				map?.closePopup();
				store.openChainOrderForRider(riderId);
			};
			(window as any).__zoneInspectRider = (riderId: string) => {
				map?.closePopup();
				store.openRiderInspector(riderId, false);
			};
			(window as any).__zoneAssignPendingJob = (jobId: string, riderId: string) => {
				const job = store.pendingJobs.find((p) => p.id === jobId);
				if (job) {
					map?.closePopup();
					void store.assignPendingJobToRider(job, riderId);
				}
			};
		}

		currentZoom = Math.round(map.getZoom());

		map.on('zoomend', () => {
			if (!map) return;
			currentZoom = Math.round(map.getZoom());
			// Recompute screen-space 34px centroid offset so riders never hide behind zone labels at Z9 or Z16
			renderLiveRidersAndRoutes();
			renderAddressPins();
		});

		map.on('moveend', () => {
			if (!map) return;
			currentZoom = Math.round(map.getZoom());
			renderAddressPins();
		});

		map.on('click', (e: any) => {
			store.dismissContextMenu();
			// 2-Click "Place on Map" mode: click ANY spot (in-zone or out-of-zone) to pinpoint rider immediately
			if (store.placingDriver && e?.latlng) {
				const placing = store.placingDriver;
				let targetZone: string | null = null;
				const candidates = [...store.filteredZones].sort(
					(a, b) => (a.avg_radius_km || 999) - (b.avg_radius_km || 999)
				);
				for (const z of candidates) {
					const pts = parseGeoJSONToLatLngs(z.boundary_geojson);
					if (pts.length >= 3 && pointInPolygon([e.latlng.lat, e.latlng.lng], pts)) {
						targetZone = z.id;
						break;
					}
				}
				store.placingDriver = null;
				store.selectedRiderId = placing.id;
				void store.pinpointDriverPosition(placing.id, placing.name, e.latlng.lat, e.latlng.lng, targetZone);
				return;
			}
			// Chain & Waypoint Mode: click any empty spot on map to drop a Go-To Stop for the rider
			if (store.chainingRiderId && e?.latlng) {
				let targetZone: string | null = null;
				const candidates = [...store.filteredZones].sort(
					(a, b) => (a.avg_radius_km || 999) - (b.avg_radius_km || 999)
				);
				for (const z of candidates) {
					const pts = parseGeoJSONToLatLngs(z.boundary_geojson);
					if (pts.length >= 3 && pointInPolygon([e.latlng.lat, e.latlng.lng], pts)) {
						targetZone = z.id;
						break;
					}
				}
				void store.addWaypointForRider(store.chainingRiderId, e.latlng.lat, e.latlng.lng, targetZone);
				return;
			}
			// Pure-Leaflet fallback for Polygon drawing if Geoman pm is unavailable
			if (store.activeTool === 'polygon' && !map.pm && e?.latlng) {
				nativePolyPts.push([e.latlng.lat, e.latlng.lng]);
				if (nativePolyPreview) map.removeLayer(nativePolyPreview);
				nativePolyPreview = L.polyline(nativePolyPts, { color: '#059669', weight: 3, dashArray: '5, 5' }).addTo(map);
				return;
			}
			if (!store.inspectAddressMode || store.activeTool !== 'select') return;
			if (e?.latlng) {
				void inspectHouseAt(e.latlng.lat, e.latlng.lng);
			}
		});

		map.on('dblclick', (e: any) => {
			if (store.activeTool === 'polygon' && !map.pm && nativePolyPts.length >= 3) {
				L.DomEvent.stopPropagation(e);
				const committed = [...nativePolyPts];
				clearNativeFallbackDraw();
				store.setDraftShape({ points: committed, circle: null });
				store.activeTool = 'select';
			}
		});

		// Base tile layer is attached reactively once mapReady = true (avoids duplicate race with $effect)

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

		// Freehand & native fallback pointer handlers (works seamlessly with mouse & touch/finger)
		const container = map.getContainer();
		const onPointerDown = (ev: PointerEvent) => {
			if (ev.button !== 0 && ev.pointerType === 'mouse') return;
			const rect = container.getBoundingClientRect();
			const pt = map.containerPointToLatLng([ev.clientX - rect.left, ev.clientY - rect.top]);

			if (store.activeTool === 'freehand') {
				ev.preventDefault();
				freehandActive = true;
				freehandRaw = [[pt.lat, pt.lng]];
				if (freehandPreview) {
					map.removeLayer(freehandPreview);
					freehandPreview = null;
				}
				freehandPreview = L.polyline(freehandRaw, {
					color: '#059669',
					weight: 3,
					dashArray: '6, 4'
				}).addTo(map);
				return;
			}

			if (!map.pm && (store.activeTool === 'circle' || store.activeTool === 'rectangle')) {
				ev.preventDefault();
				nativeDragStart = [pt.lat, pt.lng];
				if (nativePreview) {
					map.removeLayer(nativePreview);
					nativePreview = null;
				}
			}
		};

		const onPointerMove = (ev: PointerEvent) => {
			const rect = container.getBoundingClientRect();
			const pt = map.containerPointToLatLng([ev.clientX - rect.left, ev.clientY - rect.top]);

			if (freehandActive && store.activeTool === 'freehand') {
				ev.preventDefault();
				freehandRaw.push([pt.lat, pt.lng]);
				if (freehandPreview) freehandPreview.setLatLngs(freehandRaw);
				return;
			}

			if (nativeDragStart && !map.pm && (store.activeTool === 'circle' || store.activeTool === 'rectangle')) {
				ev.preventDefault();
				if (nativePreview) map.removeLayer(nativePreview);
				if (store.activeTool === 'circle') {
					const radius = Math.max(150, map.distance(nativeDragStart, [pt.lat, pt.lng]));
					nativePreview = L.circle(nativeDragStart, { radius, color: '#059669', fillColor: '#10b981', fillOpacity: 0.25, weight: 2.5 }).addTo(map);
				} else {
					nativePreview = L.rectangle([nativeDragStart, [pt.lat, pt.lng]], { color: '#059669', fillColor: '#10b981', fillOpacity: 0.25, weight: 2.5 }).addTo(map);
				}
			}
		};

		const finishFreehand = (ev?: PointerEvent) => {
			if (freehandActive) {
				freehandActive = false;
				if (freehandPreview) {
					map.removeLayer(freehandPreview);
					freehandPreview = null;
				}
				if (freehandRaw.length >= 5) {
					const simplified = simplifyPoints(freehandRaw, 0.00022);
					if (simplified.length >= 3) {
						store.setDraftShape({ points: simplified, circle: null });
						store.activeTool = map.pm ? 'edit' : 'select';
					}
				}
				freehandRaw = [];
				return;
			}

			if (nativeDragStart && !map.pm && (store.activeTool === 'circle' || store.activeTool === 'rectangle')) {
				const start = nativeDragStart;
				const rect = container.getBoundingClientRect();
				const endPt = ev ? map.containerPointToLatLng([ev.clientX - rect.left, ev.clientY - rect.top]) : null;
				clearNativeFallbackDraw();
				if (endPt) {
					if (store.activeTool === 'circle') {
						const radius = Math.max(150, map.distance(start, [endPt.lat, endPt.lng]));
						const pts = circleToLatLngs(start, radius, 48);
						store.setDraftShape({ points: pts, circle: { center: start, radiusMeters: radius } });
					} else {
						const pts: [number, number][] = [
							[start[0], start[1]],
							[start[0], endPt.lng],
							[endPt.lat, endPt.lng],
							[endPt.lat, start[1]]
						];
						store.setDraftShape({ points: pts, circle: null });
					}
					store.activeTool = 'select';
				}
			}
		};

		container.addEventListener('pointerdown', onPointerDown, { passive: false });
		window.addEventListener('pointermove', onPointerMove, { passive: false });
		window.addEventListener('pointerup', finishFreehand);
		window.addEventListener('pointercancel', finishFreehand);
		window.addEventListener(MAP_STYLE_CHANGE_EVENT, handleExternalStyleChange);

		mapReady = true;
		renderAllZones();
		renderDraftLayer();
		renderReturnPointPins();
		renderStorePins();
		renderPendingJobPins();
		renderLiveRidersAndRoutes();
		renderAddressPins();
		// Stay centered on the active country default (e.g. Dhaka / London) — never auto-snap to giant outlier polygons on load
		setTimeout(() => {
			map?.invalidateSize();
		}, 150);

		return () => {
			container.removeEventListener('pointerdown', onPointerDown);
			window.removeEventListener('pointermove', onPointerMove);
			window.removeEventListener('pointerup', finishFreehand);
			window.removeEventListener('pointercancel', finishFreehand);
			window.removeEventListener(MAP_STYLE_CHANGE_EVENT, handleExternalStyleChange);
		};
	});

	onDestroy(() => {
		if (searchTimer) clearTimeout(searchTimer);
		if (transferRafId !== null) {
			cancelAnimationFrame(transferRafId);
			transferRafId = null;
		}
		routeAnimator?.clear();
		routeAnimator = null;
		if (typeof window !== 'undefined') {
			delete (window as any).__zonePlaceRiderOnMap;
			delete (window as any).__zoneChainOrderForRider;
			delete (window as any).__zoneInspectRider;
			delete (window as any).__zoneAssignPendingJob;
		}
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
		const _stores = store.stores;
		const _showStores = store.showStores;
		const _zones = store.zones;
		if (mapReady) {
			void _stores;
			void _showStores;
			void _zones;
			renderStorePins();
		}
	});

	$effect(() => {
		const draggable = canDragStores;
		if (!mapReady) return;
		for (const m of storeMarkers) {
			if (m?.dragging) {
				if (draggable) m.dragging.enable();
				else m.dragging.disable();
			}
		}
	});

	$effect(() => {
		const _riders = store.liveRiders;
		const _jobs = store.driverActiveJobs;
		const _zones = store.zones;
		const _show = store.showLiveRiders;
		const _routes = store.showActiveRoutes;
		const _selRider = store.selectedRiderId;
		const _transferId = store.reassigningTransfer?.driverId ?? null;
		if (mapReady) {
			void _riders;
			void _jobs;
			void _zones;
			void _show;
			void _routes;
			void _selRider;
			void _transferId;
			renderLiveRidersAndRoutes();
		}
	});

	$effect(() => {
		const _pending = store.pendingJobs;
		const _showPending = store.showPendingJobs;
		const _chaining = store.chainingRiderId;
		const _inspected = store.inspectedRiderId;
		const _sel = store.selectedRiderId;
		const _riders = store.liveRiders;
		if (mapReady) {
			void _pending;
			void _showPending;
			void _chaining;
			void _inspected;
			void _sel;
			void _riders;
			renderPendingJobPins();
		}
	});

	$effect(() => {
		const trigger = store.playRouteTrigger;
		const focusId = trigger?.riderId ?? store.chainingRiderId ?? store.inspectedRiderId;
		const _riders = store.liveRiders;
		const _jobs = store.driverActiveJobs;
		const _showRoutes = store.showActiveRoutes;
		if (!mapReady || !routeAnimator) return;
		void _riders;
		void _jobs;

		if (!focusId || (!_showRoutes && !trigger && !store.chainingRiderId)) {
			routeAnimator.clear();
			return;
		}
		const rider = store.liveRiders.find((r) => r.id === focusId);
		const coords = rider ? resolveRiderCoords(rider.id) : null;
		if (!rider || !coords) {
			routeAnimator.clear();
			return;
		}
		const stops = buildRiderRouteStops(
			store.driverActiveJobs[rider.id] ?? rider.active_jobs ?? [],
			rider.planned_waypoints ?? []
		);
		if (stops.length === 0) {
			routeAnimator.clear();
			return;
		}
		const shouldAutoPlay = Boolean(trigger && trigger.ts !== lastPlayRouteTs);
		if (trigger && trigger.ts !== lastPlayRouteTs) {
			lastPlayRouteTs = trigger.ts;
		}
		void routeAnimator.renderAndAnimate(coords[0], coords[1], stops, { autoPlay: shouldAutoPlay });
	});

	// Smooth cycling-rider transfer animation while rider zone reassignment is saving
	$effect(() => {
		const transfer = store.reassigningTransfer;
		if (transferRafId !== null) {
			cancelAnimationFrame(transferRafId);
			transferRafId = null;
		}
		if (!mapReady || !L || !map || !transferLayer) return;
		transferLayer.clearLayers();
		if (!transfer) return;

		const from: [number, number] = [transfer.fromLat, transfer.fromLng];
		const to: [number, number] = [transfer.toLat, transfer.toLng];
		const ridingWest = to[1] < from[1];

		// Soft outer glow + animated dashed path from old zone to new zone
		L.polyline([from, to], {
			color: '#10b981',
			weight: 7,
			opacity: 0.25,
			interactive: false
		}).addTo(transferLayer);
		L.polyline([from, to], {
			color: '#059669',
			weight: 3,
			dashArray: '8, 8',
			opacity: 0.95,
			className: 'kazi-transfer-path',
			interactive: false
		}).addTo(transferLayer);

		// Origin dot
		L.circleMarker(from, {
			radius: 5,
			color: '#ffffff',
			weight: 2,
			fillColor: '#64748b',
			fillOpacity: 0.9,
			interactive: false
		}).addTo(transferLayer);

		// Pulsing destination target ring
		const destIcon = L.divIcon({
			className: 'kazi-transfer-dest',
			html: `<div style="position:relative;width:28px;height:28px;transform:translate(-50%,-50%);display:flex;align-items:center;justify-content:center;">
				<span style="position:absolute;inset:0;border-radius:9999px;border:2.5px solid #10b981;animation:kazi-target-ping 1.1s cubic-bezier(0,0,0.2,1) infinite;"></span>
				<span style="width:10px;height:10px;border-radius:9999px;background:#10b981;border:2px solid #fff;box-shadow:0 2px 6px rgba(0,0,0,0.25);"></span>
			</div>`,
			iconSize: [28, 28],
			iconAnchor: [14, 14]
		});
		L.marker(to, { icon: destIcon, interactive: false, zIndexOffset: 910 }).addTo(transferLayer);

		// Animated cycling rider marker
		const bikeFlip = ridingWest ? 'scaleX(-1)' : 'scaleX(1)';
		const bikeIcon = L.divIcon({
			className: 'kazi-transfer-rider',
			html: `<div style="display:flex;flex-direction:column;align-items:center;transform:translate(-50%,-50%);pointer-events:none;">
				<div style="position:relative;display:flex;align-items:center;justify-content:center;width:40px;height:40px;border-radius:9999px;background:linear-gradient(135deg,#10b981,#059669);border:3px solid #ffffff;box-shadow:0 0 0 6px rgba(16,185,129,0.28),0 6px 18px rgba(0,0,0,0.38);color:#fff;animation:kazi-bike-bounce 0.36s ease-in-out infinite alternate;">
					<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" style="transform:${bikeFlip};"><circle cx="18.5" cy="17.5" r="3.5"/><circle cx="5.5" cy="17.5" r="3.5"/><circle cx="15" cy="5" r="1"/><path d="M12 17.5V14l-3-3 4-3 2 3h2"/></svg>
				</div>
				<div style="margin-top:4px;display:inline-flex;align-items:center;gap:5px;background:rgba(15,23,42,0.95);color:#fff;font-size:10px;font-weight:800;padding:2px 8px;border-radius:999px;white-space:nowrap;border:1.5px solid #10b981;box-shadow:0 4px 12px rgba(0,0,0,0.3);">
					<span style="width:6px;height:6px;border-radius:9999px;background:#34d399;animation:kazi-pulse 0.8s ease-in-out infinite;"></span>
					<span>${escapeHtml(transfer.driverName)} &rarr; ${escapeHtml(transfer.toZoneName)}</span>
				</div>
			</div>`,
			iconSize: [40, 40],
			iconAnchor: [20, 20]
		});
		const movingMarker = L.marker(from, { icon: bikeIcon, interactive: false, zIndexOffset: 950 }).addTo(transferLayer);

		const CYCLE_MS = 1050;
		const startPerf = performance.now();
		const step = (now: number) => {
			const raw = ((now - startPerf) % CYCLE_MS) / CYCLE_MS;
			// Smooth easeInOutCubic
			const eased = raw < 0.5 ? 4 * raw * raw * raw : 1 - Math.pow(-2 * raw + 2, 3) / 2;
			const curLat = from[0] + (to[0] - from[0]) * eased;
			const curLng = from[1] + (to[1] - from[1]) * eased;
			movingMarker.setLatLng([curLat, curLng]);
			transferRafId = requestAnimationFrame(step);
		};
		transferRafId = requestAnimationFrame(step);

		return () => {
			if (transferRafId !== null) {
				cancelAnimationFrame(transferRafId);
				transferRafId = null;
			}
			transferLayer?.clearLayers();
		};
	});

	$effect(() => {
		const _addrs = store.zoneAddresses;
		const _rules = store.postcodeRules;
		const _showAddr = store.showAddresses;
		const _z = currentZoom;
		if (mapReady) {
			void _addrs;
			void _rules;
			void _showAddr;
			void _z;
			renderAddressPins();
		}
	});

	$effect(() => {
		const _inspect = store.inspectAddressMode;
		const _placing = store.placingDriver;
		const _chaining = store.chainingRiderId;
		const _tool = store.activeTool;
		if (mapReady && map) {
			void _inspect;
			void _placing;
			void _chaining;
			void _tool;
			const container = map.getContainer();
			if (store.placingDriver || store.chainingRiderId) {
				container.style.cursor = 'crosshair';
			} else if (store.activeTool === 'select') {
				container.style.cursor = store.inspectAddressMode ? 'crosshair' : '';
			}
			if (!store.inspectAddressMode && inspectedHouse) {
				closeInspectedHouse();
			}
		}
	});

	$effect(() => {
		const target = store.focusTarget;
		if (mapReady && map && target && target.ts !== lastFocusTs) {
			lastFocusTs = target.ts;
			// Wait a tick for the inspector panel layout to settle before fitting bounds so the entire zone shape is framed cleanly
			setTimeout(() => {
				if (!map) return;
				map.invalidateSize();
				if (target.bounds && target.bounds.length >= 3 && L) {
					map.fitBounds(L.latLngBounds(target.bounds), {
						padding: [70, 70],
						maxZoom: 14,
						animate: true,
						duration: 0.65
					});
				} else {
					map.flyTo([target.lat, target.lng], target.zoom ?? 13, { duration: 0.65 });
				}
			}, 120);
		}
	});

	$effect(() => {
		const trig = store.fitAllTrigger;
		if (mapReady && trig > 0) {
			fitAllZones();
		}
	});

	// Resize Leaflet cleanly when inspector / riders drawer / chaining banner opens/closes or fullscreen toggles
	$effect(() => {
		const _open = store.inspectorOpen;
		const _ridersOpen = store.ridersDrawerOpen;
		const _inspectedRider = store.inspectedRiderId;
		const _chaining = store.chainingRiderId;
		const _fs = isFullscreen;
		if (mapReady && map) {
			void _open;
			void _ridersOpen;
			void _inspectedRider;
			void _chaining;
			void _fs;
			setTimeout(() => map?.invalidateSize({ pan: false }), 260);
		}
	});
</script>

<div class="relative h-full w-full overflow-hidden bg-slate-100 dark:bg-slate-950">
	<!-- Leaflet Map Root -->
	<div bind:this={mapEl} class="h-full w-full z-0 {store.placingDriver || store.chainingRiderId ? '[&_*]:!cursor-crosshair' : ''}"></div>

	{#if store.placingDriver}
		<div class="pointer-events-none absolute top-15 right-3 left-3 z-[520] flex justify-center">
			<div class="w-full max-w-xl">
				<PlaceOnMapBanner
					riderName={store.placingDriver.name}
					currentZoneLabel={store.placingDriver.currentZoneLabel}
					onCancel={() => store.cancelPlaceDriverOnMap()}
				/>
			</div>
		</div>
	{:else if chainingRider}
		<div class="pointer-events-none absolute top-15 right-3 left-3 z-[520] flex justify-center">
			<div class="w-full max-w-2xl">
				<ChainModeBanner
					riderName={chainingRider.name}
					onDone={() => store.cancelChainOnMap()}
				/>
			</div>
		</div>
	{/if}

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

	<!-- Click-Any-House Reverse Geocode Floating Card -->
	{#if inspectedHouse}
		<div class="pointer-events-auto absolute top-16 left-1/2 z-[460] w-[92%] max-w-sm -translate-x-1/2 rounded-2xl border border-indigo-200/90 bg-white/98 p-3 shadow-2xl backdrop-blur-md dark:border-indigo-500/40 dark:bg-slate-900/98">
			<div class="flex items-start justify-between gap-2">
				<div class="flex items-center gap-2 min-w-0">
					<div class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-indigo-100 text-indigo-600 dark:bg-indigo-950/70 dark:text-indigo-400">
						{#if inspectedHouse.loading}
							<Loader2 class="h-3.5 w-3.5 animate-spin" />
						{:else}
							<Home class="h-3.5 w-3.5" />
						{/if}
					</div>
					<div class="min-w-0">
						<p class="text-[10px] font-bold tracking-wide text-indigo-600 uppercase dark:text-indigo-400">
							House / Address Inspector
						</p>
						<p class="truncate text-xs font-bold text-slate-900 dark:text-white">
							{inspectedHouse.label}
						</p>
					</div>
				</div>
				<button
					type="button"
					onclick={closeInspectedHouse}
					class="rounded-md p-1 text-slate-400 hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-slate-800"
				>
					<X class="h-3.5 w-3.5" />
				</button>
			</div>

			{#if !inspectedHouse.loading}
				<div class="mt-2 flex flex-wrap items-center gap-1.5 text-[10px] text-slate-500 dark:text-slate-400">
					<span class="rounded bg-slate-100 px-1.5 py-0.5 font-mono dark:bg-slate-800">
						{inspectedHouse.lat.toFixed(5)}, {inspectedHouse.lng.toFixed(5)}
					</span>
					{#if inspectedHouse.postcode}
						<span class="rounded bg-emerald-100 px-1.5 py-0.5 font-bold text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300">
							{inspectedHouse.postcode}
						</span>
					{/if}
					<div class="inline-flex items-center gap-1 rounded-lg border border-slate-200 bg-slate-50 p-0.5 dark:border-slate-700 dark:bg-slate-800">
						{#each [
							{ id: 'building', label: 'Building' },
							{ id: 'road', label: 'Road' },
							{ id: 'area', label: 'Area' },
							{ id: 'postcode', label: 'Postcode' }
						] as et (et.id)}
							<button
								type="button"
								onclick={() => {
									if (inspectedHouse) inspectedHouse.entryType = et.id as typeof inspectedHouse.entryType;
								}}
								class="rounded-md px-1.5 py-0.5 text-[10px] font-bold transition cursor-pointer {inspectedHouse.entryType === et.id
									? 'bg-emerald-600 text-white'
									: 'text-slate-600 hover:bg-slate-200/70 dark:text-slate-300 dark:hover:bg-slate-700'}"
							>
								{et.label}
							</button>
						{/each}
					</div>
				</div>

				<div class="mt-2.5 flex items-center justify-end gap-2">
					{#if store.selectedZoneId}
						<button
							type="button"
							disabled={addingInspected}
							onclick={saveInspectedHouseToZone}
							class="inline-flex items-center gap-1.5 rounded-lg bg-emerald-600 px-3 py-1.5 text-[11px] font-bold text-white shadow-xs hover:bg-emerald-700 disabled:opacity-50 cursor-pointer"
						>
							{#if addingInspected}
								<Loader2 class="h-3 w-3 animate-spin" />
							{:else}
								<Plus class="h-3 w-3" />
							{/if}
							Add to "{store.selectedZone?.name || 'Zone'}"
						</button>
					{:else}
						<span class="text-[10px] font-medium text-amber-600 dark:text-amber-400">
							Select a zone on the left to save this address
						</span>
					{/if}
				</div>
			{/if}
		</div>
	{/if}

	<!-- Bottom-Left: Layer Controls, Live Area, Active Tool Hint & Map Style Switcher -->
	<div class="pointer-events-none absolute bottom-3 left-3 z-[440] flex max-w-[78%] flex-col items-start gap-1.5">
		<div class="flex flex-wrap items-center gap-1.5">
			{#if store.activeTool === 'freehand'}
				<div class="pointer-events-auto flex items-center gap-1.5 rounded-xl bg-emerald-600/95 px-3 py-1.5 text-xs font-semibold text-white shadow-md backdrop-blur-md">
					<Compass class="h-3.5 w-3.5" />
					{t('ui_hold_drag_with_mouse_or_finger_to_sketch_z')}
				</div>
			{:else if store.activeTool === 'circle'}
				<div class="pointer-events-auto flex items-center gap-1.5 rounded-xl bg-emerald-600/95 px-3 py-1.5 text-xs font-semibold text-white shadow-md backdrop-blur-md">
					<Compass class="h-3.5 w-3.5" />
					Click center & drag outward on map to draw a Circle zone
				</div>
			{:else if store.activeTool === 'rectangle'}
				<div class="pointer-events-auto flex items-center gap-1.5 rounded-xl bg-emerald-600/95 px-3 py-1.5 text-xs font-semibold text-white shadow-md backdrop-blur-md">
					<Compass class="h-3.5 w-3.5" />
					Click & drag across the map to draw a Box zone
				</div>
			{:else if store.activeTool === 'polygon'}
				<div class="pointer-events-auto flex items-center gap-1.5 rounded-xl bg-emerald-600/95 px-3 py-1.5 text-xs font-semibold text-white shadow-md backdrop-blur-md">
					<Compass class="h-3.5 w-3.5" />
					Click corners around the area, then click the first point (or double-click) to finish
				</div>
			{:else if store.activeTool === 'edit'}
				<div class="pointer-events-auto flex items-center gap-1.5 rounded-xl bg-emerald-600/95 px-3 py-1.5 text-xs font-semibold text-white shadow-md backdrop-blur-md">
					<Compass class="h-3.5 w-3.5" />
					Drag any white vertex handle to reshape the boundary, then click Save
				</div>
			{:else if store.activeTool === 'move'}
				<div class="pointer-events-auto flex items-center gap-1.5 rounded-xl bg-emerald-600/95 px-3 py-1.5 text-xs font-semibold text-white shadow-md backdrop-blur-md">
					<Compass class="h-3.5 w-3.5" />
					Drag the highlighted zone to move it, then click Save
				</div>
			{/if}

			{#if store.showAddresses && currentZoom < 16}
				<div class="pointer-events-auto flex items-center gap-1.5 rounded-xl border border-indigo-200 bg-indigo-50/95 px-2.5 py-1 text-[11px] font-semibold text-indigo-800 shadow-sm backdrop-blur-md dark:border-indigo-800 dark:bg-indigo-950/90 dark:text-indigo-200">
					<Home class="h-3 w-3 shrink-0" />
					<span>Zoom in to Z16+ to view house & address pins (now Z{currentZoom})</span>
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
		</div>

		<!-- Live Fleet & Address Layer Chips -->
		<div class="pointer-events-auto flex flex-wrap items-center gap-1 rounded-xl border border-slate-200/90 bg-white/95 p-1 shadow-md backdrop-blur-md dark:border-slate-700/90 dark:bg-slate-900/95">
			<button
				type="button"
				onclick={() => {
					store.showLiveRiders = !store.showLiveRiders;
					if (store.showLiveRiders) void store.loadLiveRiders();
				}}
				class="inline-flex items-center gap-1.5 rounded-lg px-2 py-1 text-[11px] font-bold transition cursor-pointer {store.showLiveRiders
					? 'bg-emerald-600 text-white shadow-2xs'
					: 'text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800'}"
				title="Toggle live riders on map"
			>
				<Bike class="h-3 w-3" />
				<span>Riders ({onlineRiderCount}/{store.liveRiders.length})</span>
			</button>

			<button
				type="button"
				onclick={() => {
					store.showStores = !store.showStores;
					if (store.showStores && store.stores.length === 0) void store.loadStores();
				}}
				class="inline-flex items-center gap-1.5 rounded-lg px-2 py-1 text-[11px] font-bold transition cursor-pointer {store.showStores
					? 'bg-[#5B4DFF] text-white shadow-2xs'
					: 'text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800'}"
				title="Toggle active stores on map (drag store pin to reassign zone)"
			>
				<Store class="h-3 w-3" />
				<span>Stores ({store.stores.length})</span>
			</button>

			<button
				type="button"
				onclick={() => (store.showActiveRoutes = !store.showActiveRoutes)}
				class="inline-flex items-center gap-1.5 rounded-lg px-2 py-1 text-[11px] font-bold transition cursor-pointer {store.showActiveRoutes
					? 'bg-rose-600 text-white shadow-2xs'
					: 'text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800'}"
				title="Toggle active delivery routes (Pickup -> Rider -> Dropoff)"
			>
				<Route class="h-3 w-3" />
				<span>Routes{busyRiderCount > 0 ? ` (${busyRiderCount})` : ''}</span>
			</button>

			<button
				type="button"
				onclick={() => {
					store.showPendingJobs = !store.showPendingJobs;
					if (store.showPendingJobs) void store.loadLiveRiders();
				}}
				class="inline-flex items-center gap-1.5 rounded-lg px-2 py-1 text-[11px] font-bold transition cursor-pointer {store.showPendingJobs
					? 'bg-amber-500 text-white shadow-2xs'
					: 'text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800'}"
				title="Toggle unassigned pending orders & rides on map"
			>
				<Package class="h-3 w-3" />
				<span>Pending ({store.pendingJobs.length})</span>
			</button>

			<button
				type="button"
				onclick={() => (store.showAddresses = !store.showAddresses)}
				class="inline-flex items-center gap-1.5 rounded-lg px-2 py-1 text-[11px] font-bold transition cursor-pointer {store.showAddresses
					? 'bg-indigo-600 text-white shadow-2xs'
					: 'text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800'}"
				title="Show indexed houses, roads & postcodes (renders at zoom 16+)"
			>
				<Home class="h-3 w-3" />
				<span>Addresses Z16+{totalIndexedAddresses > 0 ? ` (${totalIndexedAddresses})` : ''}</span>
			</button>

			<button
				type="button"
				onclick={() => {
					store.inspectAddressMode = !store.inspectAddressMode;
					if (store.inspectAddressMode) store.activeTool = 'select';
				}}
				class="inline-flex items-center gap-1.5 rounded-lg px-2 py-1 text-[11px] font-bold transition cursor-pointer {store.inspectAddressMode
					? 'bg-amber-500 text-white shadow-2xs'
					: 'text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800'}"
				title="Click any building or road on the map to inspect & add to zone"
			>
				<MousePointerClick class="h-3 w-3" />
				<span>Inspect House</span>
			</button>
		</div>

		<!-- Always-Visible 1-Click HD Map Style Switcher (Map | Hybrid | Satellite | Dark) -->
		<MapStyleSwitcher bind:value={store.mapStyle} />
	</div>

	<!-- Bottom-Right: Google-Maps-Style Zoom, Locate, Fullscreen & Layer Switcher -->
	<div class="pointer-events-auto absolute right-3 bottom-3 z-[440] flex flex-col items-end gap-2">
		{#if styleMenuOpen}
			<MapStyleSwitcher
				bind:value={store.mapStyle}
				onchange={(s) => {
					saveMapStyle(s);
					styleMenuOpen = false;
				}}
			/>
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
			<button
				type="button"
				onclick={() => (showLegend = !showLegend)}
				title="Map Legend"
				class="flex h-8 w-8 items-center justify-center border-b border-slate-100 text-slate-700 hover:bg-slate-100 dark:border-slate-800 dark:text-slate-200 dark:hover:bg-slate-800 {showLegend ? 'bg-emerald-50 text-emerald-600 dark:bg-emerald-950/60 dark:text-emerald-400' : ''}"
			>
				<Info class="h-4 w-4" />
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

	<!-- Active Rider Reassignment Banner (Cycling Transfer Loader) -->
	{#if store.reassigningTransfer}
		<div class="pointer-events-none absolute top-16 left-1/2 z-[460] -translate-x-1/2">
			<div class="inline-flex items-center gap-2 rounded-full border border-emerald-400/80 bg-slate-900/95 px-3.5 py-1.5 text-xs font-bold text-white shadow-xl backdrop-blur-md">
				<span class="flex h-5 w-5 items-center justify-center rounded-full bg-emerald-500 text-white animate-bounce">
					<Bike class="h-3 w-3" />
				</span>
				<span>
					Assigning <span class="text-emerald-300">{store.reassigningTransfer.driverName}</span> to <span class="text-emerald-300">{store.reassigningTransfer.toZoneName}</span>...
				</span>
				<Loader2 class="h-3.5 w-3.5 animate-spin text-emerald-400" />
			</div>
		</div>
	{/if}

	<!-- Legend Panel -->
	{#if showLegend}
		<div class="pointer-events-auto absolute right-14 bottom-3 z-[450] w-56 rounded-xl border border-slate-200/90 bg-white/97 p-3 shadow-xl backdrop-blur-md dark:border-slate-700/90 dark:bg-slate-900/97">
			<div class="mb-2 flex items-center justify-between">
				<span class="text-xs font-bold text-slate-800 dark:text-slate-100">Map Legend</span>
				<button type="button" onclick={() => (showLegend = false)} class="text-slate-400 hover:text-slate-700 dark:hover:text-slate-200">
					<X class="h-3.5 w-3.5" />
				</button>
			</div>
			<div class="space-y-2 text-[10px]">
				<div class="font-semibold text-slate-500 dark:text-slate-400">Zone Types</div>
				{#each ZONE_TYPES as zt}
					<div class="flex items-center gap-2">
						<span class="inline-block h-2.5 w-2.5 rounded-full" style="background:{zt.color};"></span>
						<span class="font-medium text-slate-700 dark:text-slate-300">{zt.en}</span>
					</div>
				{/each}
				<div class="mt-1.5 border-t border-slate-100 pt-1.5 font-semibold text-slate-500 dark:border-slate-800 dark:text-slate-400">Rider Status</div>
				<div class="flex items-center gap-2"><span class="inline-block h-2.5 w-2.5 rounded-full bg-emerald-500"></span><span class="font-medium text-slate-700 dark:text-slate-300">Online</span></div>
				<div class="flex items-center gap-2"><span class="inline-block h-2.5 w-2.5 rounded-full bg-rose-500"></span><span class="font-medium text-slate-700 dark:text-slate-300">Busy (on delivery)</span></div>
				<div class="flex items-center gap-2"><span class="inline-block h-2.5 w-2.5 rounded-full bg-slate-400"></span><span class="font-medium text-slate-700 dark:text-slate-300">Offline</span></div>
				<div class="mt-1.5 border-t border-slate-100 pt-1.5 font-semibold text-slate-500 dark:border-slate-800 dark:text-slate-400">Routes</div>
				<div class="flex items-center gap-2"><span class="inline-block h-0.5 w-4 bg-blue-500" style="border-top:2px dashed #3b82f6;"></span><span class="font-medium text-slate-700 dark:text-slate-300">Pickup → Rider</span></div>
				<div class="flex items-center gap-2"><span class="inline-block h-0.5 w-4 bg-rose-500" style="border-top:2px dashed #e11d48;"></span><span class="font-medium text-slate-700 dark:text-slate-300">Rider → Dropoff</span></div>
				<div class="mt-1.5 border-t border-slate-100 pt-1.5 font-semibold text-slate-500 dark:border-slate-800 dark:text-slate-400">Pins</div>
				<div class="flex items-center gap-2"><span class="inline-block h-2.5 w-2.5 rounded-sm bg-[#5B4DFF]"></span><span class="font-medium text-slate-700 dark:text-slate-300">Active Store (draggable)</span></div>
				<div class="flex items-center gap-2"><span class="inline-block h-2.5 w-2.5 rounded-full bg-amber-500"></span><span class="font-medium text-slate-700 dark:text-slate-300">Return Point / Hub</span></div>
				<div class="flex items-center gap-2"><span class="inline-block h-2.5 w-2.5 rounded-full bg-indigo-500"></span><span class="font-medium text-slate-700 dark:text-slate-300">Address / Road</span></div>
			</div>
		</div>
	{/if}

	<!-- Right-Click Context Menu -->
	{#if store.contextMenu}
		<button
			type="button"
			class="fixed inset-0 z-[999] cursor-default"
			onclick={() => store.dismissContextMenu()}
			oncontextmenu={(e) => { e.preventDefault(); store.dismissContextMenu(); }}
		></button>
		<div
			class="pointer-events-auto absolute z-[1000] min-w-[160px] overflow-hidden rounded-xl border border-slate-200/90 bg-white/97 shadow-2xl backdrop-blur-md dark:border-slate-700/90 dark:bg-slate-900/97"
			style="left:{store.contextMenu.x}px;top:{store.contextMenu.y}px;"
		>
			{#if store.contextMenu.type === 'zone'}
				{@const zone = store.zones.find((z) => z.id === store.contextMenu?.zoneId)}
				{#if zone}
					<div class="border-b border-slate-100 px-3 py-2 dark:border-slate-800">
						<div class="text-xs font-bold text-slate-800 dark:text-slate-100">{zone.name}</div>
						<div class="text-[10px] text-slate-500">{zone.city_name}</div>
					</div>
					<button type="button" onclick={() => { store.selectZone(zone, true); store.dismissContextMenu(); }} class="flex w-full items-center gap-2 px-3 py-2 text-left text-xs font-medium text-slate-700 hover:bg-emerald-50 dark:text-slate-300 dark:hover:bg-slate-800">
						<MousePointerClick class="h-3.5 w-3.5" /> Select & Edit
					</button>
					<button type="button" onclick={() => { map?.fitBounds(L.polygon(parseGeoJSONToLatLngs(zone.boundary_geojson)).getBounds().pad(0.1)); store.dismissContextMenu(); }} class="flex w-full items-center gap-2 px-3 py-2 text-left text-xs font-medium text-slate-700 hover:bg-emerald-50 dark:text-slate-300 dark:hover:bg-slate-800">
						<Compass class="h-3.5 w-3.5" /> Zoom to Zone
					</button>
				{/if}
			{:else if store.contextMenu.type === 'rider'}
				{@const rider = store.liveRiders.find((r) => r.id === store.contextMenu?.riderId)}
				{#if rider}
					<div class="border-b border-slate-100 px-3 py-2 dark:border-slate-800">
						<div class="text-xs font-bold text-slate-800 dark:text-slate-100">{rider.name}</div>
						<div class="text-[10px] text-slate-500">{rider.phone || 'Rider'}</div>
					</div>
					<button type="button" onclick={() => { store.openRiderInspector(rider.id, false); store.dismissContextMenu(); }} class="flex w-full items-center gap-2 px-3 py-2 text-left text-xs font-medium text-slate-700 hover:bg-emerald-50 dark:text-slate-300 dark:hover:bg-slate-800 cursor-pointer">
						<Bike class="h-3.5 w-3.5" /> Inspect &amp; Cargo
					</button>
					<button type="button" onclick={() => { store.startPlaceDriverOnMap({ id: rider.id, name: rider.name, zone_name: rider.zone_name }); store.dismissContextMenu(); }} class="flex w-full items-center gap-2 px-3 py-2 text-left text-xs font-medium text-emerald-700 hover:bg-emerald-50 dark:text-emerald-400 dark:hover:bg-slate-800 cursor-pointer">
						<Crosshair class="h-3.5 w-3.5" /> Place on Map
					</button>
					<button type="button" onclick={() => { store.openChainOrderForRider(rider.id); store.dismissContextMenu(); }} class="flex w-full items-center gap-2 px-3 py-2 text-left text-xs font-medium text-indigo-700 hover:bg-indigo-50 dark:text-indigo-400 dark:hover:bg-slate-800 cursor-pointer">
						<PackagePlus class="h-3.5 w-3.5" /> + Assign / Chain Order
					</button>
					{#if typeof rider.lat === 'number' && typeof rider.lng === 'number'}
						<button type="button" onclick={() => { map?.setView([rider.lat, rider.lng], 17); store.dismissContextMenu(); }} class="flex w-full items-center gap-2 px-3 py-2 text-left text-xs font-medium text-slate-700 hover:bg-emerald-50 dark:text-slate-300 dark:hover:bg-slate-800 cursor-pointer">
							<MapPin class="h-3.5 w-3.5" /> Zoom to Rider
						</button>
					{/if}
				{/if}
			{/if}
		</div>
	{/if}
</div>

<style>
	:global(.kazi-dark-tiles) {
		filter: invert(100%) hue-rotate(180deg) brightness(95%) contrast(90%);
	}
	@keyframes -global-kazi-pulse {
		0%, 100% { box-shadow: 0 0 0 0 rgba(16, 185, 129, 0.5); }
		50% { box-shadow: 0 0 0 8px rgba(16, 185, 129, 0); }
	}
	:global(.kazi-zone-label),
	:global(.kazi-store-pin),
	:global(.kazi-live-rider-pin),
	:global(.kazi-pending-job-pin),
	:global(.kazi-route-stop-pin),
	:global(.kazi-route-anim-bike),
	:global(.kazi-transfer-dest),
	:global(.kazi-transfer-rider) {
		background: none !important;
		border: none !important;
	}
	:global(.kazi-transfer-path),
	:global(.kazi-route-flow) {
		animation: kazi-dash-flow 0.9s linear infinite;
	}
	@keyframes -global-kazi-bike-bounce {
		0% { transform: translateY(0px) rotate(-3deg); }
		100% { transform: translateY(-4px) rotate(3deg); }
	}
	@keyframes -global-kazi-target-ping {
		0% { transform: scale(0.75); opacity: 0.95; }
		100% { transform: scale(2.1); opacity: 0; }
	}
	@keyframes -global-kazi-dash-flow {
		to { stroke-dashoffset: -32; }
	}
</style>
