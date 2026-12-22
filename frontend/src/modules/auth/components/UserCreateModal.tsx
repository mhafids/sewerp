import { createSignal, For } from 'solid-js';
import { Modal } from '@/shared/components/ui/Modal';
import { Button } from '@/shared/components/ui/Button';
import { Input } from '@/shared/components/ui/Input';
import { useToast } from '@/shared/hooks/useToast';
import { authService } from '../services/auth.service';
import { UserRole } from '../stores/session.store';

interface UserCreateModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSuccess: () => void;
}

export function UserCreateModal(props: UserCreateModalProps) {
  const toast = useToast();
  const [username, setUsername] = createSignal('');
  const [password, setPassword] = createSignal('');
  const [fullName, setFullName] = createSignal('');
  const [email, setEmail] = createSignal('');
  const [phone, setPhone] = createSignal('');
  const [selectedRoles, setSelectedRoles] = createSignal<UserRole[]>(['production_staff']);
  const [loading, setLoading] = createSignal(false);

  const availableRoles: { id: UserRole; label: string }[] = [
    { id: 'admin', label: 'Admin Operasional' },
    { id: 'production_staff', label: 'Operator Produksi' },
    { id: 'qc_staff', label: 'Inspektur QC' },
  ];

  const toggleRole = (role: UserRole) => {
    if (selectedRoles().includes(role)) {
      if (selectedRoles().length > 1) {
        setSelectedRoles(selectedRoles().filter((r) => r !== role));
      }
    } else {
      setSelectedRoles([...selectedRoles(), role]);
    }
  };

  const handleSubmit = async (e: Event) => {
    e.preventDefault();
    if (!username() || !password() || !fullName() || !email()) {
      toast.error('Gagal', 'Mohon lengkapi seluruh field wajib.');
      return;
    }

    setLoading(true);
    try {
      await authService.createUser({
        username: username(),
        password: password(),
        full_name: fullName(),
        email: email(),
        phone: phone() || undefined,
        role_ids: selectedRoles(),
      });
      toast.success('Berhasil', 'Akun staf baru berhasil dibuat.');
      props.onSuccess();
      props.onClose();
    } catch (err: any) {
      toast.error('Gagal', err.problem?.detail || 'Gagal membuat user.');
    } finally {
      setLoading(false);
    }
  };

  return (
    <Modal
      isOpen={props.isOpen}
      onClose={props.onClose}
      title="Tambah Akun Staf Baru"
      description="Buat akun login untuk staf admin, operator lantai, atau QC"
      maxWidth="md"
    >
      <form onSubmit={handleSubmit} class="space-y-4">
        <Input
          label="Nama Lengkap *"
          placeholder="Budi Santoso"
          value={fullName()}
          onInput={(e) => setFullName(e.currentTarget.value)}
          required
        />

        <div class="grid grid-cols-2 gap-3">
          <Input
            label="Username *"
            placeholder="budi_jahit"
            value={username()}
            onInput={(e) => setUsername(e.currentTarget.value)}
            required
          />
          <Input
            label="Password Awal *"
            type="password"
            placeholder="Min 8 karakter"
            value={password()}
            onInput={(e) => setPassword(e.currentTarget.value)}
            required
          />
        </div>

        <div class="grid grid-cols-2 gap-3">
          <Input
            label="Email *"
            type="email"
            placeholder="budi@sewerp.app"
            value={email()}
            onInput={(e) => setEmail(e.currentTarget.value)}
            required
          />
          <Input
            label="No. Telepon / WhatsApp"
            placeholder="0812-3456-7890"
            value={phone()}
            onInput={(e) => setPhone(e.currentTarget.value)}
          />
        </div>

        <div>
          <label class="text-xs font-semibold text-slate-700 block mb-1.5">
            Peran Pengguna (Multi-Role Support) *
          </label>
          <div class="space-y-2">
            <For each={availableRoles}>
              {(r) => (
                <label class="flex items-center gap-3 p-3 border border-slate-200 rounded-xl cursor-pointer hover:bg-slate-50 transition">
                  <input
                    type="checkbox"
                    checked={selectedRoles().includes(r.id)}
                    onChange={() => toggleRole(r.id)}
                    class="w-4 h-4 text-indigo-600 rounded border-slate-300 focus:ring-indigo-500"
                  />
                  <span class="text-sm font-medium text-slate-700">{r.label}</span>
                </label>
              )}
            </For>
          </div>
        </div>

        <div class="flex justify-end gap-2 pt-4 border-t border-slate-100">
          <Button variant="secondary" onClick={props.onClose} type="button">
            Batal
          </Button>
          <Button type="submit" loading={loading()}>
            Simpan Akun
          </Button>
        </div>
      </form>
    </Modal>
  );
}
