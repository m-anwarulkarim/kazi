import { auth } from './auth.svelte';
import type { TrackingMessage } from '$lib/types';

type WsCallback = (msg: TrackingMessage) => void;

class WebSocketStore {
	connected = $state(false);
	reconnecting = $state(false);

	private ws: WebSocket | null = null;
	private listeners = new Map<string, Set<WsCallback>>();
	private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
	private reconnectDelay = 1000;
	private maxReconnectDelay = 30000;
	private url = '';

	connect(orderId?: string) {
		if (typeof window === 'undefined') return;
		this.disconnect();

		const proto = window.location.protocol === 'https:' ? 'wss' : 'ws';
		const host = window.location.port === '3000' ? `${window.location.hostname}:8000` : window.location.host;
		let path = `/api/v1/ws`;
		if (orderId) path += `?order_id=${orderId}`;
		if (auth.token) path += `${orderId ? '&' : '?'}token=${auth.token}`;
		this.url = `${proto}://${host}${path}`;

		this.open();
	}

	private open() {
		try {
			this.ws = new WebSocket(this.url);
		} catch {
			this.scheduleReconnect();
			return;
		}

		this.ws.onopen = () => {
			this.connected = true;
			this.reconnecting = false;
			this.reconnectDelay = 1000;
		};

		this.ws.onmessage = (event) => {
			try {
				const raw = JSON.parse(event.data);
				const msg: TrackingMessage = {
					type: raw.type,
					order_id: raw.order_id,
					timestamp: raw.timestamp ?? Math.floor(Date.now() / 1000),
					...(raw.payload && typeof raw.payload === 'object' ? raw.payload : {}),
					...raw
				};
				const typeListeners = this.listeners.get(msg.type);
				if (typeListeners) {
					for (const cb of typeListeners) cb(msg);
				}
				const allListeners = this.listeners.get('*');
				if (allListeners) {
					for (const cb of allListeners) cb(msg);
				}
			} catch {
				// ignore malformed messages
			}
		};

		this.ws.onclose = () => {
			this.connected = false;
			this.scheduleReconnect();
		};

		this.ws.onerror = () => {
			this.ws?.close();
		};
	}

	private scheduleReconnect() {
		if (this.reconnectTimer) return;
		this.reconnecting = true;
		this.reconnectTimer = setTimeout(() => {
			this.reconnectTimer = null;
			this.open();
		}, this.reconnectDelay);
		this.reconnectDelay = Math.min(this.reconnectDelay * 2, this.maxReconnectDelay);
	}

	on(type: string, callback: WsCallback): () => void {
		if (!this.listeners.has(type)) {
			this.listeners.set(type, new Set());
		}
		this.listeners.get(type)!.add(callback);
		return () => this.listeners.get(type)?.delete(callback);
	}

	send(data: Record<string, unknown>) {
		if (this.ws?.readyState === WebSocket.OPEN) {
			this.ws.send(JSON.stringify(data));
		}
	}

	disconnect() {
		if (this.reconnectTimer) {
			clearTimeout(this.reconnectTimer);
			this.reconnectTimer = null;
		}
		this.reconnecting = false;
		if (this.ws) {
			this.ws.onclose = null;
			this.ws.close();
			this.ws = null;
		}
		this.connected = false;
	}
}

export const ws = new WebSocketStore();
