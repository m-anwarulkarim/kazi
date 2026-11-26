/** Wire types of GET /admin/activities (see backend dto.go: ActivityResponse). */

export interface ActivityLog {
	id: string;
	user_id?: string;
	user_name: string;
	user_role: string;
	action: string;
	details: string;
	entity_type: string;
	entity_id: string;
	badge: string;
	badge_color: string;
	ip_address: string;
	created_at: string;
}

export interface TimelinePoint {
	iso?: string;
	date: string;
	count: number;
	orders: number;
	activities: number;
	revenue: number;
	is_highlight: boolean;
}

export interface ActivitySummary {
	orders_created: number;
	orders_confirmed: number;
	orders_delivered: number;
	orders_cancelled: number;
	orders_returned: number;
	calls_verified: number;
	total_revenue: number;
	total_activities: number;
}

export interface ActivityActor {
	id: string;
	name: string;
	role: string;
	count: number;
}

export interface ActivityResponse {
	activities: ActivityLog[];
	timeline: TimelinePoint[];
	summary: ActivitySummary;
	total: number;
	previous?: ActivitySummary | null;
	by_type?: { type: string; count: number }[];
	/** [weekday Monday=0][hour 0-23] */
	heatmap?: number[][];
	actors?: ActivityActor[];
	page?: number;
	limit?: number;
	has_more?: boolean;
	from?: string;
	to?: string;
	scope?: 'my' | 'storewide';
}

export type Scope = 'my' | 'storewide';
export type RangeKey = 'today' | 'yesterday' | '7days' | '30days' | 'this_month' | 'custom';

export interface ActivityFilters {
	scope: Scope;
	range: RangeKey;
	from: string; // YYYY-MM-DD, only for custom
	to: string;
	type: string; // '' = all
	actor: string; // '' = all (storewide only)
	search: string;
}

export const EMPTY_SUMMARY: ActivitySummary = {
	orders_created: 0,
	orders_confirmed: 0,
	orders_delivered: 0,
	orders_cancelled: 0,
	orders_returned: 0,
	calls_verified: 0,
	total_revenue: 0,
	total_activities: 0
};
