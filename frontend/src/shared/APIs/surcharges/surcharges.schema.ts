import { z } from 'zod';

export const surchargeScopeSchema = z.enum(['per_size', 'per_order', 'per_item'], {
  message: 'Scope biaya tambahan wajib dipilih',
});

export const surchargeStatusSchema = z.enum(['active', 'archived'], {
  message: 'Status biaya tambahan tidak valid',
});

export const surchargeFormSchema = z
  .object({
    name: z
      .string()
      .trim()
      .min(2, 'Nama biaya tambahan minimal 2 karakter')
      .max(100, 'Nama biaya tambahan maksimal 100 karakter'),
    scope: surchargeScopeSchema,
    amount: z
      .number({ message: 'Nominal harus berupa angka' })
      .int('Nominal harus bilangan bulat Rupiah')
      .min(0, 'Nominal tidak boleh negatif')
      .max(100000000, 'Nominal terlalu besar'),
    description: z
      .string()
      .trim()
      .max(300, 'Deskripsi maksimal 300 karakter')
      .optional(),
    status: surchargeStatusSchema,
  })
  .strict();

export const createSurchargePayloadSchema = surchargeFormSchema;
export const updateSurchargePayloadSchema = surchargeFormSchema;
