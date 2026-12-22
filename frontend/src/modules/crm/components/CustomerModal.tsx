import { createSignal } from 'solid-js';
import { Modal } from '@/shared/components/ui/Modal';
import { Button } from '@/shared/components/ui/Button';
import { Input } from '@/shared/components/ui/Input';
import { useToast } from '@/shared/hooks/useToast';
import { customerService } from '../services/customer.service';

interface CustomerModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSuccess: (newCustomerId?: string) => void;
}

export function CustomerModal(props: CustomerModalProps) {
  const toast = useToast();
  const [name, setName] = createSignal('');
  const [phone, setPhone] = createSignal('');
  const [email, setEmail] = createSignal('');
  const [address, setAddress] = createSignal('');
  const [notes, setNotes] = createSignal('');
  const [loading, setLoading] = createSignal(false);

  const handleSubmit = async (e: Event) => {
    e.preventDefault();
    if (!name() || !phone()) {
      toast.error('Gagal', 'Nama dan No. WhatsApp wajib diisi.');
      return;
    }

    setLoading(true);
    try {
      const res = await customerService.createCustomer({
        name: name(),
        phone: phone(),
        email: email() || undefined,
        address: address() || undefined,
        notes: notes() || undefined,
      });

      toast.success('Berhasil', `Pelanggan "${name()}" berhasil ditambahkan.`);
      props.onSuccess(res.id);
      props.onClose();
      // Reset form
      setName('');
      setPhone('');
      setEmail('');
      setAddress('');
      setNotes('');
    } catch (err: any) {
      toast.error('Gagal', err.problem?.detail || 'Gagal menyimpan pelanggan.');
    } finally {
      setLoading(false);
    }
  };

  return (
    <Modal
      isOpen={props.isOpen}
      onClose={props.onClose}
      title="Tambah Pelanggan Baru"
      description="Data nomor telepon dan alamat dilindungi enkripsi AES-256 (UU PDP)"
      maxWidth="lg"
    >
      <form onSubmit={handleSubmit} class="space-y-4">
        <Input
          label="Nama Pelanggan / Perusahaan / Komunitas *"
          placeholder="CV Maju Garment atau SMA Negeri 1"
          value={name()}
          onInput={(e) => setName(e.currentTarget.value)}
          required
        />

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <Input
            label="Nomor WhatsApp / HP *"
            placeholder="081234567890"
            value={phone()}
            onInput={(e) => setPhone(e.currentTarget.value)}
            required
            helperText="Digunakan untuk blind-index pencarian instan"
          />
          <Input
            label="Email (Opsional)"
            type="email"
            placeholder="customer@domain.com"
            value={email()}
            onInput={(e) => setEmail(e.currentTarget.value)}
          />
        </div>

        <div>
          <label class="text-sm font-medium text-slate-700 block mb-1.5">
            Alamat Pengiriman Lengkap
          </label>
          <textarea
            class="w-full h-20 px-3 py-2 text-sm bg-white border border-slate-300 rounded-lg placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-indigo-100 focus:border-indigo-600 transition"
            placeholder="Jl. Sukajadi No. 123, Bandung, Jawa Barat (Kode Pos 40162)"
            value={address()}
            onInput={(e) => setAddress(e.currentTarget.value)}
          />
        </div>

        <Input
          label="Catatan Khusus (Opsional)"
          placeholder="Pelanggan langganan, minta resi dikirim ke admin purchasing"
          value={notes()}
          onInput={(e) => setNotes(e.currentTarget.value)}
        />

        <div class="flex justify-end gap-2 pt-4 border-t border-slate-100">
          <Button variant="secondary" onClick={props.onClose} type="button">
            Batal
          </Button>
          <Button type="submit" loading={loading()}>
            Simpan Pelanggan
          </Button>
        </div>
      </form>
    </Modal>
  );
}
