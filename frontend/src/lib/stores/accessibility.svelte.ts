import { api } from '$lib/api';
import { i18n, type CurrencyRateInfo, type FXConversionMode, type FXPairRate, type Locale } from '$lib/i18n/index.svelte.js';

export interface OfflineQueuedAction {
	id: string;
	method: 'POST' | 'PUT';
	path: string;
	body: unknown;
	createdAt: string;
}

const PREFS_KEY = 'kazi_a11y_prefs';
const QUEUE_KEY = 'kazi_offline_sync_queue';

class AccessibilityAndPWAStore {
	lowBandwidth = $state(false);
	seniorMode = $state(false);
	highContrast = $state(false);
	isOnline = $state(true);
	swRegistered = $state(false);
	offlineQueue = $state<OfflineQueuedAction[]>([]);

	init() {
		if (typeof window === 'undefined') return;
		this.isOnline = navigator.onLine;

		try {
			const saved = localStorage.getItem(PREFS_KEY);
			if (saved) {
				const parsed = JSON.parse(saved);
				this.lowBandwidth = !!parsed.lowBandwidth;
				this.seniorMode = !!parsed.seniorMode;
				this.highContrast = !!parsed.highContrast;
			}
			const q = localStorage.getItem(QUEUE_KEY);
			if (q) this.offlineQueue = JSON.parse(q);
		} catch {
			// ignore storage errors
		}

		this.applyDomClasses();

		// Load live FX currency rates + dual-mode FX config
		void api.get<{ currencies: CurrencyRateInfo[]; fx_conversion_mode?: FXConversionMode; pair_rates?: FXPairRate[] }>('/localization/currencies').then((res) => {
			if (res.success && res.data?.currencies?.length) {
				i18n.setFXRates(res.data.currencies);
				i18n.setFXConfig(res.data.fx_conversion_mode, res.data.pair_rates);
			}
		}).catch(() => {});

		// Service worker: production only. In development it would cache half-built modules and serve
		// them back later, which is exactly the "old cache" problem, so dev actively removes it.
		if ('serviceWorker' in navigator) {
			if (import.meta.env.DEV) {
				void navigator.serviceWorker.getRegistrations().then((regs) => regs.forEach((r) => void r.unregister()));
				if ('caches' in window) void caches.keys().then((keys) => keys.forEach((k) => void caches.delete(k)));
			} else {
				navigator.serviceWorker
					.register('/sw.js', { updateViaCache: 'none' })
					.then(() => {
						this.swRegistered = true;
					})
					.catch(() => {});
			}
		}

		window.addEventListener('online', () => {
			this.isOnline = true;
			void this.flushOfflineQueue();
		});
		window.addEventListener('offline', () => {
			this.isOnline = false;
		});
	}

	applyDomClasses() {
		if (typeof document === 'undefined') return;
		const root = document.documentElement;
		root.classList.toggle('kazi-low-bandwidth', this.lowBandwidth);
		root.classList.toggle('kazi-senior-mode', this.seniorMode);
		root.classList.toggle('kazi-high-contrast', this.highContrast);
		root.style.fontSize = this.seniorMode ? '118%' : '';
		root.style.filter = this.highContrast ? 'contrast(1.18)' : '';
	}

	private persist() {
		if (typeof localStorage !== 'undefined') {
			localStorage.setItem(
				PREFS_KEY,
				JSON.stringify({
					lowBandwidth: this.lowBandwidth,
					seniorMode: this.seniorMode,
					highContrast: this.highContrast
				})
			);
		}
		this.applyDomClasses();
	}

	async syncToServer(loggedIn: boolean) {
		if (!loggedIn || !this.isOnline) return;
		await api.put('/localization/preferences', {
			low_bandwidth: this.lowBandwidth,
			senior_mode: this.seniorMode,
			high_contrast: this.highContrast,
			preferred_currency: i18n.currency,
			preferred_locale: i18n.locale
		}).catch(() => {});
	}

	setLowBandwidth(v: boolean, loggedIn = false) {
		this.lowBandwidth = v;
		this.persist();
		void this.syncToServer(loggedIn);
	}

	setSeniorMode(v: boolean, loggedIn = false) {
		this.seniorMode = v;
		this.persist();
		void this.syncToServer(loggedIn);
	}

	setHighContrast(v: boolean, loggedIn = false) {
		this.highContrast = v;
		this.persist();
		void this.syncToServer(loggedIn);
	}

	enqueueOfflineAction(method: 'POST' | 'PUT', path: string, body: unknown) {
		const item: OfflineQueuedAction = {
			id: crypto.randomUUID ? crypto.randomUUID() : String(Date.now()),
			method,
			path,
			body,
			createdAt: new Date().toISOString()
		};
		this.offlineQueue = [...this.offlineQueue, item];
		if (typeof localStorage !== 'undefined') {
			localStorage.setItem(QUEUE_KEY, JSON.stringify(this.offlineQueue));
		}
	}

	async flushOfflineQueue(): Promise<number> {
		if (!this.isOnline || this.offlineQueue.length === 0) return 0;
		const remaining: OfflineQueuedAction[] = [];
		let flushed = 0;
		for (const item of this.offlineQueue) {
			try {
				const res = item.method === 'POST'
					? await api.post(item.path, item.body)
					: await api.put(item.path, item.body);
				if (res.success) flushed++;
				else remaining.push(item);
			} catch {
				remaining.push(item);
			}
		}
		this.offlineQueue = remaining;
		if (typeof localStorage !== 'undefined') {
			localStorage.setItem(QUEUE_KEY, JSON.stringify(remaining));
		}
		return flushed;
	}

	setLanguageAndSync(loc: Locale, loggedIn = false) {
		i18n.setLocale(loc);
		void this.syncToServer(loggedIn);
	}
}

export const a11y = new AccessibilityAndPWAStore();
