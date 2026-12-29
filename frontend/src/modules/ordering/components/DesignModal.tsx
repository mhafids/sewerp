import { createSignal } from 'solid-js';
import { AdaptiveSheetModal } from '@/shared/components/ui/Modal';
import { Button } from '@/shared/components/ui/Button';
import { Input } from '@/shared/components/ui/Input';
import { useToast } from '@/shared/hooks/useToast';
import { orderService } from '../services/order.service';
import { UploadCloud, CheckCircle } from '@/shared/components/icons';

interface DesignModalProps {
  isOpen: boolean;
  onClose: () => void;
  orderId: string;
  itemId: string;
  onSuccess: () => void;
}

export function DesignModal(props: DesignModalProps) {
  const toast = useToast();
  const [designFile, setDesignFile] = createSignal<File | null>(null);
  const [proofFile, setProofFile] = createSignal<File | null>(null);
  const [loading, setLoading] = createSignal(false);

  const handleSubmit = async (e: Event) => {
    e.preventDefault();
    if (!designFile()) {
      toast.error('Gagal', 'File desain wajib dipilih.');
      return;
    }

    setLoading(true);
    try {
      const formData = new FormData();
      formData.append('design', designFile()!);
      if (proofFile()) {
        formData.append('proof', proofFile()!);
      }

      await orderService.uploadDesign(props.orderId, props.itemId, formData);
      toast.success('Berhasil', 'Desain dan bukti ACC WhatsApp berhasil diunggah.');
      props.onSuccess();
      props.onClose();
    } catch (err: any) {
      toast.error('Gagal', err.problem?.detail || 'Gagal mengunggah desain.');
    } finally {
      setLoading(false);
    }
  };

  return (
    <AdaptiveSheetModal
      isOpen={props.isOpen}
      onClose={props.onClose}
      title="Unggah Desain & Bukti ACC WhatsApp"
      description="Produksi baru bisa dimulai setelah desain disetujui pelanggan."
      size="lg"
    >
      <form onSubmit={handleSubmit} class="space-y-4">
        <div>
          <label class="text-sm font-medium text-slate-700 block mb-1.5">
            File Desain Produksi (PDF, PNG, JPG, atau vektor) *
          </label>
          <div class="border-2 border-dashed border-slate-300 rounded-xl p-5 text-center hover:bg-slate-50 transition cursor-pointer relative">
            <input
              type="file"
              accept=".pdf,.png,.jpg,.jpeg,.ai,.cdr"
              onChange={(e) => setDesignFile(e.currentTarget.files?.[0] || null)}
              class="absolute inset-0 opacity-0 cursor-pointer w-full h-full"
              required
            />
            <UploadCloud class="w-8 h-8 text-slate-400 mx-auto mb-2" />
            <div class="text-sm font-semibold text-indigo-600">
              {designFile() ? designFile()?.name : 'Pilih file desain'}
            </div>
            <p class="text-xs text-slate-400 mt-1">Maksimal 25MB (PDF/Gambar/AI/CDR)</p>
          </div>
        </div>

        <div>
          <label class="text-sm font-medium text-slate-700 block mb-1.5">
            Bukti ACC WhatsApp Pelanggan (Tangkapan Layar "ACC") *
          </label>
          <div class="border-2 border-dashed border-slate-300 rounded-xl p-5 text-center hover:bg-slate-50 transition cursor-pointer relative">
            <input
              type="file"
              accept="image/*,.pdf"
              onChange={(e) => setProofFile(e.currentTarget.files?.[0] || null)}
              class="absolute inset-0 opacity-0 cursor-pointer w-full h-full"
            />
            <CheckCircle class="w-8 h-8 text-emerald-500 mx-auto mb-2" />
            <div class="text-sm font-semibold text-emerald-600">
              {proofFile() ? proofFile()?.name : 'Upload screenshot chat WA persetujuan'}
            </div>
            <p class="text-xs text-slate-400 mt-1">Screenshot chat WA: "ACC ya min warna navy"</p>
          </div>
        </div>

        <div class="flex justify-end gap-2 pt-4 border-t border-slate-100">
          <Button variant="secondary" onClick={props.onClose} type="button">
            Batal
          </Button>
          <Button type="submit" loading={loading()}>
            Simpan Desain & Lanjut Produksi
          </Button>
        </div>
      </form>
    </AdaptiveSheetModal>
  );
}
