import { api } from '$lib/api';
import type {
	ActionCounts,
	FleetDriver,
	OverviewData,
	SecuritySnapshot
} from './dashboard-types';

const CORE_MS = 30_000; // overview + fleet
const SECONDARY_MS = 60_000; // counters, visitors, security

/** A widget that fails must never take the page down: every call resolves to null on any error. */
async function safe<T>(path: string): Promise<T | null> {
	try {
		const res = await api.get<T>(path);
		return res.success ? (res.data ?? null) : null;
	} catch {
		return null;
	}
}

const asList = (d: unknown): unknown[] => (Array.isArray(d) ? d : []);

/**
 * Reactive data source for the /admin dashboard.
 *  - independent requests run in parallel and fail independently;
 *  - stale data stays on screen while a refresh is in flight or has failed;
 *  - polling pauses while the tab is hidden and catches up the moment it becomes visible.
 */
export class DashboardData {
	overview = $state<OverviewData | null>(null);
	loading = $state(true);
	refreshing = $state(false);
	overviewFailed = $state(false);
	partialFailure = $state(false);
	lastUpdated = $state<Date | null>(null);

	actions = $state<ActionCounts>({ merchants: null, refunds: null, tickets: null, approvals: null, alerts: null });
	fleet = $state<FleetDriver[]>([]);
	fleetLoaded = $state(false);
	visitorsNow = $state<number | null>(null);
	security = $state<SecuritySnapshot | null>(null);

	#coreTimer: ReturnType<typeof setInterval> | undefined;
	#secondaryTimer: ReturnType<typeof setInterval> | undefined;
	#coreBusy = false;
	#secondaryBusy = false;
	#started = false;

	async refreshCore(silent = true) {
		if (this.#coreBusy) return;
		this.#coreBusy = true;
		if (this.overview === null && !silent) this.loading = true;
		else this.refreshing = true;
		try {
			const [ov, fleet] = await Promise.all([
				safe<OverviewData>('/admin/overview'),
				safe<FleetDriver[]>('/admin/fleet/drivers')
			]);
			if (ov) {
				this.overview = ov;
				this.overviewFailed = false;
				this.lastUpdated = new Date();
			} else {
				this.overviewFailed = true;
			}
			if (fleet) {
				this.fleet = asList(fleet) as FleetDriver[];
				this.fleetLoaded = true;
			}
			this.partialFailure = fleet === null || this.partialFailure;
		} finally {
			this.loading = false;
			this.refreshing = false;
			this.#coreBusy = false;
		}
	}

	async refreshSecondary() {
		if (this.#secondaryBusy) return;
		this.#secondaryBusy = true;
		try {
			const [merch, refunds, tickets, approvals, alerts, visitors, sec] = await Promise.all([
				safe<unknown[]>('/admin/merchant-applications?status=pending_review'),
				safe<{ stats?: { pending?: number } }>('/admin/refund-claims?status=pending&limit=1'),
				safe<unknown[]>('/admin/support-tickets?status=open'),
				safe<unknown[]>('/admin/approvals?status=pending'),
				safe<unknown[]>('/admin/anomaly-alerts?acknowledged=false'),
				safe<{ live_online_count?: number }>('/admin/visitors/live-count'),
				safe<{ threats_blocked_today?: number; redis_waf_status?: string }>('/admin/security/stats')
			]);
			this.actions = {
				merchants: merch === null ? null : asList(merch).length,
				refunds: refunds === null ? null : (refunds.stats?.pending ?? 0),
				tickets: tickets === null ? null : asList(tickets).length,
				approvals: approvals === null ? null : asList(approvals).length,
				alerts: alerts === null ? null : asList(alerts).length
			};
			this.visitorsNow = visitors?.live_online_count ?? null;
			this.security = sec ? { threatsToday: sec.threats_blocked_today ?? 0, waf: sec.redis_waf_status ?? '' } : null;
			this.partialFailure = [merch, refunds, tickets, approvals, alerts, visitors, sec].some((x) => x === null);
		} finally {
			this.#secondaryBusy = false;
		}
	}

	/** Manual refresh (header button / retry). Resolves when both groups are done. */
	async refresh() {
		this.partialFailure = false;
		await Promise.all([this.refreshCore(false), this.refreshSecondary()]);
	}

	/** Starts polling; returns the disposer. Safe to call twice. */
	start(): () => void {
		if (this.#started || typeof document === 'undefined') return () => {};
		this.#started = true;
		void this.refresh();

		const visible = () => document.visibilityState === 'visible';
		this.#coreTimer = setInterval(() => visible() && void this.refreshCore(true), CORE_MS);
		this.#secondaryTimer = setInterval(() => visible() && void this.refreshSecondary(), SECONDARY_MS);
		const onVisible = () => {
			if (!visible()) return;
			const age = this.lastUpdated ? Date.now() - this.lastUpdated.getTime() : Infinity;
			if (age > CORE_MS) void this.refreshCore(true);
		};
		document.addEventListener('visibilitychange', onVisible);

		return () => {
			clearInterval(this.#coreTimer);
			clearInterval(this.#secondaryTimer);
			document.removeEventListener('visibilitychange', onVisible);
			this.#started = false;
		};
	}
}
