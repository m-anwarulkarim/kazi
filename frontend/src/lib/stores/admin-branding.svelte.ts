import { api } from '$lib/api';

const STORAGE_KEY = 'kazi_admin_branding_v1';

export interface AdminBrandingConfig {
	logo_url: string;
	brand_name: string;
	subtitle: string;
}

const DEFAULT_BRANDING: AdminBrandingConfig = {
	logo_url: '',
	brand_name: 'KAZI SUPERAPP',
	subtitle: 'Admin Dashboard'
};

function loadCached(): AdminBrandingConfig {
	if (typeof localStorage === 'undefined') return { ...DEFAULT_BRANDING };
	try {
		const raw = localStorage.getItem(STORAGE_KEY);
		if (!raw) return { ...DEFAULT_BRANDING };
		const parsed = JSON.parse(raw);
		return {
			logo_url: typeof parsed?.logo_url === 'string' ? parsed.logo_url : '',
			brand_name: typeof parsed?.brand_name === 'string' && parsed.brand_name.trim() ? parsed.brand_name.trim() : DEFAULT_BRANDING.brand_name,
			subtitle: typeof parsed?.subtitle === 'string' && parsed.subtitle.trim() ? parsed.subtitle.trim() : DEFAULT_BRANDING.subtitle
		};
	} catch {
		return { ...DEFAULT_BRANDING };
	}
}

class AdminBrandingStore {
	config = $state<AdminBrandingConfig>(loadCached());
	loaded = $state(false);

	get logoUrl(): string {
		return this.config.logo_url;
	}

	get brandName(): string {
		return this.config.brand_name || DEFAULT_BRANDING.brand_name;
	}

	get subtitle(): string {
		return this.config.subtitle || DEFAULT_BRANDING.subtitle;
	}

	private persistCache() {
		if (typeof localStorage === 'undefined') return;
		try {
			localStorage.setItem(STORAGE_KEY, JSON.stringify(this.config));
		} catch {}
	}

	async load(force = false) {
		if (this.loaded && !force) return;
		try {
			const res = await api.get<Record<string, any>>('/admin/system-settings/branding');
			if (res.success && res.data) {
				this.config = {
					logo_url: String(res.data.logo_url || '').trim(),
					brand_name: String(res.data.brand_name || '').trim() || DEFAULT_BRANDING.brand_name,
					subtitle: String(res.data.subtitle || '').trim() || DEFAULT_BRANDING.subtitle
				};
				this.persistCache();
			}
			this.loaded = true;
		} catch {
			// non-fatal; keep cached/default branding
		}
	}

	async save(next: Partial<AdminBrandingConfig>): Promise<boolean> {
		const payload: AdminBrandingConfig = {
			logo_url: (next.logo_url ?? this.config.logo_url).trim(),
			brand_name: (next.brand_name ?? this.config.brand_name).trim() || DEFAULT_BRANDING.brand_name,
			subtitle: (next.subtitle ?? this.config.subtitle).trim() || DEFAULT_BRANDING.subtitle
		};
		const res = await api.put('/admin/system-settings/branding', payload);
		if (res.success) {
			this.config = payload;
			this.persistCache();
			return true;
		}
		return false;
	}
}

export const adminBranding = new AdminBrandingStore();
