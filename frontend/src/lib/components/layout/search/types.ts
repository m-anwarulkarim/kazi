export interface RestaurantItem {
	id: string;
	business_name: string;
	name?: string; // compat
	slug?: string;
	rating_avg?: number;
	rating?: number; // compat
	distance_km?: number;
	prep_time_avg?: number;
	avg_prep_time?: number; // compat
	banner_url?: string;
	logo_url?: string;
}

export interface DishItem {
	id: string;
	restaurantId: string;
	restaurantName: string;
	name: string;
	description?: string;
	basePrice: number;
	discountPrice: number;
	/** currency of the prices above (the store's own) */
	currency?: string;
	imageUrl?: string;
}

// Shape returned by GET /restaurants/search/products & POST /restaurants/search/image
export interface ApiProductHit {
	id: string;
	name: string;
	name_bn?: string;
	description?: string;
	price: number;
	/** the store's own currency; shown to the viewer in their currency */
	currency?: string;
	merchant_id?: string;
	merchant_name?: string;
	distance_km?: number;
	is_available?: boolean;
	image_url?: string;
	image_urls?: string[];
}

// Shape returned by GET /restaurants/search
export interface ApiMerchantHit {
	id: string;
	business_name?: string;
	slug?: string;
	rating_avg?: number;
	rating_count?: number;
	logo_url?: string;
	cover_image_url?: string;
	distance_km?: number;
}

// Shape returned by GET /restaurants/search/trending
export interface TrendingDish {
	product_id: string;
	name: string;
	name_bn?: string;
	merchant_id: string;
	merchant_name: string;
	merchant_slug: string;
	image_url?: string;
	price: number;
	currency?: string;
	order_count: number;
}

export interface PopularMerchant {
	id: string;
	business_name: string;
	slug: string;
	logo_url?: string;
	cover_image_url?: string;
	rating_avg: number;
	rating_count: number;
	distance_km: number;
	order_count: number;
}
