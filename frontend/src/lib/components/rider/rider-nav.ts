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
	Video,
	RotateCcw,
	ShoppingBasket,
	Heart,
	MapPinned,
	AlertTriangle
} from 'lucide-svelte';
import { i18n, t} from '$lib/i18n/index.svelte.js';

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
			title: t('active_runs'),
			href: '/rider',
			icon: Bike,
			badge: t('pm_live'),
			badgeType: 'live',
			isLive: true
		},
		{
			title: isBn ? 'কম্বাইন মাল্টি-স্টপ' : 'Combine Runs',
			href: '/rider/combine-orders',
			icon: ShoppingBasket,
			badge: isBn ? 'মাল্টি' : 'Multi',
			badgeType: 'bonus'
		},
		{
			title: 'Shop for Me',
			href: '/rider/shop-for-me',
			icon: ClipboardCheck,
			badge: isBn ? 'শপার' : 'Shop',
			badgeType: 'ai'
		},
		{
			title: t('ai_demand_heatmap'),
			href: '/rider/heatmap',
			icon: Flame,
			badge: 'AI',
			badgeType: 'ai'
		},
		{
			title: t('live_navigation'),
			href: '/rider/navigation',
			icon: Navigation,
			badge: 'GPS',
			badgeType: 'default'
		},
		{
			title: t('working_zone'),
			href: '/rider/working-zone',
			icon: MapPin,
			badge: 'GPS',
			badgeType: 'default'
		},
		{
			title: t('ui_preferred_areas'),
			href: '/rider/preferred-areas',
			icon: Heart
		},
		{
			title: t('ui_return_points'),
			href: '/rider/return-points',
			icon: MapPinned
		},
		{
			title: t('ui_incidents'),
			href: '/rider/incidents',
			icon: AlertTriangle,
			badge: t('ui_sos'),
			badgeType: 'risk'
		},

		// Earnings & Shifts
		{
			title: t('shift_booking'),
			href: '/rider/shifts',
			icon: Compass,
			sectionLabel: t('earnings')
		},
		{
			title: t('earnings_and_accounts'),
			href: '/rider/earnings',
			icon: DollarSign
		},
		{
			title: t('incentives_quests'),
			href: '/rider/incentives',
			icon: Trophy,
			badge: t('bonus'),
			badgeType: 'bonus'
		},
		{
			title: t('cashout'),
			href: '/rider/cashout',
			icon: Wallet,
			badge: cashoutBadge,
			badgeType: cashoutBadge ? ('count' as const) : undefined
		},

		// Services & Account
		{
			title: t('ride_hailing'),
			href: '/rider/rides',
			icon: Car,
			sectionLabel: t('account')
		},
		{
			title: t('ui_return_pickups'),
			href: '/rider/returns',
			icon: RotateCcw
		},
		{
			title: t('ui_wet_market_shopper'),
			href: '/rider/fresh-market',
			icon: ShoppingBasket,
			badge: 'NEW',
			badgeType: 'bonus'
		},
		{
			title: t('rider_profile'),
			href: '/rider/profile',
			icon: User
		},
		{
			title: t('sos_emergency'),
			href: '/rider/sos',
			icon: ShieldAlert,
			badge: 'SOS',
			badgeType: 'risk'
		},
		{
			title: t('rider_academy'),
			href: '/rider/tutorials',
			icon: Video,
			badge: t('new'),
			badgeType: 'bonus'
		},
		{
			title: t('onboarding'),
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
