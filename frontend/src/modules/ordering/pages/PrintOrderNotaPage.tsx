import { For, Show } from 'solid-js';
import { useParams } from '@solidjs/router';
import { createOrderDetailQuery } from '@/shared/APIs';
import { PrintLayout } from '@/shared/components/print/PrintLayout';
import { formatRupiah } from '@/shared/utils/currency';
import { formatDateIndo } from '@/shared/utils/date';

export function PrintOrderNotaPage() {
  const params = useParams<{ id: string }>();
  const orderQuery = createOrderDetailQuery(() => params.id);

  return (
    <PrintLayout title={`NOTA ORDER ${(orderQuery.data?.code ?? '').toUpperCase()}`}>
      <Show
        when={orderQuery.data}
        fallback={<div class="p-6 text-sm text-slate-500">Memuat nota order...</div>}
      >
        {(ord) => (
          <div class="space-y-5 text-sm">
            <div class="flex justify-between items-start border-b border-slate-300 pb-4">
              <div>
                <div class="text-xs text-slate-500">Customer</div>
                <div class="font-bold text-base">{ord().customer_name}</div>
                <div class="text-xs font-mono text-slate-600">{ord().customer_code}</div>
              </div>
              <div class="text-right">
                <div class="text-xs text-slate-500">Kode Order</div>
                <div class="font-mono font-bold text-base uppercase">{ord().code}</div>
                <div class="text-xs text-slate-500 mt-1">
                  Tanggal: {formatDateIndo(ord().created_at)}
                </div>
              </div>
            </div>

            <div>
              <div class="font-bold text-base mb-1">{ord().name}</div>
              <Show when={ord().description}>
                <p class="text-xs text-slate-600">{ord().description}</p>
              </Show>
            </div>

            <table class="w-full text-left border-collapse border border-slate-400">
              <thead>
                <tr class="bg-slate-100 text-xs font-bold uppercase">
                  <th class="border border-slate-400 p-2">Produk &amp; Ukuran</th>
                  <th class="border border-slate-400 p-2 text-center">Qty</th>
                  <th class="border border-slate-400 p-2 text-right">Subtotal</th>
                </tr>
              </thead>
              <tbody>
                <For each={ord().items}>
                  {(item) => (
                    <tr>
                      <td class="border border-slate-400 p-2">
                        <div class="font-bold">{item.product_name}</div>
                        <div class="text-xs text-slate-600">
                          {item.sizes.map((s) => `${s.size} (${s.qty})`).join(', ')}
                        </div>
                      </td>
                      <td class="border border-slate-400 p-2 text-center font-bold">
                        {item.total_qty} pcs
                      </td>
                      <td class="border border-slate-400 p-2 text-right font-mono font-bold">
                        {formatRupiah(item.subtotal)}
                      </td>
                    </tr>
                  )}
                </For>
              </tbody>
              <tfoot>
                <tr>
                  <td colspan="2" class="border border-slate-400 p-2 text-right font-semibold">
                    Surcharges Per Order
                  </td>
                  <td class="border border-slate-400 p-2 text-right font-mono">
                    {formatRupiah(ord().total_per_order_surcharges)}
                  </td>
                </tr>
                <tr>
                  <td colspan="2" class="border border-slate-400 p-2 text-right font-semibold">
                    Ongkos Kirim
                  </td>
                  <td class="border border-slate-400 p-2 text-right font-mono">
                    {formatRupiah(ord().shipping_fee)}
                  </td>
                </tr>
                <tr>
                  <td colspan="2" class="border border-slate-400 p-2 text-right font-semibold">
                    Biaya Gateway (ditanggung customer)
                  </td>
                  <td class="border border-slate-400 p-2 text-right font-mono">
                    {formatRupiah(
                      (ord().payment_logs ?? []).reduce(
                        (sum, log) => sum + (log.gateway_fee ?? 0),
                        0
                      )
                    )}
                  </td>
                </tr>
                <tr class="bg-slate-100">
                  <td colspan="2" class="border border-slate-400 p-2 text-right font-bold">
                    Grand Total
                  </td>
                  <td class="border border-slate-400 p-2 text-right font-mono font-bold">
                    {formatRupiah(ord().grand_total)}
                  </td>
                </tr>
                <tr>
                  <td colspan="2" class="border border-slate-400 p-2 text-right font-semibold">
                    Sudah Dibayar
                  </td>
                  <td class="border border-slate-400 p-2 text-right font-mono text-emerald-700 font-bold">
                    {formatRupiah(ord().paid_amount)}
                  </td>
                </tr>
                <tr>
                  <td colspan="2" class="border border-slate-400 p-2 text-right font-bold">
                    Sisa Tagihan
                  </td>
                  <td class="border border-slate-400 p-2 text-right font-mono text-rose-700 font-bold">
                    {formatRupiah(Math.max(0, ord().grand_total - ord().paid_amount))}
                  </td>
                </tr>
              </tfoot>
            </table>
          </div>
        )}
      </Show>
    </PrintLayout>
  );
}
