import { browser } from '$app/env';
import { api } from '$lib/api';
import { t } from '$lib/i18n/index.svelte.js';
import { country } from '$lib/stores/country.svelte';
import { getMapDefaults } from '$lib/utils/formatters';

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

export interface RecentAddress {
	address: string;
	areaName: string;
	lat: number;
	lng: number;
	countryCode?: string;
	countryName?: string;
	usedAt: number;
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
	postcode?: string;
	city?: string;
	suburb?: string;
	countryCode?: string;
}

/** Map centre used only until the customer picks a place or allows GPS: the active country's own default_lat/default_lng, never a hardcoded city. */
function centerForCountry(code?: string): { lat: number; lng: number; name: string; code: string; countryName: string } {
	const cfg = code ? country.countries.find((c) => c.code === code) : undefined;
	const active = cfg ?? country.current;
	const { lat, lng } = getMapDefaults(active);
	return { lat, lng, name: active.name, code: active.code, countryName: active.name };
}
const BARE_COUNTRY_NAMES = new Set([
	'bangladesh',
	'united kingdom',
	'uk',
	'great britain',
	'united states',
	'united states of america',
	'usa'
]);
function isBareCountryName(name: string | undefined | null): boolean {
	return !!name && BARE_COUNTRY_NAMES.has(name.trim().toLowerCase());
}
/**
 * Initial map centre before any real place or GPS fix is known. Country/locale/timezone
 * guessing itself lives only in `country.svelte.ts` (`guessCountryCode`); here we just read
 * whichever country that guess (or a saved `kazi_country` choice) already resolved to and
 * take its `default_lat`/`default_lng` — never a separately duplicated city list.
 */
function initialCenter(): { lat: number; lng: number; name: string; code: string; countryName: string } {
	try {
		if (browser) {
			const saved = localStorage.getItem('kazi_country');
			if (saved) return centerForCountry(saved);
		}
	} catch {}
	return centerForCountry();
}

const UK_POSTCODE_PATTERN = /^[A-Z]{1,2}\d[A-Z\d]?\s*\d?[A-Z]{0,2}$/i;

interface PostcodeApiResult {
	postcode: string;
	lat: number;
	lng: number;
	district?: string;
	town?: string;
	county?: string;
}

/** Queries the offline-first GET /geo/postcode/search backend route and formats hits
 *  as PlaceSuggestions. Never throws -- a failed/empty lookup just yields no results,
 *  leaving the worldwide Photon/Nominatim search as the only source. */
async function searchUKPostcodes(query: string): Promise<PlaceSuggestion[]> {
	try {
		const res = await api.get<PostcodeApiResult[]>(
			`/geo/postcode/search?q=${encodeURIComponent(query)}`
		);
		const rows = res.data ?? [];
		return rows.map((row) => {
			const locality = [row.town, row.district, row.county].filter(Boolean).join(', ');
			return {
				title: row.postcode,
				subtitle: locality,
				address: locality ? `${row.postcode}, ${locality}` : row.postcode,
				area: row.town || row.district || row.postcode,
				lat: row.lat,
				lng: row.lng,
				countryCode: 'GB'
			};
		});
	} catch {
		return [];
	}
}

const STORAGE_KEY = 'kazi_user_location';
const RECENT_STORAGE_KEY = 'kazi_recent_addresses';
const MAX_RECENT_ADDRESSES = 5;
// Ids of the demo addresses older builds put in every browser; removed on load.
const LEGACY_DEMO_ADDRESS_IDS = new Set(['home-1', 'work-1']);

function isCoordinatePlaceholder(addr: string): boolean {
	return /^\s*-?\d+(?:\.\d+)?\s*,\s*-?\d+(?:\.\d+)?\s*$/.test(addr);
}

function extractLeadingPropertyNumber(query: string): { prefix: string; rest: string; useComma: boolean } | null {
	const trimmed = query.trim();
	const labeled = trimmed.match(
		/^((?:house|flat|apt|apartment|unit|plot|holding)\s*#?\s*\d+[A-Za-z]?(?:\s*,\s*(?:road|rd)\s*#?\s*\d+[A-Za-z]?)?)[,\s]+(.+)$/i
	);
	if (labeled) {
		return { prefix: labeled[1].trim(), rest: labeled[2].trim(), useComma: true };
	}
	const numbered = trimmed.match(/^(\d+[A-Za-z]?(?:-\d+[A-Za-z]?)?)\s+(.+)$/);
	if (numbered) {
		return { prefix: numbered[1].trim(), rest: numbered[2].trim(), useComma: false };
	}
	return null;
}

function uniqueParts(parts: Array<string | undefined | null>): string[] {
	const out: string[] = [];
	const seen = new Set<string>();
	for (const raw of parts) {
		if (!raw) continue;
		let p = String(raw).trim();
		if (p.includes('|')) p = p.split('|')[0].trim();
		// Drop "Division", "District", "Upazila" suffixes for a cleaner line.
		p = p.replace(/\s+(Division|District|Upazila|Sadar Upazila|City Corporation)$/i, '').trim();
		// Skip bare 4-digit BD postcodes and bare country names, while preserving UK/US postcodes (e.g. E1 6AN, SW1A 1AA, 10001).
		if (!p || /^\d{4}$/.test(p) || isBareCountryName(p)) continue;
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
	const houseNumber = a.house_number ? String(a.house_number).trim() : '';
	const road = (a.road || a.pedestrian || a.residential || '').trim();
	const streetLine = houseNumber && road ? `${houseNumber} ${road}` : road || houseNumber;
	const rawPoi = (item.name || a.amenity || a.shop || a.building || '').trim();
	const poiName =
		rawPoi &&
		rawPoi.toLowerCase() !== road.toLowerCase() &&
		rawPoi.toLowerCase() !== houseNumber.toLowerCase() &&
		rawPoi.toLowerCase() !== streetLine.toLowerCase()
			? rawPoi
			: '';
	const locality =
		a.neighbourhood || a.quarter || a.suburb || a.city_district || a.hamlet || a.village || '';
	const town = a.town || a.city || a.municipality || '';
	const district = a.state_district || a.county || a.district || '';
	const division = a.state || '';
	const postcode = a.postcode ? String(a.postcode).trim() : '';
	const parts = uniqueParts([poiName, streetLine, locality, town, postcode, district, division]);
	if (parts.length === 0) {
		const fallback = uniqueParts(String(item.display_name || '').split(','));
		if (fallback.length === 0) return null;
		parts.push(...fallback.slice(0, 3));
	}
	const title = parts[0];
	const subtitle = parts.slice(1, 4).join(', ');
	const area = uniqueParts([locality, town, district])[0] || title;
	const cc = (a.country_code || '').toUpperCase() || undefined;
	return { title, subtitle, address: parts.slice(0, 4).join(', '), area, lat, lng, countryCode: cc };
}

/** Formats a Photon (komoot) GeoJSON feature into a short, readable place. */
function formatPhoton(f: any): PlaceSuggestion | null {
	const c = f?.geometry?.coordinates;
	if (!Array.isArray(c) || c.length < 2) return null;
	const [lng, lat] = c;
	const p = f.properties || {};
	const cc = p.countrycode ? String(p.countrycode).toUpperCase() : '';
	const streetLine = p.street
		? p.housenumber
			? `${p.housenumber} ${p.street}`
			: p.street
		: p.housenumber
			? String(p.housenumber)
			: '';
	const parts = uniqueParts([p.name, streetLine, p.locality, p.district, p.city, p.postcode, p.county, p.state]);
	if (parts.length === 0) return null;
	const title = parts[0];
	const subtitle = parts.slice(1, 4).join(', ');
	const area = uniqueParts([p.locality, p.district, p.city, p.county])[0] || title;
	return { title, subtitle, address: parts.slice(0, 4).join(', '), area, lat, lng, countryCode: cc || undefined };
}

class LocationStore {
	private bootCenter = initialCenter();
	lat = $state<number>(this.bootCenter.lat);
	lng = $state<number>(this.bootCenter.lng);
	address = $state<string>(this.bootCenter.name);
	areaName = $state<string>(this.bootCenter.name);
	/** ISO 3166-1 alpha-2 country code detected from the delivery location. */
	countryCode = $state<string>(this.bootCenter.code);
	/** Country name detected from the delivery location. */
	countryName = $state<string>(this.bootCenter.countryName);
	/** Zone the current lat/lng resolved to server-side (via `GeoContextMiddleware`), if any. */
	zoneId = $state<string | null>(null);
	/** Display name of the resolved zone (e.g. "Gulshan", "Camden"), from GET /geo/resolve. */
	zoneName = $state<string>('');
	/**
	 * Whether the current lat/lng is inside an active, serviceable zone. `null` means "not yet
	 * checked" (initial load, before the first GET /geo/resolve call returns) -- callers must
	 * treat `null` as "unknown", never as `false`, so the Home screen never flashes the
	 * out-of-zone empty state before a real check has happened.
	 */
	isServiceable = $state<boolean | null>(null);
	/** The active country's backend id (derives from the country store; empty until it's loaded). */
	countryId = $derived(country.countryId);
	/** Bumped on every resolve call so a stale in-flight response can never overwrite a newer one. */
	private resolveGeneration = 0;
	isLocating = $state<boolean>(false);
	/** True once a real place is known (GPS or chosen by the customer). */
	locationDetected = $state<boolean>(false);
	/** True when the customer picked the place themselves; GPS then never overrides it. */
	manuallySelected = $state<boolean>(false);
	watchId: number | null = null;
	savedAddresses = $state<SavedAddress[]>([]);
	recentAddresses = $state<RecentAddress[]>([]);
	/** Bumped on every manual choice so a GPS answer that arrives later is ignored. */
	private locateGeneration = 0;

	constructor() {
		if (!browser) return;
		country.onChange((code, explicit) => this.syncFromCountry(code, explicit));
		try {
			const rawRecent = localStorage.getItem(RECENT_STORAGE_KEY);
			if (rawRecent) {
				const parsed = JSON.parse(rawRecent);
				if (Array.isArray(parsed)) {
					this.recentAddresses = parsed
						.filter((r: RecentAddress) => r && typeof r.address === 'string' && Number.isFinite(r.lat) && Number.isFinite(r.lng))
						.slice(0, MAX_RECENT_ADDRESSES);
				}
			}
		} catch {}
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
				this.countryCode = String(data.countryCode).toUpperCase();
			}
			if (data.countryName) this.countryName = data.countryName;
			if (typeof data.zoneId === 'string') this.zoneId = data.zoneId;
			this.manuallySelected = data.manual === true;
			if (isBareCountryName(this.areaName)) {
				const fallbackCenter = this.countryCode ? centerForCountry(this.countryCode) : this.bootCenter;
				this.areaName = fallbackCenter.name;
				if (isBareCountryName(this.address)) this.address = fallbackCenter.name;
			}
			if (this.manuallySelected && this.countryCode) {
				country.syncFromLocation(this.countryCode);
			}
			if (Array.isArray(data.savedAddresses)) {
				this.savedAddresses = data.savedAddresses.filter(
					(a: SavedAddress) => a && !LEGACY_DEMO_ADDRESS_IDS.has(a.id)
				);
			}
		} catch (e) {
			console.error('Failed to load saved location:', e);
		}
	}

	/**
	 * Keeps the delivery location aligned when the active country changes via IP detection or
	 * the country switcher. Always resets `lat`/`lng` (to the new country's own default centre)
	 * and `zoneId` on a genuine switch, so a stale old-country coordinate or zone is never sent
	 * as the new country's `X-Lat`/`X-Lng`/`X-Zone-ID`.
	 */
	syncFromCountry(code: string, explicit = false) {
		if (!country.countries.some((c) => c.code === code)) return;
		const center = centerForCountry(code);
		if (explicit) {
			if (this.countryCode === code && this.locationDetected && !isBareCountryName(this.areaName)) {
				this.manuallySelected = true;
				this.persist();
				void this.resolveServiceability(this.lat, this.lng);
				return;
			}
		} else {
			// Auto-detected country on boot: override only if the user hasn't manually pinned a real street/area,
			// or if the stored areaName was just a bare country name (e.g. "United Kingdom").
			if (this.manuallySelected && this.locationDetected && !isBareCountryName(this.areaName)) {
				if (this.countryCode && this.countryCode !== code) {
					country.syncFromLocation(this.countryCode);
				}
				return;
			}
			if (this.countryCode === code && !isBareCountryName(this.areaName)) return;
		}
		this.locateGeneration++;
		this.stopWatching();
		this.isLocating = false;
		this.lat = center.lat;
		this.lng = center.lng;
		this.address = center.name;
		this.areaName = center.name;
		this.countryCode = center.code;
		this.countryName = center.countryName;
		this.zoneId = null;
		this.zoneName = '';
		this.isServiceable = null;
		this.locationDetected = false;
		// When the user explicitly switched country in the Country Switcher, lock manuallySelected = true
		// so background GPS detection never overwrites their chosen country's coordinates.
		this.manuallySelected = explicit;
		this.persist();
		void this.resolveServiceability(center.lat, center.lng);
	}

	private persist() {
		if (!browser) return;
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
					zoneId: this.zoneId,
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
		const normalizedCc = countryCode ? countryCode.toUpperCase() : undefined;
		let nextArea = (areaName || this.extractAreaFromAddress(this.address)).trim();
		if (isBareCountryName(nextArea)) {
			nextArea =
				this.extractAreaFromAddress(this.address) ||
				(normalizedCc && country.countries.some((c) => c.code === normalizedCc) ? centerForCountry(normalizedCc).name : '') ||
				nextArea;
		}
		this.areaName = nextArea;
		if (normalizedCc) {
			this.countryCode = normalizedCc;
			country.syncFromLocation(normalizedCc);
		}
		if (countryName) this.countryName = countryName;
		this.locationDetected = true;
		this.manuallySelected = manual;
		if (
			this.address &&
			!isCoordinatePlaceholder(this.address) &&
			!isBareCountryName(this.address) &&
			Number.isFinite(lat) &&
			Number.isFinite(lng)
		) {
			this.addRecentAddress({
				address: this.address,
				areaName: this.areaName,
				lat,
				lng,
				countryCode: this.countryCode,
				countryName: this.countryName
			});
		}
		this.persist();
		this.resolveServiceability(lat, lng);
	}

	/**
	 * Calls GET /geo/resolve for the given coordinate and updates `isServiceable`, `zoneId`,
	 * `zoneName` from the result -- and, when serviceable, trusts the resolved country over
	 * whatever a reverse-geocoded address string guessed, since this is the one source that
	 * actually checked against a real drawn zone boundary. Never falls back to showing another
	 * country's stores: `serviceable: false` clears `zoneId` and leaves `isServiceable` false,
	 * full stop.
	 */
	async resolveServiceability(lat: number = this.lat, lng: number = this.lng): Promise<void> {
		if (!Number.isFinite(lat) || !Number.isFinite(lng)) return;
		const gen = ++this.resolveGeneration;
		try {
			const res = await api.get<{
				serviceable: boolean;
				country?: { code: string; name: string };
				zone?: { id: string; name: string };
			}>(`/geo/resolve?lat=${lat}&lng=${lng}`);
			if (gen !== this.resolveGeneration) return; // a newer coordinate superseded this call
			if (!res?.success || !res.data) return;
			if (res.data.serviceable && res.data.zone) {
				this.isServiceable = true;
				this.zoneId = res.data.zone.id;
				this.zoneName = res.data.zone.name;
				if (res.data.country?.code && res.data.country.code !== this.countryCode) {
					this.countryCode = res.data.country.code;
					this.countryName = res.data.country.name || this.countryName;
					country.syncFromLocation(res.data.country.code);
				}
			} else {
				this.isServiceable = false;
				this.zoneId = null;
				this.zoneName = '';
			}
			this.persist();
		} catch {
			// Network hiccup: leave isServiceable as it was (null on first load, or the last known
			// value) rather than flipping to false on a transient error.
		}
	}

	private persistRecent() {
		if (!browser) return;
		try {
			localStorage.setItem(RECENT_STORAGE_KEY, JSON.stringify(this.recentAddresses.slice(0, MAX_RECENT_ADDRESSES)));
		} catch (e) {
			console.error('Failed to persist recent addresses:', e);
		}
	}

	addRecentAddress(entry: Omit<RecentAddress, 'usedAt'>) {
		const cleanAddr = (entry.address || '').trim();
		if (!cleanAddr || isCoordinatePlaceholder(cleanAddr) || isBareCountryName(cleanAddr)) return;
		const norm = cleanAddr.toLowerCase();
		const filtered = this.recentAddresses.filter(
			(r) =>
				r.address.toLowerCase() !== norm &&
				!(Math.abs(r.lat - entry.lat) < 0.0004 && Math.abs(r.lng - entry.lng) < 0.0004)
		);
		this.recentAddresses = [{ ...entry, address: cleanAddr, usedAt: Date.now() }, ...filtered].slice(0, MAX_RECENT_ADDRESSES);
		this.persistRecent();
	}

	clearRecentAddresses() {
		this.recentAddresses = [];
		this.persistRecent();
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
		opts: { apply?: boolean; respectSelectedCountry?: boolean } = {}
	) {
		const apply = opts.apply !== false;
		const respectSelectedCountry = opts.respectSelectedCountry === true;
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
			// Never overwrite an explicitly selected country with GPS coordinates from a different country.
			if (
				apply &&
				respectSelectedCountry &&
				country.userSelected &&
				res.countryCode &&
				country.code &&
				res.countryCode.toUpperCase() !== country.code.toUpperCase()
			) {
				this.stopWatching();
				onError?.({ code: 1, message: 'GPS country differs from selected country' } as GeolocationPositionError);
				return;
			}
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
				() => resolve(false),
				{ apply: true, respectSelectedCountry: !force }
			);
			setTimeout(() => resolve(this.locationDetected), 10000);
		});
	}

	/** Turns coordinates into a short address. Never guesses: on failure it returns the coordinates. */
	async reverseGeocode(lat: number, lng: number): Promise<{ address: string; area: string; countryCode?: string; countryName?: string }> {
		const lang = typeof document !== 'undefined' && document.documentElement.lang === 'bn' ? 'bn,en;q=0.8' : 'en,bn;q=0.8';
		try {
			const res = await fetch(
				`https://nominatim.openstreetmap.org/reverse?format=jsonv2&lat=${lat}&lon=${lng}&zoom=18&addressdetails=1`,
				{ headers: { 'Accept-Language': lang } }
			);
			if (res.ok) {
				const data = await res.json();
				const place = data && !data.error ? formatNominatim({ ...data, name: '' }) : null;
				if (place) {
					const houseNumber = data.address?.house_number ? String(data.address.house_number).trim() : '';
					const road = (data.address?.road || data.address?.pedestrian || data.address?.residential || '').trim();
					const streetLine = houseNumber && road ? `${houseNumber} ${road}` : road || houseNumber;
					const address = uniqueParts([streetLine, ...place.address.split(',')]).slice(0, 4).join(', ');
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
	async searchPlaces(query: string, opts: { bangla?: boolean; signal?: AbortSignal; countryCode?: string } = {}): Promise<PlaceSuggestion[]> {
		const q = query.trim();
		if (q.length < 2) return [];

		const params = new URLSearchParams({ q });
		const looksLikeUK =
			/\b[A-Z]{1,2}\d[A-Z\d]?\s*\d[A-Z]{2}\b/i.test(q) ||
			UK_POSTCODE_PATTERN.test(q);
		const explicitCC = (opts.countryCode || '').trim().toUpperCase();
		if (looksLikeUK) {
			params.set('country', 'GB');
		} else if (explicitCC && explicitCC !== 'ALL') {
			params.set('country', explicitCC);
		} else if (country.code && country.code !== 'ALL') {
			params.set('country', country.code);
		}
		if (this.locationDetected && Number.isFinite(this.lat) && Number.isFinite(this.lng)) {
			params.set('lat', String(this.lat));
			params.set('lng', String(this.lng));
		}
		if (opts.bangla) {
			params.set('lang', 'bn,en;q=0.8');
		}

		const httpRes = await fetch(`/api/v1/logistics/geocode?${params.toString()}`, {
			signal: opts.signal,
			headers: { Accept: 'application/json' }
		});
		if (!httpRes.ok) {
			throw new Error('place search unavailable');
		}
		const payload = (await httpRes.json()) as {
			data?: Array<{
				display_name?: string;
				house_number?: string;
				road?: string;
				suburb?: string;
				city?: string;
				postcode?: string;
				country_code?: string;
				lat?: number;
				lng?: number;
			}>;
		};
		const rows = Array.isArray(payload.data) ? payload.data : [];

		let results: PlaceSuggestion[] = rows
			.filter((r) => r && Number.isFinite(Number(r.lat)) && Number.isFinite(Number(r.lng)) && (Number(r.lat) !== 0 || Number(r.lng) !== 0))
			.map((r) => {
				const display = String(r.display_name || '').trim();
				const street = [r.house_number, r.road].filter(Boolean).join(' ').trim();
				const splitParts = display.split(',').map((s) => s.trim()).filter(Boolean);
				const title = street || splitParts[0] || display;
				const subParts = [r.suburb, r.city, r.postcode].filter(Boolean);
				const subtitle =
					subParts.length > 0
						? subParts.join(', ')
						: splitParts.slice(1).join(', ');
				const area = String(r.suburb || r.city || splitParts[0] || '').trim();
				return {
					title,
					subtitle,
					address: display || [title, subtitle].filter(Boolean).join(', '),
					area,
					lat: Number(r.lat),
					lng: Number(r.lng),
					postcode: r.postcode ? String(r.postcode).trim().toUpperCase() : undefined,
					city: r.city ? String(r.city).trim() : undefined,
					suburb: r.suburb ? String(r.suburb).trim() : undefined,
					countryCode: r.country_code ? String(r.country_code).toUpperCase() : undefined
				};
			});

		// Drop near-duplicates (same name within ~300 m) while allowing global places.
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

	/**
	 * Geo headers the `ApiClient` attaches to every request (see `$lib/api`'s
	 * `setGeoHeaderProvider`), mirroring the backend's `GeoContextMiddleware` priority:
	 * country id/code first, then zone, then raw coordinates. Empty/unknown values are
	 * omitted entirely rather than sent as blank headers.
	 */
	getGeoHeaders(): Record<string, string> {
		const headers: Record<string, string> = {};
		// Super-admin-only "All Countries" view (AdminCountrySwitcher): skip the
		// normal country headers entirely and send the sentinel GeoContextMiddleware
		// treats as a cross-country request. Harmless for any other role — the
		// backend silently falls back to normal resolution for non-super_admin.
		if (country.isGlobalView) {
			headers['X-Country-ID'] = 'all';
			return headers;
		}
		if (this.countryId) headers['X-Country-ID'] = this.countryId;
		if (country.code) headers['X-Country-Code'] = country.code;
		if (this.zoneId) headers['X-Zone-ID'] = this.zoneId;
		if (Number.isFinite(this.lat) && Number.isFinite(this.lng)) {
			headers['X-Lat'] = String(this.lat);
			headers['X-Lng'] = String(this.lng);
		}
		return headers;
	}
}

export const userLocation = new LocationStore();

/** Lightweight standalone export, per the shared geo-header contract; delegates to the store. */
export function getGeoHeaders(): Record<string, string> {
	return userLocation.getGeoHeaders();
}

// Registered once, here (not in api.ts), so api.ts never has to import the stores directly —
// avoids a circular import between api.ts <-> country.svelte.ts <-> location.svelte.ts.
if (browser) {
	api.setGeoHeaderProvider(() => userLocation.getGeoHeaders());
}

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
