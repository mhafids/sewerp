import { Show } from 'solid-js';
import { useParams } from '@solidjs/router';
import { createCustomerDetailQuery, createOrderDetailQuery } from '@/shared/APIs';
import { QrCodeSvg } from '@/shared/components/print/QrCodeSvg';
import { PrintLayout } from '@/shared/components/print/PrintLayout';
import { COMPANY_PROFILE } from '@/shared/constants/company';

export function PrintCourierLabelPage() {
  const params = useParams<{ id: string }>();
  const orderQuery = createOrderDetailQuery(() => params.id);
  // Data pelanggan untuk alamat lengkap penerima
  const customerQuery = createCustomerDetailQuery(() => orderQuery.data?.customer_id);

  // Alamat default pelanggan dipakai sebagai alamat penerima
  const receiverAddress = () => {
    const cust = customerQuery.data;
    if (!cust) return undefined;
    return cust.addresses.find((a) => a.is_default) ?? cust.addresses[0];
  };

  return (
    <PrintLayout title={`LABEL KURIR ${(orderQuery.data?.code ?? '').toUpperCase()}`} paperSize="A5">
      <Show
        when={orderQuery.data}
        fallback={<div class="p-6 text-sm text-slate-500">Memuat label kurir...</div>}
      >
        {(ord) => (
          <div class="border-2 border-slate-800 rounded-lg p-4 space-y-4 text-sm">
            {/* Header: Pengirim + QR No. Order */}
            <div class="flex items-start justify-between gap-3 border-b border-slate-300 pb-3">
              <div class="min-w-0">
                <div class="text-xs text-slate-500">Pengirim</div>
                <div class="font-bold">{COMPANY_PROFILE.name}</div>
                <div class="text-xs text-slate-600">
                  {COMPANY_PROFILE.street}, {COMPANY_PROFILE.city}, {COMPANY_PROFILE.province}{' '}
                  {COMPANY_PROFILE.postal_code}
                </div>
                <div class="text-xs text-slate-600">Telp: {COMPANY_PROFILE.phone}</div>
              </div>
              <div class="shrink-0">
                <QrCodeSvg value={ord().code.toUpperCase()} size={88} />
              </div>
            </div>

            {/* Penerima: alamat lengkap, kode pos, dan telp di bawah nama */}
            <div class="p-3 bg-slate-50 border border-slate-300 rounded">
              <div class="text-xs text-slate-500">Penerima</div>
              <div class="font-bold text-base">{ord().customer_name}</div>
              <Show when={receiverAddress()}>
                {(addr) => (
                  <div class="text-xs text-slate-600 mt-0.5">
                    <div>{addr().recipient_name}</div>
                    <div>
                      {addr().street}, {addr().city}, {addr().province} {addr().postal_code}
                    </div>
                    <div class="mt-1 text-sm text-slate-700 font-semibold">
                      Telp: {addr().recipient_phone}
                    </div>
                  </div>
                )}
              </Show>
            </div>
          </div>
        )}
      </Show>
    </PrintLayout>
  );
}
