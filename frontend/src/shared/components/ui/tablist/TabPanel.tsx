import { Show, type JSX } from 'solid-js';
import { useTabs } from './TabList';
import { cn } from '@/shared/utils/cn';

export function TabPanel(props: { value: string; keepMounted?: boolean; class?: string; children: JSX.Element }) {
  const ctx = useTabs();
  const isActive = () => ctx.active() === props.value;

  return (
    <Show when={props.keepMounted || isActive()}>
      <div role="tabpanel" hidden={!isActive()} class={cn('min-w-0', props.class)}>
        {props.children}
      </div>
    </Show>
  );
}
