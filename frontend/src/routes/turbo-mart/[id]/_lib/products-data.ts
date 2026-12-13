import type { ProductDiscountMode, ProductDiscountTier } from '$lib/utils/product-tiers';

export interface TurboProduct {
	id: string;
	name: string;
	nameBn: string;
	brand: string;
	category: string;
	categoryName: string;
	categoryNameBn: string;
	price: number;
	originalPrice: number;
	unit: string;
	unitBn: string;
	image: string;
	images?: string[];
	inStock: boolean;
	rating: number;
	isFeatured?: boolean;
	discountMode?: ProductDiscountMode;
	discountTiers?: ProductDiscountTier[];
	discountStartsAt?: string | null;
	discountEndsAt?: string | null;
}

export interface TurboCategory {
	key: string;
	name: string;
	nameBn: string;
	icon: string;
	color: string;
}

export const TURBO_CATEGORIES: TurboCategory[] = [
	{ key: 'all', name: 'All Products', nameBn: '', icon: 'zap', color: 'bg-emerald-500/10 text-emerald-600' },
	{ key: 'dairy', name: 'Dairy & Eggs', nameBn: '', icon: 'milk', color: 'bg-blue-500/10 text-blue-600' },
	{ key: 'produce', name: 'Fresh Produce', nameBn: '', icon: 'carrot', color: 'bg-green-500/10 text-green-600' },
	{ key: 'bakery', name: 'Bakery & Snacks', nameBn: '', icon: 'croissant', color: 'bg-amber-500/10 text-amber-600' },
	{ key: 'drinks', name: 'Beverages', nameBn: '', icon: 'cup-soda', color: 'bg-cyan-500/10 text-cyan-600' },
	{ key: 'snacks', name: 'Munchies', nameBn: '', icon: 'cookie', color: 'bg-orange-500/10 text-orange-600' },
	{ key: 'cooking', name: 'Cooking Essentials', nameBn: '', icon: 'cooking-pot', color: 'bg-yellow-500/10 text-yellow-700' },
	{ key: 'personal', name: 'Personal Care', nameBn: '', icon: 'bath', color: 'bg-pink-500/10 text-pink-600' },
	{ key: 'cleaning', name: 'Home Cleaning', nameBn: '', icon: 'spray-can', color: 'bg-purple-500/10 text-purple-600' },
	{ key: 'other', name: 'Others', nameBn: '', icon: 'shopping-bag', color: 'bg-slate-500/10 text-slate-600' }
];

/** @deprecated Banners now come only from real campaigns; kept empty for older imports. */
export const TURBO_BANNERS: Array<Record<string, string | number>> = [];

/** @deprecated Products are loaded from the nearest real store; kept empty for older imports. */
export const TURBO_PRODUCTS: TurboProduct[] = [];
