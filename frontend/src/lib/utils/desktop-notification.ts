/**
 * Native OS / Desktop Notification Utility for KAZI SuperApp
 *
 * Dispatches real Windows Action Center / macOS / Android native notifications
 * using ServiceWorkerRegistration.showNotification (with safe fallback to Notification constructor).
 * Includes 15-second cross-channel deduplication so WebSocket + FCM never double-fire.
 */

export interface DesktopNotificationOptions {
	body?: string;
	icon?: string;
	badge?: string;
	image?: string;
	tag?: string;
	linkUrl?: string;
	silent?: boolean;
	requireInteraction?: boolean;
	vibrate?: number[];
	renotify?: boolean;
}

const DEFAULT_ICON_PNG = '/icons/kazi-notif-192.png';
const DEDUP_TTL_MS = 15_000;
const recentDisplayed = new Map<string, number>();

/**
 * Shared deduplication guard (used by WS notification store, FCM foreground listener, and OS banner).
 * Returns true if this notification was already shown within the last 15 seconds.
 */
export function isDuplicateNotification(key: string): boolean {
	const now = Date.now();
	// Prune stale keys
	for (const [k, ts] of recentDisplayed) {
		if (now - ts > DEDUP_TTL_MS) recentDisplayed.delete(k);
	}
	if (!key) return false;
	const prev = recentDisplayed.get(key);
	if (prev && now - prev < DEDUP_TTL_MS) {
		return true;
	}
	recentDisplayed.set(key, now);
	return false;
}

export function isDesktopNotificationSupported(): boolean {
	return typeof window !== 'undefined' && 'Notification' in window;
}

export function getDesktopNotificationPermission(): NotificationPermission | 'unsupported' {
	if (!isDesktopNotificationSupported()) return 'unsupported';
	return Notification.permission;
}

export async function registerServiceWorker(): Promise<ServiceWorkerRegistration | null> {
	if (typeof window === 'undefined' || !('serviceWorker' in navigator)) {
		return null;
	}
	try {
		const existing = await navigator.serviceWorker.getRegistration('/');
		if (existing) return existing;
		const reg = await navigator.serviceWorker.register('/sw.js', { scope: '/', updateViaCache: 'none' });
		return reg;
	} catch (err) {
		console.warn('[desktop-notif] Service worker registration error:', err);
		return null;
	}
}

export async function requestDesktopNotificationPermission(): Promise<NotificationPermission | 'unsupported'> {
	if (!isDesktopNotificationSupported()) {
		return 'unsupported';
	}
	if (Notification.permission === 'granted') {
		return 'granted';
	}
	try {
		const res = await Notification.requestPermission();
		return res;
	} catch (err) {
		console.warn('[desktop-notif] Notification.requestPermission error:', err);
		return Notification.permission;
	}
}

/**
 * Show a native OS / mobile notification ONLY when permission is already granted.
 * Never triggers Notification.requestPermission() without a user gesture.
 */
export async function showDesktopNotification(
	title: string,
	opts: DesktopNotificationOptions = {}
): Promise<boolean> {
	if (!isDesktopNotificationSupported()) {
		return false;
	}
	if (Notification.permission !== 'granted') {
		return false;
	}

	const body = (opts.body || '').trim();
	const dedupKey = `os:${opts.tag || ''}|${title.trim().toLowerCase()}|${body.toLowerCase()}`;
	if (isDuplicateNotification(dedupKey)) {
		return false;
	}

	const icon = opts.icon || DEFAULT_ICON_PNG;
	const badge = opts.badge || DEFAULT_ICON_PNG;
	const tag = opts.tag || `kazi-${title.trim().toLowerCase().slice(0, 32)}`;
	const linkUrl = opts.linkUrl || '/';

	const notifOpts: Record<string, any> = {
		body,
		icon,
		badge,
		...(opts.image ? { image: opts.image } : {}),
		tag,
		data: { linkUrl },
		requireInteraction: opts.requireInteraction ?? false,
		silent: opts.silent ?? false,
		vibrate: opts.vibrate ?? [200, 100, 200],
		renotify: opts.renotify ?? false
	};

	// 1. Primary path: Service Worker showNotification (required on Android Chrome & best for Windows Action Center)
	if ('serviceWorker' in navigator) {
		try {
			await registerServiceWorker();
			const readyPromise = navigator.serviceWorker.ready;
			const timeoutPromise = new Promise<null>((resolve) => setTimeout(() => resolve(null), 2500));
			const reg = await Promise.race([readyPromise, timeoutPromise]);

			if (reg && typeof reg.showNotification === 'function') {
				await (reg.showNotification as any)(title, notifOpts);
				return true;
			}
		} catch (swErr) {
			console.warn('[desktop-notif] ServiceWorker showNotification failed, trying fallback:', swErr);
		}
	}

	// 2. Secondary fallback: window Notification constructor (desktop browsers only; mobile throws Illegal constructor)
	try {
		const n = new Notification(title, notifOpts as any);
		if (linkUrl) {
			n.onclick = () => {
				window.focus();
				window.location.href = linkUrl;
			};
		}
		return true;
	} catch {
		return false;
	}
}
