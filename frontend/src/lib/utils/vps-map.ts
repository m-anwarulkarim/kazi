export type VpsMapTheme = 'light' | 'dark';
export type MapStyleKey = 'street' | 'hybrid' | 'satellite' | 'dark';

export const MAP_STYLE_STORAGE_KEY = 'kazi_map_style_v1';
export const MAP_STYLE_CHANGE_EVENT = 'kazi:map-style-change';

const VALID_MAP_STYLES: ReadonlySet<string> = new Set(['street', 'hybrid', 'satellite', 'dark']);

export function getSavedMapStyle(fallback: MapStyleKey = 'hybrid'): MapStyleKey {
	if (typeof window === 'undefined') return fallback;
	try {
		const raw = window.localStorage.getItem(MAP_STYLE_STORAGE_KEY);
		if (raw && VALID_MAP_STYLES.has(raw)) {
			return raw as MapStyleKey;
		}
	} catch {
		// ignore storage errors (private mode / blocked storage)
	}
	return fallback;
}

export function saveMapStyle(style: MapStyleKey): void {
	if (typeof window === 'undefined' || !VALID_MAP_STYLES.has(style)) return;
	try {
		window.localStorage.setItem(MAP_STYLE_STORAGE_KEY, style);
	} catch {
		// ignore
	}
	try {
		window.dispatchEvent(new CustomEvent<MapStyleKey>(MAP_STYLE_CHANGE_EVENT, { detail: style }));
	} catch {
		// ignore
	}
}

/**
 * Creates a unified Leaflet base layer for any of the 4 platform map modes:
 * - 'hybrid': Google Hybrid (vivid Satellite + crisp Street/House labels)
 * - 'satellite': Google Satellite
 * - 'street': Self-hosted VPS Protomaps vector tiles (optional) with Google Street fallback
 * - 'dark': Carto Dark Matter Retina tiles
 */
export async function createMapBaseLayer(
	L: any,
	style: MapStyleKey,
	opts?: { countryCode?: string; lang?: string; preferVpsVector?: boolean }
): Promise<any> {
	if (!L) return null;

	if (style === 'hybrid') {
		return L.tileLayer('https://mt{s}.google.com/vt/lyrs=y&hl=en&scale=2&x={x}&y={y}&z={z}', {
			maxZoom: 21,
			maxNativeZoom: 20,
			subdomains: ['0', '1', '2', '3'],
			attribution: '&copy; Google Maps'
		});
	}

	if (style === 'satellite') {
		return L.tileLayer('https://mt{s}.google.com/vt/lyrs=s&scale=2&x={x}&y={y}&z={z}', {
			maxZoom: 21,
			maxNativeZoom: 20,
			subdomains: ['0', '1', '2', '3'],
			attribution: '&copy; Google Maps'
		});
	}

	if (style === 'dark') {
		return L.tileLayer('https://{s}.basemaps.cartocdn.com/dark_all/{z}/{x}/{y}@2x.png', {
			maxZoom: 21,
			maxNativeZoom: 20,
			subdomains: 'abcd',
			attribution: '&copy; OpenStreetMap &copy; CARTO'
		});
	}

	// 'street'
	if (opts?.preferVpsVector !== false) {
		try {
			const vps = await createVpsVectorLayer('light', opts?.countryCode, opts?.lang || 'en');
			if (vps) return vps;
		} catch {
			// Fall back to Google Street below
		}
	}

	return L.tileLayer('https://mt{s}.google.com/vt/lyrs=m&hl=en&scale=2&x={x}&y={y}&z={z}', {
		maxZoom: 21,
		maxNativeZoom: 20,
		subdomains: ['0', '1', '2', '3'],
		attribution: '&copy; Google Maps'
	});
}

export interface VpsRouteResult {
	coordinates: [number, number][]; // [lat, lng] pairs for Leaflet
	distanceMeters: number;
	distanceKm: number;
	durationSeconds: number;
	durationMin: number;
	source: 'vps-osrm' | 'fallback';
}

const MAPS_BASE = '/maps';
const ROUTE_CACHE_TTL_MS = 60_000; // 60s cache to minimize VPS OSRM CPU & bandwidth
const ROUTE_CACHE_MAX_ENTRIES = 120;

interface CachedRoute {
	value: VpsRouteResult;
	expiresAt: number;
}

const routeCache = new Map<string, CachedRoute>();
const inflightRoutes = new Map<string, Promise<VpsRouteResult>>();

/**
 * Returns the self-hosted PMTiles archive URL and its native maxDataZoom on our VPS.
 */
export function getVpsPmtilesConfig(countryCode?: string): { url: string; maxDataZoom: number } {
	const code = (countryCode || 'BD').toUpperCase();
	if (code === 'GB' || code === 'UK') {
		return { url: `${MAPS_BASE}/pmtiles/uk.pmtiles`, maxDataZoom: 14 };
	}
	return { url: `${MAPS_BASE}/pmtiles/bangladesh.pmtiles`, maxDataZoom: 15 };
}

export function getVpsPmtilesUrl(countryCode?: string): string {
	return getVpsPmtilesConfig(countryCode).url;
}

/**
 * Creates a crisp Retina/HiDPI 60fps Protomaps vector Leaflet layer backed by our self-hosted VPS PMTiles server.
 * - Caps devicePixelRatio at 2 for razor-sharp roads & labels without excess GPU RAM.
 * - Uses native maxDataZoom so Zoom 16-21 over-zooms cleanly without wasted requests.
 * - Supports dynamic English / Bangla road & area labels (`lang`).
 */
export async function createVpsVectorLayer(
	theme: VpsMapTheme = 'light',
	countryCode?: string,
	lang: string = 'en'
): Promise<any> {
	if (typeof window === 'undefined') return null;
	const protomapsL = await import('protomaps-leaflet');
	const { url, maxDataZoom } = getVpsPmtilesConfig(countryCode);
	const dpr = Math.min(window.devicePixelRatio || 1, 2);

	return protomapsL.leafletLayer({
		url,
		flavor: theme === 'dark' ? 'dark' : 'light',
		lang: lang === 'bn' ? 'bn' : 'en',
		maxDataZoom,
		maxZoom: 21,
		devicePixelRatio: dpr,
		noWrap: true,
		tileDelay: 40,
		attribution: '&copy; Kazi Maps &middot; OpenStreetMap'
	});
}

function quantizeCoord(n: number): string {
	// ~110m grid quantization prevents hammering OSRM on tiny GPS jitter
	return n.toFixed(3);
}

function routeCacheKey(from: [number, number], to: [number, number]): string {
	return `${quantizeCoord(from[0])},${quantizeCoord(from[1])}->${quantizeCoord(to[0])},${quantizeCoord(to[1])}`;
}

function computeStraightLineFallback(
	fromLatLng: [number, number],
	toLatLng: [number, number]
): VpsRouteResult {
	const [fromLat, fromLng] = fromLatLng;
	const [toLat, toLng] = toLatLng;
	const R = 6371000;
	const dLat = ((toLat - fromLat) * Math.PI) / 180;
	const dLng = ((toLng - fromLng) * Math.PI) / 180;
	const a =
		Math.sin(dLat / 2) ** 2 +
		Math.cos((fromLat * Math.PI) / 180) *
			Math.cos((toLat * Math.PI) / 180) *
			Math.sin(dLng / 2) ** 2;
	const distM = 2 * R * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
	const durS = Math.round((distM / 1000 / 22) * 3600);

	return {
		coordinates: [fromLatLng, toLatLng],
		distanceMeters: Math.round(distM),
		distanceKm: Math.round((distM / 1000) * 100) / 100,
		durationSeconds: durS,
		durationMin: Math.max(1, Math.round(durS / 60)),
		source: 'fallback'
	};
}

/**
 * Fetches real road-network routing & ETA from our self-hosted VPS OSRM server.
 * Includes a 60s LRU cache + in-flight deduplication so repeated map refreshes consume ~0 VPS resources.
 */
export async function fetchVpsRoute(
	fromLatLng: [number, number],
	toLatLng: [number, number]
): Promise<VpsRouteResult> {
	const key = routeCacheKey(fromLatLng, toLatLng);
	const now = Date.now();
	const cached = routeCache.get(key);
	if (cached && cached.expiresAt > now) {
		return cached.value;
	}

	const existing = inflightRoutes.get(key);
	if (existing) return existing;

	const promise = (async (): Promise<VpsRouteResult> => {
		const [fromLat, fromLng] = fromLatLng;
		const [toLat, toLng] = toLatLng;
		const url = `${MAPS_BASE}/route/route/v1/driving/${fromLng},${fromLat};${toLng},${toLat}?overview=simplified&geometries=geojson`;

		try {
			const res = await fetch(url);
			if (res.ok) {
				const data = await res.json();
				const route = data?.routes?.[0];
				if (route?.geometry?.coordinates?.length) {
					const coords: [number, number][] = route.geometry.coordinates.map(
						([lng, lat]: [number, number]) => [lat, lng]
					);
					const distM = Number(route.distance) || 0;
					const durS = Number(route.duration) || 0;
					const result: VpsRouteResult = {
						coordinates: coords,
						distanceMeters: distM,
						distanceKm: Math.round((distM / 1000) * 100) / 100,
						durationSeconds: durS,
						durationMin: Math.max(1, Math.round(durS / 60)),
						source: 'vps-osrm'
					};
					if (routeCache.size >= ROUTE_CACHE_MAX_ENTRIES) {
						const oldestKey = routeCache.keys().next().value;
						if (oldestKey) routeCache.delete(oldestKey);
					}
					routeCache.set(key, { value: result, expiresAt: Date.now() + ROUTE_CACHE_TTL_MS });
					return result;
				}
			}
		} catch {
			// Fall through to deterministic straight-line estimate
		}

		return computeStraightLineFallback(fromLatLng, toLatLng);
	})();

	inflightRoutes.set(key, promise);
	try {
		return await promise;
	} finally {
		inflightRoutes.delete(key);
	}
}
