import { Dynamic } from 'solid-js/web';
import { mergeProps, splitProps, type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

const LEVEL_CLS = {
  1: 'text-xl md:text-2xl font-bold',
  2: 'text-lg md:text-xl font-semibold',
  3: 'text-base font-semibold',
  4: 'text-sm font-semibold',
  5: 'text-xs font-semibold',
  6: 'text-xs font-medium',
} as const;

const TONE_CLS = {
  primary: 'text-[#131B14]',
  matcha: 'text-matcha-900',
  sakura: 'text-sakura-700',
} as const;

export interface HeadingProps extends JSX.HTMLAttributes<HTMLHeadingElement> {
  level?: 1 | 2 | 3 | 4 | 5 | 6;
  as?: 'h1' | 'h2' | 'h3' | 'h4' | 'h5' | 'h6' | 'p';
  tone?: keyof typeof TONE_CLS;
  truncate?: boolean;
}

export function Heading(rawProps: HeadingProps) {
  const props = mergeProps({ level: 1 as const, tone: 'primary' as const, truncate: false }, rawProps);
  const [local, rest] = splitProps(props, ['level', 'as', 'tone', 'truncate', 'class', 'children']);

  return (
    <Dynamic
      component={local.as ?? `h${local.level}`}
      {...rest}
      class={cn(
        'tracking-tight min-w-0',
        LEVEL_CLS[local.level],
        TONE_CLS[local.tone],
        local.truncate && 'truncate',
        local.class
      )}
    >
      {local.children}
    </Dynamic>
  );
}
