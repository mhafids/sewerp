import { For, Show } from 'solid-js';
import { useParams } from '@solidjs/router';
import { createOrderDetailQuery } from '@/shared/APIs';
import { PrintLayout } from '@/shared/components/print/PrintLayout';
import { PrintFooterNote, PrintLetterhead } from '@/shared/components/print/PrintLetterhead';
import { formatRupiah } from '@/shared/utils/currency';
import { formatDateIndo } from '@/shared/utils/date';

export function PrintOrderNotaPage() {
  const params = useParams<{ id: string }>();
  const orderQuery = createOrderDetailQuery(() => params.id);

  return (
    <PrintLayout title={`NOTA ORDER ${(orderQuery.data?.code ?? '').toUpperCase()}`}>
      <Show
        when={orderQuery.data}
        fallback={<div class="p-6 text-sm text-slate-500">Memuat nota pesanan...</div>}
      >
        {(ord) => (
          <div class="space-y-4 sm:space-y-5 thermal:space-y-2">
            <PrintLetterhead />
            <div class="flex flex-col sm:flex-row print:flex-row justify-between items-start gap-2 sm:gap-4 border-b border-slate-300 pb-3 sm:pb-4 thermal:block thermal:pb-2">
              <div class="min-w-0 break-words">
                <div class="text-xs text-slate-500 thermal:text-[9px]">Pelanggan</div>
                <div class="font-bold text-base thermal:text-sm">{ord().customer_name}</div>
                <div class="text-xs font-mono text-slate-600">{ord().customer_code}</div>
              </div>
              <div class="text-left sm:text-right print:text-right thermal:text-left thermal:mt-1">
                <div class="text-xs text-slate-500 thermal:text-[9px]">Kode Pesanan</div>
                <div class="font-mono font-bold text-base uppercase thermal:text-sm">{ord().code}</div>
                <div class="text-xs text-slate-500 mt-1 thermal:mt-0">
                  Tanggal: {formatDateIndo(ord().created_at)}
                </div>
              </div>
            </div>

            <div>
              <div class="font-bold text-base thermal:text-sm">{ord().name}</div>
              <Show when={ord().description}>
                <p class="text-xs text-slate-600 thermal:text-[9px]">{ord().description}</p>
              </Show>
            </div>

            <div class="overflow-x-auto print:overflow-visible">
            <table class="nota-table w-full text-left border-collapse border border-slate-400 text-[11px] sm:text-sm thermal:text-[8px] thermal:leading-tight">
              <thead>
                <tr class="bg-slate-100 text-[11px] sm:text-xs font-bold uppercase thermal:text-[8px]">
                  <th class="border border-slate-400 p-1.5 sm:p-2 thermal:p-1">Produk &amp; Ukuran</th>
                  <th class="border border-slate-400 p-1.5 sm:p-2 text-center thermal:p-1">Jumlah</th>
                  <th class="border border-slate-400 p-1.5 sm:p-2 text-right thermal:p-1">Subtotal</th>
                </tr>
              </thead>
              <tbody>
                <For each={ord().items}>
                  {(item) => (
                    <tr>
                      <td class="border border-slate-400 p-2 thermal:p-1">
                        <div class="font-bold">{item.product_name}</div>
                        <div class="text-xs text-slate-600 thermal:text-[8px]">
                          {item.sizes.map((s) => `${s.size} (${s.qty})`).join(', ')}
                        </div>
                      </td>
                      <td class="border border-slate-400 p-2 text-center font-bold thermal:p-1">
                        {item.total_qty}
                      </td>
                      <td class="border border-slate-400 p-2 text-right font-mono font-bold thermal:p-1">
                        {formatRupiah(item.subtotal)}
                      </td>
                    </tr>
                  )}
                </For>
              </tbody>
              <tfoot>
                <tr>
                  <td
                    colspan="2"
                    class="border border-slate-400 p-2 text-right font-semibold thermal:p-1"
                  >
                    <span class="thermal:hidden">Biaya Tambahan per Pesanan</span>
                    <span class="hidden thermal:inline">Biaya Tambahan</span>
                  </td>
                  <td class="border border-slate-400 p-2 text-right font-mono thermal:p-1">
                    {formatRupiah(ord().total_per_order_surcharges)}
                  </td>
                </tr>
                <tr>
                  <td
                    colspan="2"
                    class="border border-slate-400 p-2 text-right font-semibold thermal:p-1"
                  >
                    Ongkos Kirim
                  </td>
                  <td class="border border-slate-400 p-2 text-right font-mono thermal:p-1">
                    {formatRupiah(ord().shipping_fee)}
                  </td>
                </tr>
                <tr>
                  <td
                    colspan="2"
                    class="border border-slate-400 p-2 text-right font-semibold thermal:p-1"
                  >
                    <span class="thermal:hidden">Biaya Pembayaran (ditanggung pelanggan)</span>
                    <span class="hidden thermal:inline">Biaya Pembayaran</span>
                  </td>
                  <td class="border border-slate-400 p-2 text-right font-mono thermal:p-1">
                    {formatRupiah(
                      (ord().payment_logs ?? []).reduce(
                        (sum, log) => sum + (log.gateway_fee ?? 0),
                        0
                      )
                    )}
                  </td>
                </tr>
                <tr class="bg-slate-100">
                  <td
                    colspan="2"
                    class="border border-slate-400 p-2 text-right font-bold thermal:p-1"
                  >
                    Grand Total
                  </td>
                  <td class="border border-slate-400 p-2 text-right font-mono font-bold thermal:p-1">
                    {formatRupiah(ord().grand_total)}
                  </td>
                </tr>
                <tr>
                  <td
                    colspan="2"
                    class="border border-slate-400 p-2 text-right font-semibold thermal:p-1"
                  >
                    Sudah Dibayar
                  </td>
                  <td class="border border-slate-400 p-2 text-right font-mono text-emerald-700 font-bold thermal:p-1">
                    {formatRupiah(ord().paid_amount)}
                  </td>
                </tr>
                <tr>
                  <td
                    colspan="2"
                    class="border border-slate-400 p-2 text-right font-bold thermal:p-1"
                  >
                    Sisa Tagihan
                  </td>
                  <td class="border border-slate-400 p-2 text-right font-mono text-rose-700 font-bold thermal:p-1">
                    {formatRupiah(Math.max(0, ord().grand_total - ord().paid_amount))}
                  </td>
                </tr>
              </tfoot>
            </table>
            </div>

            <div class="text-[10px] text-slate-500 thermal:text-[8px]">
              Dicetak {formatDateIndo(new Date().toISOString())} — {ord().customer_name}
            </div>
            <PrintFooterNote />
          </div>
        )}
      </Show>
    </PrintLayout>
  );
}
