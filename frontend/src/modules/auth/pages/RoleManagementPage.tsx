import { createResource, createSignal, For, Show } from 'solid-js';
import { KeyRound, Plus, Shield, Trash2 } from 'lucide-solid';
import { AppShell } from '@/shared/components/layout/AppShell';
import { Button } from '@/shared/components/ui/Button';
import { Input } from '@/shared/components/ui/Input';
import { StatusBadge } from '@/shared/components/ui/StatusBadge';
import { AdaptiveSheetModal } from '@/shared/components/ui/modal';
import { Heading } from '@/shared/components/typography/Heading';
import { Text } from '@/shared/components/typography/Text';
import { useToast } from '@/shared/hooks/useToast';
import { iamApi } from '@/modules/auth/services/iam.api';
import type { Permission, Role } from '@/modules/auth/types';

const KIND_LABEL: Record<string, string> = {
  menu: 'Menu',
  action: 'Action',
  api: 'API',
};

interface RoleForm {
  id?: string;
  slug: string;
  name: string;
  description: string;
}

export function RoleManagementPage() {
  const toast = useToast();
  const [roles, { refetch }] = createResource(() => iamApi.listRoles());
  const [permissions] = createResource(() => iamApi.listPermissions());

  const [form, setForm] = createSignal<RoleForm | null>(null);
  const [permissionRole, setPermissionRole] = createSignal<Role | null>(null);
  const [checked, setChecked] = createSignal<string[]>([]);
  const [saving, setSaving] = createSignal(false);

  const openCreate = () => setForm({ slug: '', name: '', description: '' });
  const openEdit = (role: Role) =>
    setForm({ id: role.id, slug: role.slug, name: role.name, description: role.description ?? '' });

  const openPermissions = (role: Role) => {
    setPermissionRole(role);
    setChecked(role.permissions.map((p) => p.id));
  };

  const toggle = (permission: Permission) => {
    setChecked((prev) =>
      prev.includes(permission.id) ? prev.filter((id) => id !== permission.id) : [...prev, permission.id]
    );
  };

  const saveRole = async () => {
    const data = form();
    if (!data) return;
    setSaving(true);
    try {
      if (data.id) {
        await iamApi.updateRole(data.id, { name: data.name, description: data.description });
        toast.success('Role diperbarui', '');
      } else {
        await iamApi.createRole({ slug: data.slug, name: data.name, description: data.description });
        toast.success('Role dibuat', '');
      }
      setForm(null);
      void refetch();
    } catch (err: any) {
      toast.error('Gagal', err?.problem?.detail || 'Gagal menyimpan role.');
    } finally {
      setSaving(false);
    }
  };

  const savePermissions = async () => {
    const role = permissionRole();
    if (!role) return;
    setSaving(true);
    try {
      await iamApi.setRolePermissions(role.id, checked());
      toast.success('Permission role diperbarui', '');
      setPermissionRole(null);
      void refetch();
    } catch (err: any) {
      toast.error('Gagal', err?.problem?.detail || 'Gagal menyimpan permission.');
    } finally {
      setSaving(false);
    }
  };

  const removeRole = async (role: Role) => {
    if (!window.confirm(`Hapus role ${role.name}?`)) return;
    try {
      await iamApi.deleteRole(role.id);
      toast.success('Role dihapus', '');
      void refetch();
    } catch (err: any) {
      toast.error('Gagal', err?.problem?.detail || 'Role tidak bisa dihapus.');
    }
  };

  const grouped = () => {
    const list = permissions() ?? [];
    return ['menu', 'action', 'api'].map((kind) => ({
      kind,
      items: list.filter((p) => p.kind === kind),
    }));
  };

  return (
    <AppShell>
      <div class="max-w-6xl mx-auto space-y-6">
        <div class="flex items-center justify-between gap-4">
          <div>
            <Heading level={1} class="flex items-center gap-2">
              <Shield class="w-6 h-6 text-matcha-600" />
              Manajemen Role
            </Heading>
            <Text variant="muted">Role dan permission disimpan di database, bukan di kode</Text>
          </div>
          <Button onClick={openCreate} leftIcon={<Plus class="w-4 h-4" />}>Role Baru</Button>
        </div>

        <div class="bg-white rounded-2xl border border-slate-200 shadow-sm overflow-hidden">
          <Show when={!roles.loading} fallback={<div class="h-40 animate-pulse bg-slate-50" />}>
            <div class="overflow-x-auto">
              <table class="w-full text-left text-sm">
                <thead class="bg-slate-50 border-b border-slate-200 text-xs font-semibold text-slate-600 uppercase tracking-wider">
                  <tr>
                    <th class="px-5 py-3.5">Role</th>
                    <th class="px-5 py-3.5">Slug</th>
                    <th class="px-5 py-3.5">Permission</th>
                    <th class="px-5 py-3.5 text-right">Aksi</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-slate-100">
                  <For each={roles() ?? []}>
                    {(role) => (
                      <tr class="hover:bg-slate-50/80">
                        <td class="px-5 py-4">
                          <div class="font-semibold text-slate-900 flex items-center gap-2">
                            {role.name}
                            <Show when={role.is_owner}>
                              <StatusBadge status="active" label="owner" class="text-[10px]" />
                            </Show>
                            <Show when={role.is_system && !role.is_owner}>
                              <StatusBadge status="archived" label="system" class="text-[10px]" />
                            </Show>
                          </div>
                          <div class="text-xs text-slate-500">{role.description || '—'}</div>
                        </td>
                        <td class="px-5 py-4 font-mono text-xs text-slate-600">{role.slug}</td>
                        <td class="px-5 py-4">
                          <span class="text-xs text-slate-600">
                            {role.is_owner ? 'Semua (wildcard)' : `${role.permissions.length} permission`}
                          </span>
                        </td>
                        <td class="px-5 py-4">
                          <div class="flex items-center justify-end gap-1.5">
                            <Button size="sm" variant="outline" onClick={() => openEdit(role)}>Ubah</Button>
                            <Button
                              size="sm"
                              variant="outline"
                              disabled={role.is_owner}
                              onClick={() => openPermissions(role)}
                              leftIcon={<KeyRound class="w-3.5 h-3.5" />}
                            >
                              Permission
                            </Button>
                            <Button
                              size="sm"
                              variant="danger"
                              disabled={role.is_owner || role.is_system}
                              onClick={() => void removeRole(role)}
                              leftIcon={<Trash2 class="w-3.5 h-3.5" />}
                            >
                              Hapus
                            </Button>
                          </div>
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
        isOpen={!!form()}
        onClose={() => setForm(null)}
        title={form()?.id ? 'Ubah Role' : 'Role Baru'}
        size="sm"
      >
        <Show when={form()}>
          {(data) => (
            <div class="space-y-3">
              <Show when={!data().id}>
                <Input
                  label="Slug"
                  placeholder="kasir"
                  value={data().slug}
                  onInput={(e) => setForm({ ...data(), slug: e.currentTarget.value })}
                />
              </Show>
              <Input
                label="Nama"
                value={data().name}
                onInput={(e) => setForm({ ...data(), name: e.currentTarget.value })}
              />
              <Input
                label="Deskripsi"
                value={data().description}
                onInput={(e) => setForm({ ...data(), description: e.currentTarget.value })}
              />
              <div class="flex justify-end pt-3 border-t border-slate-100">
                <Button onClick={saveRole} loading={saving()}>Simpan</Button>
              </div>
            </div>
          )}
        </Show>
      </AdaptiveSheetModal>

      <AdaptiveSheetModal
        isOpen={!!permissionRole()}
        onClose={() => setPermissionRole(null)}
        title={`Permission — ${permissionRole()?.name ?? ''}`}
        size="lg"
      >
        <div class="space-y-4">
          <For each={grouped()}>
            {(group) => (
              <div>
                <p class="text-xs font-semibold uppercase tracking-wider text-slate-500 mb-2">
                  {KIND_LABEL[group.kind]} ({group.items.length})
                </p>
                <div class="grid grid-cols-1 sm:grid-cols-2 gap-1.5">
                  <For each={group.items}>
                    {(permission) => (
                      <label class="flex items-start gap-2 p-2 rounded-lg border border-slate-200 hover:bg-slate-50 cursor-pointer">
                        <input
                          type="checkbox"
                          checked={checked().includes(permission.id)}
                          onChange={() => toggle(permission)}
                          class="mt-0.5 w-4 h-4 rounded border-slate-300"
                        />
                        <span class="min-w-0">
                          <span class="block text-xs font-medium text-slate-700">{permission.name}</span>
                          <span class="block text-[10px] font-mono text-slate-400">{permission.code}</span>
                        </span>
                      </label>
                    )}
                  </For>
                </div>
              </div>
            )}
          </For>
          <div class="flex justify-end gap-2 pt-3 border-t border-slate-100">
            <Button variant="outline" onClick={() => setPermissionRole(null)}>Batal</Button>
            <Button onClick={savePermissions} loading={saving()}>Simpan Permission</Button>
          </div>
        </div>
      </AdaptiveSheetModal>
    </AppShell>
  );
}
