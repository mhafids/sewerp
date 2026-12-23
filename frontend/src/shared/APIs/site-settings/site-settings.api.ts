import { apiClient } from '../client';
import { API_ENDPOINTS } from '../endpoints';
import { ProblemDetailsException } from '../types';
import { LOGO_MAX_BYTES, LOGO_ACCEPTED_MIME, siteSettingsPayloadSchema } from './site-settings.schema';
import type {
  SiteLogoVariant,
  SiteSettings,
  UpdateSiteSettingsInput,
} from './site-settings.types';

export async function fetchPublicSiteSettings(): Promise<SiteSettings> {
  const res = await apiClient<SiteSettings>(API_ENDPOINTS.SITE_SETTINGS_PUBLIC, {
    method: 'GET',
    requiresAuth: false,
  });
  return res.data;
}

export async function fetchSiteSettings(): Promise<SiteSettings> {
  const res = await apiClient<SiteSettings>(API_ENDPOINTS.SITE_SETTINGS, { method: 'GET' });
  return res.data;
}

export async function updateSiteSettings(input: UpdateSiteSettingsInput): Promise<SiteSettings> {
  const parsed = siteSettingsPayloadSchema.safeParse(input);
  if (!parsed.success) {
    throw new ProblemDetailsException({
      title: 'Validasi Pengaturan Gagal',
      status: 422,
      detail: parsed.error.issues[0]?.message ?? 'Data pengaturan tidak valid.',
      invalid_params: parsed.error.issues.map((issue) => ({
        name: issue.path.join('.') || 'settings',
        reason: issue.message,
      })),
    });
  }
  const res = await apiClient<SiteSettings>(API_ENDPOINTS.SITE_SETTINGS, {
    method: 'PUT',
    body: JSON.stringify(parsed.data),
  });
  return res.data;
}

export async function uploadSiteLogo(variant: SiteLogoVariant, file: File): Promise<SiteSettings> {
  if (file.size <= 0 || file.size > LOGO_MAX_BYTES) {
    throw new ProblemDetailsException({
      title: 'Ukuran Logo Tidak Valid',
      status: 422,
      detail: 'Ukuran logo harus antara 1 byte hingga 2 MB.',
    });
  }
  const mime = (file.type || '').toLowerCase();
  if (mime && !LOGO_ACCEPTED_MIME.includes(mime)) {
    throw new ProblemDetailsException({
      title: 'Format Logo Tidak Didukung',
      status: 422,
      detail: 'Gunakan PNG, JPG, WebP, GIF, BMP, TIFF, atau SVG.',
    });
  }
  const form = new FormData();
  form.append('file', file, file.name);
  const res = await apiClient<SiteSettings>(API_ENDPOINTS.SITE_SETTINGS_LOGO(variant), {
    method: 'POST',
    body: form,
  });
  return res.data;
}

export async function deleteSiteLogo(variant: SiteLogoVariant): Promise<SiteSettings> {
  const res = await apiClient<SiteSettings>(API_ENDPOINTS.SITE_SETTINGS_LOGO(variant), {
    method: 'DELETE',
  });
  return res.data;
}
