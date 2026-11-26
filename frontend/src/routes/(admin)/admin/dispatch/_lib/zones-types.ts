/** GET /admin/dispatch/zones */
export interface DispatchZone {
	id: string;
	name: string;
	type?: string | null;
	assigned_drivers: number;
	surge_active: boolean;
	surge_expires_at?: string | null;
}

/** GET /admin/drivers/{driverId}/zones */
export interface DriverZoneAssignment {
	id: string;
	name: string;
	is_primary: boolean;
}

/** GET /admin/drivers/{driverId}/zone-overrides */
export interface DriverZoneOverride {
	id: string;
	zone_id?: string | null;
	zone_name?: string | null;
	reason?: string | null;
	valid_until?: string | null;
	revoked_at?: string | null;
	created_at: string;
}

/** GET /admin/dispatch/zones/surge-status */
export interface ZoneSurgeStatus {
	zone_id: string;
	zone_name: string;
	is_active: boolean;
	activated_by?: string | null;
	reason?: string | null;
	activated_at?: string | null;
	expires_at?: string | null;
}

/** GET /admin/drivers/{driverId}/zone-violations and /admin/dispatch/zone-violations */
export interface DriverZoneViolation {
	id: string;
	driver_id: string;
	driver_name: string;
	driver_phone: string;
	lat: number;
	lng: number;
	nearest_zone_name?: string | null;
	distance_km_outside?: number | null;
	detected_at: string;
	reviewed: boolean;
}
