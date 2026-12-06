import { api } from '$lib/api';

/** Shape returned by GET /restaurants/signup/business-types (admin-managed in the DB). */
export interface DynamicBusinessType {
	slug: string;
	label_en: string;
	label_bn: string;
	description_en: string;
	description_bn: string;
	icon: string;
	base_type: string;
	sort_order: number;
	default_menus?: string[];
}

/**
 * Client cache of the admin-managed business types. Read inside components/derived values
 * and the UI re-renders as soon as `load()` resolves.
 */
class BusinessTypeRegistry {
	items = $state<DynamicBusinessType[]>([]);
	loaded = $state(false);
	loading = $state(false);

	async load(force = false): Promise<void> {
		if (this.loading || (this.loaded && !force)) return;
		this.loading = true;
		try {
			const res = await api.get<DynamicBusinessType[]>('/restaurants/signup/business-types');
			if (res.success && Array.isArray(res.data)) {
				this.items = res.data;
				this.loaded = true;
			}
		} catch {
			// Offline / API down: callers fall back to the built-in presets.
		} finally {
			this.loading = false;
		}
	}

	getDefaultMenus(slug?: string): string[] | null {
		if (!slug) return null;
		const found = this.items.find((x) => x.slug === slug);
		if (found && Array.isArray(found.default_menus) && found.default_menus.length > 0) {
			return found.default_menus;
		}
		return null;
	}
}

export const businessTypeRegistry = new BusinessTypeRegistry();
