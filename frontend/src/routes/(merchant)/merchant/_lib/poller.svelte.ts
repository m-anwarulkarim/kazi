/**
 * Generic, reusable poller for merchant screens (dashboard, orders, KDS, today summary ...).
 *
 * Guarantees (one mechanism for every page):
 *  - request-id sequencing: a response that is not the latest request is dropped, so a slow old
 *    response can never overwrite newer data (`api` has no abort support, so we ignore instead of abort;
 *    an AbortSignal is still passed to the fetcher for forward compatibility);
 *  - never overlaps itself: the next tick is scheduled only after the previous request settled;
 *  - pauses while `document.hidden` and refreshes immediately when the tab becomes visible again;
 *  - exponential back-off on failures (base * 2^failures, capped) and resets on success;
 *  - visible state for UI: `loading` (first load), `refreshing`, `failed`, `errorMessage`,
 *    `lastUpdated` (epoch ms), `hidden` -> feed them to `LiveIndicator`.
 *
 * Usage:
 *   const poller = new Poller<Foo[]>({ fetcher: () => load(), onData: (d) => (items = d), intervalMs: 8000 });
 *   onMount(() => { poller.start(); return () => poller.stop(); });
 *   poller.refresh(true)   // manual refresh button / after a mutation
 */
export interface PollerOptions<T> {
	/** Loads the data. Throw to signal failure. */
	fetcher: (signal: AbortSignal) => Promise<T>;
	/** Called with fresh data (only for the latest request). */
	onData: (data: T) => void;
	/** Normal poll interval. Default 8000 ms. */
	intervalMs?: number;
	/** Upper bound of the back-off interval. Default 60000 ms. */
	maxIntervalMs?: number;
	/** Converts a thrown error into the message shown in the indicator. */
	toMessage?: (err: unknown) => string;
	/** If false, polling continues even when the tab is hidden. Default true. */
	pauseWhenHidden?: boolean;
	/** Poll interval while hidden (ms). Default intervalMs. */
	hiddenIntervalMs?: number;
}

export class Poller<T> {
	/** true until the first request settles */
	loading = $state(true);
	/** a manual / initial request is in flight */
	refreshing = $state(false);
	/** last attempt failed -> shown data may be stale */
	failed = $state(false);
	errorMessage = $state('');
	hasLoadedOnce = $state(false);
	/** epoch ms of the last successful load */
	lastUpdated = $state<number | null>(null);
	/** tab is hidden -> polling paused */
	hidden = $state(false);
	/** user (or page) paused auto refresh */
	paused = $state(false);

	private seq = 0;
	private failures = 0;
	private timer: ReturnType<typeof setTimeout> | null = null;
	private controller: AbortController | null = null;
	private started = false;
	private opts: PollerOptions<T>;

	constructor(opts: PollerOptions<T>) {
		this.opts = opts;
	}

	/** Current delay including back-off. */
	get intervalMs(): number {
		const base =
			this.hidden && this.opts.hiddenIntervalMs
				? this.opts.hiddenIntervalMs
				: (this.opts.intervalMs ?? 8000);
		const max = this.opts.maxIntervalMs ?? 60000;
		return Math.min(max, base * 2 ** Math.min(this.failures, 4));
	}

	/** Load now. `manual` shows the refreshing spinner. Safe to call at any time (supersedes in-flight). */
	async refresh(manual = false): Promise<void> {
		const id = ++this.seq;
		this.controller?.abort();
		const controller = new AbortController();
		this.controller = controller;
		this.clearTimer();
		if (manual || !this.hasLoadedOnce) this.refreshing = true;
		try {
			const data = await this.opts.fetcher(controller.signal);
			if (id !== this.seq) return; // superseded by a newer request
			this.opts.onData(data);
			this.failures = 0;
			this.failed = false;
			this.errorMessage = '';
			this.lastUpdated = Date.now();
			this.hasLoadedOnce = true;
		} catch (err) {
			if (id !== this.seq) return;
			if (err instanceof DOMException && err.name === 'AbortError') return;
			this.failures++;
			this.failed = true;
			this.errorMessage = this.opts.toMessage ? this.opts.toMessage(err) : err instanceof Error ? err.message : '';
		} finally {
			if (id === this.seq) {
				this.loading = false;
				this.refreshing = false;
				this.schedule();
			}
		}
	}

	private clearTimer() {
		if (this.timer) clearTimeout(this.timer);
		this.timer = null;
	}

	private schedule() {
		this.clearTimer();
		if (!this.started || this.paused) return;
		const pauseHidden = this.opts.pauseWhenHidden ?? true;
		if (this.hidden && pauseHidden) return;
		this.timer = setTimeout(() => void this.refresh(false), this.intervalMs);
	}

	/** Pause / resume auto refresh (the data stays on screen). */
	setPaused(p: boolean) {
		this.paused = p;
		if (!p && this.started && !this.hidden) void this.refresh(false);
		else this.schedule();
	}

	private onVisibility = () => {
		this.hidden = document.hidden;
		const pauseHidden = this.opts.pauseWhenHidden ?? true;
		if (this.hidden && pauseHidden) {
			this.clearTimer();
			return;
		}
		if (!this.hidden) {
			if (!this.paused || !this.hasLoadedOnce) void this.refresh(false);
			else this.schedule();
		} else {
			this.schedule();
		}
	};

	start() {
		if (this.started) return;
		this.started = true;
		this.hidden = typeof document !== 'undefined' && document.hidden;
		if (typeof document !== 'undefined') document.addEventListener('visibilitychange', this.onVisibility);
		const pauseHidden = this.opts.pauseWhenHidden ?? true;
		if (!this.hidden || !pauseHidden) void this.refresh(false);
	}

	stop() {
		this.started = false;
		this.seq++; // drop anything in flight
		this.clearTimer();
		this.controller?.abort();
		if (typeof document !== 'undefined') document.removeEventListener('visibilitychange', this.onVisibility);
	}
}
