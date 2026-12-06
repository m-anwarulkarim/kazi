import { goto } from '$app/navigation';
import { api } from '$lib/api';
import { getAccessToken, getRefreshTokenValue } from '$lib/auth/tab-session';
import { auth } from '$lib/stores/auth.svelte';
import { toast } from 'svelte-sonner';
import type { Notification } from '$lib/types';
import {
	showDesktopNotification,
	requestDesktopNotificationPermission,
	registerServiceWorker,
	isDuplicateNotification
} from '$lib/utils/desktop-notification';
import { notificationSound } from '$lib/utils/notification-sound';
import { Capacitor } from '@capacitor/core';
import { t } from '$lib/i18n/index.svelte.js';

function parseNotificationData(raw: unknown): Record<string, unknown> | undefined {
	if (raw == null) return undefined;
	if (typeof raw === 'string') {
		try {
			const parsed = JSON.parse(raw);
			return parsed && typeof parsed === 'object' ? (parsed as Record<string, unknown>) : undefined;
		} catch {
			return undefined;
		}
	}
	if (typeof raw === 'object') {
		return raw as Record<string, unknown>;
	}
	return undefined;
}

function normalizeNotification(raw: any): Notification {
	return {
		...raw,
		id: raw?.id ?? crypto.randomUUID(),
		user_id: raw?.user_id ?? '',
		title: raw?.title ?? '',
		message: raw?.message || raw?.body || '',
		type: String(raw?.type ?? raw?.notif_type ?? 'info').toLowerCase(),
		is_read: Boolean(raw?.is_read),
		data: parseNotificationData(raw?.data),
		created_at: raw?.created_at ?? new Date().toISOString()
	};
}

class NotificationStore {
	items = $state<Notification[]>([]);
	unreadCount = $derived(this.items.filter((n) => !n.is_read).length);
	loading = $state(false);
	connected = $state(false);

	private ws: WebSocket | null = null;
	private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
	private reconnectDelay = 1000;
	private maxReconnectDelay = 30000;
	private intentionalClose = false;

	private nativePushListenerAttached = false;
	private appStateListenerAttached = false;
	private authRefreshListenerAttached = false;

	async fetch(): Promise<void> {
		this.loading = true;
		try {
			const res = await api.get<{ notifications: Notification[]; total: number }>('/notifications');
			if (res.success && res.data) {
				this.items = (res.data.notifications ?? []).map((item) => normalizeNotification(item));
			}
		} catch {
			// silent
		} finally {
			this.loading = false;
		}

		this.connectWS();
		this.listenNativePush();
		this.listenAppState();
	}

	/** Listen for native push notifications forwarded from Capacitor plugin */
	private listenNativePush() {
		if (typeof window === 'undefined' || this.nativePushListenerAttached) return;
		if (!Capacitor.isNativePlatform()) return;
		this.nativePushListenerAttached = true;

		window.addEventListener('kazi:native-push', ((event: CustomEvent) => {
			const detail = event.detail;
			const notif = normalizeNotification({
				id: crypto.randomUUID(),
				user_id: '',
				title: detail.title ?? '',
				message: detail.body || '',
				type: (detail.type ?? 'info').toLowerCase(),
				is_read: false,
				data: detail.data,
				created_at: new Date().toISOString()
			});
			this.push(notif);
		}) as EventListener);
	}

	/** On Capacitor, reconnect WebSocket when app comes back to foreground */
	private async listenAppState() {
		if (typeof window === 'undefined' || this.appStateListenerAttached) return;
		if (!Capacitor.isNativePlatform()) return;
		this.appStateListenerAttached = true;

		try {
			const { App } = await import('@capacitor/app');
			App.addListener('appStateChange', (state) => {
				if (state.isActive) {
					// App came back to foreground — reconnect WS + refresh
					console.log('[notif] App resumed — reconnecting WS');
					this.disconnectWS();
					this.reconnectDelay = 1000;
					if (auth.token) {
						this.connectWS();
						// Refresh notifications in case we missed any while backgrounded
						this.fetch();
					}
				}
			});
		} catch (err) {
			console.warn('[notif] App state listener not available', err);
		}
	}

	connectWS() {
		if (typeof window === 'undefined') return;
		if (!this.authRefreshListenerAttached) {
			this.authRefreshListenerAttached = true;
			window.addEventListener('auth:refreshed', () => {
				if (this.intentionalClose) return;
				if (this.ws && this.ws.readyState !== WebSocket.OPEN) {
					this.ws.onclose = null;
					this.ws.close();
					this.ws = null;
				}
				if (!this.ws || this.ws.readyState === WebSocket.CLOSED) {
					this.reconnectDelay = 1000;
					this.connectWS();
				}
			});
		}
		if (this.ws && (this.ws.readyState === WebSocket.OPEN || this.ws.readyState === WebSocket.CONNECTING)) return;
		const token =
			(typeof window !== 'undefined' &&
				getAccessToken()) ||
			auth.token;
		if (!token) return;

		this.intentionalClose = false;
		const proto = window.location.protocol === 'https:' ? 'wss' : 'ws';
		const host = window.location.port === '3000' ? `${window.location.hostname}:8000` : window.location.host;
		const url = `${proto}://${host}/api/v1/notifications/ws?token=${token}`;

		try {
			this.ws = new WebSocket(url);
		} catch {
			this.scheduleReconnect();
			return;
		}

		this.ws.onopen = () => {
			this.connected = true;
			this.reconnectDelay = 1000;
		};

		this.ws.onmessage = (event) => {
			// Broadcast raw frame to badge-counts store and any other subscribers.
			if (typeof window !== 'undefined') {
				window.dispatchEvent(new CustomEvent('kazi:ws:message', { detail: event.data }));
			}
			try {
				const data = JSON.parse(event.data);
				if (data.type === 'notification') {
					const notif = normalizeNotification({
						id: data.id ?? crypto.randomUUID(),
						user_id: '',
						title: data.title ?? '',
						message: data.message || data.body || '',
						type: (data.notif_type ?? 'info').toLowerCase(),
						is_read: false,
						data: data.data,
						created_at: data.timestamp ? new Date(data.timestamp * 1000).toISOString() : new Date().toISOString()
					});
					this.push(notif);
				}
			} catch {
				// ignore malformed messages
			}
		};

		this.ws.onclose = () => {
			this.connected = false;
			if (!this.intentionalClose) {
				this.scheduleReconnect();
			}
		};

		this.ws.onerror = () => {
			this.ws?.close();
		};
	}

	disconnectWS() {
		this.intentionalClose = true;
		if (this.reconnectTimer) {
			clearTimeout(this.reconnectTimer);
			this.reconnectTimer = null;
		}
		if (this.ws) {
			this.ws.onclose = null;
			this.ws.close();
			this.ws = null;
		}
		this.connected = false;
	}

	private refreshingToken = false;

	private scheduleReconnect() {
		if (this.reconnectTimer || this.intentionalClose) return;
		this.reconnectTimer = setTimeout(async () => {
			this.reconnectTimer = null;
			if (!auth.token || this.intentionalClose) return;
			const refreshToken = getRefreshTokenValue();
			if (refreshToken && !this.refreshingToken) {
				this.refreshingToken = true;
				try {
					const res = await fetch('/api/v1/auth/refresh', {
						method: 'POST',
						headers: { 'Content-Type': 'application/json' },
						body: JSON.stringify({ refresh_token: refreshToken })
					});
					if (res.ok) {
						const body = await res.json().catch(() => null);
						const nextAccess = body?.data?.access_token;
						if (nextAccess && typeof window !== 'undefined') {
							// Tab-scoped: update this tab's session; the shared mirror is left to api.ts.
							sessionStorage.setItem('access_token', nextAccess);
							if (body?.data?.refresh_token) {
								sessionStorage.setItem('refresh_token', body.data.refresh_token);
							}
						}
					}
				} catch {
					// keep retrying with current token
				} finally {
					this.refreshingToken = false;
				}
			}
			if (auth.token && !this.intentionalClose) {
				this.connectWS();
			}
		}, this.reconnectDelay);
		this.reconnectDelay = Math.min(this.reconnectDelay * 2, this.maxReconnectDelay);
	}

	async markRead(id: string): Promise<void> {
		try {
			await api.put(`/notifications/${id}/read`);
			const item = this.items.find((n) => n.id === id);
			if (item) item.is_read = true;
		} catch {
			// silent
		}
	}

	async markAllRead(): Promise<void> {
		try {
			await api.put('/notifications/read-all');
			for (const n of this.items) n.is_read = true;
		} catch {
			// silent
		}
	}

	push(notification: Notification) {
		const normalized = normalizeNotification(notification);
		// Deduplicate against duplicate WS frames, reconnects, and simultaneous FCM delivery
		const contentKey = `fg:${normalized.title.trim().toLowerCase()}|${normalized.message.trim().toLowerCase()}`;
		if (this.items.some((n) => n.id === normalized.id) || isDuplicateNotification(contentKey)) {
			return;
		}
		this.items = [normalized, ...this.items];

		// Play synthesized Web Audio chime / loud urgent alert
		notificationSound.playByType(normalized.type);

		if (typeof window !== 'undefined') {
			window.dispatchEvent(new CustomEvent('kazi:new-notification', { detail: normalized }));
		}

		const linkUrl =
			(typeof normalized.data?.link_url === 'string' && normalized.data.link_url) ||
			(typeof normalized.data?.click_url === 'string' && normalized.data.click_url) ||
			'';
		if (linkUrl) {
			toast.info(normalized.title, {
				description: normalized.message,
				duration: 6000,
				action: {
					label: 'দেখুন →',
					onClick: () => goto(linkUrl)
				}
			});
		} else {
			toast.info(normalized.title, {
				description: normalized.message,
				duration: 5000
			});
		}

		const imageUrl =
			(typeof normalized.data?.image_url === 'string' && normalized.data.image_url) ||
			(typeof normalized.data?.image === 'string' && normalized.data.image) ||
			(typeof normalized.data?.photo_url === 'string' && normalized.data.photo_url) ||
			undefined;

		const isUrgent = ['new_order', 'ride_request', 'sos', 'urgent', 'order_assigned'].includes(normalized.type);
		// Trigger real native OS / mobile notification with rich food image (when permission already granted)
		showDesktopNotification(normalized.title, {
			body: normalized.message,
			image: imageUrl,
			tag: normalized.id,
			linkUrl: linkUrl || '/notifications',
			requireInteraction: isUrgent
		});
	}

	async requestPushPermission(): Promise<boolean> {
		const res = await requestDesktopNotificationPermission();
		return res === 'granted';
	}
}

export const notifications = new NotificationStore();
