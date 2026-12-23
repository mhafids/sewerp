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
          <div class="space-y-4 sm:space-y-5 thermal:space-y-2">
            <PrintLetterhead />
            <div class="grid grid-cols-1 sm:grid-cols-2 print:grid-cols-2 gap-3 sm:gap-4 p-3 sm:p-4 border border-slate-300 rounded-lg thermal:grid-cols-1 thermal:gap-2 thermal:rounded-none thermal:p-2">
              <div class="min-w-0 break-words">
                <div class="text-xs text-slate-500 thermal:text-[9px]">Kepada Yth</div>
                <div class="font-bold text-base thermal:text-sm">{ord().customer_name}</div>
                <div class="text-xs font-mono text-slate-600">{ord().customer_code}</div>
              </div>
              <div class="text-left sm:text-right print:text-right thermal:text-left">
                <div class="text-xs text-slate-500 thermal:text-[9px]">Kode Pesanan / Surat Jalan</div>
                <div class="font-mono font-bold text-base uppercase thermal:text-sm">{ord().code}</div>
                <div class="text-xs text-slate-500 mt-1 thermal:mt-0">
                  Tanggal: {formatDateIndo(ord().updated_at)}
                </div>
              </div>
            </div>

            <div class="overflow-x-auto print:overflow-visible">
            <table class="w-full text-left border-collapse border border-slate-400 text-[11px] sm:text-sm thermal:text-[8px] thermal:leading-tight">
              <thead>
                <tr class="bg-slate-100 text-[11px] sm:text-xs font-bold uppercase thermal:text-[8px]">
                  <th class="border border-slate-400 p-1.5 sm:p-2 thermal:p-1">No</th>
                  <th class="border border-slate-400 p-1.5 sm:p-2 thermal:p-1">Nama Produk</th>
                  <th class="border border-slate-400 p-1.5 sm:p-2 thermal:p-1">Rincian Ukuran</th>
                  <th class="border border-slate-400 p-1.5 sm:p-2 text-center thermal:p-1">Jumlah</th>
                </tr>
              </thead>
              <tbody>
                <For each={ord().items}>
                  {(item, idx) => (
                    <tr>
                      <td class="border border-slate-400 p-1.5 sm:p-2 thermal:p-1">{idx() + 1}</td>
                      <td class="border border-slate-400 p-1.5 sm:p-2 font-semibold thermal:p-1">
                        {item.product_name}
                      </td>
                      <td class="border border-slate-400 p-1.5 sm:p-2 text-[11px] sm:text-xs thermal:text-[8px] thermal:p-1">
                        {item.sizes.map((s) => `${s.size}: ${s.qty}`).join(', ')}
                      </td>
                      <td class="border border-slate-400 p-1.5 sm:p-2 text-center font-bold thermal:p-1">
                        {item.total_qty}
                      </td>
                    </tr>
                  )}
                </For>
              </tbody>
            </table>
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-3 print:grid-cols-3 gap-4 sm:gap-6 pt-6 sm:pt-10 text-center text-xs thermal:grid-cols-1 thermal:gap-3 thermal:pt-3">
              <div>
                <p class="font-semibold mb-8 sm:mb-14 print:mb-14 thermal:mb-6">Gudang / Pengirim</p>
                <div class="border-t border-slate-400 pt-1 max-w-[160px] mx-auto">( .................... )</div>
              </div>
              <div>
                <p class="font-semibold mb-8 sm:mb-14 print:mb-14 thermal:mb-6">Kurir / Ekspedisi</p>
                <div class="border-t border-slate-400 pt-1 max-w-[160px] mx-auto">( .................... )</div>
              </div>
              <div>
                <p class="font-semibold mb-8 sm:mb-14 print:mb-14 thermal:mb-6">Penerima</p>
                <div class="border-t border-slate-400 pt-1 max-w-[160px] mx-auto">( .................... )</div>
              </div>
            </div>
            <PrintFooterNote />
          </div>
        )}
      </Show>
    </PrintLayout>
  );
}
