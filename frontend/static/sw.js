// KAZI SuperApp Offline-First Service Worker (Phase 7)
const CACHE_NAME = 'kazi-superapp-v7';
const STATIC_ASSETS = ['/', '/manifest.json', '/favicon.svg', '/global', '/grocery', '/cart'];

self.addEventListener('install', (event) => {
	event.waitUntil(
		caches.open(CACHE_NAME).then((cache) => cache.addAll(STATIC_ASSETS)).catch(() => Promise.resolve())
	);
	self.skipWaiting();
});

self.addEventListener('activate', (event) => {
	event.waitUntil(
		caches.keys().then((keys) =>
			Promise.all(keys.filter((k) => k !== CACHE_NAME).map((k) => caches.delete(k)))
		)
	);
	self.clients.claim();
});

self.addEventListener('fetch', (event) => {
	const req = event.request;
	if (req.method !== 'GET') return;

	const url = new URL(req.url);
	if (url.origin !== self.location.origin) return;

	// Network-first with cache fallback for HTML & API GETs
	event.respondWith(
		fetch(req)
			.then((res) => {
				if (res && res.status === 200) {
					const clone = res.clone();
					caches.open(CACHE_NAME).then((cache) => cache.put(req, clone)).catch(() => {});
				}
				return res;
			})
			.catch(async () => {
				const cached = await caches.match(req);
				if (cached) return cached;
				return caches.match('/');
			})
	);
});

self.addEventListener('message', (event) => {
	if (event.data && event.data.type === 'SHOW_NOTIFICATION') {
		const title = event.data.title || 'KAZI SuperApp';
		const options = event.data.options || {};
		self.registration.showNotification(title, {
			icon: '/favicon.svg',
			badge: '/favicon.svg',
			requireInteraction: true,
			vibrate: [300, 100, 300, 100, 500, 200, 500],
			renotify: true,
			silent: false,
			...options
		});
	}
});

self.addEventListener('notificationclick', (event) => {
	event.notification.close();
	const linkUrl = event.notification.data?.linkUrl || '/';
	event.waitUntil(
		self.clients.matchAll({ type: 'window', includeUncontrolled: true }).then((clientList) => {
			for (const client of clientList) {
				if (client.url && 'focus' in client) {
					client.focus();
					if (linkUrl && linkUrl !== '/' && client.navigate) {
						return client.navigate(linkUrl);
					}
					return;
				}
			}
			if (self.clients.openWindow) {
				return self.clients.openWindow(linkUrl);
			}
		})
	);
});
