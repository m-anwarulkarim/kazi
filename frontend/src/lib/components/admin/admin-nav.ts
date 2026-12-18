import {
	Archive,
	ArrowLeftRight,
	ShoppingBag,
	Truck,
	Package,
	Layers,
	Store,
	Users,
	ShieldAlert,
	ShieldCheck,
	Sliders,
	Settings,
	Activity,
	Radio,
	Headphones,
	Crown,
	Image as ImageIcon,
	Ticket,
	BadgeDollarSign,
	Sparkles,
	TrendingUp,
	Bike,
	CloudRain,
	Trophy,
	Video,
	LayoutDashboard,
	Calendar,
	Megaphone,
	Gift,
	UtensilsCrossed,
	FileCheck2,
	MapPin,
	LayoutGrid,
	LayoutTemplate,
	Globe2,
	Tag
} from 'lucide-svelte';
import { t, i18n, formatNumber } from '$lib/i18n/index.svelte.js';

export interface AdminSubNavItem {
	title: string;
	href: string;
	icon?: any;
	badge?: string;
	badgeType?: 'hub' | 'default' | 'count';
	isLive?: boolean;
}

export interface AdminNavItem {
	title: string;
	href: string;
	icon: any;
	badge?: string;
	badgeType?: 'hub' | 'default' | 'count';
	isLive?: boolean;
	sectionLabel?: string;
	hasSubmenu?: boolean;
	submenu?: AdminSubNavItem[];
}

export function getDashboardSubItems(): AdminSubNavItem[] {
	return [
		{ title: t('admin_nav_overview'), href: '/admin', badge: '' },
		{ title: t('admin_nav_my_activity'), href: '/admin/my-activity', badge: '' },
		{ title: t('admin_nav_visitor_analytics'), href: '/admin/visitors', badge: t('live'), isLive: true },
		{ title: t('admin_nav_bot_activity'), href: '/admin/bot-activity', badge: '' }
	];
}

export interface AdminBadgeCounts {
	pending_orders?: number;
	pending_withdrawals?: number;
	pending_merchant_apps?: number;
	pending_merchant_changes?: number;
	pending_rider_apps?: number;
	open_tickets?: number;
	pending_refunds?: number;
}

export function getAdminMainNavItems(counts?: AdminBadgeCounts | number): AdminNavItem[] {
	const isBn = i18n.locale === 'bn';
	// Accept legacy number (pending orders only) or full AdminBadgeCounts object.
	const c: AdminBadgeCounts = typeof counts === 'number'
		? { pending_orders: counts }
		: (counts ?? {});
	const badge = (n?: number) => (n && n > 0 ? formatNumber(n) : undefined);
	const ordersBadge = badge(c.pending_orders) ?? '';

	return [
		// Dashboard (Collapsible Overview menu)
		{
			title: t('admin_nav_overview'),
			href: '/admin',
			icon: LayoutDashboard,
			hasSubmenu: true,
			submenu: [
				{ title: t('admin_nav_overview'), href: '/admin', icon: LayoutDashboard },
				{ title: t('admin_nav_my_activity'), href: '/admin/my-activity', icon: Activity },
				{
					title: t('admin_nav_visitor_analytics'),
					href: '/admin/visitors',
					icon: TrendingUp,
					isLive: true
				},
				{ title: t('admin_nav_bot_activity'), href: '/admin/bot-activity', icon: Radio }
			]
		},

		// Orders & Bookings (Unified canonical hub right below Overview, above Riders)
		{
			title: isBn ? 'অর্ডার ও বুকিং' : 'Orders & Bookings',
			href: '/admin/bookings',
			icon: ShoppingBag,
			badge: ordersBadge || undefined,
			badgeType: ordersBadge ? 'count' : undefined
		},

		// Partners & Fleet (Right below Orders)
		{
			title: t('ui_riders'),
			href: '/admin/riders',
			icon: Bike,
			badge: badge(c.pending_rider_apps),
			badgeType: badge(c.pending_rider_apps) ? 'count' : undefined,
			hasSubmenu: true,
			submenu: [
				{ title: t('ui_all_riders'), href: '/admin/riders', icon: Users },
				{
					title: t('admin_nav_rider_apps'),
					href: '/admin/rider-applications',
					icon: FileCheck2,
					badge: badge(c.pending_rider_apps),
					badgeType: badge(c.pending_rider_apps) ? 'count' : undefined
				},
				{
					title: t('ui_fleet_live_map'),
					href: '/admin/fleet/live-map',
					icon: MapPin,
					isLive: true
				},
				{ title: t('ui_geo_working_zones'), href: '/admin/zones', icon: MapPin },
				{
					title: isBn ? 'স্মার্ট ডিসপ্যাচ ও সার্জ রুলস' : 'Smart Dispatch & Surge Rules',
					href: '/admin/dispatch/zones',
					icon: Radio
				},
				{ title: t('shifts_cancellations'), href: '/admin/shifts', icon: Calendar },
				{
					title: t('rider_incentives'),
					href: '/admin/rider-incentives',
					icon: Trophy,
					badge: t('bonus'),
					badgeType: 'hub'
				},
				{ title: t('ui_ride_penalties'), href: '/admin/ride-penalties', icon: ShieldAlert },
				{ title: t('rider_cash_deposits'), href: '/admin/finance/cash-deposits', icon: BadgeDollarSign }
			]
		},
		{
			title: t('ui_merchants'),
			href: '/admin/stores',
			icon: Store,
			badge: badge((c.pending_merchant_apps ?? 0) + (c.pending_merchant_changes ?? 0)),
			badgeType: badge((c.pending_merchant_apps ?? 0) + (c.pending_merchant_changes ?? 0)) ? 'count' : undefined,
			hasSubmenu: true,
			submenu: [
				{ title: t('admin_nav_merchant_stores'), href: '/admin/stores', icon: Store },
				{
					title: t('admin_nav_merchant_apps'),
					href: '/admin/merchant-applications',
					icon: FileCheck2,
					badge: badge(c.pending_merchant_apps),
					badgeType: badge(c.pending_merchant_apps) ? 'count' : undefined
				},
				{
					title: t('ui_change_requests'),
					href: '/admin/merchant-changes',
					icon: ShieldCheck,
					badge: badge(c.pending_merchant_changes),
					badgeType: badge(c.pending_merchant_changes) ? 'count' : undefined
				},
				{
					title: t('ui_business_types'),
					href: '/admin/business-types',
					icon: Layers
				},
				{
					title: t('admin_nav_commission_rules'),
					href: '/admin/commission-rules',
					icon: BadgeDollarSign
				}
			]
		},
		{
			title: t('ui_products_catalog'),
			href: '/admin/catalog/products',
			icon: Package,
			hasSubmenu: true,
			submenu: [
				{ title: t('admin_nav_products'), href: '/admin/catalog/products', icon: Package },
				{ title: 'Master Categories', href: '/admin/catalog/categories', icon: Globe2 },
				{ title: 'Store Categories', href: '/admin/catalog/categories/store', icon: Store },
				{ title: 'Category Permissions', href: '/admin/catalog/categories/governance', icon: ShieldCheck },
				{ title: t('ui_cuisines'), href: '/admin/catalog/cuisines', icon: UtensilsCrossed },
				{ title: 'Brands', href: '/admin/catalog/brands', icon: Tag },
				{ title: t('ui_filters_units'), href: '/admin/catalog/filters-units', icon: Layers },
				{ title: t('ui_discovery_control'), href: '/admin/catalog/discovery', icon: Sparkles }
			]
		},
		{
			title: t('ui_platform_setup'),
			href: '/admin/services',
			icon: LayoutGrid,
			hasSubmenu: true,
			submenu: [
				{
					title: t('admin_nav_countries'),
					href: '/admin/countries',
					icon: Globe2
				},
				{
					title: 'FX & Currency Rates',
					href: '/admin/localization',
					icon: ArrowLeftRight
				},
				{
					title: 'Verticals & Services',
					href: '/admin/verticals-tree',
					icon: Layers
				},
				{
					title: 'Homepage Service Cards',
					href: '/admin/services',
					icon: LayoutGrid,
					badge: t('new'),
					badgeType: 'hub'
				},
				{
					title: t('ui_homepage_layout'),
					href: '/admin/home-sections',
					icon: LayoutTemplate,
					badge: t('new'),
					badgeType: 'hub'
				},
				{
					title: isBn ? 'হিরো ফ্লোটিং ও AI নাজ' : 'Hero Showcase & AI Nudges',
					href: '/admin/hero-showcase',
					icon: Sparkles,
					badge: t('new'),
					badgeType: 'hub'
				},
				{
					title: t('ui_feature_management'),
					href: '/admin/feature-management',
					icon: Sliders
				},
				{
					title: 'Sourcing & Concierge',
					href: '/admin/sourcing',
					icon: Globe2,
					badge: 'NEW',
					badgeType: 'hub'
				}
			]
		},
		{
			title: t('ui_promotions_growth'),
			href: '/admin/ads',
			icon: Megaphone,
			hasSubmenu: true,
			submenu: [
				{
					title: t('ads_manager'),
					href: '/admin/ads',
					icon: Megaphone,
					badge: 'META',
					badgeType: 'hub'
				},
				{
					title: t('admin_nav_campaigns'),
					href: '/admin/campaigns',
					icon: BadgeDollarSign
				},
				{
					title: t('ui_referral_program'),
					href: '/admin/referrals',
					icon: Gift
				},
				{
					title: t('ui_loyalty_missions'),
					href: '/admin/loyalty',
					icon: Trophy
				}
			]
		},

		// Operations (distinct ops tools)
		{
			title: 'On-Demand Services',
			href: '/admin/verticals',
			icon: Sparkles,
			sectionLabel: t('operations')
		},
		{
			title: t('dispatch_center'),
			href: '/admin/dispatch',
			icon: Bike,
			badge: t('pm_live'),
			badgeType: 'hub',
			isLive: true
		},
		{
			title: t('smart_triggers'),
			href: '/admin/smart-triggers',
			icon: CloudRain,
			badge: 'AUTO',
			badgeType: 'hub'
		},
		{
			title: t('admin_nav_courier_hub'),
			href: '/admin/courier-hub',
			icon: Truck,
			badge: t('hub'),
			badgeType: 'hub'
		},
		{
			title: t('ui_kids_saferide_control'),
			href: '/admin/kids-rides',
			icon: ShieldCheck,
			badge: 'SAFE',
			badgeType: 'hub'
		},
		{
			title: t('ui_global_shipping'),
			href: '/admin/global-shipping',
			icon: Package,
			badge: 'NEW',
			badgeType: 'hub'
		},

		// Marketing channels
		{
			title: t('ui_subscription_boxes'),
			href: '/admin/subscriptions',
			icon: Package,
			sectionLabel: t('marketing'),
			badge: 'MRR',
			badgeType: 'hub'
		},
		{
			title: t('ui_reels_creators'),
			href: '/admin/reels',
			icon: Video,
			badge: 'LIVE',
			badgeType: 'hub'
		},
		{
			title: t('ui_ecosystem_mini_apps'),
			href: '/admin/ecosystem',
			icon: Sparkles,
			badge: 'API',
			badgeType: 'hub'
		},
		{
			title: t('admin_nav_gallery'),
			href: '/admin/gallery',
			icon: ImageIcon
		},

		// Users & Support
		{
			title: t('admin_nav_customers'),
			href: '/admin/customers',
			icon: Users,
			sectionLabel: t('users')
		},
		{
			title: 'Live & AI Chat',
			href: '/admin/live-chat',
			icon: Headphones,
			badge: 'LIVE',
			badgeType: 'default'
		},
		{
			title: t('admin_nav_support_tickets'),
			href: '/admin/support-tickets',
			icon: Headphones,
			badge: badge(c.open_tickets),
			badgeType: badge(c.open_tickets) ? 'count' : undefined
		},
		{
			title: t('admin_nav_refund_claims'),
			href: '/admin/refund-claims',
			icon: Ticket,
			badge: badge(c.pending_refunds),
			badgeType: badge(c.pending_refunds) ? 'count' : undefined
		},
		{
			title: t('admin_nav_roles'),
			href: '/admin/roles',
			icon: Crown
		},
		{
			title: t('admin_nav_approvals'),
			href: '/admin/approvals',
			icon: ShieldAlert
		},
		{
			title: t('ui_kyc_verification'),
			href: '/admin/kyc',
			icon: FileCheck2
		},

		// Finance (Collapsible Finance menu with icons)
		{
			title: t('ui_finance'),
			href: '/admin/finance',
			icon: BadgeDollarSign,
			badge: badge(c.pending_withdrawals),
			badgeType: badge(c.pending_withdrawals) ? 'count' : undefined,
			sectionLabel: t('finance'),
			hasSubmenu: true,
			submenu: [
				{
					title: t('finance_settlements'),
					href: '/admin/finance',
					icon: TrendingUp,
					badge: badge(c.pending_withdrawals),
					badgeType: badge(c.pending_withdrawals) ? 'count' : undefined
				},
				{
					title: t('profit_loss'),
					href: '/admin/finance/pnl',
					icon: TrendingUp
				},
				{
					title: t('reconciliation'),
					href: '/admin/finance/reconciliation',
					icon: Activity
				},
				{
					title: t('backfill_preview'),
					href: '/admin/finance/backfill',
					icon: Layers
				}
			]
		},

		// Analytics & AI
		{
			title: t('ai_governance_bi'),
			href: '/admin/ai-governance',
			icon: Sparkles,
			badge: 'AI',
			badgeType: 'hub',
			sectionLabel: t('analytics')
		},
		{
			title: t('ai_nl_bi'),
			href: '/admin/analytics/ai-insights',
			icon: Sparkles,
			badge: 'BI',
			badgeType: 'hub'
		},
		{
			title: t('admin_nav_anomaly_alerts'),
			href: '/admin/anomaly-alerts',
			icon: Activity
		},
		{
			title: t('admin_nav_surge_pricing'),
			href: '/admin/surge-pricing',
			icon: Radio
		},
		{
			title: t('admin_nav_pricing_engine'),
			href: '/admin/pricing-engine',
			icon: Sliders
		},
		{
			title: t('admin_nav_profitability'),
			href: '/admin/profitability',
			icon: TrendingUp
		},
		{
			title: t('ab_experiments'),
			href: '/admin/analytics/experiments',
			icon: Sliders
		},

		// System
		{
			title: t('admin_nav_settings'),
			href: '/admin/settings',
			icon: Settings,
			sectionLabel: t('system')
		},
		{
			title: t('admin_nav_ip_block'),
			href: '/admin/security/ip-block',
			icon: ShieldAlert
		},
		{
			title: t('fraud_detection'),
			href: '/admin/security/fraud',
			icon: Activity,
			badge: t('risk')
		},
		{
			title: t('audit_logs'),
			href: '/admin/audit-logs',
			icon: Activity
		},
		{
			title: t('import_export'),
			href: '/admin/import-export',
			icon: ArrowLeftRight
		},
		{
			title: t('video_academy'),
			href: '/admin/tutorials',
			icon: Video,
			badge: t('new'),
			badgeType: 'hub'
		},
		{
			title: t('archive'),
			href: '/admin/archive',
			icon: Archive
		}
	];
}

export function isAdminSubItemActive(pathname: string, href: string): boolean {
	if (href === '/admin') {
		return pathname === '/admin' || pathname === '/admin/';
	}
	return pathname === href || pathname.startsWith(`${href}/`);
}

export function isAdminDashboardActive(pathname: string): boolean {
	return (
		pathname === '/admin' ||
		pathname === '/admin/' ||
		pathname.startsWith('/admin/visitors') ||
		pathname.startsWith('/admin/my-activity') ||
		pathname.startsWith('/admin/activity') ||
		pathname.startsWith('/admin/bot-activity')
	);
}

export function isAdminItemActive(pathname: string, href: string, allHrefs?: string[]): boolean {
	const cleanPath = pathname.split('?')[0].replace(/\/+$/, '') || '/';
	const cleanHref = href.split('?')[0].replace(/\/+$/, '') || '/';

	if (cleanHref === '/admin') {
		return cleanPath === '/admin';
	}
	if (cleanPath === cleanHref) return true;
	if (!cleanPath.startsWith(`${cleanHref}/`)) return false;

	const candidateHrefs =
		allHrefs && allHrefs.length > 0
			? allHrefs
			: getAdminMainNavItems().flatMap((i) => [
					i.href,
					...(i.submenu?.map((s) => s.href) ?? [])
				]);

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

export function isAdminSubmenuParentActive(pathname: string, search: string, item: AdminNavItem): boolean {
	if (isAdminItemActive(pathname, item.href)) return true;
	if (!item.submenu) return false;
	const fullPath = `${pathname}${search}`;
	return item.submenu.some((sub) => fullPath === sub.href || pathname === sub.href);
}

export function getAdminPageTitle(pathname: string): string {
	const _ = i18n.locale;
	const main = getAdminMainNavItems();
	const allItems: Array<{ title: string; href: string }> = [
		...getDashboardSubItems(),
		...main.flatMap((i) => [
			...(i.submenu ?? []),
			{ title: i.title, href: i.href }
		])
	];
	const match = allItems
		.filter((item) => pathname === item.href || (item.href !== '/admin' && pathname.startsWith(`${item.href}/`)))
		.sort((a, b) => b.href.length - a.href.length)[0];

	if (match) {
		return match.title;
	}

	if (pathname.includes('/ip-block')) return t('admin_nav_ip_block');
	if (pathname.includes('/visitors')) return t('admin_nav_visitor_analytics');
	if (pathname.includes('/my-activity') || pathname.includes('/activity')) return t('admin_nav_my_activity');
	if (pathname.includes('/bot-activity')) return t('admin_nav_bot_activity');
	if (pathname.includes('/gallery')) return t('admin_title_gallery');
	if (pathname.includes('/orders')) return t('admin_title_orders');
	if (pathname.includes('/courier-hub')) return `${t('admin_nav_courier_hub')} (3PL)`;
	if (pathname.includes('/products')) return t('admin_title_products');
	if (pathname.startsWith('/admin/catalog/categories/store')) return 'Store Categories';
	if (pathname.startsWith('/admin/catalog/categories/governance')) return 'Category Permissions';
	if (pathname.includes('/categories')) return 'Master Categories';
	if (pathname.includes('/stores')) return t('admin_title_stores');
	if (pathname.includes('/customers')) return t('admin_title_customers');
	if (pathname.includes('/admin/ads')) return t('ads_manager');
	if (pathname.startsWith('/admin/verticals-tree')) return 'Verticals & Services';
	if (pathname.includes('/admin/verticals')) return 'On-Demand Services';
	if (pathname.includes('/campaigns')) return t('admin_nav_campaigns');
	if (pathname.includes('/admin/loyalty')) return t('ui_loyalty_tiers_missions');
	if (pathname.includes('/admin/subscriptions')) return t('ui_subscription_boxes_mrr');
	if (pathname.includes('/admin/reels')) return t('ui_reels_creators_wet_market');
	if (pathname.includes('/admin/live-chat')) return 'Live & AI Chat';
	if (pathname.includes('/support-tickets')) return t('admin_nav_support_tickets');
	if (pathname.includes('/refund-claims')) return t('admin_nav_refund_claims');
	if (pathname.includes('/commission-rules')) return t('admin_nav_commission_rules');
	if (pathname.includes('/roles')) return t('admin_nav_roles');
	if (pathname.includes('/approvals')) return t('admin_nav_approvals');
	if (pathname.includes('/admin/kyc')) return t('ui_kyc_verification_queue');
	if (pathname.includes('/anomaly-alerts')) return t('admin_nav_anomaly_alerts');
	if (pathname.includes('/ai-governance')) return t('ai_governance_bi');
	if (pathname.includes('/surge-pricing')) return t('admin_nav_surge_pricing');
	if (pathname.includes('/pricing-engine')) return t('admin_nav_pricing_engine');
	if (pathname.includes('/profitability')) return t('admin_nav_profitability');
	if (pathname.includes('/admin/import-export')) return t('import_export');
	if (pathname.includes('/admin/archive')) return t('archive');
	if (pathname.includes('/merchant-applications')) return t('admin_nav_merchant_apps');
	if (pathname.includes('/fleet')) return t('ui_fleet_live_map_2');
	if (pathname.includes('/rider-applications')) return t('admin_nav_rider_apps');
	if (pathname.includes('/rider-incentives')) return t('ui_rider_incentives_quests');
	if (pathname.includes('/settings')) return t('admin_title_settings');
	return t('admin_title_overview');
}
