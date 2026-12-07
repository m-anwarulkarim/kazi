export interface RestaurantNearby {
  id: string;
  business_name: string;
  slug: string;
  business_type?: string;
  description?: string;
  full_address?: string;
  rating_avg: number;
  rating_count: number;
  prep_time_avg?: number;
  distance_km: number;
  banner_url?: string;
  logo_url?: string;
  cover_image_url?: string;
  user_id?: string;
  phone?: string;
  location?: { lat: number; lng: number };
  city_id?: string;
  zone_id?: string;
  commission_rate?: number;
  is_verified?: boolean;
  is_featured?: boolean;
  is_open?: boolean;
  status?: string;
  created_at?: string;
}

export interface MenuItemAPI {
  id: string;
  merchant_id: string;
  category_id: string;
  name: string;
  name_bn?: string;
  description: string;
  description_bn?: string;
  price: number;
  compare_at_price?: number;
  image_urls?: string[];
  is_available: boolean;
}

export interface CategoryWithItems {
  id: string;
  name: string;
  products?: MenuItemAPI[];
}

export interface TrendingDish {
  id: string;
  restaurantId: string;
  restaurantName: string;
  name: string;
  description: string;
  basePrice: number;
  discountPrice: number;
  /** currency of the prices above (the store's own) */
  currency?: string;
  imageUrl: string;
  distanceKm?: number;
  prepTime?: number;
  merchantLat?: number;
  merchantLng?: number;
  merchantAddress?: string;
}

export interface AIRecommendation {
  restaurant_id: string;
  restaurant_name: string;
  slug?: string;
  logo_url?: string;
  cover_image_url?: string;
  rating_avg?: number;
  score: number;
  reason: string;
  reason_en?: string;
  reason_bn?: string;
  distance_km?: number;
  prep_time_avg?: number;
}

export interface AITrendingItem {
  menu_item_id: string;
  merchant_id?: string;
  name: string;
  restaurant_name: string;
  merchant_address?: string;
  prep_time_avg?: number;
  distance_km?: number;
  order_count: number;
  image_url?: string;
}

export interface ApiBanner {
  id: string;
  title: string;
  subtitle: string;
  image_url: string;
  link_url: string;
  coupon_code: string;
  position: string;
  bg_gradient: string;
  priority: number;
  is_active: boolean;
  click_count: number;
  view_count: number;
}

export interface ApiCuisineTag {
  id: string;
  parent_id?: string | null;
  name: string;
  name_bn: string;
  slug: string;
  icon_url: string;
  color_hex?: string;
  priority: number;
  is_active: boolean;
  children_count?: number;
  merchant_count?: number;
  children?: ApiCuisineTag[];
}

export interface GlobalProductItem {
  id: string;
  name: string;
  name_bn?: string;
  description?: string;
  price: number;
  global_price?: number;
  global_currency?: string;
  currency?: string;
  image_urls?: string[];
  shipping_category?: string;
  shelf_life_days?: number;
  shipping_weight_gram?: number;
  merchant_id: string;
  merchant_name: string;
  merchant_logo?: string;
  merchant_slug?: string;
  country_code?: string;
  estimated_days?: number;
  rating_avg?: number;
  rating_count?: number;
}

export interface ApiCampaign {
  id: string;
  code: string;
  title: string;
  title_bn?: string;
  description?: string;
  type?: string;
  value: number;
  max_discount?: number;
  min_order_amount?: number;
  max_uses_total?: number;
  max_uses_per_user: number;
  used_count: number;
  applicable_to?: string;
  starts_at: string;
  expires_at: string;
  is_active: boolean;
}

/** Sponsored merchant/search ad creative returned by the ad platform API. */
export interface SponsoredAd {
  id: string;
  merchant_id: string;
  merchant_name: string;
  merchant_slug: string;
  logo_url: string;
  banner_url: string;
  rating_avg: number;
  rating_count: number;
  name: string;
  type: string;
  bid_amount: number;
  headline?: string;
  body?: string;
  media_url?: string;
  cta_text?: string;
  cta_link?: string;
  placements?: string[];
  style_preset?: string;
}
