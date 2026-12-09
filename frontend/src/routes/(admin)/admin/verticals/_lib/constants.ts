/**
 * Shared types and catalog option lists for the Admin SuperApp Service Verticals
 * control center (/admin/verticals).
 */

import { VERTICALS_CATALOG, VERTICAL_SLUGS } from '$lib/config/verticals-catalog';
import { country } from '$lib/stores/country.svelte';

/** Dynamic KYC / document input field configured per vertical and country. */
export interface DocField {
	id: string;
	label: string;
	label_bn: string;
	type: 'text' | 'number' | 'datetime' | 'file';
	required: boolean;
}

/** Country + vertical document requirement rule set. */
export interface DocRule {
	vertical: string;
	country: string;
	fields: DocField[];
}

/** Per-country feature visibility toggle for a SuperApp vertical. */
export interface VisibilityRule {
	id: string;
	vertical: string;
	country: string;
	enabled: boolean;
	note?: string;
}

/** Pharmacy prescription edit audit log entry. */
export interface RxAuditLog {
	id: string;
	order_id: string;
	edited_by_name: string;
	action_type: string;
	old_text: string;
	new_text: string;
	reason: string;
	created_at: string;
}

/** All core + service verticals eligible for country-level visibility rules. */
export const ALL_VISIBILITY_VERTICALS: Array<{ value: string; en: string; bn: string }> = [
	{ value: 'food', en: 'Food Delivery', bn: '' },
	{ value: 'grocery', en: 'Grocery / Mart', bn: '' },
	{ value: 'turbo_mart', en: 'Turbo Mart', bn: '' },
	{ value: 'pharmacy', en: 'Pharmacy', bn: '' },
	{ value: 'ride', en: 'Ride Sharing', bn: '' },
	{ value: 'parcel', en: 'Parcel Courier', bn: '' },
	...VERTICAL_SLUGS.map((slug) => ({
		value: slug,
		en: VERTICALS_CATALOG[slug].title,
		bn: VERTICALS_CATALOG[slug].titleBn
	}))
];

/** Verticals supported by the dynamic onboarding document builder. */
export const DOC_VERTICALS: Array<{ value: string; label: string }> = [
	{ value: 'restaurant', label: 'Restaurant / Food' },
	{ value: 'pharmacy', label: 'Pharmacy' },
	{ value: 'grocery', label: 'Grocery / Mart' },
	{ value: 'rider', label: 'Rider / Driver' },
	...VERTICAL_SLUGS.map((slug) => ({
		value: slug,
		label: VERTICALS_CATALOG[slug].title
	}))
];

/**
 * Country selector options for visibility and document requirement rules.
 * @deprecated static snapshot kept only as a cold-start fallback before
 * country.init() resolves — prefer getCountryOptions(), which reads the live
 * country list (so a newly-added country shows up here with zero code changes).
 */
export const COUNTRY_OPTIONS: Array<{ value: string; label: string }> = [
	{ value: 'ALL', label: 'ALL (Global Default)' },
	{ value: 'BD', label: 'BD (Bangladesh)' },
	{ value: 'GB', label: 'GB (United Kingdom)' },
	{ value: 'US', label: 'US (United States)' }
];

/** Live country selector options — every active country from the backend, not a hardcoded set. */
export function getCountryOptions(): Array<{ value: string; label: string }> {
	const live = country.countries.map((c) => ({ value: c.code, label: `${c.code} (${c.name})` }));
	return [{ value: 'ALL', label: 'ALL (Global Default)' }, ...(live.length ? live : COUNTRY_OPTIONS.slice(1))];
}
