import { createSignal, createResource, For, Show } from 'solid-js';
import { productionService } from '../services/production.service';
import { ProductionJob } from '../types/production.types';
import { FloorTaskCard } from '../components/FloorTaskCard';
import { QuickStepperModal } from '../components/QuickStepperModal';
import { BlockerReportSheet } from '../components/BlockerReportSheet';
import { ShimmerSkeleton } from '@/shared/components/feedback/ShimmerSkeleton';
import { EmptyState } from '@/shared/components/feedback/EmptyState';
import { useAuth } from '@/shared/hooks/useAuth';
import { useOfflineQueue } from '@/shared/hooks/useOfflineQueue';
import { Zap, WifiOff, HardHat, RefreshCw } from '@/shared/components/icons';

export function FloorQueuePage() {
  const { user } = useAuth();
  const { isOnline, queueLength } = useOfflineQueue();

  const [selectedJob, setSelectedJob] = createSignal<ProductionJob | null>(null);
  const [isStepperOpen, setIsStepperOpen] = createSignal(false);
  const [isBlockerOpen, setIsBlockerOpen] = createSignal(false);

  const [jobs, { refetch }] = createResource(productionService.getMyQueue);

  return (
    <div class="max-w-2xl mx-auto p-4 sm:p-6 space-y-5 pb-24">
      {/* Mobile Top Header */}
      <div class="flex items-center justify-between pb-3 border-b border-slate-200">
        <div>
          <h1 class="text-xl font-extrabold text-slate-900 flex items-center gap-2">
            <HardHat class="w-6 h-6 text-amber-600" />
            Lantai Pabrik SewERP
          </h1>
          <p class="text-xs text-slate-500 font-medium">Operator: {user()?.full_name}</p>
        </div>

        {/* Offline Badge */}
        <div>
          <Show
            when={isOnline()}
            fallback={
              <span class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-bold bg-amber-100 text-amber-800 border border-amber-300 shadow-sm animate-pulse">
                <WifiOff class="w-3.5 h-3.5" />
                Offline ({queueLength()} Tersimpan)
              </span>
            }
          >
            <span class="inline-flex items-center gap-1.5 px-3 py-1 text-xs font-semibold bg-emerald-50 text-emerald-700 border border-emerald-200 rounded-full">
              <span class="w-2 h-2 rounded-full bg-emerald-500" />
              Online
            </span>
          </Show>
        </div>
      </div>

      {/* Task List */}
      <Show when={!jobs.loading} fallback={<ShimmerSkeleton rows={4} />}>
        <div class="space-y-4">
          <For
            each={jobs()}
            fallback={
              <EmptyState
                title="Tidak Ada Tugas Aktif"
                description="Semua SPK yang ditugaskan kepada Anda telah selesai. Istirahat sejenak atau tanyakan antrean baru ke Supervisor."
                icon={<HardHat class="w-8 h-8 text-amber-500" />}
                action={
                  <button
                    onClick={() => refetch()}
                    class="inline-flex items-center gap-1.5 text-xs font-bold text-indigo-600 p-2"
                  >
                    <RefreshCw class="w-3.5 h-3.5" /> Muat Ulang Antrean
                  </button>
                }
              />
            }
          >
            {(job: ProductionJob) => (
              <FloorTaskCard
                job={job}
                onAdvanceClick={(j) => {
                  setSelectedJob(j);
                  setIsStepperOpen(true);
                }}
                onIssueClick={(j) => {
                  setSelectedJob(j);
                  setIsBlockerOpen(true);
                }}
              />
            )}
          </For>
        </div>
      </Show>

      {/* Modals */}
      <QuickStepperModal
        isOpen={isStepperOpen()}
        onClose={() => setIsStepperOpen(false)}
        job={selectedJob()}
        onSuccess={() => refetch()}
      />

      <BlockerReportSheet
        isOpen={isBlockerOpen()}
        onClose={() => setIsBlockerOpen(false)}
        job={selectedJob()}
        onSuccess={() => refetch()}
      />
    </div>
  );
}
