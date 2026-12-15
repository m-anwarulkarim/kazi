import type {
	InspectorActiveJob,
	PendingMapJob,
	RiderPlannedWaypoint,
	RiderWorkingZone
} from '$lib/components/admin/fleet/rider-inspector-types';

export type { PendingMapJob, RiderPlannedWaypoint };

export interface CityRow {
	id: string;
	name: string;
	slug?: string;
	is_active?: boolean;
	center_lat?: number | null;
	center_lng?: number | null;
}

export interface ZoneRow {
	id: string;
	city_id: string;
	city_name: string;
	name: string;
	type: 'area' | 'district' | 'micro_zone' | 'delivery_hex' | string;
	is_active: boolean;
	store_count?: number;
	driver_count?: number;
	return_point_count?: number;
	excluded_count?: number;
	included_count?: number;
	lat?: number | null;
	lng?: number | null;
	avg_radius_km?: number;
	boundary_geojson?: string;
	created_at?: string;
}

export interface PostcodeRule {
	id: string;
	postcode: string;
	address_label: string;
	rule_type: 'auto' | 'include' | 'exclude';
	reason: string;
	lat?: number;
	lng?: number;
}

export interface AssignedDriver {
	driver_id: string;
	name: string;
	phone: string;
	vehicle_type: string;
	is_online: boolean;
	status: string;
}

export interface ReturnPoint {
	id: string;
	zone_id: string;
	name: string;
	name_bn: string;
	lat: number;
	lng: number;
	capacity: number;
	is_active: boolean;
	assigned_drivers: AssignedDriver[];
}

export interface ZoneDriver {
	id: string;
	name: string;
	phone: string;
	vehicle_type: string;
	is_online: boolean;
	in_this_zone: boolean;
	return_point_id?: string | null;
	return_point_name?: string;
}

export interface LiveFleetRider {
	id: string;
	user_id?: string;
	name: string;
	phone: string;
	vehicle_type: string;
	is_online: boolean;
	status: string;
	zone_id?: string | null;
	zone_name?: string;
	working_zones?: RiderWorkingZone[];
	lat?: number | null;
	lng?: number | null;
	assigned_lat?: number | null;
	assigned_lng?: number | null;
	assigned_label?: string;
	active_order_count?: number;
	max_capacity?: number;
	max_concurrent_orders?: number;
	active_jobs?: InspectorActiveJob[];
	planned_waypoints?: RiderPlannedWaypoint[];
	order_id?: string | null;
	order_number?: string;
	order_status?: string;
	route_sequence?: number;
	pickup_name?: string;
	pickup_lat?: number | null;
	pickup_lng?: number | null;
	dropoff_address?: string;
	dropoff_lat?: number | null;
	dropoff_lng?: number | null;
	heading?: number | null;
	speed?: number | null;
	last_updated_at?: string | null;
}

export interface ZoneAddressEntry {
	id: string;
	zone_id: string;
	road_name: string;
	road_name_bn?: string;
	highway_type?: string;
	entry_type?: 'road' | 'area' | 'building' | 'postcode' | string;
	postcode?: string;
	lat?: number | null;
	lng?: number | null;
	source?: string;
}

export interface ZoneMapStoreItem {
	id: string;
	business_name: string;
	business_type?: string;
	status?: string;
	zone_id?: string | null;
	zone_name?: string;
	country_id?: string | null;
	lat: number;
	lng: number;
	full_address?: string;
	phone?: string;
	owner_name?: string;
	user_id?: string;
}

export type DrawTool = 'select' | 'circle' | 'rectangle' | 'polygon' | 'freehand' | 'edit' | 'move';
export type MapStyleKey = 'street' | 'satellite' | 'hybrid' | 'dark';
export type StatusFilter = 'all' | 'active' | 'inactive';
export type InspectorTab = 'details' | 'postcodes' | 'return_points' | 'drivers';

export interface ZoneDraftShape {
	/** [lat, lng] ring points (unclosed, >= 3 points) */
	points: [number, number][];
	/** Optional circle metadata when drawn with Circle tool */
	circle?: {
		center: [number, number];
		radiusMeters: number;
	} | null;
}

export const ZONE_TYPES: {
	value: string;
	bn: string;
	en: string;
	color: string;
}[] = [
	{ value: 'area', bn: '', en: 'Area', color: '#10b981' },
	{ value: 'district', bn: '', en: 'District', color: '#3b82f6' },
	{ value: 'micro_zone', bn: '', en: 'Micro Zone', color: '#8b5cf6' },
	{ value: 'delivery_hex', bn: '', en: 'Delivery Hex', color: '#f59e0b' }
];

export const CITY_CENTER_PRESETS: Record<string, [number, number]> = {
	dhaka: [23.8103, 90.4125],
	nilphamari: [25.9318, 88.8561],
	rangpur: [25.7439, 89.2752],
	chattogram: [22.3569, 91.7832],
	chittagong: [22.3569, 91.7832],
	sylhet: [24.8949, 91.8687],
	rajshahi: [24.3745, 88.6042],
	khulna: [22.8456, 89.5403],
	barishal: [22.701, 90.3535],
	mymensingh: [24.7471, 90.4203],
	saidpur: [25.7785, 88.8976],
	domar: [26.0981, 88.8286]
};
