import { createMemo, mergeProps, onCleanup, Show, type JSX } from 'solid-js';
import { Portal } from 'solid-js/web';
import { useDropdown } from './Dropdown';
import { cn } from '@/shared/utils/cn';

export function DropdownMenu(rawProps: {
  align?: 'start' | 'end';
  portal?: boolean;
  class?: string;
  children: JSX.Element;
}) {
  const props = mergeProps({ align: 'start' as const, portal: false }, rawProps);
  const ctx = useDropdown();

  const portalStyle = createMemo(() => {
    if (!props.portal || !ctx.isOpen()) return undefined;
    const rect = ctx.getRootRect();
    if (!rect) return undefined;
    return props.align === 'end'
      ? { top: `${rect.bottom + 6}px`, right: `${Math.max(16, window.innerWidth - rect.right)}px` }
      : { top: `${rect.bottom + 6}px`, left: `${Math.max(16, rect.left)}px` };
  });

  const renderMenu = () => (
    <div
      ref={(el) => {
        ctx.setMenuRef(el);
        onCleanup(() => ctx.setMenuRef(undefined));
      }}
      role="menu"
      style={portalStyle()}
      class={cn(
        'min-w-[180px] max-w-[calc(100vw-2rem)] z-40 acrylic-overlay rounded-xl p-1.5 shadow-acrylic-lg',
        props.portal ? 'fixed' : cn('absolute mt-1.5', props.align === 'end' ? 'right-0' : 'left-0'),
        props.class
      )}
    >
      {props.children}
    </div>
  );

  return (
    <Show when={ctx.isOpen()}>
      <Show when={props.portal} fallback={renderMenu()}>
        <Portal>{renderMenu()}</Portal>
      </Show>
    </Show>
  );
}
