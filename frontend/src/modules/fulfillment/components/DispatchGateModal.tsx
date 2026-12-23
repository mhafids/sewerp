import { createMemo, createSignal, For, Show } from 'solid-js';
import { Modal } from '@/shared/components/ui/Modal';
import { Button } from '@/shared/components/ui/Button';
import { Input } from '@/shared/components/ui/Input';
import { MockupPreviewModal, type MockupPreviewTarget } from '@/shared/components';
import { OrderDetail } from '@/modules/ordering/types/order.types';
import {
  createMultiPackageShipmentsMutation,
  createSearchActiveCouriersQuery,
  type Courier,
  type CourierService,
  type CreateShipmentPackageInput,
  type DeliveryMethod,
  type ShipmentReceiptPhoto,
} from '@/shared/APIs';
import { ReceiptProofUploader } from './ReceiptProofUploader';
import { formatRupiah } from '@/shared/utils/currency';
import { useToast } from '@/shared/hooks/useToast';
import { Check, Lock, Plus, Trash2, Truck } from 'lucide-solid';

interface DispatchGateModalProps {
  isOpen: boolean;
  onClose: () => void;
  order: OrderDetail | undefined;
  onSuccess: () => void;
}

interface PackageDraft {
  package_code: string;
  contents_summary: string;
  quantity: number;
  weight_grams: number;
  dimensions_cm: string;
}

interface ShipmentDraft {
  delivery_method: DeliveryMethod;
  courier_id: string;
  service_id: string;
  tracking_number: string;
  receipt_photos: ShipmentReceiptPhoto[];
  shipping_cost: number;
  recipient_name: string;
  destination: string;
  recipient_address: string;
  recipient_phone: string;
  packages: PackageDraft[];
}

function createEmptyPackage(idx: number): PackageDraft {
  return {
    package_code: `KOLI-${idx + 1}`,
    contents_summary: '',
    quantity: 1,
    weight_grams: 1000,
    dimensions_cm: '',
  };
}

function createEmptyShipment(order?: OrderDetail): ShipmentDraft {
  return {
    delivery_method: 'third_party_courier',
    courier_id: '',
    service_id: '',
    tracking_number: '',
    receipt_photos: [],
    shipping_cost: 0,
    recipient_name: order?.customer_name_snapshot ?? '',
    destination: '',
    recipient_address: '',
    recipient_phone: '',
    packages: [createEmptyPackage(0)],
  };
}

export function DispatchGateModal(props: DispatchGateModalProps) {
  const toast = useToast();
  const isPaid = () => (props.order?.paid_amount || 0) >= (props.order?.total_amount || 0);

  const couriersQuery = createSearchActiveCouriersQuery();
  const createBatchMutation = createMultiPackageShipmentsMutation();

  const [shipments, setShipments] = createSignal<ShipmentDraft[]>([createEmptyShipment(props.order)]);
  const [loading, setLoading] = createSignal(false);
  const [previewTarget, setPreviewTarget] = createSignal<MockupPreviewTarget | null>(null);

  const activeCouriers = createMemo<Courier[]>(() => couriersQuery.data ?? []);

  const servicesForCourier = (courierId: string): CourierService[] => {
    const c = activeCouriers().find((item) => item.id === courierId);
    return (c?.services ?? []).filter((s) => s.status === 'active');
  };

  const updateShipmentField = <K extends keyof ShipmentDraft>(
    idx: number,
    key: K,
    value: ShipmentDraft[K]
  ) => {
    setShipments((prev) =>
      prev.map((item, i) => {
        if (i !== idx) return item;
        const next = { ...item, [key]: value };
        if (key === 'courier_id') {
          const svcs = servicesForCourier(String(value));
          next.service_id = svcs[0]?.id ?? '';
        }
        return next;
      })
    );
  };

  const addShipment = () => {
    setShipments((prev) => [...prev, createEmptyShipment(props.order)]);
  };

  const removeShipment = (idx: number) => {
    setShipments((prev) => (prev.length > 1 ? prev.filter((_, i) => i !== idx) : prev));
  };

  const addPackage = (shipIdx: number) => {
    setShipments((prev) =>
      prev.map((s, i) =>
        i === shipIdx
          ? { ...s, packages: [...s.packages, createEmptyPackage(s.packages.length)] }
          : s
      )
    );
  };

  const removePackage = (shipIdx: number, pkgIdx: number) => {
    setShipments((prev) =>
      prev.map((s, i) =>
        i === shipIdx && s.packages.length > 1
          ? { ...s, packages: s.packages.filter((_, pi) => pi !== pkgIdx) }
          : s
      )
    );
  };

  const updatePackageField = <K extends keyof PackageDraft>(
    shipIdx: number,
    pkgIdx: number,
    key: K,
    value: PackageDraft[K]
  ) => {
    setShipments((prev) =>
      prev.map((s, si) =>
        si === shipIdx
          ? {
              ...s,
              packages: s.packages.map((p, pi) => (pi === pkgIdx ? { ...p, [key]: value } : p)),
            }
          : s
      )
    );
  };

  const totalShippingCost = createMemo(() =>
    shipments().reduce((acc, s) => acc + (s.shipping_cost || 0), 0)
  );
  const totalPackagesCount = createMemo(() =>
    shipments().reduce((acc, s) => acc + s.packages.length, 0)
  );

  const handleSubmit = async (e: Event) => {
    e.preventDefault();
    if (!isPaid()) {
      toast.error('Gerbang Terkunci', 'Pesanan belum lunas. Tidak dapat menerbitkan surat jalan.');
      return;
    }
    if (!props.order) return;

    for (let i = 0; i < shipments().length; i++) {
      const s = shipments()[i];
      if (s.delivery_method === 'third_party_courier') {
        if (s.tracking_number.trim().length < 4) {
          toast.error('Validasi Gagal', `Pengiriman #${i + 1}: Nomor Resi / AWB wajib diisi (minimal 4 karakter).`);
          return;
        }
        if (s.receipt_photos.length < 1) {
          toast.error('Validasi Gagal', `Pengiriman #${i + 1}: Minimal 1 foto bukti resi wajib diunggah untuk ekspedisi logistik.`);
          return;
        }
      }
      if (s.receipt_photos.length > 5) {
        toast.error('Validasi Gagal', `Pengiriman #${i + 1}: Maksimal 5 foto bukti resi.`);
        return;
      }
    }

    setLoading(true);
    try {
      await createBatchMutation.mutateAsync({
        order_number: props.order.order_number,
        shipments: shipments().map((s) => ({
          delivery_method: s.delivery_method,
          courier_id: s.delivery_method === 'third_party_courier' ? s.courier_id || undefined : undefined,
          service_id: s.delivery_method === 'third_party_courier' ? s.service_id || undefined : undefined,
          tracking_number:
            s.delivery_method === 'third_party_courier' ? s.tracking_number.trim() || undefined : undefined,
          receipt_photos: s.receipt_photos,
          shipping_cost: s.shipping_cost || 0,
          recipient_name: s.recipient_name.trim() || props.order!.customer_name_snapshot,
          recipient_address: s.recipient_address.trim() || undefined,
          recipient_phone: s.recipient_phone.trim() || undefined,
          destination: s.destination.trim(),
          packages: s.packages.map(
            (p): CreateShipmentPackageInput => ({
              package_code: p.package_code.trim() || undefined,
              contents_summary: p.contents_summary.trim(),
              quantity: Math.max(1, p.quantity || 1),
              weight_grams: Math.max(0, p.weight_grams || 0),
              dimensions_cm: p.dimensions_cm.trim() || undefined,
            })
          ),
        })),
      });

      toast.success(
        'Pengiriman Diterbitkan',
        `${shipments().length} pengiriman (${totalPackagesCount()} koli) berhasil dibuat.`
      );
      props.onSuccess();
      props.onClose();
    } catch (err: any) {
      toast.error('Gagal', err?.problem?.detail || 'Gagal membuat pengiriman multi-paket.');
    } finally {
      setLoading(false);
    }
  };

  return (
    <Modal
      isOpen={props.isOpen}
      onClose={props.onClose}
      title="Penerbitan Pengiriman Multi-Paket & Surat Jalan"
      description="Gerbang Logistik: Memeriksa kelulusan QC 100% dan Pelunasan Tagihan 100%"
      maxWidth="2xl"
    >
      <form onSubmit={handleSubmit} class="space-y-4 max-h-[75vh] overflow-y-auto pr-1">
        {/* Release Gate Checklist Box */}
        <div class="p-3.5 bg-slate-50 border border-slate-200 rounded-xl space-y-1.5 text-xs">
          <div class="font-bold text-slate-800">Verifikasi Syarat Pengiriman (Dual-Gate):</div>
          <div class="flex items-center gap-2 text-emerald-700 font-semibold">
            <Check class="w-4 h-4" /> 100% Item Selesai Produksi & Lolos QC
          </div>
          <div class={`flex items-center gap-2 font-semibold ${isPaid() ? 'text-emerald-700' : 'text-rose-600'}`}>
            {isPaid() ? <Check class="w-4 h-4" /> : <Lock class="w-4 h-4" />}
            Pelunasan Tagihan 100% ({formatRupiah(props.order?.paid_amount || 0)} / {formatRupiah(props.order?.total_amount || 0)})
          </div>
        </div>

        <div class="flex items-center justify-between">
          <div class="text-xs text-slate-600">
            Total: <strong>{shipments().length}</strong> pengiriman &bull;{' '}
            <strong>{totalPackagesCount()}</strong> koli &bull; Ongkir{' '}
            <strong>{formatRupiah(totalShippingCost())}</strong>
          </div>
          <Button type="button" variant="secondary" size="sm" onClick={addShipment}>
            <Plus class="w-3.5 h-3.5 mr-1" /> Split Pengiriman
          </Button>
        </div>

        <For each={shipments()}>
          {(ship, sIdx) => (
            <div class="p-4 border border-slate-200 rounded-xl space-y-3 bg-white">
              <div class="flex items-center justify-between border-b border-slate-100 pb-2">
                <span class="text-sm font-bold text-slate-900">Pengiriman #{sIdx() + 1}</span>
                <Show when={shipments().length > 1}>
                  <button
                    type="button"
                    onClick={() => removeShipment(sIdx())}
                    class="text-xs text-rose-600 hover:text-rose-700 inline-flex items-center gap-1"
                  >
                    <Trash2 class="w-3.5 h-3.5" /> Hapus
                  </button>
                </Show>
              </div>

              <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div>
                  <label class="text-xs font-medium text-slate-700 block mb-1">Metode Pengiriman *</label>
                  <select
                    class="w-full h-10 px-3 text-sm bg-white border border-slate-300 rounded-lg"
                    value={ship.delivery_method}
                    onChange={(e) =>
                      updateShipmentField(sIdx(), 'delivery_method', e.currentTarget.value as DeliveryMethod)
                    }
                  >
                    <option value="third_party_courier">Ekspedisi Logistik</option>
                    <option value="workshop_driver">Kurir Internal Bengkel</option>
                    <option value="self_pickup">Diambil Sendiri</option>
                  </select>
                </div>

                <Input
                  label="Ongkos Kirim (Rp)"
                  type="number"
                  min="0"
                  value={ship.shipping_cost}
                  onInput={(e) => updateShipmentField(sIdx(), 'shipping_cost', parseInt(e.currentTarget.value, 10) || 0)}
                />
              </div>

              <Show when={ship.delivery_method === 'third_party_courier'}>
                <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
                  <div>
                    <label class="text-xs font-medium text-slate-700 block mb-1">Kurir Ekspedisi *</label>
                    <select
                      class="w-full h-10 px-3 text-sm bg-white border border-slate-300 rounded-lg"
                      value={ship.courier_id}
                      onChange={(e) => updateShipmentField(sIdx(), 'courier_id', e.currentTarget.value)}
                      required
                    >
                      <option value="">-- Pilih Kurir --</option>
                      <For each={activeCouriers()}>
                        {(c) => (
                          <option value={c.id}>
                            {c.name} ({c.code})
                          </option>
                        )}
                      </For>
                    </select>
                  </div>

                  <div>
                    <label class="text-xs font-medium text-slate-700 block mb-1">Paket Layanan *</label>
                    <select
                      class="w-full h-10 px-3 text-sm bg-white border border-slate-300 rounded-lg"
                      value={ship.service_id}
                      onChange={(e) => updateShipmentField(sIdx(), 'service_id', e.currentTarget.value)}
                      disabled={!ship.courier_id}
                      required
                    >
                      <option value="">-- Pilih Layanan --</option>
                      <For each={servicesForCourier(ship.courier_id)}>
                        {(srv) => (
                          <option value={srv.id}>
                            {srv.name} {srv.sla_label ? `(${srv.sla_label})` : ''}
                          </option>
                        )}
                      </For>
                    </select>
                  </div>

                  <Input
                    label="Nomor Resi / Waybill *"
                    placeholder="JNE2606123456"
                    value={ship.tracking_number}
                    onInput={(e) => updateShipmentField(sIdx(), 'tracking_number', e.currentTarget.value)}
                    required
                  />
                </div>
              </Show>

              <ReceiptProofUploader
                photos={ship.receipt_photos}
                onChange={(next) => updateShipmentField(sIdx(), 'receipt_photos', next)}
                required={ship.delivery_method === 'third_party_courier'}
                label={
                  ship.delivery_method === 'third_party_courier'
                    ? 'Foto Bukti Resi * (Maks. 5 Foto)'
                    : 'Foto Bukti Penyerahan / Resi (Opsional, Maks. 5 Foto)'
                }
                onPreview={(photo) =>
                  setPreviewTarget({
                    asset_id: photo.asset_id,
                    file_name: photo.file_name,
                    mime_type: photo.mime_type,
                    url: photo.url,
                  })
                }
              />

              <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <Input
                  label="Nama Penerima *"
                  value={ship.recipient_name}
                  onInput={(e) => updateShipmentField(sIdx(), 'recipient_name', e.currentTarget.value)}
                  required
                />
                <Input
                  label="Kota Tujuan *"
                  placeholder="Bandung / Surabaya"
                  value={ship.destination}
                  onInput={(e) => updateShipmentField(sIdx(), 'destination', e.currentTarget.value)}
                  required
                />
              </div>

              <div class="space-y-2 pt-2 border-t border-slate-100">
                <div class="flex items-center justify-between">
                  <span class="text-xs font-semibold text-slate-700">
                    Daftar Koli / Paket ({ship.packages.length})
                  </span>
                  <Button type="button" variant="ghost" size="sm" onClick={() => addPackage(sIdx())}>
                    <Plus class="w-3.5 h-3.5 mr-1" /> Tambah Koli
                  </Button>
                </div>

                <For each={ship.packages}>
                  {(pkg, pIdx) => (
                    <div class="p-3 bg-slate-50 rounded-lg border border-slate-200/80 grid grid-cols-1 sm:grid-cols-12 gap-2 items-end">
                      <div class="sm:col-span-2">
                        <Input
                          label="Kode"
                          value={pkg.package_code}
                          onInput={(e) => updatePackageField(sIdx(), pIdx(), 'package_code', e.currentTarget.value)}
                        />
                      </div>
                      <div class="sm:col-span-5">
                        <Input
                          label="Isi Paket *"
                          placeholder="Kaos Polo Navy (M-L)"
                          value={pkg.contents_summary}
                          onInput={(e) =>
                            updatePackageField(sIdx(), pIdx(), 'contents_summary', e.currentTarget.value)
                          }
                          required
                        />
                      </div>
                      <div class="sm:col-span-2">
                        <Input
                          label="Qty (Pcs) *"
                          type="number"
                          min="1"
                          value={pkg.quantity}
                          onInput={(e) =>
                            updatePackageField(sIdx(), pIdx(), 'quantity', parseInt(e.currentTarget.value, 10) || 1)
                          }
                          required
                        />
                      </div>
                      <div class="sm:col-span-2">
                        <Input
                          label="Berat (g)"
                          type="number"
                          min="0"
                          value={pkg.weight_grams}
                          onInput={(e) =>
                            updatePackageField(
                              sIdx(),
                              pIdx(),
                              'weight_grams',
                              parseInt(e.currentTarget.value, 10) || 0
                            )
                          }
                        />
                      </div>
                      <div class="sm:col-span-1 flex justify-end">
                        <Show when={ship.packages.length > 1}>
                          <button
                            type="button"
                            onClick={() => removePackage(sIdx(), pIdx())}
                            class="p-2 text-rose-600 hover:bg-rose-50 rounded-lg"
                            aria-label="Hapus koli"
                          >
                            <Trash2 class="w-4 h-4" />
                          </button>
                        </Show>
                      </div>
                    </div>
                  )}
                </For>
              </div>
            </div>
          )}
        </For>

        <div class="flex justify-end gap-2 pt-3 border-t border-slate-100 sticky bottom-0 bg-white">
          <Button variant="secondary" onClick={props.onClose} type="button">
            Batal
          </Button>
          <Button type="submit" loading={loading()} disabled={!isPaid()}>
            <Truck class="w-4 h-4 mr-1.5" />
            Terbitkan {shipments().length} Pengiriman
          </Button>
        </div>
      </form>
      <MockupPreviewModal
        mockup={previewTarget()}
        onClose={() => setPreviewTarget(null)}
      />
    </Modal>
  );
}
