const FOOD_VERTICALS = new Set([
	'food',
	'food_delivery',
	'restaurant',
	'restaurants',
	'dine-in',
	'dine_in',
	'bakery-cafe',
	'bakery_cafe',
	'cloud_kitchen',
	'cafe',
	'bakery'
]);

/**
 * Canonical frontend mirror of Go's `IsFoodRestaurantVertical`.
 * Returns true when a merchant vertical or service slug represents a cooked-food restaurant.
 */
export function isFoodVertical(vertical?: string | null, serviceSlug?: string | null): boolean {
	const v = (vertical || '').trim().toLowerCase();
	const s = (serviceSlug || '').trim().toLowerCase();
	return (v !== '' && FOOD_VERTICALS.has(v)) || (s !== '' && FOOD_VERTICALS.has(s));
}
