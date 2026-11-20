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
			return bn ? 'সাইকেল' : 'Bicycle';
		case 'scooter':
			return bn ? 'স্কুটার' : 'Scooter';
		case 'ev_bike':
			return bn ? 'ইভি বাইক' : 'EV Bike';
		case 'car':
		case 'ev_car':
			return bn ? 'কার' : 'Car';
		case 'van':
			return bn ? 'ভ্যান' : 'Van';
		case 'truck':
			return bn ? 'ট্রাক' : 'Truck';
		default:
			return bn ? 'মোটরসাইকেল' : 'Motorcycle';
	}
}
