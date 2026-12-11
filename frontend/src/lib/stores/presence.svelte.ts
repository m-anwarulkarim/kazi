import { auth } from './auth.svelte';
import { api } from '$lib/api';

export interface PresenceEntry {
	user_id: string;
	name: string;
	initials: string;
	avatar_url?: string;
	role: string;
	scope: string;
	route_key: string;
	sub_tab?: string;
	entity_id?: string;
	entity_label?: string;
	updated_at: number;
}

const AVATAR_PALETTE = [
	'bg-indigo-600 text-white',
	'bg-emerald-600 text-white',
	'bg-amber-600 text-white',
	'bg-rose-600 text-white',
	'bg-sky-600 text-white',
	'bg-violet-600 text-white',
	'bg-teal-600 text-white',
	'bg-fuchsia-600 text-white'
];

export function getPresenceColor(userId: string): string {
	let hash = 0;
	for (let i = 0; i < userId.length; i++) {
		hash = (hash * 31 + userId.charCodeAt(i)) | 0;
	}
	return AVATAR_PALETTE[Math.abs(hash) % AVATAR_PALETTE.length];
}

const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
const NUM_RE = /^\d+$/;

export function normalizePresenceRoute(pathname: string): { routeKey: string; detectedEntityId?: string } {
	const clean = (pathname || '/').split('?')[0].split('#')[0].replace(/\/+$/, '') || '/';
	const segments = clean.split('/').filter(Boolean);
	let detectedEntityId: string | undefined;
	const kept: string[] = [];

	for (const seg of segments) {
		if (UUID_RE.test(seg) || NUM_RE.test(seg)) {
			detectedEntityId = seg;
			break;
		}
		if (seg === 'edit' || seg === 'new' || seg === 'create') {
			break;
		}
		kept.push(seg);
	}
	return {
		routeKey: '/' + kept.join('/'),
		detectedEntityId
	};
}

const ROOT_ONLY_ROUTES = new Set(['/', '/admin', '/merchant']);

function extractQueryTab(href: string): string {
	const qIdx = (href || '').indexOf('?');
	if (qIdx === -1) return '';
	try {
		const params = new URLSearchParams(href.slice(qIdx + 1).split('#')[0]);
		return (params.get('tab') || '').trim().toLowerCase();
	} catch {
		return '';
	}
}

export function matchesPresenceRoute(
	entryRouteKey: string,
	href: string,
	entrySubTab?: string
): boolean {
	const target = normalizePresenceRoute(href).routeKey;
	const rk = normalizePresenceRoute(entryRouteKey).routeKey;
	if (!target || !rk) return false;

	const hrefTab = extractQueryTab(href);
	const exactMatch = rk === target;
	const childMatch = !ROOT_ONLY_ROUTES.has(target) && rk.startsWith(target + '/');
	if (!exactMatch && !childMatch) return false;

	if (hrefTab && entrySubTab) {
		return entrySubTab.trim().toLowerCase() === hrefTab;
	}
	return true;
}

class PresenceStore {
	connected = $state(false);
	users = $state<PresenceEntry[]>([]);
	scope = $state<'admin' | 'merchant' | null>(null);

	private merchantId = '';
	private routeKey = '/';
	private subTab = '';
	private entityId = '';
	private entityLabel = '';

	private ws: WebSocket | null = null;
	private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
	private heartbeatTimer: ReturnType<typeof setInterval> | null = null;
	private debounceTimer: ReturnType<typeof setTimeout> | null = null;
	private reconnectDelay = 1500;
	private maxReconnectDelay = 30000;
	private destroyed = false;

	private onVisibilityChange = () => {
		if (typeof document === 'undefined' || !this.scope) return;
		if (document.visibilityState === 'visible') {
			this.pushUpdateNow();
		}
	};

	private onPageHide = () => {
		this.sendLeaveBeacon();
	};

	get allActiveOthers(): PresenceEntry[] {
		const me = auth.user?.id;
		return this.users.filter((u) => !me || u.user_id !== me);
	}

	othersOnRoute(href: string): PresenceEntry[] {
		const seen = new Set<string>();
		const out: PresenceEntry[] = [];
		for (const u of this.allActiveOthers) {
			if (seen.has(u.user_id)) continue;
			if (matchesPresenceRoute(u.route_key, href, u.sub_tab)) {
				seen.add(u.user_id);
				out.push(u);
			}
		}
		return out;
	}

	othersInRoutes(routes: string[]): PresenceEntry[] {
		if (!routes || routes.length === 0) return [];
		const seen = new Set<string>();
		const out: PresenceEntry[] = [];
		for (const u of this.allActiveOthers) {
			if (seen.has(u.user_id)) continue;
			if (routes.some((href) => matchesPresenceRoute(u.route_key, href, u.sub_tab))) {
				seen.add(u.user_id);
				out.push(u);
			}
		}
		return out;
	}

	othersOnTab(routeKey: string, subTab: string): PresenceEntry[] {
		const targetRoute = normalizePresenceRoute(routeKey).routeKey;
		const targetTab = subTab.trim().toLowerCase();
		return this.allActiveOthers.filter((u) => {
			const rk = normalizePresenceRoute(u.route_key).routeKey;
			return rk === targetRoute && (u.sub_tab || '').trim().toLowerCase() === targetTab;
		});
	}

	othersOnEntity(entityId: string): PresenceEntry[] {
		const target = entityId.trim();
		if (!target) return [];
		return this.allActiveOthers.filter((u) => (u.entity_id || '').trim() === target);
	}

	connect(scope: 'admin' | 'merchant', merchantId = '') {
		if (typeof window === 'undefined') return;
		if (this.scope === scope && this.merchantId === merchantId && (this.ws || this.heartbeatTimer)) {
			return;
		}
		this.disconnect();
		this.destroyed = false;
		this.scope = scope;
		this.merchantId = merchantId;

		window.addEventListener('pagehide', this.onPageHide);
		document.addEventListener('visibilitychange', this.onVisibilityChange);

		this.openWS();
		this.heartbeatTimer = setInterval(() => {
			if (typeof document !== 'undefined' && document.visibilityState !== 'visible') return;
			this.pushUpdateNow();
		}, 12000);
	}

	setPresenceContext(ctx: {
		routeKey?: string;
		subTab?: string;
		entityId?: string;
		entityLabel?: string;
	}) {
		if (ctx.routeKey !== undefined) {
			const norm = normalizePresenceRoute(ctx.routeKey);
			const routeChanged = norm.routeKey !== this.routeKey;
			this.routeKey = norm.routeKey;
			if (routeChanged) {
				this.subTab = ctx.subTab ?? '';
				this.entityId = ctx.entityId ?? norm.detectedEntityId ?? '';
				this.entityLabel = ctx.entityLabel ?? '';
			}
		}
		if (ctx.subTab !== undefined) this.subTab = ctx.subTab;
		if (ctx.entityId !== undefined) this.entityId = ctx.entityId;
		if (ctx.entityLabel !== undefined) this.entityLabel = ctx.entityLabel;

		if (!this.scope) return;
		if (this.debounceTimer) clearTimeout(this.debounceTimer);
		this.debounceTimer = setTimeout(() => {
			this.debounceTimer = null;
			this.pushUpdateNow();
		}, 150);
	}

	private buildWsUrl(): string {
		const proto = window.location.protocol === 'https:' ? 'wss' : 'ws';
		const host =
			window.location.port === '3000' ? `${window.location.hostname}:8000` : window.location.host;
		const params = new URLSearchParams();
		if (this.scope) params.set('scope', this.scope);
		if (this.merchantId) params.set('merchant_id', this.merchantId);
		if (this.routeKey) params.set('route_key', this.routeKey);
		if (auth.token) params.set('token', auth.token);
		return `${proto}://${host}/api/v1/presence/ws?${params.toString()}`;
	}

	private openWS() {
		if (this.destroyed || !this.scope || !auth.token) return;
		try {
			this.ws = new WebSocket(this.buildWsUrl());
		} catch {
			this.scheduleReconnect();
			return;
		}

		this.ws.onopen = () => {
			this.connected = true;
			this.reconnectDelay = 1500;
			this.pushUpdateNow();
		};

		this.ws.onmessage = (ev) => {
			try {
				const msg = JSON.parse(ev.data);
				if (msg?.type === 'presence_snapshot' && Array.isArray(msg.users)) {
					this.users = msg.users;
				}
			} catch {
				// ignore malformed frame
			}
		};

		this.ws.onclose = () => {
			this.connected = false;
			this.ws = null;
			if (!this.destroyed) {
				this.scheduleReconnect();
			}
		};

		this.ws.onerror = () => {
			this.ws?.close();
		};
	}

	private scheduleReconnect() {
		if (this.reconnectTimer || this.destroyed) return;
		this.reconnectTimer = setTimeout(() => {
			this.reconnectTimer = null;
			this.openWS();
		}, this.reconnectDelay);
		this.reconnectDelay = Math.min(this.reconnectDelay * 2, this.maxReconnectDelay);
	}

	private pushUpdateNow() {
		if (!this.scope || !auth.token) return;
		const payload = {
			type: 'presence_update',
			scope: this.scope,
			merchant_id: this.merchantId || undefined,
			route_key: this.routeKey,
			sub_tab: this.subTab,
			entity_id: this.entityId,
			entity_label: this.entityLabel
		};

		if (this.ws && this.ws.readyState === WebSocket.OPEN) {
			try {
				this.ws.send(JSON.stringify(payload));
				return;
			} catch {
				// fall through to HTTP heartbeat
			}
		}

		void api
			.post<{ scope: string; users: PresenceEntry[] }>('/presence/heartbeat', payload)
			.then((res) => {
				if (res.success && Array.isArray(res.data?.users)) {
					this.users = res.data.users;
				}
			})
			.catch(() => {});
	}

	private sendLeaveBeacon() {
		if (!this.scope || !auth.token || typeof window === 'undefined') return;
		const base =
			window.location.port === '3000'
				? `${window.location.protocol}//${window.location.hostname}:8000`
				: '';
		try {
			void fetch(`${base}/api/v1/presence/leave`, {
				method: 'POST',
				keepalive: true,
				headers: {
					'Content-Type': 'application/json',
					Authorization: `Bearer ${auth.token}`
				},
				body: JSON.stringify({
					scope: this.scope,
					merchant_id: this.merchantId || undefined
				})
			});
		} catch {
			// ignore
		}
	}

	disconnect() {
		this.destroyed = true;
		if (this.scope) {
			this.sendLeaveBeacon();
		}
		if (typeof window !== 'undefined') {
			window.removeEventListener('pagehide', this.onPageHide);
		}
		if (typeof document !== 'undefined') {
			document.removeEventListener('visibilitychange', this.onVisibilityChange);
		}
		if (this.reconnectTimer) {
			clearTimeout(this.reconnectTimer);
			this.reconnectTimer = null;
		}
		if (this.heartbeatTimer) {
			clearInterval(this.heartbeatTimer);
			this.heartbeatTimer = null;
		}
		if (this.debounceTimer) {
			clearTimeout(this.debounceTimer);
			this.debounceTimer = null;
		}
		if (this.ws) {
			this.ws.onclose = null;
			this.ws.close();
			this.ws = null;
		}
		this.connected = false;
		this.scope = null;
		this.users = [];
	}
}

export const presence = new PresenceStore();
