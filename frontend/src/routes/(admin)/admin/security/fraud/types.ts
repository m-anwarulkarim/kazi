export type AlertStatus = 'open' | 'investigating' | 'resolved' | 'dismissed';

export interface FraudAlert {
	id: string;
	user_id?: string | null;
	user_name?: string | null;
	user_phone?: string | null;
	order_id?: string | null;
	order_number?: string | null;
	alert_type: string;
	risk_score: number;
	details: Record<string, unknown> | string | null;
	status: AlertStatus;
	resolved_by?: string | null;
	resolved_by_name?: string | null;
	created_at: string;
	updated_at?: string;
}

export interface RuleBreakdownItem {
	rule: string;
	label: string;
	points: number;
	triggered: boolean;
}

export interface FraudScoreResult {
	risk_score: number;
	verdict: 'allow' | 'review' | 'block';
	block_threshold?: number;
	reasons?: string[];
	rule_breakdown?: RuleBreakdownItem[];
	alert_id?: string;
}

export interface SimulatorInput {
	amount_bdt: number;
	payment_method: 'cod' | 'bkash' | 'nagad' | 'card' | 'wallet';
	orders_last_10m: number;
	new_device: boolean;
	geo_distance_km: number;
	coupon_attempts_24h: number;
}

export interface SimulatorPreset {
	id: string;
	labelBn: string;
	labelEn: string;
	badgeBn: string;
	badgeEn: string;
	values: SimulatorInput;
}

export interface UserFraudProfile {
	user_id: string;
	total_orders: number;
	completed_orders: number;
	cancelled_orders: number;
	cancellation_pct: number;
	user_status: string;
	member_since: string;
	total_spent_bdt: number;
	fraud_alerts: number;
}
