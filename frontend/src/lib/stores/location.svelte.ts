import { api } from '$lib/api';
import { t } from '$lib/i18n/index.svelte.js';
import { country } from '$lib/stores/country.svelte';

export interface SavedAddress {
	id: string;
	label: 'Home' | 'Work' | 'Other' | string;
	address: string;
	areaName: string;
	lat: number;
	lng: number;
	details?: string;
	icon?: string;
	countryCode?: string;
	countryName?: string;
}

/** One place suggestion from the geocoder, already formatted for display. */
export interface PlaceSuggestion {
	/** Short name, e.g. "Domar Bazar" */
	title: string;
	/** Where it is, e.g. "Domar, Nilphamari, Rangpur" */
	subtitle: string;
	/** "title, subtitle" without repeats; what gets saved as the address */
	address: string;
	/** The locality to show in headers, e.g. "Domar" */
	area: string;
	lat: number;
	lng: number;
	countryCode?: string;
}

// Map centre used only until the customer picks a place or allows GPS.
const DEFAULT_CENTER = { lat: 23.8103, lng: 90.4125, name: 'Dhaka' };
const COUNTRY_CENTERS: Record<string, { lat: number; lng: number; name: string }> = {
	BD: DEFAULT_CENTER,
	GB: { lat: 51.5074, lng: -0.1278, name: 'London' },
	US: { lat: 40.7128, lng: -74.006, name: 'New York' }
};
function initialCenter(): { lat: number; lng: number; name: string } {
	try {
		if (typeof localStorage !== 'undefined') {
			const c = localStorage.getItem('kazi_country');
			if (c && COUNTRY_CENTERS[c]) return COUNTRY_CENTERS[c];
		}
		const tz = Intl.DateTimeFormat().resolvedOptions().timeZone;
		if (tz === 'Europe/London') return COUNTRY_CENTERS.GB;
		if (tz?.startsWith('America/')) return COUNTRY_CENTERS.US;
	} catch {}
	return DEFAULT_CENTER;
}

const STORAGE_KEY = 'kazi_user_location';
// Ids of the demo addresses older builds put in every browser; removed on load.
const LEGACY_DEMO_ADDRESS_IDS = new Set(['home-1', 'work-1']);

function uniqueParts(parts: Array<string | undefined | null>): string[] {
	const out: string[] = [];
	const seen = new Set<string>();
	for (const raw of parts) {
		if (!raw) continue;
		let p = String(raw).trim();
		if (p.includes('|')) p = p.split('|')[0].trim();
		// Drop "Division", "District", "Upazila" suffixes for a cleaner line.
		p = p.replace(/\s+(Division|District|Upazila|Sadar Upazila|City Corporation|বিভাগ|জেলা|উপজেলা)$/i, '').trim();
		if (!p || /^\d{4}$/.test(p) || p === 'Bangladesh' || p === 'বাংলাদেশ') continue;
		const key = p.toLowerCase();
		if ([...seen].some((s) => s === key || s.includes(key) || key.includes(s))) continue;
		seen.add(key);
		out.push(p);
	}
	return out;
}

/** Formats a Nominatim result (with addressdetails=1) into a short, readable place. */
function formatNominatim(item: any): PlaceSuggestion | null {
	const lat = parseFloat(item?.lat);
	const lng = parseFloat(item?.lon);
	if (!Number.isFinite(lat) || !Number.isFinite(lng)) return null;
	const a = item.address || {};
	const name = item.name || a.amenity || a.shop || a.building || a.road || '';
	const locality =
		a.neighbourhood || a.quarter || a.suburb || a.city_district || a.residential || a.hamlet || a.village || '';
	const town = a.town || a.city || a.municipality || '';
	const district = a.state_district || a.county || a.district || '';
	const division = a.state || '';
	const parts = uniqueParts([name, locality, town, district, division]);
	if (parts.length === 0) {
		const fallback = uniqueParts(String(item.display_name || '').split(','));
		if (fallback.length === 0) return null;
		parts.push(...fallback.slice(0, 3));
	}
	const title = parts[0];
	const subtitle = parts.slice(1, 4).join(', ');
	const area = uniqueParts([locality, town, district])[0] || title;
	return { title, subtitle, address: parts.slice(0, 4).join(', '), area, lat, lng };
}

/** Formats a Photon (komoot) GeoJSON feature into a short, readable place. */
function formatPhoton(f: any): PlaceSuggestion | null {
	const c = f?.geometry?.coordinates;
	if (!Array.isArray(c) || c.length < 2) return null;
	const [lng, lat] = c;
	const p = f.properties || {};
	const cc = p.countrycode ? String(p.countrycode).toUpperCase() : '';
	if (cc && cc !== 'BD' && cc !== 'GB' && cc !== 'US') return null;
	const streetLine = p.street ? (p.housenumber ? `${p.housenumber} ${p.street}` : p.street) : '';
	const parts = uniqueParts([p.name || streetLine, p.locality, p.district, p.city, p.county, p.state]);
	if (parts.length === 0) return null;
	const title = parts[0];
	const subtitle = parts.slice(1, 4).join(', ');
	const area = uniqueParts([p.locality, p.district, p.city, p.county])[0] || title;
	return { title, subtitle, address: parts.slice(0, 4).join(', '), area, lat, lng };
}

class LocationStore {
	lat = $state<number>(initialCenter().lat);
	lng = $state<number>(initialCenter().lng);
	address = $state<string>(initialCenter().name);
	areaName = $state<string>(initialCenter().name);
	/** ISO 3166-1 alpha-2 country code detected from the delivery location. */
	countryCode = $state<string>('BD');
	/** Country name detected from the delivery location. */
	countryName = $state<string>('Bangladesh');
	isLocating = $state<boolean>(false);
	/** True once a real place is known (GPS or chosen by the customer). */
	locationDetected = $state<boolean>(false);
	/** True when the customer picked the place themselves; GPS then never overrides it. */
	manuallySelected = $state<boolean>(false);
	watchId: number | null = null;
	savedAddresses = $state<SavedAddress[]>([]);
	/** Bumped on every manual choice so a GPS answer that arrives later is ignored. */
	private locateGeneration = 0;

	constructor() {
		if (typeof window === 'undefined') return;
		try {
			const saved = localStorage.getItem(STORAGE_KEY);
			if (!saved) return;
			const data = JSON.parse(saved);
			if (typeof data.lat === 'number' && typeof data.lng === 'number') {
				this.lat = data.lat;
				this.lng = data.lng;
				this.locationDetected = true;
			}
			if (data.address) this.address = data.address;
			if (data.areaName) this.areaName = data.areaName;
			if (data.countryCode) {
				this.countryCode = data.countryCode;
				country.syncFromLocation(data.countryCode);
			}
			if (data.countryName) this.countryName = data.countryName;
			this.manuallySelected = data.manual === true;
			if (Array.isArray(data.savedAddresses)) {
				this.savedAddresses = data.savedAddresses.filter(
					(a: SavedAddress) => a && !LEGACY_DEMO_ADDRESS_IDS.has(a.id)
				);
			}
		} catch (e) {
			console.error('Failed to load saved location:', e);
		}
	}

	private persist() {
		if (typeof window === 'undefined') return;
		try {
			localStorage.setItem(
				STORAGE_KEY,
				JSON.stringify({
					lat: this.lat,
					lng: this.lng,
					address: this.address,
					areaName: this.areaName,
					countryCode: this.countryCode,
					countryName: this.countryName,
					manual: this.manuallySelected,
					savedAddresses: this.savedAddresses.filter((a) => !a.id.startsWith('srv_'))
				})
			);
		} catch (e) {
			console.error('Failed to persist location:', e);
		}
	}

	/**
	 * Sets the delivery location. `manual` (default true) marks a place the customer chose:
	 * it stops any GPS lookup in flight so that lookup cannot overwrite the choice.
	 */
	setLocation(address: string, lat: number, lng: number, areaName?: string, manual = true, countryCode?: string, countryName?: string) {
		if (manual) {
			this.locateGeneration++;
			this.stopWatching();
			this.isLocating = false;
		}
		this.address = (address || '').trim() || `${lat.toFixed(4)}, ${lng.toFixed(4)}`;
		this.lat = lat;
		this.lng = lng;
		this.areaName = (areaName || this.extractAreaFromAddress(this.address)).trim();
		if (countryCode) {
			this.countryCode = countryCode;
			country.syncFromLocation(countryCode);
		}
		if (countryName) this.countryName = countryName;
		this.locationDetected = true;
		this.manuallySelected = manual;
		this.persist();
	}

	addSavedAddress(addr: Omit<SavedAddress, 'id'>) {
		const newAddr: SavedAddress = { ...addr, id: 'addr_' + Date.now() };
		this.savedAddresses = [newAddr, ...this.savedAddresses];
		this.persist();
		return newAddr;
	}

	deleteSavedAddress(id: string) {
		this.savedAddresses = this.savedAddresses.filter((a) => a.id !== id);
		this.persist();
	}

	/** Loads the signed-in customer's saved addresses from the server (merged with local ones). */
	async loadServerAddresses(): Promise<void> {
		try {
			const res = await api.get<any[]>('/auth/addresses');
			if (!res?.success || !Array.isArray(res.data)) return;
			const server: SavedAddress[] = res.data
				.filter((a) => a?.location && (a.location.lat || a.location.lng))
				.map((a) => ({
					id: 'srv_' + a.id,
					label: a.label || 'Other',
					address: a.full_address,
					areaName: a.area || a.city || this.extractAreaFromAddress(a.full_address),
					lat: a.location.lat,
					lng: a.location.lng,
					details: [a.floor_unit, a.building_name, a.landmark].filter(Boolean).join(', ') || undefined
				}));
			const local = this.savedAddresses.filter((a) => !a.id.startsWith('srv_'));
			this.savedAddresses = [...server, ...local];
		} catch {
			// Not signed in or offline: keep whatever is stored locally.
		}
	}

	extractAreaFromAddress(fullAddr: string): string {
		if (!fullAddr) return '';
		const parts = uniqueParts(fullAddr.split(','));
		for (const part of parts) {
			// Skip house/road numbers like "House 12" or "R7".
			if (/^[A-Za-z]?\d+[A-Za-z]?$/.test(part) || /^(house|road|plot|flat|holding)\b/i.test(part)) continue;
			return part;
		}
		return parts[0] || fullAddr.slice(0, 24);
	}

	stopWatching() {
		if (this.watchId !== null && typeof navigator !== 'undefined' && navigator.geolocation) {
			navigator.geolocation.clearWatch(this.watchId);
		}
		this.watchId = null;
	}

	/**
	 * Finds the device location. Results are only applied while no manual choice has been made
	 * since the lookup started. Pass `apply: false` to only receive the result (e.g. to move a map).
	 */
	startAutoLocation(
		onResolved?: (res: { address: string; area: string; lat: number; lng: number; countryCode?: string; countryName?: string }) => void,
		onError?: (err: GeolocationPositionError) => void,
		opts: { apply?: boolean } = {}
	) {
		const apply = opts.apply !== false;
		if (typeof window === 'undefined' || !navigator.geolocation) {
			if (onError) onError({ code: 2, message: 'Geolocation not supported' } as GeolocationPositionError);
			return;
		}

		const generation = ++this.locateGeneration;
		this.isLocating = true;
		let bestAccuracy = Number.POSITIVE_INFINITY;
		let resolvedOnce = false;

		const handleSuccess = async (pos: GeolocationPosition) => {
			if (generation !== this.locateGeneration) return; // a newer lookup or a manual choice won
			const { latitude, longitude, accuracy } = pos.coords;
			if (accuracy > bestAccuracy) return;
			bestAccuracy = accuracy;
			const res = await this.reverseGeocode(latitude, longitude);
			if (generation !== this.locateGeneration) return;
			this.isLocating = false;
			if (apply) this.setLocation(res.address, latitude, longitude, res.area, false, res.countryCode, res.countryName);
			resolvedOnce = true;
			onResolved?.({ address: res.address, area: res.area, lat: latitude, lng: longitude, countryCode: res.countryCode, countryName: res.countryName });
			if (accuracy < 100) this.stopWatching();
		};

		const handleError = (err: GeolocationPositionError) => {
			if (generation !== this.locateGeneration || resolvedOnce) return;
			this.isLocating = false;
			console.warn('Geolocation error:', err.message);
			onError?.(err);
		};

		navigator.geolocation.getCurrentPosition(
			handleSuccess,
			() => {
				// High accuracy failed or timed out: try the network/Wi-Fi position.
				navigator.geolocation.getCurrentPosition(handleSuccess, handleError, {
					enableHighAccuracy: false,
					timeout: 10000,
					maximumAge: 60000
				});
			},
			{ enableHighAccuracy: true, timeout: 8000, maximumAge: 0 }
		);

		try {
			this.stopWatching();
			this.watchId = navigator.geolocation.watchPosition(handleSuccess, () => {}, {
				enableHighAccuracy: true,
				timeout: 15000,
				maximumAge: 0
			});
			setTimeout(() => {
				if (generation === this.locateGeneration) this.stopWatching();
			}, 15000);
		} catch (e) {
			console.warn('WatchPosition not supported:', e);
		}
	}

	/** Detects the live location only when the customer has not chosen a place themselves. */
	async detectLiveLocation(force = false): Promise<boolean> {
		if (typeof window === 'undefined' || !navigator.geolocation) return false;
		if (this.manuallySelected && !force) return false;
		return new Promise((resolve) => {
			this.startAutoLocation(
				() => resolve(true),
				() => resolve(false)
			);
			setTimeout(() => resolve(this.locationDetected), 10000);
		});
	}

	/** Turns coordinates into a short address. Never guesses: on failure it returns the coordinates. */
	async reverseGeocode(lat: number, lng: number): Promise<{ address: string; area: string; countryCode?: string; countryName?: string }> {
		const lang = typeof document !== 'undefined' && document.documentElement.lang === 'bn' ? 'bn,en;q=0.8' : 'en,bn;q=0.8';
		try {
			const res = await fetch(
				`https://nominatim.openstreetmap.org/reverse?format=json&lat=${lat}&lon=${lng}&zoom=18&addressdetails=1`,
				{ headers: { 'Accept-Language': lang } }
			);
			if (res.ok) {
				const data = await res.json();
				const place = data && !data.error ? formatNominatim({ ...data, name: '' }) : null;
				if (place) {
					const road = data.address?.road;
					const address = uniqueParts([road, ...place.address.split(',')]).slice(0, 4).join(', ');
					const cc = (data.address?.country_code || '').toUpperCase() || undefined;
					const cn = data.address?.country || undefined;
					return { address, area: place.area, countryCode: cc, countryName: cn };
				}
			}
		} catch (err) {
			console.warn('Reverse geocode failed', err);
		}
		const coords = `${lat.toFixed(5)}, ${lng.toFixed(5)}`;
		return { address: coords, area: coords, countryCode: undefined, countryName: undefined };
	}

	/**
	 * Searches places worldwide. Uses Photon (good with partial and short names, e.g. "dom")
	 * and Nominatim (good with full names and Bangla) together and merges the results.
	 * No country filter: when the user's location is known, results are soft-biased toward it
	 * (like Google/Uber's "near me" ranking) instead of being restricted to one country, so a
	 * place in any country can still be found and ambiguous same-named places resolve toward
	 * wherever the user actually is.
	 */
	async searchPlaces(query: string, opts: { bangla?: boolean; signal?: AbortSignal } = {}): Promise<PlaceSuggestion[]> {
		const q = query.trim();
		if (q.length < 2) return [];
		const near = this.locationDetected ? `&lat=${this.lat}&lon=${this.lng}` : '';
		// Wide (~5 degree) soft bounding box centered on the user, only when we actually know
		// where they are — otherwise omit it entirely so results aren't biased toward anywhere.
		// Use a soft bounding box when we know the user's location; otherwise search globally
		const biasBbox = this.locationDetected
			? `&bbox=${this.lng - 5},${this.lat - 5},${this.lng + 5},${this.lat + 5}`
			: '';
		const photonUrl = `https://photon.komoot.io/api/?q=${encodeURIComponent(q)}&limit=8${biasBbox}${near}`;
		const nominatimViewbox = this.locationDetected
			? `&viewbox=${this.lng - 5},${this.lat + 5},${this.lng + 5},${this.lat - 5}&bounded=0`
			: '';
		// No countrycodes restriction — global search for UK/US/BD support
		const nominatimUrl =
			`https://nominatim.openstreetmap.org/search?format=json&addressdetails=1&limit=8&dedupe=1` +
			`&q=${encodeURIComponent(q)}${nominatimViewbox}`;

		const [photon, nominatim] = await Promise.allSettled([
			fetch(photonUrl, { signal: opts.signal }).then((r) => (r.ok ? r.json() : null)),
			fetch(nominatimUrl, {
				signal: opts.signal,
				headers: { 'Accept-Language': opts.bangla ? 'bn,en;q=0.8' : 'en,bn;q=0.8' }
			}).then((r) => (r.ok ? r.json() : null))
		]);

		const results: PlaceSuggestion[] = [];
		if (nominatim.status === 'fulfilled' && Array.isArray(nominatim.value)) {
			for (const item of nominatim.value) {
				const p = formatNominatim(item);
				if (p) results.push(p);
			}
		}
		if (photon.status === 'fulfilled' && Array.isArray(photon.value?.features)) {
			for (const f of photon.value.features) {
				const p = formatPhoton(f);
				if (p) results.push(p);
			}
		}
		if (photon.status === 'rejected' && nominatim.status === 'rejected') {
			throw new Error('place search unavailable');
		}

		// Drop near-duplicates (same name within ~300 m) while allowing global (BD/UK/US) places.
		const unique: PlaceSuggestion[] = [];
		for (const r of results) {
			if (!Number.isFinite(r.lat) || !Number.isFinite(r.lng) || (r.lat === 0 && r.lng === 0)) continue;
			const dup = unique.some(
				(u) =>
					u.title.toLowerCase() === r.title.toLowerCase() &&
					Math.abs(u.lat - r.lat) < 0.003 &&
					Math.abs(u.lng - r.lng) < 0.003
			);
			if (!dup) unique.push(r);
		}
		return unique.slice(0, 8);
	}
}

export const userLocation = new LocationStore();

/** @deprecated Service areas are no longer hardcoded; kept so older imports still compile. */
export interface HubLocation {
	name: string;
	lat: number;
	lng: number;
}
/** @deprecated Always empty: places come from search or GPS. */
export const POPULAR_HUBS: HubLocation[] = [];
/** @deprecated Always empty. */
export const DHAKA_HUBS = POPULAR_HUBS;
