import { createContext, createSignal, useContext, type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

const TabsCtx = createContext<{
  active: () => string;
  setActive: (v: string) => void;
  variant: () => 'pill' | 'underline' | 'segment';
}>();

export const useTabs = () => {
  const ctx = useContext(TabsCtx);
  if (!ctx) throw new Error('Tab/TabPanel must be used inside <Tabs>');
  return ctx;
};

export interface TabsProps {
  value?: string;
  defaultValue?: string;
  variant?: 'pill' | 'underline' | 'segment';
  onChange?: (v: string) => void;
  children: JSX.Element;
}

export function Tabs(props: TabsProps) {
  const [internal, setInternal] = createSignal(props.defaultValue ?? '');
  const active = () => props.value ?? internal();
  const setActive = (v: string) => {
    setInternal(v);
    props.onChange?.(v);
  };

  return (
    <TabsCtx.Provider value={{ active, setActive, variant: () => props.variant ?? 'pill' }}>
      {props.children}
    </TabsCtx.Provider>
  );
}

export function TabList(props: { class?: string; children: JSX.Element }) {
  const ctx = useTabs();

  const onKeyDown = (e: KeyboardEvent & { currentTarget: HTMLDivElement }) => {
    const tabs = Array.from(e.currentTarget.querySelectorAll<HTMLButtonElement>('[role="tab"]:not([disabled])'));
    if (tabs.length === 0) return;
    const currentIdx = tabs.indexOf(document.activeElement as HTMLButtonElement);
    let nextIdx = -1;
    if (e.key === 'ArrowRight') nextIdx = (currentIdx + 1) % tabs.length;
    else if (e.key === 'ArrowLeft') nextIdx = (currentIdx - 1 + tabs.length) % tabs.length;
    else if (e.key === 'Home') nextIdx = 0;
    else if (e.key === 'End') nextIdx = tabs.length - 1;
    if (nextIdx >= 0) {
      e.preventDefault();
      tabs[nextIdx]?.focus();
      tabs[nextIdx]?.click();
    }
  };

  return (
    <div
      role="tablist"
      onKeyDown={onKeyDown}
      class={cn(
        'flex items-center gap-1.5 overflow-x-auto no-scrollbar pb-1',
        ctx.variant() === 'segment' && 'p-1 rounded-xl bg-matcha-100/70',
        ctx.variant() === 'underline' && 'border-b border-matcha-200 pb-0 gap-4',
        props.class
      )}
    >
      {props.children}
    </div>
  );
}
