import { clock } from './clock.svelte';
import { dispatchApi, DispatchHttpError } from './http';
import { extractErrorMessage } from './helpers';
import type { DispatchDriver, DispatchMeta, DispatchOrder, DispatchParcel, DispatchRide, DispatchStats } from './types';

interface OverviewPayload {
	stats?: Partial<DispatchStats>;
	drivers?: DispatchDriver[];
	orders?: DispatchOrder[];
	rides?: DispatchRide[];
	parcels?: DispatchParcel[];
	meta?: DispatchMeta;
}

const BASE_INTERVAL_MS = 8000;
const MAX_INTERVAL_MS = 60000;

/**
 * Owns the dispatch overview data and its polling lifecycle:
 * request-id sequencing (stale responses are dropped), pause while the tab is hidden,
 * refresh on visibility, exponential back-off on failure and a visible stale flag.
 */
export class OverviewStore {
	loading = $state(true);
	refreshing = $state(false);
	autoRefresh = $state(true);
	/** last attempt failed -> shown data may be stale */
	failed = $state(false);
	errorMessage = $state('');
	hasLoadedOnce = $state(false);
	lastUpdated = $state<number | null>(null);
	hidden = $state(false);

	stats = $state<DispatchStats>({
		online_drivers: 0,
		busy_drivers: 0,
		offline_drivers: 0,
		total_drivers: 0,
		unassigned_orders: 0,
		unassigned_rides: 0,
		unassigned_parcels: 0
	});
	drivers = $state<DispatchDriver[]>([]);
	orders = $state<DispatchOrder[]>([]);
	rides = $state<DispatchRide[]>([]);
	parcels = $state<DispatchParcel[]>([]);
	meta = $state<DispatchMeta>({});

	private seq = 0;
	private failures = 0;
	private timer: ReturnType<typeof setTimeout> | null = null;
	private controller: AbortController | null = null;
	private started = false;
	private onChange?: () => void;
	private errorFallback: () => string;

	constructor(opts: { errorFallback: () => string; onChange?: () => void }) {
		this.errorFallback = opts.errorFallback;
		this.onChange = opts.onChange;
	}

	/** Current interval including back-off. */
	get intervalMs(): number {
		return Math.min(MAX_INTERVAL_MS, BASE_INTERVAL_MS * 2 ** Math.min(this.failures, 4));
	}

	async load(manual = false): Promise<void> {
		const id = ++this.seq;
		this.controller?.abort();
		const controller = new AbortController();
		this.controller = controller;
		if (manual || !this.hasLoadedOnce) this.refreshing = true;
		try {
			const res = await dispatchApi.get<OverviewPayload>('/admin/dispatch/overview', controller.signal);
			if (id !== this.seq) return; // a newer request superseded this one
			if (!res.success || !res.data) throw new DispatchHttpError(500, res.message || 'Empty response');
			this.apply(res.data);
			this.failures = 0;
			this.failed = false;
			this.errorMessage = '';
			this.lastUpdated = Date.now();
			this.hasLoadedOnce = true;
			clock.now = Date.now();
			this.onChange?.();
		} catch (err) {
			if (err instanceof DispatchHttpError && err.aborted) return;
			if (id !== this.seq) return;
			this.failures++;
			this.failed = true;
			this.errorMessage = extractErrorMessage(err, this.errorFallback());
		} finally {
			if (id === this.seq) {
				this.loading = false;
				this.refreshing = false;
				this.schedule();
			}
		}
	}

	private apply(data: OverviewPayload) {
		const incoming = data.stats ?? {};
		const drivers = data.drivers ?? [];
		const total = Number(incoming.total_drivers ?? drivers.length);
		const online = Number(incoming.online_drivers ?? 0);
		const busy = Number(incoming.busy_drivers ?? 0);
		this.stats = {
			online_drivers: online,
			busy_drivers: busy,
			offline_drivers: incoming.offline_drivers !== undefined ? Number(incoming.offline_drivers) : Math.max(0, total - online - busy),
			total_drivers: total,
			unassigned_orders: Number(incoming.unassigned_orders ?? 0),
			unassigned_rides: Number(incoming.unassigned_rides ?? 0),
			unassigned_parcels: Number(incoming.unassigned_parcels ?? 0)
		};
		this.drivers = drivers;
		this.orders = data.orders ?? [];
		this.rides = data.rides ?? [];
		this.parcels = data.parcels ?? [];
		this.meta = data.meta ?? {};
	}

	private clearTimer() {
		if (this.timer) clearTimeout(this.timer);
		this.timer = null;
	}

	private schedule() {
		this.clearTimer();
		if (!this.started || !this.autoRefresh || this.hidden) return;
		this.timer = setTimeout(() => void this.load(false), this.intervalMs);
	}

	/** Called when the auto-refresh toggle changes. */
	setAutoRefresh(on: boolean) {
		this.autoRefresh = on;
		if (on && this.started && !this.hidden) void this.load(false);
		else this.schedule();
	}

	private handleVisibility = () => {
		this.hidden = document.hidden;
		if (this.hidden) {
			this.clearTimer();
			return;
		}
		if (this.autoRefresh || !this.hasLoadedOnce) void this.load(false);
		else this.schedule();
	};

	start() {
		if (this.started) return;
		this.started = true;
		this.hidden = typeof document !== 'undefined' && document.hidden;
		document.addEventListener('visibilitychange', this.handleVisibility);
		if (this.hidden) this.loading = true;
		else void this.load(false);
	}

	stop() {
		this.started = false;
		this.clearTimer();
		this.controller?.abort();
		if (typeof document !== 'undefined') document.removeEventListener('visibilitychange', this.handleVisibility);
	}
}
