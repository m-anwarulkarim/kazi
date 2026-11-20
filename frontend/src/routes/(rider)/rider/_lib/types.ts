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
	metadata?: {
		handover_pin?: string;
		delivery_otp?: string;
	};
	delivery_address: string;
	delivery_note?: string;
	delivery_notes?: string;
	created_at: string;
	items?: OrderItem[];
	distance_km?: number;
}

export interface DriverProfile {
	id: string;
	status: string;
	rating_avg: number;
	total_deliveries: number;
	total_earnings: number;
	vehicle_type?: string;
	name?: string;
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
