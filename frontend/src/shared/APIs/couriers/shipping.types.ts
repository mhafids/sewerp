import type { BiteshipTracking } from './biteship.types';

export interface ShippingRateRequest {
  weight_grams: number;
  length_cm?: number | undefined;
  width_cm?: number | undefined;
  height_cm?: number | undefined;
  item_value?: number | undefined;
  destination_postal_code?: number | undefined;
  destination_area_id?: string | undefined;
  destination_latitude?: number | undefined;
  destination_longitude?: number | undefined;
  kalog_destination_code?: string | undefined;
  kalog_product_code?: string | undefined;
  kalog_origin_code?: string | undefined;
  service_ids?: string[] | undefined;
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
  courier_id?: string | undefined;
}

export type ShippingTracking = BiteshipTracking;
