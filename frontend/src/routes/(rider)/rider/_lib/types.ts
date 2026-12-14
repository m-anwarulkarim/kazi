export interface OrderItem {
	id: string;
	item_name?: string;
	product_name?: string;
	quantity: number;
	unit_price: number;
	total_price: number;
}

export interface Order {
	id: string;
	order_number: string;
	customer_id?: string;
	restaurant_id?: string;
	merchant_id?: string;
	merchant?: {
		id?: string;
		business_name?: string;
		full_address?: string;
		address?: string;
		phone?: string;
	};
	rider_id?: string;
	status: string;
	items_total?: number;
	delivery_fee?: number;
	grand_total: number;
	total_amount?: number;
	payment_method: string;
	payment_status?: string;
	handover_pin?: string;
	delivery_otp?: string;
	dropoff_mode?: string;
	delivery_photo_url?: string;
	estimated_prep_time?: number;
	estimated_delivery_time?: number;
	metadata?: {
		handover_pin?: string;
		delivery_otp?: string;
		arrived_at_restaurant_at?: string;
	};
	delivery_address: string;
	delivery_note?: string;
	delivery_notes?: string;
	route_sequence?: number;
	pickup_lat?: number | null;
	pickup_lng?: number | null;
	dropoff_lat?: number | null;
	dropoff_lng?: number | null;
	created_at: string;
	items?: OrderItem[];
	distance_km?: number;
	/** Root vertical (food_delivery / grocery_retail / pharmacy_health / rides_mobility / parcel_courier). */
	vertical?: { id?: string; slug?: string; name?: string } | null;
	vertical_slug?: string;
	/** Leaf service (restaurant, pharmacy, grocery, ...) -- narrower than vertical_slug when present. */
	service_slug?: string;
}

export interface DispatchOffer {
	id: string;
	order_id: string;
	driver_id: string;
	status: string;
	score: number;
	distance_km: number;
	offered_at: string;
	expires_at: string;
	attempt: number;
	order_number?: string;
	merchant_name?: string;
	merchant_address?: string;
	delivery_address?: string;
	total_amount?: number;
	delivery_fee?: number;
	payment_method?: string;
	estimated_prep_time?: number;
}

export interface DriverProfile {
	id: string;
	status: string;
	rating_avg: number;
	total_deliveries: number;
	total_earnings: number;
	vehicle_type?: string;
	name?: string;
	max_concurrent_orders?: number;
	current_active_orders?: number;
	base_lat?: number;
	base_lng?: number;
	assigned_lat?: number | null;
	assigned_lng?: number | null;
	assigned_label?: string | null;
	assigned_at?: string | null;
	// Country & zone binding (set by riderDuty.load(), see rider-duty.svelte.ts).
	country_id?: string;
	country_code?: string;
	zone_id?: string | null;
	zone_name?: string;
	assigned_zone_ids?: string[];
}

export interface PreferredArea {
	id: string;
	zone_id?: string;
	label?: string;
	center_lat: number;
	center_lng: number;
	radius_km: number;
	priority: number;
	is_active: boolean;
	created_at: string;
}

export interface ReturnPoint {
	id: string;
	zone_id: string;
	zone_name: string;
	name: string;
	name_bn?: string;
	lat: number;
	lng: number;
	capacity: number;
	is_active: boolean;
	current_drivers: number;
}

export interface DeliveryIncident {
	id: string;
	order_id?: string;
	type: string;
	severity: string;
	description?: string;
	status: string;
	resolution?: string;
	created_at: string;
}

export interface EarningsSummary {
	today_earnings: number;
	today_deliveries: number;
	today_tips: number;
	week_earnings: number;
	week_deliveries: number;
}

export interface DeliveryHistory {
	id: string;
	order_number: string;
	delivery_address: string;
	merchant?: {
		business_name?: string;
	};
	grand_total: number;
	total_amount?: number;
	created_at: string;
	delivered_at?: string;
	status: string;
	tip_amount?: number;
}
