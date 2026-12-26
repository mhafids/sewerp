import { createSignal, For, Show } from 'solid-js';
import { Copy, Printer, RefreshCw } from 'lucide-solid';
import { createRefreshShipmentTrackingMutation, type BiteshipTracking, type CourierShipment } from '@/shared/APIs';
import {
  AdaptiveSheetModal,
  Button,
  MockupPreviewModal,
  ModalBody,
  ModalFooter,
  MonoCode,
  StatusBadge,
  Text,
  toast,
  type MockupPreviewTarget,
} from '@/shared/components';
import { formatDateTimeIndo } from '@/shared/utils/date';

export interface ShipmentDetailModalProps {
  shipment: CourierShipment | null;
  onClose: () => void;
  onUpdated?: (updated: CourierShipment) => void;
}

export function ShipmentDetailModal(props: ShipmentDetailModalProps) {
  const [previewTarget, setPreviewTarget] = createSignal<MockupPreviewTarget | null>(null);
  const [tracking, setTracking] = createSignal<BiteshipTracking | null>(null);
  const [trackingLoading, setTrackingLoading] = createSignal(false);
  const trackingMutation = createRefreshShipmentTrackingMutation();
  const handleRefreshTracking = async () => {
    const shipment = props.shipment;
    if (!shipment) return;
    setTrackingLoading(true);
    try {
      const res = await trackingMutation.mutateAsync(shipment.id);
      setTracking(res);
      toast.success('Status resi diperbarui.');
    } catch (err: any) {
      toast.error(err?.problem?.detail || 'Gagal cek resi. Coba lagi beberapa saat.');
    } finally {
      setTrackingLoading(false);
    }
  };

  const handleCopyAwb = async (code: string) => {
    try {
      await navigator.clipboard.writeText(code);
      toast.success('Nomor resi disalin.');
    } catch {
      toast.error('Gagal menyalin nomor resi.');
    }
  };

  return (
    <>
      <AdaptiveSheetModal
        isOpen={Boolean(props.shipment)}
        onClose={props.onClose}
        title={`Detail Pengiriman & Bukti Resi`}
        size="lg"
      >
        <Show when={props.shipment} keyed>
          {(shipment) => (
            <div>
              <ModalBody class="p-0 space-y-4">
                {/* Summary */}
                <div class="rounded-xl bg-matcha-50 ring-1 ring-matcha-200 p-3.5 space-y-2">
                  <div class="flex items-center justify-between gap-2 flex-wrap">
                    <div class="flex items-center gap-2">
                      <MonoCode code={shipment.order_number} class="text-sm" />
                      <StatusBadge domain="shipment" status={shipment.current_status} />
                    </div>
                  </div>
                  <div class="text-sm text-[#435246]">
                    <span class="font-semibold text-[#131B14]">{shipment.recipient_name}</span>
                    {' — '}
                    {shipment.destination}
                  </div>
                  <div class="text-xs text-[#5F6F62] flex flex-wrap items-center gap-x-2 gap-y-1">
                    <span>Dikirim {formatDateTimeIndo(shipment.shipped_at)}</span>
                    <Show when={shipment.courier_name || shipment.service_name}>
                      <span>&bull;</span>
                      <span class="font-semibold text-[#131B14]">
                        {shipment.courier_name || shipment.delivery_method}
                        {shipment.service_name ? ` — ${shipment.service_name}` : ''}
                      </span>
                    </Show>
                  </div>
                </div>

                {/* Packages */}
                <Show when={(shipment.packages?.length ?? 0) > 0}>
                  <div>
                    <Text variant="caption" class="mb-2">
                      Rincian Paket / Koli ({shipment.packages!.length})
                    </Text>
                    <div class="space-y-2">
                      <For each={shipment.packages}>
                        {(pkg) => (
                          <div class="rounded-lg border border-slate-200 p-2.5 text-xs flex items-start justify-between gap-2">
                            <div class="min-w-0">
                              <div class="font-semibold text-[#131B14]">
                                {pkg.package_code || `Koli #${pkg.package_number}`} — {pkg.quantity} pcs
                              </div>
                              <div class="text-[#5F6F62] mt-0.5">{pkg.contents_summary}</div>
                              <div class="text-[11px] text-[#5F6F62] mt-0.5">
                                {(pkg.weight_grams / 1000).toFixed(1)} kg
                                <Show when={pkg.dimensions_cm}> &bull; {pkg.dimensions_cm} cm</Show>
                              </div>
                            </div>
                            <StatusBadge domain="shipment" status={pkg.current_status} />
                          </div>
                        )}
                      </For>
                    </div>
                  </div>
                </Show>

                {/* AWB & Receipt Proof Photos (read-only) */}
                <div class="rounded-xl border border-slate-200 p-3.5 space-y-3 bg-white">
                  <div class="flex items-center justify-between gap-2">
                    <div>
                      <Text variant="caption" class="mb-0.5">
                        Nomor Resi / AWB
                      </Text>
                      <div class="font-mono text-sm font-semibold text-[#131B14]">
                        {shipment.tracking_number || '-'}
                      </div>
                    </div>
                    <Show when={shipment.tracking_number?.trim()}>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        leftIcon={<Copy class="w-3.5 h-3.5" />}
                        onClick={() => void handleCopyAwb(shipment.tracking_number!.trim())}
                      >
                        Salin
                      </Button>
                    </Show>
                  </div>

                  <Show when={(shipment.receipt_photos?.length ?? 0) > 0}>
                    <div>
                      <Text variant="caption" class="mb-1.5">
                        Foto Bukti Resi ({shipment.receipt_photos!.length})
                      </Text>
                      <div class="grid grid-cols-3 sm:grid-cols-5 gap-2">
                        <For each={shipment.receipt_photos}>
                          {(photo) => (
                            <button
                              type="button"
                              onClick={() =>
                                setPreviewTarget({
                                  asset_id: photo.asset_id,
                                  file_name: photo.file_name,
                                  mime_type: photo.mime_type,
                                  url: photo.url,
                                })
                              }
                              class="group relative aspect-square rounded-lg overflow-hidden border border-slate-200 bg-slate-50 hover:ring-2 hover:ring-matcha-500 transition"
                            >
                              <img
                                src={photo.url}
                                alt={photo.file_name}
                                class="w-full h-full object-cover"
                              />
                            </button>
                          )}
                        </For>
                      </div>
                    </div>
                  </Show>
                </div>

                {/* Cek resi (Biteship / KALOG) */}
                <div class="rounded-xl border border-slate-200 p-3.5 space-y-3 bg-white">
                  <div class="flex items-center justify-between gap-2">
                    <div>
                      <Text variant="caption" class="mb-0.5">Lacak Pengiriman</Text>
                      <div class="text-xs text-[#5F6F62]">
                        {(() => {
                          const isKalog =
                            shipment.courier_code?.toUpperCase() === 'KLG' ||
                            (shipment.courier_name ?? '').toUpperCase().includes('KALOG');
                          const provider = isKalog ? 'KALOG' : 'Biteship';
                          return shipment.tracking_available === false
                            ? `Kurir ini belum mendukung cek resi via ${provider}.`
                            : `Cek status terbaru via ${provider}.`;
                        })()}
                      </div>
                    </div>
                    <Show when={shipment.tracking_available !== false}>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        loading={trackingLoading()}
                        leftIcon={<RefreshCw class="w-3.5 h-3.5" />}
                        onClick={() => void handleRefreshTracking()}
                      >
                        Cek Resi
                      </Button>
                    </Show>
                  </div>
                  <Show when={tracking()}>
                    {(tr) => (
                      <div class="space-y-2">
                        <div class="text-xs text-[#435246]">
                          Status: <strong class="text-[#131B14]">{tr().status}</strong>
                          <Show when={tr().driver_name}> · Kurir: {tr().driver_name}</Show>
                        </div>
                        <Show
                          when={(tr().history?.length ?? 0) > 0}
                          fallback={<p class="text-xs text-[#5F6F62]">Belum ada riwayat perjalanan.</p>}
                        >
                          <ol class="space-y-2 border-l border-matcha-200 pl-3">
                            <For each={[...tr().history].reverse()}>
                              {(ev) => (
                                <li class="text-xs">
                                  <div class="font-semibold text-[#131B14]">{ev.status}</div>
                                  <div class="text-[#435246]">{ev.note}</div>
                                  <div class="text-[11px] text-[#5F6F62]">{ev.updated_at}</div>
                                </li>
                              )}
                            </For>
                          </ol>
                        </Show>
                      </div>
                    )}
                  </Show>
                </div>
              </ModalBody>
              <ModalFooter class="px-0 pb-0 pt-3 mt-4 flex items-center justify-between gap-2">
                <a
                  href={`/shipments/${shipment.id}/print/delivery-note`}
                  target="_blank"
                  class="inline-flex items-center gap-1.5 text-xs font-semibold text-indigo-600 hover:text-indigo-800"
                >
                  <Printer class="w-3.5 h-3.5" />
                  Cetak Surat Jalan
                </a>
                <Button type="button" variant="ghost" onClick={props.onClose}>
                  Tutup
                </Button>
              </ModalFooter>
            </div>
          )}
        </Show>
      </AdaptiveSheetModal>

      <MockupPreviewModal
        mockup={previewTarget()}
        onClose={() => setPreviewTarget(null)}
      />
    </>
  );
}
