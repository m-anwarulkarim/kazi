import {
	Baby,
	Bike,
	Briefcase,
	Car,
	Crown,
	Flame,
	Gift,
	Globe,
	HeartPulse,
	Layers,
	LayoutGrid,
	MapPin,
	Package,
	ShieldCheck,
	ShoppingBag,
	Sparkles,
	Store,
	Ticket,
	Truck,
	UtensilsCrossed,
	Wallet,
	Zap
} from 'lucide-svelte';

/**
 * The single list of icons an admin can pick for a service. The admin picker and every page that
 * renders a service (homepage, services page, navbar) read from here, so a picked icon can never
 * silently fall back to a generic one.
 */
export const SERVICE_ICONS = {
	UtensilsCrossed,
	Car,
	Zap,
	Package,
	HeartPulse,
	Wallet,
	Store,
	Bike,
	ShoppingBag,
	Globe,
	Sparkles,
	Layers,
	Truck,
	Gift,
	Ticket,
	MapPin,
	LayoutGrid,
	Crown,
	Flame,
	Briefcase,
	Baby,
	ShieldCheck
} as const;

export type ServiceIconKey = keyof typeof SERVICE_ICONS;

export const SERVICE_ICON_KEYS = Object.keys(SERVICE_ICONS) as ServiceIconKey[];

/** Resolves a stored icon name; unknown names get a neutral fallback. */
export function serviceIcon(name: string | null | undefined) {
	return (name && SERVICE_ICONS[name as ServiceIconKey]) || Package;
}
