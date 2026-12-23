import { useAuth } from '@/shared/hooks/useAuth';
import { Button } from '@/shared/components/ui/Button';
import { Search, Bell, User } from '@/shared/components/icons';

export function DesktopHeader() {
  const { user, logout } = useAuth();

  return (
    <header class="h-16 bg-white border-b border-slate-200 flex items-center justify-between px-6 sticky top-0 z-30 shadow-xs">
      {/* Search trigger Ctrl+K */}
      <button
        type="button"
        onClick={() => {
          window.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', ctrlKey: true }));
        }}
        class="flex items-center gap-2 px-3 py-1.5 bg-slate-100 hover:bg-slate-200/80 rounded-xl text-slate-400 hover:text-slate-600 text-sm transition"
      >
        <Search class="w-4 h-4" />
        <span class="text-xs font-medium">Cari pesanan, perintah kerja, pelanggan...</span>
        <kbd class="px-1.5 py-0.5 text-[10px] bg-white border border-slate-300 rounded font-mono font-semibold text-slate-500 shadow-xs">
          Ctrl+K
        </kbd>
      </button>

      {/* Right User Bar */}
      <div class="flex items-center gap-4">
        <a href="/profile" class="flex items-center gap-2.5 hover:bg-slate-50 p-1.5 rounded-xl transition">
          <div class="w-8 h-8 rounded-full bg-indigo-100 text-indigo-700 font-bold flex items-center justify-center text-xs">
            {user()?.full_name?.charAt(0) || 'U'}
          </div>
          <div class="hidden sm:block text-left text-xs">
            <div class="font-semibold text-slate-800">{user()?.full_name}</div>
            <div class="text-[10px] text-slate-400 uppercase font-mono">
              {user()?.roles?.[0]?.name || 'Pengguna'}
            </div>
          </div>
        </a>

        <Button variant="ghost" size="sm" onClick={() => logout()}>
          Keluar
        </Button>
      </div>
    </header>
  );
}
