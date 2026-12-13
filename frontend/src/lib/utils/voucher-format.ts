import { country } from '$lib/stores/country.svelte';
import { formatCurrency } from '$lib/utils/formatters';
import { t } from '$lib/i18n/index.svelte.js';

export interface VoucherLike {
	type?: string | null;
	value?: number | null;
	max_discount?: number | null;
	min_order_amount?: number | null;
	expires_at?: string | null;
	vertical_slug?: string | null;
	vertical_name?: string | null;
	title?: string | null;
	reward_summary?: string | null;
}

/**
 * Formats a voucher's primary benefit badge strictly from its numeric type & value
 * using the active country's currency (`coupons.value` is stored in minor units for
 * fixed/free_delivery and basis points for percentage/cashback).
 * Never falls back to hardcoded "Tk" or "৳".
 */
export function formatVoucherBadge(v: VoucherLike): string {
	const type = (v.type || '').toLowerCase();
	const val = Number(v.value || 0);

	if (type === 'free_delivery') {
		return t('free_delivery') || 'Free Delivery';
	}
	if (type === 'percentage' || type === 'cashback') {
		const pct = val > 0 ? (val / 100).toFixed(val % 100 === 0 ? 0 : 1) : '0';
		return type === 'cashback' ? `${pct}% CASHBACK` : `${pct}% OFF`;
	}
	if (type === 'bogo') {
		return 'Buy 1 Get 1';
	}
	if (val > 0) {
		return `${formatCurrency(val, country.current, { isMinorUnits: true })} OFF`;
	}
	return 'Special Offer';
}

/**
 * Formats a concise human-readable benefit line (including max discount cap when present).
 */
export function formatVoucherBenefit(v: VoucherLike): string {
	const type = (v.type || '').toLowerCase();
	const val = Number(v.value || 0);

	if (type === 'free_delivery') {
		return t('free_delivery') || 'Free Delivery';
	}
	if (type === 'percentage' || type === 'cashback') {
		const pct = val > 0 ? (val / 100).toFixed(val % 100 === 0 ? 0 : 1) : '0';
		const suffix = type === 'cashback' ? 'cashback' : 'off';
		if (v.max_discount && v.max_discount > 0) {
			return `${pct}% ${suffix}, up to ${formatCurrency(v.max_discount, country.current, { isMinorUnits: true })}`;
		}
		return `${pct}% ${suffix}`;
	}
	if (val > 0) {
		return `${formatCurrency(val, country.current, { isMinorUnits: true })} off`;
	}
	// Strip any legacy "Tk " prefix from old reward_summary strings if no numeric value exists.
	const raw = (v.reward_summary || v.title || '').trim();
	if (raw && !raw.includes('Tk ') && !raw.includes('৳')) return raw;
	return t('ui_reward_claimed') || 'Mystery Box Reward';
}

/**
 * Formats the minimum spend condition in the active country's currency (minor units).
 */
export function formatMinSpend(minOrderMinor?: number | null): string {
	if (!minOrderMinor || minOrderMinor <= 0) return '';
	return `Min. spend ${formatCurrency(minOrderMinor, country.current, { isMinorUnits: true })}`;
}

/**
 * Formats a short expiry label like "Expires Dec 15".
 */
export function formatExpiryShort(iso?: string | null): string {
	if (!iso) return '';
	const d = new Date(iso);
	if (Number.isNaN(d.getTime())) return '';
	try {
		const sameYear = d.getFullYear() === new Date().getFullYear();
		const fmt = new Intl.DateTimeFormat('en-US', {
			month: 'short',
			day: 'numeric',
			...(sameYear ? {} : { year: 'numeric' }),
			timeZone: country.current.timezone || 'UTC'
		});
		return `Expires ${fmt.format(d)}`;
	} catch {
		return '';
	}
}

/**
 * Computes estimated savings (in minor units) for a voucher against a cart subtotal (in minor units).
 */
export function estimateVoucherSavingsMinor(
	v: VoucherLike,
	subtotalMinor: number,
	deliveryFeeMinor = 0
): number {
	const type = (v.type || '').toLowerCase();
	const val = Number(v.value || 0);
	if (subtotalMinor <= 0) return 0;

	if (type === 'free_delivery') {
		return deliveryFeeMinor > 0 ? deliveryFeeMinor : val;
	}
	if (type === 'percentage' || type === 'cashback') {
		let disc = Math.floor((subtotalMinor * val) / 10000);
		if (v.max_discount && v.max_discount > 0 && disc > v.max_discount) {
			disc = v.max_discount;
		}
		return Math.min(disc, subtotalMinor);
	}
	return Math.min(val, subtotalMinor);
}

/**
 * Maps a voucher's vertical_slug to the best eligible storefront discovery route.
 */
export function eligibleStoresRoute(verticalSlug?: string | null): string {
	const slug = (verticalSlug || '').toLowerCase().trim();
	if (!slug || slug === 'food' || slug === 'food_delivery' || slug === 'restaurant') {
		return '/food';
	}
	if (slug === 'grocery' || slug === 'grocery_retail' || slug === 'supermarket' || slug === 'turbo_mart') {
		return '/grocery';
	}
	if (slug === 'pharmacy' || slug === 'pharmacy_health') {
		return '/pharmacy';
	}
	if (slug === 'retail' || slug === 'fashion' || slug === 'electronics') {
		return '/retail';
	}
	return `/vertical/${encodeURIComponent(slug)}`;
}

/**
 * Returns a clean human label for a voucher's vertical scope.
 */
export function formatVerticalScope(verticalSlug?: string | null, verticalName?: string | null): string {
	if (verticalName && verticalName.trim()) return `Valid on ${verticalName.trim()}`;
	const slug = (verticalSlug || '').toLowerCase().trim();
	if (!slug) return 'All Stores';
	if (slug === 'food' || slug === 'food_delivery') return 'Valid on Food';
	if (slug === 'grocery' || slug === 'grocery_retail') return 'Valid on Grocery';
	if (slug === 'pharmacy' || slug === 'pharmacy_health') return 'Valid on Pharmacy';
	if (slug === 'retail') return 'Valid on Retail';
	return `Valid on ${slug.replace(/_/g, ' ')}`;
}
