import { createSignal, Show } from 'solid-js';
import { useParams, useNavigate } from '@solidjs/router';
import { qcService } from '../services/qc.service';
import { DefectCategory, QcDisposition } from '../types/qc.types';
import { Button } from '@/shared/components/ui/Button';
import { Input } from '@/shared/components/ui/Input';
import { useToast } from '@/shared/hooks/useToast';
import { haptics } from '@/shared/utils/haptics';
import {
  CheckCircle,
  AlertOctagon,
  Camera,
  ArrowLeft,
  Plus,
  Minus,
  Image as ImageIcon,
} from '@/shared/components/icons';

export function QCCheckPage() {
  const params = useParams();
  const navigate = useNavigate();
  const toast = useToast();

  const [totalBatch, setTotalBatch] = createSignal(60);
  const [passedQty, setPassedQty] = createSignal(58);
  const [failedQty, setFailedQty] = createSignal(2);
  const [defectCategory, setDefectCategory] = createSignal<DefectCategory>('stitching');
  const [disposition, setDisposition] = createSignal<QcDisposition>('rework');
  const [notes, setNotes] = createSignal('Jahitan obras bagian ketiak lepas 2 pcs');
  const [photoPreview, setPhotoPreview] = createSignal<string | null>(null);
  const [loading, setLoading] = createSignal(false);

  // Invariant validation: passed + failed == total
  const isSumValid = () => passedQty() + failedQty() === totalBatch();

  const adjustPassed = (delta: number) => {
    haptics.light();
    const next = Math.max(0, Math.min(totalBatch(), passedQty() + delta));
    setPassedQty(next);
    setFailedQty(Math.max(0, totalBatch() - next));
  };

  const passAll = () => {
    haptics.success();
    setPassedQty(totalBatch());
    setFailedQty(0);
  };

  const handlePhotoSelected = (e: Event) => {
    const input = e.currentTarget as HTMLInputElement;
    if (input.files && input.files[0]) {
      const file = input.files[0];
      const reader = new FileReader();
      reader.onload = (ev) => {
        setPhotoPreview(ev.target?.result as string);
        haptics.light();
        toast.success('Foto Cacat Dipilih', file.name);
      };
      reader.readAsDataURL(file);
    }
  };

  const handleSubmit = async (e: Event) => {
    e.preventDefault();
    if (!isSumValid()) {
      haptics.warning();
      toast.error(
        'Gagal',
        `Jumlah Lolos (${passedQty()}) + Cacat (${failedQty()}) harus sama dengan Total (${totalBatch()}).`
      );
      return;
    }

    const productionId = params['id'];
    if (!productionId) {
      toast.error('Gagal', 'ID produksi tidak ditemukan pada tautan.');
      return;
    }

    setLoading(true);
    try {
      await qcService.submitCheck({
        production_id: productionId,
        quantity_checked: totalBatch(),
        quantity_passed: passedQty(),
        quantity_failed: failedQty(),
        disposition: failedQty() > 0 ? disposition() : 'passed',
        rework_target_stage: failedQty() > 0 ? 'sewing' : undefined,
        notes: notes(),
        defects:
          failedQty() > 0
            ? [
                {
                  category: defectCategory(),
                  quantity: failedQty(),
                  severity: 'major',
                  notes: notes(),
                },
              ]
            : [],
      });

      haptics.success();
      toast.success('Inspeksi Selesai', 'Hasil pemeriksaan berhasil dicatat.');
      navigate('/qc');
    } catch (err: any) {
      haptics.warning();
      toast.error('Gagal', err.problem?.detail || 'Gagal menyimpan hasil pemeriksaan.');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div class="max-w-2xl mx-auto p-4 sm:p-6 space-y-6 pb-24">
      <div class="flex items-center gap-3">
        <a
          href="/qc"
          onClick={() => haptics.light()}
          class="p-2.5 text-slate-400 hover:text-slate-600 hover:bg-slate-100 rounded-xl transition active:scale-95"
        >
          <ArrowLeft class="w-5 h-5" />
        </a>
        <div>
          <h1 class="text-xl font-bold text-slate-900">Pemeriksaan Kualitas</h1>
          <p class="text-xs text-slate-500">Periksa jahitan dan hasil akhir pakaian.</p>
        </div>
      </div>

      <form onSubmit={handleSubmit} class="bg-white p-5 sm:p-6 rounded-2xl border border-slate-200 shadow-sm space-y-5">
        {/* Total Batch Info */}
        <div class="flex items-center justify-between p-3.5 bg-slate-50 border border-slate-200 rounded-xl">
          <span class="text-xs font-bold text-slate-600 uppercase tracking-wide">Total Batch Perintah Kerja:</span>
          <span class="font-mono font-black text-slate-900 text-lg">{totalBatch()} Pcs</span>
        </div>

        {/* Tally Counts */}
        <div class="grid grid-cols-2 gap-3 sm:gap-4">
          <div class="p-3.5 sm:p-4 bg-emerald-50 border border-emerald-200 rounded-xl space-y-2">
            <label class="text-[11px] font-bold text-emerald-800 block uppercase">Jumlah Lolos (Pass) *</label>
            <input
              type="number"
              min="0"
              value={passedQty()}
              onInput={(e) => setPassedQty(parseInt(e.currentTarget.value, 10) || 0)}
              class="w-full h-12 text-center text-2xl font-black font-mono bg-white border border-emerald-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-emerald-400"
              required
            />
            {/* Quick Increment Row */}
            <div class="flex gap-1 pt-1">
              <button
                type="button"
                onClick={() => adjustPassed(-1)}
                class="flex-1 h-8 bg-white border border-emerald-300 text-emerald-800 rounded font-bold text-xs flex items-center justify-center active:scale-95"
              >
                <Minus class="w-3 h-3" />
              </button>
              <button
                type="button"
                onClick={() => adjustPassed(1)}
                class="flex-1 h-8 bg-white border border-emerald-300 text-emerald-800 rounded font-bold text-xs flex items-center justify-center active:scale-95"
              >
                <Plus class="w-3 h-3" />
              </button>
              <button
                type="button"
                onClick={passAll}
                class="px-2 h-8 bg-emerald-600 text-white rounded font-bold text-[10px] uppercase active:scale-95"
              >
                Semua
              </button>
            </div>
          </div>

          <div class="p-3.5 sm:p-4 bg-rose-50 border border-rose-200 rounded-xl space-y-2">
            <label class="text-[11px] font-bold text-rose-800 block uppercase">Jumlah Cacat (Fail) *</label>
            <input
              type="number"
              min="0"
              value={failedQty()}
              onInput={(e) => setFailedQty(parseInt(e.currentTarget.value, 10) || 0)}
              class="w-full h-12 text-center text-2xl font-black font-mono bg-white border border-rose-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-rose-400"
              required
            />
            {/* Quick Defect Increment Row */}
            <div class="flex gap-1 pt-1">
              <button
                type="button"
                onClick={() => {
                  haptics.light();
                  const next = Math.max(0, failedQty() - 1);
                  setFailedQty(next);
                  setPassedQty(Math.max(0, totalBatch() - next));
                }}
                class="flex-1 h-8 bg-white border border-rose-300 text-rose-800 rounded font-bold text-xs flex items-center justify-center active:scale-95"
              >
                <Minus class="w-3 h-3" />
              </button>
              <button
                type="button"
                onClick={() => {
                  haptics.light();
                  const next = Math.min(totalBatch(), failedQty() + 1);
                  setFailedQty(next);
                  setPassedQty(Math.max(0, totalBatch() - next));
                }}
                class="flex-1 h-8 bg-white border border-rose-300 text-rose-800 rounded font-bold text-xs flex items-center justify-center active:scale-95"
              >
                <Plus class="w-3 h-3" />
              </button>
            </div>
          </div>
        </div>

        {/* Visual Math Reconciliation Indicator */}
        <div
          class={`p-3 rounded-xl border flex items-center justify-between text-xs font-bold transition-all ${
            isSumValid()
              ? 'bg-emerald-50 border-emerald-300 text-emerald-800'
              : 'bg-amber-50 border-amber-300 text-amber-800 animate-pulse'
          }`}
        >
          <span>
            {passedQty()} Lolos + {failedQty()} Cacat = {passedQty() + failedQty()} Pcs
          </span>
          <span>{isSumValid() ? '✔ Cocok 100%' : `⚠️ Harus Pas ${totalBatch()} Pcs`}</span>
        </div>

        {failedQty() > 0 && (
          <div class="p-4 bg-slate-50 rounded-xl border border-slate-200 space-y-4">
            <h3 class="text-sm font-bold text-slate-900 border-b border-slate-200 pb-2">Rincian Cacat & Disposisi</h3>

            <div>
              <label class="text-xs font-semibold text-slate-700 block mb-1.5">Kategori Cacat</label>
              <select
                class="w-full h-11 px-3 text-sm bg-white border border-slate-300 rounded-xl"
                value={defectCategory()}
                onChange={(e) => setDefectCategory(e.currentTarget.value as DefectCategory)}
              >
                <option value="stitching">Jahitan / Obras Lepas</option>
                <option value="sizing">Ukuran Melenceng dari Toleransi</option>
                <option value="cleanliness">Noda Minyak / Kotoran Kain</option>
                <option value="fabric_flaw">Cacat Serat Kain / Bolong</option>
                <option value="color_shade">Belang Warna / Sablon Pudar</option>
              </select>
            </div>

            <div>
              <label class="text-xs font-semibold text-slate-700 block mb-1.5">Tindakan</label>
              <div class="flex gap-4">
                <label class="flex items-center gap-2 text-sm font-medium cursor-pointer">
                  <input
                    type="radio"
                    name="disposition"
                    checked={disposition() === 'rework'}
                    onChange={() => setDisposition('rework')}
                  />
                  <span>Jahit Ulang</span>
                </label>
                <label class="flex items-center gap-2 text-sm font-medium cursor-pointer">
                  <input
                    type="radio"
                    name="disposition"
                    checked={disposition() === 'scrap'}
                    onChange={() => setDisposition('scrap')}
                  />
                  <span>Buang (Rusak Permanen)</span>
                </label>
              </div>
            </div>

            <Input
              label="Catatan Kerusakan"
              value={notes()}
              onInput={(e) => setNotes(e.currentTarget.value)}
              placeholder="Contoh: Jahitan ketiak robek 2 pcs"
            />

            {/* Mobile Camera Defect Photo Capture */}
            <div>
              <label class="text-xs font-semibold text-slate-700 block mb-1.5">Bukti Foto Cacat (Kamera HP)</label>
              <label class="flex items-center justify-center gap-2 h-12 bg-white border-2 border-dashed border-slate-300 hover:border-indigo-400 rounded-xl cursor-pointer text-xs font-bold text-slate-600 active:scale-95 transition">
                <Camera class="w-4 h-4 text-indigo-600" />
                <span>Ambil Foto via Kamera HP</span>
                <input
                  type="file"
                  accept="image/*"
                  capture="environment"
                  class="hidden"
                  onChange={handlePhotoSelected}
                />
              </label>

              <Show when={photoPreview()}>
                <div class="mt-2 relative w-24 h-24 rounded-lg overflow-hidden border border-slate-300">
                  <img src={photoPreview()!} alt="Preview Bukti Cacat" class="w-full h-full object-cover" />
                  <button
                    type="button"
                    onClick={() => setPhotoPreview(null)}
                    class="absolute top-1 right-1 w-5 h-5 bg-black/70 text-white rounded-full flex items-center justify-center text-[10px]"
                  >
                    ✕
                  </button>
                </div>
              </Show>
            </div>
          </div>
        )}

        <Button type="submit" size="floor" class="w-full min-h-[48px]" disabled={!isSumValid()} loading={loading()}>
          <CheckCircle class="w-5 h-5 mr-1.5" />
          Simpan & Validasi Hasil Pemeriksaan
        </Button>
      </form>
    </div>
  );
}
