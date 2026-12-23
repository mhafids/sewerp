import { createResource, For, Show } from 'solid-js';
import { productionService } from '../services/production.service';
import { ProductionJob } from '../types/production.types';
import { StatusBadge } from '@/shared/components/ui/StatusBadge';
import { ShimmerSkeleton } from '@/shared/components/feedback/ShimmerSkeleton';
import { HardHat } from '@/shared/components/icons';

export function ProductionMasterPage() {
  const [jobs] = createResource(() => productionService.listJobs());

  return (
    <div class="max-w-7xl mx-auto p-4 sm:p-6 space-y-6">
      <div>
        <h1 class="text-2xl font-bold text-slate-900 flex items-center gap-2">
          <HardHat class="w-6 h-6 text-amber-600" />
          Antrean Produksi
        </h1>
        <p class="text-sm text-slate-500">
          Pantau semua perintah kerja aktif dan temukan hambatan produksi.
        </p>
      </div>

      <div class="bg-white rounded-2xl border border-slate-200 shadow-sm overflow-hidden">
        <Show when={!jobs.loading} fallback={<ShimmerSkeleton rows={6} class="border-0 shadow-none" />}>
          <div class="overflow-x-auto">
            <table class="w-full text-left text-sm">
              <thead class="bg-slate-50 border-b border-slate-200 text-xs font-semibold text-slate-600 uppercase tracking-wider">
                <tr>
                  <th class="px-6 py-3.5">No. Perintah Kerja & Pesanan</th>
                  <th class="px-6 py-3.5">Tahapan Saat Ini</th>
                  <th class="px-6 py-3.5">Progres Selesai</th>
                  <th class="px-6 py-3.5">Status</th>
                  <th class="px-6 py-3.5">Catatan Kendala</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-100">
                <For each={jobs()} fallback={
                  <tr>
                    <td colspan="5" class="p-8 text-center text-slate-500">
                      Belum ada perintah kerja aktif di produksi.
                    </td>
                  </tr>
                }>
                  {(j: ProductionJob) => (
                    <tr class="hover:bg-slate-50/80 transition-colors">
                      <td class="px-6 py-4">
                        <div class="font-mono font-bold text-indigo-700">Perintah Kerja #{j.spk_number}</div>
                        <div class="text-xs text-slate-400 font-mono">Pesanan #{j.order_number_snapshot}</div>
                      </td>
                      <td class="px-6 py-4 font-semibold text-slate-800 uppercase">
                        {j.current_stage}
                      </td>
                      <td class="px-6 py-4">
                        <div class="font-semibold text-slate-900">
                          {j.completed_quantity} / {j.target_quantity} Pcs
                        </div>
                        <div class="w-32 h-1.5 bg-slate-100 rounded-full mt-1.5 overflow-hidden">
                          <div
                            class="h-full bg-indigo-600 rounded-full"
                            style={{ width: `${Math.min(100, (j.completed_quantity / j.target_quantity) * 100)}%` }}
                          />
                        </div>
                      </td>
                      <td class="px-6 py-4">
                        <StatusBadge status={j.status === 'blocked' ? 'blocked' : 'in_production'} />
                      </td>
                      <td class="px-6 py-4 text-xs text-slate-500 max-w-xs truncate">
                        {j.issue_notes || '-'}
                      </td>
                    </tr>
                  )}
                </For>
              </tbody>
            </table>
          </div>
        </Show>
      </div>
    </div>
  );
}
