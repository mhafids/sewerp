import { createMemo, createSignal, For, Show } from 'solid-js';
import { useNavigate, useParams } from '@solidjs/router';
import {
  Archive,
  ArchiveRestore,
  ArrowLeft,
  Edit3,
  Eye,
  FileText,
  Image as ImageIcon,
  Layers,
  Tags,
  Trash2,
  Users,
} from 'lucide-solid';
import {
  createArchivePriceListMutation,
  createAssetAccessLink,
  createDeletePriceListMutation,
  createPriceListDetailQuery,
  createSurchargeLookupQuery,
  type PriceListDetailItem,
} from '@/shared/APIs';
import { ProblemDetailsException } from '@/shared/APIs/types';
import {
  AdaptiveCard,
  AdaptiveSheetModal,
  AppShell,
  Button,
  EmptyState,
  Heading,
  InfiniteScrollView,
  MockupPreviewModal,
  ModalBody,
  ModalFooter,
  MonoCode,
  ShimmerSkeleton,
  StatusBadge,
  Text,
  toast,
  type MockupPreviewTarget,
} from '@/shared/components';
import { formatRupiah } from '@/shared/utils/currency';

const DETAIL_BATCH_SIZE = 10;

export function PriceListDetailPage() {
  const params = useParams<{ id: string }>();
  const navigate = useNavigate();

  const detailQuery = createPriceListDetailQuery(() => params.id);
  const sizeSurchargesQuery = createSurchargeLookupQuery(() => 'per_size');
  const itemSurchargesQuery = createSurchargeLookupQuery(() => 'per_item');
  const archiveMutation = createArchivePriceListMutation();
  const deleteMutation = createDeletePriceListMutation();

  const [confirmDeleteOpen, setConfirmDeleteOpen] = createSignal(false);
  const [previewMockup, setPreviewMockup] = createSignal<MockupPreviewTarget | null>(null);
  const [visibleCount, setVisibleCount] = createSignal(DETAIL_BATCH_SIZE);

  type ResolvedSurcharge = { id: string; name: string; scope: string; amount: number };

  const surchargeMap = createMemo(() => {
    const map = new Map<string, ResolvedSurcharge>();
    for (const s of [...(sizeSurchargesQuery.data ?? []), ...(itemSurchargesQuery.data ?? [])]) {
      map.set(s.id, s);
    }
    for (const item of detailQuery.data?.items ?? []) {
      for (const s of item.surcharges ?? []) {
        map.set(s.id, s);
      }
    }
    return map;
  });

  const resolveItemSurcharges = (
    item: PriceListDetailItem,
    scope: 'per_size' | 'per_item'
  ): ResolvedSurcharge[] => {
    const lookup = surchargeMap();
    const resolved: ResolvedSurcharge[] = [];
    for (const sid of item.surcharge_ids) {
      const found = lookup.get(sid) ?? item.surcharges?.find((s) => s.id === sid);
      if (found && found.scope === scope) resolved.push(found);
    }
    return resolved;
  };

  const sumAmount = (items: ResolvedSurcharge[]) =>
    items.reduce((total, item) => total + item.amount, 0);

  const handlePreviewMockup = async (m: { asset_id?: string; file_name: string; mime_type: 'image/webp' | 'application/pdf'; url: string }) => {
    if (m.asset_id) {
      try {
        const link = await createAssetAccessLink(m.asset_id, 'view');
        setPreviewMockup({ ...m, url: link.url });
        return;
      } catch {
        // fallback to stored URL
      }
    }
    setPreviewMockup(m);
  };

  const handleToggleArchive = async () => {
    const pl = detailQuery.data;
    if (!pl) return;
    const willArchive = pl.status !== 'archived';
    try {
      await archiveMutation.mutateAsync({ id: pl.id, archived: willArchive });
      toast.success(
        willArchive
          ? `Daftar harga "${pl.name}" berhasil diarsipkan.`
          : `Daftar harga "${pl.name}" berhasil dipulihkan.`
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
    const pl = detailQuery.data;
    if (!pl) return;
    try {
      await deleteMutation.mutateAsync(pl.id);
      toast.success(`Daftar harga "${pl.name}" berhasil dihapus.`);
      setConfirmDeleteOpen(false);
      navigate('/price-lists');
    } catch (err) {
      if (err instanceof ProblemDetailsException) {
        toast.fromProblemDetails(err.problem);
      } else {
        toast.error('Gagal menghapus daftar harga.');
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
              aria-label="Kembali ke daftar harga"
              onClick={() => navigate('/price-lists')}
              class="px-2.5"
            >
              <ArrowLeft class="w-4 h-4" />
            </Button>
            <div class="min-w-0">
              <Heading level={1} class="flex items-center gap-2">
                <Tags class="w-6 h-6 text-matcha-600 shrink-0" />
                <span class="truncate">Detail Daftar Harga</span>
              </Heading>
              <Text variant="caption">Rincian harga item, mockup, dan biaya per size/item</Text>
            </div>
          </div>

          <Show when={detailQuery.data}>
            {(pl) => {
              const isArchived = () => pl().status === 'archived';
              return (
                <div class="flex flex-wrap items-center gap-2">
                  <Button
                    variant="outline"
                    size="md"
                    iconOnlyOnMobile
                    aria-label={`Edit ${pl().name}`}
                    leftIcon={<Edit3 class="w-4 h-4" />}
                    onClick={() => navigate(`/price-lists/${pl().id}/edit`)}
                  >
                    Edit
                  </Button>
                  <Button
                    variant="ghost"
                    size="md"
                    iconOnlyOnMobile
                    aria-label={isArchived() ? `Pulihkan ${pl().name}` : `Arsipkan ${pl().name}`}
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
                    aria-label={`Hapus ${pl().name}`}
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

        {/* Content */}
        <Show
          when={!detailQuery.isPending}
          fallback={<ShimmerSkeleton variant="card" count={2} />}
        >
          <Show
            when={detailQuery.data}
            fallback={
              <EmptyState
                icon={<Tags class="w-6 h-6" />}
                title="Daftar Harga Tidak Ditemukan"
                description="Data daftar harga tidak tersedia atau telah dihapus."
                actionLabel="Kembali ke Daftar"
                onAction={() => navigate('/price-lists')}
              />
            }
          >
            {(pl) => {
              const visibleItems = createMemo(() =>
                pl().items.slice(0, visibleCount())
              );
              const hasMoreItems = () => visibleCount() < pl().items.length;

              return (
                <div class="grid grid-cols-1 xl:grid-cols-12 gap-5 items-start">
                  {/* Main Info */}
                  <div class="xl:col-span-4">
                    <AdaptiveCard
                      header={
                        <div class="flex items-center justify-between gap-2 w-full">
                          <MonoCode code={pl().code} />
                          <StatusBadge domain="price_list" status={pl().status} />
                        </div>
                      }
                    >
                      <div class="space-y-4">
                        <Heading level={2}>{pl().name}</Heading>

                        <div class="p-3 rounded-xl bg-matcha-50/70 border border-matcha-200 space-y-1">
                          <div class="flex items-center gap-1.5 text-xs text-[#5F6F62]">
                            <Users class="w-3.5 h-3.5 text-matcha-600" />
                            <span>Pelanggan</span>
                          </div>
                          <div class="font-semibold text-sm text-[#131B14]">
                            {pl().customer_name}
                          </div>
                          <MonoCode code={pl().customer_code} class="text-xs" />
                        </div>

                        <Show when={pl().description}>
                          <div class="pt-2 border-t border-matcha-100">
                            <Text variant="muted">Deskripsi</Text>
                            <Text variant="body" class="mt-0.5 text-[#435246]">
                              {pl().description}
                            </Text>
                          </div>
                        </Show>
                      </div>
                    </AdaptiveCard>
                  </div>

                  {/* Detail Items with Infinite Scroll if >10 items */}
                  <div class="xl:col-span-8">
                    <AdaptiveCard
                      header={
                        <Heading level={2}>
                          Daftar Item ({pl().items.length})
                        </Heading>
                      }
                    >
                      <InfiniteScrollView
                        items={visibleItems()}
                        hasMore={hasMoreItems()}
                        showManualTrigger
                        loadMoreLabel="Muat Produk Lainnya"
                        onLoadMore={() => {
                          setVisibleCount((c) => c + DETAIL_BATCH_SIZE);
                        }}
                        endMessage={
                          pl().items.length > DETAIL_BATCH_SIZE
                            ? `Semua ${pl().items.length} item telah ditampilkan`
                            : null
                        }
                        renderItem={(item, idx) => {
                          const perSize = resolveItemSurcharges(item, 'per_size');
                          const perItem = resolveItemSurcharges(item, 'per_item');
                          const totalPerItem = sumAmount(perItem);
                          const totalPerSize = sumAmount(perSize);
                          const sortedTiers = [...item.tiers].sort(
                            (a, b) => a.min_qty - b.min_qty
                          );
                          const basePrice = sortedTiers[0]?.unit_price ?? 0;
                          const grandTotal = basePrice + totalPerItem + totalPerSize;

                          return (
                          <div class={idx > 0 ? 'pt-4 border-t border-dashed border-matcha-200 space-y-3' : 'space-y-3'}>
                            <div class="flex flex-wrap items-start justify-between gap-2">
                              <div class="min-w-0">
                                <div class="flex flex-wrap items-center gap-2">
                                  <MonoCode code={item.sku} class="text-xs" />
                                  <span class="text-xs text-[#5F6F62] tabular-nums">
                                    {sortedTiers.length} tier harga
                                  </span>
                                </div>
                                <div class="font-semibold text-base text-[#131B14] mt-1">
                                  {item.item_name}
                                </div>
                              </div>
                              <div class="text-right">
                                <Text variant="muted">Harga Dasar</Text>
                                <div class="text-base font-mono font-bold tabular-nums text-matcha-800">
                                  {formatRupiah(basePrice)}
                                </div>
                              </div>
                            </div>

                            <div class="rounded-lg border border-matcha-200 bg-matcha-50/40 p-2.5 space-y-1">
                              <div class="flex items-center justify-between text-[11px] font-semibold uppercase tracking-wide text-[#5F6F62]">
                                <span>Berlaku untuk</span>
                                <span>Harga Satuan</span>
                              </div>
                              <For each={sortedTiers}>
                                {(tier, tierIdx) => {
                                  const nextTier = sortedTiers[tierIdx() + 1];
                                  return (
                                    <div class="flex items-center justify-between text-xs">
                                      <span class="text-[#435246] tabular-nums">
                                        {nextTier
                                          ? `${tier.min_qty}–${nextTier.min_qty - 1}`
                                          : `${tier.min_qty}+`}
                                      </span>
                                      <span class="font-mono tabular-nums text-[#131B14]">
                                        {formatRupiah(tier.unit_price)}
                                      </span>
                                    </div>
                                  );
                                }}
                              </For>
                            </div>

                            <Text variant="body" class="text-sm text-[#435246]">
                              {item.description}
                            </Text>

                            <div class="border-t border-dashed border-matcha-200 pt-2.5 space-y-2">
                              <Show
                                when={item.mockups.length > 0}
                                fallback={
                                  <span class="text-xs text-[#5F6F62]">
                                    Tidak ada mockup
                                  </span>
                                }
                              >
                                <div class="flex flex-wrap items-center gap-2">
                                  <For each={item.mockups}>
                                    {(m) => (
                                      <Button
                                        type="button"
                                        variant="outline"
                                        size="sm"
                                        leftIcon={
                                          m.mime_type === 'application/pdf' ? (
                                            <FileText class="w-3.5 h-3.5 text-sakura-600" />
                                          ) : (
                                            <ImageIcon class="w-3.5 h-3.5 text-matcha-600" />
                                          )
                                        }
                                        rightIcon={<Eye class="w-3.5 h-3.5" />}
                                        onClick={() => void handlePreviewMockup(m)}
                                      >
                                        {m.file_name}
                                      </Button>
                                    )}
                                  </For>
                                </div>
                              </Show>
                            </div>

                            <Show
                              when={perSize.length > 0 || perItem.length > 0}
                              fallback={
                                <div class="border-t border-dashed border-matcha-200 pt-2.5">
                                  <span class="text-xs text-[#5F6F62]">
                                    Tidak ada biaya tambahan
                                  </span>
                                </div>
                              }
                            >
                              <div class="border-t border-dashed border-matcha-200 pt-2.5 space-y-2.5">
                                <div class="flex items-center gap-1.5 text-xs font-semibold text-[#435246]">
                                  <Layers class="w-3.5 h-3.5 text-matcha-600" />
                                  <span>Biaya tambahan</span>
                                </div>

                                <Show when={perSize.length > 0}>
                                  <div class="space-y-1">
                                    <div class="text-[11px] font-semibold uppercase tracking-wide text-[#5F6F62]">
                                      Per Size
                                    </div>
                                    <For each={perSize}>
                                      {(srg) => (
                                        <div class="flex items-center justify-between text-xs">
                                          <span class="font-medium text-[#131B14]">
                                            {srg.name}
                                          </span>
                                          <span class="font-mono tabular-nums text-[#435246]">
                                            +{formatRupiah(srg.amount)}
                                          </span>
                                        </div>
                                      )}
                                    </For>
                                  </div>
                                </Show>

                                <Show when={perItem.length > 0}>
                                  <div class="space-y-1">
                                    <div class="text-[11px] font-semibold uppercase tracking-wide text-[#5F6F62]">
                                      Per Item
                                    </div>
                                    <For each={perItem}>
                                      {(srg) => (
                                        <div class="flex items-center justify-between text-xs">
                                          <span class="font-medium text-[#131B14]">
                                            {srg.name}
                                          </span>
                                          <span class="font-mono tabular-nums text-[#435246]">
                                            +{formatRupiah(srg.amount)}
                                          </span>
                                        </div>
                                      )}
                                    </For>
                                  </div>
                                </Show>

                                <div class="rounded-lg bg-matcha-50/70 border border-matcha-200 px-2.5 py-2 space-y-1 text-xs">
                                  <div class="flex items-center justify-between text-[#5F6F62]">
                                    <span>Harga dasar (tier 1)</span>
                                    <span class="font-mono tabular-nums">
                                      {formatRupiah(basePrice)}
                                    </span>
                                  </div>
                                  <div class="flex items-center justify-between text-[#5F6F62]">
                                    <span>Total biaya per produk</span>
                                    <span class="font-mono tabular-nums">
                                      +{formatRupiah(totalPerItem)}
                                    </span>
                                  </div>
                                  <div class="flex items-center justify-between text-[#5F6F62]">
                                    <span>Total biaya per ukuran</span>
                                    <span class="font-mono tabular-nums">
                                      +{formatRupiah(totalPerSize)}
                                    </span>
                                  </div>
                                  <div class="flex items-center justify-between pt-1 border-t border-matcha-200 font-semibold text-[#131B14]">
                                    <span>Total potensial</span>
                                    <span class="font-mono tabular-nums">
                                      {formatRupiah(grandTotal)}
                                    </span>
                                  </div>
                                </div>
                                <p class="text-[11px] text-[#5F6F62]">
                                  Total potensial menggabungkan harga dasar, biaya per item,
                                  dan seluruh biaya per size. Harga final mengikuti ukuran yang
                                  dipilih saat pesanan.
                                </p>
                              </div>
                            </Show>
                          </div>
                          );
                        }}
                      />
                    </AdaptiveCard>
                  </div>
                </div>
              );
            }}
          </Show>
        </Show>
      </div>

      {/* Delete Confirmation */}
      <AdaptiveSheetModal
        isOpen={confirmDeleteOpen()}
        onClose={() => setConfirmDeleteOpen(false)}
        title="Hapus Daftar Harga"
        size="sm"
      >
        <ModalBody class="p-0">
          <Text variant="body">
            Peringatan: Apakah Anda yakin ingin menghapus daftar harga{' '}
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

      <MockupPreviewModal
        mockup={previewMockup()}
        onClose={() => setPreviewMockup(null)}
      />
    </AppShell>
  );
}
