import { api } from '$lib/api';

export interface DynamicVertical {
	id: string;
	slug: string;
	name: string;
	name_bn?: string | null;
	is_active?: boolean;
	sort_order?: number;
}

const FALLBACK_VERTICALS: DynamicVertical[] = [
	{ id: 'food', slug: 'food', name: 'Food & Dining', name_bn: 'ফুড ও ডাইনিং', is_active: true, sort_order: 10 },
	{ id: 'grocery', slug: 'grocery', name: 'Grocery & Convenience', name_bn: 'গ্রোসারি ও কনভিনিয়েন্স', is_active: true, sort_order: 20 },
	{ id: 'retail', slug: 'retail', name: 'Retail & Shopping', name_bn: 'রিটেইল ও শপিং', is_active: true, sort_order: 25 },
	{ id: 'pharmacy', slug: 'pharmacy', name: 'Pharmacy & Health', name_bn: 'ফার্মেসি ও হেলথ', is_active: true, sort_order: 30 }
];

class VerticalsTreeStore {
	items = $state<DynamicVertical[]>(FALLBACK_VERTICALS);
	loaded = $state(false);
	loading = $state(false);
	private inflight: Promise<DynamicVertical[]> | null = null;

	async load(force = false): Promise<DynamicVertical[]> {
		if (this.loaded && !force) return this.items;
		if (this.inflight && !force) return this.inflight;
		this.loading = true;
		this.inflight = (async () => {
			try {
				const res = await api.get<any>('/admin/verticals-tree');
				const raw = Array.isArray(res?.data)
					? res.data
					: Array.isArray(res?.data?.verticals)
						? res.data.verticals
						: [];
				if (raw.length > 0) {
					this.items = raw
						.filter((v: any) => v && (v.slug || v.id))
						.map((v: any) => ({
							id: String(v.id || v.slug),
							slug: String(v.slug || '').trim().toLowerCase(),
							name: String(v.name || v.slug || ''),
							name_bn: v.name_bn ?? null,
							is_active: v.is_active !== false,
							sort_order: Number(v.sort_order ?? 100)
						}));
					this.loaded = true;
				}
			} catch {
				// Keep fallback verticals silently on transient error
			} finally {
				this.loading = false;
				this.inflight = null;
			}
			return this.items;
		})();
		return this.inflight;
	}

	/**
	 * Maps legacy master-product vertical slugs (`grocery_mart` -> `grocery`) to the live vertical list
	 * while preserving compatibility for existing records.
	 */
	labelFor(slug: string, lang: 'en' | 'bn' = 'en'): string {
		const norm = (slug || '').trim().toLowerCase();
		const lookup = norm === 'grocery_mart' ? 'grocery' : norm;
		const hit = this.items.find((v) => v.slug === lookup || v.slug === norm);
		if (hit) {
			return lang === 'bn' && hit.name_bn ? hit.name_bn : hit.name;
		}
		if (!norm) return 'General';
		return norm.replaceAll('_', ' ').replace(/\b\w/g, (c) => c.toUpperCase());
	}

	/**
	 * Returns options suitable for Master Product / Catalog vertical pickers.
	 * Maps `grocery` -> `grocery_mart` when `legacyMasterSlug` is true for DB compatibility.
	 */
	options(opts?: { legacyMasterSlug?: boolean; lang?: 'en' | 'bn' }): { id: string; label: string }[] {
		const lang = opts?.lang ?? 'en';
		return this.items
			.filter((v) => v.is_active !== false)
			.map((v) => ({
				id: opts?.legacyMasterSlug && v.slug === 'grocery' ? 'grocery_mart' : v.slug,
				label: lang === 'bn' && v.name_bn ? v.name_bn : v.name
			}));
	}
}

export const verticalsTree = new VerticalsTreeStore();
