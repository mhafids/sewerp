import { ProductionJob } from '../types/production.types';
import { StatusBadge } from '@/shared/components/ui/StatusBadge';
import { Button } from '@/shared/components/ui/Button';
import { CheckCircle2, AlertTriangle, ArrowRight } from '@/shared/components/icons';

interface FloorTaskCardProps {
  job: ProductionJob;
  onAdvanceClick: (job: ProductionJob) => void;
  onIssueClick: (job: ProductionJob) => void;
}

export function FloorTaskCard(props: FloorTaskCardProps) {
  const percent = () => {
    if (!props.job.target_quantity) return 0;
    return Math.min(100, Math.round((props.job.completed_quantity / props.job.target_quantity) * 100));
  };

  const stageLabel = (stage: string) => {
    switch (stage) {
      case 'cutting':
        return '1. POTONG (CUTTING)';
      case 'embellishment':
        return '2. SABLON / BORDIR';
      case 'sewing':
        return '3. JAHIT (SEWING)';
      case 'finishing':
        return '4. FINISHING / GOSOK';
      default:
        return stage.toUpperCase();
    }
  };

  return (
    <div class="bg-white p-5 rounded-2xl border border-slate-200/90 shadow-sm space-y-4">
      {/* Header SPK */}
      <div class="flex items-start justify-between">
        <div>
          <div class="flex items-center gap-2">
            <span class="font-mono text-sm font-black text-indigo-700 bg-indigo-50 px-2.5 py-1 rounded-lg">
              Perintah Kerja #{props.job.spk_number}
            </span>
            <span class="text-xs text-slate-400 font-mono">#{props.job.order_number_snapshot}</span>
          </div>
          <h3 class="text-base font-bold text-slate-900 mt-1.5">
            {props.job.product_name || 'Kaos Polo Bordir Lacoste'}
          </h3>
        </div>
        <StatusBadge
          status={props.job.status === 'blocked' ? 'blocked' : 'in_production'}
          label={props.job.status === 'blocked' ? 'Tertahan' : 'Aktif'}
        />
      </div>

      {/* Tahapan & Progress Bar */}
      <div class="space-y-2">
        <div class="flex justify-between text-xs font-semibold text-slate-600">
          <span>
            Tahapan: <strong class="text-indigo-600">{stageLabel(props.job.current_stage)}</strong>
          </span>
          <span>
            {props.job.completed_quantity} / {props.job.target_quantity} Pcs ({percent()}%)
          </span>
        </div>
        <div class="w-full h-3 bg-slate-100 rounded-full overflow-hidden">
          <div
            class="h-full bg-indigo-600 rounded-full transition-all duration-300"
            style={{ width: `${percent()}%` }}
          />
        </div>
      </div>

      {props.job.issue_notes && (
        <div class="p-3 bg-rose-50 border border-rose-200 rounded-xl text-xs text-rose-800 flex items-start gap-2">
          <AlertTriangle class="w-4 h-4 text-rose-600 flex-shrink-0 mt-0.5" />
          <div>
            <strong>Kendala Dilaporkan:</strong> {props.job.issue_notes}
          </div>
        </div>
      )}

      {/* Tactile Floor Action Buttons (Thumb Height >= 48px) */}
      <div class="grid grid-cols-2 gap-2.5 pt-1">
        <Button
          variant="secondary"
          size="floor"
          class="text-amber-700 border-amber-300 hover:bg-amber-50"
          onClick={() => props.onIssueClick(props.job)}
        >
          <AlertTriangle class="w-4 h-4 mr-1.5 text-amber-600" />
          Lapor Kendala
        </Button>

        <Button variant="primary" size="floor" onClick={() => props.onAdvanceClick(props.job)}>
          <span>Catat Progres</span>
          <ArrowRight class="w-4 h-4 ml-1.5" />
        </Button>
      </div>
    </div>
  );
}
