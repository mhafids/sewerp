import { createSignal, For, Show } from 'solid-js';
import { useNavigate, useParams } from '@solidjs/router';
import {
  Archive,
  ArchiveRestore,
  ArrowLeft,
  CheckCircle2,
  Edit3,
  Mail,
  MapPin,
  Phone,
  Trash2,
  Users,
} from 'lucide-solid';
import {
  createArchiveCustomerMutation,
  createCustomerDetailQuery,
  createDeleteCustomerMutation,
  type CustomerCategory,
} from '@/shared/APIs';
import { ProblemDetailsException } from '@/shared/APIs/types';
import {
  AdaptiveCard,
  AdaptiveSheetModal,
  AppShell,
  Button,
  EmptyState,
  Heading,
  ModalBody,
  ModalFooter,
  MonoCode,
  ShimmerSkeleton,
  StatusBadge,
  Text,
  toast,
} from '@/shared/components';

const CATEGORY_LABELS: Record<CustomerCategory, string> = {
  b2b: 'B2B / Perusahaan',
  community: 'Komunitas / Instansi',
  retail: 'Retail / Perorangan',
};

export function CustomerDetailPage() {
  const params = useParams<{ id: string }>();
  const navigate = useNavigate();

  const detailQuery = createCustomerDetailQuery(() => params.id);
  const archiveMutation = createArchiveCustomerMutation();
  const deleteMutation = createDeleteCustomerMutation();

  const [confirmDeleteOpen, setConfirmDeleteOpen] = createSignal(false);

  const handleToggleArchive = async () => {
    const cust = detailQuery.data;
    if (!cust) return;
    const willArchive = cust.status !== 'archived';
    try {
      await archiveMutation.mutateAsync({ id: cust.id, archived: willArchive });
      toast.success(
        willArchive
          ? `Pelanggan "${cust.name}" berhasil diarsipkan.`
          : `Pelanggan "${cust.name}" berhasil dipulihkan.`
      );
    } catch (err) {
      if (err instanceof ProblemDetailsException) {
        toast.fromProblemDetails(err.problem);
      } else {
        toast.error('Gagal memperbarui status arsip pelanggan.');
      }
    }
  };

  const handleConfirmDelete = async () => {
    const cust = detailQuery.data;
    if (!cust) return;
    try {
      await deleteMutation.mutateAsync(cust.id);
      toast.success(`Pelanggan "${cust.name}" berhasil dihapus.`);
      setConfirmDeleteOpen(false);
      navigate('/customers');
    } catch (err) {
      if (err instanceof ProblemDetailsException) {
        toast.fromProblemDetails(err.problem);
      } else {
        toast.error('Gagal menghapus pelanggan.');
      }
    }
  };

  return (
    <AppShell>
      <div class="w-full space-y-5 min-w-0">
        {/* Top Bar */}
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-3 min-w-0">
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
                <span class="truncate">Detail Pelanggan</span>
              </Heading>
              <Text variant="caption">Profil dan alamat pengiriman pelanggan</Text>
            </div>
          </div>

          <Show when={detailQuery.data}>
            {(cust) => {
              const isArchived = () => cust().status === 'archived';
              return (
                <div class="flex flex-wrap items-center gap-2">
                  <Button
                    variant="outline"
                    size="md"
                    iconOnlyOnMobile
                    aria-label={`Edit ${cust().name}`}
                    leftIcon={<Edit3 class="w-4 h-4" />}
                    onClick={() => navigate(`/customers/${cust().id}/edit`)}
                  >
                    Edit
                  </Button>
                  <Button
                    variant="ghost"
                    size="md"
                    iconOnlyOnMobile
                    aria-label={isArchived() ? `Pulihkan ${cust().name}` : `Arsipkan ${cust().name}`}
                    loading={archiveMutation.isPending}
                    leftIcon={
                      isArchived() ? (
                        <ArchiveRestore class="w-4 h-4" />
                      ) : (
                        <Archive class="w-4 h-4" />
                      )
                    }
                    onClick={() => void handleToggleArchive()}
                  >
                    {isArchived() ? 'Pulihkan' : 'Archive'}
                  </Button>
                  <Button
                    variant="danger"
                    size="md"
                    iconOnlyOnMobile
                    aria-label={`Hapus ${cust().name}`}
                    leftIcon={<Trash2 class="w-4 h-4" />}
                    onClick={() => setConfirmDeleteOpen(true)}
                  >
                    Delete
                  </Button>
                </div>
              );
            }}
          </Show>
        </div>

        {/* Content 4-State */}
        <Show
          when={!detailQuery.isPending}
          fallback={<ShimmerSkeleton variant="card" count={2} />}
        >
          <Show
            when={detailQuery.data}
            fallback={
              <EmptyState
                icon={<Users class="w-6 h-6" />}
                title="Pelanggan Tidak Ditemukan"
                description="Data pelanggan tidak tersedia atau telah dihapus."
                actionLabel="Kembali ke Daftar"
                onAction={() => navigate('/customers')}
              />
            }
          >
            {(cust) => (
              <div class="grid grid-cols-1 lg:grid-cols-3 gap-5">
                {/* Profil Pelanggan */}
                <AdaptiveCard
                  header={
                    <div class="flex items-center justify-between gap-2 w-full">
                      <MonoCode code={cust().code} />
                      <StatusBadge domain="customer" status={cust().status} />
                    </div>
                  }
                >
                  <div class="space-y-4">
                    <div>
                      <Heading level={2}>{cust().name}</Heading>
                      <span class="inline-flex items-center mt-1.5 px-2.5 h-6 rounded-full text-xs font-semibold bg-matcha-50 text-matcha-800 ring-1 ring-matcha-200">
                        {CATEGORY_LABELS[cust().category]}
                      </span>
                    </div>

                    <div class="space-y-3 pt-2 border-t border-matcha-100 text-sm">
                      <div class="flex items-start gap-2.5">
                        <Phone class="w-4 h-4 text-[#5F6F62] mt-0.5 shrink-0" />
                        <div class="min-w-0">
                          <Text variant="muted">WhatsApp / Telepon</Text>
                          <div class="font-mono tabular-nums font-medium text-[#131B14]">
                            {cust().phone}
                          </div>
                        </div>
                      </div>

                      <div class="flex items-start gap-2.5">
                        <Mail class="w-4 h-4 text-[#5F6F62] mt-0.5 shrink-0" />
                        <div class="min-w-0">
                          <Text variant="muted">Email</Text>
                          <div class="font-medium text-[#131B14] break-all">
                            {cust().email || '-'}
                          </div>
                        </div>
                      </div>

                      <Show when={cust().notes}>
                        <div class="pt-2 border-t border-matcha-100">
                          <Text variant="muted">Catatan</Text>
                          <Text variant="body" class="mt-0.5 text-[#435246]">
                            {cust().notes}
                          </Text>
                        </div>
                      </Show>
                    </div>
                  </div>
                </AdaptiveCard>

                {/* Daftar Multi-Alamat */}
                <div class="lg:col-span-2">
                  <AdaptiveCard
                    header={
                      <div class="flex items-center justify-between gap-2 w-full">
                        <Heading level={2} class="flex items-center gap-2">
                          <MapPin class="w-4 h-4 text-matcha-600" />
                          <span>Daftar Alamat ({cust().addresses.length})</span>
                        </Heading>
                      </div>
                    }
                  >
                    <div class="space-y-3">
                      <Show
                        when={cust().addresses.length > 0}
                        fallback={
                          <p class="text-sm text-[#5F6F62]">
                            Pelanggan belum memiliki alamat pengiriman (datang langsung).
                          </p>
                        }
                      >
                      <For each={cust().addresses}>
                        {(addr) => (
                          <div
                            class={`rounded-2xl p-4 border space-y-2 ${
                              addr.is_default
                                ? 'acrylic-tint-matcha border-matcha-300'
                                : 'bg-white/80 border-matcha-200'
                            }`}
                          >
                            <div class="flex flex-wrap items-center justify-between gap-2">
                              <div class="font-semibold text-sm text-[#131B14]">
                                {addr.label}
                              </div>
                              <Show when={addr.is_default}>
                                <span class="inline-flex items-center gap-1 px-2.5 h-6 rounded-full text-xs font-semibold bg-matcha-600 text-white">
                                  <CheckCircle2 class="w-3 h-3" />
                                  Alamat Utama
                                </span>
                              </Show>
                            </div>
                            <div class="text-sm text-[#131B14]">{addr.street}</div>
                            <div class="text-xs text-[#435246]">
                              {addr.city}, {addr.province} —{' '}
                              <span class="font-mono tabular-nums">{addr.postal_code}</span>
                            </div>
                            <div class="pt-1 text-xs text-[#5F6F62] flex flex-wrap gap-3">
                              <span>Penerima: {addr.recipient_name}</span>
                              <span class="font-mono tabular-nums">
                                Telp: {addr.recipient_phone}
                              </span>
                            </div>
                          </div>
                        )}
                      </For>
                      </Show>
                    </div>
                  </AdaptiveCard>
                </div>
              </div>
            )}
          </Show>
        </Show>
      </div>

      {/* Modal Konfirmasi Delete */}
      <AdaptiveSheetModal
        isOpen={confirmDeleteOpen()}
        onClose={() => setConfirmDeleteOpen(false)}
        title="Hapus Pelanggan"
        size="sm"
      >
        <ModalBody class="p-0">
          <Text variant="body">
            Apakah Anda yakin ingin menghapus pelanggan{' '}
            <strong class="text-[#131B14]">{detailQuery.data?.name}</strong>? Tindakan ini
            tidak dapat dibatalkan.
          </Text>
        </ModalBody>
        <ModalFooter class="px-0 pb-0 pt-3 mt-4">
          <Button
            variant="ghost"
            onClick={() => setConfirmDeleteOpen(false)}
            disabled={deleteMutation.isPending}
          >
            Batal
          </Button>
          <Button
            variant="danger"
            loading={deleteMutation.isPending}
            onClick={() => void handleConfirmDelete()}
          >
            Hapus Permanen
          </Button>
        </ModalFooter>
      </AdaptiveSheetModal>
    </AppShell>
  );
}
