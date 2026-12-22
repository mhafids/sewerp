import { Show, type JSX } from 'solid-js';
import { useDropdown } from './Dropdown';
import { cn } from '@/shared/utils/cn';

export function DropdownItem(props: {
  tone?: 'default' | 'danger';
  icon?: JSX.Element;
  disabled?: boolean;
  onSelect?: () => void;
  class?: string;
  children: JSX.Element;
}) {
  const ctx = useDropdown();

  return (
    <button
      type="button"
      role="menuitem"
      disabled={props.disabled}
      onClick={() => {
        if (!props.disabled) {
          props.onSelect?.();
          ctx.setOpen(false);
        }
      }}
      class={cn(
        'w-full h-10 px-3 rounded-lg text-sm flex items-center gap-2 text-left transition-colors disabled:opacity-40 disabled:pointer-events-none',
        props.tone === 'danger' ? 'text-rose-600 hover:bg-rose-50' : 'text-[#131B14] hover:bg-matcha-50',
        props.class
      )}
    >
      <Show when={props.icon}>
        <span class="shrink-0 inline-flex items-center justify-center">{props.icon}</span>
      </Show>
      <span class="truncate">{props.children}</span>
    </button>
  );
}
