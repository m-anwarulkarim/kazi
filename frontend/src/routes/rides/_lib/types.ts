export interface GeoPoint {
	lat: number;
	lng: number;
}

export interface RideTrip {
	id: string;
	status: string;
	vehicle_type: string;
	pickup_location?: GeoPoint;
	pickup_address?: string;
	dropoff_location?: GeoPoint;
	dropoff_address?: string;
	distance_meters?: number;
	duration_seconds?: number;
	base_fare?: number;
	surge_multiplier?: number;
	total_fare: number;
	payment_method?: string;
	driver_id?: string;
	rating_by_rider?: number;
	created_at: string;
	accepted_at?: string;
	picked_up_at?: string;
	completed_at?: string;
	cancelled_at?: string;
	cancel_reason?: string;
	cancelled_by?: string;
	metadata?: {
		start_pin?: string;
		estimated_minutes?: number;
		distance_km?: number;
	};
	driver?: {
		id: string;
		vehicle_type?: string;
		vehicle_number?: string;
		rating_avg?: number;
		current_location?: GeoPoint;
		user?: {
			full_name?: string;
			phone?: string;
		};
	};
}

export interface FareEstimate {
	base_fare: number;
	distance_fare: number;
	surge_multiplier: number;
	total_fare: number;
	estimated_minutes: number;
	distance_km: number;
}

export type CategoryTabKey = 'rides' | 'bike' | 'airport' | 'school';

export interface LocationSuggestion {
	display_name: string;
	lat: number;
	lng: number;
}
