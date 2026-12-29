import { createResource, createSignal, For, Show } from 'solid-js';
import { ListTree, Plus, Trash2 } from 'lucide-solid';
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
import type { Menu, MenuAction, MenuSection, Permission } from '@/modules/auth/types';
import { problemMessage } from '@/shared/APIs/types';

interface SectionForm {
  id?: string;
  key: string;
  title: string;
  sort_order: number;
  is_active: boolean;
}

interface MenuForm {
  id?: string;
  section_id: string;
  key: string;
  label: string;
  mobile_label: string;
  href: string;
  icon: string;
  sort_order: number;
  is_active: boolean;
  permission_id: string;
}

interface ActionForm {
  id?: string;
  key: string;
  label: string;
  sort_order: number;
  permission_id: string;
}

export function MenuManagementPage() {
  const toast = useToast();
  const [sections, { refetch: refetchSections }] = createResource(() => iamApi.listSections());
  const [menus, { refetch: refetchMenus }] = createResource(() => iamApi.listMenus());
  const [permissions] = createResource(() => iamApi.listPermissions());

  const [sectionForm, setSectionForm] = createSignal<SectionForm | null>(null);
  const [menuForm, setMenuForm] = createSignal<MenuForm | null>(null);
  const [actionMenu, setActionMenu] = createSignal<Menu | null>(null);
  const [actionForm, setActionForm] = createSignal<ActionForm | null>(null);
  const [saving, setSaving] = createSignal(false);

  const menuPermissions = () => (permissions() ?? []).filter((p) => p.kind === 'menu');
  const actionPermissions = () => (permissions() ?? []).filter((p) => p.kind === 'action');

  const permissionOptions = (list: Permission[], emptyLabel: string) => [
    { value: '', label: emptyLabel },
    ...list.map((p) => ({ value: p.id, label: `${p.name} (${p.code})` })),
  ];

  const run = async (task: () => Promise<unknown>, message: string) => {
    setSaving(true);
    try {
      await task();
      toast.success(message, '');
      return true;
    } catch (err) {
      toast.error('Gagal', problemMessage(err, 'Aksi gagal.'));
      return false;
    } finally {
      setSaving(false);
    }
  };

  const saveSection = async () => {
    const data = sectionForm();
    if (!data) return;
    const ok = await run(
      () =>
        data.id
          ? iamApi.updateSection(data.id, {
              key: data.key,
              title: data.title,
              sort_order: data.sort_order,
              is_active: data.is_active,
            })
          : iamApi.createSection({
              key: data.key,
              title: data.title,
              sort_order: data.sort_order,
              is_active: data.is_active,
            }),
      data.id ? 'Bagian diperbarui' : 'Bagian dibuat'
    );
    if (ok) {
      setSectionForm(null);
      void refetchSections();
    }
  };

  const saveMenu = async () => {
    const data = menuForm();
    if (!data) return;
    const payload = {
      section_id: data.section_id,
      key: data.key,
      label: data.label,
      mobile_label: data.mobile_label,
      href: data.href,
      icon: data.icon,
      sort_order: data.sort_order,
      is_active: data.is_active,
      permission_id: data.permission_id || undefined,
    };
    const ok = await run(
      () => (data.id ? iamApi.updateMenu(data.id, payload) : iamApi.createMenu(payload)),
      data.id ? 'Menu diperbarui' : 'Menu dibuat'
    );
    if (ok) {
      setMenuForm(null);
      void refetchMenus();
    }
  };

  const saveAction = async () => {
    const menu = actionMenu();
    const data = actionForm();
    if (!menu || !data || !data.permission_id) return;
    const payload = {
      key: data.key,
      label: data.label,
      sort_order: data.sort_order,
      permission_id: data.permission_id,
    };
    const ok = await run(
      () => (data.id ? iamApi.updateAction(menu.id, data.id, payload) : iamApi.createAction(menu.id, payload)),
      data.id ? 'Aksi diperbarui' : 'Aksi dibuat'
    );
    if (ok) {
      setActionForm(null);
      void refetchMenus();
      const refreshed = (await iamApi.listMenus()).find((m) => m.id === menu.id) ?? null;
      setActionMenu(refreshed);
    }
  };

  const removeSection = async (section: MenuSection) => {
    if (!window.confirm(`Hapus section ${section.title || section.key}?`)) return;
    if (await run(() => iamApi.deleteSection(section.id), 'Bagian dihapus')) void refetchSections();
  };

  const removeMenu = async (menu: Menu) => {
    if (!window.confirm(`Hapus menu ${menu.label}?`)) return;
    if (await run(() => iamApi.deleteMenu(menu.id), 'Menu dihapus')) void refetchMenus();
  };

  const removeAction = async (action: MenuAction) => {
    const menu = actionMenu();
    if (!menu) return;
    if (await run(() => iamApi.deleteAction(menu.id, action.id), 'Aksi dihapus')) {
      void refetchMenus();
      const refreshed = (await iamApi.listMenus()).find((m) => m.id === menu.id) ?? null;
      setActionMenu(refreshed);
    }
  };

  const openCreateSection = () => setSectionForm({ key: '', title: '', sort_order: 0, is_active: true });

  const openCreateMenu = () => {
    const first = sections()?.[0];
    if (!first) {
      toast.error('Gagal', 'Buat bagian terlebih dahulu.');
      return;
    }
    setMenuForm({
      section_id: first.id,
      key: '',
      label: '',
      mobile_label: '',
      href: '/',
      icon: 'circle',
      sort_order: 0,
      is_active: true,
      permission_id: '',
    });
  };

  return (
    <AppShell>
      <div class="w-full space-y-6">
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
          <div>
            <Heading level={1} class="flex items-center gap-2">
              <ListTree class="w-6 h-6 text-matcha-600" />
              Kelola Menu
            </Heading>
            <Text variant="muted">Atur urutan dan tampilan menu di sidebar.</Text>
          </div>
          <div class="flex gap-2">
            <Button variant="outline" onClick={openCreateSection} leftIcon={<Plus class="w-4 h-4" />}>
              Bagian
            </Button>
            <Button onClick={openCreateMenu} leftIcon={<Plus class="w-4 h-4" />}>
              Menu
            </Button>
          </div>
        </div>

        <div class="grid grid-cols-1 lg:grid-cols-4 gap-4">
          <div class="bg-white rounded-2xl border border-slate-200 shadow-sm p-4 space-y-2">
            <p class="text-xs font-semibold uppercase tracking-wider text-slate-500">Bagian</p>
            <For each={sections() ?? []}>
              {(section) => (
                <div class="rounded-xl border border-slate-200 p-2.5 flex items-start justify-between gap-2">
                  <div class="min-w-0">
                    <p class="text-sm font-semibold text-slate-800 truncate">{section.title || section.key}</p>
                    <p class="text-[10px] font-mono text-slate-400">
                      {section.key} · #{section.sort_order}
                    </p>
                  </div>
                  <div class="flex flex-col gap-1 shrink-0">
                    <Button
                      size="sm"
                      variant="ghost"
                      onClick={() =>
                        setSectionForm({
                          id: section.id,
                          key: section.key,
                          title: section.title,
                          sort_order: section.sort_order,
                          is_active: section.is_active,
                        })
                      }
                    >
                      Ubah
                    </Button>
                    <Button size="sm" variant="ghost" onClick={() => void removeSection(section)}>
                      <Trash2 class="w-3.5 h-3.5" />
                    </Button>
                  </div>
                </div>
              )}
            </For>
          </div>

          <div class="lg:col-span-3 bg-white rounded-2xl border border-slate-200 shadow-sm p-4">
            <p class="text-xs font-semibold uppercase tracking-wider text-slate-500 mb-3">Menu</p>
            <div class="space-y-2">
              <For each={menus() ?? []} fallback={<p class="text-sm text-slate-500">Belum ada menu.</p>}>
                {(menu) => (
                  <div class="rounded-xl border border-slate-200 p-3">
                    <div class="flex flex-wrap items-center justify-between gap-2">
                      <div class="min-w-0">
                        <p class="text-sm font-semibold text-slate-800">
                          {menu.label}
                          <Show when={!menu.is_active}>
                            <StatusBadge status="archived" label="nonaktif" class="ml-2 text-[10px]" />
                          </Show>
                        </p>
                        <p class="text-[11px] font-mono text-slate-400">
                          {menu.key} → {menu.href}
                        </p>
                        <p class="text-[10px] text-slate-400">{menu.actions.length} aksi</p>
                      </div>
                      <div class="flex items-center gap-1.5">
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={() => {
                            setActionMenu(menu);
                            setActionForm(null);
                          }}
                        >
                          Action
                        </Button>
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={() =>
                            setMenuForm({
                              id: menu.id,
                              section_id: menu.section_id,
                              key: menu.key,
                              label: menu.label,
                              mobile_label: menu.mobile_label ?? '',
                              href: menu.href,
                              icon: menu.icon ?? '',
                              sort_order: menu.sort_order,
                              is_active: menu.is_active,
                              permission_id: menu.permission_id ?? '',
                            })
                          }
                        >
                          Ubah
                        </Button>
                        <Button size="sm" variant="ghost" onClick={() => void removeMenu(menu)}>
                          <Trash2 class="w-3.5 h-3.5" />
                        </Button>
                      </div>
                    </div>
                  </div>
                )}
              </For>
            </div>
          </div>
        </div>
      </div>

      {/* Section modal */}
      <AdaptiveSheetModal isOpen={!!sectionForm()} onClose={() => setSectionForm(null)} title="Bagian" size="sm">
        <Show when={sectionForm()}>
          {(data) => (
            <div class="space-y-3">
              <Input
                label="Kode"
                value={data().key}
                onInput={(e) => setSectionForm({ ...data(), key: e.currentTarget.value })}
              />
              <Input
                label="Judul"
                value={data().title}
                onInput={(e) => setSectionForm({ ...data(), title: e.currentTarget.value })}
              />
              <Input
                label="Urutan"
                type="number"
                value={data().sort_order}
                onInput={(e) => setSectionForm({ ...data(), sort_order: Number(e.currentTarget.value) })}
              />
              <label class="flex items-center gap-2 text-sm text-slate-700">
                <input
                  type="checkbox"
                  checked={data().is_active}
                  onChange={(e) => setSectionForm({ ...data(), is_active: e.currentTarget.checked })}
                />
                Aktif
              </label>
              <div class="flex justify-end pt-3 border-t border-slate-100">
                <Button onClick={saveSection} loading={saving()}>
                  Simpan
                </Button>
              </div>
            </div>
          )}
        </Show>
      </AdaptiveSheetModal>

      {/* Menu modal */}
      <AdaptiveSheetModal isOpen={!!menuForm()} onClose={() => setMenuForm(null)} title="Menu" size="md">
        <Show when={menuForm()}>
          {(data) => (
            <div class="space-y-3">
              <Select
                label="Bagian"
                options={(sections() ?? []).map((s) => ({ value: s.id, label: s.title || s.key }))}
                value={data().section_id}
                onChange={(e) => setMenuForm({ ...data(), section_id: e.currentTarget.value })}
              />
              <div class="grid grid-cols-2 gap-3">
                <Input
                  label="Kode"
                  value={data().key}
                  onInput={(e) => setMenuForm({ ...data(), key: e.currentTarget.value })}
                />
                <Input
                  label="Nama Tampilan"
                  value={data().label}
                  onInput={(e) => setMenuForm({ ...data(), label: e.currentTarget.value })}
                />
                <Input
                  label="Nama di Ponsel"
                  value={data().mobile_label}
                  onInput={(e) => setMenuForm({ ...data(), mobile_label: e.currentTarget.value })}
                />
                <Input
                  label="Alamat Halaman"
                  value={data().href}
                  onInput={(e) => setMenuForm({ ...data(), href: e.currentTarget.value })}
                />
                <Input
                  label="Ikon"
                  value={data().icon}
                  onInput={(e) => setMenuForm({ ...data(), icon: e.currentTarget.value })}
                />
                <Input
                  label="Urutan"
                  type="number"
                  value={data().sort_order}
                  onInput={(e) => setMenuForm({ ...data(), sort_order: Number(e.currentTarget.value) })}
                />
              </div>
              <Select
                label="Izin Akses"
                options={permissionOptions(menuPermissions(), '— semua pengguna —')}
                value={data().permission_id}
                onChange={(e) => setMenuForm({ ...data(), permission_id: e.currentTarget.value })}
              />
              <label class="flex items-center gap-2 text-sm text-slate-700">
                <input
                  type="checkbox"
                  checked={data().is_active}
                  onChange={(e) => setMenuForm({ ...data(), is_active: e.currentTarget.checked })}
                />
                Aktif
              </label>
              <div class="flex justify-end pt-3 border-t border-slate-100">
                <Button onClick={saveMenu} loading={saving()}>
                  Simpan
                </Button>
              </div>
            </div>
          )}
        </Show>
      </AdaptiveSheetModal>

      {/* Actions modal */}
      <AdaptiveSheetModal
        isOpen={!!actionMenu()}
        onClose={() => {
          setActionMenu(null);
          setActionForm(null);
        }}
        title={`Aksi — ${actionMenu()?.label ?? ''}`}
        size="md"
      >
        <div class="space-y-3">
          <For each={actionMenu()?.actions ?? []} fallback={<p class="text-sm text-slate-500">Belum ada aksi.</p>}>
            {(action) => (
              <div class="rounded-xl border border-slate-200 p-2.5 flex items-center justify-between gap-2">
                <div>
                  <p class="text-sm font-medium text-slate-700">{action.label}</p>
                  <p class="text-[10px] font-mono text-slate-400">
                    {action.key} · {action.permission}
                  </p>
                </div>
                <div class="flex gap-1">
                  <Button
                    size="sm"
                    variant="ghost"
                    onClick={() =>
                      setActionForm({
                        id: action.id,
                        key: action.key,
                        label: action.label,
                        sort_order: action.sort_order,
                        permission_id: (permissions() ?? []).find((p) => p.code === action.permission)?.id ?? '',
                      })
                    }
                  >
                    Ubah
                  </Button>
                  <Button size="sm" variant="ghost" onClick={() => void removeAction(action)}>
                    <Trash2 class="w-3.5 h-3.5" />
                  </Button>
                </div>
              </div>
            )}
          </For>

          <Show when={actionForm()}>
            {(data) => (
              <div class="rounded-xl border border-matcha-200 bg-matcha-50/40 p-3 space-y-2.5">
                <div class="grid grid-cols-2 gap-2.5">
                  <Input
                    label="Kode"
                    value={data().key}
                    onInput={(e) => setActionForm({ ...data(), key: e.currentTarget.value })}
                  />
                  <Input
                    label="Nama Tampilan"
                    value={data().label}
                    onInput={(e) => setActionForm({ ...data(), label: e.currentTarget.value })}
                  />
                </div>
                <Select
                  label="Izin"
                  options={permissionOptions(actionPermissions(), '— pilih —')}
                  value={data().permission_id}
                  onChange={(e) => setActionForm({ ...data(), permission_id: e.currentTarget.value })}
                />
                <div class="flex justify-end gap-2">
                  <Button size="sm" variant="outline" onClick={() => setActionForm(null)}>
                    Batal
                  </Button>
                  <Button size="sm" onClick={saveAction} loading={saving()}>
                    Simpan
                  </Button>
                </div>
              </div>
            )}
          </Show>

          <Button
            variant="outline"
            size="sm"
            onClick={() => setActionForm({ key: '', label: '', sort_order: 0, permission_id: '' })}
            leftIcon={<Plus class="w-4 h-4" />}
          >
            Tambah Aksi
          </Button>
        </div>
      </AdaptiveSheetModal>
    </AppShell>
  );
}
