import { api } from '$lib/api';

const SESSION_KEY_STORAGE = 'kazi_personalization_sid';

export function getPersonalizationSessionKey(): string {
	if (typeof window === 'undefined') return '';
	let sid = localStorage.getItem(SESSION_KEY_STORAGE);
	if (!sid) {
		sid = 'ks_' + Math.random().toString(36).slice(2, 12) + Date.now().toString(36);
		localStorage.setItem(SESSION_KEY_STORAGE, sid);
	}
	return sid;
}

export type BehaviorEventType =
	| 'search'
	| 'cuisine_click'
	| 'view_restaurant'
	| 'view_item'
	| 'add_to_cart'
	| 'order';

export interface TrackBehaviorPayload {
	event_type: BehaviorEventType;
	query_text?: string;
	cuisine_tag?: string;
	merchant_id?: string;
	product_id?: string;
	lat?: number;
	lng?: number;
	area_name?: string;
}

export async function trackBehavior(payload: TrackBehaviorPayload): Promise<void> {
	if (typeof window === 'undefined') return;
	try {
		await api.post('/personalization/track', {
			session_key: getPersonalizationSessionKey(),
			...payload
		});
	} catch {
		// Non-blocking telemetry
	}
}
