import { createSignal } from 'solid-js';
import { Modal } from '@/shared/components/ui/Modal';
import { Button } from '@/shared/components/ui/Button';
import { Input } from '@/shared/components/ui/Input';
import { billingService } from '../services/billing.service';
import type { PaymentMethod, PaymentProofPhoto } from '../types/billing.types';
import { FileCaptureInput } from '@/shared/components/ui/FileCaptureInput';
import { formatRupiah } from '@/shared/utils/currency';
import { useToast } from '@/shared/hooks/useToast';

interface PaymentRecordModalProps {
  isOpen: boolean;
  onClose: () => void;
  orderId: string;
  orderNumber: string;
  totalAmount: number;
  paidAmount: number;
  onSuccess: () => void;
}

export function PaymentRecordModal(props: PaymentRecordModalProps) {
  const toast = useToast();
  const remaining = () => Math.max(0, props.totalAmount - props.paidAmount);
  const dpAmount = () => Math.round(props.totalAmount * 0.5);

  const [amount, setAmount] = createSignal(remaining() > 0 ? remaining() : 0);
  const [method, setMethod] = createSignal<PaymentMethod>('manual_transfer');
  const [refNo, setRefNo] = createSignal('');
  const [paymentDate, setPaymentDate] = createSignal(new Date().toISOString().split('T')[0]);
  const [proofPhotos, setProofPhotos] = createSignal<PaymentProofPhoto[]>([]);
  const [uploadingProof, setUploadingProof] = createSignal(false);
  const [loading, setLoading] = createSignal(false);

  const isManualTransfer = () => method() === 'manual_transfer' || method() === 'bank_transfer';

  const handleCaptureProof = async (file: File) => {
    if (proofPhotos().length >= 1) {
      toast.error('Maksimal 1 Foto', 'Bukti pembayaran maksimal 1 foto.');
      return;
    }
    setUploadingProof(true);
    try {
      const uploaded = await billingService.uploadPaymentProof(file);
      setProofPhotos([uploaded]);
    } catch (err: any) {
      toast.error('Upload Gagal', err?.problem?.detail || 'Gagal mengunggah foto bukti.');
    } finally {
      setUploadingProof(false);
    }
  };

  const handleSubmit = async (e: Event) => {
    e.preventDefault();
    if (amount() <= 0) {
      toast.error('Gagal', 'Nominal pembayaran harus lebih besar dari Rp 0.');
      return;
    }
    if (amount() > remaining()) {
      toast.error('Gagal', `Nominal melebihi sisa tagihan (${formatRupiah(remaining())}).`);
      return;
    }
    if (isManualTransfer() && proofPhotos().length !== 1) {
      toast.error('Bukti Wajib', 'Metode Manual Transfer wajib menyertakan 1 foto bukti pembayaran.');
      return;
    }

    setLoading(true);
    try {
      const photo = proofPhotos()[0];
      await billingService.recordPayment({
        order_id: props.orderId,
        amount: amount(),
        payment_method: method(),
        payment_date: paymentDate(),
        reference_number: refNo() || undefined,
        proof_file_path: photo?.url,
        proof_asset_id: photo?.asset_id,
        proof_photos: proofPhotos(),
      });

      toast.success(
        'Pembayaran Dicatat',
        `Pembayaran ${formatRupiah(amount())} berhasil dicatat. Menunggu verifikasi Owner.`
      );
      props.onSuccess();
      props.onClose();
    } catch (err: any) {
      toast.error('Gagal', err.problem?.detail || 'Gagal mencatat pembayaran.');
    } finally {
      setLoading(false);
    }
  };

  return (
    <Modal
      isOpen={props.isOpen}
      onClose={props.onClose}
      title={`Catat Pembayaran #${props.orderNumber}`}
      description="Gerbang Finansial: Pembayaran DP 50% membuka rilis produksi, Pelunasan membuka pengiriman"
      maxWidth="md"
    >
      <form onSubmit={handleSubmit} class="space-y-4">
        {/* Ringkasan Saldo */}
        <div class="p-4 bg-slate-50 border border-slate-200 rounded-xl space-y-1.5 text-xs">
          <div class="flex justify-between">
            <span class="text-slate-500">Total Tagihan:</span>
            <strong class="font-mono text-slate-800">{formatRupiah(props.totalAmount)}</strong>
          </div>
          <div class="flex justify-between">
            <span class="text-slate-500">Sudah Dibayar:</span>
            <strong class="font-mono text-emerald-700">{formatRupiah(props.paidAmount)}</strong>
          </div>
          <div class="flex justify-between pt-1 border-t border-slate-200 text-sm">
            <span class="font-semibold text-slate-700">Sisa Tagihan:</span>
            <strong class="font-mono text-rose-700">{formatRupiah(remaining())}</strong>
          </div>
        </div>

        {/* Quick Buttons */}
        <div class="flex gap-2">
          {props.paidAmount === 0 && (
            <Button
              type="button"
              variant="secondary"
              size="sm"
              class="flex-1"
              onClick={() => setAmount(dpAmount())}
            >
              Bayar DP 50% ({formatRupiah(dpAmount())})
            </Button>
          )}
          <Button
            type="button"
            variant="secondary"
            size="sm"
            class="flex-1"
            onClick={() => setAmount(remaining())}
          >
            Lunasi Sisa ({formatRupiah(remaining())})
          </Button>
        </div>

        <Input
          label="Nominal Pembayaran Diterima (Rp) *"
          type="number"
          min="1"
          max={remaining()}
          value={amount()}
          onInput={(e) => setAmount(parseInt(e.currentTarget.value, 10) || 0)}
          required
        />

        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="text-sm font-medium text-slate-700 block mb-1.5">Metode Bayar *</label>
            <select
              class="w-full h-10 px-3 text-sm bg-white border border-slate-300 rounded-lg"
              value={method()}
              onChange={(e) => setMethod(e.currentTarget.value as PaymentMethod)}
            >
              <option value="manual_transfer">Manual Transfer (BCA / Mandiri)</option>
              <option value="cash">Tunai (Cash di Bengkel)</option>
              <option value="qris">QRIS</option>
            </select>
          </div>

          <Input
            label="Tanggal Transfer *"
            type="date"
            value={paymentDate()}
            onInput={(e) => setPaymentDate(e.currentTarget.value)}
            required
          />
        </div>

        <Input
          label="Nomor Referensi / Berita Transfer"
          placeholder="MBCA-TRX-98231920"
          value={refNo()}
          onInput={(e) => setRefNo(e.currentTarget.value)}
        />

        <div class="space-y-1.5">
          <label class="text-sm font-medium text-slate-700 block">
            Bukti Pembayaran {isManualTransfer() ? '* (Wajib: 1 foto, Maks: 1 foto)' : '(Opsional, Maks: 1 foto)'}
          </label>
          {proofPhotos().length === 0 ? (
            <FileCaptureInput
              label={uploadingProof() ? 'Mengunggah foto...' : 'Unggah / Ambil Foto Bukti Pembayaran'}
              onCapture={(file) => void handleCaptureProof(file)}
            />
          ) : (
            <div class="flex items-center justify-between p-2.5 rounded-xl border border-emerald-200 bg-emerald-50/60 text-xs">
              <span class="truncate font-medium text-emerald-900">{proofPhotos()[0].file_name}</span>
              <button
                type="button"
                class="text-rose-600 font-semibold hover:underline ml-2 shrink-0"
                onClick={() => setProofPhotos([])}
              >
                Hapus / Ganti
              </button>
            </div>
          )}
        </div>

        <div class="flex justify-end gap-2 pt-4 border-t border-slate-100">
          <Button variant="secondary" onClick={props.onClose} type="button">
            Batal
          </Button>
          <Button type="submit" loading={loading()}>
            Simpan Pembayaran
          </Button>
        </div>
      </form>
    </Modal>
  );
}
