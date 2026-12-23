import { Can } from '@/shared/components/guards/PermissionGuard';
import { createEffect, createMemo, createSignal, Show } from 'solid-js';
import { useNavigate, useParams } from '@solidjs/router';
import { ArrowLeft, Layers, Save } from 'lucide-solid';
import {
  createCreateSurchargeMutation,
  createSurchargeDetailQuery,
  createUpdateSurchargeMutation,
  surchargeFormSchema,
  zodIssuesToFieldErrors,
  type SurchargeFormInput,
  type SurchargeScope,
  type SurchargeStatus,
} from '@/shared/APIs';
import { generateIdempotencyKey } from '@/shared/APIs/client';
import { ProblemDetailsException } from '@/shared/APIs/types';
import {
  AdaptiveCard,
  AppShell,
  Button,
  Heading,
  RupiahInput,
  Select,
  ShimmerSkeleton,
  Text,
  Textarea,
  TextInput,
  toast,
} from '@/shared/components';

export function SurchargeFormPage() {
  const params = useParams<{ id?: string }>();
  const navigate = useNavigate();

  const detailQuery = createSurchargeDetailQuery(() => params.id);
  const createMutation = createCreateSurchargeMutation();
  const updateMutation = createUpdateSurchargeMutation();

  const isEditMode = createMemo(() => Boolean(params.id && detailQuery.data));
  const isNotFoundFallback = createMemo(() =>
    Boolean(
      params.id &&
        !detailQuery.isPending &&
        !detailQuery.isError &&
        detailQuery.data === null
    )
  );

  const [name, setName] = createSignal('');
  const [scope, setScope] = createSignal<SurchargeScope>('per_size');
  const [amount, setAmount] = createSignal(0);
  const [durationDays, setDurationDays] = createSignal('');
  const [status, setStatus] = createSignal<SurchargeStatus>('active');
  const [description, setDescription] = createSignal('');
  const [fieldErrors, setFieldErrors] = createSignal<Record<string, string>>({});
  const [hydratedId, setHydratedId] = createSignal<string | null>(null);
  const [idempKey, setIdempKey] = createSignal(generateIdempotencyKey());

  createEffect(() => {
    const data = detailQuery.data;
    if (params.id && data && hydratedId() !== data.id) {
      setName(data.name);
      setScope(data.scope);
      setAmount(data.amount);
      setDurationDays(data.duration_days != null ? String(data.duration_days) : '');
      setStatus(data.status);
      setDescription(data.description ?? '');
      setFieldErrors({});
      setIdempKey(generateIdempotencyKey());
      setHydratedId(data.id);
    }
  });

  const isSubmitting = () => createMutation.isPending || updateMutation.isPending;

  const handleSubmit = async (e: Event) => {
    e.preventDefault();
    const payload: SurchargeFormInput = {
      name: name(),
      scope: scope(),
      amount: amount(),
      duration_days: durationDays().trim() === '' ? undefined : Number(durationDays()),
      status: status(),
      description: description(),
    };
    const parsed = surchargeFormSchema.safeParse(payload);
    if (!parsed.success) {
      setFieldErrors(zodIssuesToFieldErrors(parsed.error.issues));
      toast.error('Periksa kembali isian formulir yang masih belum valid.');
      return;
    }
    setFieldErrors({});

    try {
      if (isEditMode() && params.id) {
        const updated = await updateMutation.mutateAsync({
          id: params.id,
          input: parsed.data,
          idempotencyKey: idempKey(),
        });
        setIdempKey(generateIdempotencyKey());
        toast.success(`Biaya tambahan "${updated.name}" berhasil diperbarui.`);
        navigate(`/surcharges/${updated.id}`);
      } else {
        const created = await createMutation.mutateAsync({
          input: parsed.data,
          idempotencyKey: idempKey(),
        });
        setIdempKey(generateIdempotencyKey());
        toast.success(`Biaya tambahan "${created.name}" berhasil ditambahkan.`);
        navigate(`/surcharges/${created.id}`);
      }
    } catch (err) {
      if (err instanceof ProblemDetailsException) {
        toast.fromProblemDetails(err.problem);
      } else {
        toast.error('Gagal menyimpan biaya tambahan.');
      }
    }
  };

  return (
    <AppShell>
      <div class="w-full space-y-5 min-w-0">
        <div class="flex items-center gap-3">
          <Button
            variant="ghost"
            size="sm"
            aria-label="Kembali ke biaya tambahan"
            onClick={() => navigate('/surcharges')}
            class="px-2.5"
          >
            <ArrowLeft class="w-4 h-4" />
          </Button>
          <div class="min-w-0">
            <Heading level={1} class="flex items-center gap-2">
              <Layers class="w-6 h-6 text-matcha-600 shrink-0" />
              <span>{isEditMode() ? 'Edit Biaya tambahan' : 'Tambah Biaya tambahan'}</span>
            </Heading>
            <Text variant="caption" class="mt-0.5">
              Kelola master global biaya tambahan untuk scope per_size, per_order, dan per_item.
            </Text>
          </div>
        </div>

        <Show when={isNotFoundFallback()}>
          <div
            role="status"
            class="acrylic-tint-sakura rounded-2xl p-4 text-xs text-sakura-800 font-medium"
          >
            Biaya tambahan dengan ID tersebut tidak tersedia. Formulir dialihkan ke mode Buat Baru.
          </div>
        </Show>

        <Show
          when={!(params.id && detailQuery.isPending)}
          fallback={<ShimmerSkeleton variant="card" count={2} />}
        >
          <form onSubmit={(e) => void handleSubmit(e)} noValidate class="space-y-5">
            <AdaptiveCard
              header={
                <div>
                  <Heading level={2}>Data Biaya Tambahan</Heading>
                  <Text variant="muted">Semua field bertanda * wajib diisi.</Text>
                </div>
              }
            >
              <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                <TextInput
                  label="Nama Biaya Tambahan *"
                  placeholder="Contoh: Ukuran XXL"
                  value={name()}
                  onInput={(e) => setName(e.currentTarget.value)}
                  error={fieldErrors()['name']}
                  class="md:col-span-2"
                />

                <Select
                  label="Scope *"
                  value={scope()}
                  onChange={(e) => setScope(e.currentTarget.value as SurchargeScope)}
                  error={fieldErrors()['scope']}
                  options={[
                    { value: 'per_size', label: 'Per Ukuran (Ukuran)' },
                    { value: 'per_order', label: 'Per Pesanan' },
                    { value: 'per_item', label: 'Per Produk' },
                  ]}
                />

                <Select
                  label="Status *"
                  value={status()}
                  onChange={(e) => setStatus(e.currentTarget.value as SurchargeStatus)}
                  error={fieldErrors()['status']}
                  options={[
                    { value: 'active', label: 'Aktif' },
                    { value: 'archived', label: 'Diarsipkan' },
                  ]}
                />

                <RupiahInput
                  label="Nominal Biaya Tambahan *"
                  value={amount()}
                  onValueChange={setAmount}
                  error={fieldErrors()['amount']}
                  class="md:col-span-2"
                />

                <TextInput
                  label="Tambahan Waktu (Hari)"
                  type="number"
                  min={0}
                  max={3650}
                  placeholder="Kosongkan jika tidak menambah waktu pengerjaan"
                  hint="Dihitung sekali per biaya tambahan yang dipilih (tidak dikalikan jumlah)."
                  value={durationDays()}
                  onInput={(e) => setDurationDays(e.currentTarget.value)}
                  error={fieldErrors()['duration_days']}
                  class="md:col-span-2"
                />

                <Textarea
                  label="Deskripsi (Opsional)"
                  placeholder="Keterangan penggunaan biaya tambahan..."
                  value={description()}
                  onInput={(e) => setDescription(e.currentTarget.value)}
                  error={fieldErrors()['description']}
                  class="md:col-span-2"
                />
              </div>
            </AdaptiveCard>

            <div class="flex flex-wrap items-center justify-end gap-3 pt-2">
              <Button
                type="button"
                variant="outline"
                onClick={() => navigate('/surcharges')}
                disabled={isSubmitting()}
              >
                Batal
              </Button>
              <Can anyOf={['crm.surcharge.create', 'crm.surcharge.update']}>
              <Button
                type="submit"
                variant="primary"
                loading={isSubmitting()}
                leftIcon={<Save class="w-4 h-4" />}
              >
                {isEditMode() ? 'Simpan Perubahan' : 'Simpan Biaya tambahan'}
              </Button>
              </Can>
            </div>
          </form>
        </Show>
      </div>
    </AppShell>
  );
}
