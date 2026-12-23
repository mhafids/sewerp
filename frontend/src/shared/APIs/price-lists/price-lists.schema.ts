import { z } from 'zod';
import { PRICE_LIST_CODE_REGEX } from '@/shared/utils/priceListCode';

export const priceListStatusSchema = z.enum(['active', 'archived'], {
  message: 'Status daftar harga tidak valid',
});

export const priceListMockupSchema = z
  .object({
    asset_id: z.string().min(1).optional(),
    file_name: z.string().trim().min(1, 'Nama file desain wajib diisi').max(200),
    mime_type: z.enum(['image/webp', 'application/pdf'], {
      message: 'Mockup harus berformat WEBP atau PDF',
    }),
    url: z.string().min(1, 'URL mockup tidak valid'),
    size_bytes: z.number().int().min(0).max(10 * 1024 * 1024, 'Ukuran mockup maksimal 10 MB'),
  })
  .strict();

export const priceListTierSchema = z
  .object({
    id: z.string().min(1).optional(),
    min_qty: z
      .number({ message: 'Min. qty harus berupa angka' })
      .int('Min. qty harus bilangan bulat')
      .min(1, 'Min. qty minimal 1')
      .max(100000, 'Min. qty maksimal 100.000'),
    unit_price: z
      .number({ message: 'Harga satuan harus berupa angka' })
      .int('Harga satuan harus bilangan bulat Rupiah')
      .min(0, 'Harga satuan tidak boleh negatif')
      .max(1000000000, 'Harga satuan terlalu besar'),
  })
  .strict();

export const priceListDetailItemSchema = z
  .object({
    id: z.string().min(1).optional(),
    sku: z
      .string()
      .trim()
      .min(2, 'SKU minimal 2 karakter')
      .max(40, 'SKU maksimal 40 karakter')
      .regex(/^[A-Za-z0-9._-]+$/, 'SKU hanya boleh huruf, angka, titik, garis bawah, atau tanda hubung'),
    item_name: z
      .string()
      .trim()
      .min(2, 'Nama item minimal 2 karakter')
      .max(120, 'Nama item maksimal 120 karakter'),
    duration_days: z
      .number({ message: 'Durasi harus berupa angka' })
      .int('Durasi harus bilangan bulat hari')
      .min(0, 'Durasi tidak boleh negatif')
      .max(3650, 'Durasi terlalu lama')
      .default(0),
    tiers: z
      .array(priceListTierSchema)
      .min(1, 'Minimal 1 tier harga wajib diisi')
      .max(20, 'Maksimal 20 tier harga per item'),
    description: z
      .string()
      .trim()
      .min(2, 'Deskripsi item minimal 2 karakter')
      .max(500, 'Deskripsi item maksimal 500 karakter'),
    mockups: z
      .array(priceListMockupSchema)
      .max(20, 'Maksimal 20 desain per produk'),
    surcharge_ids: z
      .array(z.string().min(1, 'ID biaya tambahan tidak valid'))
      .refine((ids) => new Set(ids).size === ids.length, {
        message: 'Tidak boleh ada biaya tambahan yang duplikat dalam satu item',
      }),
  })
  .strict()
  .superRefine((item, ctx) => {
    const seenMinQty = new Map<number, number>();
    let hasBaseTier = false;
    item.tiers.forEach((tier, tierIdx) => {
      if (seenMinQty.has(tier.min_qty)) {
        const firstIdx = seenMinQty.get(tier.min_qty) ?? 0;
        ctx.addIssue({
          code: 'custom',
          path: ['tiers', tierIdx, 'min_qty'],
          message: `Min. qty ${tier.min_qty} tumpang tindih dengan tier #${firstIdx + 1}. Gunakan angka berbeda.`,
        });
      } else {
        seenMinQty.set(tier.min_qty, tierIdx);
      }
      if (tier.min_qty === 1) hasBaseTier = true;
    });
    if (!hasBaseTier) {
      ctx.addIssue({
        code: 'custom',
        path: ['tiers'],
        message: 'Salah satu tier wajib memakai min. qty 1 sebagai harga dasar',
      });
    }
  });

export const priceListFormSchema = z
  .object({
    code: z
      .string()
      .trim()
      .regex(PRICE_LIST_CODE_REGEX, 'Kode daftar harga harus diawali PL + Base32')
      .optional(),
    customer_id: z.string().min(1, 'Pelanggan wajib dipilih'),
    name: z
      .string()
      .trim()
      .min(2, 'Nama daftar harga minimal 2 karakter')
      .max(120, 'Nama daftar harga maksimal 120 karakter'),
    description: z
      .string()
      .trim()
      .max(500, 'Deskripsi maksimal 500 karakter')
      .optional(),
    status: priceListStatusSchema,
    items: z
      .array(priceListDetailItemSchema)
      .min(1, 'Minimal 1 detail item wajib diisi'),
  })
  .strict()
  .superRefine((data, ctx) => {
    const seenSkus = new Map<string, number>();
    data.items.forEach((item, idx) => {
      const normalized = item.sku.trim().toLowerCase();
      if (!normalized) return;
      if (seenSkus.has(normalized)) {
        ctx.addIssue({
          code: 'custom',
          path: ['items', idx, 'sku'],
          message: `SKU "${item.sku}" duplikat dengan item #${seenSkus.get(normalized)! + 1}`,
        });
      } else {
        seenSkus.set(normalized, idx);
      }
    });
  });

export const createPriceListPayloadSchema = priceListFormSchema;
export const updatePriceListPayloadSchema = priceListFormSchema;
