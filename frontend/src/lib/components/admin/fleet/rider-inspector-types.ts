export interface RiderWorkingZone {
	id: string;
	name: string;
	city?: string;
	is_primary: boolean;
}

export interface ZoneOptionItem {
	id: string;
	name: string;
	city_name?: string;
}

export interface RiderZonesUpdateResult {
	driver_id: string;
	zone_id: string | null;
	working_zones: RiderWorkingZone[];
	max_concurrent_orders: number;
}

export interface InspectorCargoItem {
	name: string;
	quantity: number;
	variant_or_unit?: string;
}

export interface InspectorActiveJob {
	id: string;
	kind: string;
	job_type?: 'delivery' | 'parcel' | 'ride' | string;
	vertical?: string;
	ref: string;
	order_number?: string;
	status: string;
	route_sequence: number;
	merchant_id?: string | null;
	merchant_name?: string;
	pickup_label: string;
	pickup_address?: string;
	pickup_lat?: number | null;
	pickup_lng?: number | null;
	customer_name?: string;
	customer_phone?: string;
	dropoff_label: string;
	dropoff_address?: string;
	dropoff_lat?: number | null;
	dropoff_lng?: number | null;
	total_amount?: number;
	currency?: string;
	payment_method?: string;
	payment_status?: string;
	item_count?: number;
	items?: InspectorCargoItem[];
	href: string;
}

export interface RiderPlannedWaypoint {
	id: string;
	zone_id?: string | null;
	label: string;
	note?: string;
	lat: number;
	lng: number;
	sequence_order: number;
	status: string;
}

export interface PendingMapJob {
	id: string;
	kind?: 'order' | 'ride';
	order_number: string;
	status: string;
	merchant_name: string;
	customer_name: string;
	delivery_address: string;
	pickup_lat?: number | null;
	pickup_lng?: number | null;
	dropoff_lat?: number | null;
	dropoff_lng?: number | null;
	total_amount: number;
	currency: string;
	item_count?: number;
	created_at: string;
}

export interface InspectorRiderData {
	id: string;
	user_id?: string;
	name: string;
	phone?: string;
	vehicle_type?: string;
	status?: string;
	is_online?: boolean;
	zone_id?: string | null;
	zone_name?: string;
	assigned_label?: string | null;
	lat?: number | null;
	lng?: number | null;
	max_concurrent_orders?: number;
	max_capacity?: number;
	working_zones?: RiderWorkingZone[];
	active_jobs?: InspectorActiveJob[];
	planned_waypoints?: RiderPlannedWaypoint[];
}

export function sanitizeTel(phone?: string): string {
	return (phone || '').replace(/[^+\d]/g, '');
}
