export type PhoneCondition = "NEW" | "USED";

export interface Mall {
  id: number;
  slug: string;
  name: string;
  city: string;
  address: string;
}

export interface Shop {
  id: number;
  mall_id: number;
  shop_name: string;
  floor: string;
  shop_number: string;
  phone_number: string;
  subscription_tier: string;
  is_verified: boolean;
  rating_avg: number;
  rating_count: number;
  logo_url?: string;
  cover_url?: string;
  description?: string;
  working_hours?: string;
  map_url?: string;
  mall_name?: string;
  mall_slug?: string;
  active_listings?: number;
}

export interface Phone {
  id: number;
  shop_id: number;
  mall_id: number;
  brand: string;
  model: string;
  model_canonical: string;
  storage_gb?: number | null;
  ram_gb?: number | null;
  condition: PhoneCondition;
  battery_health?: number | null;
  has_box_docs: boolean;
  imei_registered?: boolean | null;
  warranty_info?: string;
  color?: string;
  price_usd?: number | null;
  price_uzs?: number | null;
  status: string;
  is_vip: boolean;
  vip_until?: string | null;
  image_file_ids: string[];
  image_url?: string;
  posted_at: string;
  shop_name: string;
  shop_number: string;
  floor: string;
  mall_name: string;
  mall_slug: string;
  shop_phone: string;
  owner_tg_id: number;
  owner_tg_username: string;
  shop_logo_url?: string;
  shop_map_url?: string;
  shop_description?: string;
  shop_working_hours?: string;
}

export interface SearchResponse {
  items: Phone[];
  total: number;
  limit: number;
  offset: number;
}

export interface SearchFilters {
  q: string;
  mall: string;
  brand: string;
  model: string;
  storage: string;
  condition: string;
  min_price: string;
  max_price: string;
  min_battery: string;
  sort: "vip" | "newest" | "cheapest";
}
