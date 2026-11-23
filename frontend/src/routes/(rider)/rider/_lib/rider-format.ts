import { t } from '$lib/i18n/index.svelte.js';
import { Bike, Car } from "lucide-svelte";
import { getDeliveryEstimate } from "$lib/utils/delivery-eta";
import { i18n } from "$lib/i18n/index.svelte.js";

export function jobEta(km?: number | null) {
	if (typeof km !== 'number' || !Number.isFinite(km) || km < 0) return null;
	const est = getDeliveryEstimate({ distanceKm: km });
	return { dist: est.distanceText, mins: est.travelTimeMin };
}

export function vehicleLabel(v?: string): string {
	const bn = i18n.isBangla;
	switch ((v || '').toLowerCase()) {
		case 'bicycle':
			return t('bicycle');
		case 'scooter':
			return t('scooter');
		case 'ev_bike':
			return t('ev_bike');
		case 'car':
		case 'ev_car':
			return t('car');
		case 'van':
			return t('van');
		case 'truck':
			return t('truck');
		default:
			return t('motorcycle');
	}
}
