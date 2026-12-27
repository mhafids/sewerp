import { z } from 'zod';
import { priceListMockupSchema } from '../price-lists/price-lists.schema';

export const GARMENT_SIZE_VALUES = [
  'XXS',
  'XS',
  'S',
  'M',
  'L',
  'XL',
  '2XL',
  '3XL',
  '4XL',
  '5XL',
  '6XL',
  '7XL',
  'All Size',
  'Kids S',
  'Kids M',
  'Kids L',
  'Kids XL',
  'Custom',
] as const;

export const orderSizeOptionSchema = z.enum(GARMENT_SIZE_VALUES, {
  message: 'Ukuran baju tidak valid',
});

export const orderWorkflowStatusSchema = z.enum([
  'draft',
  'waiting-payment',
  'process',
  'shipment',
  'completed',
]);

export const orderReceiptPhotoSchema = z
  .object({
    asset_id: z.string().min(1).optional(),
    file_name: z.string().trim().min(1, 'Nama file foto wajib diisi').max(200),
    mime_type: z.literal('image/webp', {
      message: 'Foto resi harus berformat WEBP',
    }),
    url: z.string().min(1, 'URL foto tidak valid'),
    size_bytes: z.number().int().min(0).max(10 * 1024 * 1024, 'Ukuran foto maksimal 10 MB'),
  })
  .strict();

export const orderSizeRowSchema = z
  .object({
    id: z.string().min(1).optional(),
    size: orderSizeOptionSchema,
    qty: z
      .number({ message: 'Qty harus berupa angka' })
      .int('Qty harus bilangan bulat')
      .min(1, 'Qty minimal 1')
      .max(100000, 'Qty maksimal 100.000'),
    unit_price: z
      .number({ message: 'Harga satuan harus berupa angka' })
      .int('Harga satuan harus bilangan bulat Rupiah')
      .min(0, 'Harga satuan tidak boleh negatif')
      .max(1000000000, 'Harga satuan terlalu besar'),
    per_size_surcharge_ids: z
      .array(z.string().min(1, 'ID biaya tambahan tidak valid'))
      .refine((ids) => new Set(ids).size === ids.length, {
        message: 'Tidak boleh ada biaya tambahan per ukuran yang sama',
      }),
  })
  .strict();

export const orderDetailItemSchema = z
  .object({
    id: z.string().min(1).optional(),
    price_list_item_id: z.string().min(1).optional(),
    sku: z.string().trim().max(40).optional(),
    product_name: z
      .string()
      .trim()
      .min(2, 'Nama produk minimal 2 karakter')
      .max(120, 'Nama produk maksimal 120 karakter'),
    description: z
      .string()
      .trim()
      .min(2, 'Deskripsi produk minimal 2 karakter')
      .max(500, 'Deskripsi produk maksimal 500 karakter'),
    mockups: z
      .array(priceListMockupSchema)
      .max(20, 'Maksimal 20 desain per produk'),
    per_item_surcharge_ids: z
      .array(z.string().min(1, 'ID biaya tambahan tidak valid'))
      .refine((ids) => new Set(ids).size === ids.length, {
        message: 'Tidak boleh ada biaya tambahan per produk yang sama',
      }),
    duration_days: z
      .number({ message: 'Durasi harus berupa angka' })
      .int('Durasi harus bilangan bulat hari')
      .min(0, 'Durasi tidak boleh negatif')
      .max(3650, 'Durasi terlalu lama')
      .optional(),
    sizes: z
      .array(orderSizeRowSchema)
      .min(1, 'Minimal 1 ukuran baju wajib diisi')
      .max(20, 'Maksimal 20 baris ukuran per item'),
  })
  .strict()
  .superRefine((item, ctx) => {
    const seenSizes = new Map<string, number>();
    item.sizes.forEach((row, idx) => {
      if (seenSizes.has(row.size)) {
        ctx.addIssue({
          code: 'custom',
          path: ['sizes', idx, 'size'],
          message: `Ukuran "${row.size}" duplikat dengan baris #${seenSizes.get(row.size)! + 1}`,
        });
      } else {
        seenSizes.set(row.size, idx);
      }
    });
  });

export const orderFormSchema = z
  .object({
    customer_id: z.string().min(1, 'Customer wajib dipilih'),
    name: z
      .string()
      .trim()
      .min(2, 'Nama order minimal 2 karakter')
      .max(120, 'Nama order maksimal 120 karakter'),
    description: z
      .string()
      .trim()
      .max(500, 'Deskripsi maksimal 500 karakter')
      .optional(),
    deadline: z
      .string()
      .regex(/^\d{4}-\d{2}-\d{2}$/, 'Tanggal deadline wajib dipilih (YYYY-MM-DD)'),
    price_list_id: z.string().min(1).optional(),
    shipping_fee: z
      .number({ message: 'Ongkos kirim harus berupa angka' })
      .int('Ongkos kirim harus bilangan bulat Rupiah')
      .min(0, 'Ongkos kirim tidak boleh negatif')
      .max(1000000000, 'Ongkos kirim terlalu besar'),
    per_order_surcharge_ids: z
      .array(z.string().min(1, 'ID biaya tambahan tidak valid'))
      .refine((ids) => new Set(ids).size === ids.length, {
        message: 'Tidak boleh ada biaya tambahan per pesanan yang duplikat',
      }),
    items: z
      .array(orderDetailItemSchema)
      .min(1, 'Minimal 1 detail item order wajib diisi'),
    shipping: z
      .object({
        customer_address_id: z.string().min(1).optional(),
        weight_grams: z.number().int().min(100).max(10000000).optional(),
        length_cm: z.number().int().min(1).max(500).optional(),
        width_cm: z.number().int().min(1).max(500).optional(),
        height_cm: z.number().int().min(1).max(500).optional(),
        courier_id: z.string().optional(),
        service_id: z.string().optional(),
        biteship_quote_id: z.string().optional(),
        external_courier_code: z.string().optional(),
        external_service_code: z.string().optional(),
        destination_area_id: z.string().optional(),
        destination_latitude: z.string().optional(),
        destination_longitude: z.string().optional(),
      })
      .optional(),
  })
  .strict();

export const orderQcCheckSchema = z
  .object({
    qc_ready: z.boolean(),
    notes: z.string().trim().max(300).optional(),
  })
  .strict();

export const orderShipSchema = z
  .object({
    courier_id: z.string().min(1, 'Kurir / metode pengiriman wajib dipilih'),
    service_id: z.string().min(1).optional(),
    weight_grams: z
      .number({ message: 'Berat paket harus berupa angka' })
      .int('Berat paket harus bilangan bulat (gram)')
      .min(1, 'Berat paket minimal 1 gram')
      .max(1000000, 'Berat paket maksimal 1.000.000 gram'),
    length_cm: z
      .number({ message: 'Panjang harus berupa angka' })
      .min(1, 'Panjang minimal 1 cm')
      .max(500, 'Panjang maksimal 500 cm'),
    width_cm: z
      .number({ message: 'Lebar harus berupa angka' })
      .min(1, 'Lebar minimal 1 cm')
      .max(500, 'Lebar maksimal 500 cm'),
    height_cm: z
      .number({ message: 'Tinggi harus berupa angka' })
      .min(1, 'Tinggi minimal 1 cm')
      .max(500, 'Tinggi maksimal 500 cm'),
    tracking_number: z
      .string()
      .trim()
      .min(4, 'Nomor resi minimal 4 karakter')
      .max(60, 'Nomor resi maksimal 60 karakter'),
    receipt_photos: z
      .array(orderReceiptPhotoSchema)
      .min(1, 'Minimal 1 foto bukti resi / paket wajib diunggah')
      .max(5, 'Maksimal 5 foto bukti resi / paket'),
  })
  .strict();

export const orderPaymentSchema = z
  .object({
    scheme: z.enum(['cash', 'dp'], {
      message: 'Metode pembayaran harus CASH atau DP',
    }),
    dp_percent: z
      .number({ message: 'Persentase DP harus berupa angka' })
      .int('Persentase DP harus bilangan bulat')
      .min(1, 'Persentase DP minimal 1%')
      .max(99, 'Persentase DP maksimal 99%')
      .optional(),
    payment_gateway_id: z.string().min(1, 'Pembayaran online wajib dipilih'),
    reference_no: z.string().trim().max(100).optional(),
    gateway_reference: z.string().trim().max(120).optional(),
  })
  .strict()
  .superRefine((data, ctx) => {
    if (data.scheme === 'dp' && (data.dp_percent === undefined || data.dp_percent < 1 || data.dp_percent > 99)) {
      ctx.addIssue({
        code: 'custom',
        path: ['dp_percent'],
        message: 'Persentase DP wajib diisi (1% - 99%)',
      });
    }
  });
