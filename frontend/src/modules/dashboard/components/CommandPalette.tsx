import { createSignal, onMount, onCleanup, Show, For } from 'solid-js';
import { useNavigate } from '@solidjs/router';
import { Search, Package, Users, DollarSign, HardHat, ShieldCheck, X } from '@/shared/components/icons';

export function CommandPalette() {
  const [isOpen, setIsOpen] = createSignal(false);
  const [query, setQuery] = createSignal('');
  const navigate = useNavigate();

  const handleKeyDown = (e: KeyboardEvent) => {
    if ((e.ctrlKey || e.metaKey) && e.key === 'k') {
      e.preventDefault();
      setIsOpen((prev) => !prev);
    } else if (e.key === 'Escape' && isOpen()) {
      setIsOpen(false);
    }
  };

  onMount(() => {
    window.addEventListener('keydown', handleKeyDown);
  });

  onCleanup(() => {
    window.removeEventListener('keydown', handleKeyDown);
  });

  const commands = [
    { label: 'Buat Pesanan Baru', path: '/orders/new', icon: Package, category: 'Pesanan' },
    { label: 'Katalog Semua Pesanan', path: '/orders', icon: Package, category: 'Pesanan' },
    { label: 'Daftar Pelanggan CRM', path: '/customers', icon: Users, category: 'CRM' },
    { label: 'Buku Kas & Pembayaran', path: '/payments', icon: DollarSign, category: 'Keuangan' },
    { label: 'Lantai Pabrik (Tugas Saya)', path: '/production/my', icon: HardHat, category: 'Produksi' },
    { label: 'Antrean Pemeriksaan QC', path: '/qc', icon: ShieldCheck, category: 'Kualitas' },
  ];

  const filteredCommands = () => {
    if (!query()) return commands;
    return commands.filter((c) => c.label.toLowerCase().includes(query().toLowerCase()));
  };

  const handleSelect = (path: string) => {
    setIsOpen(false);
    setQuery('');
    navigate(path);
  };

  return (
    <Show when={isOpen()}>
      <div class="fixed inset-0 z-50 flex items-start justify-center pt-20 px-4 bg-slate-900/40 backdrop-blur-sm animate-in fade-in">
        <div class="fixed inset-0" onClick={() => setIsOpen(false)} />
        <div class="relative w-full max-w-xl bg-white rounded-2xl shadow-2xl border border-slate-200 overflow-hidden z-10">
          <div class="flex items-center px-4 py-3.5 border-b border-slate-100">
            <Search class="w-5 h-5 text-slate-400 mr-3" />
            <input
              type="text"
              placeholder="Cari menu, nomor order Base-36, customer... (Ctrl+K)"
              value={query()}
              onInput={(e) => setQuery(e.currentTarget.value)}
              class="w-full text-sm bg-transparent outline-none placeholder:text-slate-400"
              autofocus
            />
            <button onClick={() => setIsOpen(false)} class="p-1 text-slate-400 hover:text-slate-600">
              <X class="w-4 h-4" />
            </button>
          </div>

          <div class="p-2 max-h-80 overflow-y-auto">
            <For each={filteredCommands()}>
              {(cmd) => {
                const IconComponent = cmd.icon;
                return (
                  <button
                    type="button"
                    onClick={() => handleSelect(cmd.path)}
                    class="w-full flex items-center justify-between p-3 rounded-xl hover:bg-indigo-50/70 hover:text-indigo-900 text-left transition group"
                  >
                    <div class="flex items-center gap-3">
                      <div class="p-2 bg-slate-100 group-hover:bg-indigo-100 rounded-lg text-slate-600 group-hover:text-indigo-600">
                        <IconComponent class="w-4 h-4" />
                      </div>
                      <span class="text-sm font-semibold text-slate-800 group-hover:text-indigo-900">
                        {cmd.label}
                      </span>
                    </div>
                    <span class="text-xs font-medium text-slate-400 group-hover:text-indigo-500">
                      {cmd.category}
                    </span>
                  </button>
                );
              }}
            </For>
          </div>
        </div>
      </div>
    </Show>
  );
}
