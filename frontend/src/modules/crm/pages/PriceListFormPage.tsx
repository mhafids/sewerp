import { Can } from '@/shared/components/guards/PermissionGuard';
import { createEffect, createMemo, createSignal, For, onCleanup, Show } from 'solid-js';
import { createStore, produce, reconcile, unwrap } from 'solid-js/store';
import { useNavigate, useParams } from '@solidjs/router';
import {
  ArrowLeft,
  Eye,
  FileText,
  Image as ImageIcon,
  Layers,
  Plus,
  RefreshCw,
  Save,
  Tags,
  Trash2,
  Upload,
} from 'lucide-solid';
import {
  buildMockupFormData,
  createCreatePriceListMutation,
  createPriceListCustomerSearchQuery,
  createPriceListDetailQuery,
  createSurchargeLookupQuery,
  createUpdatePriceListMutation,
  createUploadPriceListMockupMutation,
  priceListFormSchema,
  zodIssuesToFieldErrors,
  type PriceListDetailItemInput,
  type PriceListFormInput,
  type PriceListStatus,
  type PriceListTier,
  type SurchargeScope,
} from '@/shared/APIs';
import { generateIdempotencyKey } from '@/shared/APIs/client';
import { ProblemDetailsException } from '@/shared/APIs/types';
import {
  AdaptiveCard,
  AppShell,
  Button,
  Heading,
  MockupPreviewModal,
  NumberStepper,
  RupiahInput,
  SearchableSelect,
  Select,
  ShimmerSkeleton,
  Text,
  Textarea,
  TextInput,
  toast,
  type MockupPreviewTarget,
} from '@/shared/components';
import { formatRupiah } from '@/shared/utils/currency';
import { processMockupFile, revokeMockupUrl } from '@/shared/utils/imageToWebp';
import { generatePriceListCode } from '@/shared/utils/priceListCode';

function createEmptyDetailItem(index = 1): PriceListDetailItemInput {
  return {
    sku: `ITEM-${String(index).padStart(3, '0')}`,
    item_name: '',
    duration_days: 0,
    tiers: [{ min_qty: 1, unit_price: 0 }],
    description: '',
    mockups: [],
    surcharge_ids: [],
  };
}

function normalizeItemTiers(item: {
  tiers?: PriceListTier[];
  min_qty?: number;
  unit_price?: number;
}): PriceListTier[] {
  if (item.tiers && item.tiers.length > 0) {
    return item.tiers.map((tier) => ({
      ...(tier.id ? { id: tier.id } : {}),
      min_qty: tier.min_qty,
      unit_price: tier.unit_price,
    }));
  }
  return [{ min_qty: item.min_qty ?? 1, unit_price: item.unit_price ?? 0 }];
}

export function PriceListFormPage() {
  const params = useParams<{ id?: string }>();
  const navigate = useNavigate();

  const detailQuery = createPriceListDetailQuery(() => params.id);
  const createMutation = createCreatePriceListMutation();
  const updateMutation = createUpdatePriceListMutation();
  const uploadMockupMutation = createUploadPriceListMockupMutation();

  const [customerSearch, setCustomerSearch] = createSignal('');
  const customerSearchQuery = createPriceListCustomerSearchQuery(customerSearch);
  const sizeSurchargesQuery = createSurchargeLookupQuery(() => 'per_size');
  const itemSurchargesQuery = createSurchargeLookupQuery(() => 'per_item');

  const isEditMode = createMemo(() => Boolean(params.id && detailQuery.data));
  const isNotFoundFallback = createMemo(() =>
    Boolean(
      params.id &&
        !detailQuery.isPending &&
        !detailQuery.isError &&
        detailQuery.data === null
    )
  );

  // Lane 1: Main Information
  const [code, setCode] = createSignal(generatePriceListCode());
  const [customerId, setCustomerId] = createSignal('');
  const [name, setName] = createSignal('');
  const [status, setStatus] = createSignal<PriceListStatus>('active');
  const [description, setDescription] = createSignal('');

  // Lane 2: Detail Information (Multi)
  const [items, setItems] = createStore<PriceListDetailItemInput[]>([
    createEmptyDetailItem(1),
  ]);

  const [fieldErrors, setFieldErrors] = createSignal<Record<string, string>>({});
  const [hasSubmitted, setHasSubmitted] = createSignal(false);
  const [hydratedId, setHydratedId] = createSignal<string | null>(null);
  const [submitIdempKey, setSubmitIdempKey] = createSignal(generateIdempotencyKey());
  const [previewMockup, setPreviewMockup] = createSignal<MockupPreviewTarget | null>(null);
  const [uploadingIndex, setUploadingIndex] = createSignal<number | null>(null);

  const createdBlobUrls = new Set<string>();
  onCleanup(() => {
    for (const url of createdBlobUrls) {
      revokeMockupUrl(url);
    }
    createdBlobUrls.clear();
  });

  createEffect(() => {
    const data = detailQuery.data;
    if (params.id && data && hydratedId() !== data.id) {
      setCode(data.code);
      setCustomerId(data.customer_id);
      setName(data.name);
      setStatus(data.status);
      setDescription(data.description ?? '');
      setItems(
        reconcile(
          data.items.length > 0
            ? data.items.map((it) => ({
                id: it.id,
                sku: it.sku,
                item_name: it.item_name,
                duration_days: it.duration_days ?? 0,
                tiers: normalizeItemTiers(it),
                description: it.description,
                mockups: it.mockups.map((m) => ({ ...m })),
                surcharge_ids: [...it.surcharge_ids],
              }))
            : [createEmptyDetailItem(1)]
        )
      );
      setFieldErrors({});
      setHasSubmitted(false);
      setSubmitIdempKey(generateIdempotencyKey());
      setHydratedId(data.id);
    }
  });

  const customerOptions = createMemo(() => {
    const list = customerSearchQuery.data ?? [];
    const options = list.map((c) => ({
      value: c.id,
      label: c.name,
      sublabel: `${c.code} • ${c.phone}`,
    }));

    // Ensure currently selected customer in edit mode is visible even if outside top 20
    const currentData = detailQuery.data;
    if (
      currentData &&
      currentData.customer_id === customerId() &&
      !options.some((o) => o.value === currentData.customer_id)
    ) {
      options.unshift({
        value: currentData.customer_id,
        label: currentData.customer_name,
        sublabel: currentData.customer_code,
      });
    }
    return options;
  });

  type SurchargeOption = { id: string; name: string; scope: string; amount: number };

  const surchargeMap = createMemo(() => {
    const map = new Map<string, SurchargeOption>();
    for (const s of [...(sizeSurchargesQuery.data ?? []), ...(itemSurchargesQuery.data ?? [])]) {
      map.set(s.id, s);
    }
    // Keep already-selected surcharges (including archived ones) resolvable in edit mode.
    for (const item of detailQuery.data?.items ?? []) {
      for (const s of item.surcharges ?? []) {
        if (!map.has(s.id)) map.set(s.id, s);
      }
    }
    return map;
  });

  const surchargeOptionsFor = (item: PriceListDetailItemInput, scope: SurchargeScope) => {
    const source =
      scope === 'per_size' ? sizeSurchargesQuery.data ?? [] : itemSurchargesQuery.data ?? [];
    const optionMap = new Map<string, SurchargeOption>();
    for (const s of source) optionMap.set(s.id, s);
    for (const sid of item.surcharge_ids) {
      const s = surchargeMap().get(sid);
      if (s && s.scope === scope) optionMap.set(s.id, s);
    }
    return [...optionMap.values()].map((s) => ({
      value: s.id,
      label: s.name,
      sublabel: `+${formatRupiah(s.amount)}`,
    }));
  };

  const buildPayload = (): PriceListFormInput => ({
    customer_id: customerId(),
    name: name(),
    description: description(),
    status: status(),
    items: unwrap(items).map((it) => ({
      ...it,
      tiers: [...it.tiers]
        .sort((a, b) => a.min_qty - b.min_qty)
        .map((tier) => ({ ...tier })),
      surcharge_ids: [...it.surcharge_ids],
      mockups: it.mockups.map((m) => ({ ...m })),
    })),
  });

  const validateSinglePath = (path: string) => {
    const parsed = priceListFormSchema.safeParse(buildPayload());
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

  const updateItemField = <K extends keyof PriceListDetailItemInput>(
    index: number,
    field: K,
    value: PriceListDetailItemInput[K]
  ) => {
    setItems(index, field, value);
    handleFieldChange(`items.${index}.${String(field)}`);
  };

  const validateTierGroup = (itemIndex: number) => {
    const prefix = `items.${itemIndex}.tiers`;
    const hasTierError = Object.keys(fieldErrors()).some(
      (key) => key === prefix || key.startsWith(`${prefix}.`)
    );
    if (!hasSubmitted() && !hasTierError) return;

    const parsed = priceListFormSchema.safeParse(buildPayload());
    setFieldErrors((prev) => {
      const next = { ...prev };
      for (const key of Object.keys(next)) {
        if (key === prefix || key.startsWith(`${prefix}.`)) delete next[key];
      }
      if (!parsed.success) {
        const allErrors = zodIssuesToFieldErrors(parsed.error.issues);
        for (const [key, message] of Object.entries(allErrors)) {
          if (key === prefix || key.startsWith(`${prefix}.`)) next[key] = message;
        }
      }
      return next;
    });
  };

  const updateTierField = <K extends keyof PriceListTier>(
    itemIndex: number,
    tierIndex: number,
    field: K,
    value: PriceListTier[K]
  ) => {
    setItems(itemIndex, 'tiers', tierIndex, field, value);
    validateTierGroup(itemIndex);
  };

  const handleAddTier = (itemIndex: number) => {
    const tiers = items[itemIndex]?.tiers ?? [];
    if (tiers.length >= 20) {
      toast.error('Maksimal 20 tier harga per item.');
      return;
    }
    const maxMinQty = tiers.reduce((max, tier) => Math.max(max, tier.min_qty), 0);
    const lastPrice = tiers[tiers.length - 1]?.unit_price ?? 0;
    setItems(
      itemIndex,
      'tiers',
      produce((draft) => {
        draft.push({ min_qty: maxMinQty + 1, unit_price: lastPrice });
      })
    );
    validateTierGroup(itemIndex);
  };

  const handleRemoveTier = (itemIndex: number, tierIndex: number) => {
    if ((items[itemIndex]?.tiers.length ?? 0) <= 1) return;
    setItems(
      itemIndex,
      'tiers',
      produce((draft) => {
        draft.splice(tierIndex, 1);
      })
    );
    validateTierGroup(itemIndex);
  };

  const tierRangeText = (itemIndex: number, tierIndex: number) => {
    const tiers = items[itemIndex]?.tiers ?? [];
    const sorted = tiers
      .map((tier, index) => ({ tier, index }))
      .sort((a, b) => a.tier.min_qty - b.tier.min_qty);
    const position = sorted.findIndex((entry) => entry.index === tierIndex);
    if (position < 0) return '-';
    const current = sorted[position];
    const next = sorted[position + 1];
    return next
      ? `${current.tier.min_qty}–${next.tier.min_qty - 1}`
      : `${current.tier.min_qty}+`;
  };

  const handleAddItem = () => {
    setItems(
      produce((draft) => {
        draft.push(createEmptyDetailItem(draft.length + 1));
      })
    );
  };

  const handleRemoveItem = (index: number) => {
    if (items.length <= 1) return;
    for (const m of items[index]?.mockups ?? []) {
      if (m.url && createdBlobUrls.has(m.url)) {
        revokeMockupUrl(m.url);
        createdBlobUrls.delete(m.url);
      }
    }
    setItems(
      produce((draft) => {
        if (draft.length > 1) draft.splice(index, 1);
      })
    );
  };

  const handleMockupUpload = async (index: number, fileList: FileList | null) => {
    if (!fileList || fileList.length === 0) return;
    setUploadingIndex(index);
    const files = Array.from(fileList);
    let successCount = 0;

    try {
      for (const file of files) {
        try {
          const processed = await processMockupFile(file);
          const formData = buildMockupFormData(processed.file);
          const uploaded = await uploadMockupMutation.mutateAsync(formData);
          if (processed.url.startsWith('blob:')) {
            revokeMockupUrl(processed.url);
          }
          if (uploaded.url.startsWith('blob:')) {
            createdBlobUrls.add(uploaded.url);
          }
          setItems(
            index,
            'mockups',
            produce((draft) => {
              draft.push(uploaded);
            })
          );
          successCount += 1;
        } catch (err) {
          toast.error(err instanceof Error ? err.message : `Gagal memproses ${file.name}.`);
        }
      }

      if (successCount > 0) {
        handleFieldChange(`items.${index}.mockups`);
        toast.success(`${successCount} mockup berhasil ditambahkan.`);
      }
    } finally {
      setUploadingIndex(null);
    }
  };

  const handleRemoveMockup = (itemIndex: number, mockupIndex: number) => {
    const targetUrl = items[itemIndex]?.mockups[mockupIndex]?.url;
    if (targetUrl && createdBlobUrls.has(targetUrl)) {
      revokeMockupUrl(targetUrl);
      createdBlobUrls.delete(targetUrl);
    }
    setItems(
      itemIndex,
      'mockups',
      produce((draft) => {
        draft.splice(mockupIndex, 1);
      })
    );
    handleFieldChange(`items.${itemIndex}.mockups`);
  };

  const handleAddSurchargeLine = (itemIndex: number, scope: SurchargeScope) => {
    const source =
      scope === 'per_size' ? sizeSurchargesQuery.data ?? [] : itemSurchargesQuery.data ?? [];
    const available = source.find(
      (s) => !items[itemIndex]?.surcharge_ids.includes(s.id)
    );
    if (!available) {
      toast.error(
        scope === 'per_size'
          ? 'Semua opsi biaya per size sudah dipilih pada item ini.'
          : 'Semua opsi biaya per item sudah dipilih pada item ini.'
      );
      return;
    }
    setItems(
      itemIndex,
      'surcharge_ids',
      produce((draft) => {
        draft.push(available.id);
      })
    );
    handleFieldChange(`items.${itemIndex}.surcharge_ids`);
  };

  const handleChangeSurchargeLine = (
    itemIndex: number,
    lineIndex: number,
    newSurchargeId: string
  ) => {
    setItems(itemIndex, 'surcharge_ids', lineIndex, newSurchargeId);
    handleFieldChange(`items.${itemIndex}.surcharge_ids`);
  };

  const handleRemoveSurchargeLine = (itemIndex: number, lineIndex: number) => {
    setItems(
      itemIndex,
      'surcharge_ids',
      produce((draft) => {
        draft.splice(lineIndex, 1);
      })
    );
    handleFieldChange(`items.${itemIndex}.surcharge_ids`);
  };

  const renderSurchargeGroup = (
    item: PriceListDetailItemInput,
    itemIndex: number,
    scope: SurchargeScope,
    title: string,
    description: string
  ) => {
    const lines = item.surcharge_ids
      .map((sid, index) => ({ sid, index }))
      .filter(({ sid }) => (surchargeMap().get(sid)?.scope ?? 'per_size') === scope);

    return (
      <div class="rounded-xl border border-matcha-200/70 bg-matcha-50/20 p-3 space-y-2">
        <div class="flex flex-wrap items-start justify-between gap-2">
          <div class="min-w-0">
            <div class="text-xs font-semibold text-[#435246]">{title}</div>
            <div class="text-[11px] text-[#5F6F62]">{description}</div>
          </div>
          <Button
            type="button"
            variant="outline"
            size="sm"
            aria-label={`Tambah ${title} item ${itemIndex + 1}`}
            disabled={
              scope === 'per_size'
                ? sizeSurchargesQuery.isPending
                : itemSurchargesQuery.isPending
            }
            leftIcon={<Plus class="w-3.5 h-3.5" />}
            onClick={() => handleAddSurchargeLine(itemIndex, scope)}
          >
            Tambah
          </Button>
        </div>

        <Show
          when={lines.length > 0}
          fallback={<p class="text-xs text-[#5F6F62]">Belum ada biaya dipilih.</p>}
        >
          <div class="space-y-2">
            <For each={lines}>
              {(line) => {
                const matched = () => surchargeMap().get(line.sid);
                const options = () =>
                  surchargeOptionsFor(item, scope).map((o) => ({
                    ...o,
                    disabled: o.value !== line.sid && item.surcharge_ids.includes(o.value),
                  }));

                return (
                  <div class="flex flex-col sm:flex-row sm:items-center gap-2 py-1.5">
                    <div class="flex-1 min-w-0">
                      <SearchableSelect
                        ariaLabel={`Pilih ${title} baris ${line.index + 1}`}
                        placeholder={`Cari ${title.toLowerCase()}...`}
                        searchPlaceholder={`Cari ${title.toLowerCase()}...`}
                        value={line.sid}
                        options={options()}
                        onChange={(val) =>
                          handleChangeSurchargeLine(itemIndex, line.index, val)
                        }
                      />
                    </div>
                    <Show when={matched()}>
                      {(m) => (
                        <div class="text-xs font-mono tabular-nums text-[#435246] px-2 shrink-0">
                          +{formatRupiah(m().amount)}
                        </div>
                      )}
                    </Show>
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      aria-label={`Hapus ${title} baris ${line.index + 1}`}
                      onClick={() => handleRemoveSurchargeLine(itemIndex, line.index)}
                    >
                      <Trash2 class="w-3.5 h-3.5 text-rose-600" />
                    </Button>
                  </div>
                );
              }}
            </For>
          </div>
        </Show>
      </div>
    );
  };

  const isSubmitting = () => createMutation.isPending || updateMutation.isPending;

  const handleSubmit = async (e: Event) => {
    e.preventDefault();
    setHasSubmitted(true);

    const payload = buildPayload();
    const parsed = priceListFormSchema.safeParse(payload);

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
          idempotencyKey: submitIdempKey(),
        });
        setSubmitIdempKey(generateIdempotencyKey());
        toast.success(`Daftar harga "${updated.name}" berhasil diperbarui.`);
        navigate(`/price-lists/${updated.id}`);
      } else {
        const created = await createMutation.mutateAsync({
          input: parsed.data,
          idempotencyKey: submitIdempKey(),
        });
        setSubmitIdempKey(generateIdempotencyKey());
        toast.success(`Daftar harga "${created.name}" berhasil dibuat.`);
        navigate(`/price-lists/${created.id}`);
      }
    } catch (err) {
      if (err instanceof ProblemDetailsException) {
        toast.fromProblemDetails(err.problem);
      } else {
        toast.error('Gagal menyimpan daftar harga.');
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
            aria-label="Kembali ke daftar harga"
            onClick={() => navigate('/price-lists')}
            class="px-2.5"
          >
            <ArrowLeft class="w-4 h-4" />
          </Button>
          <div class="min-w-0">
            <Heading level={1} class="flex items-center gap-2">
              <Tags class="w-6 h-6 text-matcha-600 shrink-0" />
              <span>{isEditMode() ? 'Edit Daftar Harga' : 'Buat Daftar Harga Baru'}</span>
            </Heading>
            <Text variant="caption" class="mt-0.5">
              Lengkapi informasi utama dan rincian item harga beserta mockup & biaya per size/item.
            </Text>
          </div>
        </div>

        <Show when={isNotFoundFallback()}>
          <div
            role="status"
            class="acrylic-tint-sakura rounded-2xl p-4 text-xs text-sakura-800 font-medium"
          >
            Daftar harga dengan ID tersebut tidak tersedia. Formulir dialihkan ke mode Buat Baru.
          </div>
        </Show>

        <Show
          when={!(params.id && detailQuery.isPending)}
          fallback={<ShimmerSkeleton variant="card" count={3} />}
        >
          <form onSubmit={(e) => void handleSubmit(e)} noValidate class="space-y-5">
            {/* 2-Lane Layout Full Width */}
            <div class="grid grid-cols-1 xl:grid-cols-12 gap-5 items-start">
              {/* Lane 1: Main Information */}
              <div class="xl:col-span-4 space-y-4">
                <AdaptiveCard
                  header={
                    <div>
                      <Heading level={2}>Main Information</Heading>
                      <Text variant="muted">Informasi dasar daftar harga & pelanggan.</Text>
                    </div>
                  }
                >
                  <div class="space-y-4">
                      <SearchableSelect
                      label="Customer *"
                      placeholder="Pilih pelanggan (maks 20)..."
                      searchPlaceholder="Cari nama pelanggan..."
                      value={customerId()}
                      options={customerOptions()}
                      loading={customerSearchQuery.isPending}
                      onSearchChange={setCustomerSearch}
                      onChange={(val) => {
                        setCustomerId(val);
                        handleFieldChange('customer_id');
                      }}
                      onBlur={() => validateSinglePath('customer_id')}
                      error={fieldErrors()['customer_id']}
                    />

                    <TextInput
                      label="Nama Daftar Harga *"
                      placeholder="Contoh: Daftar Harga Seragam Q4 2026"
                      value={name()}
                      onInput={(e) => {
                        setName(e.currentTarget.value);
                        handleFieldChange('name');
                      }}
                      onBlur={() => validateSinglePath('name')}
                      error={fieldErrors()['name']}
                    />

                    <Select
                      label="Status *"
                      value={status()}
                      onChange={(e) => {
                        setStatus(e.currentTarget.value as PriceListStatus);
                        handleFieldChange('status');
                      }}
                      error={fieldErrors()['status']}
                      options={[
                        { value: 'active', label: 'Aktif' },
                        { value: 'archived', label: 'Diarsipkan' },
                      ]}
                    />

                    <Textarea
                      label="Deskripsi (Opsional)"
                      placeholder="Catatan kontrak harga, termin, atau ketentuan khusus..."
                      value={description()}
                      maxLength={500}
                      onInput={(e) => {
                        setDescription(e.currentTarget.value);
                        handleFieldChange('description');
                      }}
                      onBlur={() => validateSinglePath('description')}
                      error={fieldErrors()['description']}
                    />
                  </div>
                </AdaptiveCard>
              </div>

              {/* Lane 2: Detail Information (Multi) */}
              <div class="xl:col-span-8 space-y-4">
                <AdaptiveCard
                  header={
                    <div class="flex flex-wrap items-center justify-between gap-2 w-full">
                      <div>
                        <Heading level={2}>Detail Information ({items.length} Item)</Heading>
                        <Text variant="muted">
                          Rincian item, harga satuan Rupiah, mockup (WEBP/PDF), serta biaya per size & per item.
                        </Text>
                      </div>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        leftIcon={<Plus class="w-3.5 h-3.5" />}
                        onClick={handleAddItem}
                      >
                        Tambah Item
                      </Button>
                    </div>
                  }
                >
                  <div class="space-y-4">
                    <For each={items}>
                      {(item, idx) => (
                        <div class={idx() > 0 ? 'pt-5 border-t border-dashed border-matcha-200 space-y-4' : 'space-y-4'}>
                          <div class="flex items-center justify-between gap-2 pb-2 border-b border-dashed border-matcha-200">
                            <span class="text-xs font-bold text-matcha-800">
                              Item #{idx() + 1}
                            </span>
                            <Button
                              type="button"
                              variant="ghost"
                              size="sm"
                              disabled={items.length <= 1}
                              aria-label={`Hapus item ${idx() + 1}`}
                              leftIcon={<Trash2 class="w-3.5 h-3.5 text-rose-600" />}
                              onClick={() => handleRemoveItem(idx())}
                            >
                              Hapus
                            </Button>
                          </div>

                          <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
                            <TextInput
                              label="SKU *"
                              placeholder="Contoh: KCS-30S-BLK"
                              value={item.sku}
                              onInput={(e) =>
                                updateItemField(idx(), 'sku', e.currentTarget.value)
                              }
                              onBlur={() => validateSinglePath(`items.${idx()}.sku`)}
                              error={fieldErrors()[`items.${idx()}.sku`]}
                              classNames={{ input: 'font-mono uppercase' }}
                            />

                            <TextInput
                              label="Nama Item *"
                              placeholder="Contoh: Kaos Combed 30s Custom"
                              value={item.item_name}
                              onInput={(e) =>
                                updateItemField(idx(), 'item_name', e.currentTarget.value)
                              }
                              onBlur={() => validateSinglePath(`items.${idx()}.item_name`)}
                              error={fieldErrors()[`items.${idx()}.item_name`]}
                            />

                            <TextInput
                              label="Durasi Pengerjaan (Hari)"
                              type="number"
                              min={0}
                              max={3650}
                              placeholder="0"
                              hint="Estimasi hari kerja dasar untuk item ini."
                              value={item.duration_days ?? 0}
                              onInput={(e) =>
                                updateItemField(idx(), 'duration_days', Number(e.currentTarget.value) || 0)
                              }
                              onBlur={() => validateSinglePath(`items.${idx()}.duration_days`)}
                              error={fieldErrors()[`items.${idx()}.duration_days`]}
                            />

                            <div class="md:col-span-2 rounded-xl border border-matcha-200/70 bg-matcha-50/20 p-3 space-y-3">
                              <div class="flex flex-wrap items-start justify-between gap-2">
                                <div class="min-w-0">
                                  <div class="text-xs font-semibold text-[#435246]">
                                    Harga Bertingkat *
                                  </div>
                                  <div class="text-[11px] text-[#5F6F62]">
                                    Min. qty tidak boleh sama. Wajib ada tier min. qty 1 sebagai harga dasar.
                                  </div>
                                </div>
                                <Button
                                  type="button"
                                  variant="outline"
                                  size="sm"
                                  disabled={item.tiers.length >= 20}
                                  leftIcon={<Plus class="w-3.5 h-3.5" />}
                                  onClick={() => handleAddTier(idx())}
                                >
                                  Tambah Tier
                                </Button>
                              </div>

                              <div class="space-y-2">
                                <For each={item.tiers}>
                                  {(tier, tierIdx) => (
                                    <div class="rounded-lg border border-matcha-200 bg-white p-2.5 space-y-2">
                                      <div class="flex flex-wrap items-center justify-between gap-2">
                                        <div class="flex flex-wrap items-center gap-2">
                                          <span class="text-[11px] font-bold uppercase tracking-wide text-matcha-800">
                                            Tier {tierIdx() + 1}
                                          </span>
                                          <span class="rounded-full bg-matcha-50 px-2 py-0.5 text-[10px] font-semibold text-matcha-700">
                                            Berlaku {tierRangeText(idx(), tierIdx())}
                                          </span>
                                        </div>
                                        <Button
                                          type="button"
                                          variant="ghost"
                                          size="sm"
                                          disabled={item.tiers.length <= 1}
                                          aria-label={`Hapus tier ${tierIdx() + 1} item ${idx() + 1}`}
                                          onClick={() => handleRemoveTier(idx(), tierIdx())}
                                        >
                                          <Trash2 class="w-3.5 h-3.5 text-rose-600" />
                                        </Button>
                                      </div>

                                      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
                                        <div class="space-y-1.5">
                                          <label class="block text-xs font-medium text-[#435246]">
                                            Min. Qty
                                          </label>
                                          <NumberStepper
                                            value={tier.min_qty}
                                            min={1}
                                            max={100000}
                                            onChange={(val) =>
                                              updateTierField(idx(), tierIdx(), 'min_qty', val)
                                            }
                                          />
                                          <Show
                                            when={
                                              fieldErrors()[
                                                `items.${idx()}.tiers.${tierIdx()}.min_qty`
                                              ]
                                            }
                                          >
                                            <p class="text-xs font-medium text-rose-600">
                                              {
                                                fieldErrors()[
                                                  `items.${idx()}.tiers.${tierIdx()}.min_qty`
                                                ]
                                              }
                                            </p>
                                          </Show>
                                        </div>

                                        <RupiahInput
                                          label="Harga Satuan"
                                          aria-label={`Harga satuan tier ${tierIdx() + 1} item ${idx() + 1}`}
                                          value={tier.unit_price}
                                          onValueChange={(val) =>
                                            updateTierField(idx(), tierIdx(), 'unit_price', val)
                                          }
                                          error={
                                            fieldErrors()[
                                              `items.${idx()}.tiers.${tierIdx()}.unit_price`
                                            ]
                                          }
                                        />
                                      </div>
                                    </div>
                                  )}
                                </For>
                              </div>

                              <Show when={fieldErrors()[`items.${idx()}.tiers`]}>
                                <p class="text-xs font-medium text-rose-600">
                                  {fieldErrors()[`items.${idx()}.tiers`]}
                                </p>
                              </Show>
                            </div>

                            <Textarea
                              label="Deskripsi Item *"
                              placeholder="Spesifikasi bahan, sablon, jahitan, finishing..."
                              value={item.description}
                              onInput={(e) =>
                                updateItemField(idx(), 'description', e.currentTarget.value)
                              }
                              onBlur={() => validateSinglePath(`items.${idx()}.description`)}
                              error={fieldErrors()[`items.${idx()}.description`]}
                              class="md:col-span-2"
                            />
                          </div>

                          {/* Multi Mockup Upload (hanya gambar / pdf) */}
                          <div class="border-t border-dashed border-matcha-200 pt-3 space-y-2.5">
                            <div class="flex flex-wrap items-center justify-between gap-2">
                              <span class="text-xs font-semibold text-[#435246]">
                                Mockup Desain (hanya gambar / pdf)
                              </span>
                              <label class="inline-flex items-center gap-1.5 px-3 h-8 rounded-lg border border-matcha-200 bg-white text-xs font-semibold text-matcha-800 hover:bg-matcha-50 cursor-pointer">
                                <Upload class="w-3.5 h-3.5" />
                                <span>
                                  {uploadingIndex() === idx()
                                    ? 'Memproses...'
                                    : 'Upload Mockup'}
                                </span>
                                <input
                                  type="file"
                                  accept="image/*,application/pdf"
                                  multiple
                                  class="hidden"
                                  onChange={(e) => {
                                    const files = e.currentTarget.files;
                                    void handleMockupUpload(idx(), files);
                                    e.currentTarget.value = '';
                                  }}
                                />
                              </label>
                            </div>
                            <Show when={item.mockups.length > 0}>
                              <div class="space-y-1.5">
                                <For each={item.mockups}>
                                  {(m, mockupIdx) => (
                                    <div class="flex flex-wrap items-center justify-between gap-2 py-1.5 px-2.5 rounded-lg bg-matcha-50/40">
                                      <div class="flex items-center gap-2 text-xs text-[#435246] min-w-0">
                                        {m.mime_type === 'application/pdf' ? (
                                          <FileText class="w-4 h-4 text-sakura-600 shrink-0" />
                                        ) : (
                                          <ImageIcon class="w-4 h-4 text-matcha-600 shrink-0" />
                                        )}
                                        <span class="font-medium truncate">{m.file_name}</span>
                                        <span class="px-1.5 py-0.5 rounded bg-white border border-matcha-200 text-[10px] font-mono uppercase shrink-0">
                                          {m.mime_type === 'application/pdf' ? 'PDF' : 'WEBP'}
                                        </span>
                                      </div>
                                      <div class="flex items-center gap-1.5 shrink-0">
                                        <Button
                                          type="button"
                                          variant="outline"
                                          size="sm"
                                          leftIcon={<Eye class="w-3.5 h-3.5" />}
                                          onClick={() => setPreviewMockup(m)}
                                        >
                                          Lihat Mockup
                                        </Button>
                                        <Button
                                          type="button"
                                          variant="ghost"
                                          size="sm"
                                          aria-label={`Hapus mockup ${m.file_name}`}
                                          onClick={() => handleRemoveMockup(idx(), mockupIdx())}
                                        >
                                          Hapus
                                        </Button>
                                      </div>
                                    </div>
                                  )}
                                </For>
                              </div>
                            </Show>
                          </div>

                          {/* Biaya tambahan per size & per item (stores IDs only) */}
                          <div class="border-t border-dashed border-matcha-200 pt-3 space-y-2.5">
                            <div class="flex items-center gap-1.5 text-xs font-semibold text-[#435246]">
                              <Layers class="w-3.5 h-3.5 text-matcha-600" />
                              <span>Biaya tambahan</span>
                            </div>
                            <div class="grid grid-cols-1 lg:grid-cols-2 gap-3">
                              {renderSurchargeGroup(
                                item,
                                idx(),
                                'per_size',
                                'Biaya per Size',
                                'Tambahan harga untuk ukuran tertentu, mis. XXL.'
                              )}
                              {renderSurchargeGroup(
                                item,
                                idx(),
                                'per_item',
                                'Biaya per Item',
                                'Tambahan harga yang berlaku untuk item ini, mis. lengan panjang.'
                              )}
                            </div>

                            <Show when={fieldErrors()[`items.${idx()}.surcharge_ids`]}>
                              <p class="text-xs font-medium text-rose-600">
                                {fieldErrors()[`items.${idx()}.surcharge_ids`]}
                              </p>
                            </Show>
                          </div>
                        </div>
                      )}
                    </For>
                  </div>
                </AdaptiveCard>
              </div>
            </div>

            {/* Footer Actions */}
            <div class="flex flex-wrap items-center justify-end gap-3 pt-2">
              <Button
                type="button"
                variant="outline"
                onClick={() => navigate('/price-lists')}
                disabled={isSubmitting()}
              >
                Batal
              </Button>
              <Can anyOf={['crm.pricelist.create', 'crm.pricelist.update']}>
              <Button
                type="submit"
                variant="primary"
                loading={isSubmitting()}
                leftIcon={<Save class="w-4 h-4" />}
              >
                {isEditMode() ? 'Simpan Perubahan' : 'Simpan Daftar Harga'}
              </Button>
              </Can>
            </div>
          </form>
        </Show>
      </div>

      <MockupPreviewModal
        mockup={previewMockup()}
        onClose={() => setPreviewMockup(null)}
      />
    </AppShell>
  );
}
