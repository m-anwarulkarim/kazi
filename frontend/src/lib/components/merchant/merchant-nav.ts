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
	Store,
	Layers
} from 'lucide-svelte';
import { t, i18n } from '$lib/i18n/index.svelte.js';
import type { Feature } from '../../../routes/(merchant)/merchant/_lib/merchant.svelte';

export interface MerchantSubNavItem {
	title: string;
	href: string;
	feature?: Feature;
	badge?: string;
	badgeType?: 'live' | 'bonus' | 'risk' | 'ai' | 'default';
	isLive?: boolean;
}

export interface MerchantNavItem {
	title: string;
	href: string;
	icon: any;
	feature?: Feature;
	badge?: string;
	badgeType?: 'live' | 'bonus' | 'risk' | 'ai' | 'default';
	isLive?: boolean;
	hasSubmenu?: boolean;
	submenu?: MerchantSubNavItem[];
}

export function getMerchantMainNavItems(): MerchantNavItem[] {
	const isBn = i18n.locale === 'bn' || i18n.isBangla;

	return [
		// 1. Kitchen Operations
		{
			title: isBn ? 'লাইভ কিচেন' : 'Live KDS',
			href: '/merchant',
			icon: CookingPot,
			feature: 'dashboard',
			badge: isBn ? 'লাইভ' : 'LIVE',
			badgeType: 'live',
			isLive: true
		},
		{
			title: isBn ? 'কানবান কিচেন বোর্ড' : 'Kanban KDS',
			href: '/merchant/kds',
			icon: CookingPot,
			feature: 'kds',
			badge: 'KDS',
			badgeType: 'default'
		},
		{
			title: isBn ? 'অর্ডার হিস্টোরি' : 'Order History',
			href: '/merchant/orders',
			icon: ShoppingBag,
			feature: 'orders'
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
			badge: isBn ? 'সক্রিয়' : 'ACTIVE',
			badgeType: 'default'
		},

		// 2. Marketing & Growth (Accordion Submenu)
		{
			title: isBn ? 'গ্রোথ ও মার্কেটিং' : 'Marketing & Growth',
			href: '/merchant/marketing',
			icon: Megaphone,
			badge: 'GROWTH',
			badgeType: 'bonus',
			hasSubmenu: true,
			submenu: [
				{
					title: isBn ? 'স্পন্সরড অ্যাডস' : 'Sponsored Ads',
					href: '/merchant/ads',
					feature: 'ads',
					badge: 'ROAS',
					badgeType: 'default'
				},
				{
					title: isBn ? 'এআই কো-পাইলট' : 'AI Copilot',
					href: '/merchant/ai-copilot',
					feature: 'copilot',
					badge: 'AI',
					badgeType: 'ai'
				},
				{
					title: isBn ? 'ডিসকাউন্ট ও প্রমোশন' : 'Promotions & Offers',
					href: '/merchant/promotions',
					feature: 'promotions',
					badge: 'NEW',
					badgeType: 'bonus'
				},
				{
					title: isBn ? 'পারফরম্যান্স অ্যানালিটিক্স' : 'Analytics',
					href: '/merchant/analytics',
					feature: 'analytics'
				}
			]
		},

		// 3. Finance & Stock (Accordion Submenu)
		{
			title: isBn ? 'হিসাব ও ইনভেন্টরি' : 'Finance & Stock',
			href: '/merchant/finance',
			icon: Wallet,
			hasSubmenu: true,
			submenu: [
				{
					title: isBn ? 'উপার্জন ও পেআউট' : 'Payouts & Balance',
					href: '/merchant/payouts',
					feature: 'payouts'
				},
				{
					title: isBn ? 'ইনভেন্টরি স্টক নিয়ন্ত্রণ' : 'Inventory Management',
					href: '/merchant/inventory',
					feature: 'inventory'
				}
			]
		},

		// 4. Store Operations & Management (Accordion Submenu)
		{
			title: isBn ? 'স্টোর ম্যানেজমেন্ট' : 'Store Operations',
			href: '/merchant/operations',
			icon: Settings,
			hasSubmenu: true,
			submenu: [
				{
					title: isBn ? 'গ্রাহক রিভিউ ও রেটিং' : 'Customer Reviews',
					href: '/merchant/reviews',
					feature: 'reviews'
				},
				{
					title: isBn ? 'স্টাফ ও পারমিশন' : 'Staff Management',
					href: '/merchant/staff',
					feature: 'staff'
				},
				{
					title: isBn ? 'ইমপোর্ট / এক্সপোর্ট' : 'Import / Export',
					href: '/merchant/import-export',
					feature: 'import_export'
				},
				{
					title: isBn ? 'স্টোর সেটিংস' : 'Store Settings',
					href: '/merchant/settings',
					feature: 'settings'
				},
				{
					title: isBn ? 'পার্টনার সাপোর্ট' : 'Partner Support',
					href: '/merchant/support',
					feature: 'support'
				},
				{
					title: isBn ? 'অনবোর্ডিং তথ্য' : 'Onboarding Profile',
					href: '/merchant/onboarding',
					feature: 'onboarding'
				}
			]
		}
	];
}

export function isMerchantSubItemActive(pathname: string, href: string): boolean {
	if (href === '/merchant') {
		return pathname === '/merchant' || pathname === '/merchant/';
	}
	return pathname === href || pathname.startsWith(`${href}/`);
}

export function isMerchantItemActive(pathname: string, item: MerchantNavItem): boolean {
	if (item.href === '/merchant') {
		return pathname === '/merchant' || pathname === '/merchant/';
	}
	if (pathname === item.href || pathname.startsWith(`${item.href}/`)) {
		return true;
	}
	if (item.submenu) {
		return item.submenu.some((sub) => isMerchantSubItemActive(pathname, sub.href));
	}
	return false;
}
