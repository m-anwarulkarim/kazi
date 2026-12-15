export interface CategoryItem {
  id: string;
  merchant_id: string;
  parent_id?: string | null;
  name: string;
  name_bn?: string;
  slug?: string;
  icon_url?: string;
  sort_order: number;
  is_active: boolean;
  created_by_role?: string;
  is_locked_by_admin?: boolean;
  master_category_id?: string | null;
  allow_merchant_subcategories?: boolean;
  children?: CategoryItem[];
  products?: Array<{ id: string; name: string }>;
  merchant?: {
    id: string;
    business_name: string;
    slug?: string;
  };
}

export interface GlobalCategoryItem {
  id: string;
  parent_id?: string | null;
  name: string;
  name_bn?: string;
  slug: string;
  icon_url?: string;
  /** the API returns these too; they must be sent back unchanged on edit so nothing gets wiped */
  cover_url?: string;
  description?: string;
  description_bn?: string;
  color_hex?: string;
  is_featured?: boolean;
  vertical?: string;
  /** null/omitted = Global (visible in every country); set = scoped to one country. */
  country_id?: string | null;
  country_code?: string;
  vertical_id?: string | null;
  vertical_name?: string;
  service_id?: string | null;
  service_ids?: string[];
  service_name?: string;
  allow_merchant_subcategories?: boolean;
  is_locked_by_admin?: boolean;
  meta_title?: string;
  meta_description?: string;
  meta_keywords?: string[];
  filter_attributes?: string[];
  sort_order: number;
  is_active: boolean;
  store_count: number;
  children?: GlobalCategoryItem[];
}

export interface StoreItem {
  id: string;
  business_name: string;
  business_type?: string;
}

export type MerchantCategoryMode = "full_access" | "subcategories_only" | "read_only";
export type MerchantOverrideMode = "inherit" | MerchantCategoryMode;
export type AdminRootProtection = "lock_both" | "lock_delete_only" | "unlocked";

export interface CategoryGovernancePolicy {
  default_merchant_mode: MerchantCategoryMode;
  admin_root_protection?: AdminRootProtection;
  protect_admin_roots: boolean;
  allow_merchant_reorder: boolean;
  allow_merchant_icon_upload: boolean;
  country_id?: string | null;
  inherited_from_global?: boolean;
  reset_to_global?: boolean;
}

export interface CountryCategoryPolicySummary {
  country_id: string;
  country_code: string;
  country_name: string;
  default_merchant_mode: MerchantCategoryMode;
  admin_root_protection: AdminRootProtection;
}

export interface MerchantCategoryGovernanceItem {
  merchant_id: string;
  business_name: string;
  business_type: string;
  country_id?: string | null;
  country_code?: string;
  status: string;
  override_mode: MerchantOverrideMode;
  effective_mode: MerchantCategoryMode;
  effective_source?: "merchant_override" | "country" | "global";
  note: string;
  root_count: number;
  sub_count: number;
  locked_count: number;
  updated_at?: string;
}

export interface CategoryGovernanceOverview {
  policy: CategoryGovernancePolicy;
  global_policy?: CategoryGovernancePolicy;
  country_policies?: CountryCategoryPolicySummary[];
  merchants: MerchantCategoryGovernanceItem[];
}

export type ActiveTab = "store" | "global" | "governance";
