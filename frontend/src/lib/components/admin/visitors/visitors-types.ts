/** Wire types of the visitor analytics endpoints (backend dto.go / dto_visitors.go). */

export interface NameShare {
	name: string;
	count: number;
	percentage: number;
}

export interface VisitorStats {
	live_online_count: number;
	unique_visitors_count: number;
	pageviews_count: number;
	conversion_rate_pct: number;
	orders_placed?: number;
	device_breakdown: {
		desktop: number;
		mobile: number;
		tablet: number;
		desktop_pct: number;
		mobile_pct: number;
		tablet_pct: number;
	};
	session_funnel?: { visit: number; content: number; cart: number; checkout: number };
	previous?: { unique_visitors: number; pageviews: number; orders: number; conversion_rate_pct: number } | null;
	trend?: { ts: string; pageviews: number; sessions: number }[];
	engagement?: { avg_session_sec: number; bounce_pct: number; pages_per_session: number };
	browsers?: NameShare[];
	os_list?: NameShare[];
	entry_pages?: { path: string; sessions: number }[];
	live_now?: { path: string; name: string; device: string; location: string; seen_at: string }[];
	traffic_sources: { name: string; count: number; percentage: number; color: string }[];
	popular_pages: { name: string; path: string; views: number }[];
	geo_locations: { name: string; country: string; visitors: number; percentage: number }[];
	range_from?: string;
	range_to?: string;
}

export interface VisitorEvent {
	id: string;
	session_id: string;
	ip_address: string;
	path_name: string;
	path_url: string;
	event_type: string;
	traffic_source: string;
	device_type: string;
	browser: string;
	os: string;
	location: string;
	country: string;
	is_blocked: boolean;
	duration_sec: number;
	created_at: string;
}

export interface VisitorEventsPage {
	items: VisitorEvent[];
	total: number;
	page: number;
	limit: number;
	has_more: boolean;
}

export type VisitorRange = 'today' | 'yesterday' | '7days' | '30days' | 'this_month';
export type DeviceFilter = '' | 'mobile' | 'desktop' | 'tablet';
export type BlockedFilter = '' | 'yes' | 'no';

export interface VisitorFilters {
	range: VisitorRange;
	search: string;
	device: DeviceFilter;
	source: string;
	blocked: BlockedFilter;
}

export const EMPTY_STATS: VisitorStats = {
	live_online_count: 0,
	unique_visitors_count: 0,
	pageviews_count: 0,
	conversion_rate_pct: 0,
	device_breakdown: { desktop: 0, mobile: 0, tablet: 0, desktop_pct: 0, mobile_pct: 0, tablet_pct: 0 },
	traffic_sources: [],
	popular_pages: [],
	geo_locations: []
};
