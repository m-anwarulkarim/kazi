export type StoreStatus = "pending" | "active" | "suspended" | "closed";
export type StatusFilter = "ALL" | StoreStatus | "PENDING_SUSPENDED";

export interface AdminStoreItem {
  id: string;
  business_name: string;
  slug?: string;
  business_type: string;
  description?: string;
  phone?: string;
  email?: string;
  owner_name?: string;
  tax_id?: string;
  vat_rate_override?: number | null;
  full_address?: string;
  postcode?: string;
  latitude?: number;
  longitude?: number;
  zone_id?: string;
  zone?: { id: string; name: string };
  zone_name?: string;
  city_name?: string;
  commission_rate: number;
  prep_time_avg: number;
  rating_avg: number;
  rating_count: number;
  is_verified: boolean;
  is_featured: boolean;
  is_busy: boolean;
  status: StoreStatus;
  category_count: number;
  product_count: number;
  order_count: number;
  global_category_ids?: string[];
  /** every service this store offers (merchant_services), business_type's slug always included */
  service_ids?: string[];
  business_models?: string[];
  landmark?: string;
  cod_enabled?: boolean;
  cod_status?: string;
  drug_license_number?: string;
  logo_url?: string;
  cover_image_url?: string;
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
