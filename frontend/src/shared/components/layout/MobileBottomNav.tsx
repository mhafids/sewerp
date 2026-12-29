import { A } from '@solidjs/router';
import { Home, Package, Factory, Menu } from 'lucide-solid';

export interface MobileBottomNavProps {
  onOpenMenu: () => void;
}

export function MobileBottomNav(props: MobileBottomNavProps) {
  return (
    <nav class="md:hidden fixed bottom-0 inset-x-0 z-30 min-h-[64px] pb-safe acrylic-chrome border-t border-matcha-100 flex items-center">
      <A
        href="/"
        end
        activeClass="text-matcha-700 font-semibold"
        class="min-w-[48px] h-[52px] flex-1 flex flex-col items-center justify-center gap-0.5 text-xs text-[#435246]"
      >
        <Home class="w-4 h-4 shrink-0" />
        <span>Dasbor</span>
      </A>
      <A
        href="/orders"
        activeClass="text-matcha-700 font-semibold"
        class="min-w-[48px] h-[52px] flex-1 flex flex-col items-center justify-center gap-0.5 text-xs text-[#435246]"
      >
        <Package class="w-4 h-4 shrink-0" />
        <span>Pesanan</span>
      </A>
      <A
        href="/production"
        activeClass="text-matcha-700 font-semibold"
        class="min-w-[48px] h-[52px] flex-1 flex flex-col items-center justify-center gap-0.5 text-xs text-[#435246]"
      >
        <Factory class="w-4 h-4 shrink-0" />
        <span>Pabrik</span>
      </A>
      <button
        type="button"
        onClick={() => props.onOpenMenu()}
        class="min-w-[48px] h-[52px] flex-1 flex flex-col items-center justify-center gap-0.5 text-xs text-[#435246]"
      >
        <Menu class="w-4 h-4 shrink-0" />
        <span>Menu</span>
      </button>
    </nav>
  );
}
