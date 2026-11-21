import { initializeApp, type FirebaseApp } from 'firebase/app';
import { getMessaging, getToken, onMessage, type Messaging } from 'firebase/messaging';
import { api } from '$lib/api';
import { toast } from 'svelte-sonner';
import { showDesktopNotification } from './desktop-notification';

function readPublicEnv(key: string): string {
	return (typeof import.meta !== 'undefined' && (import.meta.env?.[key] as string)) || '';
}

const firebaseConfig = {
	apiKey: readPublicEnv('PUBLIC_FIREBASE_API_KEY') || 'AIzaSyB3qMnve_Zu-X5_jTo0jleiXZVScDtZSvs',
	authDomain: readPublicEnv('PUBLIC_FIREBASE_AUTH_DOMAIN') || 'kazi-superapp.firebaseapp.com',
	projectId: readPublicEnv('PUBLIC_FIREBASE_PROJECT_ID') || 'kazi-superapp',
	storageBucket: readPublicEnv('PUBLIC_FIREBASE_STORAGE_BUCKET') || 'kazi-superapp.firebasestorage.app',
	messagingSenderId: readPublicEnv('PUBLIC_FIREBASE_MESSAGING_SENDER_ID') || '156552405997',
	appId: readPublicEnv('PUBLIC_FIREBASE_APP_ID') || '1:156552405997:web:7e95c27dd19a4aac02bde4'
};

const vapidKey =
	readPublicEnv('PUBLIC_FIREBASE_VAPID_KEY') ||
	'BGD6GHJGQFsWketGHh0176Iy5AZyHxXRrpDBaCzKMA1JrWPE9fsBWXazwlarbem2LJ_SCQQM2sVpS2jo8Vxs3SQ';

let app: FirebaseApp | null = null;
let messaging: Messaging | null = null;
let foregroundListenerAttached = false;
let activeToken: string | null = null;

function ensureFirebaseApp(): Messaging | null {
	if (!firebaseConfig.apiKey || !firebaseConfig.projectId || !vapidKey) {
		return null;
	}
	try {
		if (!app) app = initializeApp(firebaseConfig);
		if (!messaging) messaging = getMessaging(app);
		return messaging;
	} catch (err) {
		console.warn('[push] failed to initialize Firebase app', err);
		return null;
	}
}

function attachForegroundListener(msg: Messaging) {
	if (foregroundListenerAttached) return;
	foregroundListenerAttached = true;
	onMessage(msg, (payload) => {
		const title = payload.notification?.title || payload.data?.title || 'KAZI SuperApp';
		const body = payload.notification?.body || payload.data?.body || '';
		const linkUrl = payload.data?.link_url || '/';
		toast.success(title, { description: body || undefined });
		showDesktopNotification(title, { body, linkUrl });
	});
}

export interface PushInitStatus {
	ok: boolean;
	permission: NotificationPermission | 'unsupported';
	error?: string;
	token?: string;
}

export async function initPushNotifications(): Promise<PushInitStatus> {
	try {
		if (typeof window === 'undefined') {
			return { ok: false, permission: 'unsupported', error: 'window undefined' };
		}
		if (!('Notification' in window) || !('serviceWorker' in navigator)) {
			return {
				ok: false,
				permission: 'unsupported',
				error: 'Notifications or ServiceWorker not supported by this browser'
			};
		}

		let permission = Notification.permission;
		if (permission !== 'granted') {
			permission = await Notification.requestPermission();
		}

		if (permission !== 'granted') {
			return {
				ok: false,
				permission,
				error: permission === 'denied' ? 'permission_denied' : 'permission_default'
			};
		}

		const msg = ensureFirebaseApp();
		if (!msg) {
			console.warn('[push] Firebase web push config missing — skipping push registration');
			return { ok: false, permission, error: 'Firebase config missing' };
		}

		let registration: ServiceWorkerRegistration;
		try {
			const swParams = new URLSearchParams({
				apiKey: firebaseConfig.apiKey,
				authDomain: firebaseConfig.authDomain,
				projectId: firebaseConfig.projectId,
				storageBucket: firebaseConfig.storageBucket,
				messagingSenderId: firebaseConfig.messagingSenderId,
				appId: firebaseConfig.appId
			});
			registration = await navigator.serviceWorker.register(`/firebase-messaging-sw.js?${swParams.toString()}`);
			await navigator.serviceWorker.ready;
		} catch (swErr: any) {
			console.warn('[push] Service worker registration failed', swErr);
			return { ok: false, permission, error: `Service worker: ${swErr?.message || swErr}` };
		}

		let token = '';
		try {
			token = await getToken(msg, {
				vapidKey,
				serviceWorkerRegistration: registration
			});
		} catch (tokErr: any) {
			console.warn('[push] getToken failed', tokErr);
			return { ok: false, permission, error: `FCM Token: ${tokErr?.message || tokErr}` };
		}

		if (!token) {
			return { ok: false, permission, error: 'Failed to retrieve FCM token' };
		}

		try {
			await api.post('/notifications/push-token', { token, platform: 'web' });
		} catch (apiErr: any) {
			console.warn('[push] save push token API failed', apiErr);
			return { ok: false, permission, error: `Server token save: ${apiErr?.message || apiErr}` };
		}

		activeToken = token;
		attachForegroundListener(msg);
		return { ok: true, permission, token };
	} catch (err: any) {
		console.warn('[push] initPushNotifications failed', err);
		return {
			ok: false,
			permission:
				typeof window !== 'undefined' && 'Notification' in window
					? Notification.permission
					: 'unsupported',
			error: err?.message || String(err)
		};
	}
}

export async function removePushToken(token: string): Promise<boolean> {
	try {
		await api.delete('/notifications/push-token', { token });
		if (activeToken === token) activeToken = null;
		return true;
	} catch (err) {
		console.warn('[push] removePushToken failed', err);
		return false;
	}
}

/**
 * Removes this device's currently-registered push token, if any was ever
 * obtained in this session. Safe to call unconditionally on logout — it's a
 * no-op if push was never initialized or permission was never granted.
 */
export async function removeCurrentPushToken(): Promise<boolean> {
	if (!activeToken) return false;
	return removePushToken(activeToken);
}
