import { createResource, Show, For } from 'solid-js';
import { useParams } from '@solidjs/router';
import { orderService } from '../services/order.service';
import { PrintLayout } from '@/shared/components/print/PrintLayout';
import { formatDateIndo } from '@/shared/utils/date';

export function PrintSpkPage() {
  const params = useParams();
  const [order] = createResource(() => params.id, orderService.getOrder);

  return (
    <Show when={!order.loading} fallback={<div class="p-8 text-center font-sans">Memuat SPK...</div>}>
      <PrintLayout
        title={`SURAT PERINTAH KERJA (SPK) #${order()?.order_number}`}
        documentNumber={order()?.order_number || ''}
        date={order()?.created_at || ''}
      >
        <div class="space-y-6 text-sm">
          {/* Metadata Grid */}
          <div class="grid grid-cols-2 gap-4 p-4 border border-slate-300 rounded-lg">
            <div>
              <span class="text-xs text-slate-500 block">Pelanggan:</span>
              <strong class="text-base">{order()?.customer_name_snapshot}</strong>
            </div>
            <div>
              <span class="text-xs text-slate-500 block">Target Selesai (Deadline):</span>
              <strong class="text-base text-rose-700">{formatDateIndo(order()?.deadline)}</strong>
            </div>
            <div class="col-span-2">
              <span class="text-xs text-slate-500 block">Catatan Produksi Khusus:</span>
              <p class="italic">{order()?.notes || 'Tidak ada catatan khusus.'}</p>
            </div>
          </div>

          {/* Rincian Item & Matriks Ukuran */}
          <For each={order()?.items}>
            {(item, idx) => (
              <div class="border border-slate-400 rounded-lg p-4 space-y-3 page-break-inside-avoid">
                <div class="flex justify-between items-center border-b border-slate-300 pb-2">
                  <span class="font-bold text-base">ITEM #{idx() + 1}: {item.product_type}</span>
                  <span class="font-bold text-base bg-slate-100 px-3 py-1 rounded">Total: {item.total_quantity} Pcs</span>
                </div>

                <div class="grid grid-cols-3 gap-2 text-xs">
                  <div><strong>Bahan:</strong> {item.fabric_type}</div>
                  <div><strong>Warna:</strong> {item.fabric_color}</div>
                  <div><strong>Aplikasi:</strong> {item.embellishment_type}</div>
                </div>

                {/* Tabel Matriks Ukuran Fisik */}
                <table class="w-full text-center border-collapse border border-slate-400 mt-2">
                  <thead>
                    <tr class="bg-slate-200">
                      <For each={Object.keys(item.size_quantities)}>
                        {(size) => <th class="border border-slate-400 py-1.5">{size}</th>}
                      </For>
                    </tr>
                  </thead>
                  <tbody>
                    <tr>
                      <For each={Object.values(item.size_quantities)}>
                        {(qty) => <td class="border border-slate-400 py-2 font-bold text-base">{qty}</td>}
                      </For>
                    </tr>
                  </tbody>
                </table>
              </div>
            )}
          </For>

          {/* Tanda Tangan Lantai Pabrik */}
          <div class="grid grid-cols-4 gap-4 pt-10 text-center text-xs">
            <div>
              <p class="font-semibold mb-14">Bagian Potong (Cutting)</p>
              <div class="border-t border-slate-400 pt-1">( .................... )</div>
            </div>
            <div>
              <p class="font-semibold mb-14">Bagian Sablon/Bordir</p>
              <div class="border-t border-slate-400 pt-1">( .................... )</div>
            </div>
            <div>
              <p class="font-semibold mb-14">Bagian Jahit (Sewing)</p>
              <div class="border-t border-slate-400 pt-1">( .................... )</div>
            </div>
            <div>
              <p class="font-semibold mb-14">Inspeksi Mutu (QC)</p>
              <div class="border-t border-slate-400 pt-1">( .................... )</div>
            </div>
          </div>
        </div>
      </PrintLayout>
    </Show>
  );
}
