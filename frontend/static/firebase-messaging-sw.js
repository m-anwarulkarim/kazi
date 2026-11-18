// Firebase Cloud Messaging background service worker.
//
// Service workers cannot read Vite/SvelteKit env vars, so the Firebase web
// config below must be filled in by hand after creating a Firebase project
// at https://console.firebase.google.com -> Project Settings -> General.
// These are public client-side values (not secrets) and must match the
// PUBLIC_FIREBASE_* values in your .env file exactly.
importScripts('https://www.gstatic.com/firebasejs/11.4.0/firebase-app-compat.js');
importScripts('https://www.gstatic.com/firebasejs/11.4.0/firebase-messaging-compat.js');

firebase.initializeApp({
	apiKey: 'AIzaSyB3qMnve_Zu-X5_jTo0jleiXZVScDtZSvs',
	authDomain: 'kazi-superapp.firebaseapp.com',
	projectId: 'kazi-superapp',
	storageBucket: 'kazi-superapp.firebasestorage.app',
	messagingSenderId: '156552405997',
	appId: '1:156552405997:web:7e95c27dd19a4aac02bde4'
});

const messaging = firebase.messaging();

messaging.onBackgroundMessage((payload) => {
	const title = payload.notification?.title || payload.data?.title || 'KAZI SuperApp';
	const body = payload.notification?.body || payload.data?.body || '';
	const linkUrl = payload.data?.link_url || '/';

	self.registration.showNotification(title, {
		body,
		icon: '/favicon.svg',
		badge: '/favicon.svg',
		data: { linkUrl }
	});
});

self.addEventListener('notificationclick', (event) => {
	event.notification.close();
	const linkUrl = event.notification.data?.linkUrl || '/';
	event.waitUntil(self.clients.openWindow(linkUrl));
});
