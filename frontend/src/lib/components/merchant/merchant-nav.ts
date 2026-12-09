import {
	LayoutDashboard,
	ClipboardList,
	ShoppingBag,
	Bike,
	Layers,
	CalendarCheck,
	BarChart3,
	Tag,
	Sparkles,
	Wallet,
	Package,
	Star,
	Users,
	ArrowLeftRight,
	Settings,
	ClipboardCheck,
	Headphones,
	Megaphone,
	Video,
	Globe,
	LayoutGrid,
	MonitorPlay
} from 'lucide-svelte';
import { i18n, t} from '$lib/i18n/index.svelte.js';
import { merchantStore, type Feature } from '../../../routes/(merchant)/merchant/_lib/merchant.svelte';
import { getBusinessTypeConfig, pathToFeatureKey } from '$lib/config/business-types';
import { businessTypeRegistry } from '$lib/config/business-types-registry.svelte';
import { FOOD_SERVICE_SLUGS } from '$lib/config/vertical-form-schemas';

/** Routes that only make sense for a food/restaurant-style service. Some BusinessTypeConfig
 * entries (pharmacy, grocery_mart, cloud_kitchen) already list these in their own
 * hiddenMenuPaths; this universal check is the safety net for every OTHER non-food business
 * type (fashion, electronics, retail, dark_store, and anything added later) that falls back to
 * the restaurant config (and its empty hiddenMenuPaths) simply because no dedicated config
 * exists for it yet. */
const FOOD_ONLY_PATHS = ['/merchant/kds', '/merchant/reservations', '/merchant/floor-live', '/merchant/floor-plan'];

export interface MerchantSubNavItem {
	title: string;
	href: string;
	feature?: Feature;
	badge?: string;
	badgeType?: 'live' | 'bonus' | 'risk' | 'ai' | 'default' | 'count';
	isLive?: boolean;
}

export interface MerchantNavItem {
	title: string;
	href: string;
	icon: any;
	feature?: Feature;
	badge?: string;
	badgeType?: 'live' | 'bonus' | 'risk' | 'ai' | 'default' | 'count';
	isLive?: boolean;
	sectionLabel?: string;
	hasSubmenu?: boolean;
	submenu?: MerchantSubNavItem[];
}

export function getMerchantMainNavItems(
	merchantOrders?: number,
	merchantWithdrawal?: number,
	businessType?: string,
	/** Every service the store offers (merchant_services), for multi-service stores (e.g. a
	 * Superstore with both Grocery and Restaurant). Only used to decide whether food-only routes
	 * stay visible; the per-type labels/hidden-paths/extras still come from the single primary
	 * `businessType`. Falls back to [businessType] when omitted. */
	serviceSlugs?: string[]
): MerchantNavItem[] {
	const isBn = i18n.locale === 'bn' || i18n.isBangla;
	const badge = (n?: number) => (n && n > 0 ? String(n) : undefined);

	const items: MerchantNavItem[] = [
		// Live Operations
		{
			title: t('live_kds'),
			href: '/merchant',
			icon: LayoutDashboard,
			feature: 'dashboard',
			badge: badge(merchantOrders) || (t('pm_live')),
			badgeType: badge(merchantOrders) ? ('count' as const) : 'live',
			isLive: !badge(merchantOrders)
		},
		{
			title: t('kanban_kds'),
			href: '/merchant/kds',
			icon: ClipboardList,
			feature: 'kds',
			badge: badge(merchantOrders) || 'KDS',
			badgeType: badge(merchantOrders) ? ('count' as const) : 'default'
		},
		{
			title: t('order_history'),
			href: '/merchant/orders',
			icon: ShoppingBag,
			feature: 'orders',
			badge: badge(merchantOrders),
			badgeType: badge(merchantOrders) ? ('count' as const) : undefined
		},
		{
			title: t('ui_deliveries'),
			href: '/merchant/deliveries',
			icon: Bike,
			feature: 'book_rider',
			badge: 'EXPRESS',
			badgeType: 'default'
		},
		{
			title: t('menu_and_stock'),
			href: '/merchant/menu',
			icon: Layers,
			feature: 'menu',
			badge: t('active_7'),
			badgeType: 'default'
		},
		{
			title: t('ui_dine_in_table_qr'),
			href: '/merchant/reservations',
			icon: CalendarCheck,
			badge: 'QR',
			badgeType: 'ai'
		},
		{
			title: t('ui_live_floor'),
			href: '/merchant/floor-live',
			icon: MonitorPlay,
			badge: t('ui_live'),
			badgeType: 'live',
			isLive: true
		},
		{
			title: t('ui_floor_plan_tables'),
			href: '/merchant/floor-plan',
			icon: LayoutGrid,
			badge: 'NEW',
			badgeType: 'default'
		},
		{
			title: t('ui_returns_refunds'),
			href: '/merchant/returns',
			icon: ArrowLeftRight
		},
		{
			title: t('ui_boxes_allergens'),
			href: '/merchant/subscriptions',
			icon: Package,
			badge: 'NEW',
			badgeType: 'bonus'
		},

		// Marketing & Growth
		{
			title: t('ui_reels_live'),
			href: '/merchant/reels',
			icon: Video,
			badge: 'LIVE',
			badgeType: 'live',
			isLive: true,
			sectionLabel: t('marketing')
		},
		{
			title: t('sponsored_ads'),
			href: '/merchant/ads',
			icon: Megaphone,
			feature: 'ads',
			badge: 'ROAS',
			badgeType: 'default'
		},
		{
			title: t('ui_ai_pricing_waste'),
			href: '/merchant/pricing-ai',
			icon: Sparkles,
			badge: 'AI',
			badgeType: 'ai'
		},
		{
			title: t('ai_copilot'),
			href: '/merchant/ai-copilot',
			icon: Sparkles,
			feature: 'copilot',
			badge: 'AI',
			badgeType: 'ai'
		},
		{
			title: t('promotions_offers'),
			href: '/merchant/promotions',
			icon: Tag,
			feature: 'promotions',
			badge: 'NEW',
			badgeType: 'bonus'
		},
		{
			title: t('analytics'),
			href: '/merchant/analytics',
			icon: BarChart3,
			feature: 'analytics'
		},
		{
			title: t('video_academy'),
			href: '/merchant/tutorials',
			icon: Video,
			badge: t('new'),
			badgeType: 'bonus'
		},

		// Finance & Stock
		{
			title: t('payouts_balance'),
			href: '/merchant/payouts',
			icon: Wallet,
			feature: 'payouts',
			badge: badge(merchantWithdrawal),
			badgeType: badge(merchantWithdrawal) ? ('count' as const) : undefined,
			sectionLabel: t('finance')
		},
		{
			title: t('minv_page_title'),
			href: '/merchant/inventory',
			icon: Package,
			feature: 'inventory'
		},

		// Store Operations
		{
			title: t('customer_reviews'),
			href: '/merchant/reviews',
			icon: Star,
			feature: 'reviews',
			sectionLabel: t('store')
		},
		{
			title: t('staff_management'),
			href: '/merchant/staff',
			icon: Users,
			feature: 'staff'
		},
		{
			title: t('import_export'),
			href: '/merchant/import-export',
			icon: ArrowLeftRight,
			feature: 'import_export'
		},
		{
			title: t('ui_global_shipping'),
			href: '/merchant/global-shipping',
			icon: Globe,
			badge: 'NEW',
			badgeType: 'bonus'
		},
		{
			title: t('store_settings'),
			href: '/merchant/settings',
			icon: Settings,
			feature: 'settings'
		},
		{
			title: t('partner_support'),
			href: '/merchant/support',
			icon: Headphones,
			feature: 'support'
		},
		{
			title: t('onboarding_profile'),
			href: '/merchant/onboarding',
			icon: ClipboardCheck,
			feature: 'onboarding'
		}
	];

	const resolvedType = businessType ?? merchantStore.merchant?.business_type ?? 'restaurant';
	const config = getBusinessTypeConfig(resolvedType);
	const dbDefaultMenus = businessTypeRegistry.getDefaultMenus(resolvedType);
	const defaultMenuSet = dbDefaultMenus ? new Set(dbDefaultMenus) : null;
	const enabledByAdmin = new Set(merchantStore.merchant?.enabled_features ?? []);
	const disabledByAdmin = new Set(merchantStore.merchant?.disabled_features ?? []);

	const effectiveSlugs = serviceSlugs?.length ? serviceSlugs : [resolvedType];
	const isFoodType = effectiveSlugs.some((s) => FOOD_SERVICE_SLUGS.has(s));
	let filtered = items.filter(item => {
		const fk = pathToFeatureKey(item.href);
		if (fk && enabledByAdmin.has(fk)) return true;
		if (defaultMenuSet && fk) return defaultMenuSet.has(fk);
		if (!isFoodType && FOOD_ONLY_PATHS.includes(item.href)) return false;
		return !config.hiddenMenuPaths.includes(item.href);
	});

	filtered = filtered.map(item => {
		const override = config.menuOverrides[item.href];
		if (!override) return item;
		return {
			...item,
			title: isBn ? (override.titleBn ?? item.title) : (override.title ?? item.title),
			...(override.badge ? { badge: override.badge } : {}),
			...(override.badgeType ? { badgeType: override.badgeType } : {})
		};
	});

	// Include Prescription Vault automatically if enabled in DB default_menus or per-merchant overrides
	const hasExtraRx = config.extraMenuItems.some(e => e.href === '/merchant/prescription-vault');
	const needRxFromDb =
		!hasExtraRx &&
		((defaultMenuSet && defaultMenuSet.has('prescription_vault')) || enabledByAdmin.has('prescription_vault'));

	const extras: MerchantNavItem[] = [
		...config.extraMenuItems.map(e => ({
			title: isBn ? e.titleBn : e.titleEn,
			href: e.href,
			icon: e.icon,
			badge: e.badge,
			badgeType: e.badgeType
		})),
		...(needRxFromDb
			? [
					{
						title: t('ui_prescription_report_vault'),
						href: '/merchant/prescription-vault',
						icon: ClipboardCheck,
						badge: 'RX',
						badgeType: 'ai' as const
					}
				]
			: [])
	];

	const finalItems = [...extras, ...filtered].filter(item => {
		const fk = pathToFeatureKey(item.href);
		if (fk && enabledByAdmin.has(fk)) return true;
		if (fk && disabledByAdmin.has(fk)) return false;
		if (defaultMenuSet && fk) return defaultMenuSet.has(fk);
		return true;
	});

	return finalItems;
}

export function isMerchantSubItemActive(pathname: string, href: string, allHrefs?: string[]): boolean {
	const cleanPath = pathname.split('?')[0].replace(/\/+$/, '') || '/';
	const cleanHref = href.split('?')[0].replace(/\/+$/, '') || '/';

	if (cleanHref === '/merchant') {
		return cleanPath === '/merchant';
	}
	if (cleanPath === cleanHref) return true;
	if (!cleanPath.startsWith(`${cleanHref}/`)) return false;

	const candidateHrefs =
		allHrefs && allHrefs.length > 0 ? allHrefs : getMerchantMainNavItems().map((i) => i.href);

	const hasMoreSpecificMatch = candidateHrefs.some(
		(other) => {
			const cleanOther = other.split('?')[0].replace(/\/+$/, '') || '/';
			return (
				cleanOther !== cleanHref &&
				(cleanPath === cleanOther || cleanPath.startsWith(`${cleanOther}/`)) &&
				cleanOther.length > cleanHref.length
			);
		}
	);
	return !hasMoreSpecificMatch;
}

export function isMerchantItemActive(pathname: string, item: MerchantNavItem, allHrefs?: string[]): boolean {
	if (isMerchantSubItemActive(pathname, item.href, allHrefs)) return true;
	if (item.submenu) {
		return item.submenu.some((sub) => isMerchantSubItemActive(pathname, sub.href, allHrefs));
	}
	return false;
}
