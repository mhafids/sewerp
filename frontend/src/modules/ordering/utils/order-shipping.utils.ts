import type { Courier, CustomerAddress, KalogOption, KalogOptions } from '@/shared/APIs';

export type CourierShippingMode = 'biteship' | 'kalog' | 'manual';

export function resolveCourierShippingMode(courier?: Courier | null): CourierShippingMode | null {
  if (!courier) return null;
  const provider = courier.provider?.toLowerCase().trim() ?? '';
  const code = courier.code.toUpperCase().trim();
  const services = courier.services ?? [];

  if (
    provider === 'kalog' ||
    code === 'KLG' ||
    services.some((s) => s.integration_provider?.toLowerCase() === 'kalog')
  ) {
    return 'kalog';
  }
  if (
    provider === 'biteship' ||
    services.some((s) => s.integration_provider?.toLowerCase() === 'biteship')
  ) {
    return 'biteship';
  }
  return 'manual';
}

export function getRoutableBiteshipServiceIds(courier?: Courier | null): string[] {
  if (!courier?.services) return [];
  return courier.services
    .filter(
      (s) =>
        s.status === 'active' &&
        s.integration_provider?.toLowerCase() === 'biteship' &&
        s.external_status === 'active'
    )
    .map((s) => s.id);
}

export function getPreferredKalogServiceId(courier?: Courier | null): string {
  const activeServices = (courier?.services ?? []).filter((s) => s.status === 'active');
  const rail = activeServices.find((s) => s.code.toUpperCase().trim() === 'RAIL');
  return rail?.id ?? activeServices[0]?.id ?? '';
}

const NON_GARMENT_PRODUCT_RE = /motor|sepeda|hewan|tanaman|dokumen/i;

export function selectKalogPackageProduct(
  opts?: KalogOptions | null,
  preferredCode?: string
): KalogOption | undefined {
  if (!opts || opts.products.length === 0) return undefined;
  const products = opts.products;
  const garmentSafe = products.filter((p) => !NON_GARMENT_PRODUCT_RE.test(p.label));

  if (preferredCode) {
    const preferred = garmentSafe.find((p) => p.code === preferredCode);
    if (preferred) return preferred;
  }

  const exactPaket = garmentSafe.find((p) => /\bpaket\b/i.test(p.label));
  if (exactPaket) return exactPaket;

  const partialPaket = garmentSafe.find((p) => /paket/i.test(p.label));
  if (partialPaket) return partialPaket;

  if (opts.default_product) {
    const def = garmentSafe.find((p) => p.code === opts.default_product);
    if (def) return def;
  }
  return garmentSafe[0] ?? products[0];
}

function normalizeCityName(raw: string): string {
  return raw
    .toLowerCase()
    .replace(/[.,\-_/]+/g, ' ')
    .replace(/\b(kota|kabupaten|kab|administrasi|adm)\b/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();
}

export function matchKalogDestinationCode(
  address: Pick<CustomerAddress, 'city' | 'province'> | null | undefined,
  destinations: KalogOption[]
): string {
  if (!address?.city || destinations.length === 0) return '';
  const target = normalizeCityName(address.city);
  if (!target) return '';

  const exact = destinations.find((d) => normalizeCityName(d.label) === target);
  if (exact) return exact.code;

  const substringMatches = destinations
    .map((d) => ({ option: d, norm: normalizeCityName(d.label) }))
    .filter(({ norm }) => norm.length > 0 && (target.includes(norm) || norm.includes(target)))
    .sort((a, b) => b.norm.length - a.norm.length);
  if (substringMatches.length > 0) return substringMatches[0].option.code;

  const firstToken = target.split(' ')[0];
  if (firstToken && firstToken.length >= 3) {
    const tokenMatch = destinations.find((d) => {
      const norm = normalizeCityName(d.label);
      return norm === firstToken || norm.startsWith(firstToken + ' ');
    });
    if (tokenMatch) return tokenMatch.code;
  }

  return '';
}
