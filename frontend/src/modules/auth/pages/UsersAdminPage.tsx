import { createResource, createSignal, For, Show } from 'solid-js';
import { Check, Search, Shield, UserPlus, X } from 'lucide-solid';
import { AppShell } from '@/shared/components/layout/AppShell';
import { Button } from '@/shared/components/ui/Button';
import { Input } from '@/shared/components/ui/Input';
import { Select } from '@/shared/components/ui/input/Select';
import { StatusBadge } from '@/shared/components/ui/StatusBadge';
import { AdaptiveSheetModal } from '@/shared/components/ui/modal';
import { Heading } from '@/shared/components/typography/Heading';
import { Text } from '@/shared/components/typography/Text';
import { useToast } from '@/shared/hooks/useToast';
import { iamApi } from '@/modules/auth/services/iam.api';
import type { Role, UserProfile } from '@/modules/auth/types';

export function UsersAdminPage() {
  const toast = useToast();
  const [status, setStatus] = createSignal('all');
  const [search, setSearch] = createSignal('');
  const [selected, setSelected] = createSignal<UserProfile | null>(null);
  const [selectedRoles, setSelectedRoles] = createSignal<string[]>([]);
  const [reason, setReason] = createSignal('');
  const [saving, setSaving] = createSignal(false);

  const [users, { refetch }] = createResource(
    () => ({ status: status(), search: search() }),
    (params) => iamApi.listUsers(params)
  );
  const [roles] = createResource(() => iamApi.listRoles());

  const openManage = (user: UserProfile) => {
    setSelected(user);
    setSelectedRoles(user.roles.map((r) => r.id));
    setReason('');
  };

  const close = () => setSelected(null);

  const toggleRole = (role: Role) => {
    if (role.is_owner) return;
    setSelectedRoles((prev) =>
      prev.includes(role.id) ? prev.filter((id) => id !== role.id) : [...prev, role.id]
    );
  };

  const run = async (action: () => Promise<unknown>, success: string) => {
    setSaving(true);
    try {
      await action();
      toast.success(success, '');
      close();
      void refetch();
    } catch (err: any) {
      toast.error('Gagal', err?.problem?.detail || 'Aksi gagal.');
    } finally {
      setSaving(false);
    }
  };

  const approve = () => {
    const user = selected();
    if (!user) return;
    if (selectedRoles().length === 0) {
      toast.error('Gagal', 'Pilih minimal satu role.');
      return;
    }
    void run(() => iamApi.approveUser(user.id, selectedRoles()), 'User disetujui');
  };

  const saveRoles = () => {
    const user = selected();
    if (!user) return;
    void run(() => iamApi.assignRoles(user.id, selectedRoles()), 'Role diperbarui');
  };

  const reject = () => {
    const user = selected();
    if (!user) return;
    void run(() => iamApi.rejectUser(user.id, reason()), 'User ditolak');
  };

  const toggleStatus = () => {
    const user = selected();
    if (!user) return;
    const next = user.status === 'active' ? 'suspended' : 'active';
    void run(() => iamApi.updateUserStatus(user.id, next), next === 'active' ? 'User diaktifkan' : 'User disuspend');
  };

  const statusOptions = [
    { value: 'all', label: 'Semua status' },
    { value: 'pending', label: 'Menunggu persetujuan' },
    { value: 'active', label: 'Aktif' },
    { value: 'rejected', label: 'Ditolak' },
    { value: 'suspended', label: 'Ditangguhkan' },
  ];

  return (
    <AppShell>
      <div class="max-w-6xl mx-auto space-y-6">
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div>
            <Heading level={1} class="flex items-center gap-2">
              <Shield class="w-6 h-6 text-matcha-600" />
              Manajemen User
            </Heading>
            <Text variant="muted">Setujui pendaftar SSO dan atur role akses</Text>
          </div>
          <div class="flex items-center gap-2">
            <Input
              placeholder="Cari email…"
              value={search()}
              onInput={(e) => setSearch(e.currentTarget.value)}
              class="h-10"
            />
            <Button variant="outline" size="sm" onClick={() => void refetch()} leftIcon={<Search class="w-4 h-4" />}>
              Cari
            </Button>
          </div>
        </div>

        <div class="bg-white rounded-2xl border border-slate-200 shadow-sm overflow-hidden">
          <div class="p-4 border-b border-slate-100 flex flex-wrap items-center gap-2">
            <Select
              options={statusOptions}
              value={status()}
              onChange={(e) => setStatus(e.currentTarget.value)}
              class="w-52"
            />
            <span class="text-xs text-slate-500">
              {users()?.meta.total ?? 0} user
            </span>
          </div>

          <Show when={!users.loading} fallback={<div class="h-40 animate-pulse bg-slate-50" />}>
            <div class="overflow-x-auto">
              <table class="w-full text-left text-sm">
                <thead class="bg-slate-50 border-b border-slate-200 text-xs font-semibold text-slate-600 uppercase tracking-wider">
                  <tr>
                    <th class="px-5 py-3.5">Nama & Email</th>
                    <th class="px-5 py-3.5">Role</th>
                    <th class="px-5 py-3.5">Status</th>
                    <th class="px-5 py-3.5 text-right">Aksi</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-slate-100">
                  <For each={users()?.data ?? []} fallback={
                    <tr><td colspan="4" class="px-5 py-8 text-center text-slate-500">Belum ada user.</td></tr>
                  }>
                    {(user) => (
                      <tr class="hover:bg-slate-50/80 transition-colors">
                        <td class="px-5 py-4">
                          <div class="font-semibold text-slate-900">{user.full_name || '-'}</div>
                          <div class="text-xs text-slate-500">{user.email}</div>
                        </td>
                        <td class="px-5 py-4">
                          <div class="flex flex-wrap gap-1">
                            <For each={user.roles}>
                              {(role) => (
                                <StatusBadge
                                  status={role.is_owner ? 'active' : 'archived'}
                                  label={role.name}
                                  class="text-[10px]"
                                />
                              )}
                            </For>
                            <Show when={user.roles.length === 0}>
                              <span class="text-xs text-slate-400">—</span>
                            </Show>
                          </div>
                        </td>
                        <td class="px-5 py-4">
                          <StatusBadge
                            status={user.status === 'active' ? 'active' : user.status === 'pending' ? 'pending' : 'cancelled'}
                            label={user.status}
                          />
                        </td>
                        <td class="px-5 py-4 text-right">
                          <Button size="sm" variant="outline" onClick={() => openManage(user)}>
                            {user.status === 'pending' ? 'Tinjau' : 'Kelola'}
                          </Button>
                        </td>
                      </tr>
                    )}
                  </For>
                </tbody>
              </table>
            </div>
          </Show>
        </div>
      </div>

      <AdaptiveSheetModal
        isOpen={!!selected()}
        onClose={close}
        title={selected()?.status === 'pending' ? 'Tinjau Pendaftar' : 'Kelola User'}
        size="md"
      >
        <Show when={selected()}>
          {(user) => (
            <div class="space-y-4">
              <div class="rounded-xl bg-slate-50 p-3">
                <p class="font-semibold text-slate-900">{user().full_name || '-'}</p>
                <p class="text-sm text-slate-500">{user().email}</p>
                <p class="mt-1 text-xs text-slate-400">Status: {user().status}</p>
              </div>

              <div>
                <p class="text-sm font-semibold text-slate-700 mb-2">Role</p>
                <div class="space-y-2 max-h-64 overflow-y-auto">
                  <For each={roles() ?? []}>
                    {(role) => (
                      <label class="flex items-center gap-3 p-2.5 border border-slate-200 rounded-xl cursor-pointer hover:bg-slate-50">
                        <input
                          type="checkbox"
                          checked={selectedRoles().includes(role.id)}
                          disabled={role.is_owner}
                          onChange={() => toggleRole(role)}
                          class="w-4 h-4 rounded border-slate-300"
                        />
                        <span class="text-sm font-medium text-slate-700">{role.name}</span>
                        <Show when={role.is_owner}>
                          <span class="text-[10px] text-amber-600 bg-amber-50 rounded px-1.5 py-0.5">owner</span>
                        </Show>
                      </label>
                    )}
                  </For>
                </div>
              </div>

              <Show when={user().status !== 'pending'}>
                <div>
                  <p class="text-sm font-semibold text-slate-700 mb-1.5">Alasan penolakan (jika menolak)</p>
                  <Input value={reason()} onInput={(e) => setReason(e.currentTarget.value)} placeholder="Opsional" />
                </div>
              </Show>

              <div class="flex flex-wrap justify-end gap-2 pt-4 border-t border-slate-100">
                <Show when={user().status === 'pending'}>
                  <Button variant="danger" size="sm" onClick={reject} loading={saving()} leftIcon={<X class="w-4 h-4" />}>
                    Tolak
                  </Button>
                  <Button size="sm" onClick={approve} loading={saving()} leftIcon={<Check class="w-4 h-4" />}>
                    Setujui
                  </Button>
                </Show>
                <Show when={user().status !== 'pending'}>
                  <Button variant="danger" size="sm" onClick={reject} loading={saving()} leftIcon={<X class="w-4 h-4" />}>
                    Tolak
                  </Button>
                  <Button variant="outline" size="sm" onClick={toggleStatus} loading={saving()}>
                    {user().status === 'active' ? 'Suspend' : 'Aktifkan'}
                  </Button>
                  <Button size="sm" onClick={saveRoles} loading={saving()} leftIcon={<UserPlus class="w-4 h-4" />}>
                    Simpan Role
                  </Button>
                </Show>
              </div>
            </div>
          )}
        </Show>
      </AdaptiveSheetModal>
    </AppShell>
  );
}
