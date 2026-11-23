/**
 * Single, country-agnostic coordinate validator shared across every location
 * picker (merchant/rider onboarding, checkout, ride-hailing, dispatch,
 * working-zone). Previously five different files each had their own
 * `isInsideBangladesh()` — most genuinely restricted to a Bangladesh bounding
 * box, which blocked onboarding/orders/bookings for any other country.
 */
export function isValidCoordinate(lat: number | null | undefined, lng: number | null | undefined): boolean {
	return (
		typeof lat === 'number' &&
		typeof lng === 'number' &&
		Number.isFinite(lat) &&
		Number.isFinite(lng) &&
		lat >= -90 &&
		lat <= 90 &&
		lng >= -180 &&
		lng <= 180 &&
		!(lat === 0 && lng === 0)
	);
}
