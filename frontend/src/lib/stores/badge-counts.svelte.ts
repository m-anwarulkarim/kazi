import { api } from '$lib/api';

export interface BadgeCounts {
	// Admin-global
	pending_orders: number;
	pending_withdrawals: number;
	pending_merchant_apps: number;
	pending_merchant_changes: number;
	pending_rider_apps: number;
	open_tickets: number;
	pending_refunds: number;
	// Merchant-scoped
	merchant_orders: number;
	merchant_withdrawal: number;
	// Rider-scoped
	active_runs: number;
	pending_cashout: number;
}

function zero(): BadgeCounts {
	return {
		pending_orders: 0,
		pending_withdrawals: 0,
		pending_merchant_apps: 0,
		pending_merchant_changes: 0,
		pending_rider_apps: 0,
		open_tickets: 0,
		pending_refunds: 0,
		merchant_orders: 0,
		merchant_withdrawal: 0,
		active_runs: 0,
		pending_cashout: 0
	};
}

class BadgeCountsStore {
	counts = $state<BadgeCounts>(zero());
	private wsListener: ((e: Event) => void) | null = null;

	async fetch() {
		try {
			const res = await api.get<BadgeCounts>('/notifications/badges');
			if (res.success && res.data) {
				this.counts = { ...zero(), ...res.data };
			}
		} catch {
			// non-fatal — counts stay at zero until next refresh
		}
	}

	/** Wire up to the shared notification WebSocket.
	 *  The NotificationStore dispatches raw WS frames as `kazi:ws:message`
	 *  DOM events so multiple components can consume the same socket.
	 *  Call once from onMount inside a portal layout.
	 */
	connectWS() {
		if (this.wsListener) return;
		this.wsListener = (e: Event) => {
			const data = (e as CustomEvent<string>).detail;
			if (!data) return;
			try {
				const msg = JSON.parse(data);
				if (msg?.type === 'badge_update' && msg.counts) {
					this.counts = { ...zero(), ...msg.counts };
				}
			} catch {
				// ignore malformed frames
			}
		};
		window.addEventListener('kazi:ws:message', this.wsListener);
	}

	disconnectWS() {
		if (this.wsListener) {
			window.removeEventListener('kazi:ws:message', this.wsListener);
			this.wsListener = null;
		}
	}

	reset() {
		this.counts = zero();
	}
}

export const badgeCounts = new BadgeCountsStore();
