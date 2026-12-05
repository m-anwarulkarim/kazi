/**
 * Built-in high-resolution fallback images for core KAZI services.
 * Any `image_url` set from the Admin Panel (/admin/services) automatically overrides these.
 * If neither a DB image_url nor a slug fallback exists, cards gracefully fall back to their Lucide icon.
 */
export const DEFAULT_SERVICE_IMAGES: Record<string, string> = {
	food: '/images/services/food.jpg',
	'turbo-mart': '/images/services/turbo-mart.jpg',
	pharmacy: '/images/services/pharmacy.jpg',
	'kazi-pay': '/images/services/kazi-pay.jpg',
	rides: '/images/services/rides.jpg',
	parcel: '/images/services/parcel.jpg'
};

/** Resolve the effective image URL for a service (admin DB image takes priority over built-in default). */
export function resolveServiceImage(slug?: string | null, imageUrl?: string | null): string {
	const custom = (imageUrl || '').trim();
	if (custom) return custom;
	const key = (slug || '').trim().toLowerCase();
	return DEFAULT_SERVICE_IMAGES[key] || '';
}
