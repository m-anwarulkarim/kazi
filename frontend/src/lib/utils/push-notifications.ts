import { initializeApp, type FirebaseApp } from 'firebase/app';
import { getMessaging, getToken, onMessage, type Messaging } from 'firebase/messaging';
import { api } from '$lib/api';
import { toast } from 'svelte-sonner';
import { showDesktopNotification, isDuplicateNotification } from './desktop-notification';
import { Capacitor } from '@capacitor/core';
import { t } from '$lib/i18n/index.svelte.js';
import { getAccessToken, getRefreshTokenValue } from '$lib/auth/tab-session';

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
		const image = payload.notification?.image || payload.data?.image_url || payload.data?.image || undefined;
		const linkUrl = payload.data?.link_url || payload.data?.click_url || '/';
		const tag = payload.data?.notification_id || payload.data?.id || payload.messageId || undefined;
		const contentKey = `fg:${title.trim().toLowerCase()}|${body.trim().toLowerCase()}`;
		// Skip if WebSocket already delivered & displayed this exact notification within 15s
		if (isDuplicateNotification(contentKey)) return;
		toast.success(title, {
			description: body || undefined,
			action: linkUrl && linkUrl !== '/' ? { label: 'দেখুন →', onClick: () => { window.location.href = linkUrl; } } : undefined
		});
		showDesktopNotification(title, { body, image, linkUrl, tag });
	});
}

export interface PushInitStatus {
	ok: boolean;
	permission: NotificationPermission | 'unsupported';
	error?: string;
	token?: string;
}

// ─── Capacitor Native Push (Android/iOS APK) ───────────────────────────

let nativePushListenerAttached = false;

async function initNativePush(): Promise<PushInitStatus> {
	try {
		const { PushNotifications } = await import('@capacitor/push-notifications');

		const permResult = await PushNotifications.requestPermissions();
		if (permResult.receive !== 'granted') {
			return {
				ok: false,
				permission: 'denied',
				error: 'Native push permission denied'
			};
		}

		// Register for push — triggers 'registration' event with FCM token
		await PushNotifications.register();

		return new Promise<PushInitStatus>((resolve) => {
			// Timeout fallback — if registration event doesn't fire in 10s
			const timeout = setTimeout(() => {
				resolve({
					ok: false,
					permission: 'granted',
					error: 'FCM registration timeout'
				});
			}, 10000);

			PushNotifications.addListener('registration', async (token) => {
				clearTimeout(timeout);
				console.log('[push] Native FCM token:', token.value);

				try {
					await api.post('/notifications/push-token', {
						token: token.value,
						platform: 'android'
					});
				} catch (apiErr: any) {
					console.warn('[push] save native push token failed', apiErr);
					resolve({
						ok: false,
						permission: 'granted',
						error: `Server token save: ${apiErr?.message || apiErr}`
					});
					return;
				}

				activeToken = token.value;

				// Attach notification listeners (once)
				if (!nativePushListenerAttached) {
					nativePushListenerAttached = true;

					// Foreground notification — show toast
					PushNotifications.addListener(
						'pushNotificationReceived',
						(notification) => {
							const title = notification.title || 'KAZI';
							const body = notification.body || '';
							const linkUrl =
								(notification.data?.link_url as string) || '/';

							toast.success(title, {
								description: body || undefined
							});

							// Dispatch custom event so notification store picks it up
							if (typeof window !== 'undefined') {
								window.dispatchEvent(
									new CustomEvent('kazi:native-push', {
										detail: {
											title,
											body,
											type:
												(notification.data
													?.notif_type as string) ||
												'info',
											data: notification.data,
											link_url: linkUrl
										}
									})
								);
							}
						}
					);

					// Notification tapped — navigate
					PushNotifications.addListener(
						'pushNotificationActionPerformed',
						(action) => {
							const linkUrl =
								(action.notification.data?.link_url as string) ||
								'/';
							if (
								linkUrl &&
								linkUrl !== '/' &&
								typeof window !== 'undefined'
							) {
								window.location.href = linkUrl;
							}
						}
					);

					PushNotifications.addListener('registrationError', (err) => {
						console.error('[push] Native registration error:', err);
					});
				}

				resolve({
					ok: true,
					permission: 'granted',
					token: token.value
				});
			});
		});
	} catch (err: any) {
		console.warn('[push] Native push init failed', err);
		return {
			ok: false,
			permission: 'unsupported',
			error: `Native push: ${err?.message || err}`
		};
	}
}

// ─── Web Push (Browser) ────────────────────────────────────────────────

async function waitForServiceWorkerActive(reg: ServiceWorkerRegistration): Promise<ServiceWorkerRegistration> {
	if (reg.active) return reg;
	const worker = reg.installing || reg.waiting;
	if (!worker) return reg;
	if (worker.state === 'activated') return reg;
	await new Promise<void>((resolve) => {
		const timer = setTimeout(resolve, 4000);
		worker.addEventListener('statechange', () => {
			if (worker.state === 'activated' || worker.state === 'redundant') {
				clearTimeout(timer);
				resolve();
			}
		});
	});
	return reg;
}

async function initWebPush(): Promise<PushInitStatus> {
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
		// Dedicated scope prevents Firebase SW from evicting the offline PWA /sw.js at '/'
		registration = await navigator.serviceWorker.register(
			`/firebase-messaging-sw.js?${swParams.toString()}`,
			{ scope: '/firebase-cloud-messaging-push-scope' }
		);
		await waitForServiceWorkerActive(registration);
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

	const hasSession =
		typeof window !== 'undefined' &&
		!!getAccessToken();
	if (hasSession) {
		try {
			await api.post('/notifications/push-token', { token, platform: 'web' });
		} catch (apiErr: any) {
			console.warn('[push] save push token API failed', apiErr);
			return { ok: false, permission, error: `Server token save: ${apiErr?.message || apiErr}` };
		}
	}

	activeToken = token;
	attachForegroundListener(msg);
	return { ok: true, permission, token };
}

// ─── Main entry point ──────────────────────────────────────────────────

export async function initPushNotifications(): Promise<PushInitStatus> {
	try {
		if (typeof window === 'undefined') {
			return { ok: false, permission: 'unsupported', error: 'window undefined' };
		}

		// Use native push on Capacitor (Android/iOS APK)
		if (Capacitor.isNativePlatform()) {
			console.log('[push] Capacitor native platform detected — using native push');
			return initNativePush();
		}

		// Fall back to web push (browser)
		console.log('[push] Web platform detected — using Firebase web push');
		return initWebPush();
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
