import { Show, type JSX } from 'solid-js';
import { ArrowUp, ArrowDown, ArrowUpDown } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';

export interface TableHeaderProps {
  sticky?: boolean | undefined;
  class?: string | undefined;
  children: JSX.Element;
}

export function TableHeader(props: TableHeaderProps) {
  return (
    <thead
      class={cn(
        'bg-matcha-50/90 border-b border-matcha-200 h-11',
        props.sticky !== false && 'sticky top-0 z-10',
        props.class
      )}
    >
      {props.children}
    </thead>
  );
}

export interface ThProps {
  sortable?: boolean | undefined;
  sortDir?: 'asc' | 'desc' | null | undefined;
  onSort?: (() => void) | undefined;
  align?: 'left' | 'right' | 'center' | undefined;
  width?: string | undefined;
  minWidth?: string | undefined;
  maxWidth?: string | undefined;
  sticky?: 'left' | 'right' | undefined;
  class?: string | undefined;
  children: JSX.Element;
}

export function Th(props: ThProps) {
  const ariaSort = () => {
    if (!props.sortable) return undefined;
    if (props.sortDir === 'asc') return 'ascending';
    if (props.sortDir === 'desc') return 'descending';
    return 'none';
  };

  return (
    <th
      aria-sort={ariaSort()}
      style={{
        ...(props.width ? { width: props.width } : {}),
        ...(props.minWidth ? { 'min-width': props.minWidth } : {}),
        ...(props.maxWidth ? { 'max-width': props.maxWidth } : {}),
      }}
      onClick={() => props.sortable && props.onSort?.()}
      class={cn(
        'h-11 px-4 text-xs font-semibold text-[#435246] whitespace-nowrap',
        props.sortable && 'cursor-pointer select-none hover:text-matcha-800 transition-colors',
        props.align === 'right' && 'text-right',
        props.align === 'center' && 'text-center',
        props.sticky === 'left' && 'sticky left-0 z-20 bg-matcha-50/95',
        props.sticky === 'right' && 'sticky right-0 z-20 bg-matcha-50/95',
        props.class
      )}
    >
      <span
        class={cn(
          'inline-flex items-center gap-1',
          props.align === 'right' && 'justify-end w-full',
          props.align === 'center' && 'justify-center w-full'
        )}
      >
        <span>{props.children}</span>
        <Show when={props.sortable}>
          <span class="inline-flex items-center justify-center shrink-0">
            {props.sortDir === 'asc' ? (
              <ArrowUp class="w-3.5 h-3.5 text-matcha-700" />
            ) : props.sortDir === 'desc' ? (
              <ArrowDown class="w-3.5 h-3.5 text-matcha-700" />
            ) : (
              <ArrowUpDown class="w-3.5 h-3.5 opacity-40" />
            )}
          </span>
        </Show>
      </span>
    </th>
  );
}
