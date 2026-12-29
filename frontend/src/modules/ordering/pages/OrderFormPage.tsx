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
  Lock,
  Package,
  Plus,
  Truck,
  Save,
  Trash2,
  Upload,
  X,
} from 'lucide-solid';
import {
  createBiteshipRateMutation,
  createCourierDetailQuery,
  createCreateOrderMutation,
  createKalogOptionsQuery,
  createKalogRateMutation,
  createCustomerDetailQuery,
  createCustomerPriceListsQuery,
  createOrderCustomerSearchQuery,
  createOrderDetailQuery,
  createOrderSurchargeLookupQuery,
  createSearchActiveCouriersQuery,
  createUpdateOrderMutation,
  GARMENT_SIZE_VALUES,
  orderFormSchema,
  uploadOrderMockup,
  zodIssuesToFieldErrors,
  type BiteshipRateOption,
  type BiteshipRateQuote,
  type Courier,
  type CustomerAddress,
  type KalogRate,
  type OrderDetailItemInput,
  type OrderFormInput,
  type OrderShippingPlan,
  type OrderItemSizeRowInput,
  type OrderSizeOption,
  type PriceListDetailItem,
  type Surcharge,
} from '@/shared/APIs';
import {
  getPreferredKalogServiceId,
  getRoutableBiteshipServiceIds,
  matchKalogDestinationCode,
  resolveCourierShippingMode,
  selectKalogPackageProduct,
} from '../utils/order-shipping.utils';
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
import { formatDateIndo } from '@/shared/utils/date';
import { revokeMockupUrl } from '@/shared/utils/imageToWebp';

function createEmptySizeRow(size: OrderSizeOption = 'M'): OrderItemSizeRowInput {
  return {
    size,
    qty: 1,
    unit_price: 0,
    per_size_surcharge_ids: [],
  };
}

function createEmptyOrderItem(): OrderDetailItemInput {
  return {
    product_name: '',
    description: '',
    mockups: [],
    per_item_surcharge_ids: [],
    sizes: [createEmptySizeRow('M')],
  };
}

function resolveTierUnitPrice(plItem: PriceListDetailItem, totalItemQty: number): number {
  const sorted = [...plItem.tiers].sort((a, b) => a.min_qty - b.min_qty);
  let matched = sorted[0]?.unit_price ?? 0;
  for (const tier of sorted) {
    if (totalItemQty >= tier.min_qty) {
      matched = tier.unit_price;
    }
  }
  return matched;
}

export function OrderFormPage() {
  const params = useParams<{ id?: string }>();
  const navigate = useNavigate();

  const detailQuery = createOrderDetailQuery(() => params.id);
  const createMutation = createCreateOrderMutation();
  const updateMutation = createUpdateOrderMutation();

  const [customerSearch, setCustomerSearch] = createSignal('');
  const customerSearchQuery = createOrderCustomerSearchQuery(customerSearch);

  // Lane 1: Main Information
  const [customerId, setCustomerId] = createSignal('');
  const [name, setName] = createSignal('');
  const [description, setDescription] = createSignal('');
  const [deadline, setDeadline] = createSignal('');
  const [shippingFee, setShippingFee] = createSignal(0);
  const [perOrderSurchargeIds, setPerOrderSurchargeIds] = createSignal<string[]>([]);
  const [priceListId, setPriceListId] = createSignal('');

  // Shipping draft
  const customerDetailQuery = createCustomerDetailQuery(() => customerId() || undefined);
  const rateMutation = createBiteshipRateMutation();
  const kalogRateMutation = createKalogRateMutation();
  const [deliveryMode, setDeliveryMode] = createSignal<'pickup' | 'shipping'>('pickup');
  const [selectedAddressId, setSelectedAddressId] = createSignal('');
  const [courierSearch, setCourierSearch] = createSignal('');
  const couriersQuery = createSearchActiveCouriersQuery(courierSearch);
  const [selectedCourierId, setSelectedCourierId] = createSignal('');
  const [selectedServiceId, setSelectedServiceId] = createSignal('');
  const [rateQuote, setRateQuote] = createSignal<BiteshipRateQuote | null>(null);
  const [selectedRate, setSelectedRate] = createSignal<BiteshipRateOption | null>(null);
  const [kalogProductCode, setKalogProductCode] = createSignal('');
  const [kalogDestinationCode, setKalogDestinationCode] = createSignal('');
  const [kalogDestinationTouched, setKalogDestinationTouched] = createSignal(false);
  const [kalogRate, setKalogRate] = createSignal<KalogRate | null>(null);
  const [existingPlan, setExistingPlan] = createSignal<OrderShippingPlan | null>(null);
  const [actualWeight, setActualWeight] = createSignal(0);
  const [actualLength, setActualLength] = createSignal(0);
  const [actualWidth, setActualWidth] = createSignal(0);
  const [actualHeight, setActualHeight] = createSignal(0);

  const activeCouriers = createMemo<Courier[]>(() => couriersQuery.data ?? []);
  const selectedCourierQuery = createCourierDetailQuery(() => selectedCourierId() || undefined);
  const selectedCourier = createMemo<Courier | null>(
    () =>
      activeCouriers().find((c) => c.id === selectedCourierId()) ??
      (selectedCourierQuery.data?.id === selectedCourierId() ? selectedCourierQuery.data : null)
  );
  const courierOptions = createMemo(() => {
    const list = activeCouriers();
    const sel = selectedCourier();
    const merged = sel && !list.some((c) => c.id === sel.id) ? [sel, ...list] : list;
    return merged.map((c) => ({
      value: c.id,
      label: c.name,
      sublabel: `${c.code} · ${
        c.provider === 'kalog' || c.code === 'KLG'
          ? 'KALOG'
          : c.provider === 'biteship'
            ? 'Biteship'
            : 'Internal / Manual'
      }`,
    }));
  });
  const shippingMode = createMemo(() => resolveCourierShippingMode(selectedCourier()));
  const routableBiteshipServiceIds = createMemo(() => getRoutableBiteshipServiceIds(selectedCourier()));
  const manualCourierServices = createMemo(() =>
    (selectedCourier()?.services ?? []).filter((s) => s.status === 'active')
  );
  const kalogOptionsQuery = createKalogOptionsQuery(
    () => Boolean(customerId()) && deliveryMode() === 'shipping' && shippingMode() === 'kalog'
  );

  const customerPriceListsQuery = createCustomerPriceListsQuery(() => customerId() || undefined);
  const perOrderSurchargesQuery = createOrderSurchargeLookupQuery(() => 'per_order');
  const perItemSurchargesQuery = createOrderSurchargeLookupQuery(() => 'per_item');
  const perSizeSurchargesQuery = createOrderSurchargeLookupQuery(() => 'per_size');

  // Lane 2: Detail Information (Multi)
  const [items, setItems] = createStore<OrderDetailItemInput[]>([createEmptyOrderItem()]);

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

  const isEditMode = createMemo(() => Boolean(params.id && detailQuery.data));
  const isEditLocked = createMemo(() =>
    Boolean(isEditMode() && detailQuery.data && detailQuery.data.status !== 'draft')
  );

  createEffect(() => {
    const data = detailQuery.data;
    if (params.id && data && hydratedId() !== data.id) {
      setCustomerId(data.customer_id);
      setName(data.name);
      setDescription(data.description ?? '');
      setDeadline(data.deadline ?? '');
      setShippingFee(data.shipping_fee);
      setPerOrderSurchargeIds([...data.per_order_surcharge_ids]);
      setPriceListId(data.price_list_id ?? '');
      setItems(
        reconcile(
          data.items.length > 0
            ? data.items.map((it) => ({
                id: it.id,
                price_list_item_id: it.price_list_item_id,
                sku: it.sku,
                product_name: it.product_name,
                description: it.description,
                duration_days: it.estimated_days != null ? Math.max(0, it.base_days ?? 0) : undefined,
                mockups: it.mockups.map((m) => ({ ...m })),
                per_item_surcharge_ids: [...it.per_item_surcharge_ids],
                sizes: it.sizes.map((s) => ({
                  id: s.id,
                  size: s.size,
                  qty: s.qty,
                  unit_price: s.unit_price,
                  per_size_surcharge_ids: [...s.per_size_surcharge_ids],
                })),
              }))
            : [createEmptyOrderItem()]
        )
      );
      setFieldErrors({});
      setHasSubmitted(false);
      setSubmitIdempKey(generateIdempotencyKey());
      const plan = data.shipping_plan ?? null;
      setExistingPlan(plan);
      setDeliveryMode(plan?.customer_address_id ? 'shipping' : 'pickup');
      setSelectedAddressId(plan?.customer_address_id ?? '');
      setSelectedCourierId(plan?.courier_id ?? '');
      setSelectedServiceId(plan?.service_id ?? '');
      setRateQuote(null);
      setSelectedRate(null);
      setKalogRate(null);
      setKalogDestinationTouched(Boolean(plan?.destination_area_id));
      if (plan?.external_courier_code?.toLowerCase() === 'kalog') {
        setKalogProductCode(plan.external_service_code ?? '');
        setKalogDestinationCode(plan.destination_area_id ?? '');
      }
      if (plan && plan.weight_source === 'actual') {
        setActualWeight(plan.weight_grams || 0);
        setActualLength(plan.length_cm || 0);
        setActualWidth(plan.width_cm || 0);
        setActualHeight(plan.height_cm || 0);
      } else {
        setActualWeight(0);
        setActualLength(0);
        setActualWidth(0);
        setActualHeight(0);
      }
      setHydratedId(data.id);
    }
  });

  const customerAddresses = createMemo<CustomerAddress[]>(() => {
    const addrs = customerDetailQuery.data?.addresses ?? [];
    return [...addrs].sort((a, b) => Number(b.is_default) - Number(a.is_default));
  });
  const selectedAddress = createMemo(() => customerAddresses().find((a) => a.id === selectedAddressId()) ?? null);
  const totalOrderQty = createMemo(() =>
    Math.max(
      1,
      items.reduce((sum, it) => sum + it.sizes.reduce((s, row) => s + (row.qty || 0), 0), 0)
    )
  );
  const estimatedWeightGrams = createMemo(() => Math.max(1000, totalOrderQty() * 700));
  const kalogWeightKg = createMemo(() =>
    Math.max(1, Math.ceil((actualWeight() > 0 ? actualWeight() : estimatedWeightGrams()) / 1000))
  );
  const kalogOriginLabel = createMemo(() => {
    const opts = kalogOptionsQuery.data;
    if (!opts) return '';
    return opts.origins.find((o) => o.code === opts.default_origin)?.label ?? opts.default_origin;
  });

  const selectedKalogProduct = createMemo(() =>
    selectKalogPackageProduct(kalogOptionsQuery.data, kalogProductCode() || undefined)
  );

  createEffect(() => {
    const prod = selectedKalogProduct();
    if (prod && kalogProductCode() !== prod.code) {
      setKalogProductCode(prod.code);
    }
  });

  createEffect(() => {
    if (shippingMode() !== 'kalog' || kalogDestinationTouched()) return;
    const opts = kalogOptionsQuery.data;
    const addr = selectedAddress();
    if (!opts || !addr) return;
    const matched = matchKalogDestinationCode(addr, opts.destinations);
    if (matched) {
      setKalogDestinationCode(matched);
    }
  });

  const invalidateRate = () => {
    setRateQuote(null);
    setSelectedRate(null);
    setKalogRate(null);
    setExistingPlan(null);
    setShippingFee(0);
  };

  const clearKalogRate = () => {
    if (kalogRate() || existingPlan()) {
      setKalogRate(null);
      setExistingPlan(null);
      setShippingFee(0);
    }
  };

  createEffect(() => {
    const addrs = customerAddresses();
    if (!customerId() || deliveryMode() !== 'shipping' || addrs.length === 0) {
      return;
    }
    if (!selectedAddressId() || !addrs.some((a) => a.id === selectedAddressId())) {
      const def = addrs.find((a) => a.is_default) ?? addrs[0];
      if (!def) return;
      setSelectedAddressId(def.id);
      setRateQuote(null);
      setSelectedRate(null);
      setExistingPlan(null);
      if (!isEditMode()) setShippingFee(0);
    }
  });

  const handleSelectDeliveryMode = (mode: 'pickup' | 'shipping') => {
    if (mode === deliveryMode()) return;
    setDeliveryMode(mode);
    if (mode === 'pickup') {
      setSelectedAddressId('');
      setSelectedCourierId('');
      setSelectedServiceId('');
      setKalogDestinationCode('');
      setKalogDestinationTouched(false);
      invalidateRate();
    } else {
      const addrs = customerAddresses();
      if (addrs.length > 0) {
        const def = addrs.find((a) => a.is_default) ?? addrs[0];
        if (def) setSelectedAddressId(def.id);
      }
    }
  };

  const handleSelectAddress = (id: string) => {
    if (id === selectedAddressId()) return;
    setSelectedAddressId(id);
    setKalogDestinationCode('');
    setKalogDestinationTouched(false);
    invalidateRate();
  };

  const handleSelectCourier = (id: string) => {
    if (id === selectedCourierId()) return;
    setSelectedCourierId(id);
    setSelectedServiceId('');
    setKalogProductCode('');
    setKalogDestinationCode('');
    setKalogDestinationTouched(false);
    invalidateRate();
    const courier = activeCouriers().find((c) => c.id === id);
    const mode = resolveCourierShippingMode(courier);
    if (mode === 'kalog') {
      const kalogSvcId = getPreferredKalogServiceId(courier);
      if (kalogSvcId) setSelectedServiceId(kalogSvcId);
    } else if (mode === 'manual') {
      const activeServices = (courier?.services ?? []).filter((s) => s.status === 'active');
      const onlyService = activeServices[0];
      if (activeServices.length === 1 && onlyService) {
        setSelectedServiceId(onlyService.id);
      }
    }
  };

  const handleCheckRate = async () => {
    const addr = selectedAddress();
    if (!addr) {
      toast.error('Pilih alamat pengiriman dulu.');
      return;
    }
    if (shippingMode() !== 'biteship' || routableBiteshipServiceIds().length === 0) {
      toast.error('Pilih kurir Biteship yang memiliki layanan aktif dulu.');
      return;
    }
    const rateItems = items
      .map((it) => {
        const quantity = it.sizes.reduce((sum, row) => sum + (row.qty || 0), 0);
        const value = it.sizes.reduce((sum, row) => sum + (row.qty || 0) * (row.unit_price || 0), 0);
        return {
          name: it.product_name.trim() || 'Item pesanan',
          quantity: Math.max(1, quantity),
          value: Math.max(0, value),
        };
      })
      .filter((it) => it.quantity > 0);
    if (rateItems.length === 0) {
      toast.error('Isi item pesanan dulu sebelum cek ongkir.');
      return;
    }
    try {
      const quote = await rateMutation.mutateAsync({
        order_id: params.id,
        destination_postal_code: Number(addr.postal_code),
        weight_grams: actualWeight() > 0 ? actualWeight() : undefined,
        length_cm: actualLength() > 0 ? actualLength() : undefined,
        width_cm: actualWidth() > 0 ? actualWidth() : undefined,
        height_cm: actualHeight() > 0 ? actualHeight() : undefined,
        items: rateItems,
        service_ids: routableBiteshipServiceIds(),
      });
      setRateQuote(quote);
      setSelectedRate(null);
      setKalogRate(null);
      setExistingPlan(null);
      setShippingFee(0);
      if (quote.pricing.length === 0) {
        toast.error('Belum ada layanan kurir yang cocok untuk alamat ini.');
      }
    } catch (err: any) {
      toast.error(err?.problem?.detail || 'Gagal cek ongkir. Coba lagi.');
    }
  };

  const handleSelectRate = (rate: BiteshipRateOption) => {
    setSelectedRate(rate);
    setSelectedServiceId(rate.service_id);
    setKalogRate(null);
    setShippingFee(rate.price);
    setExistingPlan(null);
  };

  const handleCheckKalogRate = async () => {
    if (!selectedAddress()) {
      toast.error('Pilih alamat pengiriman dulu.');
      return;
    }
    const productCode = selectedKalogProduct()?.code || kalogOptionsQuery.data?.default_product || '';
    if (!productCode) {
      toast.error('Layanan Paket KALOG belum tersedia.');
      return;
    }
    if (!kalogDestinationCode()) {
      toast.error('Pilih kota tujuan KALOG dulu.');
      return;
    }
    try {
      const rate = await kalogRateMutation.mutateAsync({
        product_code: productCode,
        destination_code: kalogDestinationCode(),
        weight_kg: kalogWeightKg(),
      });
      setKalogRate(rate);
      setRateQuote(null);
      setSelectedRate(null);
      setExistingPlan(null);
      setShippingFee(rate.price);
    } catch (err: any) {
      toast.error(err?.problem?.detail || 'Gagal cek ongkir KALOG. Coba lagi.');
    }
  };

  const customerOptions = createMemo(() => {
    const list = customerSearchQuery.data ?? [];
    const options = list.map((c) => ({
      value: c.id,
      label: c.name,
      sublabel: `${c.code} • ${c.phone}`,
    }));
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

  const availablePriceLists = createMemo(() => customerPriceListsQuery.data ?? []);
  const hasCustomerPriceLists = createMemo(() => availablePriceLists().length > 0);
  const selectedPriceList = createMemo(() => availablePriceLists().find((pl) => pl.id === priceListId()) ?? null);

  const surchargeMap = createMemo(() => {
    const map = new Map<string, Surcharge>();
    for (const s of [
      ...(perOrderSurchargesQuery.data ?? []),
      ...(perItemSurchargesQuery.data ?? []),
      ...(perSizeSurchargesQuery.data ?? []),
    ]) {
      map.set(s.id, s);
    }
    return map;
  });

  const getPriceListItem = (plItemId?: string): PriceListDetailItem | undefined => {
    if (!plItemId) return undefined;
    return selectedPriceList()?.items.find((it) => it.id === plItemId);
  };

  // Sync tiered unit prices whenever an item is linked to a Price List item and its total qty changes
  const syncItemTierPriceIfLinked = (itemIdx: number) => {
    const item = items[itemIdx];
    if (!item) return;
    const plItem = getPriceListItem(item.price_list_item_id);
    if (!plItem) return;
    const totalQty = item.sizes.reduce((sum, r) => sum + r.qty, 0);
    const tierPrice = resolveTierUnitPrice(plItem, Math.max(1, totalQty));
    setItems(
      itemIdx,
      'sizes',
      produce((draft) => {
        for (const row of draft) {
          row.unit_price = tierPrice;
        }
      })
    );
  };

  const handleCustomerChange = (nextCustomerId: string) => {
    setCustomerId(nextCustomerId);
    setDeliveryMode('pickup');
    setSelectedAddressId('');
    setSelectedCourierId('');
    setSelectedServiceId('');
    setKalogDestinationCode('');
    setKalogDestinationTouched(false);
    setRateQuote(null);
    setSelectedRate(null);
    setKalogRate(null);
    setExistingPlan(null);
    setShippingFee(0);
    setPriceListId('');
    setItems(
      produce((draft) => {
        for (const item of draft) {
          item.price_list_item_id = undefined;
          item.sku = undefined;
        }
      })
    );
    handleFieldChange('customer_id');
  };

  const handlePriceListChange = (nextPlId: string) => {
    setPriceListId(nextPlId);
    setItems(
      produce((draft) => {
        for (const item of draft) {
          item.price_list_item_id = undefined;
          item.sku = undefined;
        }
      })
    );
  };

  const handleSelectPriceListItem = (itemIdx: number, plItemId: string) => {
    if (!plItemId) {
      setItems(itemIdx, 'price_list_item_id', undefined);
      setItems(itemIdx, 'sku', undefined);
      return;
    }
    const plItem = getPriceListItem(plItemId);
    if (!plItem) return;

    const item = items[itemIdx];
    if (!item) return;
    const totalQty = item.sizes.reduce((sum, r) => sum + r.qty, 0);
    const tierPrice = resolveTierUnitPrice(plItem, Math.max(1, totalQty));
    const map = surchargeMap();
    const plPerItemIds = plItem.surcharge_ids.filter((sid) => map.get(sid)?.scope === 'per_item');
    const plPerSizeIds = new Set(plItem.surcharge_ids.filter((sid) => map.get(sid)?.scope === 'per_size'));

    setItems(
      itemIdx,
      produce((draft) => {
        draft.price_list_item_id = plItem.id;
        draft.sku = plItem.sku;
        draft.product_name = plItem.item_name;
        draft.description = plItem.description;
        draft.duration_days = plItem.duration_days ?? 0;
        draft.mockups = plItem.mockups.map((m) => ({ ...m }));
        draft.per_item_surcharge_ids = [...plPerItemIds];
        for (const row of draft.sizes) {
          row.unit_price = tierPrice;
          row.per_size_surcharge_ids = row.per_size_surcharge_ids.filter((sid) => plPerSizeIds.has(sid));
        }
      })
    );
  };

  const buildPayload = (): OrderFormInput => {
    const addressId = selectedAddressId();
    return {
      customer_id: customerId(),
      name: name(),
      description: description().trim() || undefined,
      deadline: deadline(),
      price_list_id: priceListId() || undefined,
      shipping_fee: deliveryMode() === 'pickup' ? 0 : shippingFee(),
      per_order_surcharge_ids: [...perOrderSurchargeIds()],
      items: unwrap(items).map((it) => ({
        ...it,
        mockups: it.mockups.map((m) => ({ ...m })),
        per_item_surcharge_ids: [...it.per_item_surcharge_ids],
        sizes: it.sizes.map((s) => ({
          ...s,
          per_size_surcharge_ids: [...s.per_size_surcharge_ids],
        })),
      })),
      shipping:
        deliveryMode() === 'shipping' && addressId
          ? {
              customer_address_id: addressId,
              weight_grams: actualWeight() > 0 ? actualWeight() : undefined,
              length_cm: actualLength() > 0 ? actualLength() : undefined,
              width_cm: actualWidth() > 0 ? actualWidth() : undefined,
              height_cm: actualHeight() > 0 ? actualHeight() : undefined,
              courier_id:
                selectedRate()?.courier_id ??
                kalogRate()?.courier_id ??
                (selectedCourierId() || existingPlan()?.courier_id),
              service_id:
                selectedRate()?.service_id ??
                kalogRate()?.service_id ??
                (selectedServiceId() || existingPlan()?.service_id),
              biteship_quote_id: selectedRate()?.quote_id ?? existingPlan()?.biteship_quote_id,
              external_courier_code:
                selectedRate()?.courier_code ?? kalogRate()?.courier_code ?? existingPlan()?.external_courier_code,
              external_service_code:
                selectedRate()?.service_code ?? kalogRate()?.product_code ?? existingPlan()?.external_service_code,
              destination_area_id:
                kalogRate()?.destination_code ?? (kalogDestinationCode() || existingPlan()?.destination_area_id),
              destination_latitude: existingPlan()?.destination_latitude,
              destination_longitude: existingPlan()?.destination_longitude,
            }
          : undefined,
    };
  };

  const validateSinglePath = (path: string) => {
    const parsed = orderFormSchema.safeParse(buildPayload());
    setFieldErrors((prev) => {
      const next = { ...prev };
      if (parsed.success) {
        delete next[path];
        return next;
      }
      const allErrors = zodIssuesToFieldErrors(parsed.error.issues);
      if (allErrors[path]) next[path] = allErrors[path];
      else delete next[path];
      return next;
    });
  };

  const handleFieldChange = (path: string) => {
    if (hasSubmitted() || fieldErrors()[path]) {
      validateSinglePath(path);
    }
  };

  const handleMockupUpload = async (itemIdx: number, fileList: FileList | null) => {
    if (!fileList || fileList.length === 0) return;
    setUploadingIndex(itemIdx);
    let successCount = 0;
    try {
      for (const file of Array.from(fileList)) {
        try {
          const uploaded = await uploadOrderMockup(file);
          if (uploaded.url.startsWith('blob:')) {
            createdBlobUrls.add(uploaded.url);
          }
          setItems(
            itemIdx,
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
        toast.success(`${successCount} mockup berhasil ditambahkan.`);
      }
    } finally {
      setUploadingIndex(null);
    }
  };

  const handleRemoveMockup = (itemIdx: number, mockupIdx: number) => {
    const targetUrl = items[itemIdx]?.mockups[mockupIdx]?.url;
    if (targetUrl && createdBlobUrls.has(targetUrl)) {
      revokeMockupUrl(targetUrl);
      createdBlobUrls.delete(targetUrl);
    }
    setItems(
      itemIdx,
      'mockups',
      produce((draft) => {
        draft.splice(mockupIdx, 1);
      })
    );
  };

  const calcSizeRowTotal = (row: OrderItemSizeRowInput): number => {
    const map = surchargeMap();
    const perSizeUnit = row.per_size_surcharge_ids.reduce((sum, sid) => sum + (map.get(sid)?.amount ?? 0), 0);
    return (row.unit_price + perSizeUnit) * row.qty;
  };

  const calcItemTotal = (item: OrderDetailItemInput): number => {
    const map = surchargeMap();
    const perItemFlat = item.per_item_surcharge_ids.reduce((sum, sid) => sum + (map.get(sid)?.amount ?? 0), 0);
    const sizesTotal = item.sizes.reduce((sum, r) => sum + calcSizeRowTotal(r), 0);
    return sizesTotal + perItemFlat;
  };

  const subtotalItems = createMemo(() => items.reduce((sum, item) => sum + calcItemTotal(item), 0));
  const totalPerOrderSurcharges = createMemo(() => {
    const map = surchargeMap();
    return perOrderSurchargeIds().reduce((sum, sid) => sum + (map.get(sid)?.amount ?? 0), 0);
  });
  const grandTotal = createMemo(() => subtotalItems() + totalPerOrderSurcharges() + shippingFee());

  const calcItemEstimatedDays = (item: OrderDetailItemInput): number => {
    const map = surchargeMap();
    const plItem = getPriceListItem(item.price_list_item_id);
    const baseDays = item.duration_days ?? plItem?.duration_days ?? 0;
    const perItemDays = item.per_item_surcharge_ids.reduce((sum, sid) => sum + (map.get(sid)?.duration_days ?? 0), 0);
    const perSizeDays = item.sizes.reduce(
      (sum, row) => sum + row.per_size_surcharge_ids.reduce((s2, sid) => s2 + (map.get(sid)?.duration_days ?? 0), 0),
      0
    );
    return baseDays + perItemDays + perSizeDays;
  };

  const estimatedDays = createMemo(() => {
    const map = surchargeMap();
    const itemDays = items.reduce((sum, item) => sum + calcItemEstimatedDays(item), 0);
    const perOrderDays = perOrderSurchargeIds().reduce((sum, sid) => sum + (map.get(sid)?.duration_days ?? 0), 0);
    return itemDays + perOrderDays;
  });

  const isSubmitting = () => createMutation.isPending || updateMutation.isPending;

  const handleSubmit = async (e: Event) => {
    e.preventDefault();
    if (isEditLocked()) return;
    setHasSubmitted(true);

    const payload = buildPayload();
    const parsed = orderFormSchema.safeParse(payload);
    if (!parsed.success) {
      setFieldErrors(zodIssuesToFieldErrors(parsed.error.issues));
      toast.error('Periksa lagi isian formulir yang belum benar.');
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
        toast.success(`Order "${updated.name}" berhasil diperbarui (Draft).`);
        navigate(`/orders/${updated.id}`);
      } else {
        const created = await createMutation.mutateAsync({
          input: parsed.data,
          idempotencyKey: submitIdempKey(),
        });
        setSubmitIdempKey(generateIdempotencyKey());
        toast.success(`Order "${created.name}" berhasil dibuat (Draft).`);
        navigate(`/orders/${created.id}`);
      }
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal menyimpan pesanan.');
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
            aria-label="Kembali ke daftar order"
            onClick={() => navigate('/orders')}
            class="px-2.5"
          >
            <ArrowLeft class="w-4 h-4" />
          </Button>
          <div class="min-w-0">
            <Heading level={1} class="flex items-center gap-2">
              <Package class="w-6 h-6 text-matcha-600 shrink-0" />
              <span>{isEditMode() ? 'Ubah Pesanan (Draf)' : 'Buat Pesanan Baru'}</span>
            </Heading>
            <Text variant="caption" class="mt-0.5">
              Isi data utama dan daftar produk. Nomor pesanan dibuat otomatis.
            </Text>
          </div>
        </div>

        <Show when={isEditLocked()}>
          <div class="acrylic-tint-sakura rounded-2xl p-4 flex flex-wrap items-center justify-between gap-3">
            <div class="flex items-center gap-2 text-sm font-medium text-sakura-800">
              <Lock class="w-4 h-4 shrink-0" />
              <span>
                Pesanan ini berstatus <strong>{detailQuery.data?.status}</strong> dan tidak dapat diedit (hanya status
                Draft yang boleh diedit).
              </span>
            </div>
            <Button
              variant="outline"
              size="sm"
              leftIcon={<ArrowLeft class="w-3.5 h-3.5" />}
              onClick={() => navigate(`/orders/${params.id}`)}
            >
              Ke Detail Pesanan
            </Button>
          </div>
        </Show>

        <Show when={!(params.id && detailQuery.isPending)} fallback={<ShimmerSkeleton variant="card" count={3} />}>
          <form onSubmit={(e) => void handleSubmit(e)} noValidate class="space-y-5">
            <div class="grid grid-cols-1 xl:grid-cols-12 gap-5 items-start">
              {/* Lane 1: Main Information */}
              <div class="xl:col-span-4 space-y-4">
                <AdaptiveCard
                  header={
                    <div>
                      <Heading level={2}>Data Utama</Heading>
                      <Text variant="muted">Pelanggan, nama pesanan, ongkir, dan biaya per pesanan.</Text>
                    </div>
                  }
                >
                  <div class="space-y-4">
                    <SearchableSelect
                      label="Pelanggan *"
                      placeholder="Pilih pelanggan (maks 20)..."
                      searchPlaceholder="Cari nama pelanggan..."
                      value={customerId()}
                      options={customerOptions()}
                      loading={customerSearchQuery.isPending}
                      disabled={isEditLocked()}
                      onSearchChange={setCustomerSearch}
                      onChange={handleCustomerChange}
                      onBlur={() => validateSinglePath('customer_id')}
                      error={fieldErrors()['customer_id']}
                    />

                    <TextInput
                      label="Nama Pesanan *"
                      placeholder="Contoh: Seragam Kantor Q4 Batch 1"
                      value={name()}
                      disabled={isEditLocked()}
                      onInput={(e) => {
                        setName(e.currentTarget.value);
                        handleFieldChange('name');
                      }}
                      onBlur={() => validateSinglePath('name')}
                      error={fieldErrors()['name']}
                    />

                    <TextInput
                      label="Deadline *"
                      type="date"
                      value={deadline()}
                      disabled={isEditLocked()}
                      onInput={(e) => {
                        setDeadline(e.currentTarget.value);
                        handleFieldChange('deadline');
                      }}
                      onBlur={() => validateSinglePath('deadline')}
                      error={fieldErrors()['deadline']}
                    />

                    <Show when={hasCustomerPriceLists()}>
                      <SearchableSelect
                        label="Daftar Harga"
                        placeholder="Pilih daftar harga pelanggan (opsional)..."
                        searchPlaceholder="Cari daftar harga..."
                        clearable
                        disabled={isEditLocked()}
                        value={priceListId()}
                        options={availablePriceLists().map((pl) => ({
                          value: pl.id,
                          label: pl.name,
                          sublabel: `${pl.code} • ${pl.items.length} item`,
                        }))}
                        onChange={handlePriceListChange}
                      />
                    </Show>

                    <Textarea
                      label="Deskripsi (Opsional)"
                      placeholder="Catatan pesanan, jadwal, atau instruksi khusus..."
                      value={description()}
                      disabled={isEditLocked()}
                      maxLength={500}
                      onInput={(e) => {
                        setDescription(e.currentTarget.value);
                        handleFieldChange('description');
                      }}
                      error={fieldErrors()['description']}
                    />

                    {/* Per Order Surcharges (Optional) */}
                    <div class="rounded-xl border border-matcha-200/70 bg-matcha-50/20 p-3 space-y-2">
                      <div class="flex items-center justify-between gap-2">
                        <div>
                          <div class="text-xs font-semibold text-[#435246]">Biaya Tambahan per Pesanan (Opsional)</div>
                          <div class="text-[11px] text-[#5F6F62]">Biaya tambahan yang berlaku sekali per pesanan.</div>
                        </div>
                        <Button
                          type="button"
                          variant="outline"
                          size="sm"
                          disabled={isEditLocked()}
                          leftIcon={<Plus class="w-3.5 h-3.5" />}
                          onClick={() => {
                            const available = (perOrderSurchargesQuery.data ?? []).find(
                              (s) => !perOrderSurchargeIds().includes(s.id)
                            );
                            if (!available) {
                              toast.error('Semua opsi biaya tambahan per pesanan sudah dipilih.');
                              return;
                            }
                            setPerOrderSurchargeIds((prev) => [...prev, available.id]);
                          }}
                        >
                          Tambah
                        </Button>
                      </div>

                      <Show
                        when={perOrderSurchargeIds().length > 0}
                        fallback={<p class="text-xs text-[#5F6F62]">Tidak ada biaya tambahan per pesanan.</p>}
                      >
                        <div class="space-y-2">
                          <For each={perOrderSurchargeIds()}>
                            {(sid, sIdx) => {
                              const matched = () => surchargeMap().get(sid);
                              return (
                                <div class="flex items-center gap-2">
                                  <div class="flex-1 min-w-0">
                                    <SearchableSelect
                                      ariaLabel={`Surcharge per order ${sIdx() + 1}`}
                                      value={sid}
                                      disabled={isEditLocked()}
                                      options={(perOrderSurchargesQuery.data ?? []).map((s) => ({
                                        value: s.id,
                                        label: s.name,
                                        sublabel: `+${formatRupiah(s.amount)}`,
                                        disabled: s.id !== sid && perOrderSurchargeIds().includes(s.id),
                                      }))}
                                      onChange={(val) =>
                                        setPerOrderSurchargeIds((prev) =>
                                          prev.map((item, i) => (i === sIdx() ? val : item))
                                        )
                                      }
                                    />
                                  </div>
                                  <Show when={matched()}>
                                    {(m) => (
                                      <span class="text-xs font-mono text-[#435246] shrink-0">
                                        +{formatRupiah(m().amount)}
                                      </span>
                                    )}
                                  </Show>
                                  <Button
                                    type="button"
                                    variant="ghost"
                                    size="sm"
                                    disabled={isEditLocked()}
                                    aria-label="Hapus biaya tambahan per pesanan"
                                    leftIcon={<Trash2 class="w-3.5 h-3.5 text-rose-600" />}
                                    onClick={() =>
                                      setPerOrderSurchargeIds((prev) => prev.filter((_, i) => i !== sIdx()))
                                    }
                                  >
                                    Hapus
                                  </Button>
                                </div>
                              );
                            }}
                          </For>
                        </div>
                      </Show>
                    </div>
                  </div>
                </AdaptiveCard>

                {/* Summary Total Harga */}
                <AdaptiveCard header={<Heading level={2}>Summary Total Harga</Heading>}>
                  <div class="space-y-2 text-sm">
                    <div class="flex justify-between text-[#5F6F62]">
                      <span>Subtotal Produk ({items.length} item)</span>
                      <span class="font-mono tabular-nums">{formatRupiah(subtotalItems())}</span>
                    </div>
                    <div class="flex justify-between text-[#5F6F62]">
                      <span>Biaya Tambahan per Pesanan</span>
                      <span class="font-mono tabular-nums">+{formatRupiah(totalPerOrderSurcharges())}</span>
                    </div>
                    <div class="flex justify-between text-[#5F6F62]">
                      <span>Ongkos Kirim</span>
                      <span class="font-mono tabular-nums">+{formatRupiah(shippingFee())}</span>
                    </div>
                    <div class="flex justify-between pt-2.5 border-t border-matcha-200 font-bold text-base text-[#131B14]">
                      <span>Grand Total</span>
                      <span class="font-mono tabular-nums text-matcha-800">{formatRupiah(grandTotal())}</span>
                    </div>
                    <div class="flex justify-between pt-2 border-t border-matcha-100 text-[#435246]">
                      <span>Deadline</span>
                      <span class="font-semibold">{deadline() ? formatDateIndo(deadline()) : '-'}</span>
                    </div>
                  </div>
                </AdaptiveCard>
              </div>

              {/* Lane 2: Detail Information (Multi) */}
              <div class="xl:col-span-8 space-y-4">
                <AdaptiveCard
                  header={
                    <div class="flex flex-wrap items-center justify-between gap-2 w-full">
                      <div>
                        <Heading level={2}>Daftar Produk ({items.length})</Heading>
                        <Text variant="muted">
                          Rincian produk, mockup (WEBP/PDF), biaya tambahan per produk, & detail ukuran baju.
                        </Text>
                      </div>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        disabled={isEditLocked()}
                        leftIcon={<Plus class="w-3.5 h-3.5" />}
                        onClick={() =>
                          setItems(
                            produce((draft) => {
                              draft.push(createEmptyOrderItem());
                            })
                          )
                        }
                      >
                        Tambah Produk
                      </Button>
                    </div>
                  }
                >
                  <div class="space-y-6">
                    <For each={items}>
                      {(item, idx) => {
                        const linkedPlItem = () => getPriceListItem(item.price_list_item_id);
                        const isLockedByPriceList = () => Boolean(linkedPlItem());

                        const availablePerItemSurcharges = createMemo(() => {
                          const all = perItemSurchargesQuery.data ?? [];
                          const pl = linkedPlItem();
                          if (!pl) return all;
                          const allowed = new Set(pl.surcharge_ids);
                          return all.filter((s) => allowed.has(s.id));
                        });

                        const availablePerSizeSurcharges = createMemo(() => {
                          const all = perSizeSurchargesQuery.data ?? [];
                          const pl = linkedPlItem();
                          if (!pl) return all;
                          const allowed = new Set(pl.surcharge_ids);
                          return all.filter((s) => allowed.has(s.id));
                        });

                        return (
                          <div
                            class={idx() > 0 ? 'pt-6 border-t border-dashed border-matcha-200 space-y-4' : 'space-y-4'}
                          >
                            <div class="flex items-center justify-between gap-2 pb-2 border-b border-dashed border-matcha-200">
                              <span class="text-xs font-bold text-matcha-800">
                                Item #{idx() + 1}
                                {linkedPlItem() ? ` — ${linkedPlItem()!.sku}` : ''}
                              </span>
                              <Button
                                type="button"
                                variant="ghost"
                                size="sm"
                                disabled={items.length <= 1 || isEditLocked()}
                                leftIcon={<Trash2 class="w-3.5 h-3.5 text-rose-600" />}
                                onClick={() =>
                                  setItems(
                                    produce((draft) => {
                                      if (draft.length > 1) draft.splice(idx(), 1);
                                    })
                                  )
                                }
                              >
                                Hapus Produk
                              </Button>
                            </div>

                            <Show when={selectedPriceList()}>
                              {(pl) => (
                                <SearchableSelect
                                  label="Pilih Produk dari Price List (Opsional)"
                                  placeholder="Pilih produk price list atau isi manual..."
                                  searchPlaceholder="Cari kode atau nama produk..."
                                  clearable
                                  disabled={isEditLocked()}
                                  value={item.price_list_item_id ?? ''}
                                  options={pl().items.map((pli) => ({
                                    value: pli.id,
                                    label: pli.item_name,
                                    sublabel: `${pli.sku} • Dasar ${formatRupiah(pli.tiers[0]?.unit_price ?? 0)}`,
                                  }))}
                                  onChange={(val) => handleSelectPriceListItem(idx(), val)}
                                />
                              )}
                            </Show>

                            <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
                              <TextInput
                                label="Nama Produk *"
                                placeholder="Contoh: Kaos Combed 30s Custom"
                                value={item.product_name}
                                disabled={isEditLocked() || isLockedByPriceList()}
                                onInput={(e) => {
                                  setItems(idx(), 'product_name', e.currentTarget.value);
                                  handleFieldChange(`items.${idx()}.product_name`);
                                }}
                                error={fieldErrors()[`items.${idx()}.product_name`]}
                              />
                              <Textarea
                                label="Deskripsi Produk *"
                                placeholder="Detail bahan, sablon, jahitan, finishing..."
                                value={item.description}
                                disabled={isEditLocked() || isLockedByPriceList()}
                                onInput={(e) => {
                                  setItems(idx(), 'description', e.currentTarget.value);
                                  handleFieldChange(`items.${idx()}.description`);
                                }}
                                error={fieldErrors()[`items.${idx()}.description`]}
                              />
                            </div>

                            {/* Mockups (always editable even when Price List item selected) */}
                            <div class="border-t border-dashed border-matcha-200 pt-3 space-y-2">
                              <div class="flex flex-wrap items-center justify-between gap-2">
                                <span class="text-xs font-semibold text-[#435246]">
                                  Mockup Desain (Gambar → WEBP / PDF)
                                </span>
                                <label class="inline-flex items-center gap-1.5 px-3 h-8 rounded-lg border border-matcha-200 bg-white text-xs font-semibold text-matcha-800 hover:bg-matcha-50 cursor-pointer">
                                  <Upload class="w-3.5 h-3.5" />
                                  <span>{uploadingIndex() === idx() ? 'Memproses...' : 'Unggah Desain'}</span>
                                  <input
                                    type="file"
                                    accept="image/*,application/pdf"
                                    multiple
                                    disabled={isEditLocked()}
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
                                    {(m, mIdx) => (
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
                                            Preview
                                          </Button>
                                          <Button
                                            type="button"
                                            variant="ghost"
                                            size="sm"
                                            disabled={isEditLocked()}
                                            leftIcon={<Trash2 class="w-3.5 h-3.5 text-rose-600" />}
                                            onClick={() => handleRemoveMockup(idx(), mIdx())}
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

                            {/* Surcharges Per Produk */}
                            <div class="rounded-xl border border-matcha-200/70 bg-matcha-50/20 p-3 space-y-2">
                              <div class="flex items-center justify-between gap-2">
                                <div class="flex items-center gap-1.5 text-xs font-semibold text-[#435246]">
                                  <Layers class="w-3.5 h-3.5 text-matcha-600" />
                                  <span>
                                    Surcharges Per Item
                                    {isLockedByPriceList() ? ' (dari Daftar Harga)' : ''}
                                  </span>
                                </div>
                                <Button
                                  type="button"
                                  variant="outline"
                                  size="sm"
                                  disabled={isEditLocked() || availablePerItemSurcharges().length === 0}
                                  leftIcon={<Plus class="w-3.5 h-3.5" />}
                                  onClick={() => {
                                    const next = availablePerItemSurcharges().find(
                                      (s) => !item.per_item_surcharge_ids.includes(s.id)
                                    );
                                    if (!next) {
                                      toast.error('Semua biaya tambahan per produk sudah dipilih.');
                                      return;
                                    }
                                    setItems(
                                      idx(),
                                      'per_item_surcharge_ids',
                                      produce((draft) => {
                                        draft.push(next.id);
                                      })
                                    );
                                  }}
                                >
                                  Tambah
                                </Button>
                              </div>
                              <Show
                                when={item.per_item_surcharge_ids.length > 0}
                                fallback={<p class="text-xs text-[#5F6F62]">Tidak ada biaya tambahan per produk.</p>}
                              >
                                <div class="space-y-2">
                                  <For each={item.per_item_surcharge_ids}>
                                    {(sid, sIdx) => (
                                      <div class="flex items-center gap-2">
                                        <div class="flex-1 min-w-0">
                                          <SearchableSelect
                                            value={sid}
                                            disabled={isEditLocked()}
                                            options={availablePerItemSurcharges().map((s) => ({
                                              value: s.id,
                                              label: s.name,
                                              sublabel: `+${formatRupiah(s.amount)} flat`,
                                              disabled: s.id !== sid && item.per_item_surcharge_ids.includes(s.id),
                                            }))}
                                            onChange={(val) => setItems(idx(), 'per_item_surcharge_ids', sIdx(), val)}
                                          />
                                        </div>
                                        <Button
                                          type="button"
                                          variant="ghost"
                                          size="sm"
                                          disabled={isEditLocked()}
                                          leftIcon={<Trash2 class="w-3.5 h-3.5 text-rose-600" />}
                                          onClick={() =>
                                            setItems(
                                              idx(),
                                              'per_item_surcharge_ids',
                                              produce((draft) => {
                                                draft.splice(sIdx(), 1);
                                              })
                                            )
                                          }
                                        >
                                          Hapus
                                        </Button>
                                      </div>
                                    )}
                                  </For>
                                </div>
                              </Show>
                            </div>

                            {/* Detail Ukuran (Multiple) */}
                            <div class="rounded-xl border border-matcha-200/70 bg-white p-3 space-y-3">
                              <div class="flex items-center justify-between gap-2">
                                <span class="text-xs font-semibold text-[#435246]">
                                  Detail Ukuran Baju ({item.sizes.length} baris)
                                </span>
                                <Button
                                  type="button"
                                  variant="outline"
                                  size="sm"
                                  disabled={isEditLocked()}
                                  leftIcon={<Plus class="w-3.5 h-3.5" />}
                                  onClick={() => {
                                    const used = new Set(item.sizes.map((r) => r.size));
                                    const nextSize = GARMENT_SIZE_VALUES.find((sz) => !used.has(sz)) ?? 'Custom';
                                    const pl = linkedPlItem();
                                    const nextRow = createEmptySizeRow(nextSize);
                                    if (pl) {
                                      const totalQty = item.sizes.reduce((sum, r) => sum + r.qty, 0) + 1;
                                      nextRow.unit_price = resolveTierUnitPrice(pl, totalQty);
                                    }
                                    setItems(
                                      idx(),
                                      'sizes',
                                      produce((draft) => {
                                        draft.push(nextRow);
                                      })
                                    );
                                    syncItemTierPriceIfLinked(idx());
                                  }}
                                >
                                  Tambah Ukuran
                                </Button>
                              </div>

                              <div class="space-y-3">
                                <For each={item.sizes}>
                                  {(row, rIdx) => (
                                    <div class="p-3 rounded-lg border border-matcha-200 bg-matcha-50/25 space-y-3">
                                      <div class="grid grid-cols-1 sm:grid-cols-12 gap-2.5 items-end">
                                        <div class="sm:col-span-3">
                                          <Select
                                            label="Ukuran Baju *"
                                            value={row.size}
                                            disabled={isEditLocked()}
                                            options={GARMENT_SIZE_VALUES.map((sz) => ({
                                              value: sz,
                                              label: sz,
                                            }))}
                                            onChange={(e) => {
                                              setItems(
                                                idx(),
                                                'sizes',
                                                rIdx(),
                                                'size',
                                                e.currentTarget.value as OrderSizeOption
                                              );
                                              handleFieldChange(`items.${idx()}.sizes.${rIdx()}.size`);
                                            }}
                                            error={fieldErrors()[`items.${idx()}.sizes.${rIdx()}.size`]}
                                          />
                                        </div>

                                        <div class="sm:col-span-3">
                                          <label class="block text-sm font-medium text-[#435246] mb-1.5">Qty *</label>
                                          <NumberStepper
                                            value={row.qty}
                                            min={1}
                                            max={100000}
                                            onChange={(val) => {
                                              setItems(idx(), 'sizes', rIdx(), 'qty', val);
                                              syncItemTierPriceIfLinked(idx());
                                            }}
                                          />
                                        </div>

                                        <div class="sm:col-span-4">
                                          <RupiahInput
                                            label="Harga Satuan *"
                                            value={row.unit_price}
                                            disabled={isEditLocked() || isLockedByPriceList()}
                                            onValueChange={(val) => {
                                              setItems(idx(), 'sizes', rIdx(), 'unit_price', val);
                                            }}
                                            error={fieldErrors()[`items.${idx()}.sizes.${rIdx()}.unit_price`]}
                                          />
                                        </div>

                                        <div class="sm:col-span-2 flex justify-end">
                                          <Button
                                            type="button"
                                            variant="ghost"
                                            size="sm"
                                            disabled={item.sizes.length <= 1 || isEditLocked()}
                                            leftIcon={<Trash2 class="w-3.5 h-3.5 text-rose-600" />}
                                            onClick={() => {
                                              setItems(
                                                idx(),
                                                'sizes',
                                                produce((draft) => {
                                                  if (draft.length > 1) draft.splice(rIdx(), 1);
                                                })
                                              );
                                              syncItemTierPriceIfLinked(idx());
                                            }}
                                          >
                                            Hapus
                                          </Button>
                                        </div>
                                      </div>

                                      {/* Surcharges Per Size */}
                                      <div class="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-matcha-200/70">
                                        <div class="flex flex-wrap items-center gap-1.5">
                                          <span class="text-[11px] font-semibold text-[#5F6F62]">
                                            Surcharge Per Size:
                                          </span>
                                          <For each={row.per_size_surcharge_ids}>
                                            {(sid, sIdx) => {
                                              const s = () => surchargeMap().get(sid);
                                              return (
                                                <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-white border border-matcha-200 text-[11px]">
                                                  <span>
                                                    {s()?.name ?? sid} (+{formatRupiah(s()?.amount ?? 0)}/pcs)
                                                  </span>
                                                  <Show when={!isEditLocked()}>
                                                    <button
                                                      type="button"
                                                      onClick={() =>
                                                        setItems(
                                                          idx(),
                                                          'sizes',
                                                          rIdx(),
                                                          'per_size_surcharge_ids',
                                                          produce((draft) => {
                                                            draft.splice(sIdx(), 1);
                                                          })
                                                        )
                                                      }
                                                      class="text-rose-600 hover:text-rose-800"
                                                      aria-label="Hapus biaya tambahan per ukuran"
                                                    >
                                                      <X class="w-3 h-3" />
                                                    </button>
                                                  </Show>
                                                </span>
                                              );
                                            }}
                                          </For>
                                          <Show when={availablePerSizeSurcharges().length > 0 && !isEditLocked()}>
                                            <select
                                              aria-label={`Tambah biaya tambahan per ukuran baris ${rIdx() + 1}`}
                                              value=""
                                              onChange={(e) => {
                                                const val = e.currentTarget.value;
                                                if (!val) return;
                                                if (!row.per_size_surcharge_ids.includes(val)) {
                                                  setItems(
                                                    idx(),
                                                    'sizes',
                                                    rIdx(),
                                                    'per_size_surcharge_ids',
                                                    produce((draft) => {
                                                      draft.push(val);
                                                    })
                                                  );
                                                }
                                                e.currentTarget.value = '';
                                              }}
                                              class="h-7 px-2 rounded-lg border border-matcha-200 bg-white text-[11px] text-[#435246]"
                                            >
                                              <option value="">+ Surcharge Size</option>
                                              <For each={availablePerSizeSurcharges()}>
                                                {(s) => (
                                                  <option
                                                    value={s.id}
                                                    disabled={row.per_size_surcharge_ids.includes(s.id)}
                                                  >
                                                    {s.name} (+{formatRupiah(s.amount)}/pcs)
                                                  </option>
                                                )}
                                              </For>
                                            </select>
                                          </Show>
                                        </div>

                                        <div class="text-xs font-mono font-bold text-[#131B14]">
                                          Total Size: {formatRupiah(calcSizeRowTotal(row))}
                                        </div>
                                      </div>
                                    </div>
                                  )}
                                </For>
                              </div>

                              <div class="flex justify-end pt-2 border-t border-matcha-200 text-sm font-bold text-matcha-800 font-mono">
                                Total Produk #{idx() + 1}: {formatRupiah(calcItemTotal(item))}
                              </div>
                            </div>
                          </div>
                        );
                      }}
                    </For>
                  </div>
                </AdaptiveCard>
              </div>
            </div>

            {/* Shipping: alamat customer, cek ongkir, pilih kurir, lalu berat aktual di paling akhir */}
            <AdaptiveCard
              header={
                <div>
                  <Heading level={2} class="flex items-center gap-2">
                    <Truck class="w-5 h-5 text-matcha-600" />
                    Pengiriman
                  </Heading>
                  <Text variant="muted">Pilih alamat, cek ongkir, lalu simpan draft.</Text>
                </div>
              }
            >
              <div class="space-y-5">
                <Show
                  when={customerId()}
                  fallback={
                    <div class="rounded-xl border border-dashed border-matcha-200 p-4 text-sm text-[#5F6F62]">
                      Pilih pelanggan dulu untuk mengatur pengiriman atau pilih datang langsung.
                    </div>
                  }
                >
                  <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
                    <button
                      type="button"
                      disabled={isEditLocked()}
                      onClick={() => handleSelectDeliveryMode('pickup')}
                      class={`text-left rounded-xl border p-3 transition ${
                        deliveryMode() === 'pickup'
                          ? 'border-matcha-600 bg-matcha-50/60 ring-1 ring-matcha-500'
                          : 'border-matcha-200 bg-white hover:bg-matcha-50/30'
                      } ${isEditLocked() ? 'opacity-70 cursor-not-allowed' : ''}`}
                    >
                      <div class="font-semibold text-sm text-[#131B14]">Datang Langsung</div>
                      <div class="text-xs text-[#5F6F62] mt-0.5">
                        Pelanggan ambil di tempat — tanpa alamat &amp; ongkos kirim Rp 0.
                      </div>
                    </button>
                    <button
                      type="button"
                      disabled={isEditLocked()}
                      onClick={() => handleSelectDeliveryMode('shipping')}
                      class={`text-left rounded-xl border p-3 transition ${
                        deliveryMode() === 'shipping'
                          ? 'border-matcha-600 bg-matcha-50/60 ring-1 ring-matcha-500'
                          : 'border-matcha-200 bg-white hover:bg-matcha-50/30'
                      } ${isEditLocked() ? 'opacity-70 cursor-not-allowed' : ''}`}
                    >
                      <div class="font-semibold text-sm text-[#131B14]">Kirim ke Alamat</div>
                      <div class="text-xs text-[#5F6F62] mt-0.5">
                        Pilih alamat pelanggan, pilih kurir dari master data, cek ongkir, atau isi ongkir manual.
                      </div>
                    </button>
                  </div>

                  <Show when={deliveryMode() === 'shipping'}>
                    <div class="space-y-2">
                      <div class="text-sm font-semibold text-[#131B14]">Kirim ke mana?</div>
                      <Show
                        when={customerAddresses().length > 0}
                        fallback={
                          <p class="text-sm text-[#5F6F62]">
                            Pelanggan ini belum punya alamat. Pilih <strong>Datang Langsung</strong> di atas atau
                            tambahkan alamat di profil pelanggan.
                          </p>
                        }
                      >
                        <div class="grid grid-cols-1 md:grid-cols-2 gap-2">
                          <For each={customerAddresses()}>
                            {(addr) => (
                              <button
                                type="button"
                                disabled={isEditLocked()}
                                onClick={() => handleSelectAddress(addr.id)}
                                class={`text-left rounded-xl border p-3 space-y-1 transition ${
                                  selectedAddressId() === addr.id
                                    ? 'border-matcha-600 bg-matcha-50/60 ring-1 ring-matcha-500'
                                    : 'border-matcha-200 bg-white hover:bg-matcha-50/30'
                                } ${isEditLocked() ? 'opacity-70 cursor-not-allowed' : ''}`}
                              >
                                <div class="flex items-center gap-2 flex-wrap">
                                  <span class="font-semibold text-sm text-[#131B14]">{addr.label}</span>
                                  <Show when={addr.is_default}>
                                    <span class="text-[10px] font-semibold text-matcha-700 bg-matcha-100 rounded-full px-2 py-0.5">
                                      Alamat Utama
                                    </span>
                                  </Show>
                                </div>
                                <div class="text-xs text-[#435246]">
                                  {addr.recipient_name} · {addr.recipient_phone}
                                </div>
                                <div class="text-xs text-[#5F6F62]">
                                  {addr.street}, {addr.city}, {addr.province} {addr.postal_code}
                                </div>
                              </button>
                            )}
                          </For>
                        </div>
                      </Show>
                    </div>

                    <div class="rounded-xl border border-matcha-200 bg-matcha-50/30 p-3 space-y-1.5">
                      <div class="text-sm font-semibold text-[#131B14]">
                        Estimasi berat: {(estimatedWeightGrams() / 1000).toFixed(1)} kg
                      </div>
                      <div class="text-xs text-[#5F6F62]">
                        {totalOrderQty()} pcs × 700 gram (sudah termasuk kemasan)
                      </div>
                      <p class="text-[11px] text-[#5F6F62]">
                        Berat masih perkiraan. Kami pakai rata-rata seragam fullset 700 gram per pcs. Ongkir bisa
                        berubah setelah ditimbang kurir.
                      </p>
                    </div>

                    <div class="space-y-2">
                      <SearchableSelect
                        label="Pilih Kurir (Master Data Kurir)"
                        placeholder="Pilih kurir pengiriman..."
                        searchPlaceholder="Cari nama atau kode kurir..."
                        clearable
                        value={selectedCourierId()}
                        loading={couriersQuery.isPending}
                        disabled={isEditLocked()}
                        options={courierOptions()}
                        onSearchChange={setCourierSearch}
                        onChange={handleSelectCourier}
                      />
                    </div>

                    <Show when={shippingMode() === 'biteship'}>
                      <Show
                        when={routableBiteshipServiceIds().length > 0}
                        fallback={
                          <div class="rounded-xl border border-amber-200 bg-amber-50/40 p-3 text-xs text-amber-900 space-y-2">
                            <div>
                              Layanan Biteship untuk <strong>{selectedCourier()?.name}</strong> belum diaktifkan di
                              master kurir. Aktifkan di menu Kelola Kurir atau isi ongkir manual di bawah.
                            </div>
                            <Show when={manualCourierServices().length > 0}>
                              <Select
                                label="Layanan Kurir (Manual)"
                                value={selectedServiceId()}
                                disabled={isEditLocked()}
                                options={[
                                  { value: '', label: '-- Pilih layanan (opsional) --' },
                                  ...manualCourierServices().map((s) => ({
                                    value: s.id,
                                    label: s.sla_label ? `${s.name} (${s.sla_label})` : s.name,
                                  })),
                                ]}
                                onChange={(e) => setSelectedServiceId(e.currentTarget.value)}
                              />
                            </Show>
                          </div>
                        }
                      >
                        <div class="flex flex-wrap items-center gap-3">
                          <Button
                            type="button"
                            variant="outline"
                            disabled={!selectedAddress() || isEditLocked()}
                            loading={rateMutation.isPending}
                            leftIcon={<Package class="w-4 h-4" />}
                            onClick={() => void handleCheckRate()}
                          >
                            Cek Ongkir {selectedCourier()?.name}
                          </Button>
                          <Show when={rateQuote()}>
                            {(q) => (
                              <Text variant="caption">
                                Estimasi dipakai: {q().weight_source === 'actual' ? 'berat aktual' : '700 g fullset'} ·{' '}
                                {q().length_cm}×{q().width_cm}×{q().height_cm} cm
                              </Text>
                            )}
                          </Show>
                        </div>

                        <Show when={(rateQuote()?.pricing?.length ?? 0) > 0}>
                          <div class="space-y-2">
                            <div class="text-sm font-semibold text-[#131B14]">
                              Pilih Layanan {selectedCourier()?.name}
                            </div>
                            <div class="grid grid-cols-1 md:grid-cols-2 gap-2">
                              <For each={rateQuote()!.pricing}>
                                {(rate) => (
                                  <button
                                    type="button"
                                    disabled={isEditLocked()}
                                    onClick={() => handleSelectRate(rate)}
                                    class={`text-left rounded-xl border p-3 space-y-1 transition ${
                                      selectedRate()?.service_id === rate.service_id &&
                                      selectedRate()?.courier_code === rate.courier_code &&
                                      selectedRate()?.service_code === rate.service_code
                                        ? 'border-matcha-600 bg-matcha-50/60 ring-1 ring-matcha-500'
                                        : 'border-matcha-200 bg-white hover:bg-matcha-50/30'
                                    }`}
                                  >
                                    <div class="flex items-center justify-between gap-2">
                                      <span class="font-semibold text-sm text-[#131B14]">
                                        {rate.courier_name} — {rate.service_name}
                                      </span>
                                      <span class="font-mono font-bold text-sm text-matcha-800">
                                        {formatRupiah(rate.price)}
                                      </span>
                                    </div>
                                    <div class="text-xs text-[#5F6F62]">
                                      {rate.duration || rate.description || 'Estimasi sesuai kurir'}
                                    </div>
                                  </button>
                                )}
                              </For>
                            </div>
                          </div>
                        </Show>
                      </Show>
                    </Show>

                    <Show when={shippingMode() === 'kalog'}>
                      <div class="rounded-xl border border-amber-200 bg-amber-50/30 p-3 space-y-3">
                        <div>
                          <div class="text-sm font-semibold text-[#131B14]">Cek Ongkir KALOG (Kereta Api Logistik)</div>
                          <p class="text-[11px] text-[#5F6F62] mt-0.5">
                            Asal pengiriman:{' '}
                            <strong class="text-[#435246]">{kalogOriginLabel() || 'Jakarta Barat'}</strong> · Jenis
                            kiriman: <strong class="text-[#435246]">{selectedKalogProduct()?.label || 'Paket'}</strong>{' '}
                            (otomatis untuk kiriman baju).
                          </p>
                        </div>
                        <Show
                          when={kalogOptionsQuery.data}
                          fallback={
                            <div class="text-xs text-[#5F6F62]">
                              {kalogOptionsQuery.isError
                                ? 'Gagal memuat daftar kota KALOG. Coba muat ulang halaman.'
                                : 'Memuat daftar kota tujuan KALOG...'}
                            </div>
                          }
                        >
                          {(opts) => (
                            <div class="space-y-1">
                              <SearchableSelect
                                label="Kota Tujuan KALOG *"
                                placeholder="Cari kota tujuan KALOG..."
                                searchPlaceholder="Contoh: Surabaya, Bandung..."
                                clearable
                                value={kalogDestinationCode()}
                                disabled={isEditLocked()}
                                options={opts().destinations.map((o) => ({ value: o.code, label: o.label }))}
                                onChange={(value) => {
                                  setKalogDestinationTouched(true);
                                  setKalogDestinationCode(value);
                                  clearKalogRate();
                                }}
                              />
                              <Show when={selectedAddress()?.city}>
                                <p class="text-[11px] text-[#5F6F62]">
                                  {kalogDestinationCode()
                                    ? `Dicocokkan dari kota alamat customer (${selectedAddress()!.city}). Bisa diubah bila perlu.`
                                    : `Kota "${selectedAddress()!.city}" belum cocok otomatis — pilih kota tujuan KALOG terdekat.`}
                                </p>
                              </Show>
                            </div>
                          )}
                        </Show>
                        <div class="flex flex-wrap items-center gap-3">
                          <Button
                            type="button"
                            variant="outline"
                            disabled={
                              !selectedAddress() || !kalogDestinationCode() || !kalogOptionsQuery.data || isEditLocked()
                            }
                            loading={kalogRateMutation.isPending}
                            leftIcon={<Package class="w-4 h-4" />}
                            onClick={() => void handleCheckKalogRate()}
                          >
                            Cek Ongkir KALOG
                          </Button>
                          <Text variant="caption">Estimasi berat KALOG: {kalogWeightKg()} kg (dibulatkan ke atas)</Text>
                        </div>
                        <Show when={kalogRate()}>
                          {(rate) => (
                            <div class="rounded-lg border border-amber-200 bg-white p-2.5 text-xs text-[#435246] space-y-0.5">
                              <div class="flex items-center justify-between gap-2">
                                <span class="font-semibold text-[#131B14]">
                                  {rate().product_label} · {rate().origin_label} → {rate().destination_label}
                                </span>
                                <span class="font-mono font-bold text-matcha-800">{formatRupiah(rate().price)}</span>
                              </div>
                              <div>{rate().weight_kg} kg · estimasi tarif KALOG</div>
                              <div class="text-[11px] text-[#5F6F62]">{rate().disclaimer}</div>
                            </div>
                          )}
                        </Show>
                      </div>
                    </Show>

                    <Show when={shippingMode() === 'manual'}>
                      <div class="rounded-xl border border-matcha-200 bg-matcha-50/20 p-3 space-y-3">
                        <Show when={manualCourierServices().length > 0}>
                          <Select
                            label={`Layanan ${selectedCourier()?.name ?? 'Kurir'}`}
                            value={selectedServiceId()}
                            disabled={isEditLocked()}
                            options={[
                              { value: '', label: '-- Pilih layanan (opsional) --' },
                              ...manualCourierServices().map((s) => ({
                                value: s.id,
                                label: s.sla_label ? `${s.name} (${s.sla_label})` : s.name,
                              })),
                            ]}
                            onChange={(e) => setSelectedServiceId(e.currentTarget.value)}
                          />
                        </Show>
                        <p class="text-xs text-[#5F6F62]">
                          Kurir ini tidak terhubung cek ongkir otomatis. Isi ongkos kirim secara manual di bawah.
                        </p>
                      </div>
                    </Show>

                    <Show when={selectedRate() || kalogRate() || existingPlan()}>
                      <div class="rounded-xl border border-matcha-200 bg-white p-3 text-xs text-[#435246]">
                        Kurir dipilih:{' '}
                        <strong class="text-[#131B14]">
                          {(selectedRate()?.courier_name ??
                            kalogRate()?.courier_name ??
                            existingPlan()?.courier_name) ||
                            '-'}
                          {' — '}
                          {(selectedRate()?.service_name ??
                            kalogRate()?.service_name ??
                            existingPlan()?.service_name) ||
                            '-'}
                        </strong>
                        <Show when={selectedRate()?.quote_id ?? existingPlan()?.biteship_quote_id}>
                          {' '}
                          · Quote tersimpan
                        </Show>
                        <Show when={kalogRate()}>
                          {(rate) => (
                            <span>
                              {' '}
                              · {rate().origin_label} → {rate().destination_label} ({rate().weight_kg} kg)
                            </span>
                          )}
                        </Show>
                      </div>
                    </Show>

                    <div class="max-w-xs">
                      <RupiahInput
                        label="Ongkos Kirim (Rp)"
                        value={shippingFee()}
                        disabled={isEditLocked() || Boolean(selectedRate()) || Boolean(kalogRate())}
                        onValueChange={(val) => {
                          setShippingFee(val);
                          setSelectedRate(null);
                          setKalogRate(null);
                          setExistingPlan(null);
                          handleFieldChange('shipping_fee');
                        }}
                        error={fieldErrors()['shipping_fee']}
                      />
                      <Show when={!selectedRate() && !kalogRate()}>
                        <p class="text-[11px] text-[#5F6F62] mt-1">
                          Bisa isi manual kalau tidak memakai cek ongkir Biteship/KALOG.
                        </p>
                      </Show>
                    </div>

                    {/* Berat & dimensi aktual selalu di paling akhir */}
                    <div class="rounded-xl border border-slate-200 bg-white p-4 space-y-3">
                      <div>
                        <div class="text-sm font-semibold text-[#131B14]">Berat & Dimensi Aktual (Opsional)</div>
                        <p class="text-xs text-[#5F6F62] mt-0.5">
                          Isi kalau sudah ditimbang. Kalau diubah, cek ongkir ulang ya.
                        </p>
                      </div>
                      <div class="grid grid-cols-2 md:grid-cols-4 gap-3">
                        <TextInput
                          label="Berat (gram)"
                          type="number"
                          value={actualWeight() ? String(actualWeight()) : ''}
                          disabled={isEditLocked()}
                          placeholder={String(estimatedWeightGrams())}
                          onInput={(e) => setActualWeight(Math.max(0, Number(e.currentTarget.value) || 0))}
                          onChange={() => invalidateRate()}
                        />
                        <TextInput
                          label="Panjang (cm)"
                          type="number"
                          value={actualLength() ? String(actualLength()) : ''}
                          disabled={isEditLocked()}
                          placeholder="30"
                          onInput={(e) => setActualLength(Math.max(0, Number(e.currentTarget.value) || 0))}
                          onChange={() => invalidateRate()}
                        />
                        <TextInput
                          label="Lebar (cm)"
                          type="number"
                          value={actualWidth() ? String(actualWidth()) : ''}
                          disabled={isEditLocked()}
                          placeholder="25"
                          onInput={(e) => setActualWidth(Math.max(0, Number(e.currentTarget.value) || 0))}
                          onChange={() => invalidateRate()}
                        />
                        <TextInput
                          label="Tinggi (cm)"
                          type="number"
                          value={actualHeight() ? String(actualHeight()) : ''}
                          disabled={isEditLocked()}
                          placeholder="10"
                          onInput={(e) => setActualHeight(Math.max(0, Number(e.currentTarget.value) || 0))}
                          onChange={() => invalidateRate()}
                        />
                      </div>
                    </div>
                  </Show>
                </Show>
              </div>
            </AdaptiveCard>

            {/* Footer */}
            <div class="flex flex-wrap items-center justify-end gap-3 pt-2">
              <Button
                type="button"
                variant="outline"
                leftIcon={<X class="w-4 h-4" />}
                onClick={() => navigate('/orders')}
                disabled={isSubmitting()}
              >
                Batal
              </Button>
              <Show when={!isEditLocked()}>
                <Can anyOf={['ordering.order.create', 'ordering.order.update']}>
                  <Button type="submit" variant="primary" loading={isSubmitting()} leftIcon={<Save class="w-4 h-4" />}>
                    {isEditMode() ? 'Simpan Perubahan (Draft)' : 'Simpan Order (Draft)'}
                  </Button>
                </Can>
              </Show>
            </div>
          </form>
        </Show>
      </div>

      <MockupPreviewModal mockup={previewMockup()} onClose={() => setPreviewMockup(null)} />
    </AppShell>
  );
}
