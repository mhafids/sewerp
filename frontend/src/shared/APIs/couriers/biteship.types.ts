export interface BiteshipStatus {
  configured: boolean;
  mode: 'unconfigured' | 'test' | 'live' | string;
  base_url?: string;
  webhook_ready: boolean;
  max_active_couriers: number;
}

export interface BiteshipOriginSettings {
  origin_contact_name: string;
  origin_contact_phone: string;
  origin_contact_email?: string;
  origin_address: string;
  origin_postal_code: number;
  complete: boolean;
  updated_at?: string;
}

export interface BiteshipArea {
  id: string;
  name: string;
  postal_code: number;
}

export interface BiteshipRateItemInput {
  name: string;
  quantity: number;
  value: number;
}

export interface BiteshipRateRequest {
  order_id?: string | undefined;
  destination_postal_code: number;
  destination_area_id?: string | undefined;
  destination_latitude?: number | undefined;
  destination_longitude?: number | undefined;
  weight_grams?: number | undefined;
  length_cm?: number | undefined;
  width_cm?: number | undefined;
  height_cm?: number | undefined;
  items: BiteshipRateItemInput[];
  service_ids?: string[] | undefined;
}

export interface BiteshipRateOption {
  quote_id: string;
  courier_id: string;
  service_id: string;
  courier_code: string;
  service_code: string;
  courier_name: string;
  service_name: string;
  description?: string;
  duration?: string;
  price: number;
  shipping_fee?: number;
  service_type?: string;
  available_for_insurance?: boolean;
  available_for_cash_on_delivery?: boolean;
  available_collection_method?: string[];
}

export interface BiteshipRateQuote {
  quote_id: string;
  expires_at: string;
  estimated_weight_grams: number;
  weight_source: 'estimated' | 'actual' | string;
  length_cm: number;
  width_cm: number;
  height_cm: number;
  disclaimer: string;
  pricing: BiteshipRateOption[];
}

export interface BiteshipCreateOrderInput {
  quote_id: string;
  order_id?: string | undefined;
  courier_code: string;
  service_code: string;
  destination_contact_name: string;
  destination_contact_phone: string;
  destination_contact_email?: string | undefined;
  destination_address: string;
  destination_note?: string | undefined;
  destination_postal_code: number;
  destination_area_id?: string | undefined;
  destination_latitude?: number | undefined;
  destination_longitude?: number | undefined;
  courier_insurance?: number | undefined;
  delivery_type?: 'now' | 'scheduled' | undefined;
  delivery_date?: string | undefined;
  delivery_time?: string | undefined;
  order_note?: string | undefined;
}

export interface BiteshipCreateOrderResponse {
  id: string;
  biteship_order_id: string;
  tracking_id: string;
  waybill_id: string;
  status: string;
  price: number;
  courier_code: string;
  service_code: string;
  reference_id: string;
}

export interface BiteshipTrackingEvent {
  status: string;
  note: string;
  updated_at: string;
}

export interface BiteshipTracking {
  waybill_id: string;
  status: string;
  courier_code: string;
  tracking_id?: string;
  link?: string;
  driver_name?: string;
  driver_phone?: string;
  driver_photo_url?: string;
  driver_plate_number?: string;
  history: BiteshipTrackingEvent[];
  updated_at?: string;
  source?: string;
}
