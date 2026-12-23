import { For, Show } from 'solid-js';
import { useParams } from '@solidjs/router';
import { createOrderDetailQuery } from '@/shared/APIs';
import { PrintLayout } from '@/shared/components/print/PrintLayout';
import { PrintFooterNote, PrintLetterhead } from '@/shared/components/print/PrintLetterhead';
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
          <div class="space-y-5 thermal:space-y-2">
            <PrintLetterhead />
            <div class="grid grid-cols-2 gap-4 p-4 border border-slate-300 rounded-lg thermal:grid-cols-1 thermal:gap-2 thermal:rounded-none thermal:p-2">
              <div>
                <div class="text-xs text-slate-500 thermal:text-[9px]">Kepada Yth</div>
                <div class="font-bold text-base thermal:text-sm">{ord().customer_name}</div>
                <div class="text-xs font-mono text-slate-600">{ord().customer_code}</div>
              </div>
              <div class="text-right thermal:text-left">
                <div class="text-xs text-slate-500 thermal:text-[9px]">Kode Pesanan / Surat Jalan</div>
                <div class="font-mono font-bold text-base uppercase thermal:text-sm">{ord().code}</div>
                <div class="text-xs text-slate-500 mt-1 thermal:mt-0">
                  Tanggal: {formatDateIndo(ord().updated_at)}
                </div>
              </div>
            </div>

            <table class="w-full text-left border-collapse border border-slate-400 thermal:text-[8px] thermal:leading-tight">
              <thead>
                <tr class="bg-slate-100 text-xs font-bold uppercase thermal:text-[8px]">
                  <th class="border border-slate-400 p-2 thermal:p-1">No</th>
                  <th class="border border-slate-400 p-2 thermal:p-1">Nama Produk</th>
                  <th class="border border-slate-400 p-2 thermal:p-1">Rincian Ukuran</th>
                  <th class="border border-slate-400 p-2 text-center thermal:p-1">Jumlah</th>
                </tr>
              </thead>
              <tbody>
                <For each={ord().items}>
                  {(item, idx) => (
                    <tr>
                      <td class="border border-slate-400 p-2 thermal:p-1">{idx() + 1}</td>
                      <td class="border border-slate-400 p-2 font-semibold thermal:p-1">
                        {item.product_name}
                      </td>
                      <td class="border border-slate-400 p-2 text-xs thermal:text-[8px] thermal:p-1">
                        {item.sizes.map((s) => `${s.size}: ${s.qty}`).join(', ')}
                      </td>
                      <td class="border border-slate-400 p-2 text-center font-bold thermal:p-1">
                        {item.total_qty}
                      </td>
                    </tr>
                  )}
                </For>
              </tbody>
            </table>

            <div class="grid grid-cols-3 gap-6 pt-10 text-center text-xs thermal:grid-cols-1 thermal:gap-3 thermal:pt-3">
              <div>
                <p class="font-semibold mb-14 thermal:mb-6">Gudang / Pengirim</p>
                <div class="border-t border-slate-400 pt-1">( .................... )</div>
              </div>
              <div>
                <p class="font-semibold mb-14 thermal:mb-6">Kurir / Ekspedisi</p>
                <div class="border-t border-slate-400 pt-1">( .................... )</div>
              </div>
              <div>
                <p class="font-semibold mb-14 thermal:mb-6">Penerima</p>
                <div class="border-t border-slate-400 pt-1">( .................... )</div>
              </div>
            </div>
            <PrintFooterNote />
          </div>
        )}
      </Show>
    </PrintLayout>
  );
}
