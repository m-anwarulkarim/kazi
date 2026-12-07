/**
 * Shared TypeScript models and defaults for the Admin Loyalty & Gamification Hub
 * (/admin/loyalty).
 */

/** Aggregated platform-wide loyalty metrics returned by GET /admin/loyalty/stats. */
export interface LoyaltyStats {
	total_members: number;
	active_members: number;
	family_pooled_members: number;
	available_points_sum: number;
	lifetime_points_sum: number;
	total_tiers: number;
	total_challenges: number;
	active_challenges: number;
	total_completions: number;
	total_rewards_claimed: number;
	points_issued_30d: number;
	points_redeemed_30d: number;
}

/** Membership tier configuration with minimum threshold, earning multiplier, and perks. */
export interface LoyaltyTier {
	id: string;
	name: string;
	name_bn?: string | null;
	min_points: number;
	multiplier: number;
	benefits?: string[] | string | null;
	sort_order: number;
	member_count?: number;
}

/** Gamification mission/challenge definition and participation counters. */
export interface Challenge {
	id: string;
	title: string;
	title_bn?: string | null;
	description?: string | null;
	type: string;
	target_action: string;
	target_value: number;
	reward_points: number;
	is_active: boolean;
	starts_at?: string | null;
	ends_at?: string | null;
	created_at?: string;
	participants_count?: number;
	completed_count?: number;
	claimed_count?: number;
}

/** Member loyalty account row displayed in the Members & Points tab. */
export interface LoyaltyAccountRow {
	account_id: string;
	user_id: string;
	full_name: string;
	phone?: string | null;
	email?: string | null;
	tier_id?: string | null;
	tier_name: string;
	tier_name_bn?: string | null;
	available_points: number;
	lifetime_points: number;
	family_pooled: boolean;
	updated_at: string;
}

/** Immutable audit ledger row for earned, redeemed, and adjusted loyalty points. */
export interface LoyaltyTransactionRow {
	id: string;
	account_id: string;
	user_id: string;
	full_name: string;
	phone?: string | null;
	type: string;
	points: number;
	balance_after: number;
	reference_type?: string | null;
	description?: string | null;
	created_at: string;
}

/** Initial zeroed stats state before the first API response resolves. */
export const DEFAULT_LOYALTY_STATS: LoyaltyStats = {
	total_members: 0,
	active_members: 0,
	family_pooled_members: 0,
	available_points_sum: 0,
	lifetime_points_sum: 0,
	total_tiers: 0,
	total_challenges: 0,
	active_challenges: 0,
	total_completions: 0,
	total_rewards_claimed: 0,
	points_issued_30d: 0,
	points_redeemed_30d: 0
};
