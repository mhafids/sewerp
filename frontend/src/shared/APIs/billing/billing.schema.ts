import { z } from 'zod';
import { STANDARD_PAGE_SIZE_OPTIONS } from '@/shared/hooks/useStandardPagination';

// Control characters are intentionally rejected in user-provided billing fields.
// eslint-disable-next-line no-control-regex
const CONTROL_CHAR_REGEX = /[\x00-\x1F\x7F]/;
const XSS_PATTERN_REGEX = /<\s*script|javascript:|onerror\s*=|onload\s*=/i;
const ISO_DATE_REGEX = /^\d{4}-\d{2}-\d{2}$/;

function isValidCalendarDate(dateStr: string): boolean {
  if (!ISO_DATE_REGEX.test(dateStr)) return false;
  const [y, m, d] = dateStr.split('-').map(Number);
  if (y === undefined || m === undefined || d === undefined) return false;
  const dt = new Date(Date.UTC(y, m - 1, d));
  return dt.getUTCFullYear() === y && dt.getUTCMonth() === m - 1 && dt.getUTCDate() === d;
}

export const safeTextSchema = (label: string, min = 0, max = 200) =>
  z
    .string()
    .trim()
    .min(min, `${label} minimal ${min} karakter`)
    .max(max, `${label} maksimal ${max} karakter`)
    .refine((val) => !CONTROL_CHAR_REGEX.test(val), `${label} mengandung karakter kontrol tidak valid`)
    .refine((val) => !XSS_PATTERN_REGEX.test(val), `${label} mengandung pola skrip tidak diizinkan`);

export const paymentMethodSchema = z.enum(
  ['manual_transfer', 'bank_transfer', 'cash', 'qris', 'virtual_account', 'ewallet', 'retail_outlet', 'credit_card'],
  { message: 'Metode pembayaran tidak valid' }
);

export const paymentProofPhotoSchema = z
  .object({
    asset_id: z.string().trim().min(1, 'ID aset bukti pembayaran wajib ada'),
    file_name: safeTextSchema('Nama file bukti', 1, 180),
    mime_type: z.enum(['image/jpeg', 'image/png', 'image/webp'], {
      message: 'Format foto bukti harus JPG, PNG, atau WEBP',
    }),
    url: z.string().trim().min(1, 'URL bukti pembayaran wajib ada'),
    size_bytes: z
      .number()
      .int()
      .min(1, 'Ukuran file tidak valid')
      .max(5 * 1024 * 1024, 'Ukuran foto bukti maksimal 5 MB'),
  })
  .strict();

export const recordPaymentPayloadSchema = z
  .object({
    order_id: safeTextSchema('Order ID', 1, 100),
    amount: z
      .number({ message: 'Nominal pembayaran harus berupa angka' })
      .int('Nominal pembayaran harus bilangan bulat Rupiah')
      .min(1, 'Nominal pembayaran minimal Rp 1')
      .max(1_000_000_000, 'Nominal pembayaran melebihi batas maksimum'),
    payment_method: paymentMethodSchema,
    payment_date: z.string().trim().refine(isValidCalendarDate, 'Format tanggal pembayaran tidak valid (YYYY-MM-DD)'),
    reference_number: safeTextSchema('Nomor referensi', 0, 100).optional(),
    proof_file_path: z.string().trim().max(500).optional(),
    proof_asset_id: z.string().trim().max(120).optional(),
    proof_photos: z.array(paymentProofPhotoSchema).max(1, 'Bukti pembayaran maksimal 1 foto').optional(),
  })
  .strict()
  .superRefine((data, ctx) => {
    const isManualTransfer = data.payment_method === 'manual_transfer' || data.payment_method === 'bank_transfer';
    if (!isManualTransfer) return;

    const photoCount = data.proof_photos?.length ?? (data.proof_file_path ? 1 : 0);
    if (photoCount < 1) {
      ctx.addIssue({
        code: 'custom',
        path: ['proof_photos'],
        message: 'Bukti transfer wajib diunggah minimal 1 foto untuk Transfer Manual.',
      });
    } else if (photoCount > 1) {
      ctx.addIssue({
        code: 'custom',
        path: ['proof_photos'],
        message: 'Bukti transfer maksimal 1 foto.',
      });
    }
  });

export const voidPaymentPayloadSchema = z
  .object({
    reason: safeTextSchema('Alasan pembatalan', 5, 300),
  })
  .strict();

export const updatePaymentGatewayStatusPayloadSchema = z
  .object({
    status: z.enum(['active', 'inactive'], {
      message: 'Status pembayaran online harus active atau inactive',
    }),
  })
  .strict();

export const updatePaymentGatewayFeePayloadSchema = z
  .object({
    fee_type: z.enum(['none', 'flat', 'percentage', 'mixed'], {
      message: 'Tipe fee tidak valid',
    }),
    fee_flat: z.number().int().min(0).optional(),
    fee_percent: z.number().min(0).max(100).optional(),
    fee_bearer: z.enum(['customer', 'merchant'], {
      message: 'Penanggung fee harus customer atau merchant',
    }),
  })
  .strict()
  .superRefine((data, ctx) => {
    if ((data.fee_type === 'flat' || data.fee_type === 'mixed') && data.fee_flat === undefined) {
      ctx.addIssue({ code: 'custom', path: ['fee_flat'], message: 'Nominal fee wajib diisi' });
    }
    if ((data.fee_type === 'percentage' || data.fee_type === 'mixed') && data.fee_percent === undefined) {
      ctx.addIssue({ code: 'custom', path: ['fee_percent'], message: 'Persentase fee wajib diisi' });
    }
  });

export const belibayarPaymentPayloadSchema = z
  .object({
    order_id: z.string().trim().min(1, 'Order wajib dipilih'),
    gateway_id: z.string().trim().min(1, 'Channel pembayaran wajib dipilih'),
    amount: z
      .number({ message: 'Nominal pembayaran harus berupa angka' })
      .int('Nominal pembayaran harus bilangan bulat Rupiah')
      .min(1, 'Nominal pembayaran minimal Rp 1'),
    expires_in_minutes: z.number().int().min(15).max(43200).optional(),
    callback_url: z.string().trim().max(500).optional(),
    success_return_url: z.string().trim().max(500).optional(),
    cancel_return_url: z.string().trim().max(500).optional(),
  })
  .strict();

export const belibayarLinkPayloadSchema = z
  .object({
    reference: z.string().trim().max(50).optional(),
    amount: z
      .number({ message: 'Nominal harus berupa angka' })
      .int('Nominal harus bilangan bulat Rupiah')
      .min(5000, 'Nominal minimal Rp 5.000'),
    channels_allowed: z.array(z.string().trim().min(1)).max(20).optional(),
    description: safeTextSchema('Deskripsi', 0, 200).optional(),
    customer_name: safeTextSchema('Nama pelanggan', 0, 100).optional(),
    customer_email: z.string().trim().email('Email tidak valid').max(200).optional(),
    customer_phone: safeTextSchema('Nomor HP', 0, 30).optional(),
    expiry_minutes: z.number().int().min(30).max(1440).optional(),
    success_url: z.string().trim().max(500).optional(),
    failure_url: z.string().trim().max(500).optional(),
  })
  .strict();

export const standardPerPageSchema = z
  .number()
  .int()
  .refine(
    (v) => (STANDARD_PAGE_SIZE_OPTIONS as readonly number[]).includes(v),
    'Ukuran halaman harus 10, 20, 50, atau 100'
  );
