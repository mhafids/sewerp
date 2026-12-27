import { z } from 'zod';

const PHONE_REGEX = /^(\+62|62|0)[0-9]{8,14}$/;
const POSTAL_CODE_REGEX = /^\d{5}$/;

export const customerStatusSchema = z.enum(['active', 'archived', 'blacklisted'], {
  message: 'Status pelanggan tidak valid',
});

export const customerCategorySchema = z.enum(['b2b', 'community', 'retail'], {
  message: 'Kategori pelanggan wajib dipilih',
});

export const customerAddressSchema = z
  .object({
    id: z.string().min(1).optional(),
    label: z
      .string()
      .trim()
      .min(2, 'Label alamat minimal 2 karakter')
      .max(50, 'Label alamat maksimal 50 karakter'),
    recipient_name: z
      .string()
      .trim()
      .min(2, 'Nama penerima minimal 2 karakter')
      .max(100, 'Nama penerima maksimal 100 karakter'),
    recipient_phone: z
      .string()
      .trim()
      .regex(PHONE_REGEX, 'Nomor HP penerima tidak valid (contoh: 081234567890)'),
    street: z
      .string()
      .trim()
      .min(5, 'Alamat jalan minimal 5 karakter')
      .max(250, 'Alamat jalan maksimal 250 karakter'),
    city: z
      .string()
      .trim()
      .min(2, 'Kota/Kabupaten minimal 2 karakter')
      .max(80, 'Kota/Kabupaten maksimal 80 karakter'),
    province: z
      .string()
      .trim()
      .min(2, 'Provinsi minimal 2 karakter')
      .max(80, 'Provinsi maksimal 80 karakter'),
    postal_code: z
      .string()
      .trim()
      .regex(POSTAL_CODE_REGEX, 'Kode pos harus 5 digit angka'),
    is_default: z.boolean(),
  })
  .strict();

export const customerFormSchema = z
  .object({
    name: z
      .string()
      .trim()
      .min(2, 'Nama pelanggan minimal 2 karakter')
      .max(120, 'Nama pelanggan maksimal 120 karakter'),
    phone: z
      .string()
      .trim()
      .regex(PHONE_REGEX, 'Nomor WhatsApp/HP tidak valid (contoh: 081234567890)'),
    email: z
      .union([
        z.literal(''),
        z.string().trim().email('Format email tidak valid').max(120, 'Email maksimal 120 karakter'),
      ])
      .optional(),
    category: customerCategorySchema,
    status: customerStatusSchema,
    notes: z.string().trim().max(500, 'Catatan maksimal 500 karakter').optional(),
    addresses: z
      .array(customerAddressSchema)
      .max(50, 'Maksimal 50 alamat'),
  })
  .strict()
  .superRefine((data, ctx) => {
    if (data.addresses.length === 0) return;
    const defaultCount = data.addresses.filter((addr) => addr.is_default).length;
    if (defaultCount !== 1) {
      ctx.addIssue({
        code: 'custom',
        path: ['addresses'],
        message:
          data.addresses.length > 1
            ? 'Jika memiliki beberapa alamat, tepat satu alamat harus menjadi alamat utama (default)'
            : 'Alamat utama (default) wajib dipilih',
      });
    }
  });

export const createCustomerPayloadSchema = customerFormSchema;
export const updateCustomerPayloadSchema = customerFormSchema;

export function zodIssuesToFieldErrors(issues: z.ZodIssue[]): Record<string, string> {
  const errors: Record<string, string> = {};
  for (const issue of issues) {
    const key = issue.path.length > 0 ? issue.path.join('.') : '_form';
    if (!errors[key]) {
      errors[key] = issue.message;
    }
  }
  return errors;
}
