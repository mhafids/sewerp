import { render } from '@solidjs/testing-library';
import { describe, expect, it, vi } from 'vitest';
import { PrintCourierLabelPage } from '@/modules/ordering/pages/PrintCourierLabelPage';

vi.mock('@solidjs/router', () => ({
  useParams: () => ({ id: 'order-1' }),
}));

vi.mock('@/shared/contexts/SiteSettingsContext', () => ({
  useSiteSettings: () => ({
    companyName: () => 'Believe',
    squareLogoUrl: () => 'https://example.com/logo.png',
    wideLogoUrl: () => 'https://example.com/wide.png',
    settings: () => ({
      company_name: 'Believe',
      legal_name: '',
      tax_id: '',
      phone: '0812-0000-0000',
      whatsapp: '',
      email: '',
      website: '',
      address_street: 'Jl. Contoh Alamat No. 10',
      address_city: 'Bandung',
      address_province: 'Jawa Barat',
      address_postal_code: '40111',
      document_footer_note: '',
      signer_name: '',
      signer_title: '',
      bank_accounts: [],
      logos: {},
      updated_at: '',
    }),
  }),
}));

vi.mock('@/shared/APIs', () => ({
  createOrderDetailQuery: () => ({
    data: {
      id: 'order-1',
      code: 'TRIDLNG2277',
      customer_id: 'cust-1',
      customer_name: 'pt hujan reda',
      items: [{ total_qty: 1 }],
    },
  }),
  createCustomerDetailQuery: () => ({
    data: {
      id: 'cust-1',
      addresses: [
        {
          is_default: true,
          recipient_name: 'sugiono',
          street: 'Jl sukamakmur no 98',
          city: 'Bandung',
          province: 'Jawa barat',
          postal_code: '60986',
          recipient_phone: '089765432567',
        },
      ],
    },
  }),
}));

describe('PrintCourierLabelPage', () => {
  it('renders company name without logo image and without QR code', () => {
    const { container, getByText } = render(() => <PrintCourierLabelPage />);

    expect(getByText('Believe')).toBeInTheDocument();
    expect(getByText('pt hujan reda')).toBeInTheDocument();
    expect(getByText(/TRIDLNG2277 • 1 item • 1 pcs/)).toBeInTheDocument();

    // Tidak ada logo <img> di stiker label pengiriman
    expect(container.querySelectorAll('img').length).toBe(0);
    // Tidak ada QR code (.print-qr) di stiker label pengiriman
    expect(container.querySelector('.print-qr')).toBeNull();
  });
});
