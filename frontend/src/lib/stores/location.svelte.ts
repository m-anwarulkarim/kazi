export interface SavedAddress {
	id: string;
	label: 'Home' | 'Work' | 'Other' | string;
	address: string;
	areaName: string;
	lat: number;
	lng: number;
	details?: string;
	icon?: string;
}

export interface HubLocation {
	name: string;
	lat: number;
	lng: number;
}

export const POPULAR_HUBS: HubLocation[] = [
	{ name: 'Domar (Nilphamari)', lat: 26.1044, lng: 88.8354 },
	{ name: 'Nilphamari Sadar', lat: 25.9318, lng: 88.8475 },
	{ name: 'Debiganj', lat: 26.1214, lng: 88.7591 },
	{ name: 'Saidpur', lat: 25.7787, lng: 88.8974 },
	{ name: 'Rangpur', lat: 25.7439, lng: 89.2752 },
	{ name: 'Dhanmondi', lat: 23.7461, lng: 90.3742 },
	{ name: 'Banani & Gulshan', lat: 23.7942, lng: 90.4045 },
	{ name: 'Mirpur', lat: 23.8041, lng: 90.3654 },
	{ name: 'Uttara', lat: 23.8759, lng: 90.3795 },
	{ name: 'Old Dhaka', lat: 23.7104, lng: 90.4074 }
];

export const DHAKA_HUBS = POPULAR_HUBS;

const BN_TO_EN_AREA: Record<string, string> = {
	'ডোমার': 'Domar',
	'ডোমার (নীলফামারী)': 'Domar (Nilphamari)',
	'নীলফামারী সদর': 'Nilphamari Sadar',
	'নীলফামারী': 'Nilphamari',
	'দেবীগঞ্জ': 'Debiganj',
	'সৈয়দপুর': 'Saidpur',
	'সৈয়দপুর': 'Saidpur',
	'রংপুর': 'Rangpur',
	'ধানমন্ডি': 'Dhanmondi',
	'বনানী ও গুলশান': 'Banani & Gulshan',
	'গুলশান': 'Gulshan',
	'বনানী': 'Banani',
	'মিরপুর': 'Mirpur',
	'উত্তরা': 'Uttara',
	'পুরান ঢাকা': 'Old Dhaka',
	'ঢাকা': 'Dhaka',
	'আপনার এলাকা': 'Your Area'
};

function normalizeAreaToEnglish(name: string): string {
	if (!name) return 'Dhanmondi';
	const trimmed = name.trim();
	if (BN_TO_EN_AREA[trimmed]) return BN_TO_EN_AREA[trimmed];
	for (const [bn, en] of Object.entries(BN_TO_EN_AREA)) {
		if (trimmed.includes(bn)) return trimmed.replaceAll(bn, en);
	}
	return trimmed;
}

class LocationStore {
	lat = $state<number>(23.7461);
	lng = $state<number>(90.3742);
	address = $state<string>('Dhanmondi, Dhaka');
	areaName = $state<string>('Dhanmondi');
	isLocating = $state<boolean>(false);
	locationDetected = $state<boolean>(false);
	watchId: number | null = null;
	savedAddresses = $state<SavedAddress[]>([
		{
			id: 'home-1',
			label: 'Home',
			address: 'Road 27, Dhanmondi, Dhaka 1209',
			areaName: 'Dhanmondi',
			lat: 23.7461,
			lng: 90.3742,
			details: 'House 45, Apt 5B'
		},
		{
			id: 'work-1',
			label: 'Work',
			address: 'Gulshan Avenue, Gulshan-2, Dhaka 1212',
			areaName: 'Gulshan',
			lat: 23.7942,
			lng: 90.4045,
			details: 'Tower 7, Level 9'
		}
	]);

	constructor() {
		if (typeof window !== 'undefined') {
			const saved = localStorage.getItem('kazi_user_location');
			if (saved) {
				try {
					const data = JSON.parse(saved);
					if (data.lat) this.lat = data.lat;
					if (data.lng) this.lng = data.lng;
					if (data.address) this.address = normalizeAreaToEnglish(data.address);
					if (data.areaName) this.areaName = normalizeAreaToEnglish(data.areaName);
					if (data.savedAddresses && Array.isArray(data.savedAddresses)) {
						this.savedAddresses = data.savedAddresses.map((a: SavedAddress) => ({
							...a,
							areaName: normalizeAreaToEnglish(a.areaName),
							address: normalizeAreaToEnglish(a.address)
						}));
					}
					this.locationDetected = true;
				} catch (e) {
					console.error('Failed to load saved location:', e);
				}
			}
		}
	}

	private persist() {
		if (typeof window !== 'undefined') {
			try {
				localStorage.setItem(
					'kazi_user_location',
					JSON.stringify({
						lat: this.lat,
						lng: this.lng,
						address: this.address,
						areaName: this.areaName,
						savedAddresses: this.savedAddresses
					})
				);
			} catch (e) {
				console.error('Failed to persist location:', e);
			}
		}
	}

	setLocation(address: string, lat: number, lng: number, areaName?: string) {
		this.address = normalizeAreaToEnglish(address);
		this.lat = lat;
		this.lng = lng;
		this.areaName = normalizeAreaToEnglish(areaName || this.extractAreaFromAddress(address));
		this.locationDetected = true;
		this.persist();
	}

	addSavedAddress(addr: Omit<SavedAddress, 'id'>) {
		const newAddr: SavedAddress = {
			...addr,
			areaName: normalizeAreaToEnglish(addr.areaName),
			address: normalizeAreaToEnglish(addr.address),
			id: 'addr_' + Date.now()
		};
		this.savedAddresses = [newAddr, ...this.savedAddresses];
		this.persist();
		return newAddr;
	}

	deleteSavedAddress(id: string) {
		this.savedAddresses = this.savedAddresses.filter((a) => a.id !== id);
		this.persist();
	}

	extractAreaFromAddress(fullAddr: string): string {
		if (!fullAddr) return 'Your Area';
		const normalized = normalizeAreaToEnglish(fullAddr);
		for (const hub of DHAKA_HUBS) {
			if (normalized.includes(hub.name)) return hub.name;
		}
		const parts = normalized.split(',');
		if (parts.length > 0) {
			for (const rawPart of parts) {
				let part = rawPart.trim();
				if (part.includes('|')) {
					const sub = part.split('|');
					part = (sub[0] || sub[1]).trim();
				}
				if (/^[A-Za-z]\d+/.test(part)) continue;
				if (part === 'বাংলাদেশ' || part === 'Bangladesh') continue;
				if (part.length > 0) return part;
			}
		}
		return normalized.slice(0, 15);
	}

	startAutoLocation(
		onResolved?: (res: { address: string; area: string; lat: number; lng: number }) => void,
		onError?: (err: GeolocationPositionError) => void
	) {
		if (typeof window === 'undefined' || !navigator.geolocation) {
			if (onError) onError({ code: 2, message: 'Geolocation not supported' } as GeolocationPositionError);
			return;
		}

		this.isLocating = true;
		let bestAccuracy = 999999;

		const handleSuccess = async (pos: GeolocationPosition) => {
			this.isLocating = false;
			const { latitude, longitude, accuracy } = pos.coords;

			if (accuracy <= bestAccuracy) {
				bestAccuracy = accuracy;
				const res = await this.reverseGeocode(latitude, longitude);
				this.setLocation(res.address, latitude, longitude, res.area);
				this.locationDetected = true;
				if (onResolved) {
					onResolved({ address: res.address, area: res.area, lat: latitude, lng: longitude });
				}
			}

			if (accuracy < 100 && this.watchId !== null) {
				navigator.geolocation.clearWatch(this.watchId);
				this.watchId = null;
			}
		};

		navigator.geolocation.getCurrentPosition(
			handleSuccess,
			(err) => {
				// Fallback to low accuracy (WiFi/cellular/IP) if high accuracy fails or times out
				navigator.geolocation.getCurrentPosition(
					handleSuccess,
					(lowAccErr) => {
						this.isLocating = false;
						console.warn('Geolocation error:', lowAccErr.message);
						if (onError) onError(lowAccErr);
					},
					{ enableHighAccuracy: false, timeout: 8000, maximumAge: 60000 }
				);
			},
			{ enableHighAccuracy: true, timeout: 6000, maximumAge: 0 }
		);

		try {
			if (this.watchId !== null) {
				navigator.geolocation.clearWatch(this.watchId);
			}
			this.watchId = navigator.geolocation.watchPosition(
				handleSuccess,
				(err) => {
					this.isLocating = false;
					if (onError) onError(err);
				},
				{ enableHighAccuracy: true, timeout: 12000, maximumAge: 0 }
			);

			setTimeout(() => {
				if (this.watchId !== null && typeof navigator !== 'undefined' && navigator.geolocation) {
					navigator.geolocation.clearWatch(this.watchId);
					this.watchId = null;
				}
			}, 12000);
		} catch (e) {
			console.warn('WatchPosition not supported:', e);
		}
	}

	async detectLiveLocation(force = true): Promise<boolean> {
		if (typeof window === 'undefined' || !navigator.geolocation) {
			return false;
		}

		this.isLocating = true;
		return new Promise((resolve) => {
			this.startAutoLocation(() => {
				resolve(true);
			});
			setTimeout(() => resolve(true), 4000);
		});
	}

	async reverseGeocode(lat: number, lng: number): Promise<{ address: string; area: string }> {
		try {
			const url = `https://nominatim.openstreetmap.org/reverse?format=json&lat=${lat}&lon=${lng}&zoom=18&addressdetails=1`;
			const res = await fetch(url, {
				headers: {
					'Accept-Language': 'en,bn;q=0.8'
				}
			});
			if (res.ok) {
				const data = await res.json();
				if (data && data.address) {
					const addr = data.address;

					const rawResidential = addr.residential || '';
					const cleanResidential = rawResidential.includes('|')
						? rawResidential.split('|')[0].trim()
						: rawResidential;

					const localName =
						addr.town ||
						addr.city ||
						cleanResidential ||
						addr.suburb ||
						addr.neighbourhood ||
						addr.village ||
						addr.county ||
						addr.road ||
						'';

					let cleanArea = localName;
					if (/^[A-Za-z]\d+/.test(cleanArea) && (addr.town || addr.city || addr.county)) {
						cleanArea = addr.town || addr.city || addr.county;
					}

					const district = addr.state_district || addr.district || '';
					const division = addr.state || '';

					const parts = [cleanArea, district, division].filter(Boolean);
					const formatted = parts.length > 0 ? parts.join(', ') : data.display_name;

					return {
						address: normalizeAreaToEnglish(formatted),
						area: normalizeAreaToEnglish(cleanArea || district || 'Your Area')
					};
				}
			}
		} catch (err) {
			console.warn('Reverse geocode fetch failed, using nearest landmark fallback', err);
		}

		let closest = DHAKA_HUBS[0];
		let minDistance = Number.MAX_VALUE;
		for (const hub of DHAKA_HUBS) {
			const dist = Math.hypot(hub.lat - lat, hub.lng - lng);
			if (dist < minDistance) {
				minDistance = dist;
				closest = hub;
			}
		}

		return {
			address: `${closest.name}, Bangladesh`,
			area: closest.name
		};
	}
}

export const userLocation = new LocationStore();
