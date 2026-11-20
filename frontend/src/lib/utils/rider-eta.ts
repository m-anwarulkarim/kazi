import { formatNumber, i18n } from '$lib/i18n/index.svelte.js';
import { calculateDistanceKm, formatDistanceLabel, getDeliveryEstimate } from './delivery-eta';

export interface RiderEta {
	distanceKm: number;
	minutes: number;
	distanceText: string;
	minutesText: string;
	stale: boolean;
}

const STALE_MS = 2 * 60 * 1000;

function valid(lat?: number | null, lng?: number | null): lat is number {
	return (
		typeof lat === 'number' &&
		typeof lng === 'number' &&
		Number.isFinite(lat) &&
		Number.isFinite(lng) &&
		(lat !== 0 || lng !== 0)
	);
}

/** Rider -> destination distance/ETA from real coordinates; null when any coordinate is unknown. */
export function getRiderEta(
	riderLat?: number | null,
	riderLng?: number | null,
	destLat?: number | null,
	destLng?: number | null,
	updatedAt?: string | null
): RiderEta | null {
	if (!valid(riderLat, riderLng) || !valid(destLat, destLng)) return null;
	const distanceKm = calculateDistanceKm(riderLat, riderLng as number, destLat, destLng as number);
	const minutes = getDeliveryEstimate({ distanceKm }).travelTimeMin;
	const ts = updatedAt ? Date.parse(updatedAt) : NaN;
	const stale = Number.isFinite(ts) ? Date.now() - ts > STALE_MS : false;
	return {
		distanceKm,
		minutes,
		distanceText: formatDistanceLabel(distanceKm),
		minutesText: i18n.isBangla ? `${formatNumber(minutes)} মি.` : `${minutes} min`,
		stale
	};
}
