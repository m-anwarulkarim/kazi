import { api } from '$lib/api';
import {
	EMPTY_STATS,
	type BlockedFilter,
	type DeviceFilter,
	type VisitorEvent,
	type VisitorEventsPage,
	type VisitorFilters,
	type VisitorRange,
	type VisitorStats
} from './visitors-types';

const POLL_MS = 15_000;
const PAGE_SIZE = 25;
const EXPORT_PAGE = 100;
const EXPORT_MAX = 1000;

export const RANGES: VisitorRange[] = ['today', 'yesterday', '7days', '30days', 'this_month'];
const DEVICES: DeviceFilter[] = ['', 'mobile', 'desktop', 'tablet'];
const BLOCKED: BlockedFilter[] = ['', 'yes', 'no'];

export const DEFAULT_FILTERS: VisitorFilters = { range: 'today', search: '', device: '', source: '', blocked: '' };

/** The URL is untrusted: every field is checked against a whitelist or length cap. */
export function filtersFromUrl(sp: URLSearchParams): VisitorFilters {
	const range = sp.get('range') as VisitorRange;
	const device = (sp.get('device') ?? '') as DeviceFilter;
	const blocked = (sp.get('blocked') ?? '') as BlockedFilter;
	return {
		range: RANGES.includes(range) ? range : DEFAULT_FILTERS.range,
		device: DEVICES.includes(device) ? device : '',
		blocked: BLOCKED.includes(blocked) ? blocked : '',
		source: (sp.get('source') ?? '').slice(0, 50),
		search: (sp.get('q') ?? '').slice(0, 100)
	};
}

export function filtersToParams(f: VisitorFilters): URLSearchParams {
	const sp = new URLSearchParams();
	if (f.range !== DEFAULT_FILTERS.range) sp.set('range', f.range);
	if (f.device) sp.set('device', f.device);
	if (f.source) sp.set('source', f.source);
	if (f.blocked) sp.set('blocked', f.blocked);
	if (f.search.trim()) sp.set('q', f.search.trim());
	return sp;
}

function eventsQuery(f: VisitorFilters, page: number, limit: number): string {
	const qs = new URLSearchParams({ range: f.range, page: String(page), limit: String(limit) });
	if (f.device) qs.set('device', f.device);
	if (f.source) qs.set('source', f.source);
	if (f.blocked) qs.set('blocked', f.blocked);
	if (f.search.trim()) qs.set('search', f.search.trim());
	return qs.toString();
}

/**
 * Reactive state for /admin/visitors. Filters are the source of truth and mirror into the URL.
 * Stats and events load independently (one failing never blanks the other); a request token drops
 * out-of-order responses; polling pauses while the tab is hidden.
 */
export class VisitorsState {
	filters = $state<VisitorFilters>({ ...DEFAULT_FILTERS });
	stats = $state<VisitorStats>({ ...EMPTY_STATS });
	statsLoaded = $state(false);
	statsFailed = $state(false);
	events = $state<VisitorEvent[]>([]);
	total = $state(0);
	page = $state(1);
	hasMore = $state(false);
	eventsLoading = $state(true);
	eventsFailed = $state(false);
	loadingMore = $state(false);
	lastUpdated = $state<Date | null>(null);

	#statsToken = 0;
	#eventsToken = 0;
	#timer: ReturnType<typeof setInterval> | undefined;
	#searchTimer: ReturnType<typeof setTimeout> | undefined;
	#onSync: ((sp: URLSearchParams) => void) | undefined;

	constructor(initial: VisitorFilters, onSync?: (sp: URLSearchParams) => void) {
		this.filters = { ...initial };
		this.#onSync = onSync;
	}

	async loadStats() {
		const token = ++this.#statsToken;
		try {
			const res = await api.get<VisitorStats>(`/admin/visitors/stats?range=${encodeURIComponent(this.filters.range)}`);
			if (token !== this.#statsToken) return;
			if (res.success && res.data) {
				this.stats = { ...EMPTY_STATS, ...res.data };
				this.statsLoaded = true;
				this.statsFailed = false;
				this.lastUpdated = new Date();
			} else this.statsFailed = true;
		} catch {
			if (token === this.#statsToken) this.statsFailed = true;
		}
	}

	async loadEvents(opts: { silent?: boolean } = {}) {
		const token = ++this.#eventsToken;
		if (!opts.silent || this.events.length === 0) this.eventsLoading = true;
		try {
			const res = await api.get<VisitorEventsPage>(`/admin/visitors/events?${eventsQuery(this.filters, 1, PAGE_SIZE)}`);
			if (token !== this.#eventsToken) return;
			if (res.success && res.data) {
				this.events = Array.isArray(res.data.items) ? res.data.items : [];
				this.total = res.data.total ?? this.events.length;
				this.page = 1;
				this.hasMore = !!res.data.has_more;
				this.eventsFailed = false;
			} else this.eventsFailed = true;
		} catch {
			if (token === this.#eventsToken) this.eventsFailed = true;
		} finally {
			if (token === this.#eventsToken) this.eventsLoading = false;
		}
	}

	async loadMore() {
		if (this.loadingMore || !this.hasMore) return;
		const token = this.#eventsToken;
		this.loadingMore = true;
		try {
			const next = this.page + 1;
			const res = await api.get<VisitorEventsPage>(`/admin/visitors/events?${eventsQuery(this.filters, next, PAGE_SIZE)}`);
			if (token !== this.#eventsToken || !res.success || !res.data) return;
			const seen = new Set(this.events.map((e) => e.id));
			this.events = [...this.events, ...(res.data.items ?? []).filter((e) => !seen.has(e.id))];
			this.page = next;
			this.hasMore = !!res.data.has_more;
		} catch {
			/* keep the rows we have; the button stays available */
		} finally {
			this.loadingMore = false;
		}
	}

	refresh(opts: { silent?: boolean } = {}) {
		return Promise.all([this.loadStats(), this.loadEvents(opts)]);
	}

	/** Applies a filter change, syncs the URL and reloads what depends on it. */
	set(patch: Partial<VisitorFilters>) {
		const rangeChanged = patch.range !== undefined && patch.range !== this.filters.range;
		this.filters = { ...this.filters, ...patch };
		this.#onSync?.(filtersToParams(this.filters));
		if (rangeChanged) void this.loadStats();
		void this.loadEvents();
	}

	setSearch(value: string) {
		this.filters = { ...this.filters, search: value };
		clearTimeout(this.#searchTimer);
		this.#searchTimer = setTimeout(() => this.set({ search: value }), 300);
	}

	get hasActiveFilters() {
		const f = this.filters;
		return !!(f.search.trim() || f.device || f.source || f.blocked);
	}

	async fetchForExport(): Promise<VisitorEvent[]> {
		const out: VisitorEvent[] = [];
		for (let page = 1; out.length < EXPORT_MAX; page++) {
			const res = await api.get<VisitorEventsPage>(`/admin/visitors/events?${eventsQuery(this.filters, page, EXPORT_PAGE)}`);
			if (!res.success || !res.data) break;
			out.push(...(res.data.items ?? []));
			if (!res.data.has_more) break;
		}
		return out.slice(0, EXPORT_MAX);
	}

	start(): () => void {
		void this.refresh();
		this.#timer = setInterval(() => document.visibilityState === 'visible' && void this.refresh({ silent: true }), POLL_MS);
		const onVisible = () => {
			const age = this.lastUpdated ? Date.now() - this.lastUpdated.getTime() : Infinity;
			if (document.visibilityState === 'visible' && age > POLL_MS) void this.refresh({ silent: true });
		};
		document.addEventListener('visibilitychange', onVisible);
		return () => {
			clearInterval(this.#timer);
			clearTimeout(this.#searchTimer);
			document.removeEventListener('visibilitychange', onVisible);
			this.#statsToken++;
			this.#eventsToken++;
		};
	}
}
