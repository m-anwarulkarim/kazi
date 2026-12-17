/**
 * Shared, cached fetcher for GET /settings/public. Several independent, globally-mounted
 * consumers (chat-widget, pixel tracking, …) each used to call this endpoint on their own
 * mount, producing duplicate network round-trips on every page load. This caches the first
 * in-flight request and lets every caller await the same promise instead.
 */
import { api } from '$lib/api';

export type PublicSettings = Record<string, Record<string, unknown>>;

let cached: Promise<PublicSettings | null> | null = null;

export function getPublicSettings(force = false): Promise<PublicSettings | null> {
	if (force || !cached) {
		cached = api
			.get<PublicSettings>('/settings/public')
			.then((res) => (res.success && res.data ? res.data : null))
			.catch(() => null);
	}
	return cached;
}

export function invalidatePublicSettingsCache() {
	cached = null;
}
