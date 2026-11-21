import { formatNumber } from '$lib/i18n/index.svelte.js';
import { Percent, Tag, Gift, Truck } from 'lucide-svelte';

export type PromoType = 'percentage' | 'flat' | 'bogo' | 'free_delivery';

export interface Promotion {
	id: string;
	merchant_id: string;
	title: string;
	promo_type: PromoType;
	discount_value: number;
	min_order: number; // in paisa (divide by 100 for BDT)
	max_discount: number | null; // in paisa
	usage_limit: number | null;
	used_count: number;
	applies_to: string;
	starts_at: string;
	ends_at: string;
	is_active: boolean;
	created_at: string;
}

export interface PromoFormState {
	title: string;
	promo_type: PromoType;
	discount_value: number;
	min_order_bdt: number;
	max_discount_bdt: number | null;
	usage_limit: number | null;
	applies_to: string;
	starts_at: string;
	ends_at: string;
}

export const PROMO_TYPES: {
	key: PromoType;
	titleBn: string;
	titleEn: string;
	descBn: string;
	descEn: string;
	icon: any;
	accent: string;
	badgeBg: string;
	badgeText: string;
}[] = [
	{
		key: 'percentage',
		titleBn: 'শতাংশ ছাড় (%)',
		titleEn: 'Percentage Discount',
		descBn: 'অর্ডারের মোট মূল্যের ওপর নির্ধারিত শতাংশ ছাড় (যেমন ১৫% বা ২০%)',
		descEn: 'Discount a percentage off the order total',
		icon: Percent,
		accent: '#5B4DFF',
		badgeBg: 'bg-[#5B4DFF]/10',
		badgeText: 'text-[#5B4DFF]'
	},
	{
		key: 'flat',
		titleBn: 'ফ্ল্যাট ছাড় (৳)',
		titleEn: 'Flat Amount Off',
		descBn: 'একটি নির্দিষ্ট পরিমাণ টাকার সরাসরি ছাড় (যেমন ৳৫০ বা ৳১০০ ছাড়)',
		descEn: 'Fixed cash discount off the total bill',
		icon: Tag,
		accent: '#059669',
		badgeBg: 'bg-emerald-50',
		badgeText: 'text-emerald-700'
	},
	{
		key: 'bogo',
		titleBn: 'BOGO (১টি কিনলে ১টি ফ্রি)',
		titleEn: 'BOGO (Buy 1 Get 1)',
		descBn: 'গ্রাহক ১টি আইটেম কিনলে আরেকটি সমমূল্যের আইটেম ফ্রি পাবে',
		descEn: 'Customer buys one item and gets another one free',
		icon: Gift,
		accent: '#D97706',
		badgeBg: 'bg-amber-50',
		badgeText: 'text-amber-700'
	},
	{
		key: 'free_delivery',
		titleBn: 'ফ্রি হোম ডেলিভারি',
		titleEn: 'Free Delivery',
		descBn: 'গ্রাহকদের সম্পূর্ণ বিনামূল্যে হোম ডেলিভারি অফার করুন',
		descEn: 'Zero delivery fee for customer orders',
		icon: Truck,
		accent: '#0284C7',
		badgeBg: 'bg-sky-50',
		badgeText: 'text-sky-700'
	}
];

export function toLocalDatetimeInput(date: Date): string {
	const pad = (n: number) => String(n).padStart(2, '0');
	return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

export function defaultPromoForm(): PromoFormState {
	const now = new Date();
	const nextWeek = new Date(now.getTime() + 7 * 24 * 60 * 60 * 1000);
	return {
		title: '',
		promo_type: 'percentage',
		discount_value: 15,
		min_order_bdt: 250,
		max_discount_bdt: null,
		usage_limit: null,
		applies_to: 'all',
		starts_at: toLocalDatetimeInput(now),
		ends_at: toLocalDatetimeInput(nextWeek)
	};
}

export function formatTaka(paisa: number): string {
	return '৳' + formatNumber(Math.round(paisa / 100));
}

export function getPromoTypeConfig(type: string) {
	return PROMO_TYPES.find((t) => t.key === type) || PROMO_TYPES[0];
}

export function getDiscountBadgeText(type: PromoType, value: number, isBn: boolean): string {
	switch (type) {
		case 'percentage':
			return `${formatNumber(value)}% ${isBn ? 'ছাড়' : 'OFF'}`;
		case 'flat':
			return `৳${formatNumber(value)} ${isBn ? 'ছাড়' : 'OFF'}`;
		case 'bogo':
			return 'BOGO (1+1 FREE)';
		case 'free_delivery':
			return isBn ? 'ফ্রি ডেলিভারি' : 'FREE DELIVERY';
		default:
			return `${formatNumber(value)}% OFF`;
	}
}

export function getPromoStatus(promo: Promotion): 'active' | 'scheduled' | 'expired' | 'inactive' {
	if (!promo.is_active) return 'inactive';
	const now = new Date().getTime();
	const start = new Date(promo.starts_at).getTime();
	const end = new Date(promo.ends_at).getTime();
	if (now < start) return 'scheduled';
	if (now > end) return 'expired';
	return 'active';
}
