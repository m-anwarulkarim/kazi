import { mediaUrl } from './media-url';

export const RIDER_HERO_BANNER = '/images/riders/rider-hero-banner.jpg';

const RIDER_AVATARS = [
	'/images/riders/rider-avatar-1.jpg',
	'/images/riders/rider-avatar-2.jpg',
	'/images/riders/rider-avatar-3.jpg'
] as const;

export interface VerticalBrandAssets {
	banner: string;
	logo: string;
}

const VERTICAL_ASSETS: Record<string, VerticalBrandAssets> = {
	restaurant: {
		banner: '/images/merchants/restaurant-banner.jpg',
		logo: '/images/merchants/restaurant-logo.jpg'
	},
	bento: {
		banner: '/images/merchants/bento-banner.jpg',
		logo: '/images/merchants/bento-logo.jpg'
	},
	cloud_kitchen: {
		banner: '/images/merchants/cloud-kitchen-banner.jpg',
		logo: '/images/merchants/cloud-kitchen-logo.jpg'
	},
	bakery: {
		banner: '/images/merchants/bakery-banner.jpg',
		logo: '/images/merchants/bakery-logo.jpg'
	},
	grocery: {
		banner: '/images/merchants/grocery-banner.jpg',
		logo: '/images/merchants/grocery-logo.jpg'
	},
	pharmacy: {
		banner: '/images/merchants/pharmacy-banner.jpg',
		logo: '/images/merchants/pharmacy-logo.jpg'
	},
	convenience_store: {
		banner: '/images/merchants/convenience-banner.jpg',
		logo: '/images/merchants/convenience-logo.jpg'
	},
	retail: {
		banner: '/images/merchants/retail-banner.jpg',
		logo: '/images/merchants/retail-logo.jpg'
	}
};

/** Returns true when a stored image URL is empty, a synthetic data-URI placeholder, or a known broken/placeholder host. */
export function isMissingOrPlaceholderImage(url: string | null | undefined): boolean {
	if (typeof url !== 'string' || !url) return true;
	const trimmed = url.trim();
	if (!trimmed) return true;
	const lower = trimmed.toLowerCase();
	if (
		lower.startsWith('data:image/svg') ||
		lower.includes('via.placeholder.com') ||
		lower.includes('placehold.co') ||
		lower.includes('placeholder.com') ||
		lower.includes('example.com') ||
		lower.includes('picsum.photos') ||
		lower.includes('unsplash.com')
	) {
		return true;
	}
	return false;
}

function resolveVerticalKey(businessType?: string | null, slugOrName?: string | null): keyof typeof VERTICAL_ASSETS {
	const name = (slugOrName || '').toLowerCase();
	if (name.includes('bento')) return 'bento';

	const bt = (businessType || '').toLowerCase().replace(/[\s-]+/g, '_');
	if (bt.includes('cloud_kitchen')) return 'cloud_kitchen';
	if (bt.includes('pharmacy') || bt.includes('medicine') || bt.includes('health')) return 'pharmacy';
	if (bt.includes('bakery') || bt.includes('cafe') || bt.includes('coffee') || bt.includes('dessert') || bt.includes('sweet')) {
		return 'bakery';
	}
	if (bt.includes('convenience') || bt.includes('corner_shop')) return 'convenience_store';
	if (
		bt.includes('grocery') ||
		bt.includes('super') ||
		bt.includes('mart') ||
		bt.includes('fresh') ||
		bt.includes('meat') ||
		bt.includes('trolley') ||
		name.includes('trolley')
	) {
		return 'grocery';
	}
	if (
		bt.includes('fashion') ||
		bt.includes('electronics') ||
		bt.includes('retail') ||
		bt.includes('shop') ||
		bt.includes('apparel') ||
		bt.includes('lifestyle') ||
		bt.includes('pet') ||
		bt.includes('flower')
	) {
		return 'retail';
	}
	return 'restaurant';
}

/** Resolves a merchant's uploaded cover image across all legacy/current API keys (`cover_image_url`, `banner_url`, `cover_image`) via `mediaUrl`. */
export function resolveMerchantCoverUrl(
	store: { cover_image_url?: string | null; banner_url?: string | null; cover_image?: string | null } | null | undefined
): string {
	if (!store) return '';
	const raw = store.cover_image_url || store.banner_url || store.cover_image || '';
	return isMissingOrPlaceholderImage(raw) ? '' : mediaUrl(raw);
}

/** Resolves a merchant's uploaded logo across all legacy/current API keys (`logo_url`, `logo`) via `mediaUrl`. */
export function resolveMerchantLogoUrl(
	store: { logo_url?: string | null; logo?: string | null } | null | undefined
): string {
	if (!store) return '';
	const raw = store.logo_url || store.logo || '';
	return isMissingOrPlaceholderImage(raw) ? '' : mediaUrl(raw);
}

/** Returns the merchant's uploaded cover/banner URL, or a crisp vertical-matched studio banner when missing/placeholder. */
export function merchantBannerUrl(
	coverUrl: string | null | undefined,
	businessType?: string | null,
	slugOrName?: string | null
): string {
	if (!isMissingOrPlaceholderImage(coverUrl)) {
		return mediaUrl(coverUrl);
	}
	return VERTICAL_ASSETS[resolveVerticalKey(businessType, slugOrName)].banner;
}

/** Returns the merchant's uploaded logo URL, or a crisp vertical-matched studio logo when missing/placeholder. */
export function merchantLogoUrl(
	logoUrl: string | null | undefined,
	businessType?: string | null,
	slugOrName?: string | null
): string {
	if (!isMissingOrPlaceholderImage(logoUrl)) {
		return mediaUrl(logoUrl);
	}
	return VERTICAL_ASSETS[resolveVerticalKey(businessType, slugOrName)].logo;
}

/** Returns the rider's uploaded avatar URL, or a deterministic professional rider avatar fallback. */
export function riderAvatarUrl(avatarUrl: string | null | undefined, seed?: string | null): string {
	if (!isMissingOrPlaceholderImage(avatarUrl)) {
		return mediaUrl(avatarUrl);
	}
	let hash = 0;
	const s = seed || 'kazi-rider';
	for (let i = 0; i < s.length; i++) {
		hash = (hash * 31 + s.charCodeAt(i)) | 0;
	}
	return RIDER_AVATARS[Math.abs(hash) % RIDER_AVATARS.length];
}
