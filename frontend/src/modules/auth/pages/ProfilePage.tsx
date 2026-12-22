import { For, Show } from 'solid-js';
import { LogOut, ShieldCheck } from 'lucide-solid';
import { useAuth } from '@/shared/hooks/useAuth';
import { Button } from '@/shared/components/ui/Button';
import { StatusBadge } from '@/shared/components/ui/StatusBadge';
import { Heading } from '@/shared/components/typography/Heading';
import { Text } from '@/shared/components/typography/Text';
import { AppShell } from '@/shared/components/layout/AppShell';

export function ProfilePage() {
  const auth = useAuth();

  const logout = async () => {
    await auth.logout();
    window.location.href = '/login';
  };

  return (
    <AppShell>
      <div class="max-w-4xl mx-auto space-y-6">
        <div>
          <Heading level={1}>Profil Pengguna</Heading>
          <Text variant="muted">Identitas akun Google SSO dan hak akses Anda</Text>
        </div>

        <div class="bg-white p-6 rounded-2xl border border-slate-200/90 shadow-sm space-y-4">
          <h2 class="text-base font-semibold text-slate-900 border-b border-slate-100 pb-3">
            Informasi Akun
          </h2>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="text-xs font-medium text-slate-400">Nama Lengkap</label>
              <p class="text-base font-semibold text-slate-800">{auth.user()?.full_name}</p>
            </div>
            <div>
              <label class="text-xs font-medium text-slate-400">Email</label>
              <p class="text-sm font-medium text-slate-800">{auth.user()?.email}</p>
            </div>
            <div>
              <label class="text-xs font-medium text-slate-400 block mb-1">Status</label>
              <StatusBadge
                status={auth.user()?.status === 'active' ? 'active' : 'cancelled'}
                label={auth.user()?.status ?? '-'}
              />
            </div>
            <div>
              <label class="text-xs font-medium text-slate-400 block mb-1">Owner</label>
              <StatusBadge
                status={auth.isOwner() ? 'active' : 'archived'}
                label={auth.isOwner() ? 'Ya (akses penuh)' : 'Tidak'}
              />
            </div>
          </div>

          <div>
            <label class="text-xs font-medium text-slate-400 block mb-1.5">Role</label>
            <div class="flex flex-wrap gap-1.5">
              <For each={auth.user()?.roles ?? []}>
                {(role) => <StatusBadge status="active" label={role.name} />}
              </For>
            </div>
          </div>

          <Show when={!auth.isOwner()}>
            <div>
              <label class="text-xs font-medium text-slate-400 block mb-1.5">
                Permission ({auth.user()?.permissions.length ?? 0})
              </label>
              <div class="flex flex-wrap gap-1.5 max-h-48 overflow-y-auto">
                <For each={auth.user()?.permissions ?? []}>
                  {(code) => (
                    <span class="text-[11px] font-mono bg-slate-100 text-slate-600 rounded px-1.5 py-0.5">
                      {code}
                    </span>
                  )}
                </For>
              </div>
            </div>
          </Show>

          <div class="pt-4 border-t border-slate-100 flex items-center justify-between gap-3">
            <p class="text-xs text-slate-500 flex items-center gap-1.5">
              <ShieldCheck class="w-4 h-4" />
              Autentikasi dikelola Google SSO. Tidak ada password lokal.
            </p>
            <Button variant="danger" size="sm" onClick={logout} leftIcon={<LogOut class="w-4 h-4" />}>
              Keluar
            </Button>
          </div>
        </div>
      </div>
    </AppShell>
  );
}
