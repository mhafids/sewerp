import { type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export type DataTableDensity = 'compact' | 'comfortable' | 'spacious';

export const DENSITY_ROW_CLS: Record<DataTableDensity, string> = {
  compact: 'h-10',
  comfortable: 'h-[52px]',
  spacious: 'h-16',
};

export function TableBody(props: { class?: string | undefined; children: JSX.Element }) {
  return <tbody class={cn('divide-y divide-matcha-100', props.class)}>{props.children}</tbody>;
}

export function TableFooter(props: { class?: string | undefined; children: JSX.Element }) {
  return (
    <tfoot class={cn('bg-matcha-50/70 border-t border-matcha-200 font-semibold text-sm text-[#131B14]', props.class)}>
      {props.children}
    </tfoot>
  );
}

export interface TrProps {
  selected?: boolean | undefined;
  striped?: boolean | undefined;
  density?: DataTableDensity | undefined;
  onClick?: (() => void) | undefined;
  class?: string | undefined;
  children: JSX.Element;
}

export function Tr(props: TrProps) {
  return (
    <tr
      onClick={() => props.onClick?.()}
      class={cn(
        DENSITY_ROW_CLS[props.density ?? 'comfortable'],
        'hover:bg-matcha-50/50 transition-colors',
        props.striped && 'even:bg-matcha-50/25',
        props.selected && 'bg-matcha-50',
        props.onClick && 'cursor-pointer',
        props.class
      )}
    >
      {props.children}
    </tr>
  );
}

export interface TdProps {
  numeric?: boolean | undefined;
  align?: 'left' | 'center' | 'right' | undefined;
  truncate?: boolean | undefined;
  sticky?: 'left' | 'right' | undefined;
  width?: string | undefined;
  minWidth?: string | undefined;
  maxWidth?: string | undefined;
  colSpan?: number | undefined;
  class?: string | undefined;
  children: JSX.Element;
}

export function Td(props: TdProps) {
  return (
    <td
      colSpan={props.colSpan}
      style={{
        ...(props.width ? { width: props.width } : {}),
        ...(props.minWidth ? { 'min-width': props.minWidth } : {}),
        ...(props.maxWidth ? { 'max-width': props.maxWidth } : {}),
      }}
      class={cn(
        'px-4 text-sm text-[#131B14]',
        props.numeric && 'font-mono tabular-nums text-right',
        props.align === 'right' && 'text-right tabular-nums',
        props.align === 'center' && 'text-center',
        props.truncate && 'truncate',
        props.sticky === 'left' && 'sticky left-0 z-10 bg-white/95',
        props.sticky === 'right' && 'sticky right-0 z-10 bg-white/95',
        props.class
      )}
    >
      {props.children}
    </td>
  );
}
