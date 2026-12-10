/**
 * Session-wide merchant profile store. The layout calls `merchantStore.load()` ONCE; every page
 * reads `merchantStore.profile` instead of re-fetching `/restaurants/my`.
 * Concurrent `load()` calls share one in-flight request. Pages never need to await it manually:
 * use `await merchantStore.ready()` (resolves with the profile or null) when an id is required.
 *
 * Staff roles: the backend returns `access_role` (owner | manager | cashier | kitchen; legacy `staff_role` also read) (manager | cashier | kitchen) from `/restaurants/my`
 * when the logged-in user is a staff member; absent/null means owner (full access).
 * `canAccess(feature)` drives menu hiding and the route guard in the layout.
 */
import { api } from '$lib/api';
import { toNum } from './format';
import { country } from '$lib/stores/country.svelte';
import {
	FOOD_SERVICE_SLUGS,
	PHARMACY_SERVICE_SLUGS,
	GROCERY_RETAIL_SERVICE_SLUGS,
	getVerticalTerminology,
	type VerticalTerminology
} from '$lib/config/vertical-form-schemas';

export type StaffRole = 'owner' | 'manager' | 'cashier' | 'kitchen' | 'staff';

export interface MerchantProfile {
	id: string;
	name: string;
	slug?: string;
	logo_url?: string;
	cover_image_url?: string;
	/** raw store status: pending | active | suspended | closed */
	status: string;
	is_open: boolean;
	is_busy: boolean;
	auto_accept_orders: boolean;
	auto_print_orders?: boolean;
	auto_print_format?: 'kot' | 'receipt' | 'both';
	auto_print_copies?: number;
	is_featured: boolean;
	rating_avg: number;
	total_orders: number;
	address?: string;
	phone?: string;
	business_type?: string;
	pharmacy_code?: string;
	enabled_features?: string[];
	disabled_features?: string[];
	staff_role: StaffRole;

	// Multi-country & multi-service fields (Phase 4). All optional: an older backend response
	// that omits them just means these derived getters fall back to single-business_type logic.
	country_id?: string;
	country_code?: string;
	zone_id?: string;
	lat?: number;
	lng?: number;
	delivery_radius_km?: number;
	vertical_id?: string;
	service_id?: string;
	/** every service this store offers (merchant_services); business_type's slug always included */
	service_ids?: string[];
	service_slugs?: string[];
	/** union of Admin-configured Merchant Settings modules across all assigned services */
	enabled_setting_modules?: string[];
}

/** Portal sections that can be hidden per staff role. */
export type Feature =
	| 'dashboard'
	| 'kds'
	| 'orders'
	| 'book_rider'
	| 'menu'
	| 'inventory'
	| 'analytics'
	| 'ads'
	| 'copilot'
	| 'payouts'
	| 'promotions'
	| 'reviews'
	| 'staff'
	| 'onboarding'
	| 'settings'
	| 'support'
	| 'import_export'
	| 'today_summary'
	| 'tutorials';

const ALL: Feature[] = [
	'dashboard', 'kds', 'orders', 'book_rider', 'menu', 'inventory', 'analytics', 'ads', 'copilot',
	'payouts', 'promotions', 'reviews', 'staff', 'onboarding', 'settings', 'support', 'import_export', 'today_summary', 'tutorials'
];

const ROLE_FEATURES: Record<StaffRole, Feature[]> = {
	owner: ALL,
	manager: ALL.filter((f) => f !== 'staff' && f !== 'onboarding'),
	cashier: ['dashboard', 'kds', 'orders', 'book_rider', 'menu', 'inventory', 'payouts', 'support', 'today_summary', 'tutorials'],
	// kitchen: operational screens only (no money, analytics or settings)
	kitchen: ['dashboard', 'kds', 'orders', 'menu', 'inventory', 'support', 'tutorials'],
	staff: ['dashboard', 'kds', 'orders', 'menu', 'support', 'tutorials']
};

export function normalizeStaffRole(v: unknown): StaffRole {
	const s = String(v ?? '').toLowerCase();
	return s === 'manager' || s === 'cashier' || s === 'kitchen' || s === 'staff' ? s : 'owner';
}

/** Map a pathname under /merchant to the feature that guards it (null = always allowed). */
export function featureForPath(pathname: string): Feature | null {
	const p = pathname.replace(/\/+$/, '');
	if (p === '/merchant' || p === '') return 'dashboard';
	const seg = p.split('/')[2];
	switch (seg) {
		case 'kds': return 'kds';
		case 'orders': return 'orders';
		case 'deliveries':
		case 'book-rider':
		case 'rider-booking': return 'book_rider';
		case 'menu': return 'menu';
		case 'inventory': return 'inventory';
		case 'analytics': return 'analytics';
		case 'ads': return 'ads';
		case 'ai-copilot':
		case 'copilot': return 'copilot';
		case 'payouts': return 'payouts';
		case 'promotions': return 'promotions';
		case 'reviews': return 'reviews';
		case 'staff': return 'staff';
		case 'onboarding': return 'onboarding';
		case 'settings': return 'settings';
		case 'support': return 'support';
		case 'import-export': return 'import_export';
		case 'tutorials': return 'tutorials';
		default: return null;
	}
}

class MerchantStore {
	profile = $state<MerchantProfile | null>(null);
	loading = $state(false);
	loaded = $state(false);
	error = $state('');
	private inflight: Promise<MerchantProfile | null> | null = null;

	get role(): StaffRole {
		return this.profile?.staff_role ?? 'owner';
	}

	get merchant(): MerchantProfile | null {
		return this.profile;
	}

	/** Store awaiting admin approval: the portal is view-only and the store cannot be opened. */
	get isPending(): boolean {
		return this.profile?.status === 'pending';
	}

	/** Every service this store offers, falling back to business_type immediately so non-food
	 * stores never flash restaurant labels while service metadata loads. */
	get serviceSlugs(): string[] {
		const out: string[] = [];
		if (this.profile?.service_slugs?.length) {
			out.push(...this.profile.service_slugs);
		}
		if (out.length === 0 && this.profile?.business_type) {
			out.push(this.profile.business_type);
		}
		if (out.length === 0 && this.profile?.service_ids?.length) {
			out.push(...this.profile.service_ids);
		}
		return out;
	}

	get isFoodStore(): boolean {
		return this.serviceSlugs.some((s) => FOOD_SERVICE_SLUGS.has(s));
	}

	get isPharmacy(): boolean {
		return this.serviceSlugs.some((s) => PHARMACY_SERVICE_SLUGS.has(s));
	}

	get isRetailOrGrocery(): boolean {
		return this.serviceSlugs.some((s) => GROCERY_RETAIL_SERVICE_SLUGS.has(s));
	}

	/** Union of enabled Merchant Settings modules from backend (with safe slug defaults fallback). */
	get enabledSettingModules(): string[] {
		if (Array.isArray(this.profile?.enabled_setting_modules)) {
			return this.profile.enabled_setting_modules;
		}
		const set = new Set<string>();
		for (const raw of this.serviceSlugs) {
			const s = raw.toLowerCase();
			if (['restaurant', 'cafe', 'fast_food', 'coffee_shop', 'coffee_tea', 'home_kitchen'].includes(s)) {
				set.add('cuisines');
				set.add('meal_slots');
				set.add('avg_prep_time');
				set.add('dine_in');
			} else if (['cloud_kitchen', 'bakery', 'bakery_sweet'].includes(s)) {
				set.add('cuisines');
				set.add('avg_prep_time');
			} else if (['pharmacy', 'pharma_distributor'].includes(s)) {
				set.add('pharmacy_compliance');
				set.add('avg_prep_time');
			} else {
				set.add('retail_policies');
			}
		}
		return Array.from(set);
	}

	hasSettingModule(key: string): boolean {
		return this.enabledSettingModules.includes(key.toLowerCase());
	}

	get terminology(): VerticalTerminology {
		return getVerticalTerminology(this.serviceSlugs);
	}

	canAccess(feature: Feature): boolean {
		return ROLE_FEATURES[this.role].includes(feature);
	}

	/** Fetch `/restaurants/my` (deduplicated). `force` re-fetches even if already loaded. */
	load(force = false): Promise<MerchantProfile | null> {
		if (this.inflight) return this.inflight;
		if (this.loaded && !force) return Promise.resolve(this.profile);
		this.loading = true;
		// eslint-disable-next-line @typescript-eslint/no-explicit-any
		this.inflight = api
			.get<Record<string, any>>('/restaurants/my')
			.then((res) => {
				const d = res.success ? res.data : null;
				if (d) {
					const status = String(d.status ?? '');
					this.profile = {
						id: String(d.id),
						name: String(d.business_name || d.name || ''),
						slug: d.slug,
						logo_url: d.logo_url,
						cover_image_url: d.cover_image_url || d.banner_url,
						status,
						is_open: d.is_open ?? status === 'active',
						is_busy: Boolean(d.is_busy),
						auto_accept_orders: Boolean(d.auto_accept_orders),
						is_featured: Boolean(d.is_featured),
						rating_avg: toNum(d.rating_avg ?? d.avg_rating),
						total_orders: toNum(d.total_orders),
						address: d.address ?? d.full_address,
						phone: d.phone,
						business_type: d.business_type ? String(d.business_type) : undefined,
						pharmacy_code: d.pharmacy_code ? String(d.pharmacy_code) : undefined,
						enabled_features: Array.isArray(d.enabled_features) ? d.enabled_features : undefined,
						disabled_features: Array.isArray(d.disabled_features) ? d.disabled_features : undefined,
						staff_role: normalizeStaffRole(d.access_role ?? d.staff_role ?? d.my_role),
						country_id: d.country_id ? String(d.country_id) : undefined,
						country_code: d.country_code ? String(d.country_code).toUpperCase() : undefined,
						zone_id: d.zone_id ? String(d.zone_id) : undefined,
						lat: typeof d.lat === 'number' ? d.lat : undefined,
						lng: typeof d.lng === 'number' ? d.lng : undefined,
						delivery_radius_km: typeof d.delivery_radius_km === 'number' ? d.delivery_radius_km : undefined,
						vertical_id: d.vertical_id ? String(d.vertical_id) : undefined,
						service_id: d.service_id ? String(d.service_id) : undefined,
						service_ids: Array.isArray(d.service_ids) ? d.service_ids.map(String) : undefined,
						service_slugs: Array.isArray(d.service_slugs)
							? d.service_slugs.map(String)
							: Array.isArray(d.service_ids)
								? d.service_ids.map(String)
								: undefined,
						enabled_setting_modules: Array.isArray(d.enabled_setting_modules)
							? d.enabled_setting_modules.map(String)
							: undefined
					};
					this.error = '';
					// Lock the active country context so currency, tax labels, distance units and
					// phone prefixes everywhere in the Merchant Panel reflect THIS store's country,
					// not whatever the browser guessed - zero hardcoded BDT/৳/+880 from here on.
					if (this.profile.country_code) {
						const code = this.profile.country_code;
						// init() is safe to call again (it just re-populates country.countries);
						// select() alone can silently no-op if the catalog has not loaded yet.
						void country.init().then(() => country.select(code));
					}
				}
				this.loaded = true;
				return this.profile;
			})
			.catch((e: unknown) => {
				this.error = e instanceof Error ? e.message : 'error';
				return this.profile;
			})
			.finally(() => {
				this.loading = false;
				this.inflight = null;
			});
		return this.inflight;
	}

	/** Resolves with the profile once the first load finished (starting it when needed). */
	ready(): Promise<MerchantProfile | null> {
		return this.load(false);
	}

	/** Local patch after a successful mutation (busy toggle, open/close, settings). */
	patch(p: Partial<MerchantProfile>) {
		if (this.profile) this.profile = { ...this.profile, ...p };
	}

	reset() {
		this.profile = null;
		this.loaded = false;
		this.error = '';
	}
}

export const merchantStore = new MerchantStore();
