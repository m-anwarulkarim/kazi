import { api } from '$lib/api';
import {
	EMPTY_SUMMARY,
	type ActivityFilters,
	type ActivityLog,
	type ActivityResponse,
	type RangeKey,
	type Scope
} from './activity-types';

const PAGE_SIZE = 25;
const POLL_MS = 60_000;
const EXPORT_PAGE = 100;
const EXPORT_MAX = 1000;

export const RANGES: RangeKey[] = ['today', 'yesterday', '7days', '30days', 'this_month', 'custom'];
const SCOPES: Scope[] = ['my', 'storewide'];
const ISO_DAY = /^\d{4}-\d{2}-\d{2}$/;

export const DEFAULT_FILTERS: ActivityFilters = {
	scope: 'storewide',
	range: '7days',
	from: '',
	to: '',
	type: '',
	actor: '',
	search: ''
};

/** Never trust the URL: every field is validated against a whitelist/regex. */
export function filtersFromUrl(sp: URLSearchParams): ActivityFilters {
	const scope = sp.get('scope') as Scope;
	const range = sp.get('range') as RangeKey;
	const from = sp.get('from') ?? '';
	const to = sp.get('to') ?? '';
	const type = (sp.get('type') ?? '').toUpperCase();
	const actor = sp.get('actor') ?? '';
	const custom = range === 'custom' && ISO_DAY.test(from) && ISO_DAY.test(to);
	return {
		scope: SCOPES.includes(scope) ? scope : DEFAULT_FILTERS.scope,
		range: custom ? 'custom' : RANGES.includes(range) && range !== 'custom' ? range : DEFAULT_FILTERS.range,
		from: custom ? from : '',
		to: custom ? to : '',
		type: /^[A-Z_]{1,30}$/.test(type) ? type : '',
		actor: /^[0-9a-f-]{36}$/i.test(actor) ? actor : '',
		search: (sp.get('q') ?? '').slice(0, 100)
	};
}

export function filtersToParams(f: ActivityFilters): URLSearchParams {
	const sp = new URLSearchParams();
	if (f.scope !== DEFAULT_FILTERS.scope) sp.set('scope', f.scope);
	if (f.range !== DEFAULT_FILTERS.range) sp.set('range', f.range);
	if (f.range === 'custom') {
		sp.set('from', f.from);
		sp.set('to', f.to);
	}
	if (f.type) sp.set('type', f.type);
	if (f.actor && f.scope === 'storewide') sp.set('actor', f.actor);
	if (f.search.trim()) sp.set('q', f.search.trim());
	return sp;
}

function apiQuery(f: ActivityFilters, page: number, limit: number): string {
	const qs = new URLSearchParams({ range: f.range, scope: f.scope, page: String(page), limit: String(limit) });
	if (f.range === 'custom') {
		qs.set('from', f.from);
		qs.set('to', f.to);
	}
	if (f.type) qs.set('type', f.type);
	if (f.actor && f.scope === 'storewide') qs.set('actor', f.actor);
	if (f.search.trim()) qs.set('search', f.search.trim());
	return qs.toString();
}

/**
 * Reactive state for /admin/my-activity.
 *  - filters are the single source of truth and mirror into the URL (shareable, reload-safe);
 *  - a request token drops responses that arrive out of order;
 *  - stale data stays visible while a refresh runs; polling pauses in hidden tabs.
 */
export class ActivityState {
	filters = $state<ActivityFilters>({ ...DEFAULT_FILTERS });
	data = $state<ActivityResponse | null>(null);
	feed = $state<ActivityLog[]>([]);
	page = $state(1);
	hasMore = $state(false);
	loading = $state(true);
	loadingMore = $state(false);
	failed = $state(false);
	lastUpdated = $state<Date | null>(null);

	#token = 0;
	#timer: ReturnType<typeof setInterval> | undefined;
	#searchTimer: ReturnType<typeof setTimeout> | undefined;
	#onSync: ((sp: URLSearchParams) => void) | undefined;

	summary = $derived(this.data?.summary ?? EMPTY_SUMMARY);

	constructor(initial: ActivityFilters, onSync?: (sp: URLSearchParams) => void) {
		this.filters = { ...initial };
		this.#onSync = onSync;
	}

	async load(opts: { silent?: boolean } = {}) {
		const token = ++this.#token;
		if (!opts.silent || !this.data) this.loading = true;
		try {
			const res = await api.get<ActivityResponse>(`/admin/activities?${apiQuery(this.filters, 1, PAGE_SIZE)}`);
			if (token !== this.#token) return; // superseded
			if (res.success && res.data) {
				this.data = res.data;
				this.feed = Array.isArray(res.data.activities) ? res.data.activities : [];
				this.page = 1;
				this.hasMore = !!res.data.has_more;
				this.failed = false;
				this.lastUpdated = new Date();
			} else {
				this.failed = true;
			}
		} catch {
			if (token === this.#token) this.failed = true;
		} finally {
			if (token === this.#token) this.loading = false;
		}
	}

	async loadMore() {
		if (this.loadingMore || !this.hasMore) return;
		const token = this.#token;
		this.loadingMore = true;
		try {
			const next = this.page + 1;
			const res = await api.get<ActivityResponse>(`/admin/activities?${apiQuery(this.filters, next, PAGE_SIZE)}`);
			if (token !== this.#token || !res.success || !res.data) return;
			const seen = new Set(this.feed.map((a) => a.id));
			this.feed = [...this.feed, ...(res.data.activities ?? []).filter((a) => !seen.has(a.id))];
			this.page = next;
			this.hasMore = !!res.data.has_more;
		} catch {
			/* keep what we have; the button stays available for a retry */
		} finally {
			this.loadingMore = false;
		}
	}

	/** Applies a partial filter change, syncs the URL and reloads. Search is debounced by the caller via setSearch. */
	set(patch: Partial<ActivityFilters>) {
		const next = { ...this.filters, ...patch };
		if (next.scope === 'my') next.actor = '';
		this.filters = next;
		this.#onSync?.(filtersToParams(next));
		void this.load();
	}

	setSearch(value: string) {
		this.filters = { ...this.filters, search: value };
		clearTimeout(this.#searchTimer);
		this.#searchTimer = setTimeout(() => this.set({ search: value }), 300);
	}

	reset() {
		this.set({ ...DEFAULT_FILTERS, scope: this.filters.scope });
	}

	get hasActiveFilters() {
		const f = this.filters;
		return !!(f.type || f.actor || f.search.trim());
	}

	/** Fetches up to EXPORT_MAX rows matching the current filters. */
	async fetchForExport(): Promise<ActivityLog[]> {
		const out: ActivityLog[] = [];
		for (let page = 1; out.length < EXPORT_MAX; page++) {
			const res = await api.get<ActivityResponse>(`/admin/activities?${apiQuery(this.filters, page, EXPORT_PAGE)}`);
			if (!res.success || !res.data) break;
			out.push(...(res.data.activities ?? []));
			if (!res.data.has_more) break;
		}
		return out.slice(0, EXPORT_MAX);
	}

	start(): () => void {
		void this.load();
		this.#timer = setInterval(() => document.visibilityState === 'visible' && void this.load({ silent: true }), POLL_MS);
		const onVisible = () => {
			const age = this.lastUpdated ? Date.now() - this.lastUpdated.getTime() : Infinity;
			if (document.visibilityState === 'visible' && age > POLL_MS) void this.load({ silent: true });
		};
		document.addEventListener('visibilitychange', onVisible);
		return () => {
			clearInterval(this.#timer);
			clearTimeout(this.#searchTimer);
			document.removeEventListener('visibilitychange', onVisible);
			this.#token++; // drop anything still in flight
		};
	}
}
