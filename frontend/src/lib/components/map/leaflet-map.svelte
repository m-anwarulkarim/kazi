<script lang="ts">
	import { userLocation } from '$lib/stores/location.svelte';
	import { onMount, onDestroy } from 'svelte';
	import {
		createMapBaseLayer,
		fetchVpsRoute,
		getSavedMapStyle,
		MAP_STYLE_CHANGE_EVENT,
		type MapStyleKey
	} from '$lib/utils/vps-map';
	import { country } from '$lib/stores/country.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import MapStyleSwitcher from './MapStyleSwitcher.svelte';
	import { Maximize2, Minimize2, MousePointerClick, Route } from 'lucide-svelte';

	export interface MapMarker {
		id: string;
		lat: number;
		lng: number;
		label?: string;
		popup?: string;
		tooltip?: string;
		hoverPopup?: boolean;
		badgeText?: string;
		kind?: 'restaurant' | 'customer' | 'rider' | 'pin' | 'hot';
		color?: string;
		ringColor?: string;
		pulse?: boolean;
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

	export interface MapRouteLeg {
		id?: string;
		points: [number, number][];
		color?: string;
		label?: string;
		animated?: boolean;
		dashed?: boolean;
	}

	let {
		center = [userLocation.lat, userLocation.lng] as [number, number],
		zoom = 13,
		markers = [] as MapMarker[],
		polyline = [] as [number, number][],
		routeLegs = [] as MapRouteLeg[],
		animatedRoute = false,
		circles = [] as MapCircle[],
		polygons = [] as MapPolygon[],
		fitBounds = true,
		useRoadRouting = true,
		height = 'h-80',
		defaultStyle,
		live = false,
		liveLabel = 'LIVE',
		showStyleSwitcher = true,
		crosshairMode = false,
		onMapClick,
		onMarkerClick,
		onMarkerDragEnd,
		onMapReady
	}: {
		center?: [number, number];
		zoom?: number;
		markers?: MapMarker[];
		polyline?: [number, number][];
		routeLegs?: MapRouteLeg[];
		animatedRoute?: boolean;
		circles?: MapCircle[];
		polygons?: MapPolygon[];
		fitBounds?: boolean;
		useRoadRouting?: boolean;
		height?: string;
		defaultStyle?: MapStyleKey;
		live?: boolean;
		liveLabel?: string;
		showStyleSwitcher?: boolean;
		crosshairMode?: boolean;
		onMapClick?: (lat: number, lng: number) => void;
		onMarkerClick?: (id: string) => void;
		onMarkerDragEnd?: (id: string, lat: number, lng: number) => void;
		onMapReady?: (ctx: { L: any; map: any }) => void;
	} = $props();

	let isBn = $derived(i18n.isBangla);

	let wrapperEl: HTMLDivElement;
	let mapEl: HTMLDivElement;
	let L: any = null;
	let map: any = null;
	let markerLayer: any = null;
	let overlayLayer: any = null;
	let baseLayer: any = null;
	let baseLayerGen = 0;
	let mapReady = $state(false);

	// ── Google-Maps-like niceties ────────────────────────────────────────────
	let scrollZoomEnabled = $state(false);
	let mapStyle = $state<MapStyleKey>('hybrid');
	let isFullscreen = $state(false);
	let routeSummary = $state<{ distanceKm: number; durationMin: number } | null>(null);
	let routeRenderGen = 0;
	let userHasInteracted = false;
	let lastFittedSignature = '';
	let tileErrorCount = 0;

	function enableScrollZoomOnce() {
		if (scrollZoomEnabled || !map) return;
		map.scrollWheelZoom.enable();
		scrollZoomEnabled = true;
	}

	async function applyBaseLayer(style: MapStyleKey) {
		if (!L || !map) return;
		const gen = ++baseLayerGen;
		const nextLayer = await createMapBaseLayer(L, style, {
			countryCode: country.code,
			lang: i18n.isBangla ? 'bn' : 'en'
		});
		if (gen !== baseLayerGen || !map || !nextLayer) return;
		if (baseLayer) {
			try {
				map.removeLayer(baseLayer);
			} catch {
				// ignore
			}
		}
		baseLayer = nextLayer;
		tileErrorCount = 0;
		if (typeof baseLayer.on === 'function' && style !== 'dark') {
			baseLayer.on('tileerror', () => {
				tileErrorCount += 1;
				if (tileErrorCount === 4 && map && L && gen === baseLayerGen) {
					try {
						map.removeLayer(baseLayer);
					} catch {
						// ignore
					}
					const osmFallback = L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
						maxZoom: 19,
						attribution: '&copy; OpenStreetMap contributors'
					});
					baseLayer = osmFallback;
					baseLayer.addTo(map);
					if (typeof baseLayer.bringToBack === 'function') baseLayer.bringToBack();
				}
			});
		}
		baseLayer.addTo(map);
		if (typeof baseLayer.bringToBack === 'function') {
			baseLayer.bringToBack();
		}
	}

	function handleExternalStyleChange(ev: Event) {
		const next = (ev as CustomEvent<MapStyleKey>).detail;
		if (!next || next === mapStyle) return;
		mapStyle = next;
		void applyBaseLayer(next);
	}

	function onFullscreenChange() {
		isFullscreen = document.fullscreenElement === wrapperEl;
		setTimeout(() => map?.invalidateSize(), 200);
	}

	function toggleFullscreen() {
		if (!wrapperEl) return;
		if (!document.fullscreenElement) {
			wrapperEl.requestFullscreen?.().catch(() => {});
		} else {
			document.exitFullscreen?.().catch(() => {});
		}
	}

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

		const borderCol = m.ringColor || '#ffffff';
		const pulseHtml = m.pulse
			? `<span class="kazi-marker-pulse" style="border-color:${bg};"></span>`
			: '';

		const labelHtml = m.label
			? `<div class="kazi-marker-label" style="position:absolute;top:38px;left:50%;transform:translateX(-50%);pointer-events:none;">${m.label}</div>`
			: '';

		const innerGlyph = m.badgeText
			? `<span style="color:#ffffff;font-size:11px;font-weight:900;letter-spacing:-0.02em;line-height:1;">${m.badgeText}</span>`
			: style.emoji;

		return L.divIcon({
			className: 'kazi-custom-marker',
			html: `<div style="position:relative;width:36px;height:36px;">
				<div style="position:relative;width:36px;height:36px;border-radius:9999px;background:${bg};border:3px solid ${borderCol};box-shadow:0 4px 12px rgba(0,0,0,0.32);display:flex;align-items:center;justify-content:center;">${pulseHtml}${innerGlyph}</div>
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

		const currentGen = ++routeRenderGen;
		routeSummary = null;

		const effectiveLegs: MapRouteLeg[] =
			routeLegs && routeLegs.length > 0
				? routeLegs
				: polyline && polyline.length >= 2
					? [{ points: polyline, color: '#00EB79', animated: animatedRoute }]
					: [];

		if (effectiveLegs.length > 0) {
			const targetOverlay = overlayLayer;
			type LegRender = {
				validLine: [number, number][];
				color: string;
				label?: string;
				casingLayer: any;
				polyLayer: any;
				flowLayer: any | null;
			};
			const renderedLegs: LegRender[] = [];

			for (const leg of effectiveLegs) {
				const validLine = (leg.points || []).filter(
					([lat, lng]) => Number.isFinite(lat) && Number.isFinite(lng)
				);
				if (validLine.length < 2) continue;
				const legColor = leg.color || '#00EB79';
				const isAnim = leg.animated ?? animatedRoute;

				const casingLayer = L.polyline(validLine, {
					color: '#0f172a',
					weight: 8.5,
					opacity: 0.45,
					lineCap: 'round',
					lineJoin: 'round'
				}).addTo(overlayLayer);

				const polyLayer = L.polyline(validLine, {
					color: legColor,
					weight: 4.5,
					opacity: 0.96,
					dashArray: leg.dashed ? '8, 6' : isAnim ? undefined : '8, 6',
					lineCap: 'round',
					lineJoin: 'round'
				}).addTo(overlayLayer);

				let flowLayer: any = null;
				if (isAnim) {
					flowLayer = L.polyline(validLine, {
						color: '#ffffff',
						weight: 2.5,
						opacity: 0.88,
						dashArray: '10, 14',
						lineCap: 'round',
						lineJoin: 'round',
						className: 'kazi-route-flow',
						interactive: false
					}).addTo(overlayLayer);
				}

				for (const pt of validLine) boundsPoints.push(pt);
				renderedLegs.push({
					validLine,
					color: legColor,
					label: leg.label,
					casingLayer,
					polyLayer,
					flowLayer
				});
			}

			// Upgrade straight segments into real OSRM road geometry across all legs
			if (useRoadRouting && renderedLegs.length > 0) {
				const allLegPromises = renderedLegs.map((lr) => {
					if (lr.validLine.length > 10) return Promise.resolve({ lr, results: [] as Awaited<ReturnType<typeof fetchVpsRoute>>[] });
					const segs: Promise<Awaited<ReturnType<typeof fetchVpsRoute>>>[] = [];
					for (let i = 0; i < lr.validLine.length - 1; i++) {
						segs.push(fetchVpsRoute(lr.validLine[i], lr.validLine[i + 1]));
					}
					return Promise.all(segs).then((results) => ({ lr, results }));
				});

				void Promise.all(allLegPromises).then((legOutputs) => {
					if (currentGen !== routeRenderGen || !targetOverlay) return;
					let totalDistM = 0;
					let totalDurS = 0;
					let anyOsrm = false;

					for (const { lr, results } of legOutputs) {
						if (!targetOverlay.hasLayer(lr.polyLayer) || results.length === 0) continue;
						const merged: [number, number][] = [];
						let legDistM = 0;
						let legDurS = 0;
						let legOsrm = false;
						for (const res of results) {
							legDistM += res.distanceMeters;
							legDurS += res.durationSeconds;
							if (res.source === 'vps-osrm') legOsrm = true;
							for (const pt of res.coordinates) merged.push(pt);
						}
						totalDistM += legDistM;
						totalDurS += legDurS;
						if (legOsrm && merged.length > 1) {
							anyOsrm = true;
							lr.casingLayer.setLatLngs(merged);
							lr.polyLayer.setLatLngs(merged);
							lr.polyLayer.setStyle({ weight: 5, opacity: 0.98 });
							if (!lr.flowLayer) {
								lr.polyLayer.setStyle({ dashArray: undefined });
							} else {
								lr.flowLayer.setLatLngs(merged);
							}
							const legKm = Math.round((legDistM / 1000) * 10) / 10;
							const legMin = Math.max(1, Math.round(legDurS / 60));
							const tip = lr.label ? `${lr.label} · ${legKm} km · ~${legMin} min` : `${legKm} km · ~${legMin} min`;
							lr.polyLayer.bindTooltip(tip, { sticky: true });
						}
					}

					if (anyOsrm) {
						const distKm = Math.round((totalDistM / 1000) * 10) / 10;
						const durMin = Math.max(1, Math.round(totalDurS / 60));
						routeSummary = { distanceKm: distKm, durationMin: durMin };
					}
				});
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
				dashArray: poly.dashArray,
				interactive: !crosshairMode && Boolean(poly.popup)
			});
			if (poly.popup && !crosshairMode) polygon.bindPopup(poly.popup);
			polygon.addTo(overlayLayer);
			for (const pt of validPts) boundsPoints.push(pt);
		}

		let pinnedMarkerId: string | null = null;

		for (const m of markers) {
			if (!Number.isFinite(m.lat) || !Number.isFinite(m.lng)) continue;
			const marker = L.marker([m.lat, m.lng], {
				icon: buildIcon(m),
				draggable: Boolean(m.draggable)
			});
			if (m.tooltip) {
				marker.bindTooltip(m.tooltip, { direction: 'top', offset: [0, -18], className: 'kazi-map-tooltip' });
			}
			if (m.popup) {
				marker.bindPopup(m.popup, {
					maxWidth: 340,
					minWidth: 250,
					className: 'kazi-leaflet-popup',
					autoPanPadding: [28, 28]
				});
				if (m.hoverPopup) {
					let closeTimer: ReturnType<typeof setTimeout> | null = null;
					const cancelClose = () => {
						if (closeTimer) {
							clearTimeout(closeTimer);
							closeTimer = null;
						}
					};
					const scheduleClose = () => {
						cancelClose();
						if (pinnedMarkerId === m.id) return;
						closeTimer = setTimeout(() => {
							if (pinnedMarkerId !== m.id) marker.closePopup();
						}, 220);
					};
					marker.on('mouseover', () => {
						cancelClose();
						if (pinnedMarkerId && pinnedMarkerId !== m.id) return;
						marker.openPopup();
					});
					marker.on('mouseout', scheduleClose);
					marker.on('click', () => {
						cancelClose();
						pinnedMarkerId = m.id;
						marker.openPopup();
					});
					marker.on('popupopen', (ev: any) => {
						const el: HTMLElement | undefined = ev?.popup?.getElement?.();
						if (el) {
							el.addEventListener('mouseenter', cancelClose);
							el.addEventListener('mouseleave', scheduleClose);
						}
					});
					marker.on('popupclose', () => {
						cancelClose();
						if (pinnedMarkerId === m.id) pinnedMarkerId = null;
					});
				}
			}
			if (onMarkerClick) {
				marker.on('click', () => onMarkerClick(m.id));
			}
			if (m.draggable && onMarkerDragEnd) {
				marker.on('dragend', (ev: any) => {
					const pos = ev.target.getLatLng();
					onMarkerDragEnd(m.id, pos.lat, pos.lng);
				});
			}
			marker.addTo(markerLayer);
			boundsPoints.push([m.lat, m.lng]);
		}

		const fitKey = `${center?.[0]?.toFixed(2) ?? ''},${center?.[1]?.toFixed(2) ?? ''}|${effectiveLegs.length}|${markers.length > 0 ? 1 : 0}`;
		const shouldFit = fitBounds && (!userHasInteracted || effectiveLegs.length > 0) && fitKey !== lastFittedSignature;

		if (shouldFit && boundsPoints.length >= 2) {
			try {
				const bounds = L.latLngBounds(boundsPoints);
				const spanMeters = bounds.getNorthEast().distanceTo(bounds.getSouthWest());
				// Guard against cross-continent outlier points (e.g. UK + BD = 8,000km) zooming out to 2000km world view
				if (Number.isFinite(spanMeters) && spanMeters > 1_500_000) {
					const markerPts = markers
						.filter((m) => Number.isFinite(m.lat) && Number.isFinite(m.lng))
						.map((m) => [m.lat, m.lng] as [number, number]);
					if (markerPts.length === 1) {
						map.setView(markerPts[0], Math.max(zoom, 11));
					} else if (markerPts.length >= 2) {
						const mBounds = L.latLngBounds(markerPts);
						if (mBounds.getNorthEast().distanceTo(mBounds.getSouthWest()) <= 1_500_000) {
							map.fitBounds(mBounds, { padding: [44, 44], maxZoom: 15 });
						} else if (center) {
							map.setView(center, zoom);
						}
					} else if (center) {
						map.setView(center, zoom);
					}
				} else {
					map.fitBounds(bounds, { padding: [44, 44], maxZoom: 16 });
				}
				lastFittedSignature = fitKey;
			} catch {
				// ignore bounds edge case
			}
		} else if (shouldFit && boundsPoints.length === 1) {
			map.setView(boundsPoints[0], zoom);
			lastFittedSignature = fitKey;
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
			minZoom: 3,
			zoomControl: true,
			// Scroll-to-zoom starts off so scrolling the page over the map doesn't hijack
			// the scroll; the first click/tap/drag on the map enables it (see enableScrollZoomOnce).
			scrollWheelZoom: false
		});

		map.on('dragstart', () => {
			userHasInteracted = true;
		});
		map.on('zoomend', () => {
			if (scrollZoomEnabled) userHasInteracted = true;
		});

		mapStyle = defaultStyle ?? getSavedMapStyle('hybrid');
		await applyBaseLayer(mapStyle);

		L.control.scale({ position: 'bottomleft', imperial: false, maxWidth: 120 }).addTo(map);

		overlayLayer = L.layerGroup().addTo(map);
		markerLayer = L.layerGroup().addTo(map);

		map.on('click', (e: any) => {
			if (onMapClick && e?.latlng) {
				onMapClick(e.latlng.lat, e.latlng.lng);
			}
		});

		// Any first interaction with the map (click, drag, pinch/zoom) turns on scroll-to-zoom.
		map.on('click dragstart zoomstart', enableScrollZoomOnce);
		mapEl.addEventListener('pointerdown', enableScrollZoomOnce, { once: true });

		document.addEventListener('fullscreenchange', onFullscreenChange);
		window.addEventListener(MAP_STYLE_CHANGE_EVENT, handleExternalStyleChange);

		mapReady = true;
		onMapReady?.({ L, map });
		renderLayers();

		setTimeout(() => map?.invalidateSize(), 150);
	});

	$effect(() => {
		// Track reactive props
		const _m = markers;
		const _p = polyline;
		const _rl = routeLegs;
		const _ar = animatedRoute;
		const _c = circles;
		const _pg = polygons;
		const _ch = crosshairMode;
		const _center = center;
		if (mapReady) {
			void _ch;
			renderLayers();
			if (_m.length === 0 && _c.length === 0 && _p.length === 0 && _rl.length === 0 && _pg.length === 0 && _center) {
				map?.setView(_center, zoom);
			}
		}
	});

	onDestroy(() => {
		if (typeof document !== 'undefined') {
			document.removeEventListener('fullscreenchange', onFullscreenChange);
		}
		if (typeof window !== 'undefined') {
			window.removeEventListener(MAP_STYLE_CHANGE_EVENT, handleExternalStyleChange);
		}
		if (map) {
			map.remove();
			map = null;
		}
	});
</script>

<div
	bind:this={wrapperEl}
	class="relative w-full {isFullscreen ? 'h-screen' : height} rounded-2xl overflow-hidden border border-border bg-muted z-0 [&:fullscreen]:rounded-none [&:fullscreen]:border-0"
>
	<div bind:this={mapEl} class="w-full h-full z-0 {crosshairMode ? '[&_*]:!cursor-crosshair' : ''}"></div>

	{#if mapReady}
		{#if routeSummary}
			<div class="absolute top-2.5 left-12 z-[1000] pointer-events-none">
				<span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-xl bg-card/95 backdrop-blur border border-border shadow-sm text-[11px] font-bold text-foreground">
					<Route class="w-3.5 h-3.5 text-emerald-500" />
					<span>{routeSummary.distanceKm} km · ~{routeSummary.durationMin} min</span>
				</span>
			</div>
		{/if}

		<!-- Top-right controls: optional LIVE pill + Fullscreen -->
		<div class="absolute top-2.5 right-2.5 z-[1000] flex items-center gap-1.5">
			{#if live}
				<span class="pointer-events-none inline-flex items-center gap-1.5 rounded-full border border-white/15 bg-slate-950/85 px-2.5 py-1 text-[10px] font-bold tracking-wider text-white uppercase shadow-md backdrop-blur-md">
					<span class="relative flex h-2 w-2">
						<span class="absolute inline-flex h-full w-full animate-ping rounded-full bg-emerald-400 opacity-75"></span>
						<span class="relative inline-flex h-2 w-2 rounded-full bg-emerald-400"></span>
					</span>
					<span>{liveLabel}</span>
				</span>
			{/if}
			<button
				type="button"
				onclick={toggleFullscreen}
				title={isFullscreen ? ('Exit fullscreen') : ('View fullscreen')}
				aria-pressed={isFullscreen}
				class="w-8 h-8 rounded-lg bg-card/95 backdrop-blur border border-border shadow-sm flex items-center justify-center text-foreground hover:bg-accent cursor-pointer transition-colors"
			>
				{#if isFullscreen}
					<Minimize2 class="w-4 h-4" />
				{:else}
					<Maximize2 class="w-4 h-4" />
				{/if}
			</button>
		</div>

		<!-- Bottom-left unmistakable Map | Hybrid | Satellite | Dark switcher (above scale bar) -->
		{#if showStyleSwitcher}
			<div class="pointer-events-none absolute bottom-7 left-2.5 z-[1000]">
				<MapStyleSwitcher bind:value={mapStyle} onchange={(s) => void applyBaseLayer(s)} />
			</div>
		{/if}

		{#if !scrollZoomEnabled}
			<div class="absolute bottom-2.5 right-2.5 z-[1000] pointer-events-none">
				<span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-card/95 backdrop-blur border border-border shadow-sm text-[10px] font-semibold text-muted-foreground">
					<MousePointerClick class="w-3 h-3" />
					{'Click map to enable scroll-zoom'}
				</span>
			</div>
		{/if}
	{/if}

	{#if !mapReady}
		<div class="absolute inset-0 flex items-center justify-center bg-muted/80 text-xs font-semibold text-muted-foreground">
			{t('loading_map')}
		</div>
	{/if}
</div>

<style>
	:global(.kazi-custom-marker) {
		background: transparent !important;
		border: none !important;
	}
	:global(.kazi-marker-label) {
		margin-top: 4px;
		background: rgba(255, 255, 255, 0.96);
		color: #0f172a;
		font-size: 11px;
		font-weight: 700;
		padding: 2px 8px;
		border-radius: 999px;
		box-shadow: 0 2px 6px rgba(0, 0, 0, 0.2);
		white-space: nowrap;
		border: 1px solid #e2e8f0;
	}
	:global(.dark .kazi-marker-label) {
		background: rgba(15, 23, 42, 0.94);
		color: #f8fafc;
		border-color: #334155;
		box-shadow: 0 2px 8px rgba(0, 0, 0, 0.5);
	}
	:global(.kazi-leaflet-popup .leaflet-popup-content-wrapper) {
		background: #ffffff;
		color: #0f172a;
		border: 1px solid #e2e8f0;
		border-radius: 14px;
		box-shadow: 0 12px 28px -6px rgba(15, 23, 42, 0.22);
		padding: 0;
	}
	:global(.kazi-leaflet-popup .leaflet-popup-content) {
		margin: 12px;
	}
	:global(.kazi-leaflet-popup .leaflet-popup-tip) {
		background: #ffffff;
		border: 1px solid #e2e8f0;
	}
	:global(.kazi-leaflet-popup .leaflet-popup-close-button) {
		color: #64748b !important;
		top: 8px !important;
		right: 8px !important;
		width: 24px !important;
		height: 24px !important;
		line-height: 22px !important;
		border-radius: 999px;
		font-size: 16px !important;
	}
	:global(.kazi-leaflet-popup .leaflet-popup-close-button:hover) {
		color: #0f172a !important;
		background: #f1f5f9;
	}
	:global(.dark .kazi-leaflet-popup .leaflet-popup-content-wrapper) {
		background: #0f172a;
		color: #f1f5f9;
		border-color: #334155;
		box-shadow: 0 16px 36px -6px rgba(0, 0, 0, 0.65);
	}
	:global(.dark .kazi-leaflet-popup .leaflet-popup-tip) {
		background: #0f172a;
		border-color: #334155;
	}
	:global(.dark .kazi-leaflet-popup .leaflet-popup-close-button) {
		color: #94a3b8 !important;
	}
	:global(.dark .kazi-leaflet-popup .leaflet-popup-close-button:hover) {
		color: #f8fafc !important;
		background: #1e293b;
	}
	:global(.kazi-map-tooltip) {
		background: rgba(15, 23, 42, 0.92) !important;
		color: #f8fafc !important;
		border: 1px solid rgba(148, 163, 184, 0.28) !important;
		border-radius: 8px !important;
		font-size: 11px !important;
		font-weight: 700 !important;
		padding: 3px 8px !important;
		box-shadow: 0 4px 12px rgba(0, 0, 0, 0.28) !important;
	}
	:global(.kazi-marker-pulse) {
		position: absolute;
		inset: -6px;
		border-radius: 9999px;
		border: 3px solid #6366f1;
		opacity: 0.7;
		pointer-events: none;
		animation: kazi-marker-ping 1.4s cubic-bezier(0, 0, 0.2, 1) infinite;
	}
	@keyframes kazi-marker-ping {
		0% {
			transform: scale(0.95);
			opacity: 0.8;
		}
		75%, 100% {
			transform: scale(1.45);
			opacity: 0;
		}
	}
	:global(.kazi-route-flow) {
		animation: kazi-dash-flow 1.05s linear infinite;
		will-change: stroke-dashoffset;
	}
	@keyframes kazi-dash-flow {
		from {
			stroke-dashoffset: 24;
		}
		to {
			stroke-dashoffset: 0;
		}
	}
</style>
