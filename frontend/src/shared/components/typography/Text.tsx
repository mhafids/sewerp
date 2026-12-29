import { Dynamic } from 'solid-js/web';
import { mergeProps, splitProps, type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

const VARIANTS = {
  body: 'text-sm text-[#131B14]',
  label: 'text-sm font-medium text-[#435246]',
  caption: 'text-xs text-[#435246]',
  muted: 'text-xs text-[#5F6F62]',
  error: 'text-xs font-medium text-rose-600',
} as const;

export interface TextProps extends JSX.HTMLAttributes<HTMLElement> {
  variant?: keyof typeof VARIANTS;
  as?: 'p' | 'span' | 'div' | 'label';
  tabular?: boolean;
  truncate?: boolean;
}

export function Text(rawProps: TextProps) {
  const props = mergeProps({ variant: 'body' as const, as: 'p' as const, tabular: false, truncate: false }, rawProps);
  const [local, rest] = splitProps(props, ['variant', 'as', 'tabular', 'truncate', 'class', 'children']);

  return (
    <Dynamic
      component={local.as}
      {...rest}
      class={cn(
        'min-w-0',
        VARIANTS[local.variant],
        local.tabular && 'font-mono tabular-nums',
        local.truncate && 'truncate',
        local.class
      )}
    >
      {local.children}
    </Dynamic>
  );
}
