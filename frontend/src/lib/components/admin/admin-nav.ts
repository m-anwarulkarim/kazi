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
	LayoutTemplate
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

		// Orders (Right below Overview, above Riders)
		{
			title: t('admin_nav_orders'),
			href: '/admin/orders',
			icon: ShoppingBag,
			badge: ordersBadge || undefined,
			badgeType: ordersBadge ? 'count' : undefined,
			hasSubmenu: true,
			submenu: [
				{
					title: t('admin_nav_orders'),
					href: '/admin/orders',
					icon: ShoppingBag,
					badge: ordersBadge || undefined,
					badgeType: ordersBadge ? 'count' : undefined
				},
				{ title: isBn ? 'গ্রুপ অর্ডার' : 'Group Orders', href: '/admin/group-orders', icon: Users },
				{ title: t('all_bookings'), href: '/admin/bookings', icon: Layers }
			]
		},

		// Partners & Fleet (Right below Orders)
		{
			title: isBn ? 'রাইডার ম্যানেজমেন্ট' : 'Riders',
			href: '/admin/riders',
			icon: Bike,
			badge: badge(c.pending_rider_apps),
			badgeType: badge(c.pending_rider_apps) ? 'count' : undefined,
			hasSubmenu: true,
			submenu: [
				{ title: isBn ? 'সব রাইডার' : 'All Riders', href: '/admin/riders', icon: Users },
				{
					title: t('admin_nav_rider_apps'),
					href: '/admin/rider-applications',
					icon: FileCheck2,
					badge: badge(c.pending_rider_apps),
					badgeType: badge(c.pending_rider_apps) ? 'count' : undefined
				},
				{
					title: isBn ? 'ফ্লিট লাইভ ম্যাপ' : 'Fleet & Live Map',
					href: '/admin/fleet/live-map',
					icon: MapPin,
					isLive: true
				},
				{ title: isBn ? 'জিও ও ওয়ার্কিং জোন' : 'Geo & Working Zones', href: '/admin/zones', icon: MapPin },
				{ title: isBn ? 'ডিসপ্যাচ জোন ম্যাপ' : 'Dispatch Zones Map', href: '/admin/dispatch/zones', icon: Radio },
				{ title: t('shifts_cancellations'), href: '/admin/shifts', icon: Calendar },
				{
					title: t('rider_incentives'),
					href: '/admin/rider-incentives',
					icon: Trophy,
					badge: t('bonus'),
					badgeType: 'hub'
				},
				{ title: isBn ? 'রাইড পেনাল্টি' : 'Ride Penalties', href: '/admin/ride-penalties', icon: ShieldAlert },
				{ title: t('rider_cash_deposits'), href: '/admin/finance/cash-deposits', icon: BadgeDollarSign }
			]
		},
		{
			title: isBn ? 'মার্চেন্ট ম্যানেজমেন্ট' : 'Merchants',
			href: '/admin/stores',
			icon: Store,
			badge: badge(c.pending_merchant_apps),
			badgeType: badge(c.pending_merchant_apps) ? 'count' : undefined,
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
					title: isBn ? 'পরিবর্তন অনুরোধ' : 'Change Requests',
					href: '/admin/merchant-changes',
					icon: ShieldCheck
				},
				{
					title: isBn ? 'বিজনেস টাইপ' : 'Business Types',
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
			title: isBn ? 'প্ল্যাটফর্ম কন্ট্রোল' : 'Platform Setup',
			href: '/admin/services',
			icon: LayoutGrid,
			hasSubmenu: true,
			submenu: [
				{
					title: isBn ? 'সার্ভিস ম্যানেজমেন্ট' : 'Services',
					href: '/admin/services',
					icon: LayoutGrid,
					badge: t('new'),
					badgeType: 'hub'
				},
				{
					title: isBn ? 'হোমপেজ লেআউট' : 'Homepage Layout',
					href: '/admin/home-sections',
					icon: LayoutTemplate,
					badge: t('new'),
					badgeType: 'hub'
				},
				{
					title: isBn ? 'ফিচার ম্যানেজমেন্ট' : 'Feature Management',
					href: '/admin/feature-management',
					icon: Sliders
				}
			]
		},

		// Operations (distinct ops tools)
		{
			title: isBn ? 'সার্ভিস ভার্টিক্যালস' : 'Service Verticals',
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
			title: isBn ? 'কিডস সেফরাইড™ কন্ট্রোল' : 'Kids SafeRide™ Control',
			href: '/admin/kids-rides',
			icon: ShieldCheck,
			badge: 'SAFE',
			badgeType: 'hub'
		},
		{
			title: isBn ? 'গ্লোবাল শিপিং' : 'Global Shipping',
			href: '/admin/global-shipping',
			icon: Package,
			badge: 'NEW',
			badgeType: 'hub'
		},

		// Catalog (Collapsible Products & Catalog menu)
		{
			title: isBn ? 'প্রোডাক্ট ও ক্যাটালগ' : 'Products & Catalog',
			href: '/admin/catalog/products',
			icon: Package,
			sectionLabel: t('catalog'),
			hasSubmenu: true,
			submenu: [
				{ title: t('admin_nav_products'), href: '/admin/catalog/products', icon: Package },
				{ title: t('admin_nav_catalog'), href: '/admin/catalog/categories', icon: Layers },
				{ title: i18n.isBangla ? 'কুইজিন ম্যানেজমেন্ট' : 'Cuisines', href: '/admin/catalog/cuisines', icon: UtensilsCrossed },
				{ title: i18n.isBangla ? 'ফিল্টার ও ইউনিট' : 'Filters & Units', href: '/admin/catalog/filters-units', icon: Layers },
				{ title: i18n.isBangla ? 'ডিসকভারি কন্ট্রোল' : 'Discovery Control', href: '/admin/catalog/discovery', icon: Sparkles }
			]
		},

		// Marketing (Collapsible Promotions & Growth menu + distinct channels)
		{
			title: isBn ? 'প্রমোশন ও গ্রোথ' : 'Promotions & Growth',
			href: '/admin/ads',
			icon: Megaphone,
			sectionLabel: isBn ? 'মার্কেটিং' : 'Marketing',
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
					title: isBn ? 'রেফারেল প্রোগ্রাম' : 'Referral Program',
					href: '/admin/referrals',
					icon: Gift
				},
				{
					title: isBn ? 'লয়ালটি ও মিশন' : 'Loyalty & Missions',
					href: '/admin/loyalty',
					icon: Trophy
				}
			]
		},
		{
			title: isBn ? 'সাবস্ক্রিপশন বক্স MRR' : 'Subscription Boxes',
			href: '/admin/subscriptions',
			icon: Package,
			badge: 'MRR',
			badgeType: 'hub'
		},
		{
			title: isBn ? 'রিলস, ক্রিয়েটর ও কাঁচাবাজার' : 'Reels & Creators',
			href: '/admin/reels',
			icon: Video,
			badge: 'LIVE',
			badgeType: 'hub'
		},
		{
			title: isBn ? 'মিনি-অ্যাপ ও IoT ইকোসিস্টেম' : 'Ecosystem & Mini-Apps',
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
			title: isBn ? 'KYC যাচাইকরণ' : 'KYC Verification',
			href: '/admin/kyc',
			icon: FileCheck2
		},

		// Finance (Collapsible Finance menu with icons)
		{
			title: isBn ? 'ফিন্যান্স' : 'Finance',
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
	if (pathname.includes('/categories')) return t('admin_title_categories');
	if (pathname.includes('/stores')) return t('admin_title_stores');
	if (pathname.includes('/customers')) return t('admin_title_customers');
	if (pathname.includes('/admin/ads')) return i18n.locale === 'bn' ? 'অ্যাড ম্যানেজার' : 'Ads Manager';
	if (pathname.includes('/admin/verticals')) return i18n.locale === 'bn' ? 'সুপারঅ্যাপ সার্ভিস ভার্টিক্যালস' : 'SuperApp Service Verticals';
	if (pathname.includes('/campaigns')) return t('admin_nav_campaigns');
	if (pathname.includes('/admin/loyalty')) return i18n.locale === 'bn' ? 'লয়ালটি ও মিশন' : 'Loyalty Tiers & Missions';
	if (pathname.includes('/admin/subscriptions')) return i18n.locale === 'bn' ? 'সাবস্ক্রিপশন বক্স MRR' : 'Subscription Boxes MRR';
	if (pathname.includes('/admin/reels')) return i18n.locale === 'bn' ? 'রিলস, ক্রিয়েটর ও কাঁচাবাজার' : 'Reels, Creators & Wet-Market';
	if (pathname.includes('/support-tickets')) return t('admin_nav_support_tickets');
	if (pathname.includes('/refund-claims')) return t('admin_nav_refund_claims');
	if (pathname.includes('/commission-rules')) return t('admin_nav_commission_rules');
	if (pathname.includes('/roles')) return t('admin_nav_roles');
	if (pathname.includes('/approvals')) return t('admin_nav_approvals');
	if (pathname.includes('/admin/kyc')) return i18n.locale === 'bn' ? 'KYC ভেরিফিকেশন কিউ' : 'KYC Verification Queue';
	if (pathname.includes('/anomaly-alerts')) return t('admin_nav_anomaly_alerts');
	if (pathname.includes('/ai-governance')) return i18n.locale === 'bn' ? 'AI গভর্ন্যান্স ও BI' : 'AI Governance & BI';
	if (pathname.includes('/surge-pricing')) return t('admin_nav_surge_pricing');
	if (pathname.includes('/pricing-engine')) return t('admin_nav_pricing_engine');
	if (pathname.includes('/profitability')) return t('admin_nav_profitability');
	if (pathname.includes('/admin/import-export')) return i18n.locale === 'bn' ? 'ইমপোর্ট / এক্সপোর্ট' : 'Import / Export';
	if (pathname.includes('/admin/archive')) return i18n.locale === 'bn' ? 'আর্কাইভ' : 'Archive';
	if (pathname.includes('/merchant-applications')) return t('admin_nav_merchant_apps');
	if (pathname.includes('/fleet')) return i18n.locale === 'bn' ? 'ফ্লিট লাইভ ট্র্যাকিং' : 'Fleet Live Map';
	if (pathname.includes('/rider-applications')) return t('admin_nav_rider_apps');
	if (pathname.includes('/rider-incentives')) return i18n.locale === 'bn' ? 'রাইডার ইনসেন্টিভ ও বোনাস' : 'Rider Incentives & Quests';
	if (pathname.includes('/settings')) return t('admin_title_settings');
	return t('admin_title_overview');
}
