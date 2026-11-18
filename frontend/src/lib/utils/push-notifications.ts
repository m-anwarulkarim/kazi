import { initializeApp, type FirebaseApp } from 'firebase/app';
import { getMessaging, getToken, onMessage, type Messaging } from 'firebase/messaging';
import { api } from '$lib/api';
import { toast } from 'svelte-sonner';

function readPublicEnv(key: string): string {
	return (typeof import.meta !== 'undefined' && (import.meta.env?.[key] as string)) || '';
}

const firebaseConfig = {
	apiKey: readPublicEnv('PUBLIC_FIREBASE_API_KEY'),
	authDomain: readPublicEnv('PUBLIC_FIREBASE_AUTH_DOMAIN'),
	projectId: readPublicEnv('PUBLIC_FIREBASE_PROJECT_ID'),
	storageBucket: readPublicEnv('PUBLIC_FIREBASE_STORAGE_BUCKET'),
	messagingSenderId: readPublicEnv('PUBLIC_FIREBASE_MESSAGING_SENDER_ID'),
	appId: readPublicEnv('PUBLIC_FIREBASE_APP_ID')
};

const vapidKey = readPublicEnv('PUBLIC_FIREBASE_VAPID_KEY');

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
		toast.success(title, { description: body || undefined });
	});
}

export async function initPushNotifications(): Promise<boolean> {
	try {
		if (typeof window === 'undefined') return false;
		if (!('Notification' in window) || !('serviceWorker' in navigator)) return false;

		const msg = ensureFirebaseApp();
		if (!msg) {
			console.warn('[push] Firebase web push config missing — skipping push registration');
			return false;
		}

		const permission = await Notification.requestPermission();
		if (permission !== 'granted') return false;

		const registration = await navigator.serviceWorker.register('/firebase-messaging-sw.js');

		const token = await getToken(msg, {
			vapidKey,
			serviceWorkerRegistration: registration
		});

		if (!token) return false;

		await api.post('/notifications/push-token', { token, platform: 'web' });
		activeToken = token;
		attachForegroundListener(msg);
		return true;
	} catch (err) {
		console.warn('[push] initPushNotifications failed', err);
		return false;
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
