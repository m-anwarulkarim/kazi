export interface DispatchDriver {
	id: string;
	user_id?: string;
	full_name: string;
	phone: string;
	status: string;
	is_verified?: boolean;
	vehicle_type: string;
	vehicle_number: string;
	rating_avg: number;
	total_deliveries: number;
	lat?: number | null;
	lng?: number | null;
	active_orders?: number;
	active_rides?: number;
	active_parcels?: number;
	active_total?: number;
	max_capacity?: number;
	available_capacity?: number;
	last_location_update?: string | null;
	location_age_sec?: number | null;
	distance_km?: number | null;
	assignable?: boolean;
	unassignable_reason?: string | null;
	/** 'live_gps' (default) or 'working_zone' — which coordinate this rider is matched against. */
	location_mode?: 'live_gps' | 'working_zone';
}

/** Fields shared by every dispatchable entity returned by /dispatch/overview. */
interface DispatchItemBase {
	id: string;
	status: string;
	created_at?: string;
	driver_id?: string | null;
	driver_name?: string | null;
	driver_phone?: string | null;
	driver_vehicle_number?: string | null;
	/** Server-computed: needs a rider, has none, not finished (and merchant confirmed for food). */
	awaiting_rider?: boolean;
	/** Server-computed: this entity needs a rider at all (pickup / dine-in orders do not). */
	requires_rider?: boolean;
	/** PIN/OTP exist; the values themselves are only available through reveal-codes. */
	has_codes?: boolean;
}

export interface DispatchOrder extends DispatchItemBase {
	order_number: string;
	order_type?: string;
	total_amount?: number;
	merchant_name?: string;
	customer_name?: string;
	customer_phone?: string;
	delivery_address?: string;
	merchant_lat?: number | null;
	merchant_lng?: number | null;
	delivery_lat?: number | null;
	delivery_lng?: number | null;
}

export interface DispatchRide extends DispatchItemBase {
	vehicle_type?: string;
	passenger_name?: string;
	passenger_phone?: string;
	pickup_address?: string;
	dropoff_address?: string;
	pickup_lat?: number | null;
	pickup_lng?: number | null;
	dropoff_lat?: number | null;
	dropoff_lng?: number | null;
	distance_meters?: number;
	total_fare?: number;
}

export interface DispatchParcel extends DispatchItemBase {
	tracking_code: string;
	sender_name?: string;
	sender_phone?: string;
	receiver_name?: string;
	receiver_phone?: string;
	pickup_address?: string;
	dropoff_address?: string;
	pickup_lat?: number | null;
	pickup_lng?: number | null;
	dropoff_lat?: number | null;
	dropoff_lng?: number | null;
	parcel_category?: string;
	weight_kg?: number;
	is_fragile?: boolean;
	delivery_fee?: number;
	cod_amount?: number;
	notes?: string;
	booked_by_role?: string;
}

export type DispatchItem = DispatchOrder | DispatchRide | DispatchParcel;

export interface DispatchMeta {
	generated_at?: string;
	truncated?: { orders?: boolean; rides?: boolean; parcels?: boolean };
}

export interface RevealedCodes {
	handover_pin?: string;
	delivery_otp?: string;
	start_pin?: string;
	pickup_pin?: string;
}

export interface DispatchStats {
	online_drivers: number;
	busy_drivers: number;
	offline_drivers: number;
	total_drivers: number;
	unassigned_orders: number;
	unassigned_rides: number;
	unassigned_parcels: number;
}

export type VerticalTab = 'orders' | 'rides' | 'parcels';
export type EntityType = 'order' | 'ride' | 'parcel';
export type StatusFilter = 'all' | 'unassigned' | 'active' | 'done' | 'cancelled';

export interface DhakaPreset {
	nameBn: string;
	nameEn: string;
	addressBn: string;
	addressEn: string;
	lat: number;
	lng: number;
	aliases: string[];
}

export const DHAKA_PRESETS: DhakaPreset[] = [
	{ nameBn: 'ধানমন্ডি ২৭', nameEn: 'Dhanmondi 27', addressBn: 'ধানমন্ডি ২৭, ঢাকা', addressEn: 'Dhanmondi 27, Dhaka', lat: 23.7512, lng: 90.3742, aliases: ['ধানমন্ডি', 'dhanmondi'] },
	{ nameBn: 'গুলশান ১', nameEn: 'Gulshan 1', addressBn: 'গুলশান ১, ঢাকা', addressEn: 'Gulshan 1, Dhaka', lat: 23.7808, lng: 90.4168, aliases: ['গুলশান ১', 'গুলশান 1', 'gulshan 1', 'gulshan-1'] },
	{ nameBn: 'গুলশান ২', nameEn: 'Gulshan 2', addressBn: 'গুলশান ২, ঢাকা', addressEn: 'Gulshan 2, Dhaka', lat: 23.7925, lng: 90.4078, aliases: ['গুলশান ২', 'গুলশান 2', 'gulshan 2', 'gulshan-2'] },
	{ nameBn: 'বনানী ১১', nameEn: 'Banani 11', addressBn: 'বনানী ১১, ঢাকা', addressEn: 'Banani 11, Dhaka', lat: 23.7937, lng: 90.4066, aliases: ['বনানী', 'banani'] },
	{ nameBn: 'মিরপুর ১০', nameEn: 'Mirpur 10', addressBn: 'মিরপুর ১০, ঢাকা', addressEn: 'Mirpur 10, Dhaka', lat: 23.8069, lng: 90.3687, aliases: ['মিরপুর', 'mirpur'] },
	{ nameBn: 'উত্তরা সেক্টর ৭', nameEn: 'Uttara Sector 7', addressBn: 'উত্তরা সেক্টর ৭, ঢাকা', addressEn: 'Uttara Sector 7, Dhaka', lat: 23.8682, lng: 90.4003, aliases: ['উত্তরা', 'uttara'] },
	{ nameBn: 'মতিঝিল', nameEn: 'Motijheel', addressBn: 'মতিঝিল, ঢাকা', addressEn: 'Motijheel, Dhaka', lat: 23.733, lng: 90.4172, aliases: ['মতিঝিল', 'motijheel'] },
	{ nameBn: 'বসুন্ধরা R/A', nameEn: 'Bashundhara R/A', addressBn: 'বসুন্ধরা R/A, ঢাকা', addressEn: 'Bashundhara R/A, Dhaka', lat: 23.8151, lng: 90.4255, aliases: ['বসুন্ধরা', 'bashundhara'] },
	{ nameBn: 'মোহাম্মদপুর', nameEn: 'Mohammadpur', addressBn: 'মোহাম্মদপুর, ঢাকা', addressEn: 'Mohammadpur, Dhaka', lat: 23.7662, lng: 90.3589, aliases: ['মোহাম্মদপুর', 'mohammadpur'] },
	{ nameBn: 'পুরান ঢাকা', nameEn: 'Old Dhaka', addressBn: 'পুরান ঢাকা, ঢাকা', addressEn: 'Old Dhaka, Dhaka', lat: 23.7104, lng: 90.4074, aliases: ['পুরান ঢাকা', 'old dhaka', 'puran dhaka', 'সদরঘাট'] }
];

export const STATUS_CHIPS: { key: StatusFilter; labelBn: string; labelEn: string }[] = [
	{ key: 'all', labelBn: 'সব', labelEn: 'All' },
	{ key: 'unassigned', labelBn: 'অ্যাসাইন বাকি', labelEn: 'Unassigned' },
	{ key: 'active', labelBn: 'অ্যাক্টিভ', labelEn: 'Active' },
	{ key: 'done', labelBn: 'সম্পন্ন', labelEn: 'Done' },
	{ key: 'cancelled', labelBn: 'বাতিল', labelEn: 'Cancelled' }
];

export const PARCEL_CATEGORIES: Record<string, { bn: string; en: string }> = {
	document: { bn: 'ডকুমেন্ট', en: 'Document' },
	food: { bn: 'খাবার', en: 'Food' },
	electronics: { bn: 'ইলেকট্রনিক্স', en: 'Electronics' },
	medicine: { bn: 'ওষুধ', en: 'Medicine' },
	clothing: { bn: 'পোশাক', en: 'Clothing' },
	other: { bn: 'অন্যান্য', en: 'Other' }
};
