import { cart } from '$lib/stores/cart.svelte';
import { notifications } from '$lib/stores/notification.svelte';
import { badgeCounts } from '$lib/stores/badge-counts.svelte';
import { riderDuty } from '$lib/stores/rider-duty.svelte';
import { SESSION_RESET_EVENT } from './session-events';
import { merchantStore } from '../../routes/(merchant)/merchant/_lib/merchant.svelte';

/**
 * One place that forgets everything tied to the previous user. It runs when a session ends, when a
 * different account signs in on the same tab, and on a role/account switch, so one person's data can
 * never show up for the next person without a page reload.
 *
 * (The event itself lives in session-events.ts so the auth store can emit it without a circular import.)
 * Only per-user state is cleared. Preferences (theme, language, currency, sidebar) are kept, and
 * other tabs' logins are untouched (sessions are tab-scoped, see $lib/auth/tab-session).
 */
/** localStorage keys that hold per-user working data. */
const USER_SCOPED_KEYS = ['kazi_uploaded_rx'];

/** Deletes every Cache Storage entry and tells the service worker to do the same. */
export async function clearBrowserCaches(): Promise<void> {
	if (typeof window === 'undefined') return;
	try {
		if ('caches' in window) {
			const keys = await caches.keys();
			await Promise.all(keys.map((k) => caches.delete(k)));
		}
		const reg = 'serviceWorker' in navigator ? await navigator.serviceWorker.getRegistration() : undefined;
		reg?.active?.postMessage({ type: 'CLEAR_CACHES' });
	} catch {
		// cache clearing is best effort
	}
}

function resetUserScopedState(): void {
	cart.clear();
	riderDuty.reset();
	badgeCounts.reset();
	notifications.disconnectWS();
	notifications.items = [];
	merchantStore.reset();
	try {
		for (const k of USER_SCOPED_KEYS) localStorage.removeItem(k);
	} catch {
		// storage blocked
	}
}

/** Subscribes the cleanup to the session events. Call once from the root layout; returns the unsubscriber. */
export function installSessionCleanup(): () => void {
	if (typeof window === 'undefined') return () => {};
	const handler = () => {
		resetUserScopedState();
		void clearBrowserCaches();
	};
	window.addEventListener(SESSION_RESET_EVENT, handler);
	return () => window.removeEventListener(SESSION_RESET_EVENT, handler);
}

/**
 * "Clear cache & refresh": wipes caches, the service worker and per-user working data, keeps the
 * login and preferences, then reloads from the network.
 */
export async function hardRefresh(): Promise<void> {
	if (typeof window === 'undefined') return;
	resetUserScopedState();
	await clearBrowserCaches();
	try {
		const regs = await navigator.serviceWorker?.getRegistrations?.();
		await Promise.all((regs ?? []).filter((r) => r.active?.scriptURL.endsWith('/sw.js')).map((r) => r.unregister()));
	} catch {
		// ignore
	}
	const url = new URL(window.location.href);
	url.searchParams.delete('reset');
	window.location.replace(url.toString());
}
