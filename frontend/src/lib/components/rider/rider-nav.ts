import {
	Bike,
	Flame,
	Navigation,
	Compass,
	DollarSign,
	Trophy,
	Wallet,
	Car,
	User,
	ClipboardCheck,
	ShieldAlert,
	MapPin
} from 'lucide-svelte';
import { t, i18n } from '$lib/i18n/index.svelte.js';

export interface RiderSubNavItem {
	title: string;
	href: string;
	badge?: string;
	badgeType?: 'live' | 'bonus' | 'risk' | 'ai' | 'default';
	isLive?: boolean;
}

export interface RiderNavItem {
	title: string;
	href: string;
	icon: any;
	badge?: string;
	badgeType?: 'live' | 'bonus' | 'risk' | 'ai' | 'default';
	isLive?: boolean;
	hasSubmenu?: boolean;
	submenu?: RiderSubNavItem[];
}

export function getRiderMainNavItems(): RiderNavItem[] {
	const isBn = i18n.locale === 'bn' || i18n.isBangla;

	return [
		// 1. Delivery & Navigation (Direct Primary Items)
		{
			title: isBn ? 'চলমান ডেলিভারি' : 'Active Runs',
			href: '/rider',
			icon: Bike,
			badge: isBn ? 'লাইভ' : 'LIVE',
			badgeType: 'live',
			isLive: true
		},
		{
			title: isBn ? 'এআই ডিমান্ড হিটম্যাপ' : 'AI Demand Heatmap',
			href: '/rider/heatmap',
			icon: Flame,
			badge: 'AI',
			badgeType: 'ai'
		},
		{
			title: isBn ? 'লাইভ নেভিগেশন' : 'Live Navigation',
			href: '/rider/navigation',
			icon: Navigation,
			badge: 'GPS',
			badgeType: 'default'
		},
		{
			title: isBn ? 'সার্ভিস জোন' : 'Working Zone',
			href: '/rider/working-zone',
			icon: MapPin,
			badge: 'GPS',
			badgeType: 'default'
		},

		// 2. Earnings & Shifts (Accordion Submenu)
		{
			title: isBn ? 'উপার্জন ও শিফট' : 'Earnings & Shifts',
			href: '/rider/earnings-group',
			icon: DollarSign,
			badge: 'BONUS',
			badgeType: 'bonus',
			hasSubmenu: true,
			submenu: [
				{
					title: isBn ? 'শিফট বুকিং' : 'Shift Booking',
					href: '/rider/shifts'
				},
				{
					title: isBn ? 'উপার্জন ও হিসাব' : 'Earnings & Accounts',
					href: '/rider/earnings'
				},
				{
					title: isBn ? 'ইনসেন্টিভ ও বোনাস' : 'Incentives & Quests',
					href: '/rider/incentives',
					badge: isBn ? 'বোনাস' : 'BONUS',
					badgeType: 'bonus'
				},
				{
					title: isBn ? 'ক্যাশআউট ও উত্তোলন' : 'Cashout',
					href: '/rider/cashout'
				}
			]
		},

		// 3. Services & Rider Account (Accordion Submenu)
		{
			title: isBn ? 'সার্ভিস ও অ্যাকাউন্ট' : 'Services & Account',
			href: '/rider/account-group',
			icon: User,
			hasSubmenu: true,
			submenu: [
				{
					title: isBn ? 'রাইড হেইলিং' : 'Ride Hailing',
					href: '/rider/rides'
				},
				{
					title: isBn ? 'রাইডার প্রোফাইল' : 'Rider Profile',
					href: '/rider/profile'
				},
				{
					title: isBn ? 'জরুরি সহায়তা (SOS)' : 'SOS Emergency',
					href: '/rider/sos',
					badge: 'SOS',
					badgeType: 'risk'
				},
				{
					title: isBn ? 'অনবোর্ডিং তথ্য' : 'Onboarding',
					href: '/rider/onboarding'
				}
			]
		}
	];
}

export function isRiderSubItemActive(pathname: string, href: string): boolean {
	if (href === '/rider') {
		return pathname === '/rider' || pathname === '/rider/';
	}
	return pathname === href || pathname.startsWith(`${href}/`);
}

export function isRiderItemActive(pathname: string, item: RiderNavItem): boolean {
	if (item.href === '/rider') {
		return pathname === '/rider' || pathname === '/rider/';
	}
	if (pathname === item.href || pathname.startsWith(`${item.href}/`)) {
		return true;
	}
	if (item.submenu) {
		return item.submenu.some((sub) => isRiderSubItemActive(pathname, sub.href));
	}
	return false;
}
