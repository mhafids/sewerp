import { createMemo, createSignal, For, Show } from 'solid-js';
import {
  createCouriersQuery,
  createShippingTrackingMutation,
  type ShippingTracking,
} from '@/shared/APIs';
import {
  AdaptiveCard,
  AppShell,
  Button,
  EmptyState,
  Heading,
  Select,
  Text,
  TextInput,
  toast,
} from '@/shared/components';
import { AlertTriangle, ExternalLink, PackageSearch, Search, Truck, User } from 'lucide-solid';

function providerOf(tracking: ShippingTracking): { key: string; label: string } {
  const source = (tracking.source ?? '').toLowerCase();
  const code = (tracking.courier_code ?? '').toLowerCase();
  if (source === 'kalog' || code === 'kalog' || code === 'klg') {
    return { key: 'kalog', label: 'KALOG' };
  }
  return { key: 'biteship', label: 'Biteship' };
}

function providerBadgeClass(key: string): string {
  return key === 'kalog'
    ? 'bg-amber-100 text-amber-800 ring-1 ring-amber-200'
    : 'bg-indigo-100 text-indigo-800 ring-1 ring-indigo-200';
}

export function CekResiPage() {
  const couriersQuery = createCouriersQuery(() => ({
    status: 'active',
    per_page: 100,
    page: 1,
    sort_by: 'name',
    sort_dir: 'asc',
  }));
  const trackingMutation = createShippingTrackingMutation();

  const [trackingNumber, setTrackingNumber] = createSignal('');
  const [courierID, setCourierID] = createSignal('');
  const [result, setResult] = createSignal<ShippingTracking | null>(null);
  const [submitError, setSubmitError] = createSignal('');

  const couriers = createMemo(() => couriersQuery.data?.data ?? []);

  const courierOptions = createMemo(() => [
    { value: '', label: 'Deteksi otomatis dari pengiriman SewERP' },
    ...couriers().map((c) => ({
      value: c.id,
      label: `${c.name} (${c.code})`,
    })),
  ]);

  const selectedCourier = createMemo(() => couriers().find((c) => c.id === courierID()));

  const handleSubmit = async (event: SubmitEvent) => {
    event.preventDefault();
    setSubmitError('');
    const raw = trackingNumber().trim();
    if (!raw) {
      toast.error('Nomor resi wajib diisi.');
      return;
    }
    if (raw.length > 100) {
      toast.error('Nomor resi maksimal 100 karakter.');
      return;
    }
    try {
      const res = await trackingMutation.mutateAsync({
        tracking_number: raw,
        courier_id: courierID() || undefined,
      });
      setResult(res);
    } catch (err: any) {
      const message =
        err?.problem?.detail || err?.message || 'Gagal cek resi. Coba lagi beberapa saat.';
      setSubmitError(message);
      toast.error(message);
    }
  };

  return (
    <AppShell>
      <div class="w-full space-y-5 min-w-0">
        <div class="min-w-0">
          <Heading level={1} class="flex items-center gap-2">
            <Truck class="w-6 h-6 text-matcha-600 shrink-0" />
            <span>Cek Resi</span>
          </Heading>
          <Text variant="caption" class="mt-0.5">
            Lacak resi Biteship dan KALOG. Resi yang sudah ada di pengiriman SewERP terdeteksi
            otomatis; selain itu pilih kurir dulu agar hanya satu permintaan eksternal dilakukan.
          </Text>
        </div>

        <div class="grid grid-cols-1 lg:grid-cols-12 gap-4 items-start">
          <form class="lg:col-span-5 space-y-4 min-w-0" onSubmit={(e) => void handleSubmit(e)}>
            <AdaptiveCard
              header={
                <div>
                  <Heading level={2}>Cari Resi</Heading>
                  <Text variant="muted">Hanya baca status, tidak mengubah data pengiriman.</Text>
                </div>
              }
            >
              <div class="space-y-3">
                <TextInput
                  label="Nomor Resi *"
                  value={trackingNumber()}
                  onInput={(e) => setTrackingNumber(e.currentTarget.value)}
                  placeholder="Contoh: JNE1234567890"
                  maxLength={100}
                  hint="Nomor resi dinormalisasi otomatis (huruf besar, spasi dihapus)."
                />
                <div class="space-y-1.5">
                  <Select
                    label="Kurir"
                    value={courierID()}
                    options={courierOptions()}
                    onChange={(e) => setCourierID(e.currentTarget.value)}
                  />
                  <p class="text-xs text-[#5F6F62]">
                    {selectedCourier()?.provider
                      ? `Provider: ${selectedCourier()!.provider === 'kalog' ? 'KALOG' : 'Biteship'}`
                      : 'Biarkan otomatis jika resi tercatat di pengiriman SewERP.'}
                  </p>
                </div>
                <Show when={couriersQuery.isError}>
                  <div class="flex items-start gap-2 rounded-lg border border-amber-200 bg-amber-50 p-2.5 text-xs text-amber-900">
                    <AlertTriangle class="w-4 h-4 shrink-0 mt-0.5" />
                    <span>
                      Gagal memuat daftar kurir. Resi yang ada di SewERP tetap bisa dicek tanpa
                      memilih kurir.
                    </span>
                  </div>
                </Show>
                <Show when={submitError()}>
                  <div class="rounded-lg border border-rose-200 bg-rose-50 p-2.5 text-xs text-rose-800">
                    {submitError()}
                  </div>
                </Show>
                <Button
                  type="submit"
                  variant="primary"
                  fullWidth
                  loading={trackingMutation.isPending}
                  leftIcon={<Search class="w-4 h-4" />}
                >
                  Cek Resi
                </Button>
              </div>
            </AdaptiveCard>
          </form>

          <div class="lg:col-span-7 space-y-4 min-w-0">
            <Show
              when={result()}
              fallback={
                <EmptyState
                  icon={<PackageSearch class="w-6 h-6" />}
                  title="Belum ada hasil"
                  description="Masukkan nomor resi lalu tekan Cek Resi untuk melihat status dan riwayat perjalanan."
                />
              }
            >
              {(tr) => {
                const provider = createMemo(() => providerOf(tr()));
                return (
                  <AdaptiveCard
                    header={
                      <div class="flex items-start justify-between gap-3 flex-wrap">
                        <div>
                          <Heading level={2}>Hasil Cek Resi</Heading>
                          <Text variant="muted">Waybill {tr().waybill_id || '-'}</Text>
                        </div>
                        <span
                          class={`inline-flex items-center rounded-full px-2.5 py-1 text-[11px] font-semibold uppercase tracking-wide ${providerBadgeClass(provider().key)}`}
                        >
                          {provider().label}
                        </span>
                      </div>
                    }
                  >
                    <div class="space-y-4">
                      <div class="rounded-xl bg-matcha-50 ring-1 ring-matcha-200 p-3.5 space-y-1.5">
                        <div class="text-xs text-[#5F6F62]">Status Terkini</div>
                        <div class="text-base font-semibold text-[#131B14]">
                          {tr().status || 'Status belum tersedia'}
                        </div>
                        <div class="text-xs text-[#435246] flex flex-wrap items-center gap-x-2 gap-y-1">
                          <span>
                            Kurir: <strong>{tr().courier_code || selectedCourier()?.name || '-'}</strong>
                          </span>
                          <Show when={tr().updated_at}>
                            <span>&bull;</span>
                            <span>Diperbarui {tr().updated_at}</span>
                          </Show>
                        </div>
                      </div>

                      <Show
                        when={
                          tr().driver_name ||
                          tr().driver_phone ||
                          tr().driver_plate_number ||
                          tr().link
                        }
                      >
                        <div class="rounded-xl border border-slate-200 bg-white p-3.5 space-y-2">
                          <div class="text-sm font-semibold text-[#131B14] flex items-center gap-1.5">
                            <User class="w-4 h-4" /> Informasi Kurir
                          </div>
                          <Show when={tr().driver_name}>
                            <div class="text-xs text-[#435246]">
                              Nama: <strong class="text-[#131B14]">{tr().driver_name}</strong>
                            </div>
                          </Show>
                          <Show when={tr().driver_phone}>
                            <div class="text-xs text-[#435246]">
                              Telepon: <strong class="text-[#131B14]">{tr().driver_phone}</strong>
                            </div>
                          </Show>
                          <Show when={tr().driver_plate_number}>
                            <div class="text-xs text-[#435246]">
                              Plat: <strong class="text-[#131B14]">{tr().driver_plate_number}</strong>
                            </div>
                          </Show>
                          <Show when={tr().link}>
                            <a
                              href={tr().link}
                              target="_blank"
                              rel="noopener noreferrer"
                              class="inline-flex items-center gap-1.5 text-xs font-semibold text-indigo-600 hover:text-indigo-800"
                            >
                              <ExternalLink class="w-3.5 h-3.5" />
                              Buka lacak kurir
                            </a>
                          </Show>
                        </div>
                      </Show>

                      <div>
                        <div class="text-sm font-semibold text-[#131B14] mb-2">Riwayat Perjalanan</div>
                        <Show
                          when={(tr().history?.length ?? 0) > 0}
                          fallback={
                            <div class="rounded-xl border border-dashed border-matcha-200 p-5 text-center text-xs text-[#5F6F62]">
                              Belum ada riwayat perjalanan.
                            </div>
                          }
                        >
                          <ol class="space-y-3 border-l border-matcha-200 pl-3">
                            <For each={[...tr().history].reverse()}>
                              {(ev) => (
                                <li class="text-xs">
                                  <div class="font-semibold text-[#131B14]">{ev.status}</div>
                                  <Show when={ev.note}>
                                    <div class="text-[#435246] mt-0.5">{ev.note}</div>
                                  </Show>
                                  <Show when={ev.updated_at}>
                                    <div class="text-[11px] text-[#5F6F62] mt-0.5">
                                      {ev.updated_at}
                                    </div>
                                  </Show>
                                </li>
                              )}
                            </For>
                          </ol>
                        </Show>
                      </div>
                    </div>
                  </AdaptiveCard>
                );
              }}
            </Show>
          </div>
        </div>
      </div>
    </AppShell>
  );
}
