import { Show } from 'solid-js';
import { useParams } from '@solidjs/router';
import { createCustomerDetailQuery, createOrderDetailQuery } from '@/shared/APIs';
import { useSiteSettings } from '@/shared/contexts/SiteSettingsContext';
import { QrCodeSvg } from '@/shared/components/print/QrCodeSvg';
import { PrintLayout } from '@/shared/components/print/PrintLayout';
import { PrintFooterNote } from '@/shared/components/print/PrintLetterhead';

export function PrintCourierLabelPage() {
  const params = useParams<{ id: string }>();
  const site = useSiteSettings();
  const settings = () => site.settings();
  const senderAddress = () => {
    const s = settings();
    return [s.address_street, s.address_city, s.address_province, s.address_postal_code]
      .map((part) => part.trim())
      .filter(Boolean)
      .join(', ');
  };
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
    <PrintLayout
      title={`LABEL KURIR ${(orderQuery.data?.code ?? '').toUpperCase()}`}
      defaultPaperSize="label"
    >
      <Show
        when={orderQuery.data}
        fallback={<div class="p-6 text-sm text-slate-500">Memuat label kurir...</div>}
      >
        {(ord) => (
          <div class="border-2 border-slate-800 rounded-lg p-4 space-y-4 text-sm thermal:rounded-none thermal:p-1 thermal:space-y-2 thermal:text-[9px]">
            {/* Header: Pengirim + QR No. Order */}
            <div class="flex items-start justify-between gap-3 border-b border-slate-300 pb-3 thermal:block thermal:pb-1">
              <div class="min-w-0">
                <div class="text-xs text-slate-500 thermal:text-[8px]">Pengirim</div>
                <div class="flex items-center gap-2">
                  <Show when={site.squareLogoUrl()}>
                    {(url) => (
                      <img
                        src={url()}
                        alt=""
                        class="print-logo-square object-contain shrink-0 thermal:max-h-7"
                      />
                    )}
                  </Show>
                  <div class="font-bold thermal:text-xs">{site.companyName()}</div>
                </div>
                <Show when={senderAddress()}>
                  <div class="text-xs text-slate-600 thermal:text-[8px]">{senderAddress()}</div>
                </Show>
                <Show when={settings().phone.trim() || settings().whatsapp.trim()}>
                  <div class="text-xs text-slate-600 thermal:text-[8px]">
                    {settings().phone.trim() ? `Telp: ${settings().phone.trim()}` : ''}
                    {settings().phone.trim() && settings().whatsapp.trim() ? ' • ' : ''}
                    {settings().whatsapp.trim() ? `WA: ${settings().whatsapp.trim()}` : ''}
                  </div>
                </Show>
              </div>
              <div class="shrink-0 thermal:mt-1">
                <QrCodeSvg value={ord().code.toUpperCase()} size={88} class="print-qr" />
              </div>
            </div>

            {/* Penerima: alamat lengkap, kode pos, dan telp di bawah nama */}
            <div class="p-3 bg-slate-50 border border-slate-300 rounded thermal:rounded-none thermal:p-1">
              <div class="text-xs text-slate-500 thermal:text-[8px]">Penerima</div>
              <div class="font-bold text-base thermal:text-sm">{ord().customer_name}</div>
              <Show when={receiverAddress()}>
                {(addr) => (
                  <div class="text-xs text-slate-600 mt-0.5 thermal:text-[8px] thermal:mt-0">
                    <div>{addr().recipient_name}</div>
                    <div>
                      {addr().street}, {addr().city}, {addr().province} {addr().postal_code}
                    </div>
                    <div class="mt-1 text-sm text-slate-700 font-semibold thermal:text-[9px] thermal:mt-0">
                      Telp: {addr().recipient_phone}
                    </div>
                  </div>
                )}
              </Show>
            </div>

            <div class="text-center font-mono text-xs thermal:text-[8px]">
              {ord().code.toUpperCase()} • {ord().items.length} item • {ord().items.reduce((n, it) => n + it.total_qty, 0)} pcs
            </div>
            <PrintFooterNote class="text-[9px] text-slate-500 thermal:text-[7px] text-center" />
          </div>
        )}
      </Show>
    </PrintLayout>
  );
}
