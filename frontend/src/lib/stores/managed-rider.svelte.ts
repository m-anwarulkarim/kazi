import { goto } from '$app/navigation';
import { api } from '$lib/api';

const STORAGE_KEY = 'kazi_managed_rider';
const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export interface ManagedRiderMeta {
	id: string;
	name: string;
	phone?: string;
	vehicleType?: string;
	countryCode?: string;
	status?: string;
}

class ManagedRiderStore {
	active = $state<ManagedRiderMeta | null>(null);
	switchSeq = $state(0);

	constructor() {
		if (typeof window !== 'undefined') {
			this.hydrate();
			api.setRiderHeaderProvider(() => this.getHeaders());
		}
	}

	private hydrate() {
		if (typeof window === 'undefined') return;
		const fromUrl = new URLSearchParams(window.location.search).get('manage_rider_id')?.trim();
		if (fromUrl && UUID_RE.test(fromUrl)) {
			const existing = this.readStorage();
			const next: ManagedRiderMeta =
				existing && existing.id === fromUrl
					? existing
					: { id: fromUrl, name: existing?.id === fromUrl ? existing.name : '' };
			this.active = next;
			this.writeStorage(next);
			return;
		}
		this.active = this.readStorage();
	}

	private readStorage(): ManagedRiderMeta | null {
		if (typeof sessionStorage === 'undefined') return null;
		try {
			const raw = sessionStorage.getItem(STORAGE_KEY);
			if (!raw) return null;
			const parsed = JSON.parse(raw) as Partial<ManagedRiderMeta>;
			if (parsed?.id && UUID_RE.test(parsed.id)) {
				return {
					id: parsed.id,
					name: String(parsed.name || ''),
					phone: parsed.phone || undefined,
					vehicleType: parsed.vehicleType || undefined,
					countryCode: parsed.countryCode || undefined,
					status: parsed.status || undefined
				};
			}
		} catch {
			// ignore malformed storage
		}
		return null;
	}

	private writeStorage(meta: ManagedRiderMeta | null) {
		if (typeof sessionStorage === 'undefined') return;
		if (!meta) {
			sessionStorage.removeItem(STORAGE_KEY);
			return;
		}
		sessionStorage.setItem(STORAGE_KEY, JSON.stringify(meta));
	}

	/** Only attaches X-Manage-Rider-ID while operating inside /rider/* so /admin/* stays global. */
	getHeaders(): Record<string, string> {
		if (typeof window === 'undefined') return {};
		if (!this.active?.id) return {};
		const path = window.location.pathname;
		if (path === '/rider' || path.startsWith('/rider/')) {
			return { 'X-Manage-Rider-ID': this.active.id };
		}
		return {};
	}

	syncFromUrl(search: string): boolean {
		const id = new URLSearchParams(search).get('manage_rider_id')?.trim();
		if (!id || !UUID_RE.test(id)) return false;
		if (this.active?.id === id) return false;
		const next: ManagedRiderMeta = { id, name: '' };
		this.active = next;
		this.writeStorage(next);
		this.switchSeq += 1;
		return true;
	}

	setRider(meta: ManagedRiderMeta) {
		if (!meta?.id || !UUID_RE.test(meta.id)) return;
		const clean: ManagedRiderMeta = {
			id: meta.id,
			name: meta.name || '',
			phone: meta.phone || undefined,
			vehicleType: meta.vehicleType || undefined,
			countryCode: meta.countryCode || undefined,
			status: meta.status || undefined
		};
		this.active = clean;
		this.writeStorage(clean);
		this.switchSeq += 1;
	}

	updateProfileMeta(meta: Partial<ManagedRiderMeta> & { id: string }) {
		if (!this.active || this.active.id !== meta.id) return;
		const merged: ManagedRiderMeta = {
			...this.active,
			name: meta.name || this.active.name,
			phone: meta.phone ?? this.active.phone,
			vehicleType: meta.vehicleType ?? this.active.vehicleType,
			countryCode: meta.countryCode ?? this.active.countryCode,
			status: meta.status ?? this.active.status
		};
		this.active = merged;
		this.writeStorage(merged);
	}

	clear() {
		this.active = null;
		this.writeStorage(null);
	}

	async openInRiderPanel(rider: ManagedRiderMeta, opts?: { newTab?: boolean; subPath?: string }) {
		if (!rider?.id || !UUID_RE.test(rider.id)) return;
		const base = opts?.subPath ? `/rider/${opts.subPath.replace(/^\/+/, '')}` : '/rider';
		const url = `${base}?manage_rider_id=${encodeURIComponent(rider.id)}`;
		if (opts?.newTab && typeof window !== 'undefined') {
			window.open(url, '_blank', 'noopener');
			return;
		}
		this.setRider(rider);
		await goto(url);
	}

	async exitToAdmin(href = '/admin/riders') {
		await goto(href);
		this.clear();
	}
}

export const managedRider = new ManagedRiderStore();
