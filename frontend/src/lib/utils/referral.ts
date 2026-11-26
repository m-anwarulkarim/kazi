/**
 * Shared helper for the deep-link referral capture flow: a visitor following a `?ref=CODE` link
 * gets the code validated and stashed here; any signup form on this site then auto-fills it
 * without the user ever typing an 8-character code by hand.
 */
const PENDING_KEY = 'kazi_pending_referral';
const MAX_AGE_MS = 30 * 24 * 60 * 60 * 1000; // 30 days — an old, unused invite link shouldn't
// silently attach itself to an unrelated future signup.

export interface PendingReferral {
	code: string;
	referrerName: string;
}

interface StoredPendingReferral extends PendingReferral {
	ts: number;
}

export function savePendingReferral(code: string, referrerName: string): void {
	if (typeof localStorage === 'undefined') return;
	const entry: StoredPendingReferral = { code, referrerName, ts: Date.now() };
	try {
		localStorage.setItem(PENDING_KEY, JSON.stringify(entry));
	} catch {
		// localStorage unavailable (private mode, quota) — deep-link capture just won't persist
	}
}

export function getPendingReferral(): PendingReferral | null {
	if (typeof localStorage === 'undefined') return null;
	try {
		const raw = localStorage.getItem(PENDING_KEY);
		if (!raw) return null;
		const entry = JSON.parse(raw) as StoredPendingReferral;
		if (!entry?.code || typeof entry.ts !== 'number') {
			localStorage.removeItem(PENDING_KEY);
			return null;
		}
		if (Date.now() - entry.ts > MAX_AGE_MS) {
			localStorage.removeItem(PENDING_KEY);
			return null;
		}
		return { code: entry.code, referrerName: entry.referrerName ?? '' };
	} catch {
		return null;
	}
}

export function clearPendingReferral(): void {
	if (typeof localStorage === 'undefined') return;
	try {
		localStorage.removeItem(PENDING_KEY);
	} catch {
		// ignore
	}
}
