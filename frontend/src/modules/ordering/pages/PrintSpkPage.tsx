import { For, Show } from 'solid-js';
import { useParams } from '@solidjs/router';
import { createOrderDetailQuery } from '@/shared/APIs';
import { PrintLayout } from '@/shared/components/print/PrintLayout';
import { PrintFooterNote, PrintLetterhead } from '@/shared/components/print/PrintLetterhead';
import { formatDateIndo } from '@/shared/utils/date';

export function PrintSpkPage() {
  const params = useParams<{ id: string }>();
  const orderQuery = createOrderDetailQuery(() => params.id);

  return (
    <PrintLayout title={`Perintah Kerja ${(orderQuery.data?.code ?? '').toUpperCase()}`}>
      <Show
        when={orderQuery.data}
        fallback={<div class="p-6 text-sm text-slate-500">Memuat Perintah Kerja...</div>}
      >
        {(ord) => (
          <div class="space-y-4 sm:space-y-5 thermal:space-y-2">
            <PrintLetterhead />
            <div class="grid grid-cols-1 sm:grid-cols-2 print:grid-cols-2 gap-3 sm:gap-4 p-3 sm:p-4 border border-slate-300 rounded-lg thermal:grid-cols-1 thermal:gap-2 thermal:rounded-none thermal:p-2">
              <div class="min-w-0 break-words">
                <span class="text-xs text-slate-500 block thermal:text-[9px]">Pelanggan</span>
                <strong class="text-base thermal:text-sm">{ord().customer_name}</strong>
                <div class="text-xs font-mono text-slate-600">{ord().customer_code}</div>
              </div>
              <div>
                <span class="text-xs text-slate-500 block thermal:text-[9px]">
                  Target Selesai
                </span>
                <strong class="text-base text-rose-700 thermal:text-sm">
                  {formatDateIndo(ord().deadline)}
                </strong>
              </div>
              <div class="sm:col-span-2 print:col-span-2 thermal:col-span-1 min-w-0 break-words">
                <span class="text-xs text-slate-500 block thermal:text-[9px]">
                  Catatan Produksi
                </span>
                <p class="italic text-xs sm:text-sm thermal:text-[9px]">{ord().description || 'Tidak ada catatan khusus.'}</p>
              </div>
            </div>

            <For each={ord().items}>
              {(item, idx) => (
                <div class="border border-slate-400 rounded-lg p-3 sm:p-4 space-y-2.5 sm:space-y-3 page-break-inside-avoid thermal:rounded-none thermal:p-2 thermal:space-y-1">
                  <div class="flex flex-col sm:flex-row print:flex-row sm:justify-between sm:items-center print:justify-between print:items-center gap-1.5 sm:gap-2 border-b border-slate-300 pb-2 thermal:block thermal:pb-1">
                    <span class="font-bold text-sm sm:text-base thermal:text-sm break-words">
                      ITEM #{idx() + 1}: {item.product_name}
                    </span>
                    <span class="self-start sm:self-auto font-bold text-sm sm:text-base bg-slate-100 px-2.5 py-0.5 sm:px-3 sm:py-1 rounded thermal:bg-transparent thermal:px-0 thermal:py-0 thermal:text-sm">
                      Total: {item.total_qty} Pcs
                    </span>
                  </div>

                  <Show when={item.description}>
                    <div class="text-xs text-slate-600 thermal:text-[9px] break-words">{item.description}</div>
                  </Show>

                  <div class="overflow-x-auto print:overflow-visible">
                  <table class="w-full text-center border-collapse border border-slate-400 text-xs sm:text-sm thermal:text-[8px]">
                    <thead>
                      <tr class="bg-slate-200 thermal:bg-transparent">
                        <For each={item.sizes}>
                          {(size) => (
                            <th class="border border-slate-400 px-1.5 py-1.5 thermal:p-1">{size.size}</th>
                          )}
                        </For>
                      </tr>
                    </thead>
                    <tbody>
                      <tr>
                        <For each={item.sizes}>
                          {(size) => (
                            <td class="border border-slate-400 px-1.5 py-1.5 sm:py-2 font-bold text-sm sm:text-base thermal:text-xs thermal:p-1">
                              {size.qty}
                            </td>
                          )}
                        </For>
                      </tr>
                    </tbody>
                  </table>
                  </div>
                </div>
              )}
            </For>

            <div class="grid grid-cols-2 sm:grid-cols-4 print:grid-cols-4 gap-3 sm:gap-4 pt-6 sm:pt-10 text-center text-xs thermal:grid-cols-2 thermal:gap-2 thermal:pt-4">
              <div>
                <p class="font-semibold mb-10 sm:mb-14 print:mb-14 thermal:mb-6">Bagian Potong (Cutting)</p>
                <div class="border-t border-slate-400 pt-1 max-w-[140px] mx-auto">( ............ )</div>
              </div>
              <div>
                <p class="font-semibold mb-10 sm:mb-14 print:mb-14 thermal:mb-6">Bagian Sablon/Bordir</p>
                <div class="border-t border-slate-400 pt-1 max-w-[140px] mx-auto">( ............ )</div>
              </div>
              <div>
                <p class="font-semibold mb-10 sm:mb-14 print:mb-14 thermal:mb-6">Bagian Jahit (Sewing)</p>
                <div class="border-t border-slate-400 pt-1 max-w-[140px] mx-auto">( ............ )</div>
              </div>
              <div>
                <p class="font-semibold mb-10 sm:mb-14 print:mb-14 thermal:mb-6">Pemeriksaan Kualitas</p>
                <div class="border-t border-slate-400 pt-1 max-w-[140px] mx-auto">( ............ )</div>
              </div>
            </div>
            <PrintFooterNote />
          </div>
        )}
      </Show>
    </PrintLayout>
  );
}
