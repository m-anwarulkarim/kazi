import { goto } from '$app/navigation';
import { api } from '$lib/api';
import { auth } from '$lib/stores/auth.svelte';
import { toast } from 'svelte-sonner';
import type { Notification } from '$lib/types';
import {
	showDesktopNotification,
	requestDesktopNotificationPermission,
	registerServiceWorker
} from '$lib/utils/desktop-notification';
import { notificationSound } from '$lib/utils/notification-sound';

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
	}

	connectWS() {
		if (typeof window === 'undefined') return;
		if (this.ws && (this.ws.readyState === WebSocket.OPEN || this.ws.readyState === WebSocket.CONNECTING)) return;
		if (!auth.token) return;

		this.intentionalClose = false;
		const proto = window.location.protocol === 'https:' ? 'wss' : 'ws';
		const url = `${proto}://${window.location.host}/api/v1/notifications/ws?token=${auth.token}`;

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

	private scheduleReconnect() {
		if (this.reconnectTimer || this.intentionalClose) return;
		this.reconnectTimer = setTimeout(() => {
			this.reconnectTimer = null;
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
		this.items = [normalized, ...this.items];

		// Play synthesized Web Audio chime / loud urgent alert
		notificationSound.playByType(normalized.type);

		if (typeof window !== 'undefined') {
			window.dispatchEvent(new CustomEvent('kazi:new-notification', { detail: normalized }));
		}

		const linkUrl = typeof normalized.data?.link_url === 'string' ? normalized.data.link_url : '';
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

		// Trigger real native OS desktop notification (Windows Action Center banner)
		showDesktopNotification(normalized.title, {
			body: normalized.message,
			tag: normalized.id,
			linkUrl
		});
	}

	async requestPushPermission(): Promise<boolean> {
		const res = await requestDesktopNotificationPermission();
		return res === 'granted';
	}
}

export const notifications = new NotificationStore();
