import { For } from 'solid-js';
import { useAuth } from '@/shared/hooks/useAuth';
import {
  LayoutDashboard,
  Package,
  Building2,
  HardHat,
  ShieldCheck,
  DollarSign,
  CreditCard,
  Truck,
  Users,
} from '@/shared/components/icons';

export function SidebarNav() {
  const { isOwner } = useAuth();

  const links = [
    { label: 'Dashboard', path: '/', icon: LayoutDashboard },
    { label: 'Pesanan', path: '/orders', icon: Package },
    { label: 'Pelanggan', path: '/customers', icon: Building2 },
    { label: 'Produksi', path: '/production', icon: HardHat },
    { label: 'Cek Kualitas', path: '/qc', icon: ShieldCheck },
    { label: 'Keuangan', path: '/payments', icon: DollarSign },
    { label: 'Pembayaran Online', path: '/payment-gateways', icon: CreditCard },
    { label: 'Pengiriman', path: '/shipments', icon: Truck },
  ];

  return (
    <aside class="w-64 bg-slate-900 text-slate-300 flex flex-col h-screen sticky top-0 border-r border-slate-800 select-none">
      {/* Brand */}
      <div class="h-16 flex items-center gap-2.5 px-6 border-b border-slate-800/80">
        <div class="w-8 h-8 rounded-xl bg-indigo-600 text-white font-black flex items-center justify-center text-sm shadow">
          S
        </div>
        <span class="text-lg font-bold tracking-tight text-white">SewERP</span>
      </div>

      {/* Nav list */}
      <nav class="flex-1 p-3 space-y-1 overflow-y-auto">
        <For each={links}>
          {(link) => {
            const Icon = link.icon;
            const isActive = () => window.location.pathname.startsWith(link.path);
            return (
              <a
                href={link.path}
                class={`flex items-center gap-3 px-3.5 py-2.5 rounded-xl text-sm font-medium transition ${
                  isActive()
                    ? 'bg-indigo-600 text-white shadow-sm'
                    : 'text-slate-400 hover:text-white hover:bg-slate-800/60'
                }`}
              >
                <Icon class="w-4 h-4 flex-shrink-0" />
                <span>{link.label}</span>
              </a>
            );
          }}
        </For>

        {isOwner() && (
          <div class="pt-4 mt-4 border-t border-slate-800">
            <span class="text-[10px] font-bold text-slate-500 uppercase px-3.5 tracking-wider">
              Administrasi Pemilik
            </span>
            <a
              href="/users"
              class="flex items-center gap-3 px-3.5 py-2.5 rounded-xl text-sm font-medium text-slate-400 hover:text-white hover:bg-slate-800/60 mt-1"
            >
              <Users class="w-4 h-4 flex-shrink-0" />
              <span>Kelola Pengguna</span>
            </a>
          </div>
        )}
      </nav>

      {/* Footer System Status */}
      <div class="p-4 border-t border-slate-800/80 text-[10px] text-slate-500 text-center">
        SewERP Garment OS v1.0 &bull; Online
      </div>
    </aside>
  );
}
