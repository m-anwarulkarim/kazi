import { api } from '$lib/api';

const STORAGE_KEY = 'kazi_ad_clicks_v1';
const TTL_MS = 24 * 60 * 60 * 1000;

interface StoredAdClick {
	click_id: string;
	campaign_id: string;
	merchant_id?: string;
	ts: number;
}

function readStoredClicks(): StoredAdClick[] {
	if (typeof window === 'undefined') return [];
	try {
		const raw = window.sessionStorage.getItem(STORAGE_KEY);
		if (!raw) return [];
		const parsed = JSON.parse(raw);
		if (!Array.isArray(parsed)) return [];
		const now = Date.now();
		return parsed.filter(
			(item): item is StoredAdClick =>
				item &&
				typeof item.click_id === 'string' &&
				typeof item.ts === 'number' &&
				now - item.ts <= TTL_MS
		);
	} catch {
		return [];
	}
}

export function storeAdClick(clickId: string, campaignId: string, merchantId?: string): void {
	if (typeof window === 'undefined' || !clickId) return;
	try {
		const existing = readStoredClicks().filter((c) => c.click_id !== clickId);
		existing.unshift({
			click_id: clickId,
			campaign_id: campaignId,
			merchant_id: merchantId || undefined,
			ts: Date.now()
		});
		window.sessionStorage.setItem(STORAGE_KEY, JSON.stringify(existing.slice(0, 20)));
	} catch {
		// ignore storage quota / privacy mode errors
	}
}

/**
 * Returns the most recent ad_click_id within 24h matching the given merchantId (or any click if merchantId omitted).
 */
export function getAdClickIdForMerchant(merchantId?: string | null): string | undefined {
	const clicks = readStoredClicks();
	if (clicks.length === 0) return undefined;
	if (merchantId) {
		const match = clicks.find((c) => c.merchant_id === merchantId);
		if (match) return match.click_id;
	}
	return clicks[0]?.click_id;
}

/**
 * Fires POST /ads/{id}/event for a click and persists the returned click_id in sessionStorage for 24h checkout attribution.
 */
export function trackAdClick(
	ad: { id: string; ad_set_id?: string; ad_id?: string; merchant_id?: string },
	placement: string
): void {
	api
		.post<{ click_id?: string }>(`/ads/${ad.id}/event`, {
			event_type: 'click',
			placement,
			ad_set_id: ad.ad_set_id,
			ad_id: ad.ad_id
		})
		.then((res) => {
			const clickId = (res?.data as { click_id?: string } | undefined)?.click_id;
			if (clickId) {
				storeAdClick(clickId, ad.id, ad.merchant_id);
			}
		})
		.catch(() => {});
}

/**
 * Svelte action: triggers `onVisible` once when at least 50% of the element enters the viewport.
 */
export function observeViewability(node: HTMLElement, onVisible: () => void) {
	let fired = false;
	const trigger = () => {
		if (fired) return;
		fired = true;
		onVisible();
	};

	if (typeof IntersectionObserver === 'undefined') {
		trigger();
		return {};
	}

	const observer = new IntersectionObserver(
		(entries) => {
			for (const entry of entries) {
				if (entry.isIntersecting && entry.intersectionRatio >= 0.5) {
					trigger();
					observer.disconnect();
					break;
				}
			}
		},
		{ threshold: 0.5 }
	);

	observer.observe(node);

	return {
		destroy() {
			observer.disconnect();
		}
	};
}
