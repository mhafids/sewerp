export interface KalogOption {
  code: string;
  label: string;
}

export interface KalogOptions {
  products: KalogOption[];
  origins: KalogOption[];
  destinations: KalogOption[];
  default_product: string;
  default_origin: string;
  disclaimer: string;
}

export interface KalogRateRequest {
  product_code?: string;
  origin_code?: string;
  destination_code: string;
  weight_kg: number;
}

export interface KalogRate {
  price: number;
  courier_id?: string;
  service_id?: string;
  courier_code: string;
  service_code: string;
  courier_name: string;
  service_name: string;
  product_code: string;
  product_label: string;
  origin_code: string;
  origin_label: string;
  destination_code: string;
  destination_label: string;
  weight_kg: number;
  disclaimer: string;
}
