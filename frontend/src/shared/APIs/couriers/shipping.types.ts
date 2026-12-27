import type { BiteshipTracking } from './biteship.types';

export interface ShippingRateRequest {
  weight_grams: number;
  length_cm?: number;
  width_cm?: number;
  height_cm?: number;
  item_value?: number;
  destination_postal_code?: number;
  destination_area_id?: string;
  destination_latitude?: number;
  destination_longitude?: number;
  kalog_destination_code?: string;
  kalog_product_code?: string;
  kalog_origin_code?: string;
  service_ids?: string[];
}

export interface ShippingRateItem {
  provider: 'biteship' | 'kalog' | string;
  provider_label: string;
  quote_id?: string;
  courier_id?: string;
  service_id?: string;
  courier_code: string;
  service_code: string;
  courier_name: string;
  service_name: string;
  description?: string;
  duration?: string;
  price: number;
  service_type?: string;
  product_code?: string;
  product_label?: string;
  weight_kg?: number;
  disclaimer?: string;
}

export interface ShippingRateProviderError {
  provider: 'biteship' | 'kalog' | string;
  provider_label: string;
  message: string;
}

export interface ShippingRatesResponse {
  items: ShippingRateItem[];
  provider_errors: ShippingRateProviderError[];
}

export interface ShippingTrackingRequest {
  tracking_number: string;
  courier_id?: string;
}

export type ShippingTracking = BiteshipTracking;
