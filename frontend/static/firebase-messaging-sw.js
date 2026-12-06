// Firebase Cloud Messaging background service worker & OS Notification Service.
//
// Handles both FCM background pushes and local OS / Windows Action Center notifications.

try {
	importScripts('https://www.gstatic.com/firebasejs/11.4.0/firebase-app-compat.js');
	importScripts('https://www.gstatic.com/firebasejs/11.4.0/firebase-messaging-compat.js');

	const searchParams = new URLSearchParams(self.location.search || '');
	const apiKey = searchParams.get('apiKey') || 'AIzaSyB3qMnve_Zu-X5_jTo0jleiXZVScDtZSvs';
	const authDomain = searchParams.get('authDomain') || 'kazi-superapp.firebaseapp.com';
	const projectId = searchParams.get('projectId') || 'kazi-superapp';
	const storageBucket = searchParams.get('storageBucket') || 'kazi-superapp.firebasestorage.app';
	const messagingSenderId = searchParams.get('messagingSenderId') || '156552405997';
	const appId = searchParams.get('appId') || '1:156552405997:web:7e95c27dd19a4aac02bde4';

	firebase.initializeApp({
		apiKey,
		authDomain,
		projectId,
		storageBucket,
		messagingSenderId,
		appId
	});

	const messaging = firebase.messaging();

	messaging.onBackgroundMessage((payload) => {
		const title = payload.notification?.title || payload.data?.title || 'KAZI SuperApp';
		const body = payload.notification?.body || payload.data?.body || '';
		const linkUrl = payload.data?.link_url || payload.data?.click_url || '/';
		const tag = payload.data?.notification_id || payload.data?.id || (payload.data?.type ? `kazi-${payload.data.type}` : 'kazi-alert');

		// Avoid double notifications: when payload.notification is present, Firebase SDK already displays it automatically.
		// Only call showNotification manually for data-only pushes.
		if (!payload.notification) {
			const image = payload.data?.image_url || payload.data?.image || undefined;
			self.registration.showNotification(title, {
				body,
				icon: '/icons/kazi-notif-192.png',
				badge: '/icons/kazi-notif-192.png',
				...(image ? { image } : {}),
				tag,
				renotify: false,
				requireInteraction: false,
				vibrate: [200, 100, 200],
				silent: false,
				data: { linkUrl, ...(payload.data || {}) }
			});
		}

		// Broadcast to all open tabs so foreground/minimized tabs can trigger loud audio alert and live refresh
		if (self.clients && self.clients.matchAll) {
			self.clients.matchAll({ type: 'window', includeUncontrolled: true }).then((clientList) => {
				for (const client of clientList) {
					client.postMessage({
						type: 'KAZI_PUSH_RECEIVED',
						payload: {
							title,
							body,
							linkUrl,
							data: payload.data || {}
						}
					});
				}
			}).catch((err) => {
				console.warn('[firebase-messaging-sw] broadcast to clients failed:', err);
			});
		}
	});
} catch (fbErr) {
	console.warn('[firebase-messaging-sw] Firebase SDK init fallback:', fbErr);
}

self.addEventListener('install', (event) => {
	self.skipWaiting();
});

self.addEventListener('activate', (event) => {
	event.waitUntil(self.clients.claim());
});

self.addEventListener('message', (event) => {
	if (event.data && event.data.type === 'SHOW_NOTIFICATION') {
		const title = event.data.title || 'KAZI SuperApp';
		const options = event.data.options || {};
		self.registration.showNotification(title, {
			icon: '/icons/kazi-notif-192.png',
			badge: '/icons/kazi-notif-192.png',
			requireInteraction: false,
			vibrate: [200, 100, 200],
			renotify: false,
			silent: false,
			...options
		});
	}
});

self.addEventListener('notificationclick', (event) => {
	event.notification.close();
	const rawLink = event.notification.data?.linkUrl || event.notification.data?.link_url || '/';
	const targetUrl = new URL(rawLink, self.location.origin).href;
	event.waitUntil(
		self.clients.matchAll({ type: 'window', includeUncontrolled: true }).then(async (clientList) => {
			for (const client of clientList) {
				if (client.url && 'focus' in client) {
					await client.focus();
					if (rawLink && rawLink !== '/' && 'navigate' in client) {
						try {
							return await client.navigate(targetUrl);
						} catch {
							return;
						}
					}
					return;
				}
			}
			if (self.clients.openWindow) {
				return self.clients.openWindow(targetUrl);
			}
		})
	);
});
