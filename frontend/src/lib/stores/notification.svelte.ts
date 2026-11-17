import { api, ApiError } from '$lib/api';
import type { Notification } from '$lib/types';

class NotificationStore {
	items = $state<Notification[]>([]);
	unreadCount = $derived(this.items.filter((n) => !n.is_read).length);
	loading = $state(false);

	async fetch(): Promise<void> {
		this.loading = true;
		try {
			const res = await api.get<{ notifications: Notification[]; total: number }>('/notifications');
			if (res.success && res.data) {
				this.items = res.data.notifications ?? [];
			}
		} catch {
			// silent
		} finally {
			this.loading = false;
		}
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
		this.items = [notification, ...this.items];
		if (typeof window !== 'undefined' && 'Notification' in window && Notification.permission === 'granted') {
			new Notification(notification.title, { body: notification.message });
		}
	}

	async requestPushPermission(): Promise<boolean> {
		if (typeof window === 'undefined' || !('Notification' in window)) return false;
		if (Notification.permission === 'granted') return true;
		if (Notification.permission === 'denied') return false;
		const result = await Notification.requestPermission();
		return result === 'granted';
	}
}

export const notifications = new NotificationStore();
