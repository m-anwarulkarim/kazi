export interface CommissionRule {
	id: string;
	name: string;
	rule_type: 'global' | 'zone' | 'merchant' | 'category' | string;
	zone_id?: string | null;
	zone_name?: string | null;
	merchant_id?: string | null;
	merchant_name?: string | null;
	category_id?: string | null;
	category_name?: string | null;
	commission_pct: number;
	service_fee: number; // paisa
	min_order: number; // paisa
	is_active: boolean;
	priority: number;
	starts_at?: string | null;
	ends_at?: string | null;
	created_at: string;
}

export interface TargetZone {
	id: string;
	name: string;
}
export interface TargetMerchant {
	id: string;
	name: string;
}
export interface TargetCategory {
	id: string;
	name: string;
	name_bn?: string;
}
export interface RuleTargets {
	zones: TargetZone[];
	merchants: TargetMerchant[];
	categories: TargetCategory[];
}

export interface SimulationResult {
	matched_rule?: CommissionRule | null;
	fallback_used: boolean;
	order_amount_paisa: number;
	commission_pct: number;
	commission_amount_paisa: number;
	service_fee_paisa: number;
	net_to_merchant_paisa: number;
	evaluated_count?: number;
}
