export interface AddressItem {
	id: string;
	label: string;
	address_line?: string;
	full_address?: string;
	street?: string;
	area?: string;
	city?: string;
	state?: string;
	postal_code?: string;
	floor_unit?: string;
	building_name?: string;
	landmark?: string;
	safe_place_note?: string;
	country?: string;
	location?: { lat: number; lng: number };
	lat?: number;
	lng?: number;
	latitude?: number;
	longitude?: number;
	delivery_instructions?: string;
	is_default: boolean;
	created_at?: string;
}

export interface UserProfile {
	id: string;
	full_name: string;
	phone: string;
	email: string;
	avatar_url: string;
	role: string;
	available_roles?: string[];
	pending_roles?: string[];
	is_active: boolean;
	is_verified: boolean;
	is_vip: boolean;
	addresses?: AddressItem[];
	next_of_kin_name?: string;
	next_of_kin_phone?: string;
}

export interface OrderItemDetail {
	id: string;
	item_name: string;
	quantity: number;
	unit_price: number;
}

export interface CustomerOrder {
	id: string;
	order_number: string;
	invoice_number?: string;
	status: string;
	grand_total: number;
	payment_method: string;
	payment_status: string;
	handover_pin: string;
	delivery_otp: string;
	delivery_address: string;
	delivery_notes?: string;
	created_at: string;
	items?: OrderItemDetail[];
	merchant_id?: string;
	driver_id?: string;
	rating_customer?: number;
	merchant?: { business_name?: string };
}

export type { RideTrip } from '../../rides/_lib/types';

export type FoodpandaTab =
	| 'orders'
	| 'rides'
	| 'profile'
	| 'addresses'
	| 'wallet'
	| 'vouchers'
	| 'rewards'
	| 'referrals'
	| 'help'
	| 'settings';
