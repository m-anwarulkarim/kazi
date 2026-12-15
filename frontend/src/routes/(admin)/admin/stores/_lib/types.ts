export type StoreStatus = "pending" | "active" | "suspended" | "closed";
export type StatusFilter = "ALL" | StoreStatus | "PENDING_SUSPENDED";

export interface AdminStoreItem {
  id: string;
  user_id?: string;
  business_name: string;
  slug?: string;
  brand_id?: string | null;
  brand_name?: string | null;
  business_type: string;
  description?: string;
  phone?: string;
  email?: string;
  owner_name?: string;
  owner_role?: string;
  owner_phone?: string;
  owner_email?: string;
  tax_id?: string;
  vat_rate_override?: number | null;
  full_address?: string;
  postcode?: string;
  latitude?: number;
  longitude?: number;
  country_id?: string | null;
  currency?: string;
  zone_id?: string;
  service_zone_ids?: string[];
  zone?: { id: string; name: string };
  zone_name?: string;
  city_name?: string;
  commission_rate: number;
  prep_time_avg: number;
  free_delivery_radius?: number;
  free_delivery_min_order?: number;
  extra_per_mile_charge?: number;
  max_delivery_radius?: number | null;
  bank_account?: Record<string, unknown> | null;
  rating_avg: number;
  rating_count: number;
  is_verified: boolean;
  is_featured: boolean;
  is_busy: boolean;
  status: StoreStatus;
  category_count: number;
  product_count: number;
  order_count: number;
  completed_orders?: number;
  acceptance_rate?: number;
  cancellation_rate?: number;
  paused_until?: string | null;
  global_category_ids?: string[];
  /** every service this store offers (merchant_services), business_type's slug always included */
  service_ids?: string[];
  primary_service_ids?: string[];
  business_models?: string[];
  landmark?: string;
  cod_enabled?: boolean;
  cod_status?: string;
  dine_in_enabled?: boolean;
  delivery_enabled?: boolean;
  pickup_enabled?: boolean;
  drug_license_number?: string;
  logo_url?: string;
  cover_image_url?: string;
  meta_title?: string | null;
  meta_description?: string | null;
  meta_keywords?: string[];
}

export interface ServiceOption {
  slug: string;
  label: string;
}

export interface CountryOption {
  id: string;
  code: string;
  name: string;
  currency_symbol?: string;
  currency_code?: string;
  distance_unit?: string;
  minor_units_per_major?: number;
}

export interface ZoneOption {
  id: string;
  name: string;
  city_name?: string;
}

export interface GlobalCategoryOption {
  id: string;
  name: string;
  name_bn?: string;
  slug?: string;
  vertical?: string;
  vertical_name?: string;
  service_name?: string;
}

export interface BusinessTypeMeta {
  value: string;
  label: string;
  badgeClass: string;
  avatarClass: string;
}

export interface ZoneFilterOption {
  value: string;
  label: string;
  id?: string;
  name: string;
}
