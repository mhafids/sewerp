import { Show, type JSX } from 'solid-js';
import { useTabs } from './TabList';
import { cn } from '@/shared/utils/cn';

export interface TabProps {
  value: string;
  count?: number;
  icon?: JSX.Element;
  disabled?: boolean;
  class?: string;
  children: JSX.Element;
}

export function Tab(props: TabProps) {
  const ctx = useTabs();
  const isActive = () => ctx.active() === props.value;

  const variantCls = () => {
    const v = ctx.variant();
    if (v === 'underline') {
      return isActive()
        ? 'border-b-2 border-matcha-600 text-matcha-800 rounded-none px-1'
        : 'border-b-2 border-transparent text-[#435246] hover:text-matcha-700 rounded-none px-1';
    }
    if (v === 'segment') {
      return isActive()
        ? 'bg-white text-matcha-800 shadow-sm rounded-lg'
        : 'text-[#435246] hover:text-matcha-800 rounded-lg';
    }
    return isActive()
      ? 'bg-matcha-600 text-white rounded-full'
      : 'bg-white/80 text-[#435246] border border-matcha-200 hover:bg-matcha-50 rounded-full';
  };

  return (
    <button
      type="button"
      role="tab"
      aria-selected={isActive()}
      disabled={props.disabled}
      onClick={() => !props.disabled && ctx.setActive(props.value)}
      class={cn(
        'h-10 px-3.5 text-xs font-semibold whitespace-nowrap inline-flex items-center justify-center gap-1.5 transition-colors disabled:opacity-40 disabled:pointer-events-none shrink-0',
        variantCls(),
        props.class
      )}
    >
      <Show when={props.icon}>
        <span class="shrink-0 inline-flex items-center justify-center">{props.icon}</span>
      </Show>
      <span>{props.children}</span>
      <Show when={props.count !== undefined}>
        <span class="px-1.5 py-0.5 rounded-full text-[10px] bg-black/10 tabular-nums">{props.count}</span>
      </Show>
    </button>
  );
}
