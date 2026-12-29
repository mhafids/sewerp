import { For, type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';

export type InfiniteScrollSkeletonVariant = 'card' | 'list-item' | 'compact';

export interface InfiniteScrollSkeletonProps {
  count?: number | undefined;
  variant?: InfiniteScrollSkeletonVariant | undefined;
  layout?: 'list' | 'grid' | undefined;
  gridColsClass?: string | undefined;
  gapClass?: string | undefined;
  renderSkeleton?: ((index: number) => JSX.Element) | undefined;
  class?: string | undefined;
  classNames?:
    | {
        root?: string | undefined;
        item?: string | undefined;
      }
    | undefined;
}

export function InfiniteScrollSkeleton(props: InfiniteScrollSkeletonProps) {
  const count = () => Math.max(1, props.count ?? 6);
  const variant = () => props.variant ?? 'card';
  const items = () => Array.from({ length: count() }, (_, i) => i);

  const containerCls = () =>
    props.layout === 'grid'
      ? cn('grid', props.gridColsClass ?? 'grid-cols-1 md:grid-cols-2 lg:grid-cols-3', props.gapClass ?? 'gap-3')
      : cn('flex flex-col', props.gapClass ?? 'gap-3');

  return (
    <div
      aria-busy="true"
      aria-label="Memuat daftar data"
      class={cn(containerCls(), props.class, props.classNames?.root)}
    >
      <For each={items()}>
        {(idx) => {
          if (props.renderSkeleton) {
            return props.renderSkeleton(idx);
          }

          if (variant() === 'compact') {
            return (
              <div
                class={cn(
                  'acrylic-card rounded-xl px-4 h-[52px] flex items-center justify-between gap-3 min-w-0',
                  props.classNames?.item
                )}
              >
                <div class="flex items-center gap-3 min-w-0 flex-1">
                  <div class="h-4 w-24 rounded sw-shimmer shrink-0" />
                  <div class="h-3.5 w-40 max-w-full rounded sw-shimmer" />
                </div>
                <div class="h-6 w-20 rounded-full sw-shimmer shrink-0" />
              </div>
            );
          }

          if (variant() === 'list-item') {
            return (
              <div
                class={cn(
                  'acrylic-card rounded-2xl p-3.5 h-[72px] flex items-center justify-between gap-3 min-w-0',
                  props.classNames?.item
                )}
              >
                <div class="flex items-center gap-3 min-w-0 flex-1">
                  <div class="w-10 h-10 rounded-full sw-shimmer shrink-0" />
                  <div class="space-y-2 flex-1 min-w-0">
                    <div class="h-3.5 w-36 max-w-full rounded sw-shimmer" />
                    <div class="h-3 w-24 rounded sw-shimmer" />
                  </div>
                </div>
                <div class="h-6 w-20 rounded-full sw-shimmer shrink-0" />
              </div>
            );
          }

          // Default 'card' preset (matches AdaptiveCard height ~128px for CLS = 0)
          return (
            <div
              class={cn(
                'acrylic-card rounded-2xl p-4 min-h-[128px] flex flex-col justify-between gap-3 min-w-0',
                props.classNames?.item
              )}
            >
              <div class="flex items-center justify-between gap-2">
                <div class="h-4 w-28 rounded sw-shimmer" />
                <div class="h-6 w-20 rounded-full sw-shimmer" />
              </div>
              <div class="space-y-2">
                <div class="h-3.5 w-3/4 rounded sw-shimmer" />
                <div class="h-3 w-1/2 rounded sw-shimmer" />
              </div>
              <div class="pt-2 border-t border-matcha-100 flex items-center justify-between gap-2">
                <div class="h-3.5 w-24 rounded sw-shimmer" />
                <div class="h-4 w-20 rounded sw-shimmer" />
              </div>
            </div>
          );
        }}
      </For>
    </div>
  );
}
