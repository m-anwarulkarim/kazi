import { api } from '$lib/api';

/** A real, admin-managed place (active city or zone) usable as a location preset. */
export interface AreaPreset {
	en: string;
	bn: string;
	lat: number;
	lng: number;
	aliases: string[];
	type: string;
	city: string;
}

interface ServiceAreaRow {
	id: string;
	name: string;
	city_name: string;
	type: string;
	lat: number;
	lng: number;
}

/**
 * Presets come from the zones/cities the admin manages (GET /restaurants/service-areas) instead of
 * a list baked into the frontend. Mutated in place so components that iterate it stay reactive.
 */
export const AREA_PRESETS: AreaPreset[] = $state([]);

let inflight: Promise<void> | null = null;
let loaded = false;

export function loadAreaPresets(force = false): Promise<void> {
	if (loaded && !force) return Promise.resolve();
	if (inflight) return inflight;
	inflight = api
		.get<ServiceAreaRow[]>('/restaurants/service-areas')
		.then((res) => {
			if (!res.success || !Array.isArray(res.data)) return;
			const next: AreaPreset[] = res.data
				.filter((r) => Number.isFinite(r.lat) && Number.isFinite(r.lng))
				.map((r) => {
					const label = r.type === 'city' ? r.name : `${r.name}, ${r.city_name}`;
					return {
						en: label,
						bn: label,
						lat: r.lat,
						lng: r.lng,
						aliases: [r.name.toLowerCase(), r.city_name.toLowerCase()],
						type: r.type,
						city: r.city_name
					};
				});
			AREA_PRESETS.splice(0, AREA_PRESETS.length, ...next);
			loaded = true;
		})
		.catch(() => {})
		.finally(() => {
			inflight = null;
		});
	return inflight;
}
