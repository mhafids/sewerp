import { Can } from '@/shared/components/guards/PermissionGuard';
import { createEffect, createMemo, createSignal, For, Show } from 'solid-js';
import { createStore, produce, reconcile, unwrap } from 'solid-js/store';
import { useNavigate, useParams } from '@solidjs/router';
import { ArrowLeft, CheckCircle2, MapPin, Plus, Save, Star, Trash2, Users } from 'lucide-solid';
import {
  createCreateCustomerMutation,
  createCustomerDetailQuery,
  createUpdateCustomerMutation,
  customerFormSchema,
  zodIssuesToFieldErrors,
  type CustomerAddressInput,
  type CustomerCategory,
  type CustomerFormInput,
  type CustomerStatus,
} from '@/shared/APIs';
import { ProblemDetailsException } from '@/shared/APIs/types';
import { generateIdempotencyKey } from '@/shared/APIs/client';
import {
  AdaptiveCard,
  AppShell,
  Button,
  Heading,
  Select,
  ShimmerSkeleton,
  Text,
  Textarea,
  TextInput,
  toast,
} from '@/shared/components';

function createEmptyAddress(isDefault = false): CustomerAddressInput {
  return {
    label: '',
    recipient_name: '',
    recipient_phone: '',
    street: '',
    city: '',
    province: '',
    postal_code: '',
    is_default: isDefault,
  };
}

export function CustomerFormPage() {
  const params = useParams<{ id?: string }>();
  const navigate = useNavigate();

  const detailQuery = createCustomerDetailQuery(() => params.id);
  const createMutation = createCreateCustomerMutation();
  const updateMutation = createUpdateCustomerMutation();

  const isEditMode = createMemo(() => Boolean(params.id && detailQuery.data));
  const isNotFoundFallback = createMemo(
    () => Boolean(params.id && !detailQuery.isPending && !detailQuery.isError && detailQuery.data === null)
  );

  const [name, setName] = createSignal('');
  const [phone, setPhone] = createSignal('');
  const [email, setEmail] = createSignal('');
  const [category, setCategory] = createSignal<CustomerCategory>('b2b');
  const [status, setStatus] = createSignal<CustomerStatus>('active');
  const [notes, setNotes] = createSignal('');
  const [addresses, setAddresses] = createStore<CustomerAddressInput[]>([]);

  const [fieldErrors, setFieldErrors] = createSignal<Record<string, string>>({});
  const [hasSubmitted, setHasSubmitted] = createSignal(false);
  const [hydratedId, setHydratedId] = createSignal<string | null>(null);
  const [submitIdempKey, setSubmitIdempKey] = createSignal<string>(generateIdempotencyKey());

  createEffect(() => {
    const data = detailQuery.data;
    if (params.id && data && hydratedId() !== data.id) {
      setName(data.name);
      setPhone(data.phone);
      setEmail(data.email ?? '');
      setCategory(data.category);
      setStatus(data.status);
      setNotes(data.notes ?? '');
      setAddresses(
        reconcile(
          data.addresses.length > 0
            ? data.addresses.map((addr) => ({
                id: addr.id,
                label: addr.label,
                recipient_name: addr.recipient_name,
                recipient_phone: addr.recipient_phone,
                street: addr.street,
                city: addr.city,
                province: addr.province,
                postal_code: addr.postal_code,
                is_default: addr.is_default,
              }))
            : []
        )
      );
      setFieldErrors({});
      setHasSubmitted(false);
      setHydratedId(data.id);
    }
  });

  const buildPayload = (): CustomerFormInput => ({
    name: name(),
    phone: phone(),
    email: email(),
    category: category(),
    status: status(),
    notes: notes(),
    addresses: unwrap(addresses).map((addr) => ({ ...addr })),
  });

  const validateSinglePath = (path: string) => {
    const parsed = customerFormSchema.safeParse(buildPayload());
    setFieldErrors((prev) => {
      const next = { ...prev };
      if (parsed.success) {
        delete next[path];
        return next;
      }
      const allErrors = zodIssuesToFieldErrors(parsed.error.issues);
      if (allErrors[path]) {
        next[path] = allErrors[path];
      } else {
        delete next[path];
      }
      return next;
    });
  };

  const handleFieldChange = (path: string) => {
    if (hasSubmitted() || fieldErrors()[path]) {
      validateSinglePath(path);
    }
  };

  const updateAddressField = <K extends keyof CustomerAddressInput>(
    index: number,
    field: K,
    value: CustomerAddressInput[K]
  ) => {
    setAddresses(index, field, value);
    handleFieldChange(`addresses.${index}.${String(field)}`);
  };

  const handleAddAddress = () => {
    setAddresses(
      produce((draft) => {
        draft.push(createEmptyAddress(draft.length === 0));
      })
    );
    if (hasSubmitted() || fieldErrors()['addresses']) {
      validateSinglePath('addresses');
    }
  };

  const handleRemoveAddress = (index: number) => {
    setAddresses(
      produce((draft) => {
        const targetWasDefault = draft[index]?.is_default;
        draft.splice(index, 1);
        if (targetWasDefault && draft.length > 0 && !draft.some((a) => a.is_default)) {
          draft[0].is_default = true;
        }
      })
    );
    setFieldErrors((prev) => {
      const next: Record<string, string> = {};
      for (const [key, msg] of Object.entries(prev)) {
        if (key !== 'addresses' && !key.startsWith('addresses.')) {
          next[key] = msg;
        }
      }
      return next;
    });
  };

  const handleSetDefaultAddress = (index: number) => {
    setAddresses(
      produce((draft) => {
        draft.forEach((addr, idx) => {
          addr.is_default = idx === index;
        });
      })
    );
    validateSinglePath('addresses');
  };

  const isSubmitting = () => createMutation.isPending || updateMutation.isPending;

  const handleSubmit = async (e: Event) => {
    e.preventDefault();
    setHasSubmitted(true);

    const payload = buildPayload();
    const parsed = customerFormSchema.safeParse(payload);

    if (!parsed.success) {
      const errors = zodIssuesToFieldErrors(parsed.error.issues);
      setFieldErrors(errors);
      toast.error('Periksa kembali isian formulir yang masih belum valid.');
      return;
    }

    setFieldErrors({});

    try {
      if (isEditMode() && params.id) {
        const updated = await updateMutation.mutateAsync({
          id: params.id,
          input: parsed.data,
          idempotencyKey: submitIdempKey(),
        });
        setSubmitIdempKey(generateIdempotencyKey());
        toast.success(`Pelanggan "${updated.name}" berhasil diperbarui.`);
        navigate(`/customers/${updated.id}`);
      } else {
        const created = await createMutation.mutateAsync({
          input: parsed.data,
          idempotencyKey: submitIdempKey(),
        });
        setSubmitIdempKey(generateIdempotencyKey());
        toast.success(`Pelanggan "${created.name}" berhasil dibuat.`);
        navigate(`/customers/${created.id}`);
      }
    } catch (err) {
      if (err instanceof ProblemDetailsException) {
        if (err.problem.invalid_params?.length) {
          const apiErrors: Record<string, string> = {};
          for (const param of err.problem.invalid_params) {
            if (!apiErrors[param.name]) {
              apiErrors[param.name] = param.reason;
            }
          }
          setFieldErrors((prev) => ({ ...prev, ...apiErrors }));
        }
        toast.fromProblemDetails(err.problem);
      } else {
        toast.error('Gagal menyimpan data pelanggan.');
      }
    }
  };

  return (
    <AppShell>
      <div class="w-full space-y-5 min-w-0">
        {/* Header */}
        <div class="flex items-center gap-3">
          <Button
            variant="ghost"
            size="sm"
            aria-label="Kembali ke daftar pelanggan"
            onClick={() => navigate('/customers')}
            class="px-2.5"
          >
            <ArrowLeft class="w-4 h-4" />
          </Button>
          <div class="min-w-0">
            <Heading level={1} class="flex items-center gap-2">
              <Users class="w-6 h-6 text-matcha-600 shrink-0" />
              <span>{isEditMode() ? 'Edit Pelanggan' : 'Buat Pelanggan Baru'}</span>
            </Heading>
            <Text variant="caption" class="mt-0.5">
              {isEditMode()
                ? 'Perbarui profil pelanggan dan daftar alamat pengiriman.'
                : 'Lengkapi data pelanggan baru (alamat pengiriman bersifat opsional).'}
            </Text>
          </div>
        </div>

        <Show when={isNotFoundFallback()}>
          <div
            role="status"
            class="acrylic-tint-sakura rounded-2xl p-4 flex items-center justify-between gap-3"
          >
            <Text variant="caption" class="text-sakura-800 font-medium">
              Data pelanggan dengan ID tersebut tidak tersedia. Formulir dialihkan ke mode Buat
              Pelanggan Baru.
            </Text>
          </div>
        </Show>

        <Show
          when={!(params.id && detailQuery.isPending)}
          fallback={<ShimmerSkeleton variant="card" count={3} />}
        >
          <form onSubmit={(e) => void handleSubmit(e)} noValidate class="space-y-5">
            {/* Informasi Utama */}
            <AdaptiveCard
              header={
                <div>
                  <Heading level={2}>Informasi Utama</Heading>
                  <Text variant="muted">Semua field bertanda * wajib diisi.</Text>
                </div>
              }
            >
              <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                <TextInput
                  label="Nama Pelanggan / Perusahaan *"
                  placeholder="Contoh: PT Maju Jaya Garment"
                  value={name()}
                  onInput={(e) => {
                    setName(e.currentTarget.value);
                    handleFieldChange('name');
                  }}
                  onBlur={() => validateSinglePath('name')}
                  error={fieldErrors()['name']}
                  class="md:col-span-2"
                />

                <TextInput
                  label="Nomor WhatsApp / HP *"
                  placeholder="081234567890"
                  value={phone()}
                  onInput={(e) => {
                    setPhone(e.currentTarget.value);
                    handleFieldChange('phone');
                  }}
                  onBlur={() => validateSinglePath('phone')}
                  error={fieldErrors()['phone']}
                />

                <TextInput
                  label="Email (Opsional)"
                  type="email"
                  placeholder="purchasing@perusahaan.com"
                  value={email()}
                  onInput={(e) => {
                    setEmail(e.currentTarget.value);
                    handleFieldChange('email');
                  }}
                  onBlur={() => validateSinglePath('email')}
                  error={fieldErrors()['email']}
                />

                <Select
                  label="Kategori Pelanggan *"
                  value={category()}
                  onChange={(e) => {
                    setCategory(e.currentTarget.value as CustomerCategory);
                    handleFieldChange('category');
                  }}
                  onBlur={() => validateSinglePath('category')}
                  error={fieldErrors()['category']}
                  options={[
                    { value: 'b2b', label: 'B2B / Perusahaan' },
                    { value: 'community', label: 'Komunitas / Instansi' },
                    { value: 'retail', label: 'Retail / Perorangan' },
                  ]}
                />

                <Select
                  label="Status *"
                  value={status()}
                  onChange={(e) => {
                    setStatus(e.currentTarget.value as CustomerStatus);
                    handleFieldChange('status');
                  }}
                  onBlur={() => validateSinglePath('status')}
                  error={fieldErrors()['status']}
                  options={[
                    { value: 'active', label: 'Aktif' },
                    { value: 'archived', label: 'Diarsipkan' },
                    { value: 'blacklisted', label: 'Daftar Hitam' },
                  ]}
                />

                <Textarea
                  label="Catatan Khusus (Opsional)"
                  placeholder="Catatan preferensi pengiriman, termin pembayaran, atau PIC..."
                  value={notes()}
                  maxLength={500}
                  onInput={(e) => {
                    setNotes(e.currentTarget.value);
                    handleFieldChange('notes');
                  }}
                  onBlur={() => validateSinglePath('notes')}
                  error={fieldErrors()['notes']}
                  class="md:col-span-2"
                />
              </div>
            </AdaptiveCard>

            {/* Multi-Address Section */}
            <AdaptiveCard
              header={
                <div class="flex flex-wrap items-center justify-between gap-2 w-full">
                  <div>
                    <Heading level={2} class="flex items-center gap-2">
                      <MapPin class="w-4 h-4 text-matcha-600" />
                      <span>Daftar Alamat ({addresses.length})</span>
                    </Heading>
                    <Text variant="muted">
                      Opsional; jika lebih dari 1 alamat, pilih satu sebagai alamat utama.
                    </Text>
                  </div>
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    leftIcon={<Plus class="w-3.5 h-3.5" />}
                    onClick={handleAddAddress}
                  >
                    Tambah Alamat
                  </Button>
                </div>
              }
            >
              <div class="space-y-4">
                <Show
                  when={addresses.length > 0}
                  fallback={
                    <div class="rounded-xl border border-dashed border-matcha-200 p-4 text-sm text-[#5F6F62]">
                      Belum ada alamat. Opsional jika pelanggan datang langsung.
                    </div>
                  }
                >
                <For each={addresses}>
                  {(addr, idx) => (
                    <div
                      class={`rounded-2xl p-4 border transition-colors space-y-3 ${
                        addr.is_default
                          ? 'acrylic-tint-matcha border-matcha-300'
                          : 'bg-white/70 border-matcha-200'
                      }`}
                    >
                      <div class="flex flex-wrap items-center justify-between gap-2">
                        <div class="flex items-center gap-2">
                          <span class="text-xs font-semibold text-[#435246]">
                            Alamat #{idx() + 1}
                          </span>
                          <Show when={addr.is_default}>
                            <span class="inline-flex items-center gap-1 px-2.5 h-6 rounded-full text-xs font-semibold bg-matcha-600 text-white">
                              <CheckCircle2 class="w-3 h-3" />
                              Alamat Utama
                            </span>
                          </Show>
                        </div>

                        <div class="flex items-center gap-2">
                          <Show when={!addr.is_default}>
                            <Button
                              type="button"
                              variant="outline"
                              size="sm"
                              leftIcon={<Star class="w-3.5 h-3.5" />}
                              onClick={() => handleSetDefaultAddress(idx())}
                            >
                              Jadikan Utama
                            </Button>
                          </Show>
                          <Button
                            type="button"
                            variant="ghost"
                            size="sm"
                            aria-label={`Hapus alamat ${idx() + 1}`}
                            leftIcon={<Trash2 class="w-3.5 h-3.5 text-rose-600" />}
                            onClick={() => handleRemoveAddress(idx())}
                          >
                            Hapus
                          </Button>
                        </div>
                      </div>

                      <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
                        <TextInput
                          label="Label Alamat *"
                          placeholder="Kantor Pusat / Gudang / Rumah"
                          value={addr.label}
                          onInput={(e) =>
                            updateAddressField(idx(), 'label', e.currentTarget.value)
                          }
                          onBlur={() => validateSinglePath(`addresses.${idx()}.label`)}
                          error={fieldErrors()[`addresses.${idx()}.label`]}
                        />

                        <TextInput
                          label="Nama Penerima *"
                          placeholder="Nama PIC penerima paket"
                          value={addr.recipient_name}
                          onInput={(e) =>
                            updateAddressField(idx(), 'recipient_name', e.currentTarget.value)
                          }
                          onBlur={() =>
                            validateSinglePath(`addresses.${idx()}.recipient_name`)
                          }
                          error={fieldErrors()[`addresses.${idx()}.recipient_name`]}
                        />

                        <TextInput
                          label="No. HP Penerima *"
                          placeholder="081234567890"
                          value={addr.recipient_phone}
                          onInput={(e) =>
                            updateAddressField(idx(), 'recipient_phone', e.currentTarget.value)
                          }
                          onBlur={() =>
                            validateSinglePath(`addresses.${idx()}.recipient_phone`)
                          }
                          error={fieldErrors()[`addresses.${idx()}.recipient_phone`]}
                        />

                        <TextInput
                          label="Kode Pos *"
                          placeholder="40162"
                          value={addr.postal_code}
                          onInput={(e) =>
                            updateAddressField(idx(), 'postal_code', e.currentTarget.value)
                          }
                          onBlur={() => validateSinglePath(`addresses.${idx()}.postal_code`)}
                          error={fieldErrors()[`addresses.${idx()}.postal_code`]}
                        />

                        <Textarea
                          label="Alamat Lengkap (Jalan / No / RT-RW) *"
                          placeholder="Jl. Sukajadi No. 123, Kel. Pasteur"
                          value={addr.street}
                          onInput={(e) =>
                            updateAddressField(idx(), 'street', e.currentTarget.value)
                          }
                          onBlur={() => validateSinglePath(`addresses.${idx()}.street`)}
                          error={fieldErrors()[`addresses.${idx()}.street`]}
                          class="md:col-span-2"
                        />

                        <TextInput
                          label="Kota / Kabupaten *"
                          placeholder="Bandung"
                          value={addr.city}
                          onInput={(e) =>
                            updateAddressField(idx(), 'city', e.currentTarget.value)
                          }
                          onBlur={() => validateSinglePath(`addresses.${idx()}.city`)}
                          error={fieldErrors()[`addresses.${idx()}.city`]}
                        />

                        <TextInput
                          label="Provinsi *"
                          placeholder="Jawa Barat"
                          value={addr.province}
                          onInput={(e) =>
                            updateAddressField(idx(), 'province', e.currentTarget.value)
                          }
                          onBlur={() => validateSinglePath(`addresses.${idx()}.province`)}
                          error={fieldErrors()[`addresses.${idx()}.province`]}
                        />
                      </div>
                    </div>
                  )}
                </For>
                </Show>

                <Show when={fieldErrors()['addresses']}>
                  <p role="alert" class="text-xs font-medium text-rose-600">
                    {fieldErrors()['addresses']}
                  </p>
                </Show>
              </div>
            </AdaptiveCard>

            {/* Footer Actions */}
            <div class="flex flex-wrap items-center justify-end gap-3 pt-2">
              <Button
                type="button"
                variant="outline"
                onClick={() => navigate('/customers')}
                disabled={isSubmitting()}
              >
                Batal
              </Button>
              <Can anyOf={['crm.customer.create', 'crm.customer.update']}>
              <Button
                type="submit"
                variant="primary"
                loading={isSubmitting()}
                leftIcon={<Save class="w-4 h-4" />}
              >
                {isEditMode() ? 'Simpan Perubahan' : 'Simpan Pelanggan'}
              </Button>
              </Can>
            </div>
          </form>
        </Show>
      </div>
    </AppShell>
  );
}
