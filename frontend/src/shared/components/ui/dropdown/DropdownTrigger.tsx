import { splitProps, type JSX } from 'solid-js';
import { useDropdown } from './Dropdown';
import { cn } from '@/shared/utils/cn';

export interface DropdownTriggerProps extends JSX.ButtonHTMLAttributes<HTMLButtonElement> {
  class?: string;
  children: JSX.Element;
}

export function DropdownTrigger(props: DropdownTriggerProps) {
  const ctx = useDropdown();
  const [local, rest] = splitProps(props, ['class', 'children', 'onClick']);

  return (
    <button
      {...rest}
      type="button"
      aria-haspopup="menu"
      aria-expanded={ctx.isOpen()}
      onClick={(e) => {
        if (typeof local.onClick === 'function') {
          (local.onClick as (event: MouseEvent & { currentTarget: HTMLButtonElement; target: Element }) => void)(e);
        }
        if (!e.defaultPrevented) ctx.setOpen(!ctx.isOpen());
      }}
      class={cn('inline-flex items-center justify-center', local.class)}
    >
      {local.children}
    </button>
  );
}
