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
	{ name: 'ডোমার (নীলফামারী)', lat: 26.1044, lng: 88.8354 },
	{ name: 'নীলফামারী সদর', lat: 25.9318, lng: 88.8475 },
	{ name: 'দেবীগঞ্জ', lat: 26.1214, lng: 88.7591 },
	{ name: 'সৈয়দপুর', lat: 25.7787, lng: 88.8974 },
	{ name: 'রংপুর', lat: 25.7439, lng: 89.2752 },
	{ name: 'ধানমন্ডি', lat: 23.7461, lng: 90.3742 },
	{ name: 'বনানী ও গুলশান', lat: 23.7942, lng: 90.4045 },
	{ name: 'মিরপুর', lat: 23.8041, lng: 90.3654 },
	{ name: 'উত্তরা', lat: 23.8759, lng: 90.3795 },
	{ name: 'পুরান ঢাকা', lat: 23.7104, lng: 90.4074 }
];

export const DHAKA_HUBS = POPULAR_HUBS;

class LocationStore {
	lat = $state<number>(23.7461);
	lng = $state<number>(90.3742);
	address = $state<string>('ধানমন্ডি, ঢাকা');
	areaName = $state<string>('ধানমন্ডি');
	isLocating = $state<boolean>(false);
	locationDetected = $state<boolean>(false);
	watchId: number | null = null;
	savedAddresses = $state<SavedAddress[]>([
		{
			id: 'home-1',
			label: 'Home',
			address: 'Road 27, Dhanmondi, Dhaka 1209',
			areaName: 'ধানমন্ডি',
			lat: 23.7461,
			lng: 90.3742,
			details: 'House 45, Apt 5B'
		},
		{
			id: 'work-1',
			label: 'Work',
			address: 'Gulshan Avenue, Gulshan-2, Dhaka 1212',
			areaName: 'গুলশান',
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
					if (data.address) this.address = data.address;
					if (data.areaName) this.areaName = data.areaName;
					if (data.savedAddresses && Array.isArray(data.savedAddresses)) {
						this.savedAddresses = data.savedAddresses;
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
		this.address = address;
		this.lat = lat;
		this.lng = lng;
		this.areaName = areaName || this.extractAreaFromAddress(address);
		this.locationDetected = true;
		this.persist();
	}

	addSavedAddress(addr: Omit<SavedAddress, 'id'>) {
		const newAddr: SavedAddress = {
			...addr,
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
		if (!fullAddr) return 'আপনার এলাকা';
		for (const hub of DHAKA_HUBS) {
			if (fullAddr.includes(hub.name)) return hub.name;
		}
		const parts = fullAddr.split(',');
		if (parts.length > 0) {
			for (const rawPart of parts) {
				let part = rawPart.trim();
				// If part contains pipe (e.g. "Domar | ডোমার"), prefer Bengali part
				if (part.includes('|')) {
					const sub = part.split('|');
					part = (sub[1] || sub[0]).trim();
				}
				// Skip road codes (e.g. Z5706, N5, R555)
				if (/^[A-Za-z]\d+/.test(part)) continue;
				// Skip country
				if (part === 'বাংলাদেশ' || part === 'Bangladesh') continue;
				if (part.length > 0) return part;
			}
		}
		return fullAddr.slice(0, 15);
	}

	/**
	 * Detect browser's live GPS coordinates automatically
	 */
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
				this.isLocating = false;
				console.warn('Geolocation error:', err.message);
				if (onError) onError(err);
			},
			{ enableHighAccuracy: true, timeout: 12000, maximumAge: 0 }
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
			this.startAutoLocation((res) => {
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
					'Accept-Language': 'bn,en;q=0.8'
				}
			});
			if (res.ok) {
				const data = await res.json();
				if (data && data.address) {
					const addr = data.address;

					const rawResidential = addr.residential || '';
					const cleanResidential = rawResidential.includes('|')
						? rawResidential.split('|')[1].trim()
						: rawResidential;

					// Prefer named town/city/suburb over road numbers (e.g. Z5706)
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
						address: formatted,
						area: cleanArea || district || 'আপনার এলাকা'
					};
				}
			}
		} catch (err) {
			console.warn('Reverse geocode fetch failed, using nearest landmark fallback', err);
		}

		// Fallback: Calculate nearest Dhaka Hub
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
			address: `${closest.name}, ঢাকা`,
			area: closest.name
		};
	}
}

export const userLocation = new LocationStore();
