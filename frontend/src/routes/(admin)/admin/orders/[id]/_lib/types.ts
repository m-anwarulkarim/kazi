export interface AssignedDriver {
	id: string;
	full_name?: string;
	phone?: string;
	vehicle_type?: string;
	vehicle_number?: string;
	status?: string;
	rating_avg?: number;
}

export interface StatusHistoryEntry {
	id: string | number;
	status: string;
	changed_by_role?: string;
	note?: string;
	created_at: string;
}

export interface OrderDetail {
	id: string | number;
	order_number: string;
	status: string;
	order_type?: string;
	call_status?: string;
	staff_notes?: string;
	handover_pin?: string;
	delivery_otp?: string;
	items_total: number;
	subtotal?: number;
	delivery_fee?: number;
	platform_fee?: number;
	service_fee?: number;
	tax_amount?: number;
	discount_amount?: number;
	discount?: number;
	promo_code?: string;
	rider_tip?: number;
	tip?: number;
	grand_total: number;
	total_amount?: number;
	currency?: string;
	payment_method: string;
	payment_status: string;
	delivery_address?: string;
	delivery_notes?: string;
	cancel_reason?: string;
	cancelled_by?: string;
	driver_id?: string | null;
	driver?: AssignedDriver | null;
	eta_extended_minutes?: number;
	eta_extension_reason?: string;
	admin_eta_override?: string;
	arrival_alert_minutes?: number;
	arrival_alert_sent_at?: string;
	status_history?: StatusHistoryEntry[];
	created_at: string;
	customer?: {
		total_orders?: number;
		return_count?: number;
		return_rate?: number;
		risk_level?: string;
		risk_color?: string;
		is_vip?: boolean;
		visitor_ip?: string;
		user_agent?: string;
	};
	customer_name?: string;
	customer_phone?: string;
	customer_email?: string;
	merchant_id?: string | null;
	restaurant_name?: string;
	merchant_name?: string;
	restaurant_phone?: string;
	merchant_phone?: string;
	restaurant_address?: string;
	merchant_address?: string;
	items: Array<{
		id: string | number;
		item_name: string;
		quantity: number;
		unit_price: number;
		subtotal: number;
		addons_text?: string;
		image_url?: string;
	}>;
	consignment?: {
		id: string | number;
		order_id: string | number;
		courier_name: string;
		consignment_id: string;
		tracking_code: string;
		courier_status: string;
		cod_amount: number;
		courier_charge: number;
		created_at: string;
	};
}

export interface FleetDriverOption {
	id: string;
	status: string;
	full_name?: string;
	phone?: string;
	vehicle_type?: string;
	vehicle_number?: string;
	rating_avg?: number;
	user?: { full_name?: string; phone?: string };
	/** from GET /admin/dispatch/drivers?entity_type=order&entity_id=… */
	distance_km?: number | null;
	location_age_sec?: number | null;
	active_total?: number;
	max_capacity?: number;
	available_capacity?: number;
	assignable?: boolean;
	unassignable_reason?: string | null;
}
