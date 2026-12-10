export interface MerchantMembership {
	merchant_id: string;
	business_name: string;
	business_type?: string;
	role: string;
	is_owner: boolean;
	status: string;
	permissions: string[];
}

export interface User {
	id: string;
	full_name: string;
	phone: string;
	email?: string;
	role: string;
	available_roles?: string[];
	pending_roles?: string[];
	country_code?: string;
	currency?: string;
	avatar_url?: string;
	language?: string;
	is_verified: boolean;
	created_at: string;
	admin_roles?: string[];
	permissions?: string[];
	denied_permissions?: string[];
	scoped_country_ids?: string[];
	is_global_scope?: boolean;
	admin_status?: string;
	merchant_memberships?: MerchantMembership[];
}

export interface LinkedAccountInfo {
	id: string;
	user_id: string;
	full_name: string;
	phone: string;
	role: string;
	avatar_url?: string;
	label?: string;
	link_type: string;
	is_active: boolean;
}

export interface UserAddress {
	id: string;
	user_id: string;
	label: string;
	address_line: string;
	area?: string;
	city?: string;
	postal_code?: string;
	lat: number;
	lng: number;
	instructions?: string;
	is_default: boolean;
}

export interface Merchant {
	id: string;
	user_id: string;
	business_name: string;
	slug: string;
	business_type?: string;
	description?: string;
	logo_url?: string;
	cover_image_url?: string;
	phone?: string;
	email?: string;
	location: GeoPoint;
	full_address?: string;
	city_id?: string;
	zone_id?: string;
	commission_rate: number;
	is_verified: boolean;
	is_featured: boolean;
	status: string;
	rating_avg: number;
	rating_count: number;
	prep_time_avg?: number;
	operating_hours?: Record<string, unknown>;
	created_at: string;
}

export interface GeoPoint {
	lat: number;
	lng: number;
}

export interface ProductCategory {
	id: string;
	merchant_id: string;
	name: string;
	name_bn?: string;
	sort_order: number;
	is_active: boolean;
	products?: Product[];
}

export interface Product {
	id: string;
	merchant_id: string;
	category_id?: string;
	name: string;
	description?: string;
	sku?: string;
	price: number;
	compare_at_price?: number;
	cost_price?: number;
	dietary_tags?: string[];
	image_url?: string;
	is_available: boolean;
	track_stock: boolean;
	stock_quantity?: number;
	status: string;
	sort_order: number;
	addons?: ProductAddon[];
}

export interface ProductAddon {
	id: string;
	product_id: string;
	group_name: string;
	name: string;
	price: number;
	is_default: boolean;
	max_select: number;
}

export interface Order {
	id: string;
	user_id: string;
	merchant_id: string;
	driver_id?: string;
	order_number: string;
	order_type: string;
	status: OrderStatus;
	subtotal: number;
	delivery_fee: number;
	service_fee: number;
	discount_amount: number;
	tip_amount: number;
	total_amount: number;
	payment_method?: string;
	payment_status: string;
	delivery_address?: string;
	delivery_note?: string;
	scheduled_at?: string;
	estimated_delivery?: string;
	delivered_at?: string;
	cancelled_at?: string;
	cancel_reason?: string;
	metadata?: Record<string, unknown>;
	items?: OrderItem[];
	merchant?: Merchant;
	created_at: string;
}

export type OrderStatus =
	| 'pending'
	| 'confirmed'
	| 'preparing'
	| 'ready'
	| 'picked_up'
	| 'on_the_way'
	| 'delivered'
	| 'cancelled';

export interface OrderItem {
	id: string;
	order_id: string;
	product_id: string;
	product_name: string;
	quantity: number;
	unit_price: number;
	total_price: number;
	special_instructions?: string;
	selected_addons?: Record<string, unknown>;
}

export interface Payment {
	id: string;
	order_id?: string;
	user_id: string;
	amount: number;
	currency: string;
	method: string;
	gateway?: string;
	status: string;
	paid_at?: string;
	created_at: string;
}

export interface Wallet {
	id: string;
	user_id: string;
	balance: number;
	currency: string;
	is_active: boolean;
	daily_limit: number;
	monthly_limit?: number;
	created_at: string;
}

export interface WalletTransaction {
	id: string;
	wallet_id: string;
	type: string;
	amount: number;
	balance_after: number;
	reference_type?: string;
	reference_id?: string;
	description?: string;
	created_at: string;
}

export interface Driver {
	id: string;
	user_id: string;
	vehicle_type?: string;
	license_plate?: string;
	is_online: boolean;
	is_available: boolean;
	current_lat?: number;
	current_lng?: number;
	rating_avg: number;
	total_deliveries: number;
	status: string;
}

export interface Review {
	id: string;
	user_id: string;
	order_id: string;
	merchant_id?: string;
	target_type?: string;
	target_id: string;
	rating: number;
	comment?: string;
	is_verified: boolean;
	created_at: string;
}

export interface Notification {
	id: string;
	user_id: string;
	title: string;
	message: string;
	type: string;
	is_read: boolean;
	data?: Record<string, unknown>;
	created_at: string;
}

export interface SupportTicket {
	id: string;
	ticket_number: string;
	user_id: string;
	order_id?: string;
	subject?: string;
	description?: string;
	status: string;
	priority: string;
	category?: string;
	assigned_to?: string;
	created_at: string;
}

export interface Subscription {
	id: string;
	user_id: string;
	plan_id: string;
	status: string;
	billing_cycle?: string;
	current_period_start?: string;
	current_period_end?: string;
	created_at: string;
}

export interface SubscriptionPlan {
	id: string;
	name: string;
	name_bn?: string;
	price_monthly_bdt?: number;
	price_yearly_bdt?: number;
	benefits?: Record<string, unknown>;
}

export interface SearchResult {
	hits: unknown[];
	total_hits: number;
	processing_time_ms: number;
	query: string;
}

export interface Coupon {
	id: string;
	code: string;
	title?: string;
	discount_type: string;
	discount_value: number;
	min_order_amount?: number;
	max_discount?: number;
	is_active: boolean;
	expires_at?: string;
}

export interface FlashSale {
	id: string;
	title: string;
	description?: string;
	discount_percent: number;
	starts_at: string;
	ends_at: string;
	is_active: boolean;
}

export interface TrackingMessage {
	type: string;
	order_id: string;
	status?: string;
	driver_lat?: number;
	driver_lng?: number;
	eta_seconds?: number;
	message?: string;
	timestamp: number;
}
