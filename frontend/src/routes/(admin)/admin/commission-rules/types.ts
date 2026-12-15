export interface CommissionTier {
	min_amount: number; // minor units
	max_amount: number | null; // minor units, null = unbounded
	rate_type: 'percentage' | 'flat_amount';
	rate_value: number; // % (0..100) for percentage, minor units for flat_amount
}

export interface CommissionRule {
	id: string;
	name: string;
	rule_type: 'product' | 'category' | 'merchant' | 'zone' | 'city' | 'country' | 'global' | string;
	calc_type?: 'percentage' | 'flat_amount' | 'tiered' | string;
	tier_basis?: 'amount' | 'quantity' | string;
	flat_amount?: number; // minor units
	apply_per?: 'order' | 'item' | string;
	tiers?: CommissionTier[];
	country_id?: string | null;
	country_name?: string | null;
	country_code?: string | null;
	city_name?: string | null;
	zone_id?: string | null;
	zone_name?: string | null;
	merchant_id?: string | null;
	merchant_name?: string | null;
	merchant_logo?: string | null;
	currency?: string | null;
	category_id?: string | null;
	category_name?: string | null;
	product_id?: string | null;
	product_name?: string | null;
	product_category_id?: string | null;
	product_category_name?: string | null;
	commission_pct: number;
	service_fee: number; // minor units
	min_order: number; // minor units
	is_active: boolean;
	priority: number;
	starts_at?: string | null;
	ends_at?: string | null;
	created_at: string;
}

export interface TargetZone {
	id: string;
	name: string;
	city_name?: string;
	currency?: string;
}
export interface TargetMerchant {
	id: string;
	name: string;
	logo_url?: string;
	business_type?: string;
	zone_id?: string | null;
	zone_name?: string;
	currency?: string;
	commission_rate?: number;
}
export interface TargetCategory {
	id: string;
	name: string;
	name_bn?: string;
	icon_url?: string;
	vertical_slug?: string;
}
export interface TargetProduct {
	id: string;
	merchant_id: string;
	merchant_name?: string;
	category_id?: string | null;
	name: string;
	image_url?: string;
	currency?: string;
	price: number; // minor units
}
export interface TargetProductCategory {
	id: string;
	merchant_id: string;
	merchant_name?: string;
	name: string;
	icon_url?: string;
}

export interface TargetCountry {
	id: string;
	code: string;
	name: string;
	currency_code?: string;
}
export interface TargetCity {
	name: string;
	country_code?: string;
	currency?: string;
}

export interface RuleTargets {
	countries?: TargetCountry[];
	cities?: TargetCity[];
	zones: TargetZone[];
	merchants: TargetMerchant[];
	categories: TargetCategory[];
	products?: TargetProduct[];
	product_categories?: TargetProductCategory[];
}

export interface CommissionLineBreakdown {
	order_item_id?: string;
	product_id?: string;
	product_category_id?: string;
	name?: string;
	quantity: number;
	line_total: number;
	rule_id?: string;
	rule_name: string;
	scope: string;
	calc_type: string;
	apply_per: string;
	rate_label: string;
	commission_amount: number;
}

export interface SimulationResult {
	matched_rule?: CommissionRule | null;
	fallback_used: boolean;
	fallback_source?: string;
	order_amount_paisa: number;
	commission_pct: number;
	commission_amount_paisa: number;
	service_fee_paisa: number;
	net_to_merchant_paisa: number;
	evaluated_count?: number;
	is_hybrid?: boolean;
	winning_scope?: string;
	winning_rule_name?: string;
	lines?: CommissionLineBreakdown[];
}

export interface MerchantCommissionRequest {
	id: string;
	merchant_id: string;
	merchant_name?: string;
	requested_by: string;
	requester_name?: string;
	scope: 'merchant' | 'category' | 'product' | string;
	category_id?: string | null;
	category_name?: string | null;
	product_id?: string | null;
	product_name?: string | null;
	proposed_calc_type: 'percentage' | 'flat_amount' | 'tiered' | string;
	proposed_tier_basis?: 'amount' | 'quantity' | string;
	proposed_pct?: number | null;
	proposed_flat_amount: number;
	proposed_apply_per: 'order' | 'item' | string;
	proposed_tiers?: CommissionTier[];
	reason: string;
	status: 'pending' | 'approved' | 'rejected' | 'countered' | string;
	admin_note?: string | null;
	reviewed_at?: string | null;
	applied_rule_id?: string | null;
	created_at: string;
}
