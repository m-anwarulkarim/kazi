import { Banknote, Bike, Bus, Car, CreditCard, Crown, Smartphone, Wallet, Radio, ShieldCheck, MapPin, CheckCircle2, Baby, Sparkles, Plane, Clock } from "lucide-svelte";
import { isValidCoordinate } from "$lib/utils/geo";
import { i18n, formatPrice } from "$lib/i18n/index.svelte";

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
	{ label: 'Domar Bazar', labelBn: 'ডোমার বাজার', city: 'Nilphamari', cityBn: 'নীলফামারী', country: 'BD', lat: 26.1044, lng: 88.8354 },
	{ label: 'Nilphamari Sadar', labelBn: 'নীলফামারী সদর', city: 'Nilphamari', cityBn: 'নীলফামারী', country: 'BD', lat: 25.9318, lng: 88.8475 },
	{ label: 'Saidpur Airport', labelBn: 'সৈয়দপুর বিমানবন্দর', city: 'Saidpur', cityBn: 'সৈয়দপুর', country: 'BD', lat: 25.7592, lng: 88.9089 },
	{ label: 'Rangpur Town Hall', labelBn: 'রংপুর টাউন হল', city: 'Rangpur', cityBn: 'রংপুর', country: 'BD', lat: 25.7439, lng: 89.2752 },
	{ label: 'Dinajpur Rail Station', labelBn: 'দিনাজপুর রেল স্টেশন', city: 'Dinajpur', cityBn: 'দিনাজপুর', country: 'BD', lat: 25.6279, lng: 88.6332 },

	// Dhaka & Major BD Cities
	{ label: 'Dhanmondi 27', labelBn: 'ধানমন্ডি ২৭', city: 'Dhaka', cityBn: 'ঢাকা', country: 'BD', lat: 23.7512, lng: 90.3742 },
	{ label: 'Gulshan 1 Circle', labelBn: 'গুলশান ১', city: 'Dhaka', cityBn: 'ঢাকা', country: 'BD', lat: 23.7808, lng: 90.4168 },
	{ label: 'Gulshan 2 Circle', labelBn: 'গুলশান ২', city: 'Dhaka', cityBn: 'ঢাকা', country: 'BD', lat: 23.7925, lng: 90.4144 },
	{ label: 'Banani 11', labelBn: 'বনানী ১১', city: 'Dhaka', cityBn: 'ঢাকা', country: 'BD', lat: 23.7937, lng: 90.4066 },
	{ label: 'Mirpur 10 Circle', labelBn: 'মিরপুর ১০', city: 'Dhaka', cityBn: 'ঢাকা', country: 'BD', lat: 23.8069, lng: 90.3687 },
	{ label: 'Uttara Sector 7', labelBn: 'উত্তরা সেক্টর ৭', city: 'Dhaka', cityBn: 'ঢাকা', country: 'BD', lat: 23.8696, lng: 90.4005 },
	{ label: 'HSIA Airport', labelBn: 'শাহজালাল বিমানবন্দর', city: 'Dhaka', cityBn: 'ঢাকা', country: 'BD', lat: 23.8433, lng: 90.3978 },
	{ label: 'Bashundhara Gate', labelBn: 'বসুন্ধরা গেট', city: 'Dhaka', cityBn: 'ঢাকা', country: 'BD', lat: 23.8151, lng: 90.4255 },
	{ label: 'Motijheel Shapla Chattar', labelBn: 'মতিঝিল', city: 'Dhaka', cityBn: 'ঢাকা', country: 'BD', lat: 23.733, lng: 90.4172 },
	{ label: 'Farmgate', labelBn: 'ফার্মগেট', city: 'Dhaka', cityBn: 'ঢাকা', country: 'BD', lat: 23.7571, lng: 90.3888 },
	{ label: 'GEC Circle', labelBn: 'জিইসি মোড়', city: 'Chattogram', cityBn: 'চট্টগ্রাম', country: 'BD', lat: 22.3591, lng: 91.8215 },
	{ label: 'Zindabazar Point', labelBn: 'জিন্দাবাজার পয়েন্ট', city: 'Sylhet', cityBn: 'সিলেট', country: 'BD', lat: 24.8949, lng: 91.8687 },

	// United Kingdom (GB)
	{ label: 'Oxford Circus', labelBn: 'অক্সফোর্ড সার্কাস', city: 'London', cityBn: 'লন্ডন', country: 'GB', lat: 51.5154, lng: -0.1419 },
	{ label: "King's Cross St Pancras", labelBn: 'কিংস ক্রস স্টেশন', city: 'London', cityBn: 'লন্ডন', country: 'GB', lat: 51.5308, lng: -0.1238 },
	{ label: 'London Bridge', labelBn: 'লন্ডন ব্রিজ', city: 'London', cityBn: 'লন্ডন', country: 'GB', lat: 51.5055, lng: -0.0865 },
	{ label: 'Canary Wharf', labelBn: 'ক্যানারি ওয়ার্ফ', city: 'London', cityBn: 'লন্ডন', country: 'GB', lat: 51.5054, lng: -0.0235 },
	{ label: 'Paddington Station', labelBn: 'প্যাডিংটন স্টেশন', city: 'London', cityBn: 'লন্ডন', country: 'GB', lat: 51.5154, lng: -0.1755 },
	{ label: 'Heathrow Terminal 5', labelBn: 'হিথ্রো বিমানবন্দর T5', city: 'London', cityBn: 'লন্ডন', country: 'GB', lat: 51.4723, lng: -0.488 },
	{ label: 'Manchester Piccadilly', labelBn: 'ম্যানচেস্টার পিকাডিলি', city: 'Manchester', cityBn: 'ম্যানচেস্টার', country: 'GB', lat: 53.4774, lng: -2.2309 },
	{ label: 'Birmingham New Street', labelBn: 'বার্মিংহাম নিউ স্ট্রিট', city: 'Birmingham', cityBn: 'বার্মিংহাম', country: 'GB', lat: 52.4778, lng: -1.899 },
	{ label: 'Leeds City Station', labelBn: 'লিডস সিটি স্টেশন', city: 'Leeds', cityBn: 'লিডস', country: 'GB', lat: 53.7955, lng: -1.5476 },
	{ label: 'Edinburgh Waverley', labelBn: 'এডিনবরা ওয়েভারলি', city: 'Edinburgh', cityBn: 'এডিনবরা', country: 'GB', lat: 55.952, lng: -3.1899 },

	// United States (US)
	{ label: 'Times Square', labelBn: 'টাইমস স্কয়ার', city: 'New York', cityBn: 'নিউ ইয়র্ক', country: 'US', lat: 40.758, lng: -73.9855 },
	{ label: 'JFK Airport', labelBn: 'জেএফকে বিমানবন্দর', city: 'New York', cityBn: 'নিউ ইয়র্ক', country: 'US', lat: 40.6413, lng: -73.7781 },
	{ label: 'Brooklyn Bridge', labelBn: 'ব্রুকলিন ব্রিজ', city: 'New York', cityBn: 'নিউ ইয়র্ক', country: 'US', lat: 40.7061, lng: -73.9969 },
	{ label: 'Union Square', labelBn: 'ইউনিয়ন স্কয়ার', city: 'San Francisco', cityBn: 'সান ফ্রান্সিসকো', country: 'US', lat: 37.7879, lng: -122.4075 },
	{ label: 'Chicago Loop', labelBn: 'শিকাগো লুপ', city: 'Chicago', cityBn: 'শিকাগো', country: 'US', lat: 41.8837, lng: -87.6324 },
	{ label: 'Downtown LA', labelBn: 'ডাউনটাউন এলএ', city: 'Los Angeles', cityBn: 'লস অ্যাঞ্জেলেস', country: 'US', lat: 34.0407, lng: -118.2468 }
];

export const DHAKA_PRESETS: RidePreset[] = ALL_RIDE_PRESETS.filter((p) => p.country === 'BD');

export function presetDisplayAddress(p: RidePreset, isBn: boolean): string {
	return isBn ? `${p.labelBn}, ${p.cityBn}` : `${p.label}, ${p.city}`;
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
	{ id: 'bike', label: 'Bike Express', labelBn: 'কাজী বাইক', desc: 'Fastest commute', descBn: 'সবচেয়ে দ্রুত', icon: Bike, image: '/images/rides/fleet-bike.jpg', isPrimary: true },
	{ id: 'car', label: 'Comfort', labelBn: 'কমফোর্ট কার', desc: 'Everyday AC sedan', descBn: 'এসি প্রিমিয়াম', icon: Car, image: '/images/rides/fleet-comfort.jpg', isPrimary: true },
	{ id: 'kids', label: 'Kids SafeRide™', labelBn: 'কিডস সেফরাইড™', desc: 'School & Family', descBn: 'স্কুল ও শিশু সুরক্ষা', icon: Baby, image: '/images/rides/fleet-kids.jpg', isPrimary: true },
	{ id: 'shuttle', label: 'Max (6 Seats)', labelBn: 'ম্যাক্স / শাটল', desc: 'Up to 6 seats', descBn: 'গ্রুপ ও ফ্যামিলি', icon: Bus, image: '/images/rides/fleet-max.jpg', isPrimary: true }
];

export const MORE_VEHICLES: VehicleOption[] = [
	{ id: 'premium', label: 'Executive', labelBn: 'এক্সিকিউটিভ', desc: 'Business class', descBn: 'বিজনেস ক্লাস লাক্সারি', icon: Crown, image: '/images/rides/fleet-executive.jpg' },
	{ id: 'premier_max', label: 'Premier Max', labelBn: 'প্রিমিয়ার ম্যাক্স', desc: 'Luxury 6 seats', descBn: 'ভিআইপি ৬ সিট মিনিভ্যান', icon: Sparkles, image: '/images/rides/fleet-premier-max.jpg' },
	{ id: 'airport', label: 'Airport & Intercity', labelBn: 'এয়ারপোর্ট ও আন্তঃনগর', desc: 'City to airport travel', descBn: 'দূরপাল্লা ও বিমানবন্দর', icon: Plane, image: '/images/rides/need-airport.jpg' },
	{ id: 'rental', label: 'Hourly Rental', labelBn: 'আওয়ারলি রেন্টাল', desc: 'By the hour with driver', descBn: 'ঘন্টায় ড্রাইভারসহ গাড়ি', icon: Clock, image: '/images/rides/need-flexible.jpg' }
];

export const VEHICLES: VehicleOption[] = [...PRIMARY_VEHICLES, ...MORE_VEHICLES];

export function toBackendVehicleType(vt: string): 'bike' | 'car' | 'premium' | 'shuttle' {
	if (vt === 'bike') return 'bike';
	if (vt === 'premium') return 'premium';
	if (vt === 'shuttle' || vt === 'premier_max') return 'shuttle';
	return 'car';
}

export const PAYMENT_METHODS = [
	{ id: 'cash', label: 'Cash', labelBn: 'ক্যাশ', icon: Banknote },
	{ id: 'card', label: 'Card / Stripe', labelBn: 'কার্ড / স্ট্রাইপ', icon: CreditCard },
	{ id: 'wallet', label: 'KAZI Wallet', labelBn: 'কাজী ওয়ালেট', icon: Wallet },
	{ id: 'bkash', label: 'bKash', labelBn: 'বিকাশ', icon: Smartphone }
] as const;

export interface StatusStep {
	key: string;
	label: string;
	labelEn: string;
	labelBn: string;
	icon: any;
}

export const STATUS_STEPS: StatusStep[] = [
	{ key: 'requested', label: 'Finding Captain', labelEn: 'Finding Captain', labelBn: 'ড্রাইভার খোঁজা হচ্ছে', icon: Radio },
	{ key: 'accepted', label: 'On The Way', labelEn: 'On The Way', labelBn: 'পিকআপের পথে', icon: ShieldCheck },
	{ key: 'driver_arriving', label: 'At Pickup', labelEn: 'At Pickup', labelBn: 'পিকআপে পৌঁছেছে', icon: MapPin },
	{ key: 'in_progress', label: 'Trip in Progress', labelEn: 'Trip in Progress', labelBn: 'যাত্রা চলছে', icon: Car },
	{ key: 'completed', label: 'Completed', labelEn: 'Completed', labelBn: 'সম্পন্ন', icon: CheckCircle2 }
];

export function getStatusSteps(isBn: boolean = false) {
	return STATUS_STEPS.map((s) => ({
		key: s.key,
		label: isBn ? s.labelBn : s.labelEn,
		icon: s.icon
	}));
}

export const CANCEL_REASONS = [
	'Change of plans / পরিকল্পনা পরিবর্তন হয়েছে',
	'Captain is too far away / ড্রাইভার অনেক দূরে',
	'Wait time is too long / অপেক্ষা করার সময় অনেক বেশি',
	'Entered wrong pickup location / ভুল লোকেশন দিয়েছি',
	'Found another ride / অন্য যানবাহন পেয়েছি'
];

/** @deprecated Delegates to global coordinate validator (supports BD, UK, US and worldwide). */
export function isInsideBangladesh(lat?: number | null, lng?: number | null): boolean {
	return isValidCoordinate(lat, lng);
}


export function formatBDT(paisa?: number): string {
	const val = Number.isFinite(paisa) ? (paisa as number) : 0;
	return formatPrice(Math.round(val / 100).toLocaleString(i18n.intlLocale));
}

export function stepIndex(status?: string): number {
	const idx = STATUS_STEPS.findIndex((s) => s.key === status);
	return idx >= 0 ? idx : 0;
}

export function statusBadgeText(status?: string, isBn: boolean = false): string {
	switch (status) {
		case 'requested':
			return isBn ? 'নিকটস্থ ড্রাইভার খোঁজা হচ্ছে...' : 'Finding nearby captain...';
		case 'accepted':
			return isBn ? 'ড্রাইভার নিশ্চিত হয়েছেন!' : 'Captain confirmed!';
		case 'driver_arriving':
			return isBn ? 'ড্রাইভার পিকআপ পয়েন্টের দিকে আসছেন' : 'Captain arriving at pickup point';
		case 'in_progress':
			return isBn ? 'আপনার যাত্রা চলছে' : 'Your trip is in progress';
		case 'completed':
			return isBn ? 'যাত্রা সম্পন্ন হয়েছে' : 'Trip completed';
		case 'cancelled':
			return isBn ? 'রাইড বাতিল হয়েছে' : 'Ride cancelled';
		default:
			return status || (isBn ? 'প্রসেসিং' : 'Processing');
	}
}
