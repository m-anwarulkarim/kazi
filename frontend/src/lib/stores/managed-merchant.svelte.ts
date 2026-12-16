import { goto } from '$app/navigation';
import { api } from '$lib/api';

const STORAGE_KEY = 'kazi_managed_merchant';
const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export interface ManagedStoreMeta {
	id: string;
	name: string;
	businessType?: string;
	countryCode?: string;
	logoUrl?: string;
}

class ManagedMerchantStore {
	active = $state<ManagedStoreMeta | null>(null);

	constructor() {
		if (typeof window !== 'undefined') {
			this.hydrate();
			api.setMerchantHeaderProvider(() => this.getHeaders());
		}
	}

	private hydrate() {
		if (typeof window === 'undefined') return;
		const fromUrl = new URLSearchParams(window.location.search).get('manage_merchant_id')?.trim();
		if (fromUrl && UUID_RE.test(fromUrl)) {
			const existing = this.readStorage();
			const next: ManagedStoreMeta =
				existing && existing.id === fromUrl
					? existing
					: { id: fromUrl, name: existing?.id === fromUrl ? existing.name : '' };
			this.active = next;
			this.writeStorage(next);
			return;
		}
		this.active = this.readStorage();
	}

	private readStorage(): ManagedStoreMeta | null {
		if (typeof sessionStorage === 'undefined') return null;
		try {
			const raw = sessionStorage.getItem(STORAGE_KEY);
			if (!raw) return null;
			const parsed = JSON.parse(raw) as Partial<ManagedStoreMeta>;
			if (parsed?.id && UUID_RE.test(parsed.id)) {
				return {
					id: parsed.id,
					name: String(parsed.name || ''),
					businessType: parsed.businessType || undefined,
					countryCode: parsed.countryCode || undefined,
					logoUrl: parsed.logoUrl || undefined
				};
			}
		} catch {
			// ignore malformed storage
		}
		return null;
	}

	private writeStorage(meta: ManagedStoreMeta | null) {
		if (typeof sessionStorage === 'undefined') return;
		if (!meta) {
			sessionStorage.removeItem(STORAGE_KEY);
			return;
		}
		sessionStorage.setItem(STORAGE_KEY, JSON.stringify(meta));
	}

	/** Only attaches X-Manage-Merchant-ID while operating inside /merchant/* so /admin/* stays global. */
	getHeaders(): Record<string, string> {
		if (typeof window === 'undefined') return {};
		if (!this.active?.id) return {};
		const path = window.location.pathname;
		if (path === '/merchant' || path.startsWith('/merchant/')) {
			return { 'X-Manage-Merchant-ID': this.active.id };
		}
		return {};
	}

	syncFromUrl(search: string): boolean {
		const id = new URLSearchParams(search).get('manage_merchant_id')?.trim();
		if (!id || !UUID_RE.test(id)) return false;
		if (this.active?.id === id) return false;
		const next: ManagedStoreMeta = { id, name: '' };
		this.active = next;
		this.writeStorage(next);
		return true;
	}

	setStore(meta: ManagedStoreMeta) {
		if (!meta?.id || !UUID_RE.test(meta.id)) return;
		const clean: ManagedStoreMeta = {
			id: meta.id,
			name: meta.name || '',
			businessType: meta.businessType || undefined,
			countryCode: meta.countryCode || undefined,
			logoUrl: meta.logoUrl || undefined
		};
		this.active = clean;
		this.writeStorage(clean);
	}

	updateProfileMeta(meta: Partial<ManagedStoreMeta> & { id: string }) {
		if (!this.active || this.active.id !== meta.id) return;
		const merged: ManagedStoreMeta = {
			...this.active,
			name: meta.name || this.active.name,
			businessType: meta.businessType ?? this.active.businessType,
			countryCode: meta.countryCode ?? this.active.countryCode,
			logoUrl: meta.logoUrl ?? this.active.logoUrl
		};
		this.active = merged;
		this.writeStorage(merged);
	}

	clear() {
		this.active = null;
		this.writeStorage(null);
	}

	async openInMerchantPanel(store: ManagedStoreMeta, opts?: { newTab?: boolean; subPath?: string }) {
		if (!store?.id || !UUID_RE.test(store.id)) return;
		const base = opts?.subPath ? `/merchant/${opts.subPath.replace(/^\/+/, '')}` : '/merchant';
		const url = `${base}?manage_merchant_id=${encodeURIComponent(store.id)}`;
		if (opts?.newTab && typeof window !== 'undefined') {
			window.open(url, '_blank', 'noopener');
			return;
		}
		this.setStore(store);
		await goto(url);
	}

	async exitToAdmin(href = '/admin/stores') {
		await goto(href);
		this.clear();
	}
}

export const managedMerchant = new ManagedMerchantStore();
