import { For } from 'solid-js';
import { orderFormStore, STANDARD_SIZES } from '../stores/order-form.store';
import { formatRupiah } from '@/shared/utils/currency';
import { haptics } from '@/shared/utils/haptics';
import { Plus, Minus } from '@/shared/components/icons';

interface SizeMatrixGridProps {
  itemIndex: number;
}

export function SizeMatrixGrid(props: SizeMatrixGridProps) {
  const item = () => orderFormStore.state.items[props.itemIndex];
  const totalQty = () => orderFormStore.getItemTotalQty(props.itemIndex);
  const subtotal = () => orderFormStore.getItemSubtotal(props.itemIndex);

  const adjustQty = (size: string, delta: number) => {
    haptics.light();
    const current = item()?.size_quantities[size] || 0;
    const next = Math.max(0, current + delta);
    orderFormStore.updateSizeQty(props.itemIndex, size, next);
  };

  return (
    <div class="space-y-3">
      <div class="flex items-center justify-between text-xs font-semibold text-slate-700 uppercase tracking-wider">
        <span>Matriks Ukuran & Kuantiti (Size Breakdown)</span>
        <span class="text-indigo-600 font-bold lowercase sm:hidden text-[11px]">
          Total: {totalQty()} Pcs
        </span>
      </div>

      {/* Mobile Touch Stepper Grid (< 640px) */}
      <div class="block sm:hidden space-y-3">
        <div class="grid grid-cols-2 gap-2">
          <For each={STANDARD_SIZES}>
            {(size) => {
              const qty = () => item()?.size_quantities[size] || 0;
              return (
                <div class="p-2.5 bg-slate-50 border border-slate-200 rounded-xl flex items-center justify-between">
                  <span class="font-bold font-mono text-sm text-slate-800 bg-white border border-slate-200 px-2 py-0.5 rounded-md min-w-[32px] text-center">
                    {size}
                  </span>
                  <div class="flex items-center gap-1.5">
                    <button
                      type="button"
                      onClick={() => adjustQty(size, -1)}
                      class="w-9 h-9 flex items-center justify-center bg-white border border-slate-300 rounded-lg text-slate-700 active:bg-slate-100 active:scale-95 transition"
                      aria-label={`Kurang kuantiti ${size}`}
                    >
                      <Minus class="w-3.5 h-3.5" />
                    </button>
                    <input
                      type="number"
                      min="0"
                      value={qty()}
                      onInput={(e) => {
                        orderFormStore.updateSizeQty(
                          props.itemIndex,
                          size,
                          parseInt(e.currentTarget.value, 10) || 0
                        );
                      }}
                      class="w-12 h-9 text-center font-bold font-mono text-sm bg-white border border-slate-300 rounded-lg focus:outline-none focus:ring-1 focus:ring-indigo-500"
                    />
                    <button
                      type="button"
                      onClick={() => adjustQty(size, 1)}
                      class="w-9 h-9 flex items-center justify-center bg-indigo-50 border border-indigo-200 text-indigo-700 rounded-lg active:bg-indigo-100 active:scale-95 transition"
                      aria-label={`Tambah kuantiti ${size}`}
                    >
                      <Plus class="w-3.5 h-3.5" />
                    </button>
                  </div>
                </div>
              );
            }}
          </For>
        </div>

        {/* Mobile Total Row */}
        <div class="p-3 bg-indigo-50/80 border border-indigo-200 rounded-xl flex items-center justify-between text-xs">
          <div>
            <span class="text-indigo-900 font-medium block">Total Kuantiti:</span>
            <span class="text-base font-black text-indigo-950 font-mono">{totalQty()} Pcs</span>
          </div>
          <div class="text-right">
            <span class="text-indigo-900 font-medium block">Subtotal Item:</span>
            <span class="text-base font-black text-emerald-700 font-mono">{formatRupiah(subtotal())}</span>
          </div>
        </div>
      </div>

      {/* Desktop Horizontal Table (>= 640px) */}
      <div class="hidden sm:block overflow-x-auto">
        <table class="w-full text-center text-sm border-collapse bg-slate-50/60 rounded-xl overflow-hidden border border-slate-200">
          <thead>
            <tr class="bg-slate-100 text-slate-700 text-xs font-semibold uppercase">
              <For each={STANDARD_SIZES}>
                {(size) => (
                  <th class="py-2.5 px-3 min-w-[64px] border-r border-slate-200 last:border-r-0">
                    {size}
                  </th>
                )}
              </For>
              <th class="py-2.5 px-4 bg-indigo-50/80 text-indigo-900 border-l border-slate-200">
                Total Qty
              </th>
              <th class="py-2.5 px-4 bg-emerald-50/80 text-emerald-900">Subtotal</th>
            </tr>
          </thead>
          <tbody>
            <tr class="bg-white">
              <For each={STANDARD_SIZES}>
                {(size) => {
                  const qty = () => item()?.size_quantities[size] || 0;
                  return (
                    <td class="p-1.5 border-r border-slate-200 last:border-r-0">
                      <input
                        type="number"
                        min="0"
                        value={qty()}
                        onInput={(e) => {
                          orderFormStore.updateSizeQty(
                            props.itemIndex,
                            size,
                            parseInt(e.currentTarget.value, 10) || 0
                          );
                        }}
                        class="w-full h-9 text-center font-semibold bg-white border border-slate-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-indigo-100 focus:border-indigo-600 transition"
                      />
                    </td>
                  );
                }}
              </For>
              <td class="px-4 py-2 font-bold text-slate-900 bg-indigo-50/30 border-l border-slate-200 whitespace-nowrap">
                {totalQty()} Pcs
              </td>
              <td class="px-4 py-2 font-bold font-mono text-emerald-700 bg-emerald-50/30 whitespace-nowrap">
                {formatRupiah(subtotal())}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  );
}
