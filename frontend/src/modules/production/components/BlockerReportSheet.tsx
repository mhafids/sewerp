import { createSignal } from 'solid-js';
import { Modal } from '@/shared/components/ui/Modal';
import { Button } from '@/shared/components/ui/Button';
import { ProductionJob } from '../types/production.types';
import { productionService } from '../services/production.service';
import { useToast } from '@/shared/hooks/useToast';
import { AlertTriangle } from '@/shared/components/icons';

interface BlockerReportSheetProps {
  isOpen: boolean;
  onClose: () => void;
  job: ProductionJob | null;
  onSuccess: () => void;
}

export function BlockerReportSheet(props: BlockerReportSheetProps) {
  const toast = useToast();
  const [category, setCategory] = createSignal('material_defect');
  const [notes, setNotes] = createSignal('');
  const [loading, setLoading] = createSignal(false);

  const categories = [
    { id: 'material_defect', label: 'Bahan Kain Kurang / Cacat' },
    { id: 'machine_breakdown', label: 'Mesin Jahit/Potong Rusak' },
    { id: 'needle_broken', label: 'Jarum Patah / Benang Habis' },
    { id: 'spec_confusion', label: 'Spesifikasi Gambar Tidak Jelas' },
  ];

  const handleSubmit = async (e: Event) => {
    e.preventDefault();
    if (!props.job || !notes()) return;

    setLoading(true);
    try {
      await productionService.reportIssue(props.job.id, category(), notes());
      toast.warning('Kendala Dilaporkan', `SPK #${props.job.spk_number} kini berstatus Tertahan (Blocked).`);
      props.onSuccess();
      props.onClose();
      setNotes('');
    } catch (err: any) {
      toast.error('Gagal', err.problem?.detail || 'Gagal melaporkan kendala.');
    } finally {
      setLoading(false);
    }
  };

  return (
    <Modal
      isOpen={props.isOpen}
      onClose={props.onClose}
      title="Lapor Kendala Produksi (Blocker Alert)"
      description="SPK akan ditandai berstatus TERTAHAN dan memunculkan peringatan di dashboard pimpinan"
      maxWidth="md"
    >
      <form onSubmit={handleSubmit} class="space-y-4">
        <div>
          <label class="text-xs font-semibold text-slate-700 block mb-2">
            Kategori Kendala *
          </label>
          <div class="space-y-2">
            {categories.map((c) => (
              <label class="flex items-center gap-3 p-3 border border-slate-200 rounded-xl cursor-pointer hover:bg-slate-50 transition">
                <input
                  type="radio"
                  name="blocker_category"
                  value={c.id}
                  checked={category() === c.id}
                  onChange={() => setCategory(c.id)}
                  class="w-4 h-4 text-amber-600 focus:ring-amber-500"
                />
                <span class="text-sm font-medium text-slate-800">{c.label}</span>
              </label>
            ))}
          </div>
        </div>

        <div>
          <label class="text-xs font-semibold text-slate-700 block mb-1.5">
            Rincian Masalah Lapangan *
          </label>
          <textarea
            class="w-full h-24 px-3 py-2 text-sm bg-white border border-slate-300 rounded-lg placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-amber-200 focus:border-amber-600 transition"
            placeholder="Contoh: Dinamo mesin obras meja 3 terbakar, perlu teknisi."
            value={notes()}
            onInput={(e) => setNotes(e.currentTarget.value)}
            required
          />
        </div>

        <div class="flex justify-end gap-2 pt-4 border-t border-slate-100">
          <Button variant="secondary" onClick={props.onClose} type="button">
            Batal
          </Button>
          <Button type="submit" variant="danger" loading={loading()}>
            <AlertTriangle class="w-4 h-4 mr-1.5" />
            Kirim Laporan Kendala
          </Button>
        </div>
      </form>
    </Modal>
  );
}
