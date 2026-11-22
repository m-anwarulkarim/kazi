import {
	CookingPot,
	ShoppingBag,
	Bike,
	UtensilsCrossed,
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
	Video
} from 'lucide-svelte';
import { i18n } from '$lib/i18n/index.svelte.js';
import type { Feature } from '../../../routes/(merchant)/merchant/_lib/merchant.svelte';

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

export function getMerchantMainNavItems(merchantOrders?: number, merchantWithdrawal?: number): MerchantNavItem[] {
	const isBn = i18n.locale === 'bn' || i18n.isBangla;
	const badge = (n?: number) => (n && n > 0 ? String(n) : undefined);

	return [
		// Kitchen Operations
		{
			title: isBn ? 'লাইভ কিচেন' : 'Live KDS',
			href: '/merchant',
			icon: CookingPot,
			feature: 'dashboard',
			badge: badge(merchantOrders) || (isBn ? 'লাইভ' : 'LIVE'),
			badgeType: badge(merchantOrders) ? ('count' as const) : 'live',
			isLive: !badge(merchantOrders)
		},
		{
			title: isBn ? 'কানবান কিচেন বোর্ড' : 'Kanban KDS',
			href: '/merchant/kds',
			icon: CookingPot,
			feature: 'kds',
			badge: badge(merchantOrders) || 'KDS',
			badgeType: badge(merchantOrders) ? ('count' as const) : 'default'
		},
		{
			title: isBn ? 'অর্ডার হিস্টোরি' : 'Order History',
			href: '/merchant/orders',
			icon: ShoppingBag,
			feature: 'orders',
			badge: badge(merchantOrders),
			badgeType: badge(merchantOrders) ? ('count' as const) : undefined
		},
		{
			title: isBn ? 'কাজী রাইডার বুকিং' : 'Book KAZI Rider',
			href: '/merchant/rider-booking',
			icon: Bike,
			feature: 'book_rider',
			badge: 'EXPRESS',
			badgeType: 'default'
		},
		{
			title: isBn ? 'মেনু ও লাইভ স্টক' : 'Menu & Stock',
			href: '/merchant/menu',
			icon: UtensilsCrossed,
			feature: 'menu',
			badge: isBn ? 'সক্রিয়' : 'ACTIVE',
			badgeType: 'default'
		},

		// Marketing & Growth
		{
			title: isBn ? 'স্পন্সরড অ্যাডস' : 'Sponsored Ads',
			href: '/merchant/ads',
			icon: Megaphone,
			feature: 'ads',
			badge: 'ROAS',
			badgeType: 'default',
			sectionLabel: isBn ? 'মার্কেটিং' : 'Marketing'
		},
		{
			title: isBn ? 'এআই কো-পাইলট' : 'AI Copilot',
			href: '/merchant/ai-copilot',
			icon: Sparkles,
			feature: 'copilot',
			badge: 'AI',
			badgeType: 'ai'
		},
		{
			title: isBn ? 'ডিসকাউন্ট ও প্রমোশন' : 'Promotions & Offers',
			href: '/merchant/promotions',
			icon: Tag,
			feature: 'promotions',
			badge: 'NEW',
			badgeType: 'bonus'
		},
		{
			title: isBn ? 'পারফরম্যান্স অ্যানালিটিক্স' : 'Analytics',
			href: '/merchant/analytics',
			icon: BarChart3,
			feature: 'analytics'
		},
		{
			title: isBn ? 'ভিডিও অ্যাকাডেমি' : 'Video Academy',
			href: '/merchant/tutorials',
			icon: Video,
			badge: isBn ? 'নতুন' : 'NEW',
			badgeType: 'bonus'
		},

		// Finance & Stock
		{
			title: isBn ? 'উপার্জন ও পেআউট' : 'Payouts & Balance',
			href: '/merchant/payouts',
			icon: Wallet,
			feature: 'payouts',
			badge: badge(merchantWithdrawal),
			badgeType: badge(merchantWithdrawal) ? ('count' as const) : undefined,
			sectionLabel: isBn ? 'হিসাব' : 'Finance'
		},
		{
			title: isBn ? 'ইনভেন্টরি স্টক নিয়ন্ত্রণ' : 'Inventory Management',
			href: '/merchant/inventory',
			icon: Package,
			feature: 'inventory'
		},

		// Store Operations
		{
			title: isBn ? 'গ্রাহক রিভিউ ও রেটিং' : 'Customer Reviews',
			href: '/merchant/reviews',
			icon: Star,
			feature: 'reviews',
			sectionLabel: isBn ? 'স্টোর' : 'Store'
		},
		{
			title: isBn ? 'স্টাফ ও পারমিশন' : 'Staff Management',
			href: '/merchant/staff',
			icon: Users,
			feature: 'staff'
		},
		{
			title: isBn ? 'ইমপোর্ট / এক্সপোর্ট' : 'Import / Export',
			href: '/merchant/import-export',
			icon: ArrowLeftRight,
			feature: 'import_export'
		},
		{
			title: isBn ? 'স্টোর সেটিংস' : 'Store Settings',
			href: '/merchant/settings',
			icon: Settings,
			feature: 'settings'
		},
		{
			title: isBn ? 'পার্টনার সাপোর্ট' : 'Partner Support',
			href: '/merchant/support',
			icon: Headphones,
			feature: 'support'
		},
		{
			title: isBn ? 'অনবোর্ডিং তথ্য' : 'Onboarding Profile',
			href: '/merchant/onboarding',
			icon: ClipboardCheck,
			feature: 'onboarding'
		}
	];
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
