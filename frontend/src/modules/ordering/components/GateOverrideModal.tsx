import { createSignal } from 'solid-js';
import { AdaptiveSheetModal } from '@/shared/components/ui/Modal';
import { Button } from '@/shared/components/ui/Button';
import { useToast } from '@/shared/hooks/useToast';
import { orderService } from '../services/order.service';
import { ShieldAlert } from '@/shared/components/icons';
import { problemMessage } from '@/shared/APIs/types';

interface GateOverrideModalProps {
  isOpen: boolean;
  onClose: () => void;
  orderId: string;
  orderNumber: string;
  onSuccess: () => void;
}

export function GateOverrideModal(props: GateOverrideModalProps) {
  const toast = useToast();
  const [reason, setReason] = createSignal('');
  const [loading, setLoading] = createSignal(false);

  const handleSubmit = async (e: Event) => {
    e.preventDefault();
    if (!reason() || reason().length < 10) {
      toast.error('Gagal', 'Alasan wajib diisi minimal 10 karakter.');
      return;
    }

    setLoading(true);
    try {
      await orderService.overrideGate(props.orderId, reason());
      toast.success('Akses Dibuka', `Pembukaan paksa berhasil dicatat untuk pesanan #${props.orderNumber}.`);
      props.onSuccess();
      props.onClose();
    } catch (err) {
      toast.error('Gagal', problemMessage(err, 'Gagal membuka paksa.'));
    } finally {
      setLoading(false);
    }
  };

  return (
    <AdaptiveSheetModal
      isOpen={props.isOpen}
      onClose={props.onClose}
      title="Buka Paksa oleh Pemilik"
      description="Buka produksi atau pengiriman tanpa syarat DP/lunas."
      size="md"
    >
      <form onSubmit={handleSubmit} class="space-y-4">
        <div class="p-4 bg-amber-50 rounded-xl border border-amber-200 flex items-start gap-3">
          <ShieldAlert class="w-5 h-5 text-amber-600 flex-shrink-0 mt-0.5" />
          <div class="text-xs text-amber-900 leading-relaxed">
            <strong>Peringatan:</strong> Tindakan ini hanya untuk Pemilik, misalnya pesanan korporat dengan termin 30
            hari. Tindakan ini dicatat di riwayat sistem.
          </div>
        </div>

        <div>
          <label class="text-sm font-semibold text-slate-800 block mb-1.5">Alasan *</label>
          <textarea
            class="w-full h-24 px-3 py-2 text-sm bg-white border border-slate-300 rounded-lg placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-amber-200 focus:border-amber-600 transition"
            placeholder="Contoh: Pelanggan korporat PT Sinar Abadi memberi jaminan PO, DP dibayar dalam 30 hari."
            value={reason()}
            onInput={(e) => setReason(e.currentTarget.value)}
            required
          />
        </div>

        <div class="flex justify-end gap-2 pt-4 border-t border-slate-100">
          <Button variant="secondary" onClick={props.onClose} type="button">
            Batal
          </Button>
          <Button type="submit" variant="danger" loading={loading()}>
            Buka Sekarang
          </Button>
        </div>
      </form>
    </AdaptiveSheetModal>
  );
}
