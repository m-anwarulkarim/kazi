import { writable } from 'svelte/store';

export interface LoaderState {
	active: boolean;
	progress: number;
	opacity: number;
	startTime: number;
}

function createLoaderStore() {
	const { subscribe, set, update } = writable<LoaderState>({
		active: false,
		progress: 0,
		opacity: 0,
		startTime: 0
	});

	let timer: ReturnType<typeof setInterval> | null = null;
	let fadeTimeout: ReturnType<typeof setTimeout> | null = null;
	let resetTimeout: ReturnType<typeof setTimeout> | null = null;
	let watchdogTimeout: ReturnType<typeof setTimeout> | null = null;
	let activeRequests = 0;
	let isNavigating = false;

	function forceReset() {
		if (timer) {
			clearInterval(timer);
			timer = null;
		}
		if (fadeTimeout) {
			clearTimeout(fadeTimeout);
			fadeTimeout = null;
		}
		if (resetTimeout) {
			clearTimeout(resetTimeout);
			resetTimeout = null;
		}
		if (watchdogTimeout) {
			clearTimeout(watchdogTimeout);
			watchdogTimeout = null;
		}
		activeRequests = 0;
		isNavigating = false;
		set({
			active: false,
			progress: 0,
			opacity: 0,
			startTime: 0
		});
	}

	/**
	 * Start loading state.
	 * Starts gently (12-14%), then glides smoothly with calm diminishing steps.
	 * @param isNav - whether this is triggered by SvelteKit route navigation
	 */
	function start(isNav: boolean = false) {
		if (isNav) {
			isNavigating = true;
		} else {
			activeRequests++;
		}

		if (watchdogTimeout) clearTimeout(watchdogTimeout);
		// Safety watchdog: auto-reset if active for more than 4.5 seconds
		watchdogTimeout = setTimeout(forceReset, 4500);

		const now = typeof performance !== 'undefined' ? performance.now() : Date.now();

		update((state) => {
			if (fadeTimeout) {
				clearTimeout(fadeTimeout);
				fadeTimeout = null;
			}
			if (resetTimeout) {
				clearTimeout(resetTimeout);
				resetTimeout = null;
			}

			if (!state.active) {
				if (timer) clearInterval(timer);

				// Gentle, non-aggressive initial width: 12%
				const initialProgress = 12;

				// Calm, measured trickle (every 180ms - 220ms)
				timer = setInterval(() => {
					update((s) => {
						if (!s.active || s.opacity === 0) return s;

						// Ceil while waiting - never forces 100% by itself
						if (s.progress >= 88) return s;

						// Diminishing realistic increments
						let inc = 0;
						if (s.progress < 30) {
							inc = 3.5 + Math.random() * 2; // ~4-5%
						} else if (s.progress < 55) {
							inc = 2.0 + Math.random() * 1.5; // ~2.5-3%
						} else if (s.progress < 75) {
							inc = 1.0 + Math.random() * 1.0; // ~1.5%
						} else {
							inc = 0.4 + Math.random() * 0.4; // ~0.5%
						}

						const nextProgress = Math.min(88, s.progress + inc);
						return { ...s, progress: nextProgress };
					});
				}, 200);

				return {
					active: true,
					progress: initialProgress,
					opacity: 1,
					startTime: now
				};
			} else {
				// Already active: ensure fully visible
				return { ...state, opacity: 1 };
			}
		});
	}

	/**
	 * Finish loading state.
	 * Directly respects the rule: It does NOT have to rush 100% across the screen!
	 * If loading finishes early, it coasts gently (+3-4%) and softly fades out in place.
	 * @param isNav - whether this is triggered by SvelteKit route navigation
	 */
	function done(isNav: boolean = false) {
		if (isNav) {
			isNavigating = false;
		} else {
			activeRequests = Math.max(0, activeRequests - 1);
		}

		// Only complete when all navigations and active network requests have finished
		if (!isNavigating && activeRequests === 0) {
			if (watchdogTimeout) {
				clearTimeout(watchdogTimeout);
				watchdogTimeout = null;
			}
			if (timer) {
				clearInterval(timer);
				timer = null;
			}

			update((s) => {
				if (!s.active) return s;

				// Give a gentle, lifelike coast (+3.5%) without rushing to 100%
				const coastProgress = Math.min(94, s.progress + 3.5);

				// Softly fade out right where the bar reached
				fadeTimeout = setTimeout(() => {
					update((curr) => ({ ...curr, opacity: 0 }));

					// Reset only after opacity transition has cleanly finished
					resetTimeout = setTimeout(() => {
						set({
							active: false,
							progress: 0,
							opacity: 0,
							startTime: 0
						});
					}, 380);
				}, 80);

				return {
					...s,
					progress: coastProgress,
					opacity: 1
				};
			});
		}
	}

	/**
	 * Wrap an asynchronous action with the loader
	 */
	async function wrap<T>(fn: () => Promise<T>): Promise<T> {
		start(false);
		try {
			return await fn();
		} finally {
			done(false);
		}
	}

	return {
		subscribe,
		start,
		done,
		wrap
	};
}

export const globalLoader = createLoaderStore();
