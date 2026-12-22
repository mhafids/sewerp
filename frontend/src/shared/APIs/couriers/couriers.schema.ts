import { z } from 'zod';

export const courierStatusSchema = z.enum(['active', 'inactive'], {
  message: 'Status kurir tidak valid',
});

export const courierTypeSchema = z.enum(['regular', 'cargo', 'instant', 'rail'], {
  message: 'Tipe kurir tidak valid',
});

export const courierServiceTypeSchema = z.enum(
  ['regular', 'economy', 'next_day', 'same_day', 'instant', 'cargo', 'rail'],
  { message: 'Tipe layanan kurir tidak valid' }
);

export const shipmentStatusSchema = z.enum(
  ['processing', 'shipped', 'delivered'],
  { message: 'Status pengiriman tidak valid' }
);

export const shipmentReceiptPhotoSchema = z
  .object({
    asset_id: z.string().min(1).optional(),
    file_name: z.string().trim().min(1, 'Nama file bukti resi wajib diisi').max(200),
    mime_type: z.literal('image/webp', {
      message: 'Foto bukti resi harus berformat WEBP',
    }),
    url: z.string().min(1, 'URL foto bukti resi tidak valid').max(500),
    size_bytes: z.number().int().min(0).max(10 * 1024 * 1024, 'Ukuran foto maksimal 10 MB'),
  })
  .strict();

export const deliveryMethodSchema = z.enum(
  ['third_party_courier', 'workshop_driver', 'self_pickup'],
  { message: 'Metode pengiriman tidak valid' }
);

export const updateCourierStatusPayloadSchema = z
  .object({
    status: courierStatusSchema,
  })
  .strict();

export const createCourierServicePayloadSchema = z
  .object({
    code: z.string().trim().min(2, 'Kode layanan minimal 2 karakter').max(24),
    name: z.string().trim().min(2, 'Nama layanan minimal 2 karakter').max(120),
    service_type: courierServiceTypeSchema,
    sla_min_days: z.number().int().min(0).max(365).optional(),
    sla_max_days: z.number().int().min(0).max(365).optional(),
    sla_label: z.string().trim().max(60).optional(),
    status: courierStatusSchema.optional(),
    description: z.string().trim().max(500).optional(),
  })
  .strict();

export const updateCourierServicePayloadSchema = createCourierServicePayloadSchema;

export const createShipmentPackagePayloadSchema = z
  .object({
    package_code: z.string().trim().max(32).optional(),
    sub_tracking_number: z.string().trim().max(40).optional(),
    contents_summary: z.string().trim().min(1, 'Ringkasan isi paket wajib diisi').max(300),
    quantity: z.number().int().min(1, 'Kuantitas minimal 1'),
    weight_grams: z.number().int().min(0).optional(),
    dimensions_cm: z.string().trim().max(40).optional(),
  })
  .strict();

export const createShipmentItemPayloadSchema = z
  .object({
    delivery_method: deliveryMethodSchema,
    courier_id: z.string().uuid().optional(),
    service_id: z.string().uuid().optional(),
    tracking_number: z.string().trim().min(4).max(40).optional(),
    receipt_photos: z
      .array(shipmentReceiptPhotoSchema)
      .max(5, 'Maksimal 5 foto bukti resi per pengiriman')
      .optional(),
    shipping_cost: z.number().int().min(0).optional(),
    recipient_name: z.string().trim().min(1, 'Nama penerima wajib diisi').max(200),
    recipient_address: z.string().trim().max(500).optional(),
    recipient_phone: z.string().trim().max(30).optional(),
    destination: z.string().trim().min(1, 'Tujuan pengiriman wajib diisi').max(200),
    notes: z.string().trim().max(500).optional(),
    packages: z.array(createShipmentPackagePayloadSchema).min(1, 'Minimal 1 koli/paket per pengiriman'),
  })
  .strict()
  .superRefine((item, ctx) => {
    if (item.delivery_method === 'third_party_courier') {
      if (!item.tracking_number || item.tracking_number.trim().length < 4) {
        ctx.addIssue({
          code: 'custom',
          path: ['tracking_number'],
          message: 'Nomor resi / AWB wajib diisi (minimal 4 karakter) untuk ekspedisi logistik',
        });
      }
      if (!item.receipt_photos || item.receipt_photos.length < 1) {
        ctx.addIssue({
          code: 'custom',
          path: ['receipt_photos'],
          message: 'Minimal 1 foto bukti resi wajib diunggah untuk ekspedisi logistik',
        });
      }
    }
  });

export const updateShipmentReceiptPayloadSchema = z
  .object({
    tracking_number: z.string().trim().min(4, 'Nomor AWB minimal 4 karakter').max(40).optional(),
    receipt_photos: z
      .array(shipmentReceiptPhotoSchema)
      .max(5, 'Maksimal 5 foto bukti resi per pengiriman'),
  })
  .strict();

export const createMultiPackageShipmentsPayloadSchema = z
  .object({
    order_number: z.string().trim().min(10).max(16),
    shipments: z.array(createShipmentItemPayloadSchema).min(1, 'Minimal 1 pengiriman harus dibuat'),
  })
  .strict();
