import { z } from 'zod';

const optionalText = (max: number, label: string) =>
  z
    .string()
    .trim()
    .max(max, `${label} maksimal ${max} karakter`)
    .default('');

export const siteBankAccountSchema = z.object({
  id: z.string().optional(),
  bank_name: z.string().trim().min(1, 'Nama bank wajib diisi').max(100, 'Nama bank maksimal 100 karakter'),
  account_number: z
    .string()
    .trim()
    .min(1, 'Nomor rekening wajib diisi')
    .max(60, 'Nomor rekening maksimal 60 karakter'),
  account_holder: z
    .string()
    .trim()
    .min(1, 'Atas nama wajib diisi')
    .max(150, 'Atas nama maksimal 150 karakter'),
  is_active: z.boolean().default(true),
});

export const siteSettingsPayloadSchema = z
  .object({
    company_name: z
      .string()
      .trim()
      .min(1, 'Nama perusahaan wajib diisi')
      .max(150, 'Nama perusahaan maksimal 150 karakter'),
    legal_name: optionalText(200, 'Nama legal'),
    tax_id: optionalText(60, 'NPWP'),
    phone: optionalText(40, 'Telepon'),
    whatsapp: optionalText(40, 'WhatsApp'),
    email: z
      .string()
      .trim()
      .max(150, 'Email maksimal 150 karakter')
      .refine((v) => v === '' || /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(v), 'Format email tidak valid')
      .default(''),
    website: optionalText(200, 'Website'),
    address_street: optionalText(500, 'Alamat'),
    address_city: optionalText(100, 'Kota'),
    address_province: optionalText(100, 'Provinsi'),
    address_postal_code: optionalText(10, 'Kode pos'),
    document_footer_note: optionalText(1000, 'Catatan dokumen'),
    signer_name: optionalText(150, 'Nama penandatangan'),
    signer_title: optionalText(150, 'Jabatan penandatangan'),
    bank_accounts: z.array(siteBankAccountSchema).max(20, 'Maksimal 20 rekening').default([]),
  })
  .strict();

export const LOGO_MAX_BYTES = 2 * 1024 * 1024;
export const LOGO_ACCEPTED_MIME = [
  'image/png',
  'image/jpeg',
  'image/webp',
  'image/gif',
  'image/bmp',
  'image/tiff',
  'image/svg+xml',
];
