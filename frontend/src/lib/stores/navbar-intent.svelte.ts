import { api } from '$lib/api';

export interface AreaServiceItem {
	id: string;
	slug: string;
	title: string;
	title_bn: string;
	subtitle: string;
	subtitle_bn: string;
	icon: string;
	href: string;
	href_global: string;
	badge: string;
	badge_bn: string;
	accent: string;
	accent_global: string;
	image_url?: string;
	is_active: boolean;
	is_global: boolean;
	global_desc: string;
	global_desc_bn: string;
	section: string;
	availability_mode?: 'live' | 'coming_soon' | 'maintenance';
}

export type NavbarIntentIcon =
	| 'UtensilsCrossed'
	| 'Zap'
	| 'ShoppingBasket'
	| 'HeartPulse'
	| 'Car'
	| 'Package'
	| 'Utensils'
	| 'Sparkles'
	| 'Clock'
	| 'Briefcase'
	| 'Gift'
	| 'Wallet'
	| 'Globe';

export type NavbarIntentAccent = 'emerald' | 'indigo' | 'teal' | 'sky' | 'amber';

export interface NavbarIntentCta {
	slug: string;
	label: string;
	href: string;
	iconKey: NavbarIntentIcon;
	accent: NavbarIntentAccent;
}

export type IntentScope = 'auto' | 'local' | 'global';

const ALL_SERVICES_RE = /\b(all services|services in my area|show.*services|explore.*services)\b|সব\s*সার্ভিস/i;

export function isAllServicesQuery(query: string): boolean {
	return ALL_SERVICES_RE.test((query || '').trim());
}

interface IntentRule {
	slugs: string[];
	label: string;
	href: string;
	fallbackHref?: string;
	iconKey: NavbarIntentIcon;
	accent: NavbarIntentAccent;
	keywords: RegExp;
}

const INTENT_RULES: IntentRule[] = [
	{
		slugs: ['school-rides', 'rides'],
		label: 'School Rides',
		href: '/rides?category=school',
		iconKey: 'Car',
		accent: 'sky',
		keywords: /\b(school ride|kids ride|saferide|school bus)\b/i
	},
	{
		slugs: ['turbo-mart', 'grocery'],
		label: 'Turbo Mart',
		href: '/turbo-mart',
		fallbackHref: '/grocery',
		iconKey: 'Zap',
		accent: 'emerald',
		keywords: /\b(turbo\s*mart|turbo|15\s*min|instant\s*mart|quick\s*grocery)\b/i
	},
	{
		slugs: ['grocery', 'turbo-mart'],
		label: 'Order Grocery',
		href: '/grocery',
		fallbackHref: '/turbo-mart',
		iconKey: 'ShoppingBasket',
		accent: 'emerald',
		keywords:
			/\b(grocery|groceries|vegetables?|veggies?|fruits?|milk|eggs?|bread|meat|fish|cooking oil|supermarket|mart)\b|গ্রোসারি|বাজার|সবজি|ফল|দুধ|ডিম/i
	},
	{
		slugs: ['pharmacy'],
		label: 'Order Pharmacy',
		href: '/pharmacy',
		iconKey: 'HeartPulse',
		accent: 'teal',
		keywords: /\b(pharmacy|medicine|paracetamol|tablet|vitamin|syrup|insulin|bandage|prescription)\b|ওষুধ|ফার্মেসি/i
	},
	{
		slugs: ['telehealth-lab'],
		label: 'Doctor & Lab',
		href: '/vertical/telehealth',
		iconKey: 'HeartPulse',
		accent: 'teal',
		keywords: /\b(doctor|lab\s*test|blood\s*test|consultation|telehealth)\b|ডাক্তার/i
	},
	{
		slugs: ['rides'],
		label: 'Book Ride',
		href: '/rides',
		iconKey: 'Car',
		accent: 'sky',
		keywords: /\b(ride|taxi|cab|airport|car|driver|uber)\b|রাইড|ট্যাক্সি|গাড়ি|গাড়ি/i
	},
	{
		slugs: ['parcel'],
		label: 'Send Parcel',
		href: '/parcel',
		iconKey: 'Package',
		accent: 'indigo',
		keywords: /\b(parcel|courier|send\s*package|box|document\s*delivery)\b|পার্সেল|কুরিয়ার/i
	},
	{
		slugs: ['dine-in'],
		label: 'Book Table',
		href: '/dine-in',
		iconKey: 'Utensils',
		accent: 'amber',
		keywords: /\b(dine\s*in|book\s*table|table\s*booking|reservation)\b/i
	},
	{
		slugs: ['beauty-salon'],
		label: 'Book Salon',
		href: '/vertical/beauty',
		iconKey: 'Sparkles',
		accent: 'indigo',
		keywords: /\b(salon|beauty|haircut|spa|facial|manicure)\b/i
	},
	{
		slugs: ['laundry'],
		label: 'Order Laundry',
		href: '/vertical/laundry',
		iconKey: 'Clock',
		accent: 'sky',
		keywords: /\b(laundry|dry\s*clean|ironing)\b/i
	},
	{
		slugs: ['home-services'],
		label: 'Home Services',
		href: '/vertical/home',
		iconKey: 'Briefcase',
		accent: 'indigo',
		keywords: /\b(plumber|electrician|cleaning|repair|ac\s*service|handyman)\b/i
	},
	{
		slugs: ['flowers-events'],
		label: 'Flowers & Gifts',
		href: '/vertical/events',
		iconKey: 'Gift',
		accent: 'amber',
		keywords: /\b(flower|flowers|gift|bouquet|event|cake\s*gift)\b/i
	},
	{
		slugs: ['kazi-pay'],
		label: 'KAZI Pay',
		href: '/wallet',
		iconKey: 'Wallet',
		accent: 'emerald',
		keywords: /\b(wallet|kazi\s*pay|top\s*up|pay\s*bill)\b/i
	},
	{
		slugs: ['global-shopping'],
		label: 'Global Sourcing',
		href: '/global',
		fallbackHref: '/search?scope=global',
		iconKey: 'Globe',
		accent: 'indigo',
		keywords: /\b(source|sourcing|wholesale|import|supplier|amazon|alibaba|china|bulk|global|temu|shein)\b/i
	},
	{
		slugs: ['food', 'bakery-cafe'],
		label: 'Order Food',
		href: '/food',
		iconKey: 'UtensilsCrossed',
		accent: 'emerald',
		keywords:
			/\b(food|biryani|korma|burger|pizza|sushi|chicken|rice|curry|restaurant|dinner|lunch|breakfast|cafe|coffee|bakery|kebab|noodles|pasta|hungry|eat)\b|খাবার|বিরিয়ানি|বিরিয়ানি|বার্গার|কাচ্চি|রেস্টুরেন্ট/i
	}
];

function resolveSlugAndHref(rule: IntentRule, activeSlugs: Set<string>): { slug: string; href: string } | null {
	if (activeSlugs.size === 0) {
		return { slug: rule.slugs[0], href: rule.href };
	}
	for (let i = 0; i < rule.slugs.length; i++) {
		const candidate = rule.slugs[i];
		if (activeSlugs.has(candidate)) {
			const href = i === 0 ? rule.href : rule.fallbackHref || rule.href;
			return { slug: candidate, href };
		}
	}
	return null;
}

export function classifyHeroIntent(
	query: string,
	scope: IntentScope,
	hasPhoto: boolean,
	activeSlugs: Set<string>
): NavbarIntentCta | null {
	const q = (query || '').trim();
	if (isAllServicesQuery(q)) return null;

	// Explicit global scope or global photo sourcing
	if (scope === 'global') {
		const globalHref = activeSlugs.size === 0 || activeSlugs.has('global-shopping') ? '/global' : '/search?scope=global';
		return {
			slug: 'global-shopping',
			label: 'Global Sourcing',
			href: globalHref,
			iconKey: 'Globe',
			accent: 'indigo'
		};
	}

	if (q) {
		for (const rule of INTENT_RULES) {
			if (rule.keywords.test(q)) {
				const resolved = resolveSlugAndHref(rule, activeSlugs);
				if (resolved) {
					return {
						slug: resolved.slug,
						label: rule.label,
						href: resolved.href,
						iconKey: rule.iconKey,
						accent: rule.accent
					};
				}
				return null;
			}
		}
	}

	if (hasPhoto) {
		const globalHref = activeSlugs.size === 0 || activeSlugs.has('global-shopping') ? '/global' : '/search?scope=global';
		return {
			slug: 'global-shopping',
			label: 'Global Sourcing',
			href: globalHref,
			iconKey: 'Globe',
			accent: 'indigo'
		};
	}

	if (scope === 'local' && (activeSlugs.size === 0 || activeSlugs.has('food'))) {
		return {
			slug: 'food',
			label: 'Order Food',
			href: '/food',
			iconKey: 'UtensilsCrossed',
			accent: 'emerald'
		};
	}

	return null;
}

const BEHAVIOR_STORAGE_KEY = 'kazi_nav_behavior_slots_v1';
const PINNED_DEFAULT_SLUGS = new Set(['food', 'rides']);

export function mergeBehaviorSlots(
	current: NavbarIntentCta[],
	incoming: NavbarIntentCta | null,
	maxSlots = 2
): NavbarIntentCta[] {
	if (!incoming || PINNED_DEFAULT_SLUGS.has(incoming.slug)) return current;
	const withoutDup = current.filter((item) => item.slug !== incoming.slug);
	return [incoming, ...withoutDup].slice(0, maxSlots);
}

class NavbarIntentStore {
	services = $state<AreaServiceItem[]>([]);
	servicesLoaded = $state(false);
	serverUnreachable = $state(false);
	activeCta = $state<NavbarIntentCta | null>(null);
	behaviorNavItems = $state<NavbarIntentCta[]>([]);
	allServicesUnlocked = $state(false);
	navbarMode = $state<'ai_dynamic' | 'classic'>('ai_dynamic');

	private lastRegionKey = '';
	private inflightKey = '';

	constructor() {
		if (typeof localStorage !== 'undefined') {
			try {
				const raw = localStorage.getItem(BEHAVIOR_STORAGE_KEY);
				if (raw) {
					const parsed = JSON.parse(raw);
					if (Array.isArray(parsed)) {
						this.behaviorNavItems = parsed
							.filter((x) => x && typeof x.slug === 'string' && typeof x.href === 'string' && !PINNED_DEFAULT_SLUGS.has(x.slug))
							.slice(0, 2);
					}
				}
			} catch {
				// ignore malformed localStorage
			}
		}
	}

	private persistBehaviorSlots() {
		if (typeof localStorage === 'undefined') return;
		try {
			localStorage.setItem(BEHAVIOR_STORAGE_KEY, JSON.stringify(this.behaviorNavItems.slice(0, 2)));
		} catch {
			// ignore storage quota errors
		}
	}

	get activeSlugs(): Set<string> {
		return new Set(this.services.filter((s) => s.is_active !== false).map((s) => s.slug));
	}

	async loadRegionServices(cc: string, city: string, force = false): Promise<void> {
		const normCC = (cc || 'BD').toUpperCase();
		const normCity = (city || '').trim();
		const key = `${normCC}_${normCity}`;
		if (!force && (key === this.lastRegionKey || key === this.inflightKey)) return;
		this.inflightKey = key;
		try {
			const params = new URLSearchParams();
			if (normCC) params.set('country', normCC);
			if (normCity) params.set('city', normCity);
			const res = await api.get<AreaServiceItem[]>(`/services/items?${params.toString()}`);
			if (res.success && Array.isArray(res.data) && res.data.length > 0) {
				this.services = res.data;
				this.servicesLoaded = true;
				this.serverUnreachable = false;
				this.lastRegionKey = key;
			} else {
				this.serverUnreachable = true;
			}
		} catch {
			this.serverUnreachable = true;
		} finally {
			if (this.inflightKey === key) this.inflightKey = '';
		}
	}

	evaluateIntent(query: string, scope: IntentScope, hasPhoto = false) {
		if (isAllServicesQuery(query)) {
			this.allServicesUnlocked = true;
			return;
		}
		const detected = classifyHeroIntent(query, scope, hasPhoto, this.activeSlugs);
		if (detected) {
			this.activeCta = detected;
			const nextSlots = mergeBehaviorSlots(this.behaviorNavItems, detected, 2);
			if (nextSlots !== this.behaviorNavItems) {
				this.behaviorNavItems = nextSlots;
				this.persistBehaviorSlots();
			}
		} else if (!query.trim() && scope === 'auto' && !hasPhoto) {
			this.activeCta = null;
		}
	}

	removeBehaviorItem(slug: string) {
		this.behaviorNavItems = this.behaviorNavItems.filter((item) => item.slug !== slug);
		this.persistBehaviorSlots();
	}

	setExplicitCta(cta: NavbarIntentCta | null) {
		this.activeCta = cta;
	}

	unlockAllServices() {
		this.allServicesUnlocked = true;
	}

	setNavbarMode(mode: string) {
		this.navbarMode = mode === 'classic' ? 'classic' : 'ai_dynamic';
	}
}

export const navbarIntent = new NavbarIntentStore();
