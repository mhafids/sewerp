import { createSignal } from 'solid-js';
import { AdaptiveSheetModal } from '@/shared/components/ui/Modal';
import { Button } from '@/shared/components/ui/Button';
import { ProductionJob, StageName } from '../types/production.types';
import { productionService } from '../services/production.service';
import { useToast } from '@/shared/hooks/useToast';
import { problemMessage } from '@/shared/APIs/types';

interface QuickStepperModalProps {
  isOpen: boolean;
  onClose: () => void;
  job: ProductionJob | null;
  onSuccess: () => void;
}

export function QuickStepperModal(props: QuickStepperModalProps) {
  const toast = useToast();
  const [addedQty, setAddedQty] = createSignal(10);
  const [loading, setLoading] = createSignal(false);

  const remainingQty = () => {
    if (!props.job) return 0;
    return Math.max(0, props.job.target_quantity - props.job.completed_quantity);
  };

  const getNextStage = (stage: StageName): StageName => {
    switch (stage) {
      case 'cutting':
        return 'embellishment';
      case 'embellishment':
        return 'sewing';
      case 'sewing':
        return 'finishing';
      case 'finishing':
        return 'finishing';
    }
  };

  const add = (amount: number) => {
    const next = Math.min(remainingQty(), addedQty() + amount);
    setAddedQty(next);
  };

  const handleSubmit = async (e: Event) => {
    e.preventDefault();
    if (!props.job || addedQty() <= 0) return;

    setLoading(true);
    try {
      const isFinishing = props.job.current_stage === 'finishing';
      const nextStage = getNextStage(props.job.current_stage);

      await productionService.advanceStage(props.job.id, {
        from_stage: props.job.current_stage,
        to_stage: isFinishing ? 'finishing' : nextStage,
        quantity_done: addedQty(),
      });

      toast.success(
        'Progres Disimpan',
        `+${addedQty()} pcs berhasil dicatat untuk Perintah Kerja #${props.job.spk_number}`
      );
      props.onSuccess();
      props.onClose();
    } catch (err) {
      toast.error('Gagal', problemMessage(err, 'Gagal menyimpan kemajuan tahapan.'));
    } finally {
      setLoading(false);
    }
  };

  return (
    <AdaptiveSheetModal
      isOpen={props.isOpen}
      onClose={props.onClose}
      title={`Catat Jumlah Selesai — Perintah Kerja #${props.job?.spk_number ?? '-'} • Sisa: ${remainingQty()} Pcs`}
      size="md"
    >
      <form onSubmit={handleSubmit} class="space-y-5">
        <div class="text-center p-4 bg-slate-50 rounded-2xl border border-slate-200">
          <span class="text-xs text-slate-500 font-medium">Jumlah Selesai:</span>
          <div class="text-4xl font-extrabold font-mono text-indigo-600 mt-1">
            {addedQty()} <span class="text-base text-slate-400">Pcs</span>
          </div>
        </div>

        {/* Tactile Quick Stepper Chips */}
        <div class="grid grid-cols-4 gap-2">
          <Button type="button" variant="secondary" size="md" onClick={() => add(1)}>
            +1 Pcs
          </Button>
          <Button type="button" variant="secondary" size="md" onClick={() => add(5)}>
            +5 Pcs
          </Button>
          <Button type="button" variant="secondary" size="md" onClick={() => add(10)}>
            +10 Pcs
          </Button>
          <Button
            type="button"
            variant="secondary"
            size="md"
            class="text-indigo-700 font-bold"
            onClick={() => setAddedQty(remainingQty())}
          >
            Semua ({remainingQty()})
          </Button>
        </div>

        <div class="flex justify-end gap-2 pt-4 border-t border-slate-100">
          <Button variant="secondary" onClick={props.onClose} type="button">
            Batal
          </Button>
          <Button type="submit" size="floor" loading={loading()} class="flex-1">
            Simpan Progres ({addedQty()} Pcs)
          </Button>
        </div>
      </form>
    </AdaptiveSheetModal>
  );
}
