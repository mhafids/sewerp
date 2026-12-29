export type CourierType = 'regular' | 'cargo' | 'instant' | 'rail' | 'aggregator';
export type CourierServiceType = 'regular' | 'economy' | 'next_day' | 'same_day' | 'instant' | 'cargo' | 'rail';
export type CourierStatus = 'active' | 'inactive';
export type DeliveryMethod = 'third_party_courier' | 'workshop_driver' | 'self_pickup';

/**
 * Status pengiriman yang disederhanakan.
 */
export type ShipmentStatus = 'processing' | 'shipped' | 'delivered';

export type CourierServiceBiteshipStatus = 'unknown' | 'active' | 'inactive';

export interface CourierService {
  id: string;
  courier_id: string;
  code: string;
  name: string;
  service_type: CourierServiceType;
  sla_min_days?: number;
  sla_max_days?: number;
  sla_label?: string;
  status: CourierStatus;
  description?: string;
  integration_provider?: string;
  external_courier_code?: string;
  external_service_code?: string;
  external_status?: CourierServiceBiteshipStatus;
  external_verified_at?: string;
  created_at?: string;
  updated_at?: string;
}

export interface Courier {
  id: string;
  /** Kode singkat kurir (JNE, JNT, SCP, ...). */
  code: string;
  name: string;
  logo_url?: string;
  type: CourierType;
  status: CourierStatus;
  provider?: string;
  external_courier_code?: string;
  services?: CourierService[];
  updated_at: string;
}

export interface CourierListParams {
  page?: number | undefined;
  per_page?: number | undefined;
  search?: string | undefined;
  type?: CourierServiceType | 'all' | undefined;
  status?: CourierStatus | 'all' | undefined;
  sort_by?: 'id' | 'code' | 'name' | 'type' | 'status' | 'updated_at' | undefined;
  sort_dir?: 'asc' | 'desc' | undefined;
}

export interface CourierShipmentPackage {
  id: string;
  shipment_id: string;
  package_number: number;
  package_code?: string;
  sub_tracking_number?: string;
  contents_summary: string;
  quantity: number;
  weight_grams: number;
  dimensions_cm?: string;
  current_status: ShipmentStatus;
  created_at?: string;
  updated_at?: string;
}

/** Pengiriman yang terikat ke order (mendukung split pengiriman & multi-koli). */
export interface CourierShipment {
  id: string;
  courier_id?: string;
  courier_code?: string;
  courier_name?: string;
  service_id?: string;
  service_code?: string;
  service_name?: string;
  service_type?: CourierServiceType;
  delivery_method?: DeliveryMethod;
  shipping_cost?: number;
  order_id?: string;
  /** 10-char Base36 Crockford (tanpa '#'). */
  order_number: string;
  recipient_name: string;
  recipient_address?: string;
  recipient_phone?: string;
  destination: string;
  tracking_number?: string;
  tracking_available?: boolean;
  receipt_photos?: ShipmentReceiptPhoto[];
  notes?: string;
  current_status: ShipmentStatus;
  current_status_at: string;
  shipped_at: string;
  packages?: CourierShipmentPackage[];
}

export interface ShipmentReceiptPhoto {
  asset_id?: string | undefined;
  file_name: string;
  mime_type: 'image/webp';
  url: string;
  size_bytes: number;
}

export interface CourierShipmentListParams {
  /** `true` (default) = hanya orderan yang masih dikirim (belum delivered). */
  ongoing_only?: boolean;
}

export interface ShipmentListParams {
  page?: number | undefined;
  per_page?: number | undefined;
  search?: string | undefined;
  date_from?: string | undefined;
  date_to?: string | undefined;
  order_number?: string | undefined;
  courier_id?: string | undefined;
  service_type?: CourierServiceType | 'all' | undefined;
  ongoing_only?: boolean | undefined;
}

/** Peta jumlah pengiriman berjalan per courier_id. */
export type CourierOngoingCounts = Record<string, number>;

export interface UpdateCourierStatusInput {
  status: CourierStatus;
}

export interface CreateCourierServiceInput {
  code: string;
  name: string;
  service_type: CourierServiceType;
  sla_min_days?: number | undefined;
  sla_max_days?: number | undefined;
  sla_label?: string | undefined;
  status?: CourierStatus | undefined;
  description?: string | undefined;
}

export type UpdateCourierServiceInput = CreateCourierServiceInput;

export interface CreateShipmentPackageInput {
  package_code?: string | undefined;
  sub_tracking_number?: string | undefined;
  contents_summary: string;
  quantity: number;
  weight_grams?: number | undefined;
  dimensions_cm?: string | undefined;
}

export interface CreateShipmentItemInput {
  delivery_method: DeliveryMethod;
  courier_id?: string | undefined;
  service_id?: string | undefined;
  tracking_number?: string | undefined;
  receipt_photos?: ShipmentReceiptPhoto[] | undefined;
  shipping_cost?: number | undefined;
  recipient_name: string;
  recipient_address?: string | undefined;
  recipient_phone?: string | undefined;
  destination: string;
  notes?: string | undefined;
  packages: CreateShipmentPackageInput[];
}

export interface CreateShipmentsBatchInput {
  order_number: string;
  shipments: CreateShipmentItemInput[];
}

export interface UpdateShipmentStatusInput {
  status: ShipmentStatus;
}

export interface UpdateShipmentReceiptInput {
  tracking_number?: string;
  tracking_available?: boolean;
  receipt_photos: ShipmentReceiptPhoto[];
}
