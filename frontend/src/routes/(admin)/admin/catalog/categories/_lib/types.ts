export interface CategoryItem {
  id: string;
  merchant_id: string;
  name: string;
  name_bn?: string;
  sort_order: number;
  is_active: boolean;
  products?: Array<{ id: string; name: string }>;
  merchant?: {
    id: string;
    business_name: string;
    slug?: string;
  };
}

export interface GlobalCategoryItem {
  id: string;
  name: string;
  name_bn?: string;
  slug: string;
  icon_url?: string;
  sort_order: number;
  is_active: boolean;
  store_count: number;
}

export interface StoreItem {
  id: string;
  business_name: string;
}

export type ActiveTab = "store" | "global";
