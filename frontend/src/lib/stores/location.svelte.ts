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

export const DHAKA_HUBS: HubLocation[] = [
	{ name: 'ধানমন্ডি', lat: 23.7461, lng: 90.3742 },
	{ name: 'বনানী ও গুলশান', lat: 23.7942, lng: 90.4045 },
	{ name: 'মিরপুর', lat: 23.8041, lng: 90.3654 },
	{ name: 'উত্তরা', lat: 23.8759, lng: 90.3795 },
	{ name: 'পুরান ঢাকা', lat: 23.7104, lng: 90.4074 },
	{ name: 'কল্যাণপুর ও শ্যামলী', lat: 23.7808, lng: 90.3619 },
	{ name: 'মোহাম্মদপুর', lat: 23.7658, lng: 90.3584 },
	{ name: 'বসুন্ধরা আ/এ', lat: 23.8185, lng: 90.4287 }
];

class LocationStore {
	lat = $state<number>(23.7461);
	lng = $state<number>(90.3742);
	address = $state<string>('ধানমন্ডি, ঢাকা');
	areaName = $state<string>('ধানমন্ডি');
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
		if (!fullAddr) return 'ঢাকা';
		// Check against known hubs
		for (const hub of DHAKA_HUBS) {
			if (fullAddr.includes(hub.name)) return hub.name;
		}
		const parts = fullAddr.split(',');
		if (parts.length > 1) {
			return parts[0].trim();
		}
		return fullAddr.slice(0, 15);
	}

	/**
	 * Reverse Geocoding with fallback to Dhaka landmarks
	 */
	async reverseGeocode(lat: number, lng: number): Promise<{ address: string; area: string }> {
		try {
			// First attempt OpenStreetMap Nominatim reverse geocode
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
					const road = addr.road || addr.pedestrian || addr.suburb || addr.neighbourhood || '';
					const suburb = addr.suburb || addr.neighbourhood || addr.city_district || '';
					const city = addr.city || addr.town || 'Dhaka';
					const postcode = addr.postcode ? ` ${addr.postcode}` : '';

					const parts = [road, suburb, city].filter(Boolean);
					const fullFormatted = parts.length > 0 ? parts.join(', ') + postcode : data.display_name;
					const area = suburb || road || this.extractAreaFromAddress(fullFormatted);
					return {
						address: fullFormatted,
						area: area || 'ঢাকা'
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
