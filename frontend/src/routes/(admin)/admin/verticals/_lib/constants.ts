/**
 * Shared types and catalog option lists for the Admin SuperApp Service Verticals
 * control center (/admin/verticals).
 */

import { VERTICALS_CATALOG, VERTICAL_SLUGS } from '$lib/config/verticals-catalog';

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
	{ value: 'food', en: 'Food Delivery', bn: 'ফুড ডেলিভারি' },
	{ value: 'grocery', en: 'Grocery / Mart', bn: 'গ্রোসারি / মার্ট' },
	{ value: 'turbo_mart', en: 'Turbo Mart', bn: 'টার্বো মার্ট' },
	{ value: 'pharmacy', en: 'Pharmacy', bn: 'ফার্মেসি' },
	{ value: 'ride', en: 'Ride Sharing', bn: 'রাইড শেয়ারিং' },
	{ value: 'parcel', en: 'Parcel Courier', bn: 'পার্সেল কুরিয়ার' },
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

/** Country selector options for visibility and document requirement rules. */
export const COUNTRY_OPTIONS: Array<{ value: string; label: string }> = [
	{ value: 'ALL', label: 'ALL (Global Default)' },
	{ value: 'BD', label: 'BD (Bangladesh)' },
	{ value: 'GB', label: 'GB (United Kingdom)' },
	{ value: 'US', label: 'US (United States)' },
	{ value: 'AE', label: 'AE (UAE)' },
	{ value: 'SA', label: 'SA (Saudi Arabia)' },
	{ value: 'MY', label: 'MY (Malaysia)' },
	{ value: 'SG', label: 'SG (Singapore)' },
	{ value: 'IN', label: 'IN (India)' }
];
