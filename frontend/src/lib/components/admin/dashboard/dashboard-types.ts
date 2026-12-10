/** Shapes returned by the admin APIs the dashboard reads. Kept in one place so the data store,
 *  the pure metric helpers and the widgets agree on them. */

export interface MetricStat {
	value: string;
	label: string;
	change_text: string;
	is_positive: boolean;
	raw_number: number;
}

export interface CourierBanner {
	provider: string;
	available_bal: number;
	today_bookings: number;
	in_transit: number;
	delivered_today: number;
	net_cod_amount: number;
	last_synced_at: string;
	api_connected?: boolean;
	mode?: string;
	active_providers?: string[];
}

export interface SalesPoint {
	date: string;
	day: string;
	sales: number;
	orders: number;
}

export interface StatusCount {
	status: string;
	count: number;
	color: string;
}

export interface RecentOrder {
	id: number | string;
	order_number: string;
	customer_name: string;
	customer_phone: string;
	restaurant_name?: string;
	merchant_name?: string;
	grand_total?: number;
	total_amount?: number;
	payment_method: string;
	payment_status: string;
	status: string;
	call_status?: string;
	order_type: string;
	created_at: string;
}

export interface OverviewData {
	total_revenue?: MetricStat;
	platform_commission?: MetricStat;
	active_stores?: MetricStat;
	online_riders?: MetricStat;
	online_drivers?: MetricStat;
	courier_banner?: CourierBanner;
	sales_trend?: SalesPoint[];
	status_breakdown?: StatusCount[];
	recent_orders?: RecentOrder[];
}

export interface FleetDriver {
	id: string;
	status: 'online' | 'busy' | 'offline' | string;
	current_location?: { lat: number; lng: number } | null;
	last_location_update?: string | null;
	active_total?: number;
	current_active_orders?: number;
	fleet_type?: string;
	max_weight_kg?: number;
	eta_free_at?: string | null;
	home_zone_id?: string | null;
	current_dropoff_zone_id?: string | null;
	is_returning_home?: boolean;
	user?: { full_name?: string } | null;
}

export type ActionKey = 'merchants' | 'refunds' | 'tickets' | 'approvals' | 'alerts';
/** null = the count could not be loaded (shown as "unavailable", never as 0). */
export type ActionCounts = Record<ActionKey, number | null>;

export interface SecuritySnapshot {
	threatsToday: number;
	waf: string;
}
