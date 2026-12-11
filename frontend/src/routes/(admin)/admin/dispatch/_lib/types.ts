import type { AreaPreset } from '$lib/data/service-areas.svelte';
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
	current_active_orders?: number;
	max_capacity?: number;
	available_capacity?: number;
	fleet_type?: 'merchant_own' | 'kazi_system' | 'third_party' | string;
	merchant_id?: string | null;
	max_weight_kg?: number | null;
	home_zone_id?: string | null;
	current_dropoff_zone_id?: string | null;
	eta_free_at?: string | null;
	is_returning_home?: boolean;
	returning_home?: boolean;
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
	merchant_id?: string | null;
	total_amount?: number;
	/** ISO code of the order's money; rides and parcels are always in the base currency (BDT) */
	currency?: string;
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
export type EntityType = 'order' | 'ride' | 'parcel' | 'service';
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

/** Real presets: the active cities/zones the admin manages (see $lib/data/service-areas.svelte.ts). */
export function dhakaPresetsFromAreas(areas: readonly AreaPreset[]): DhakaPreset[] {
	return areas.map((a) => ({
		nameBn: a.bn,
		nameEn: a.en,
		addressBn: a.bn,
		addressEn: a.en,
		lat: a.lat,
		lng: a.lng,
		aliases: a.aliases
	}));
}

export const STATUS_CHIPS: { key: StatusFilter; labelBn: string; labelEn: string }[] = [
	{ key: 'all', labelBn: '', labelEn: 'All' },
	{ key: 'unassigned', labelBn: '', labelEn: 'Unassigned' },
	{ key: 'active', labelBn: '', labelEn: 'Active' },
	{ key: 'done', labelBn: '', labelEn: 'Done' },
	{ key: 'cancelled', labelBn: '', labelEn: 'Cancelled' }
];

export const PARCEL_CATEGORIES: Record<string, { bn: string; en: string }> = {
	document: { bn: '', en: 'Document' },
	food: { bn: '', en: 'Food' },
	electronics: { bn: '', en: 'Electronics' },
	medicine: { bn: '', en: 'Medicine' },
	clothing: { bn: '', en: 'Clothing' },
	other: { bn: '', en: 'Other' }
};
