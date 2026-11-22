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
	Megaphone
} from 'lucide-svelte';
import { t, i18n, formatNumber } from '$lib/i18n/index.svelte.js';

export interface AdminSubNavItem {
	title: string;
	href: string;
	badge?: string;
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
		// Dashboard (no section label — first group)
		{
			title: t('admin_nav_overview'),
			href: '/admin',
			icon: LayoutDashboard
		},
		{
			title: t('admin_nav_my_activity'),
			href: '/admin/my-activity',
			icon: Activity
		},
		{
			title: t('admin_nav_visitor_analytics'),
			href: '/admin/visitors',
			icon: TrendingUp,
			badge: t('live'),
			badgeType: 'hub',
			isLive: true
		},
		{
			title: t('admin_nav_bot_activity'),
			href: '/admin/bot-activity',
			icon: Radio
		},

		// Operations
		{
			title: t('admin_nav_orders'),
			href: '/admin/orders',
			icon: ShoppingBag,
			badge: ordersBadge,
			sectionLabel: isBn ? 'অপারেশন' : 'Operations'
		},
		{
			title: isBn ? 'সব বুকিং' : 'All Bookings',
			href: '/admin/bookings',
			icon: ShoppingBag
		},
		{
			title: isBn ? 'ডিসপ্যাচ কন্ট্রোল' : 'Dispatch Center',
			href: '/admin/dispatch',
			icon: Bike,
			badge: isBn ? 'লাইভ' : 'LIVE',
			badgeType: 'hub',
			isLive: true
		},
		{
			title: isBn ? 'স্মার্ট ট্রিগার' : 'Smart Triggers',
			href: '/admin/smart-triggers',
			icon: CloudRain,
			badge: 'AUTO',
			badgeType: 'hub'
		},
		{
			title: t('admin_nav_courier_hub'),
			href: '/admin/courier-hub',
			icon: Truck,
			badge: isBn ? 'হাব' : 'Hub',
			badgeType: 'hub'
		},

		// Catalog
		{
			title: t('admin_nav_products'),
			href: '/admin/catalog/products',
			icon: Package,
			sectionLabel: isBn ? 'ক্যাটালগ' : 'Catalog'
		},
		{
			title: t('admin_nav_catalog'),
			href: '/admin/catalog/categories',
			icon: Layers
		},
		{
			title: t('admin_nav_merchant_stores'),
			href: '/admin/stores',
			icon: Store
		},

		// Marketing
		{
			title: isBn ? 'অ্যাড ম্যানেজার' : 'Ads Manager',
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
			title: t('admin_nav_gallery'),
			href: '/admin/gallery',
			icon: ImageIcon
		},
		{
			title: t('admin_nav_holo_demo'),
			href: '/admin/demo',
			icon: Sparkles,
			badge: isBn ? 'ডেমো' : 'DEMO',
			badgeType: 'hub'
		},

		// Users & Support
		{
			title: t('admin_nav_customers'),
			href: '/admin/customers',
			icon: Users,
			sectionLabel: isBn ? 'ব্যবহারকারী' : 'Users'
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

		// Riders
		{
			title: isBn ? 'রাইডার ইনসেন্টিভ' : 'Rider Incentives',
			href: '/admin/rider-incentives',
			icon: Trophy,
			badge: isBn ? 'বোনাস' : 'BONUS',
			badgeType: 'hub',
			sectionLabel: isBn ? 'রাইডার' : 'Riders'
		},
		{
			title: isBn ? 'শিফট ও বাতিল অনুমোদন' : 'Shifts & Cancellations',
			href: '/admin/shifts',
			icon: Calendar
		},
		{
			title: t('admin_nav_rider_apps'),
			href: '/admin/rider-applications',
			icon: Bike,
			badge: badge(c.pending_rider_apps),
			badgeType: badge(c.pending_rider_apps) ? 'count' : undefined
		},
		{
			title: t('admin_nav_merchant_apps'),
			href: '/admin/merchant-applications',
			icon: Store,
			badge: badge(c.pending_merchant_apps),
			badgeType: badge(c.pending_merchant_apps) ? 'count' : undefined
		},
		{
			title: isBn ? 'সার্ভিস জোন' : 'Geo Zones',
			href: '/admin/zones',
			icon: Radio
		},

		// Finance
		{
			title: isBn ? 'ফিন্যান্স ও সেটেলমেন্ট' : 'Finance & Settlements',
			href: '/admin/finance',
			icon: TrendingUp,
			badge: badge(c.pending_withdrawals),
			badgeType: badge(c.pending_withdrawals) ? 'count' : undefined,
			sectionLabel: isBn ? 'হিসাব' : 'Finance'
		},
		{
			title: isBn ? 'লাভ-ক্ষতি (P&L)' : 'Profit & Loss',
			href: '/admin/finance/pnl',
			icon: TrendingUp
		},
		{
			title: isBn ? 'হিসাব মিলানো' : 'Reconciliation',
			href: '/admin/finance/reconciliation',
			icon: Activity
		},
		{
			title: t('admin_nav_commission_rules'),
			href: '/admin/commission-rules',
			icon: BadgeDollarSign
		},
		{
			title: isBn ? 'রাইডারের ক্যাশ জমা' : 'Rider Cash Deposits',
			href: '/admin/finance/cash-deposits',
			icon: Store
		},
		{
			title: isBn ? 'ব্যাকফিল প্রিভিউ' : 'Backfill Preview',
			href: '/admin/finance/backfill',
			icon: Layers
		},

		// Analytics & AI
		{
			title: isBn ? 'AI গভর্ন্যান্স ও BI' : 'AI Governance & BI',
			href: '/admin/ai-governance',
			icon: Sparkles,
			badge: 'AI',
			badgeType: 'hub',
			sectionLabel: isBn ? 'বিশ্লেষণ' : 'Analytics'
		},
		{
			title: isBn ? 'AI বিজনেস ইনসাইটস' : 'AI NL BI',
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
			title: isBn ? 'এ/বি এক্সপেরিমেন্ট' : 'A/B Experiments',
			href: '/admin/analytics/experiments',
			icon: Sliders
		},

		// System
		{
			title: t('admin_nav_settings'),
			href: '/admin/settings',
			icon: Settings,
			sectionLabel: isBn ? 'সিস্টেম' : 'System'
		},
		{
			title: t('admin_nav_ip_block'),
			href: '/admin/security/ip-block',
			icon: ShieldAlert
		},
		{
			title: isBn ? 'ফ্রড ডিটেকশন' : 'Fraud Detection',
			href: '/admin/security/fraud',
			icon: Activity,
			badge: isBn ? 'ঝুঁকি' : 'Risk'
		},
		{
			title: isBn ? 'অডিট লগস' : 'Audit Logs',
			href: '/admin/audit-logs',
			icon: Activity
		},
		{
			title: isBn ? 'ইমপোর্ট / এক্সপোর্ট' : 'Import / Export',
			href: '/admin/import-export',
			icon: ArrowLeftRight
		},
		{
			title: isBn ? 'ভিডিও একাডেমি' : 'Video Academy',
			href: '/admin/tutorials',
			icon: Video,
			badge: isBn ? 'নতুন' : 'NEW',
			badgeType: 'hub'
		},
		{
			title: isBn ? 'আর্কাইভ' : 'Archive',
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
		allHrefs && allHrefs.length > 0 ? allHrefs : getAdminMainNavItems().map((i) => i.href);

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
	const allItems = [...getDashboardSubItems(), ...getAdminMainNavItems()];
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
	if (pathname.includes('/categories')) return t('admin_title_categories');
	if (pathname.includes('/stores')) return t('admin_title_stores');
	if (pathname.includes('/customers')) return t('admin_title_customers');
	if (pathname.includes('/admin/ads')) return i18n.locale === 'bn' ? 'অ্যাড ম্যানেজার' : 'Ads Manager';
	if (pathname.includes('/campaigns')) return t('admin_nav_campaigns');
	if (pathname.includes('/support-tickets')) return t('admin_nav_support_tickets');
	if (pathname.includes('/refund-claims')) return t('admin_nav_refund_claims');
	if (pathname.includes('/commission-rules')) return t('admin_nav_commission_rules');
	if (pathname.includes('/roles')) return t('admin_nav_roles');
	if (pathname.includes('/approvals')) return t('admin_nav_approvals');
	if (pathname.includes('/anomaly-alerts')) return t('admin_nav_anomaly_alerts');
	if (pathname.includes('/ai-governance')) return i18n.locale === 'bn' ? 'AI গভর্ন্যান্স ও BI' : 'AI Governance & BI';
	if (pathname.includes('/surge-pricing')) return t('admin_nav_surge_pricing');
	if (pathname.includes('/pricing-engine')) return t('admin_nav_pricing_engine');
	if (pathname.includes('/profitability')) return t('admin_nav_profitability');
	if (pathname.includes('/admin/import-export')) return i18n.locale === 'bn' ? 'ইমপোর্ট / এক্সপোর্ট' : 'Import / Export';
	if (pathname.includes('/admin/archive')) return i18n.locale === 'bn' ? 'আর্কাইভ' : 'Archive';
	if (pathname.includes('/merchant-applications')) return t('admin_nav_merchant_apps');
	if (pathname.includes('/rider-applications')) return t('admin_nav_rider_apps');
	if (pathname.includes('/rider-incentives')) return i18n.locale === 'bn' ? 'রাইডার ইনসেন্টিভ ও বোনাস' : 'Rider Incentives & Quests';
	if (pathname.includes('/settings')) return t('admin_title_settings');
	return t('admin_title_overview');
}
