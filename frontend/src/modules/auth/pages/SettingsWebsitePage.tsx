import { createEffect, createSignal, For, Show } from 'solid-js';
import { createStore } from 'solid-js/store';
import { Building2, Image as ImageIcon, Save, Trash2, Upload } from 'lucide-solid';
import { AppShell } from '@/shared/components/layout/AppShell';
import { Button } from '@/shared/components/ui/Button';
import { Input } from '@/shared/components/ui/Input';
import { Heading } from '@/shared/components/typography/Heading';
import { Text } from '@/shared/components/typography/Text';
import { useToast } from '@/shared/hooks/useToast';
import { useAuth } from '@/shared/hooks/useAuth';
import { ProblemDetailsException } from '@/shared/APIs/types';
import { CalendarSettingsCard } from '../components/CalendarSettingsCard';
import {
  createDeleteSiteLogoMutation,
  createSiteSettingsQuery,
  createUpdateSiteSettingsMutation,
  createUploadSiteLogoMutation,
  LOGO_ACCEPTED_MIME,
  type SiteLogoVariant,
  type SiteSettings,
  type UpdateSiteSettingsInput,
} from '@/shared/APIs';

const EMPTY_FORM: UpdateSiteSettingsInput = {
  company_name: '',
  legal_name: '',
  tax_id: '',
  phone: '',
  whatsapp: '',
  email: '',
  website: '',
  address_street: '',
  address_city: '',
  address_province: '',
  address_postal_code: '',
  document_footer_note: '',
  signer_name: '',
  signer_title: '',
};

function toForm(data: SiteSettings): UpdateSiteSettingsInput {
  return {
    company_name: data.company_name ?? '',
    legal_name: data.legal_name ?? '',
    tax_id: data.tax_id ?? '',
    phone: data.phone ?? '',
    whatsapp: data.whatsapp ?? '',
    email: data.email ?? '',
    website: data.website ?? '',
    address_street: data.address_street ?? '',
    address_city: data.address_city ?? '',
    address_province: data.address_province ?? '',
    address_postal_code: data.address_postal_code ?? '',
    document_footer_note: data.document_footer_note ?? '',
    signer_name: data.signer_name ?? '',
    signer_title: data.signer_title ?? '',
  };
}

function errorMessage(err: unknown): string {
  if (err instanceof ProblemDetailsException) {
    return err.problem.detail || err.problem.title;
  }
  if (err instanceof Error) return err.message;
  return 'Terjadi kesalahan.';
}

export function SettingsWebsitePage() {
  const toast = useToast();
  const auth = useAuth();
  const query = createSiteSettingsQuery();
  const updateMutation = createUpdateSiteSettingsMutation();
  const uploadMutation = createUploadSiteLogoMutation();
  const deleteMutation = createDeleteSiteLogoMutation();

  const canWrite = () => auth.hasPermission('api.supporting.settings.write');

  const [form, setForm] = createStore<UpdateSiteSettingsInput>({ ...EMPTY_FORM });
  const [dirty, setDirty] = createSignal(false);
  const [saving, setSaving] = createSignal(false);
  const [uploadingVariant, setUploadingVariant] = createSignal<SiteLogoVariant | null>(null);
  const [deletingVariant, setDeletingVariant] = createSignal<SiteLogoVariant | null>(null);
  let hydrated = false;
  let squareInput: HTMLInputElement | undefined;
  let wideInput: HTMLInputElement | undefined;

  const applyData = (data: SiteSettings) => {
    const next = toForm(data);
    setForm(next);
    setDirty(false);
  };

  createEffect(() => {
    const data = query.data;
    if (!data) return;
    if (!hydrated || !dirty()) {
      hydrated = true;
      applyData(data);
    }
  });

  const updateField = <K extends keyof UpdateSiteSettingsInput>(
    key: K,
    value: UpdateSiteSettingsInput[K]
  ) => {
    setDirty(true);
    setForm(key, value);
  };

  const save = async () => {
    setSaving(true);
    try {
      const payload: UpdateSiteSettingsInput = { ...form };
      const saved = await updateMutation.mutateAsync(payload);
      applyData(saved);
      toast.success('Pengaturan situs berhasil disimpan.');
    } catch (err) {
      toast.error(errorMessage(err));
    } finally {
      setSaving(false);
    }
  };

  const handleLogoSelected = async (variant: SiteLogoVariant, file: File | undefined) => {
    if (!file) return;
    setUploadingVariant(variant);
    try {
      const saved = await uploadMutation.mutateAsync({ variant, file });
      if (!dirty()) applyData(saved);
      toast.success(
        variant === 'square' ? 'Logo kotak berhasil diunggah.' : 'Logo lebar berhasil diunggah.'
      );
    } catch (err) {
      toast.error(errorMessage(err));
    } finally {
      setUploadingVariant(null);
      if (squareInput) squareInput.value = '';
      if (wideInput) wideInput.value = '';
    }
  };

  const handleDeleteLogo = async (variant: SiteLogoVariant) => {
    setDeletingVariant(variant);
    try {
      const saved = await deleteMutation.mutateAsync(variant);
      if (!dirty()) applyData(saved);
      toast.success('Logo berhasil dihapus.');
    } catch (err) {
      toast.error(errorMessage(err));
    } finally {
      setDeletingVariant(null);
    }
  };

  const logoInfo = (variant: SiteLogoVariant) => query.data?.logos?.[variant];
  const previewCompanyName = () => form.company_name.trim() || 'Nama Perusahaan';
  const previewAddress = () =>
    [form.address_street, form.address_city, form.address_province, form.address_postal_code]
      .map((p) => p.trim())
      .filter(Boolean)
      .join(', ');

  const renderLogoSlot = (variant: SiteLogoVariant) => {
    const title = variant === 'square' ? 'Logo Square' : 'Logo Wide';
    const description =
      variant === 'square'
        ? 'Dipakai untuk favicon, sidebar ringkas, header mobile, dan cetak thermal.'
        : 'Dipakai untuk sidebar terbuka, halaman login, dan kop dokumen A4/A5.';
    const info = () => logoInfo(variant);
    const isUploading = () => uploadingVariant() === variant;
    const isDeleting = () => deletingVariant() === variant;

    return (
      <div class="rounded-2xl border border-slate-200 bg-white p-4 space-y-3">
        <div class="flex items-start justify-between gap-3">
          <div>
            <h3 class="font-semibold text-slate-900">{title}</h3>
            <p class="text-xs text-slate-500 mt-0.5">{description}</p>
          </div>
          <ImageIcon class="w-5 h-5 text-slate-400 shrink-0" />
        </div>

        <div class="grid grid-cols-2 gap-2">
          <div class="rounded-xl border border-slate-200 bg-white h-28 flex items-center justify-center p-2">
            <Show
              when={info()?.url}
              fallback={<span class="text-[11px] text-slate-400">Belum ada logo</span>}
            >
              <img
                src={info()!.url}
                alt={`Pratinjau ${title} latar terang`}
                class="max-h-24 max-w-full object-contain"
              />
            </Show>
          </div>
          <div class="rounded-xl border border-slate-700 bg-slate-900 h-28 flex items-center justify-center p-2">
            <Show
              when={info()?.url}
              fallback={<span class="text-[11px] text-slate-500">Belum ada logo</span>}
            >
              <img
                src={info()!.url}
                alt={`Pratinjau ${title} latar gelap`}
                class="max-h-24 max-w-full object-contain"
              />
            </Show>
          </div>
        </div>

        <Show when={info()}>
          {(logo) => (
            <div class="text-[11px] text-slate-500 space-y-0.5">
              <div class="truncate">{logo().file_name}</div>
              <div>
                {logo().mime_type} • {(logo().size_bytes / 1024).toFixed(1)} KB
                {logo().width && logo().height ? ` • ${logo().width}×${logo().height}px` : ''}
              </div>
            </div>
          )}
        </Show>

        <div class="flex flex-wrap gap-2">
          <input
            ref={variant === 'square' ? (el) => (squareInput = el) : (el) => (wideInput = el)}
            type="file"
            accept={LOGO_ACCEPTED_MIME.join(',')}
            class="hidden"
            onChange={(e) =>
              void handleLogoSelected(variant, e.currentTarget.files?.[0])
            }
          />
          <Button
            size="sm"
            variant="outline"
            disabled={!canWrite() || isUploading()}
            loading={isUploading()}
            leftIcon={<Upload class="w-4 h-4" />}
            onClick={() =>
              (variant === 'square' ? squareInput : wideInput)?.click()
            }
          >
            {info() ? 'Ganti Logo' : 'Unggah Logo'}
          </Button>
          <Show when={info()}>
            <Button
              size="sm"
              variant="ghost"
              class="text-rose-600 hover:bg-rose-50"
              disabled={!canWrite() || isDeleting()}
              loading={isDeleting()}
              leftIcon={<Trash2 class="w-4 h-4" />}
              onClick={() => void handleDeleteLogo(variant)}
            >
              Hapus
            </Button>
          </Show>
        </div>
        <p class="text-[11px] text-slate-400">
          PNG, JPG, WebP, GIF, BMP, TIFF (dikonversi otomatis ke WebP) atau SVG. Maks 2 MB.
        </p>
      </div>
    );
  };

  return (
    <AppShell>
      <div class="w-full space-y-6 pb-16">
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div>
            <Heading level={1} class="flex items-center gap-2">
              <Building2 class="w-6 h-6 text-matcha-600" />
              Pengaturan Website
            </Heading>
            <Text variant="muted">
              Identitas perusahaan, logo, kontak, dan catatan dokumen cetak.
            </Text>
          </div>
          <Button
            variant="primary"
            disabled={!canWrite() || saving() || !form.company_name.trim()}
            loading={saving()}
            leftIcon={<Save class="w-4 h-4" />}
            onClick={() => void save()}
          >
            Simpan Perubahan
          </Button>
        </div>

        <Show when={!query.isPending} fallback={<div class="h-48 rounded-2xl bg-slate-100 animate-pulse" />}>
          <Show
            when={!query.isError}
            fallback={
              <div class="rounded-2xl border border-rose-200 bg-rose-50 p-5 text-sm text-rose-700">
                Gagal memuat pengaturan website. {errorMessage(query.error)}
                <Button
                  size="sm"
                  variant="outline"
                  class="ml-2"
                  onClick={() => void query.refetch()}
                >
                  Coba lagi
                </Button>
              </div>
            }
          >
            <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
              {renderLogoSlot('square')}
              {renderLogoSlot('wide')}
            </div>

            <section class="rounded-2xl border border-slate-200 bg-white p-5 space-y-4">
              <h2 class="font-semibold text-slate-900">Identitas Perusahaan</h2>
              <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                <Input
                  label="Nama Perusahaan *"
                  value={form.company_name}
                  disabled={!canWrite()}
                  onInput={(e) => updateField('company_name', e.currentTarget.value)}
                  placeholder="Contoh: PT Konveksi Maju"
                />
                <Input
                  label="Nama Badan Usaha"
                  value={form.legal_name}
                  disabled={!canWrite()}
                  onInput={(e) => updateField('legal_name', e.currentTarget.value)}
                  placeholder="Nama sesuai akta perusahaan"
                />
                <Input
                  label="NPWP"
                  value={form.tax_id}
                  disabled={!canWrite()}
                  onInput={(e) => updateField('tax_id', e.currentTarget.value)}
                  placeholder="00.000.000.0-000.000"
                />
              </div>
            </section>

            <section class="rounded-2xl border border-slate-200 bg-white p-5 space-y-4">
              <h2 class="font-semibold text-slate-900">Kontak & Alamat</h2>
              <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                <Input
                  label="Telepon"
                  value={form.phone}
                  disabled={!canWrite()}
                  onInput={(e) => updateField('phone', e.currentTarget.value)}
                />
                <Input
                  label="WhatsApp"
                  value={form.whatsapp}
                  disabled={!canWrite()}
                  onInput={(e) => updateField('whatsapp', e.currentTarget.value)}
                />
                <Input
                  label="Email"
                  type="email"
                  value={form.email}
                  disabled={!canWrite()}
                  onInput={(e) => updateField('email', e.currentTarget.value)}
                />
                <Input
                  label="Website"
                  value={form.website}
                  disabled={!canWrite()}
                  onInput={(e) => updateField('website', e.currentTarget.value)}
                  placeholder="https://..."
                />
                <div class="md:col-span-2">
                  <Input
                    label="Alamat Jalan"
                    value={form.address_street}
                    disabled={!canWrite()}
                    onInput={(e) => updateField('address_street', e.currentTarget.value)}
                  />
                </div>
                <Input
                  label="Kota / Kabupaten"
                  value={form.address_city}
                  disabled={!canWrite()}
                  onInput={(e) => updateField('address_city', e.currentTarget.value)}
                />
                <Input
                  label="Provinsi"
                  value={form.address_province}
                  disabled={!canWrite()}
                  onInput={(e) => updateField('address_province', e.currentTarget.value)}
                />
                <Input
                  label="Kode Pos"
                  value={form.address_postal_code}
                  disabled={!canWrite()}
                  onInput={(e) => updateField('address_postal_code', e.currentTarget.value)}
                />
              </div>
            </section>

            <section class="rounded-2xl border border-slate-200 bg-white p-5 space-y-4">
              <h2 class="font-semibold text-slate-900">Catatan & Penandatangan Dokumen</h2>
              <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                <Input
                  label="Nama Penandatangan"
                  value={form.signer_name}
                  disabled={!canWrite()}
                  onInput={(e) => updateField('signer_name', e.currentTarget.value)}
                />
                <Input
                  label="Jabatan Penandatangan"
                  value={form.signer_title}
                  disabled={!canWrite()}
                  onInput={(e) => updateField('signer_title', e.currentTarget.value)}
                />
              </div>
              <div class="flex flex-col gap-1.5">
                <label for="document-footer-note" class="text-sm font-medium text-slate-700">
                  Catatan Kaki Dokumen
                </label>
                <textarea
                  id="document-footer-note"
                  rows={3}
                  value={form.document_footer_note}
                  disabled={!canWrite()}
                  onInput={(e) => updateField('document_footer_note', e.currentTarget.value)}
                  class="w-full px-3 py-2 text-sm bg-white border border-slate-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-100 focus:border-indigo-600"
                  placeholder="Contoh: Pembayaran dianggap sah setelah dana masuk ke rekening perusahaan."
                />
              </div>
            </section>

            <section class="rounded-2xl border border-slate-200 bg-white p-5 space-y-3">
              <h2 class="font-semibold text-slate-900">Pratinjau Kop Dokumen</h2>
              <div class="rounded-xl border border-slate-300 bg-white p-4 space-y-3">
                <div class="flex items-start justify-between gap-4 border-b border-slate-300 pb-3">
                  <div class="flex items-start gap-3 min-w-0">
                    <Show when={query.data?.logos?.wide?.url ?? query.data?.logos?.square?.url}>
                      {(url) => (
                        <img
                          src={url()}
                          alt="Pratinjau logo dokumen"
                          class="max-w-[160px] max-h-16 object-contain shrink-0"
                        />
                      )}
                    </Show>
                    <div class="min-w-0">
                      <div class="font-bold text-lg leading-tight">{previewCompanyName()}</div>
                      <Show when={form.legal_name.trim()}>
                        <div class="text-[11px] text-slate-500">{form.legal_name}</div>
                      </Show>
                      <Show when={previewAddress()}>
                        <div class="text-[11px] text-slate-600">{previewAddress()}</div>
                      </Show>
                      <Show when={form.phone.trim() || form.email.trim()}>
                        <div class="text-[11px] text-slate-600">
                          {[form.phone.trim() && `Telp: ${form.phone.trim()}`, form.email.trim()]
                            .filter(Boolean)
                            .join(' • ')}
                        </div>
                      </Show>
                    </div>
                  </div>
                  <div class="text-right text-[11px] text-slate-500 shrink-0">
                    <div class="font-semibold text-slate-800">FAKTUR & KWITANSI</div>
                    <div>Contoh Dokumen</div>
                  </div>
                </div>
                <Show when={form.document_footer_note.trim()}>
                  <p class="text-[11px] text-slate-500 italic">{form.document_footer_note}</p>
                </Show>
              </div>
            </section>

            <CalendarSettingsCard />
          </Show>
        </Show>
      </div>
    </AppShell>
  );
}
