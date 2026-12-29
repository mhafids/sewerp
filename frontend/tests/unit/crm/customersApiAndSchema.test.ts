import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import {
  archiveCustomer,
  createCustomer,
  customerFormSchema,
  deleteCustomer,
  fetchCustomerById,
  fetchCustomers,
  INITIAL_CUSTOMERS,
  resetCustomersStore,
  updateCustomer,
} from '@/shared/APIs';
import { installPriceListAndSurchargeFetchMock } from './mockPriceListFetch';

describe('Customers Zod Strict Schema & Mock API', () => {
  let restoreFetch: (() => void) | undefined;

  beforeEach(() => {
    resetCustomersStore();
    restoreFetch = installPriceListAndSurchargeFetchMock();
  });

  afterEach(() => {
    restoreFetch?.();
  });

  it('rejects unknown keys via .strict()', () => {
    const res = customerFormSchema.safeParse({
      name: 'PT Contoh',
      phone: '081234567890',
      email: 'a@b.com',
      category: 'b2b',
      status: 'active',
      notes: '',
      extra_field: 'not-allowed',
      addresses: [
        {
          label: 'Kantor',
          recipient_name: 'Budi',
          recipient_phone: '081234567890',
          street: 'Jl. Merdeka No. 1',
          city: 'Bandung',
          province: 'Jawa Barat',
          postal_code: '40111',
          is_default: true,
        },
      ],
    });

    expect(res.success).toBe(false);
    if (!res.success) {
      expect(res.error.issues.some((i) => i.code === 'unrecognized_keys')).toBe(true);
    }
  });

  it('enforces exactly 1 default address for multi-address customers', () => {
    const baseAddr = {
      label: 'Kantor',
      recipient_name: 'Budi',
      recipient_phone: '081234567890',
      street: 'Jl. Merdeka No. 1',
      city: 'Bandung',
      province: 'Jawa Barat',
      postal_code: '40111',
    };

    const twoDefaults = customerFormSchema.safeParse({
      name: 'PT Contoh',
      phone: '081234567890',
      category: 'b2b',
      status: 'active',
      addresses: [
        { ...baseAddr, is_default: true },
        { ...baseAddr, label: 'Gudang', is_default: true },
      ],
    });
    expect(twoDefaults.success).toBe(false);

    const zeroDefaults = customerFormSchema.safeParse({
      name: 'PT Contoh',
      phone: '081234567890',
      category: 'b2b',
      status: 'active',
      addresses: [
        { ...baseAddr, is_default: false },
        { ...baseAddr, label: 'Gudang', is_default: false },
      ],
    });
    expect(zeroDefaults.success).toBe(false);

    const oneDefault = customerFormSchema.safeParse({
      name: 'PT Contoh',
      phone: '081234567890',
      category: 'b2b',
      status: 'active',
      addresses: [
        { ...baseAddr, is_default: true },
        { ...baseAddr, label: 'Gudang', is_default: false },
      ],
    });
    expect(oneDefault.success).toBe(true);
  });

  it('fetches, filters, creates, updates, archives, and deletes customers', async () => {
    const all = await fetchCustomers();
    expect(all.data.length).toBeGreaterThanOrEqual(0);

    const searched = await fetchCustomers({ search: 'Bandung' });
    expect(searched.data.length).toBeGreaterThan(0);

    const multi = await fetchCustomers({ addressType: 'multi' });
    expect(multi.data.every((c) => c.addresses.length > 1)).toBe(true);

    const created = await createCustomer({
      name: 'CV Baru Sejahtera',
      phone: '081122334455',
      email: 'halo@baru.co.id',
      category: 'retail',
      status: 'active',
      notes: 'Baru',
      addresses: [
        {
          label: 'Rumah',
          recipient_name: 'Sari',
          recipient_phone: '081122334455',
          street: 'Jl. Melati No. 10',
          city: 'Surabaya',
          province: 'Jawa Timur',
          postal_code: '60111',
          is_default: true,
        },
      ],
    });
    expect(created.id).toBeTruthy();

    const fetched = await fetchCustomerById(created.id);
    expect(fetched?.name).toBe('CV Baru Sejahtera');

    const updated = await updateCustomer(created.id, {
      name: 'CV Baru Sejahtera Tbk',
      phone: created.phone,
      email: created.email ?? '',
      category: created.category,
      status: created.status,
      notes: created.notes ?? '',
      addresses: created.addresses,
    });
    expect(updated.name).toBe('CV Baru Sejahtera Tbk');

    const archived = await archiveCustomer(created.id, true);
    expect(archived.status).toBe('archived');

    await deleteCustomer(created.id);
    const afterDelete = await fetchCustomerById(created.id);
    expect(afterDelete).toBeNull();
  });
});
