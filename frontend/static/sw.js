// KAZI SuperApp service worker.
//
// Speed first, correctness always:
//  - hashed build files (/_app/immutable/*) are cached forever (cache-first) -> repeat visits are instant;
//  - images/fonts/static files use stale-while-revalidate -> instant paint, refreshed in the background;
//  - page navigations go to the network, with an offline page only when the network is down;
//  - API calls and anything carrying credentials are NEVER cached here (they are per-user and live).
// Cache names carry the build version, so every deploy retires the previous caches by itself.

const SW_LOGIC = 'v9'; // bump only when this file's behaviour changes
const OFFLINE_URL = '/offline.html';
const PRECACHE = [OFFLINE_URL, '/favicon.svg', '/manifest.json'];

function buildVersion() {
	return fetch(`/_app/version.json?t=${Date.now()}`, { cache: 'no-store' })
		.then((r) => r.json())
		.then((j) => String(j.version || 'dev'))
		.catch(() => 'dev');
}
const cacheNameFor = async () => `kazi-${SW_LOGIC}-${await buildVersion()}`;

self.addEventListener('install', (event) => {
	event.waitUntil(
		cacheNameFor()
			.then((name) => caches.open(name))
			.then((cache) => cache.addAll(PRECACHE))
			.catch(() => {})
	);
	self.skipWaiting();
});

self.addEventListener('activate', (event) => {
	event.waitUntil(
		(async () => {
			const keep = await cacheNameFor();
			const keys = await caches.keys();
			await Promise.all(keys.filter((k) => k !== keep).map((k) => caches.delete(k)));
			await self.clients.claim();
		})()
	);
});

function isStaticAsset(req, url) {
	return (
		req.destination === 'image' ||
		req.destination === 'font' ||
		url.pathname.startsWith('/images/') ||
		url.pathname.startsWith('/aurora/') ||
		url.pathname.startsWith('/videos/') ||
		url.pathname === '/favicon.svg'
	);
}

self.addEventListener('fetch', (event) => {
	const req = event.request;
	if (req.method !== 'GET') return;
	const url = new URL(req.url);
	if (url.origin !== self.location.origin) return;
	// Per-user / live data: leave it entirely to the network.
	if (url.pathname.startsWith('/api/') || req.headers.has('authorization')) return;
	if (url.pathname.startsWith('/uploads/')) return;

	// Hashed build output: the file name changes whenever the content does, so cache-first is safe.
	if (url.pathname.startsWith('/_app/immutable/')) {
		event.respondWith(
			(async () => {
				const cache = await caches.open(await cacheNameFor());
				const hit = await cache.match(req);
				if (hit) return hit;
				const res = await fetch(req);
				if (res && res.status === 200) cache.put(req, res.clone()).catch(() => {});
				return res;
			})()
		);
		return;
	}

	// Images, fonts, static media: show the cached copy now, refresh it in the background.
	if (isStaticAsset(req, url)) {
		event.respondWith(
			(async () => {
				const cache = await caches.open(await cacheNameFor());
				const hit = await cache.match(req);
				const refresh = fetch(req)
					.then((res) => {
						if (res && res.status === 200) cache.put(req, res.clone()).catch(() => {});
						return res;
					})
					.catch(() => hit);
				return hit || refresh;
			})()
		);
		return;
	}

	// Pages: always the network (HTML can contain per-user data); offline page only when it is down.
	if (req.mode === 'navigate') {
		event.respondWith(
			fetch(req).catch(async () => (await caches.match(OFFLINE_URL)) || Response.error())
		);
	}
});

self.addEventListener('message', (event) => {
	if (event.data && event.data.type === 'CLEAR_CACHES') {
		event.waitUntil(
			caches
				.keys()
				.then((keys) => Promise.all(keys.map((k) => caches.delete(k))))
				.then(() => self.clients.claim())
				.then(() => {
					if (event.ports && event.ports[0]) {
						event.ports[0].postMessage({ cleared: true });
					} else if (event.source && 'postMessage' in event.source) {
						event.source.postMessage({ type: 'CACHES_CLEARED' });
					}
				})
				.catch(() => {})
		);
		return;
	}
	if (event.data && event.data.type === 'SKIP_WAITING') {
		self.skipWaiting();
		return;
	}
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
