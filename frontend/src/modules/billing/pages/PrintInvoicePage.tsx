import { createResource, Show, For } from 'solid-js';
import { useParams } from '@solidjs/router';
import { orderService } from '@/modules/ordering/services/order.service';
import { fetchPayments } from '@/shared/APIs';
import { PrintLayout } from '@/shared/components/print/PrintLayout';
import { formatRupiah } from '@/shared/utils/currency';
import { formatDateIndo } from '@/shared/utils/date';

export function PrintInvoicePage() {
  const params = useParams();
  const [order] = createResource(() => params.id, orderService.getOrder);
  const [payments] = createResource(() => params.id, (id) =>
    fetchPayments({ order_id: id, per_page: 100 })
  );

  const remaining = () => Math.max(0, (order()?.total_amount || 0) - (order()?.paid_amount || 0));
  const gatewayFees = () =>
    (payments()?.data ?? []).reduce((sum: number, log) => sum + (log.gateway_fee ?? 0), 0);

  return (
    <Show when={!order.loading} fallback={<div class="p-8 text-center font-sans">Memuat Kwitansi...</div>}>
      <PrintLayout
        title={`FAKTUR & KWITANSI #${order()?.order_number}`}
        documentNumber={order()?.order_number || ''}
        date={order()?.created_at || ''}
      >
        <div class="space-y-6 text-sm">
          {/* Header Billed To */}
          <div class="flex justify-between p-4 border border-slate-300 rounded-lg">
            <div>
              <span class="text-xs text-slate-500 block">Ditagihkan Kepada:</span>
              <strong class="text-base text-slate-900">{order()?.customer_name_snapshot}</strong>
              <p class="text-xs text-slate-500 mt-1">Konveksi Garment Order</p>
            </div>
            <div class="text-right">
              <span class="text-xs text-slate-500 block">Tanggal Jatuh Tempo:</span>
              <strong class="text-base text-rose-700">{formatDateIndo(order()?.deadline)}</strong>
            </div>
          </div>

          {/* Table Items */}
          <table class="w-full text-left border-collapse border border-slate-400 mt-4">
            <thead>
              <tr class="bg-slate-200 text-xs font-bold uppercase">
                <th class="border border-slate-400 p-2.5">Deskripsi Produk</th>
                <th class="border border-slate-400 p-2.5 text-center">Qty</th>
                <th class="border border-slate-400 p-2.5 text-right">Harga Satuan</th>
                <th class="border border-slate-400 p-2.5 text-right">Total</th>
              </tr>
            </thead>
            <tbody>
              <For each={order()?.items}>
                {(it) => (
                  <tr>
                    <td class="border border-slate-400 p-2.5">
                      <div class="font-bold">{it.product_type}</div>
                      <div class="text-xs text-slate-500">
                        {it.fabric_type} &bull; {it.fabric_color} &bull; {it.embellishment_type}
                      </div>
                    </td>
                    <td class="border border-slate-400 p-2.5 text-center font-bold">
                      {it.total_quantity} Pcs
                    </td>
                    <td class="border border-slate-400 p-2.5 text-right font-mono">
                      {formatRupiah(it.unit_price)}
                    </td>
                    <td class="border border-slate-400 p-2.5 text-right font-mono font-bold">
                      {formatRupiah(it.subtotal)}
                    </td>
                  </tr>
                )}
              </For>
            </tbody>
            <tfoot>
              <tr>
                <td colspan="3" class="border border-slate-400 p-2.5 text-right font-bold">
                  Total Nilai Pesanan:
                </td>
                <td class="border border-slate-400 p-2.5 text-right font-mono font-bold">
                  {formatRupiah(order()?.total_amount || 0)}
                </td>
              </tr>
              <tr>
                <td colspan="3" class="border border-slate-400 p-2.5 text-right font-semibold">
                  Biaya Gateway (ditanggung customer):
                </td>
                <td class="border border-slate-400 p-2.5 text-right font-mono font-semibold">
                  {formatRupiah(gatewayFees())}
                </td>
              </tr>
              <tr class="bg-emerald-50">
                <td colspan="3" class="border border-slate-400 p-2.5 text-right font-bold text-emerald-800">
                  Total Pembayaran Terverifikasi:
                </td>
                <td class="border border-slate-400 p-2.5 text-right font-mono font-bold text-emerald-800">
                  {formatRupiah(order()?.paid_amount || 0)}
                </td>
              </tr>
              <tr class="bg-slate-100">
                <td colspan="3" class="border border-slate-400 p-2.5 text-right font-black text-rose-800">
                  Sisa Tagihan (Pelunasan):
                </td>
                <td class="border border-slate-400 p-2.5 text-right font-mono font-black text-rose-800 text-base">
                  {formatRupiah(remaining())}
                </td>
              </tr>
            </tfoot>
          </table>

          {/* Bank Account Info & Signatures */}
          <div class="grid grid-cols-2 gap-6 pt-6">
            <div class="p-4 bg-slate-50 border border-slate-200 rounded-lg text-xs space-y-1">
              <strong class="block text-slate-800 mb-1">Rekening Pembayaran Resmi:</strong>
              <div>Bank: BCA Cabang Bandung</div>
              <div>No. Rekening: <strong>123-456-7890</strong></div>
              <div>Atas Nama: <strong>SewERP Konveksi Indonesia</strong></div>
            </div>

            <div class="text-center text-xs">
              <p class="font-semibold mb-14">Bagian Keuangan / Kasir</p>
              <div class="border-t border-slate-400 pt-1 w-48 mx-auto">( Budi Santoso )</div>
            </div>
          </div>
        </div>
      </PrintLayout>
    </Show>
  );
}
