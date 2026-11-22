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
	MapPin,
	Video
} from 'lucide-svelte';
import { i18n } from '$lib/i18n/index.svelte.js';

export interface RiderSubNavItem {
	title: string;
	href: string;
	badge?: string;
	badgeType?: 'live' | 'bonus' | 'risk' | 'ai' | 'default' | 'count';
	isLive?: boolean;
}

export interface RiderNavItem {
	title: string;
	href: string;
	icon: any;
	badge?: string;
	badgeType?: 'live' | 'bonus' | 'risk' | 'ai' | 'default' | 'count';
	isLive?: boolean;
	sectionLabel?: string;
	hasSubmenu?: boolean;
	submenu?: RiderSubNavItem[];
}

export function getRiderMainNavItems(pendingCashout?: number): RiderNavItem[] {
	const isBn = i18n.locale === 'bn' || i18n.isBangla;
	const cashoutBadge = pendingCashout && pendingCashout > 0 ? String(pendingCashout) : undefined;

	return [
		// Delivery & Navigation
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

		// Earnings & Shifts
		{
			title: isBn ? 'শিফট বুকিং' : 'Shift Booking',
			href: '/rider/shifts',
			icon: Compass,
			sectionLabel: isBn ? 'উপার্জন' : 'Earnings'
		},
		{
			title: isBn ? 'উপার্জন ও হিসাব' : 'Earnings & Accounts',
			href: '/rider/earnings',
			icon: DollarSign
		},
		{
			title: isBn ? 'ইনসেন্টিভ ও বোনাস' : 'Incentives & Quests',
			href: '/rider/incentives',
			icon: Trophy,
			badge: isBn ? 'বোনাস' : 'BONUS',
			badgeType: 'bonus'
		},
		{
			title: isBn ? 'ক্যাশআউট ও উত্তোলন' : 'Cashout',
			href: '/rider/cashout',
			icon: Wallet,
			badge: cashoutBadge,
			badgeType: cashoutBadge ? ('count' as const) : undefined
		},

		// Services & Account
		{
			title: isBn ? 'রাইড হেইলিং' : 'Ride Hailing',
			href: '/rider/rides',
			icon: Car,
			sectionLabel: isBn ? 'অ্যাকাউন্ট' : 'Account'
		},
		{
			title: isBn ? 'রাইডার প্রোফাইল' : 'Rider Profile',
			href: '/rider/profile',
			icon: User
		},
		{
			title: isBn ? 'জরুরি সহায়তা (SOS)' : 'SOS Emergency',
			href: '/rider/sos',
			icon: ShieldAlert,
			badge: 'SOS',
			badgeType: 'risk'
		},
		{
			title: isBn ? 'রাইডার একাডেমি' : 'Rider Academy',
			href: '/rider/tutorials',
			icon: Video,
			badge: isBn ? 'নতুন' : 'NEW',
			badgeType: 'bonus'
		},
		{
			title: isBn ? 'অনবোর্ডিং তথ্য' : 'Onboarding',
			href: '/rider/onboarding',
			icon: ClipboardCheck
		}
	];
}

export function isRiderSubItemActive(pathname: string, href: string, allHrefs?: string[]): boolean {
	const cleanPath = pathname.split('?')[0].replace(/\/+$/, '') || '/';
	const cleanHref = href.split('?')[0].replace(/\/+$/, '') || '/';

	if (cleanHref === '/rider') {
		return cleanPath === '/rider';
	}
	if (cleanPath === cleanHref) return true;
	if (!cleanPath.startsWith(`${cleanHref}/`)) return false;

	const candidateHrefs =
		allHrefs && allHrefs.length > 0 ? allHrefs : getRiderMainNavItems().map((i) => i.href);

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

export function isRiderItemActive(pathname: string, item: RiderNavItem, allHrefs?: string[]): boolean {
	if (isRiderSubItemActive(pathname, item.href, allHrefs)) return true;
	if (item.submenu) {
		return item.submenu.some((sub) => isRiderSubItemActive(pathname, sub.href, allHrefs));
	}
	return false;
}
