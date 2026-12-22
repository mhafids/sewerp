import { createSignal, createResource, For, Show } from 'solid-js';
import { qcService } from '../services/qc.service';
import { ProductionJob } from '@/modules/production/types/production.types';
import { StatusBadge } from '@/shared/components/ui/StatusBadge';
import { ShimmerSkeleton } from '@/shared/components/feedback/ShimmerSkeleton';
import { EmptyState } from '@/shared/components/feedback/EmptyState';
import { CheckCircle2, ShieldCheck, ArrowRight } from '@/shared/components/icons';

export function QCQueuePage() {
  const [queue] = createResource(qcService.getQueue);

  return (
    <div class="max-w-5xl mx-auto p-4 sm:p-6 space-y-6">
      <div>
        <h1 class="text-2xl font-bold text-slate-900 flex items-center gap-2">
          <ShieldCheck class="w-6 h-6 text-purple-600" />
          Antrean Inspeksi Mutu (QC Station)
        </h1>
        <p class="text-sm text-slate-500">
          Batch pakaian yang telah selesai tahap finishing dan siap diverifikasi kelaikan fisiknya
        </p>
      </div>

      <Show when={!queue.loading} fallback={<ShimmerSkeleton rows={4} />}>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <For
            each={queue()}
            fallback={
              <div class="col-span-2">
                <EmptyState
                  title="Antrean QC Kosong"
                  description="Tidak ada batch pakaian yang menunggu inspeksi kualitas saat ini."
                  icon={<CheckCircle2 class="w-8 h-8 text-emerald-500" />}
                />
              </div>
            }
          >
            {(job: ProductionJob) => (
              <div class="bg-white p-5 rounded-2xl border border-slate-200/90 shadow-sm space-y-4">
                <div class="flex items-start justify-between">
                  <div>
                    <span class="font-mono text-xs font-bold text-purple-700 bg-purple-50 px-2 py-1 rounded-md">
                      SPK #{job.spk_number}
                    </span>
                    <h3 class="text-base font-bold text-slate-900 mt-1.5">
                      {job.product_name || 'Kaos Polo Bordir Lacoste'}
                    </h3>
                    <p class="text-xs text-slate-500 font-mono">Order #{job.order_number_snapshot}</p>
                  </div>
                  <span class="px-3 py-1 bg-purple-100 text-purple-800 text-xs font-bold rounded-full">
                    {job.target_quantity} Pcs Siap QC
                  </span>
                </div>

                <div class="pt-3 border-t border-slate-100 flex items-center justify-between">
                  <span class="text-xs text-slate-400">Siap diperiksa fisik</span>
                  <a href={`/qc/${job.id}/check`}>
                    <button class="inline-flex items-center gap-1.5 px-4 py-2 bg-purple-600 hover:bg-purple-700 text-white font-semibold text-xs rounded-xl shadow-sm transition active:scale-95">
                      Periksa Kualitas (QC) <ArrowRight class="w-3.5 h-3.5" />
                    </button>
                  </a>
                </div>
              </div>
            )}
          </For>
        </div>
      </Show>
    </div>
  );
}
