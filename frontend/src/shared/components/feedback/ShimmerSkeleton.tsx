import { mergeProps, For } from 'solid-js';
import { cn } from '@/shared/utils/cn';

const PRESETS = {
  card: 'h-32 w-full rounded-2xl',
  'table-row': 'h-[52px] w-full rounded-lg',
  kpi: 'h-24 w-full rounded-2xl',
  text: 'h-4 w-3/4 rounded',
  circle: 'h-10 w-10 rounded-full',
  badge: 'h-6 w-20 rounded-full',
  custom: '',
} as const;

export interface ShimmerSkeletonProps {
  variant?: keyof typeof PRESETS;
  count?: number;
  height?: string;
  width?: string;
  animated?: boolean;
  layout?: 'stack' | 'grid';
  class?: string;
  classNames?: {
    root?: string;
    item?: string;
  };
}

export function ShimmerSkeleton(rawProps: ShimmerSkeletonProps) {
  const props = mergeProps({ variant: 'card' as const, count: 1, animated: true, layout: 'stack' as const }, rawProps);
  const items = () => Array.from({ length: Math.max(0, props.count) });

  return (
    <div
      class={cn(
        props.layout === 'grid' ? 'grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3' : 'space-y-3',
        props.classNames?.root
      )}
      aria-busy="true"
      aria-label="Memuat data"
    >
      <For each={items()}>
        {() => (
          <div
            style={{
              ...(props.height ? { height: props.height } : {}),
              ...(props.width ? { width: props.width } : {}),
            }}
            class={cn(
              props.animated ? 'sw-shimmer' : 'bg-matcha-100/70',
              PRESETS[props.variant],
              props.class,
              props.classNames?.item
            )}
          />
        )}
      </For>
    </div>
  );
}
