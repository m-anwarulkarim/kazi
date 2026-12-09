import { Banknote, Bike, Bus, Car, CreditCard, Crown, Smartphone, Wallet, Radio, ShieldCheck, MapPin, CheckCircle2, Baby, Sparkles, Plane, Clock } from "lucide-svelte";
import { isValidCoordinate } from "$lib/utils/geo";
import { t } from "$lib/i18n/index.svelte";
import { country } from "$lib/stores/country.svelte";
import { formatCurrency } from "$lib/utils/formatters";

export interface RidePreset {
	label: string;
	labelBn: string;
	city: string;
	cityBn: string;
	country: 'BD' | 'GB' | 'US';
	lat: number;
	lng: number;
}

export const ALL_RIDE_PRESETS: RidePreset[] = [
	// Northern Bangladesh (Nilphamari / Domar / Saidpur / Rangpur)
	{ label: 'Domar Bazar', labelBn: '', city: 'Nilphamari', cityBn: 'Nilphamari', country: 'BD', lat: 26.1044, lng: 88.8354 },
	{ label: 'Nilphamari Sadar', labelBn: '', city: 'Nilphamari', cityBn: 'Nilphamari', country: 'BD', lat: 25.9318, lng: 88.8475 },
	{ label: 'Saidpur Airport', labelBn: '', city: 'Saidpur', cityBn: 'Saidpur', country: 'BD', lat: 25.7592, lng: 88.9089 },
	{ label: 'Rangpur Town Hall', labelBn: '', city: 'Rangpur', cityBn: 'Rangpur', country: 'BD', lat: 25.7439, lng: 89.2752 },
	{ label: 'Dinajpur Rail Station', labelBn: '', city: 'Dinajpur', cityBn: 'Dinajpur', country: 'BD', lat: 25.6279, lng: 88.6332 },

	// Dhaka & Major BD Cities
	{ label: 'Dhanmondi 27', labelBn: '', city: 'Dhaka', cityBn: 'Dhaka', country: 'BD', lat: 23.7512, lng: 90.3742 },
	{ label: 'Gulshan 1 Circle', labelBn: '', city: 'Dhaka', cityBn: 'Dhaka', country: 'BD', lat: 23.7808, lng: 90.4168 },
	{ label: 'Gulshan 2 Circle', labelBn: '', city: 'Dhaka', cityBn: 'Dhaka', country: 'BD', lat: 23.7925, lng: 90.4144 },
	{ label: 'Banani 11', labelBn: '', city: 'Dhaka', cityBn: 'Dhaka', country: 'BD', lat: 23.7937, lng: 90.4066 },
	{ label: 'Mirpur 10 Circle', labelBn: '', city: 'Dhaka', cityBn: 'Dhaka', country: 'BD', lat: 23.8069, lng: 90.3687 },
	{ label: 'Uttara Sector 7', labelBn: '', city: 'Dhaka', cityBn: 'Dhaka', country: 'BD', lat: 23.8696, lng: 90.4005 },
	{ label: 'HSIA Airport', labelBn: '', city: 'Dhaka', cityBn: 'Dhaka', country: 'BD', lat: 23.8433, lng: 90.3978 },
	{ label: 'Bashundhara Gate', labelBn: '', city: 'Dhaka', cityBn: 'Dhaka', country: 'BD', lat: 23.8151, lng: 90.4255 },
	{ label: 'Motijheel Shapla Chattar', labelBn: '', city: 'Dhaka', cityBn: 'Dhaka', country: 'BD', lat: 23.733, lng: 90.4172 },
	{ label: 'Farmgate', labelBn: '', city: 'Dhaka', cityBn: 'Dhaka', country: 'BD', lat: 23.7571, lng: 90.3888 },
	{ label: 'GEC Circle', labelBn: '', city: 'Chattogram', cityBn: 'Chattogram', country: 'BD', lat: 22.3591, lng: 91.8215 },
	{ label: 'Zindabazar Point', labelBn: '', city: 'Sylhet', cityBn: 'Sylhet', country: 'BD', lat: 24.8949, lng: 91.8687 },

	// United Kingdom (GB)
	{ label: 'Oxford Circus', labelBn: '', city: 'London', cityBn: 'London', country: 'GB', lat: 51.5154, lng: -0.1419 },
	{ label: "King's Cross St Pancras", labelBn: '', city: 'London', cityBn: 'London', country: 'GB', lat: 51.5308, lng: -0.1238 },
	{ label: 'London Bridge', labelBn: '', city: 'London', cityBn: 'London', country: 'GB', lat: 51.5055, lng: -0.0865 },
	{ label: 'Canary Wharf', labelBn: '', city: 'London', cityBn: 'London', country: 'GB', lat: 51.5054, lng: -0.0235 },
	{ label: 'Paddington Station', labelBn: '', city: 'London', cityBn: 'London', country: 'GB', lat: 51.5154, lng: -0.1755 },
	{ label: 'Heathrow Terminal 5', labelBn: '', city: 'London', cityBn: 'London', country: 'GB', lat: 51.4723, lng: -0.488 },
	{ label: 'Manchester Piccadilly', labelBn: '', city: 'Manchester', cityBn: 'Manchester', country: 'GB', lat: 53.4774, lng: -2.2309 },
	{ label: 'Birmingham New Street', labelBn: '', city: 'Birmingham', cityBn: 'Birmingham', country: 'GB', lat: 52.4778, lng: -1.899 },
	{ label: 'Leeds City Station', labelBn: '', city: 'Leeds', cityBn: 'Leeds', country: 'GB', lat: 53.7955, lng: -1.5476 },
	{ label: 'Edinburgh Waverley', labelBn: '', city: 'Edinburgh', cityBn: 'Edinburgh', country: 'GB', lat: 55.952, lng: -3.1899 },

	// United States (US)
	{ label: 'Times Square', labelBn: '', city: 'New York', cityBn: 'New York', country: 'US', lat: 40.758, lng: -73.9855 },
	{ label: 'JFK Airport', labelBn: '', city: 'New York', cityBn: 'New York', country: 'US', lat: 40.6413, lng: -73.7781 },
	{ label: 'Brooklyn Bridge', labelBn: '', city: 'New York', cityBn: 'New York', country: 'US', lat: 40.7061, lng: -73.9969 },
	{ label: 'Union Square', labelBn: '', city: 'San Francisco', cityBn: 'San Francisco', country: 'US', lat: 37.7879, lng: -122.4075 },
	{ label: 'Chicago Loop', labelBn: '', city: 'Chicago', cityBn: 'Chicago', country: 'US', lat: 41.8837, lng: -87.6324 },
	{ label: 'Downtown LA', labelBn: '', city: 'Los Angeles', cityBn: 'Los Angeles', country: 'US', lat: 34.0407, lng: -118.2468 }
];

export const DHAKA_PRESETS: RidePreset[] = ALL_RIDE_PRESETS.filter((p) => p.country === 'BD');

export function presetDisplayAddress(p: RidePreset, _isBn = false): string {
	return `${p.label}, ${p.city}`;
}

export function getLocationPresets(
	countryCode: string,
	nearLat?: number | null,
	nearLng?: number | null,
	limit = 10
): RidePreset[] {
	let effectiveCountry: 'BD' | 'GB' | 'US' =
		countryCode === 'GB' ? 'GB' : countryCode === 'US' ? 'US' : 'BD';
	if (nearLat != null && nearLng != null && Number.isFinite(nearLat) && Number.isFinite(nearLng)) {
		if (nearLat >= 49.5 && nearLat <= 61 && nearLng >= -8.5 && nearLng <= 2) effectiveCountry = 'GB';
		else if (nearLat >= 24 && nearLat <= 50 && nearLng >= -126 && nearLng <= -66) effectiveCountry = 'US';
		else if (nearLat >= 20.5 && nearLat <= 26.7 && nearLng >= 88 && nearLng <= 92.7) effectiveCountry = 'BD';
	}
	const pool = ALL_RIDE_PRESETS.filter((p) => p.country === effectiveCountry);
	if (nearLat == null || nearLng == null || !Number.isFinite(nearLat) || !Number.isFinite(nearLng)) {
		return pool.slice(0, limit);
	}
	const dist2 = (p: RidePreset) => {
		const dLat = p.lat - nearLat;
		const dLng = p.lng - nearLng;
		return dLat * dLat + dLng * dLng;
	};
	return [...pool].sort((a, b) => dist2(a) - dist2(b)).slice(0, limit);
}

export interface VehicleOption {
	id: string;
	label: string;
	labelBn: string;
	desc: string;
	descBn: string;
	icon: any;
	image: string;
	isPrimary?: boolean;
}

export const PRIMARY_VEHICLES: VehicleOption[] = [
	{ id: 'bike', label: 'Bike Express', labelBn: '', desc: 'Fastest commute', descBn: '', icon: Bike, image: '/images/rides/fleet-bike.jpg', isPrimary: true },
	{ id: 'car', label: 'Comfort', labelBn: '', desc: 'Everyday AC sedan', descBn: '', icon: Car, image: '/images/rides/fleet-comfort.jpg', isPrimary: true },
	{ id: 'kids', label: 'Kids SafeRide™', labelBn: '', desc: 'School & Family', descBn: '', icon: Baby, image: '/images/rides/fleet-kids.jpg', isPrimary: true },
	{ id: 'shuttle', label: 'Max (6 Seats)', labelBn: '', desc: 'Up to 6 seats', descBn: '', icon: Bus, image: '/images/rides/fleet-max.jpg', isPrimary: true }
];

export const MORE_VEHICLES: VehicleOption[] = [
	{ id: 'premium', label: 'Executive', labelBn: '', desc: 'Business class', descBn: '', icon: Crown, image: '/images/rides/fleet-executive.jpg' },
	{ id: 'premier_max', label: 'Premier Max', labelBn: '', desc: 'Luxury 6 seats', descBn: '', icon: Sparkles, image: '/images/rides/fleet-premier-max.jpg' },
	{ id: 'airport', label: 'Airport & Intercity', labelBn: '', desc: 'City to airport travel', descBn: '', icon: Plane, image: '/images/rides/need-airport.jpg' },
	{ id: 'rental', label: 'Hourly Rental', labelBn: '', desc: 'By the hour with driver', descBn: '', icon: Clock, image: '/images/rides/need-flexible.jpg' }
];

export const VEHICLES: VehicleOption[] = [...PRIMARY_VEHICLES, ...MORE_VEHICLES];

export function toBackendVehicleType(vt: string): 'bike' | 'car' | 'premium' | 'shuttle' {
	if (vt === 'bike') return 'bike';
	if (vt === 'premium') return 'premium';
	if (vt === 'shuttle' || vt === 'premier_max') return 'shuttle';
	return 'car';
}

export const PAYMENT_METHODS = [
	{ id: 'cash', label: 'Cash', labelBn: '', icon: Banknote },
	{ id: 'card', label: 'Card / Stripe', labelBn: '', icon: CreditCard },
	{ id: 'wallet', label: 'KAZI Wallet', labelBn: '', icon: Wallet },
	{ id: 'bkash', label: 'bKash', labelBn: '', icon: Smartphone }
] as const;

export interface StatusStep {
	key: string;
	label: string;
	labelEn: string;
	labelBn: string;
	icon: any;
}

export const STATUS_STEPS: StatusStep[] = [
	{ key: 'requested', label: 'Finding Captain', labelEn: 'Finding Captain', labelBn: '', icon: Radio },
	{ key: 'accepted', label: 'On The Way', labelEn: 'On The Way', labelBn: '', icon: ShieldCheck },
	{ key: 'driver_arriving', label: 'At Pickup', labelEn: 'At Pickup', labelBn: '', icon: MapPin },
	{ key: 'in_progress', label: 'Trip in Progress', labelEn: 'Trip in Progress', labelBn: '', icon: Car },
	{ key: 'completed', label: 'Completed', labelEn: 'Completed', labelBn: '', icon: CheckCircle2 }
];

export function getStatusSteps(isBn: boolean = false) {
	return STATUS_STEPS.map((s) => ({
		key: s.key,
		label: isBn ? s.labelBn : s.labelEn,
		icon: s.icon
	}));
}

export const CANCEL_REASONS = [
	'Change of plans',
	'Captain is too far away',
	'Wait time is too long',
	'Entered wrong pickup location',
	'Found another ride'
];

/** @deprecated Delegates to global coordinate validator (supports BD, UK, US and worldwide). */
export function isInsideBangladesh(lat?: number | null, lng?: number | null): boolean {
	return isValidCoordinate(lat, lng);
}


/** @deprecated name is legacy; actually formats minor units in the active country's own currency (never hardcoded BDT). */
export function formatBDT(paisa?: number): string {
	const val = Number.isFinite(paisa) ? (paisa as number) : 0;
	return formatCurrency(val, country.current, { isMinorUnits: true });
}

export function stepIndex(status?: string): number {
	const idx = STATUS_STEPS.findIndex((s) => s.key === status);
	return idx >= 0 ? idx : 0;
}

export function statusBadgeText(status?: string, isBn: boolean = false): string {
	switch (status) {
		case 'requested':
			return t('ui_finding_nearby_captain');
		case 'accepted':
			return t('ui_captain_confirmed');
		case 'driver_arriving':
			return t('ui_captain_arriving_at_pickup_point');
		case 'in_progress':
			return t('ui_your_trip_is_in_progress');
		case 'completed':
			return t('ui_trip_completed_3');
		case 'cancelled':
			return t('ui_ride_cancelled_2');
		default:
			return status || (t('processing_105'));
	}
}
