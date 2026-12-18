import { api } from '$lib/api';
import { toast } from 'svelte-sonner';

const STORAGE_KEY = 'kazi_bg_seek_v1';
const SESSION_KEY = 'kazi_seek_sess';

export interface ActiveBackgroundSeek {
	portal: 'customer' | 'merchant';
	taskId: string;
	query: string;
	countryCode: string;
	status: 'seeking' | 'matched' | 'ended' | 'expired';
	matchedCount: number;
	minimized: boolean;
	results: any[];
	startedAt: number;
}

function getSeekSessionKey(): string {
	if (typeof window === 'undefined') return '';
	let sk = window.localStorage.getItem(SESSION_KEY) || '';
	if (!sk) {
		sk = `guest-${Math.random().toString(36).slice(2, 12)}`;
		window.localStorage.setItem(SESSION_KEY, sk);
	}
	return sk;
}

class BackgroundSeekStore {
	active = $state<ActiveBackgroundSeek | null>(null);
	stopping = $state(false);
	private pollTimer: ReturnType<typeof setInterval> | null = null;
	private wsBound = false;

	constructor() {
		if (typeof window !== 'undefined') {
			this.restore();
			this.bindWS();
		}
	}

	private persist() {
		if (typeof window === 'undefined') return;
		try {
			if (!this.active) {
				window.localStorage.removeItem(STORAGE_KEY);
			} else {
				const { results: _omit, ...slim } = this.active;
				window.localStorage.setItem(STORAGE_KEY, JSON.stringify(slim));
			}
		} catch {
			// ignore storage errors
		}
	}

	private restore() {
		try {
			const raw = window.localStorage.getItem(STORAGE_KEY);
			if (!raw) return;
			const parsed = JSON.parse(raw);
			if (!parsed?.taskId || !parsed?.query) return;
			// Expire stale entries older than 30m
			if (Date.now() - (parsed.startedAt || 0) > 30 * 60_000) {
				window.localStorage.removeItem(STORAGE_KEY);
				return;
			}
			this.active = { ...parsed, results: [] };
			if (parsed.status === 'seeking') {
				this.startPolling();
			} else if (parsed.status === 'matched' && parsed.portal === 'customer') {
				void this.pollOnce();
			}
		} catch {
			// ignore corrupt state
		}
	}

	private bindWS() {
		if (this.wsBound || typeof window === 'undefined') return;
		this.wsBound = true;
		window.addEventListener('kazi:ws:message', (ev: Event) => {
			const detail = (ev as CustomEvent<string>)?.detail;
			if (!detail) return;
			try {
				const parsed = JSON.parse(detail);
				if (parsed?.notif_type === 'sourcing_seek' || parsed?.data?.entity_type === 'sourcing_seek') {
					void this.pollOnce();
				}
			} catch {
				// ignore
			}
		});
	}

	private stopPolling() {
		if (this.pollTimer) {
			clearInterval(this.pollTimer);
			this.pollTimer = null;
		}
	}

	private startPolling() {
		this.stopPolling();
		this.pollTimer = setInterval(() => void this.pollOnce(), 4000);
	}

	async pollOnce(): Promise<void> {
		const cur = this.active;
		if (!cur) {
			this.stopPolling();
			return;
		}
		try {
			if (cur.portal === 'customer') {
				const res = await api.get<{
					status: 'seeking' | 'matched' | 'ended' | 'expired';
					matched_count: number;
					results?: any[];
				}>(`/sourcing/seek/${cur.taskId}`);
				if (res.success && res.data && this.active?.taskId === cur.taskId) {
					const prevStatus = this.active.status;
					this.active = {
						...this.active,
						status: res.data.status,
						matchedCount: res.data.matched_count || (res.data.results?.length ?? 0),
						results: Array.isArray(res.data.results) ? res.data.results : this.active.results
					};
					this.persist();
					if (res.data.status !== 'seeking') {
						this.stopPolling();
						if (prevStatus === 'seeking' && res.data.status === 'matched' && this.active.matchedCount > 0) {
							toast.success(`Found ${this.active.matchedCount} global deals for "${this.active.query}"!`);
						}
					}
				}
			} else {
				const res = await api.get<{ tasks: any[] }>('/merchant/sourcing/seek');
				const row = res.success && Array.isArray(res.data?.tasks)
					? res.data.tasks.find((t: any) => t.id === cur.taskId)
					: null;
				if (row && this.active?.taskId === cur.taskId) {
					const prevStatus = this.active.status;
					this.active = {
						...this.active,
						status: row.status,
						matchedCount: row.matched_count || (Array.isArray(row.results) ? row.results.length : 0),
						results: Array.isArray(row.results) ? row.results : this.active.results
					};
					this.persist();
					if (row.status !== 'seeking') {
						this.stopPolling();
						if (prevStatus === 'seeking' && row.status === 'matched' && this.active.matchedCount > 0) {
							toast.success(`Found ${this.active.matchedCount} supplier matches for "${this.active.query}"!`);
						}
					}
				}
			}
		} catch {
			// non-blocking
		}
	}

	async startCustomerSeek(query: string, countryCode: string, imageUrl = ''): Promise<void> {
		const q = query.trim();
		if (q.length < 2) return;
		if (
			this.active &&
			this.active.portal === 'customer' &&
			this.active.query.toLowerCase() === q.toLowerCase() &&
			this.active.status === 'seeking'
		) {
			return;
		}
		try {
			const res = await api.post<{ task_id: string; cached_matches?: any[] }>('/sourcing/seek', {
				query: q,
				scope: 'global',
				image_url: imageUrl,
				session_key: getSeekSessionKey(),
				country_code: countryCode || 'GB'
			});
			if (res.success && res.data?.task_id) {
				const cached = Array.isArray(res.data.cached_matches) ? res.data.cached_matches : [];
				this.active = {
					portal: 'customer',
					taskId: res.data.task_id,
					query: q,
					countryCode: countryCode || 'GB',
					status: 'seeking',
					matchedCount: cached.length,
					minimized: false,
					results: cached,
					startedAt: Date.now()
				};
				this.persist();
				this.startPolling();
			}
		} catch {
			// non-blocking
		}
	}

	async loadCustomerSeekById(taskId: string): Promise<any[]> {
		if (!taskId) return [];
		try {
			const res = await api.get<{
				id: string;
				query: string;
				status: 'seeking' | 'matched' | 'ended' | 'expired';
				matched_count: number;
				results?: any[];
			}>(`/sourcing/seek/${taskId}`);
			if (res.success && res.data) {
				const results = Array.isArray(res.data.results) ? res.data.results : [];
				this.active = {
					portal: 'customer',
					taskId: res.data.id || taskId,
					query: res.data.query || '',
					countryCode: 'GB',
					status: res.data.status,
					matchedCount: res.data.matched_count || results.length,
					minimized: false,
					results,
					startedAt: Date.now()
				};
				this.persist();
				if (res.data.status === 'seeking') this.startPolling();
				return results;
			}
		} catch {
			// ignore
		}
		return [];
	}

	trackMerchantSeek(taskId: string, query: string, countryCode = 'GB') {
		this.active = {
			portal: 'merchant',
			taskId,
			query,
			countryCode,
			status: 'seeking',
			matchedCount: 0,
			minimized: false,
			results: [],
			startedAt: Date.now()
		};
		this.persist();
		this.startPolling();
	}

	keepBrowsing() {
		if (!this.active) return;
		this.active = { ...this.active, minimized: true };
		this.persist();
		toast.info("We'll notify your bell as soon as global matches are ready!");
	}

	async stopActive(): Promise<void> {
		const cur = this.active;
		if (!cur || this.stopping) return;
		this.stopping = true;
		try {
			const ep =
				cur.portal === 'merchant'
					? `/merchant/sourcing/seek/${cur.taskId}/end`
					: `/sourcing/seek/${cur.taskId}/end`;
			await api.post(ep, {});
			this.stopPolling();
			this.active = { ...cur, status: 'ended' };
			this.persist();
			toast.info('Background search stopped.');
		} catch {
			toast.error('Could not stop background search');
		} finally {
			this.stopping = false;
		}
	}

	dismiss() {
		this.stopPolling();
		this.active = null;
		this.persist();
	}
}

export const backgroundSeekStore = new BackgroundSeekStore();
