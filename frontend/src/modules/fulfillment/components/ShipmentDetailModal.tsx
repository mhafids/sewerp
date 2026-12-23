import { createSignal, For, Show } from 'solid-js';
import { Copy, Printer } from 'lucide-solid';
import type { CourierShipment } from '@/shared/APIs';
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
