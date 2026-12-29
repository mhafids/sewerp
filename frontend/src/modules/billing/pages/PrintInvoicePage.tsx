import { For, Show } from 'solid-js';
import { useParams } from '@solidjs/router';
import { createManualTransferAccountsQuery, createOrderDetailQuery } from '@/shared/APIs';
import { useSiteSettings } from '@/shared/contexts/SiteSettingsContext';
import { PrintLayout } from '@/shared/components/print/PrintLayout';
import { PrintFooterNote, PrintLetterhead } from '@/shared/components/print/PrintLetterhead';
import { formatRupiah } from '@/shared/utils/currency';
import { formatDateIndo } from '@/shared/utils/date';

export function PrintInvoicePage() {
  const params = useParams<{ id: string }>();
  const site = useSiteSettings();
  const settings = () => site.settings();
  const orderQuery = createOrderDetailQuery(() => params.id);
  const bankAccountsQuery = createManualTransferAccountsQuery();

  const gatewayFees = () => (orderQuery.data?.payment_logs ?? []).reduce((sum, log) => sum + (log.gateway_fee ?? 0), 0);
  const remaining = () => Math.max(0, (orderQuery.data?.grand_total ?? 0) - (orderQuery.data?.paid_amount ?? 0));

  return (
    <PrintLayout title={`FAKTUR & KWITANSI ${(orderQuery.data?.code ?? '').toUpperCase()}`}>
      <Show
        when={orderQuery.data}
        fallback={<div class="p-6 text-sm text-slate-500">Memuat faktur &amp; kwitansi...</div>}
      >
        {(ord) => (
          <div class="space-y-4 sm:space-y-5 thermal:space-y-2">
            <PrintLetterhead />
            <div class="flex flex-col sm:flex-row print:flex-row justify-between items-start gap-2 sm:gap-4 p-3 sm:p-4 border border-slate-300 rounded-lg thermal:block thermal:rounded-none thermal:p-2">
              <div class="min-w-0 break-words">
                <div class="text-xs text-slate-500 thermal:text-[9px]">Ditagihkan Kepada</div>
                <div class="font-bold text-base thermal:text-sm">{ord().customer_name}</div>
                <div class="text-xs font-mono text-slate-600">{ord().customer_code}</div>
              </div>
              <div class="text-left sm:text-right print:text-right thermal:text-left thermal:mt-1">
                <div class="text-xs text-slate-500 thermal:text-[9px]">Jatuh Tempo</div>
                <div class="font-bold text-base text-rose-700 thermal:text-sm">{formatDateIndo(ord().deadline)}</div>
                <div class="text-xs text-slate-500 mt-1 thermal:mt-0">Tanggal: {formatDateIndo(ord().created_at)}</div>
              </div>
            </div>

            <div class="overflow-x-auto print:overflow-visible">
              <table class="w-full text-left border-collapse border border-slate-400 text-[11px] sm:text-sm thermal:text-[8px] thermal:leading-tight">
                <thead>
                  <tr class="bg-slate-200 text-[11px] sm:text-xs font-bold uppercase thermal:text-[8px]">
                    <th class="border border-slate-400 p-1.5 sm:p-2.5 thermal:p-1">Deskripsi Produk</th>
                    <th class="border border-slate-400 p-1.5 sm:p-2.5 text-center thermal:p-1">Jumlah</th>
                    <th class="border border-slate-400 p-1.5 sm:p-2.5 text-right thermal:p-1">Subtotal</th>
                  </tr>
                </thead>
                <tbody>
                  <For each={ord().items}>
                    {(item) => (
                      <tr>
                        <td class="border border-slate-400 p-2.5 thermal:p-1">
                          <div class="font-bold">{item.product_name}</div>
                          <div class="text-xs text-slate-500 thermal:text-[8px]">
                            {item.sizes.map((s) => `${s.size} (${s.qty})`).join(', ')}
                          </div>
                        </td>
                        <td class="border border-slate-400 p-2.5 text-center font-bold thermal:p-1">
                          {item.total_qty}
                        </td>
                        <td class="border border-slate-400 p-2.5 text-right font-mono font-bold thermal:p-1">
                          {formatRupiah(item.subtotal)}
                        </td>
                      </tr>
                    )}
                  </For>
                </tbody>
                <tfoot>
                  <tr>
                    <td colspan="2" class="border border-slate-400 p-2.5 text-right font-semibold thermal:p-1">
                      Subtotal Produk
                    </td>
                    <td class="border border-slate-400 p-2.5 text-right font-mono thermal:p-1">
                      {formatRupiah(ord().subtotal_items)}
                    </td>
                  </tr>
                  <tr>
                    <td colspan="2" class="border border-slate-400 p-2.5 text-right font-semibold thermal:p-1">
                      <span class="thermal:hidden">Biaya Tambahan per Pesanan</span>
                      <span class="hidden thermal:inline">Biaya Tambahan</span>
                    </td>
                    <td class="border border-slate-400 p-2.5 text-right font-mono thermal:p-1">
                      {formatRupiah(ord().total_per_order_surcharges)}
                    </td>
                  </tr>
                  <tr>
                    <td colspan="2" class="border border-slate-400 p-2.5 text-right font-semibold thermal:p-1">
                      Ongkos Kirim
                    </td>
                    <td class="border border-slate-400 p-2.5 text-right font-mono thermal:p-1">
                      {formatRupiah(ord().shipping_fee)}
                    </td>
                  </tr>
                  <tr>
                    <td colspan="2" class="border border-slate-400 p-2.5 text-right font-semibold thermal:p-1">
                      <span class="thermal:hidden">Biaya Pembayaran (ditanggung pelanggan)</span>
                      <span class="hidden thermal:inline">Biaya Pembayaran</span>
                    </td>
                    <td class="border border-slate-400 p-2.5 text-right font-mono thermal:p-1">
                      {formatRupiah(gatewayFees())}
                    </td>
                  </tr>
                  <tr class="bg-slate-100">
                    <td colspan="2" class="border border-slate-400 p-2.5 text-right font-bold thermal:p-1">
                      Total
                    </td>
                    <td class="border border-slate-400 p-2.5 text-right font-mono font-bold thermal:p-1">
                      {formatRupiah(ord().grand_total)}
                    </td>
                  </tr>
                  <tr class="bg-emerald-50">
                    <td
                      colspan="2"
                      class="border border-slate-400 p-2.5 text-right font-bold text-emerald-800 thermal:p-1"
                    >
                      <span class="thermal:hidden">Total Pembayaran Terverifikasi</span>
                      <span class="hidden thermal:inline">Sudah Dibayar</span>
                    </td>
                    <td class="border border-slate-400 p-2.5 text-right font-mono font-bold text-emerald-800 thermal:p-1">
                      {formatRupiah(ord().paid_amount)}
                    </td>
                  </tr>
                  <tr class="bg-slate-100">
                    <td
                      colspan="2"
                      class="border border-slate-400 p-2.5 text-right font-black text-rose-800 thermal:p-1"
                    >
                      <span class="thermal:hidden">Sisa Tagihan (Pelunasan)</span>
                      <span class="hidden thermal:inline">Sisa Tagihan</span>
                    </td>
                    <td class="border border-slate-400 p-2.5 text-right font-mono font-black text-rose-800 text-base thermal:text-[9px] thermal:p-1">
                      {formatRupiah(remaining())}
                    </td>
                  </tr>
                </tfoot>
              </table>
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 print:grid-cols-2 gap-4 sm:gap-6 pt-4 thermal:grid-cols-1 thermal:gap-3 thermal:pt-2">
              <Show when={(bankAccountsQuery.data ?? []).length > 0}>
                <div class="p-3 sm:p-4 bg-slate-50 border border-slate-200 rounded-lg text-xs space-y-1.5 thermal:rounded-none thermal:p-2 break-words">
                  <strong class="block text-slate-800 mb-1">Rekening Pembayaran</strong>
                  <For each={bankAccountsQuery.data ?? []}>
                    {(acc) => (
                      <div class="space-y-0.5">
                        <div>
                          Bank: <strong>{acc.bank_name}</strong>
                          <Show when={acc.is_primary}>
                            <span class="ml-1 text-[10px] font-semibold text-matcha-700">(Utama)</span>
                          </Show>
                        </div>
                        <div>
                          No. Rekening: <strong>{acc.account_number}</strong>
                        </div>
                        <div>
                          Atas Nama: <strong>{acc.account_holder}</strong>
                        </div>
                      </div>
                    )}
                  </For>
                </div>
              </Show>

              <div class="text-center text-xs">
                <p class="font-semibold mb-10 sm:mb-14 print:mb-14 thermal:mb-6">
                  {settings().signer_title.trim() || 'Bagian Keuangan / Kasir'}
                </p>
                <div class="border-t border-slate-400 pt-1 w-full max-w-[192px] mx-auto thermal:max-w-full">
                  <Show when={settings().signer_name.trim()} fallback="( .................... )">
                    {settings().signer_name.trim()}
                  </Show>
                </div>
              </div>
            </div>
            <PrintFooterNote />
          </div>
        )}
      </Show>
    </PrintLayout>
  );
}
