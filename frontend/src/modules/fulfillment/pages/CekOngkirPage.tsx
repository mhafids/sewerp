import { createMemo, createSignal, For, Show } from 'solid-js';
import {
  createBiteshipAreasQuery,
  createBiteshipSettingsQuery,
  createKalogOptionsQuery,
  createShippingRatesMutation,
  type ShippingRatesResponse,
} from '@/shared/APIs';
import {
  AdaptiveCard,
  AppShell,
  Button,
  EmptyState,
  Heading,
  SearchableSelect,
  Select,
  Text,
  TextInput,
  toast,
} from '@/shared/components';
import { formatRupiah } from '@/shared/utils/currency';
import { AlertTriangle, Package, Search, Truck } from 'lucide-solid';

type ProviderFilter = 'all' | 'biteship' | 'kalog';

const FILTERS: { value: ProviderFilter; label: string }[] = [
  { value: 'all', label: 'Semua' },
  { value: 'biteship', label: 'Biteship' },
  { value: 'kalog', label: 'KALOG' },
];

function providerBadgeClass(provider: string): string {
  return provider === 'kalog'
    ? 'bg-amber-100 text-amber-800 ring-1 ring-amber-200'
    : 'bg-indigo-100 text-indigo-800 ring-1 ring-indigo-200';
}

export function CekOngkirPage() {
  const settingsQuery = createBiteshipSettingsQuery();
  const kalogOptionsQuery = createKalogOptionsQuery();
  const ratesMutation = createShippingRatesMutation();

  const [weightGrams, setWeightGrams] = createSignal('1000');
  const [lengthCm, setLengthCm] = createSignal('');
  const [widthCm, setWidthCm] = createSignal('');
  const [heightCm, setHeightCm] = createSignal('');
  const [itemValue, setItemValue] = createSignal('');

  const [areaSearch, setAreaSearch] = createSignal('');
  const [areaID, setAreaID] = createSignal('');
  const [postalCode, setPostalCode] = createSignal('');

  const [kalogProductCode, setKalogProductCode] = createSignal('');
  const [kalogDestinationCode, setKalogDestinationCode] = createSignal('');

  const [result, setResult] = createSignal<ShippingRatesResponse | null>(null);
  const [providerFilter, setProviderFilter] = createSignal<ProviderFilter>('all');
  const [submitError, setSubmitError] = createSignal('');

  const areasQuery = createBiteshipAreasQuery(areaSearch);

  const areaOptions = createMemo(() =>
    (areasQuery.data ?? []).map((a) => ({
      value: a.id,
      label: a.name,
      sublabel: `Kode pos ${a.postal_code}`,
    }))
  );

  const kalogProductOptions = createMemo(() => {
    const opts = kalogOptionsQuery.data;
    return (opts?.products ?? []).map((o) => ({ value: o.code, label: o.label }));
  });

  const kalogDestinationOptions = createMemo(() => {
    const opts = kalogOptionsQuery.data;
    return (opts?.destinations ?? []).map((o) => ({ value: o.code, label: o.label }));
  });

  const kalogOriginLabel = createMemo(() => {
    const opts = kalogOptionsQuery.data;
    if (!opts) return '';
    return opts.origins.find((o) => o.code === opts.default_origin)?.label ?? opts.default_origin;
  });

  const effectiveKalogProduct = () =>
    kalogProductCode() || kalogOptionsQuery.data?.default_product || '';

  const kalogWeightKg = createMemo(() => {
    const grams = Number(weightGrams());
    if (!Number.isFinite(grams) || grams <= 0) return 1;
    return Math.max(1, Math.ceil(grams / 1000));
  });

  const filteredItems = createMemo(() => {
    const items = result()?.items ?? [];
    const filter = providerFilter();
    const list = filter === 'all' ? items : items.filter((it) => it.provider === filter);
    return [...list].sort((a, b) => a.price - b.price);
  });

  const providerErrors = createMemo(() => result()?.provider_errors ?? []);

  const disclaimers = createMemo(() => {
    const seen = new Set<string>();
    const list: string[] = [];
    for (const item of result()?.items ?? []) {
      const text = item.disclaimer?.trim();
      if (text && !seen.has(text)) {
        seen.add(text);
        list.push(text);
      }
    }
    return list;
  });

  const handleAreaChange = (value: string) => {
    setAreaID(value);
    const area = (areasQuery.data ?? []).find((a) => a.id === value);
    if (area) setPostalCode(String(area.postal_code));
  };

  const handlePostalInput = (value: string) => {
    setPostalCode(value.replace(/\D/g, '').slice(0, 5));
    setAreaID('');
  };

  const handleSubmit = async (event: SubmitEvent) => {
    event.preventDefault();
    setSubmitError('');

    const grams = Number(weightGrams());
    if (!Number.isFinite(grams) || grams < 100) {
      toast.error('Berat paket minimal 100 gram.');
      return;
    }

    const toOptionalPositive = (raw: string) => {
      const n = Number(raw);
      return raw.trim() !== '' && Number.isFinite(n) && n > 0 ? n : undefined;
    };

    const postalRaw = postalCode().trim();
    if (postalRaw && postalRaw.length !== 5) {
      toast.error('Kode pos tujuan harus 5 digit.');
      return;
    }
    if (!postalRaw && !kalogDestinationCode()) {
      toast.error('Isi tujuan Biteship (kode pos/area) atau kota tujuan KALOG.');
      return;
    }

    try {
      const res = await ratesMutation.mutateAsync({
        weight_grams: Math.round(grams),
        length_cm: toOptionalPositive(lengthCm()),
        width_cm: toOptionalPositive(widthCm()),
        height_cm: toOptionalPositive(heightCm()),
        item_value: toOptionalPositive(itemValue()) ?? 0,
        destination_postal_code: postalRaw ? Number(postalRaw) : undefined,
        destination_area_id: areaID() || undefined,
        kalog_destination_code: kalogDestinationCode() || undefined,
        kalog_product_code: effectiveKalogProduct() || undefined,
      });
      setResult(res);
      setProviderFilter('all');
      if (res.items.length === 0 && res.provider_errors.length === 0) {
        toast.info('Belum ada layanan kurir yang cocok.');
      }
    } catch (err: any) {
      const message = err?.problem?.detail || err?.message || 'Gagal cek ongkir. Coba lagi.';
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
            <span>Cek Ongkir</span>
          </Heading>
          <Text variant="caption" class="mt-0.5">
            Bandingkan tarif Biteship dan KALOG dalam satu daftar, diurutkan dari yang termurah.
          </Text>
        </div>

        <div class="grid grid-cols-1 lg:grid-cols-12 gap-4 items-start">
          <form class="lg:col-span-5 space-y-4 min-w-0" onSubmit={(e) => void handleSubmit(e)}>
            <AdaptiveCard
              header={
                <div>
                  <Heading level={2}>Detail Paket</Heading>
                  <Text variant="muted">Berat wajib diisi; dimensi dan nilai barang opsional.</Text>
                </div>
              }
            >
              <div class="space-y-3">
                <TextInput
                  label="Berat Paket (gram) *"
                  type="number"
                  min={100}
                  step={1}
                  value={weightGrams()}
                  onInput={(e) => setWeightGrams(e.currentTarget.value)}
                  hint={`Estimasi KALOG: ${kalogWeightKg()} kg (dibulatkan ke atas).`}
                />
                <div class="grid grid-cols-3 gap-2">
                  <TextInput
                    label="Panjang (cm)"
                    type="number"
                    min={1}
                    max={500}
                    value={lengthCm()}
                    onInput={(e) => setLengthCm(e.currentTarget.value)}
                    placeholder="Opsional"
                  />
                  <TextInput
                    label="Lebar (cm)"
                    type="number"
                    min={1}
                    max={500}
                    value={widthCm()}
                    onInput={(e) => setWidthCm(e.currentTarget.value)}
                    placeholder="Opsional"
                  />
                  <TextInput
                    label="Tinggi (cm)"
                    type="number"
                    min={1}
                    max={500}
                    value={heightCm()}
                    onInput={(e) => setHeightCm(e.currentTarget.value)}
                    placeholder="Opsional"
                  />
                </div>
                <TextInput
                  label="Nilai Barang (Rp)"
                  type="number"
                  min={0}
                  value={itemValue()}
                  onInput={(e) => setItemValue(e.currentTarget.value)}
                  placeholder="Opsional"
                />
              </div>
            </AdaptiveCard>

            <AdaptiveCard
              header={
                <div>
                  <Heading level={2}>Tujuan Pengiriman</Heading>
                  <Text variant="muted">Isi tujuan Biteship dan/atau kota tujuan KALOG.</Text>
                </div>
              }
            >
              <div class="space-y-4">
                <div class="space-y-3 rounded-xl border border-indigo-100 bg-indigo-50/30 p-3">
                  <div class="text-sm font-semibold text-[#131B14]">Tujuan Biteship</div>
                  <Show when={settingsQuery.data && !settingsQuery.data.complete}>
                    <div class="flex items-start gap-2 rounded-lg border border-amber-200 bg-amber-50 p-2.5 text-xs text-amber-900">
                      <AlertTriangle class="w-4 h-4 shrink-0 mt-0.5" />
                      <div>
                        Alamat asal Biteship belum lengkap.{' '}
                        <a href="/settings/website" class="font-semibold underline">
                          Lengkapi di Pengaturan Website
                        </a>
                        .
                      </div>
                    </div>
                  </Show>
                  <Show when={settingsQuery.data?.complete}>
                    <div class="text-[11px] text-[#5F6F62]">
                      Asal: {settingsQuery.data?.origin_address} ({settingsQuery.data?.origin_postal_code})
                    </div>
                  </Show>
                  <SearchableSelect
                    label="Area Tujuan Biteship"
                    placeholder="Cari kecamatan/kota..."
                    searchPlaceholder="Ketik minimal 2 karakter..."
                    value={areaID()}
                    options={areaOptions()}
                    loading={areasQuery.isFetching}
                    emptyText={areaSearch().trim().length < 2 ? 'Ketik untuk mencari area.' : 'Area tidak ditemukan.'}
                    onChange={handleAreaChange}
                    onSearchChange={setAreaSearch}
                    clearable
                  />
                  <TextInput
                    label="Kode Pos Tujuan"
                    type="text"
                    inputMode="numeric"
                    maxLength={5}
                    value={postalCode()}
                    onInput={(e) => handlePostalInput(e.currentTarget.value)}
                    placeholder="Contoh: 40115"
                    hint="Bisa juga isi kode pos langsung tanpa memilih area."
                  />
                </div>

                <div class="space-y-3 rounded-xl border border-amber-200 bg-amber-50/30 p-3">
                  <div>
                    <div class="text-sm font-semibold text-[#131B14]">Tujuan KALOG</div>
                    <Show when={kalogOptionsQuery.data}>
                      <p class="text-[11px] text-[#5F6F62] mt-0.5">
                        Asal pengiriman: <strong class="text-[#435246]">{kalogOriginLabel() || '-'}</strong>
                      </p>
                    </Show>
                  </div>
                  <Show
                    when={kalogOptionsQuery.data}
                    fallback={
                      <div class="text-xs text-[#5F6F62]">
                        {kalogOptionsQuery.isError
                          ? 'Gagal memuat layanan KALOG.'
                          : 'Memuat layanan KALOG...'}
                      </div>
                    }
                  >
                    <Select
                      label="Jenis Kiriman KALOG"
                      value={effectiveKalogProduct()}
                      options={kalogProductOptions()}
                      onChange={(e) => setKalogProductCode(e.currentTarget.value)}
                    />
                    <SearchableSelect
                      label="Kota Tujuan KALOG"
                      placeholder="Cari kota tujuan..."
                      searchPlaceholder="Contoh: Surabaya, Bandung..."
                      value={kalogDestinationCode()}
                      options={kalogDestinationOptions()}
                      onChange={setKalogDestinationCode}
                      clearable
                    />
                  </Show>
                </div>

                <Show when={submitError()}>
                  <div class="rounded-lg border border-rose-200 bg-rose-50 p-2.5 text-xs text-rose-800">
                    {submitError()}
                  </div>
                </Show>
                <Button
                  type="submit"
                  variant="primary"
                  fullWidth
                  loading={ratesMutation.isPending}
                  leftIcon={<Search class="w-4 h-4" />}
                >
                  Cek Ongkir
                </Button>
              </div>
            </AdaptiveCard>
          </form>

          <div class="lg:col-span-7 space-y-4 min-w-0">
            <Show
              when={result()}
              fallback={
                <EmptyState
                  icon={<Package class="w-6 h-6" />}
                  title="Belum ada hasil"
                  description="Isi detail paket dan tujuan, lalu tekan Cek Ongkir untuk membandingkan tarif Biteship dan KALOG."
                />
              }
            >
              {(res) => (
                <AdaptiveCard
                  header={
                    <div>
                      <Heading level={2}>Hasil Cek Ongkir</Heading>
                      <Text variant="muted">
                        {res().items.length} layanan ditemukan, diurutkan dari termurah.
                      </Text>
                    </div>
                  }
                >
                  <div class="space-y-4">
                    <For each={res().provider_errors}>
                      {(err) => (
                        <div class="rounded-xl border border-amber-200 bg-amber-50/60 p-3 text-xs text-amber-900">
                          <span class="font-semibold">{err.provider_label}:</span> {err.message}
                        </div>
                      )}
                    </For>

                    <div class="flex flex-wrap items-center gap-2">
                      <For each={FILTERS}>
                        {(f) => (
                          <button
                            type="button"
                            onClick={() => setProviderFilter(f.value)}
                            class={`rounded-full px-3 py-1.5 text-xs font-semibold transition ${
                              providerFilter() === f.value
                                ? 'bg-matcha-600 text-white'
                                : 'bg-white text-[#435246] ring-1 ring-matcha-200 hover:bg-matcha-50'
                            }`}
                          >
                            {f.label}
                          </button>
                        )}
                      </For>
                    </div>

                    <Show
                      when={filteredItems().length > 0}
                      fallback={
                        <div class="rounded-xl border border-dashed border-matcha-200 p-6 text-center text-sm text-[#5F6F62]">
                          Tidak ada layanan untuk filter ini.
                        </div>
                      }
                    >
                      <div class="space-y-2">
                        <For each={filteredItems()}>
                          {(item) => (
                            <div class="rounded-xl border border-matcha-200 bg-white p-3.5 space-y-1.5">
                              <div class="flex items-start justify-between gap-3">
                                <div class="min-w-0">
                                  <div class="flex flex-wrap items-center gap-2">
                                    <span class="font-semibold text-sm text-[#131B14]">
                                      {item.courier_name} — {item.service_name}
                                    </span>
                                    <span
                                      class={`inline-flex items-center rounded-full px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide ${providerBadgeClass(item.provider)}`}
                                    >
                                      {item.provider_label || item.provider}
                                    </span>
                                  </div>
                                  <div class="text-xs text-[#5F6F62] mt-0.5">
                                    {item.duration || item.description || 'Estimasi sesuai kurir'}
                                    <Show when={item.weight_kg}>
                                      {' '}· {item.weight_kg} kg
                                    </Show>
                                  </div>
                                </div>
                                <div class="font-mono font-bold text-base text-matcha-800 whitespace-nowrap">
                                  {formatRupiah(item.price)}
                                </div>
                              </div>
                              <Show when={item.product_label || item.product_code}>
                                <div class="text-[11px] text-[#5F6F62]">
                                  Layanan: {item.product_label || item.product_code}
                                </div>
                              </Show>
                            </div>
                          )}
                        </For>
                      </div>
                    </Show>

                    <Show when={disclaimers().length > 0}>
                      <div class="space-y-1 rounded-xl bg-matcha-50/40 p-3">
                        <For each={disclaimers()}>
                          {(d) => <p class="text-[11px] text-[#5F6F62]">{d}</p>}
                        </For>
                      </div>
                    </Show>
                  </div>
                </AdaptiveCard>
              )}
            </Show>
          </div>
        </div>
      </div>
    </AppShell>
  );
}
