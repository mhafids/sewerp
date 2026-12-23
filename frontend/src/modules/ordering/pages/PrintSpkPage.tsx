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
          <div class="space-y-5 thermal:space-y-2">
            <PrintLetterhead />
            <div class="grid grid-cols-2 gap-4 p-4 border border-slate-300 rounded-lg thermal:grid-cols-1 thermal:gap-2 thermal:rounded-none thermal:p-2">
              <div>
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
              <div class="col-span-2 thermal:col-span-1">
                <span class="text-xs text-slate-500 block thermal:text-[9px]">
                  Catatan Produksi
                </span>
                <p class="italic">{ord().description || 'Tidak ada catatan khusus.'}</p>
              </div>
            </div>

            <For each={ord().items}>
              {(item, idx) => (
                <div class="border border-slate-400 rounded-lg p-4 space-y-3 page-break-inside-avoid thermal:rounded-none thermal:p-2 thermal:space-y-1">
                  <div class="flex justify-between items-center gap-2 border-b border-slate-300 pb-2 thermal:block thermal:pb-1">
                    <span class="font-bold text-base thermal:text-sm">
                      ITEM #{idx() + 1}: {item.product_name}
                    </span>
                    <span class="font-bold text-base bg-slate-100 px-3 py-1 rounded thermal:bg-transparent thermal:px-0 thermal:py-0 thermal:text-sm">
                      Total: {item.total_qty} Pcs
                    </span>
                  </div>

                  <Show when={item.description}>
                    <div class="text-xs text-slate-600 thermal:text-[9px]">{item.description}</div>
                  </Show>

                  <table class="w-full text-center border-collapse border border-slate-400 thermal:text-[8px]">
                    <thead>
                      <tr class="bg-slate-200 thermal:bg-transparent">
                        <For each={item.sizes}>
                          {(size) => (
                            <th class="border border-slate-400 py-1.5 thermal:p-1">{size.size}</th>
                          )}
                        </For>
                      </tr>
                    </thead>
                    <tbody>
                      <tr>
                        <For each={item.sizes}>
                          {(size) => (
                            <td class="border border-slate-400 py-2 font-bold text-base thermal:text-xs thermal:p-1">
                              {size.qty}
                            </td>
                          )}
                        </For>
                      </tr>
                    </tbody>
                  </table>
                </div>
              )}
            </For>

            <div class="grid grid-cols-4 gap-4 pt-10 text-center text-xs thermal:grid-cols-2 thermal:gap-2 thermal:pt-4">
              <div>
                <p class="font-semibold mb-14 thermal:mb-6">Bagian Potong (Cutting)</p>
                <div class="border-t border-slate-400 pt-1">( .................... )</div>
              </div>
              <div>
                <p class="font-semibold mb-14 thermal:mb-6">Bagian Sablon/Bordir</p>
                <div class="border-t border-slate-400 pt-1">( .................... )</div>
              </div>
              <div>
                <p class="font-semibold mb-14 thermal:mb-6">Bagian Jahit (Sewing)</p>
                <div class="border-t border-slate-400 pt-1">( .................... )</div>
              </div>
              <div>
                <p class="font-semibold mb-14 thermal:mb-6">Pemeriksaan Kualitas</p>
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
