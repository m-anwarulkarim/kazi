/** Shapes shared by the homepage section components. */
export type HomeScope = 'local' | 'global' | 'collection';

export interface HomeSectionConfig {
	/** which part of the homepage a rail belongs to; missing = local */
	scope?: HomeScope;
	limit?: number;
	href?: string;
	business_type?: string;
	placement?: 'banner' | 'featured';
}

export interface HomeSection {
	id: string;
	key: string;
	type:
		| 'recommended'
		| 'services'
		| 'global_services'
		| 'ad_slot'
		| 'collection_teaser'
		| 'category_stores'
		| 'trending'
		| 'popular'
		| 'trust';
	title_en: string;
	title_bn: string;
	subtitle_en: string;
	subtitle_bn: string;
	sort_order: number;
	is_active: boolean;
	is_system: boolean;
	config: HomeSectionConfig;
	allowed_countries: string[];
	allowed_cities: string[];
}

export interface HomeStore {
	id: string;
	name: string;
	slug: string;
	logo_url: string;
	cover_url: string;
	rating_avg: number;
	rating_count: number;
	business_type: string;
	type_label_en: string;
	type_label_bn: string;
	distance_km: number | null;
	reason?: 'reorder' | 'your_type' | 'top_nearby';
}

const sec = (
	key: string,
	type: HomeSection['type'],
	order: number,
	titles: [string, string] = ['', ''],
	config: HomeSectionConfig = {},
	subtitles: [string, string] = ['', '']
): HomeSection => ({
	id: `default-${key}`,
	key,
	type,
	title_en: titles[0],
	title_bn: titles[1],
	subtitle_en: subtitles[0],
	subtitle_bn: subtitles[1],
	sort_order: order,
	is_active: true,
	is_system: true,
	config,
	allowed_countries: [],
	allowed_cities: []
});

export interface HomeProduct {
	id: string;
	name: string;
	name_bn: string;
	/** minor units, in `currency` */
	price: number;
	currency: string;
	image_urls: string[] | null;
	merchant_id: string;
	merchant_name: string;
	merchant_slug: string;
	business_type: string;
	rating_avg: number;
	rating_count: number;
	distance_km: number | null;
	is_global: boolean;
	is_local: boolean;
	/** optional ISO country code the product comes from */
	country_of_origin?: string;
	reason?: 'reorder' | 'top_pick';
}

/** The layout used until the server answers (or if it cannot be reached). Mirrors the server default. */
export const DEFAULT_HOME_SECTIONS: HomeSection[] = [
	// Local part: stores near the visitor
	sec('recommended', 'recommended', 10, ['Recommended for you', 'আপনার জন্য সাজেস্টেড'], { limit: 12 }, ['Stores picked from what you like and what is near you', 'আপনার পছন্দ ও কাছের স্টোর থেকে বাছাই']),
	sec('services', 'services', 20),
	sec('ad-home-1', 'ad_slot', 30, ['', ''], { placement: 'banner', limit: 3 }),
	sec('food-near-you', 'category_stores', 40, ['Food near you', 'আপনার কাছের খাবার'], { business_type: 'restaurant', limit: 12, href: '/food' }),
	sec('trending', 'trending', 50, ['Trending this week', 'এই সপ্তাহের ট্রেন্ডিং'], { limit: 12 }),
	sec('popular', 'popular', 60, ['All-time popular', 'সর্বকালের জনপ্রিয়'], { limit: 12 }),
	// Global part: worldwide products (stores already shown above are not repeated)
	sec('global-services', 'global_services', 70),
	sec('global-recommended', 'recommended', 80, ['Recommended worldwide', 'বিশ্বব্যাপী সাজেস্টেড'], { scope: 'global', limit: 12 }, ['Products that ship to you from beyond your area', 'আপনার এলাকার বাইরে থেকে যে প্রোডাক্ট আসে']),
	sec('global-food', 'category_stores', 90, ['Food from around the world', 'বিশ্বের খাবার'], { scope: 'global', business_type: 'restaurant', limit: 12, href: '/food?mode=global' }),
	sec('global-trending', 'trending', 100, ['Trending worldwide', 'বিশ্বব্যাপী ট্রেন্ডিং'], { scope: 'global', limit: 12 }),
	sec('global-popular', 'popular', 110, ['Worldwide favourites', 'বিশ্বব্যাপী জনপ্রিয়'], { scope: 'global', limit: 12 }),
	// Collection part: everything mixed
	sec('collection', 'collection_teaser', 120, ['Collection — every product in one place', 'কালেকশন — সব প্রোডাক্ট এক জায়গায়'], { href: '/food?mode=collection' }, ['Local stores and worldwide shipping together', 'লোকাল স্টোর ও গ্লোবাল শিপিং একসাথে']),
	sec('collection-recommended', 'recommended', 130, ['Picked for you', 'আপনার জন্য বাছাই'], { scope: 'collection', limit: 12 }),
	sec('collection-food', 'category_stores', 140, ['Food, everywhere', 'সব জায়গার খাবার'], { scope: 'collection', business_type: 'restaurant', limit: 12, href: '/food?mode=collection' }),
	sec('collection-trending', 'trending', 150, ['Trending in the collection', 'কালেকশনে ট্রেন্ডিং'], { scope: 'collection', limit: 12 }),
	sec('collection-popular', 'popular', 160, ['Collection favourites', 'কালেকশনের জনপ্রিয়'], { scope: 'collection', limit: 12 }),
	sec('ad-home-2', 'ad_slot', 170, ['', ''], { placement: 'featured', limit: 3 }),
	sec('trust', 'trust', 180)
];
