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
	Palette,
	Settings,
	Activity,
	Radio,
	Headphones,
	Crown,
	Image as ImageIcon,
	Megaphone,
	Ticket,
	BadgeDollarSign,
	Sparkles,
	TrendingUp,
	Bike,
	CloudRain,
	Trophy,
	Video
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
	badgeType?: 'hub' | 'default';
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

export function getAdminMainNavItems(pendingOrdersCount?: number): AdminNavItem[] {
	const isBn = i18n.locale === 'bn';
	const ordersBadge = pendingOrdersCount && pendingOrdersCount > 0 ? formatNumber(pendingOrdersCount) : '';
	return [
		{ title: t('admin_nav_orders'), href: '/admin/orders', icon: ShoppingBag, badge: ordersBadge },
		{ title: isBn ? 'সব বুকিং (খাবার/রাইড/পার্সেল)' : 'All Bookings', href: '/admin/bookings', icon: ShoppingBag },
		{
			title: isBn ? 'ডিসপ্যাচ কন্ট্রোল' : 'Dispatch Center',
			href: '/admin/dispatch',
			icon: Bike,
			badge: isBn ? 'লাইভ' : 'LIVE',
			badgeType: 'hub'
		},
		{
			title: isBn ? 'স্মার্ট ট্রিগার ও আবহাওয়া' : 'Smart Triggers & Weather',
			href: '/admin/smart-triggers',
			icon: CloudRain,
			badge: 'AUTO',
			badgeType: 'hub'
		},
		{ title: t('admin_nav_courier_hub'), href: '/admin/courier-hub', icon: Truck, badge: isBn ? 'হাব' : 'Hub', badgeType: 'hub' },
		{ title: t('admin_nav_products'), href: '/admin/catalog/products', icon: Package },
		{ title: t('admin_nav_merchant_stores'), href: '/admin/stores', icon: Store },
		{
			title: t('admin_nav_customization'),
			href: '/admin/customization',
			icon: Palette,
			hasSubmenu: true,
			submenu: [
				{ title: t('admin_nav_carousel'), href: '/admin/banners?tab=carousel' },
				{ title: t('admin_nav_banner'), href: '/admin/banners' },
				{ title: t('admin_nav_popup'), href: '/admin/campaigns?tab=popup' },
				{ title: t('admin_nav_theme_view'), href: '/admin/customization' }
			]
		},
		{ title: t('admin_nav_holo_demo'), href: '/admin/demo', icon: Sparkles, badge: isBn ? 'ডেমো' : 'DEMO', badgeType: 'hub' },
		{ title: t('admin_nav_settings'), href: '/admin/settings', icon: Settings },
		{ title: t('admin_nav_catalog'), href: '/admin/catalog/categories', icon: Layers },
		{ title: t('admin_nav_ip_block'), href: '/admin/security/ip-block', icon: ShieldAlert },
		{ title: t('admin_nav_gallery'), href: '/admin/gallery', icon: ImageIcon },
		{ title: t('admin_nav_customers'), href: '/admin/customers', icon: Users },
		{ title: t('admin_nav_promo_banners'), href: '/admin/banners', icon: Megaphone, badge: '' },
		{ title: t('admin_nav_campaigns'), href: '/admin/campaigns', icon: BadgeDollarSign, badge: '' },
		{ title: t('admin_nav_support_tickets'), href: '/admin/support-tickets', icon: Headphones, badge: '' },
		{ title: t('admin_nav_refund_claims'), href: '/admin/refund-claims', icon: Ticket, badge: '' },
		{ title: t('admin_nav_commission_rules'), href: '/admin/commission-rules', icon: BadgeDollarSign, badge: '' },
		{ title: t('admin_nav_roles'), href: '/admin/roles', icon: Crown, badge: '' },
		{ title: t('admin_nav_approvals'), href: '/admin/approvals', icon: ShieldAlert, badge: '' },
		{ title: t('admin_nav_anomaly_alerts'), href: '/admin/anomaly-alerts', icon: Activity, badge: '' },
		{
			title: isBn ? 'এআই গভর্ন্যান্স ও বিশ্লেষণ' : 'AI Governance & BI',
			href: '/admin/ai-governance',
			icon: Sparkles,
			badge: 'AI',
			badgeType: 'hub'
		},
		{ title: t('admin_nav_surge_pricing'), href: '/admin/surge-pricing', icon: Radio, badge: '' },
		{ title: t('admin_nav_pricing_engine'), href: '/admin/pricing-engine', icon: Sliders, badge: '' },
		{ title: t('admin_nav_profitability'), href: '/admin/profitability', icon: TrendingUp, badge: '' },
		{ title: t('admin_nav_merchant_apps'), href: '/admin/merchant-applications', icon: Store, badge: '' },
		{ title: t('admin_nav_rider_apps'), href: '/admin/rider-applications', icon: Bike, badge: '' },
		{
			title: isBn ? 'রাইডার ইনসেন্টিভ ও কোয়েস্ট' : 'Rider Incentives & Quests',
			href: '/admin/rider-incentives',
			icon: Trophy,
			badge: isBn ? 'বোনাস' : 'BONUS',
			badgeType: 'hub'
		},
		{ title: isBn ? 'ফিন্যান্স ও সেটেলমেন্ট' : 'Finance & Settlements', href: '/admin/finance', icon: TrendingUp, badge: '' },
		{ title: isBn ? 'লাভ-ক্ষতি (P&L)' : 'Profit & Loss', href: '/admin/finance/pnl', icon: TrendingUp, badge: '' },
		{ title: isBn ? 'হিসাব মিলানো' : 'Reconciliation', href: '/admin/finance/reconciliation', icon: Activity, badge: '' },
		{ title: isBn ? 'রাইডারের ক্যাশ জমা' : 'Rider Cash Deposits', href: '/admin/finance/cash-deposits', icon: Store, badge: '' },
		{ title: isBn ? 'ব্যাকফিল প্রিভিউ' : 'Backfill Preview', href: '/admin/finance/backfill', icon: Layers, badge: '' },
		{ title: isBn ? 'সার্ভিস জোন' : 'Geo Zones', href: '/admin/zones', icon: Radio, badge: '' },
		{ title: isBn ? 'ফ্রড ডিটেকশন' : 'Fraud Detection', href: '/admin/security/fraud', icon: Activity, badge: isBn ? 'ঝুঁকি' : 'Risk' },
		{ title: isBn ? 'এ/বি এক্সপেরিমেন্ট' : 'Experiments', href: '/admin/analytics/experiments', icon: Sliders, badge: '' },
		{ title: isBn ? 'এআই বিজনেস ইনসাইটস' : 'AI NL BI', href: '/admin/analytics/ai-insights', icon: Sparkles, badge: 'BI' },
		{ title: isBn ? 'অডিট লগস' : 'Audit Logs', href: '/admin/audit-logs', icon: Activity, badge: '' },
		{ title: isBn ? 'ইমপোর্ট / এক্সপোর্ট' : 'Import / Export', href: '/admin/import-export', icon: ArrowLeftRight, badge: '' },
		{
			title: isBn ? 'ভিডিও একাডেমি ও টিউটোরিয়াল' : 'Video Tutorials & Academy',
			href: '/admin/tutorials',
			icon: Video,
			badge: isBn ? 'নতুন' : 'NEW',
			badgeType: 'hub'
		},
		{ title: isBn ? 'আর্কাইভ' : 'Archive', href: '/admin/archive', icon: Archive, badge: '' }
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

export function isAdminItemActive(pathname: string, href: string): boolean {
	return pathname === href || pathname.startsWith(`${href}/`);
}

export function isAdminSubmenuParentActive(pathname: string, search: string, item: AdminNavItem): boolean {
	if (isAdminItemActive(pathname, item.href)) return true;
	if (!item.submenu) return false;
	const fullPath = `${pathname}${search}`;
	return item.submenu.some((sub) => fullPath === sub.href || pathname === sub.href);
}

export function getAdminPageTitle(pathname: string): string {
	const _ = i18n.locale;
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
	if (pathname.includes('/customization')) return t('admin_title_customization');
	if (pathname.includes('/banners')) return t('admin_nav_promo_banners');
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
