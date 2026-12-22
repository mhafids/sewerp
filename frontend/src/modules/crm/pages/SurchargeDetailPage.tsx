import { createSignal, Show } from 'solid-js';
import { useNavigate, useParams } from '@solidjs/router';
import { Archive, ArchiveRestore, ArrowLeft, Edit3, Layers, Trash2 } from 'lucide-solid';
import {
  createArchiveSurchargeMutation,
  createDeleteSurchargeMutation,
  createSurchargeDetailQuery,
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
import { formatRupiah } from '@/shared/utils/currency';

export function SurchargeDetailPage() {
  const params = useParams<{ id: string }>();
  const navigate = useNavigate();

  const detailQuery = createSurchargeDetailQuery(() => params.id);
  const archiveMutation = createArchiveSurchargeMutation();
  const deleteMutation = createDeleteSurchargeMutation();
  const [confirmDeleteOpen, setConfirmDeleteOpen] = createSignal(false);

  const handleToggleArchive = async () => {
    const srg = detailQuery.data;
    if (!srg) return;
    const willArchive = srg.status !== 'archived';
    try {
      await archiveMutation.mutateAsync({ id: srg.id, archived: willArchive });
      toast.success(
        willArchive
          ? `Biaya tambahan "${srg.name}" diarsipkan.`
          : `Biaya tambahan "${srg.name}" dipulihkan.`
      );
    } catch (err) {
      if (err instanceof ProblemDetailsException) {
        toast.fromProblemDetails(err.problem);
      } else {
        toast.error('Gagal memperbarui status arsip.');
      }
    }
  };

  const handleConfirmDelete = async () => {
    const srg = detailQuery.data;
    if (!srg) return;
    try {
      await deleteMutation.mutateAsync(srg.id);
      toast.success(`Biaya tambahan "${srg.name}" berhasil dihapus.`);
      setConfirmDeleteOpen(false);
      navigate('/surcharges');
    } catch (err) {
      if (err instanceof ProblemDetailsException) {
        toast.fromProblemDetails(err.problem);
      } else {
        toast.error('Gagal menghapus biaya tambahan.');
      }
    }
  };

  return (
    <AppShell>
      <div class="w-full space-y-5 min-w-0">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-3 min-w-0">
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
                <span class="truncate">Detail Biaya tambahan</span>
              </Heading>
              <Text variant="caption">Informasi lengkap biaya tambahan global</Text>
            </div>
          </div>

          <Show when={detailQuery.data}>
            {(srg) => {
              const isArchived = () => srg().status === 'archived';
              return (
                <div class="flex flex-wrap items-center gap-2">
                  <Button
                    variant="outline"
                    size="md"
                    iconOnlyOnMobile
                    aria-label={`Edit ${srg().name}`}
                    leftIcon={<Edit3 class="w-4 h-4" />}
                    onClick={() => navigate(`/surcharges/${srg().id}/edit`)}
                  >
                    Edit
                  </Button>
                  <Button
                    variant="ghost"
                    size="md"
                    iconOnlyOnMobile
                    aria-label={isArchived() ? `Pulihkan ${srg().name}` : `Arsipkan ${srg().name}`}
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
                    aria-label={`Hapus ${srg().name}`}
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

        <Show
          when={!detailQuery.isPending}
          fallback={<ShimmerSkeleton variant="card" count={1} />}
        >
          <Show
            when={detailQuery.data}
            fallback={
              <EmptyState
                icon={<Layers class="w-6 h-6" />}
                title="Biaya tambahan Tidak Ditemukan"
                description="Data biaya tambahan tidak tersedia atau telah dihapus."
                actionLabel="Kembali ke Daftar"
                onAction={() => navigate('/surcharges')}
              />
            }
          >
            {(srg) => (
              <AdaptiveCard
                header={
                  <div class="flex flex-wrap items-center justify-between gap-2 w-full">
                    <div class="flex items-center gap-2">
                      <MonoCode code={srg().id} />
                      <StatusBadge domain="surcharge_scope" status={srg().scope} />
                    </div>
                    <StatusBadge domain="surcharge" status={srg().status} />
                  </div>
                }
              >
                <div class="space-y-4">
                  <div class="flex flex-wrap items-start justify-between gap-4">
                    <div>
                      <Text variant="muted">Nama Biaya Tambahan</Text>
                      <Heading level={2} class="mt-0.5">
                        {srg().name}
                      </Heading>
                    </div>
                    <div class="text-right">
                      <Text variant="muted">Nominal</Text>
                      <div class="text-xl font-mono font-bold tabular-nums text-matcha-800 mt-0.5">
                        {formatRupiah(srg().amount)}
                      </div>
                    </div>
                  </div>

                  <Show when={srg().description}>
                    <div class="pt-3 border-t border-dashed border-matcha-200">
                      <Text variant="muted">Deskripsi</Text>
                      <Text variant="body" class="mt-0.5 text-[#435246]">
                        {srg().description}
                      </Text>
                    </div>
                  </Show>
                </div>
              </AdaptiveCard>
            )}
          </Show>
        </Show>
      </div>

      <AdaptiveSheetModal
        isOpen={confirmDeleteOpen()}
        onClose={() => setConfirmDeleteOpen(false)}
        title="Hapus Biaya tambahan"
        size="sm"
      >
        <ModalBody class="p-0">
          <Text variant="body">
            Peringatan: Apakah Anda yakin ingin menghapus biaya tambahan{' '}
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
