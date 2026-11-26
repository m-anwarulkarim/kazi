import { formatNumber, i18n, t} from '$lib/i18n/index.svelte.js';
import { country } from '$lib/stores/country.svelte';

export interface DeliveryEstimate {
	distanceKm: number;
	prepTimeMin: number;
	travelTimeMin: number;
	minMinutes: number;
	maxMinutes: number;
	distanceText: string;
	etaText: string;
	etaShortText: string;
	isFar: boolean;
}

/**
 * Haversine distance between two WGS84 coordinates in kilometers.
 */
export function calculateDistanceKm(
	lat1: number,
	lng1: number,
	lat2: number,
	lng2: number
): number {
	const R = 6371;
	const toRad = (deg: number) => (deg * Math.PI) / 180;
	const dLat = toRad(lat2 - lat1);
	const dLng = toRad(lng2 - lng1);
	const a =
		Math.sin(dLat / 2) * Math.sin(dLat / 2) +
		Math.cos(toRad(lat1)) *
			Math.cos(toRad(lat2)) *
			Math.sin(dLng / 2) *
			Math.sin(dLng / 2);
	const c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
	return Math.round(R * c * 10) / 10;
}

export function formatDistanceLabel(distanceKm: number): string {
	const isBn = i18n.isBangla;
	if (!Number.isFinite(distanceKm) || distanceKm < 0) {
		return t('distance_na');
	}
	if (country.distanceUnit === 'mi') {
		const miles = distanceKm * 0.621371;
		if (miles < 0.1) {
			const yards = Math.max(50, Math.round((miles * 1760) / 10) * 10);
			return isBn ? `${formatNumber(yards)} গজ` : `${yards} yd`;
		}
		const roundedMi = miles >= 10 ? Math.round(miles) : Math.round(miles * 10) / 10;
		return isBn ? `${formatNumber(roundedMi)} মাইল` : `${roundedMi} mi`;
	}
	if (distanceKm < 1) {
		const meters = Math.max(100, Math.round((distanceKm * 1000) / 50) * 50);
		return isBn ? `${formatNumber(meters)} মি.` : `${meters} m`;
	}
	const rounded = distanceKm >= 10 ? Math.round(distanceKm) : Math.round(distanceKm * 10) / 10;
	return isBn ? `${formatNumber(rounded)} কিমি` : `${rounded} km`;
}

export function formatEtaLabel(minMinutes: number, maxMinutes: number, short = false): string {
	const isBn = i18n.isBangla;
	if (minMinutes >= 120) {
		const hours = Math.floor(minMinutes / 60);
		const remMins = minMinutes % 60;
		if (remMins === 0) {
			return isBn ? `${formatNumber(hours)} ঘণ্টা` : `${hours} hr`;
		}
		return isBn
			? `${formatNumber(hours)} ঘ. ${formatNumber(remMins)} মি.`
			: `${hours}h ${remMins}m`;
	}
	if (short) {
		return isBn
			? `${formatNumber(minMinutes)}-${formatNumber(maxMinutes)} মি.`
			: `${minMinutes}-${maxMinutes} min`;
	}
	return isBn
		? `${formatNumber(minMinutes)}-${formatNumber(maxMinutes)} মিনিট`
		: `${minMinutes}-${maxMinutes} mins`;
}

export function getDeliveryEstimate(params: {
	distanceKm?: number | null;
	merchantLat?: number | null;
	merchantLng?: number | null;
	userLat?: number | null;
	userLng?: number | null;
	prepTimeMin?: number | null;
}): DeliveryEstimate {
	let dist: number;
	let hasExactDistance = true;
	if (typeof params.distanceKm === 'number' && Number.isFinite(params.distanceKm) && params.distanceKm >= 0) {
		dist = Math.round(params.distanceKm * 10) / 10;
	} else if (
		typeof params.merchantLat === 'number' &&
		typeof params.merchantLng === 'number' &&
		typeof params.userLat === 'number' &&
		typeof params.userLng === 'number' &&
		(params.merchantLat !== 0 || params.merchantLng !== 0) &&
		(params.userLat !== 0 || params.userLng !== 0)
	) {
		dist = calculateDistanceKm(params.userLat, params.userLng, params.merchantLat, params.merchantLng);
	} else {
		dist = 0;
		hasExactDistance = false;
	}

	const prep =
		typeof params.prepTimeMin === 'number' && params.prepTimeMin > 0
			? Math.round(params.prepTimeMin)
			: 20;

	// City bike delivery speed ~18-20 km/h (~3.2 min/km), inter-city ~45 km/h (~1.33 min/km)
	const travelTimeMin = hasExactDistance
		? (dist <= 25
			? Math.max(5, Math.round(dist * 3.2))
			: Math.round(25 * 3.2 + (dist - 25) * 1.35))
		: 10;

	const minMinutes = prep + travelTimeMin;
	const maxMinutes = minMinutes + (hasExactDistance && dist > 25 ? 15 : 8);

	return {
		distanceKm: hasExactDistance ? dist : -1,
		prepTimeMin: prep,
		travelTimeMin,
		minMinutes,
		maxMinutes,
		distanceText: hasExactDistance ? formatDistanceLabel(dist) : (t('distance_na')),
		etaText: formatEtaLabel(minMinutes, maxMinutes, false),
		etaShortText: formatEtaLabel(minMinutes, maxMinutes, true),
		isFar: hasExactDistance && dist > 25
	};
}
