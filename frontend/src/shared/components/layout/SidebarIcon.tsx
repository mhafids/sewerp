import { Dynamic } from 'solid-js/web';
import { Show, type Component } from 'solid-js';
import {
  Home,
  Package,
  Users,
  Factory,
  CreditCard,
  ClipboardCheck,
  Truck,
  BarChart3,
  FileText,
  Palette,
  Shield,
  Settings,
  User,
  Tags,
  Layers,
  Circle,
  Landmark,
  Wallet,
} from 'lucide-solid';
import type { SidebarIconName } from '@/shared/constants/navigation';
import { cn } from '@/shared/utils/cn';

const ICON_REGISTRY: Record<string, Component<{ class?: string }>> = {
  home: Home,
  package: Package,
  users: Users,
  factory: Factory,
  'credit-card': CreditCard,
  'clipboard-check': ClipboardCheck,
  truck: Truck,
  'bar-chart': BarChart3,
  'file-text': FileText,
  palette: Palette,
  shield: Shield,
  settings: Settings,
  user: User,
  tags: Tags,
  layers: Layers,
  circle: Circle,
  landmark: Landmark,
  wallet: Wallet,
};

export interface SidebarIconProps {
  name?: SidebarIconName | undefined;
  class?: string | undefined;
}

export function SidebarIcon(props: SidebarIconProps) {
  const IconComponent = () => (props.name ? ICON_REGISTRY[props.name] : undefined);

  return (
    <Show when={IconComponent()}>
      {(Comp) => <Dynamic component={Comp()} class={cn('w-4 h-4 shrink-0', props.class)} />}
    </Show>
  );
}
