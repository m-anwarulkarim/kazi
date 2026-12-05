/**
 * Native OS / Desktop Notification Utility for KAZI SuperApp
 *
 * Dispatches real Windows Action Center / macOS / Android native notifications
 * using ServiceWorkerRegistration.showNotification (with fallback to Notification constructor).
 */

export interface DesktopNotificationOptions {
	body?: string;
	icon?: string;
	badge?: string;
	tag?: string;
	linkUrl?: string;
	silent?: boolean;
	requireInteraction?: boolean;
	vibrate?: number[];
	renotify?: boolean;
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
 * Show a native OS desktop notification (e.g. Windows Action Center banner toast)
 */
export async function showDesktopNotification(
	title: string,
	opts: DesktopNotificationOptions = {}
): Promise<boolean> {
	if (!isDesktopNotificationSupported()) {
		return false;
	}

	let perm: NotificationPermission | 'unsupported' = Notification.permission;
	if (perm !== 'granted') {
		perm = await requestDesktopNotificationPermission();
	}
	if (perm !== 'granted') {
		return false;
	}

	const body = opts.body || '';
	const icon = opts.icon || '/favicon.svg';
	const badge = opts.badge || '/favicon.svg';
	const tag = opts.tag || `kazi-${Date.now()}`;
	const linkUrl = opts.linkUrl || '/';

	const notifOpts: Record<string, any> = {
		body,
		icon,
		badge,
		tag,
		data: { linkUrl },
		requireInteraction: opts.requireInteraction ?? true,
		silent: opts.silent ?? false,
		vibrate: opts.vibrate ?? [300, 100, 300, 100, 500, 200, 500],
		renotify: opts.renotify ?? true
	};

	// 1. Primary path: Service Worker showNotification (connects to Windows Action Center & Chrome OS notifications)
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

	// 2. Secondary fallback: window Notification constructor
	try {
		const n = new Notification(title, notifOpts as any);
		if (linkUrl) {
			n.onclick = () => {
				window.focus();
				window.location.href = linkUrl;
			};
		}
		return true;
	} catch (notifErr) {
		console.warn('[desktop-notif] window.Notification fallback failed:', notifErr);
		return false;
	}
}
