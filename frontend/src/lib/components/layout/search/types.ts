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
	imageUrl?: string;
}

// Shape returned by GET /restaurants/search/products
export interface ApiProductHit {
	id: string;
	name: string;
	description?: string;
	price: number;
	merchant_id?: string;
	is_available?: boolean;
	image_urls?: string[];
}

// Shape returned by GET /restaurants/search
export interface ApiMerchantHit {
	id: string;
	business_name?: string;
	slug?: string;
	rating_avg?: number;
	banner_url?: string;
}
