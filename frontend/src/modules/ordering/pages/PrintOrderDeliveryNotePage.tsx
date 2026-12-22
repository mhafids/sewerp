import { For, Show } from 'solid-js';
import { useParams } from '@solidjs/router';
import { createOrderDetailQuery } from '@/shared/APIs';
import { PrintLayout } from '@/shared/components/print/PrintLayout';
import { formatDateIndo } from '@/shared/utils/date';

export function PrintOrderDeliveryNotePage() {
  const params = useParams<{ id: string }>();
  const orderQuery = createOrderDetailQuery(() => params.id);

  return (
    <PrintLayout title={`DELIVERY NOTE ${(orderQuery.data?.code ?? '').toUpperCase()}`}>
      <Show
        when={orderQuery.data}
        fallback={<div class="p-6 text-sm text-slate-500">Memuat delivery note...</div>}
      >
        {(ord) => (
          <div class="space-y-5 text-sm">
            <div class="grid grid-cols-2 gap-4 p-4 border border-slate-300 rounded-lg">
              <div>
                <div class="text-xs text-slate-500">Kepada Yth:</div>
                <div class="font-bold text-base">{ord().customer_name}</div>
                <div class="text-xs font-mono text-slate-600">{ord().customer_code}</div>
              </div>
              <div class="text-right">
                <div class="text-xs text-slate-500">Kode Order / Surat Jalan</div>
                <div class="font-mono font-bold text-base uppercase">{ord().code}</div>
                <div class="text-xs text-slate-500 mt-1">
                  Tanggal: {formatDateIndo(ord().updated_at)}
                </div>
              </div>
            </div>

            <table class="w-full text-left border-collapse border border-slate-400">
              <thead>
                <tr class="bg-slate-100 text-xs font-bold uppercase">
                  <th class="border border-slate-400 p-2">No</th>
                  <th class="border border-slate-400 p-2">Nama Produk</th>
                  <th class="border border-slate-400 p-2">Rincian Ukuran</th>
                  <th class="border border-slate-400 p-2 text-center">Qty</th>
                </tr>
              </thead>
              <tbody>
                <For each={ord().items}>
                  {(item, idx) => (
                    <tr>
                      <td class="border border-slate-400 p-2">{idx() + 1}</td>
                      <td class="border border-slate-400 p-2 font-semibold">{item.product_name}</td>
                      <td class="border border-slate-400 p-2 text-xs">
                        {item.sizes.map((s) => `${s.size}: ${s.qty}`).join(', ')}
                      </td>
                      <td class="border border-slate-400 p-2 text-center font-bold">
                        {item.total_qty} pcs
                      </td>
                    </tr>
                  )}
                </For>
              </tbody>
            </table>

            <div class="grid grid-cols-3 gap-6 pt-10 text-center text-xs">
              <div>
                <p class="font-semibold mb-14">Gudang / Pengirim</p>
                <div class="border-t border-slate-400 pt-1">( .................... )</div>
              </div>
              <div>
                <p class="font-semibold mb-14">Kurir / Ekspedisi</p>
                <div class="border-t border-slate-400 pt-1">( .................... )</div>
              </div>
              <div>
                <p class="font-semibold mb-14">Penerima</p>
                <div class="border-t border-slate-400 pt-1">( .................... )</div>
              </div>
            </div>
          </div>
        )}
      </Show>
    </PrintLayout>
  );
}
