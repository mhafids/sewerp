import { describe, expect, it } from 'vitest';
import type { Courier, KalogOptions } from '@/shared/APIs';
import {
  getPreferredKalogServiceId,
  getRoutableBiteshipServiceIds,
  matchKalogDestinationCode,
  resolveCourierShippingMode,
  selectKalogPackageProduct,
} from '@/modules/ordering/utils/order-shipping.utils';

function makeCourier(overrides: Partial<Courier>): Courier {
  return {
    id: 'cur-1',
    code: 'JNE',
    name: 'JNE',
    type: 'regular',
    status: 'active',
    updated_at: '2026-12-27T00:00:00Z',
    ...overrides,
  };
}

describe('order-shipping.utils', () => {
  it('resolves courier shipping mode from master courier provider and code', () => {
    expect(resolveCourierShippingMode(null)).toBeNull();
    expect(resolveCourierShippingMode(makeCourier({ code: 'KLG', provider: 'kalog' }))).toBe('kalog');
    expect(resolveCourierShippingMode(makeCourier({ code: 'KLG', provider: '' }))).toBe('kalog');
    expect(resolveCourierShippingMode(makeCourier({ code: 'JNE', provider: 'biteship' }))).toBe('biteship');
    expect(
      resolveCourierShippingMode(
        makeCourier({
          code: 'OWN',
          provider: 'internal',
          services: [],
        })
      )
    ).toBe('manual');
  });

  it('collects only active routable Biteship service IDs', () => {
    const courier = makeCourier({
      provider: 'biteship',
      services: [
        {
          id: 'svc-active',
          courier_id: 'cur-1',
          code: 'REG',
          name: 'JNE Reguler',
          service_type: 'regular',
          status: 'active',
          integration_provider: 'biteship',
          external_status: 'active',
        },
        {
          id: 'svc-unknown',
          courier_id: 'cur-1',
          code: 'YES',
          name: 'JNE YES',
          service_type: 'next_day',
          status: 'active',
          integration_provider: 'biteship',
          external_status: 'unknown',
        },
        {
          id: 'svc-inactive',
          courier_id: 'cur-1',
          code: 'OKE',
          name: 'JNE OKE',
          service_type: 'economy',
          status: 'inactive',
          integration_provider: 'biteship',
          external_status: 'active',
        },
      ],
    });

    expect(getRoutableBiteshipServiceIds(courier)).toEqual(['svc-active']);
  });

  it('selects Paket product for KALOG garment shipments', () => {
    const opts: KalogOptions = {
      products: [
        { code: '1000024', label: 'Sepeda Motor' },
        { code: '1000025', label: 'Paket' },
        { code: '1000026', label: 'Hewan Peliharaan' },
      ],
      origins: [{ code: '1101486', label: 'Jakarta Barat' }],
      destinations: [{ code: '2001', label: 'SURABAYA' }],
      default_product: '1000025',
      default_origin: '1101486',
      disclaimer: 'Estimasi',
    };

    expect(selectKalogPackageProduct(opts)?.code).toBe('1000025');
    expect(selectKalogPackageProduct({ ...opts, default_product: '1000024' })?.code).toBe('1000025');
    expect(selectKalogPackageProduct(opts, '1000024')?.code).toBe('1000025');
    expect(selectKalogPackageProduct(opts, '1000026')?.code).toBe('1000025');
  });

  it('prefers RAIL active service for KALOG courier', () => {
    const kalog = makeCourier({
      code: 'KLG',
      provider: 'kalog',
      services: [
        {
          id: 'svc-other',
          courier_id: 'cur-klg',
          code: 'STD',
          name: 'KALOG Standard',
          service_type: 'rail',
          status: 'active',
        },
        {
          id: 'svc-rail',
          courier_id: 'cur-klg',
          code: 'RAIL',
          name: 'KALOG Express',
          service_type: 'rail',
          status: 'active',
        },
      ],
    });
    expect(getPreferredKalogServiceId(kalog)).toBe('svc-rail');
  });

  it('matches KALOG destination code from customer address city', () => {
    const destinations = [
      { code: 'D-BDG', label: 'BANDUNG' },
      { code: 'D-SBY', label: 'SURABAYA' },
      { code: 'D-JKT', label: 'JAKARTA' },
      { code: 'D-SDA', label: 'SIDOARJO' },
    ];

    expect(matchKalogDestinationCode({ city: 'Kota Bandung', province: 'Jawa Barat' }, destinations)).toBe('D-BDG');
    expect(matchKalogDestinationCode({ city: 'Kab. Sidoarjo', province: 'Jawa Timur' }, destinations)).toBe('D-SDA');
    expect(matchKalogDestinationCode({ city: 'Jakarta Selatan', province: 'DKI Jakarta' }, destinations)).toBe('D-JKT');
    expect(matchKalogDestinationCode({ city: 'Kota Tidak Ada', province: 'Unknown' }, destinations)).toBe('');
  });
});
