import { For, Show, createEffect, onCleanup, onMount, type JSX } from 'solid-js';
import { AlertTriangle, RefreshCw } from 'lucide-solid';
import { EmptyState } from '@/shared/components/feedback/EmptyState';
import { Button } from '@/shared/components/ui/Button';
import { cn } from '@/shared/utils/cn';
import {
  InfiniteScrollSkeleton,
  type InfiniteScrollSkeletonVariant,
} from './InfiniteScrollSkeleton';

export interface InfiniteScrollClassNames {
  root?: string;
  list?: string;
  item?: string;
  skeleton?: string;
  sentinel?: string;
  loadMoreButton?: string;
  endMessage?: string;
  error?: string;
}

export interface InfiniteScrollViewProps<T> {
  items: T[];
  renderItem: (item: T, index: number) => JSX.Element;
  getItemKey?: (item: T, index: number) => string | number;

  hasMore: boolean;
  onLoadMore: () => void | Promise<void>;

  // Mandatory skeleton states
  loading?: boolean;
  loadingMore?: boolean;
  skeletonCount?: number;
  loadMoreSkeletonCount?: number;
  skeletonVariant?: InfiniteScrollSkeletonVariant;
  renderSkeleton?: (index: number) => JSX.Element;

  // Layout & Scroll Container
  layout?: 'list' | 'grid';
  gridColsClass?: string;
  gapClass?: string;
  maxHeight?: string;
  thresholdPx?: number;
  disabled?: boolean;

  // Controls & Slots
  showManualTrigger?: boolean;
  loadMoreLabel?: string;
  endMessage?: JSX.Element | string | null;
  empty?: JSX.Element;
  error?: string | { title?: string; detail?: string } | Error | null;
  onRetry?: () => void;
  header?: JSX.Element;
  footer?: JSX.Element;
  ariaLabel?: string;
  class?: string;
  classNames?: InfiniteScrollClassNames;
}

function resolveError(err: unknown): { title: string; detail?: string } {
  if (typeof err === 'string') return { title: 'Gagal memuat data', detail: err };
  if (err instanceof Error) return { title: 'Gagal memuat data', detail: err.message };
  if (err && typeof err === 'object') {
    const obj = err as { title?: string; detail?: string };
    return { title: obj.title ?? 'Gagal memuat data', detail: obj.detail };
  }
  return { title: 'Gagal memuat data' };
}

export function InfiniteScrollView<T>(props: InfiniteScrollViewProps<T>) {
  let containerEl: HTMLDivElement | undefined;
  let sentinelEl: HTMLDivElement | undefined;
  let observer: IntersectionObserver | undefined;
  let isSentinelVisible = false;

  const layout = () => props.layout ?? 'list';
  const gridColsClass = () => props.gridColsClass ?? 'grid-cols-1 md:grid-cols-2 lg:grid-cols-3';
  const gapClass = () => props.gapClass ?? 'gap-3';

  const canTriggerLoadMore = () =>
    Boolean(
      props.hasMore &&
        !props.loading &&
        !props.loadingMore &&
        !props.disabled &&
        !props.error
    );

  const setupObserver = () => {
    observer?.disconnect();
    if (!sentinelEl || typeof IntersectionObserver === 'undefined') return;

    const margin = `${props.thresholdPx ?? 200}px`;
    observer = new IntersectionObserver(
      (entries) => {
        const visible = entries.some((e) => e.isIntersecting);
        isSentinelVisible = visible;
        if (visible && canTriggerLoadMore()) {
          void props.onLoadMore();
        }
      },
      {
        root: props.maxHeight ? containerEl ?? null : null,
        rootMargin: `0px 0px ${margin} 0px`,
      }
    );
    observer.observe(sentinelEl);
  };

  onMount(() => setupObserver());

  createEffect(() => {
    props.maxHeight;
    props.thresholdPx;
    props.hasMore;
    setupObserver();
  });

  // Re-check if sentinel stays in view after a batch finishes loading
  createEffect(() => {
    const stillLoading = props.loadingMore;
    if (!stillLoading && isSentinelVisible && canTriggerLoadMore()) {
      void props.onLoadMore();
    }
  });

  onCleanup(() => observer?.disconnect());

  const listContainerCls = () =>
    layout() === 'grid'
      ? cn('grid', gridColsClass(), gapClass(), props.classNames?.list)
      : cn('flex flex-col', gapClass(), props.classNames?.list);

  return (
    <div
      ref={containerEl}
      role="region"
      aria-label={props.ariaLabel ?? 'Daftar gulir tak terbatas'}
      style={props.maxHeight ? { 'max-height': props.maxHeight } : undefined}
      class={cn(
        'min-w-0',
        props.maxHeight && 'overflow-y-auto pr-1',
        props.class,
        props.classNames?.root
      )}
    >
      {props.header}

      {/* State 1: Initial Loading -> Mandatory Skeleton Content */}
      <Show
        when={!(props.loading && props.items.length === 0)}
        fallback={
          <InfiniteScrollSkeleton
            count={props.skeletonCount ?? 6}
            variant={props.skeletonVariant}
            layout={layout()}
            gridColsClass={gridColsClass()}
            gapClass={gapClass()}
            renderSkeleton={props.renderSkeleton}
            class={props.classNames?.skeleton}
          />
        }
      >
        {/* State 2: Initial Error (when no items loaded yet) */}
        <Show
          when={!(props.error && props.items.length === 0)}
          fallback={
            <div
              role="alert"
              class={cn(
                'acrylic-tint-sakura rounded-2xl p-6 text-center flex flex-col items-center gap-3',
                props.classNames?.error
              )}
            >
              <AlertTriangle class="w-6 h-6 text-sakura-600" />
              <div class="space-y-1">
                <p class="text-sm font-semibold text-[#131B14]">{resolveError(props.error).title}</p>
                <Show when={resolveError(props.error).detail}>
                  <p class="text-xs text-[#435246]">{resolveError(props.error).detail}</p>
                </Show>
              </div>
              <Show when={props.onRetry}>
                <Button variant="outline" size="sm" leftIcon={<RefreshCw class="w-3.5 h-3.5" />} onClick={props.onRetry}>
                  Coba Lagi
                </Button>
              </Show>
            </div>
          }
        >
          {/* State 3: Empty */}
          <Show
            when={props.items.length > 0}
            fallback={
              props.empty ?? (
                <EmptyState
                  title="Belum ada data"
                  description="Data belum tersedia untuk ditampilkan."
                />
              )
            }
          >
            {/* State 4: Loaded Items */}
            <div class={listContainerCls()}>
              <For each={props.items}>
                {(item, idx) => (
                  <div
                    data-item-key={props.getItemKey ? props.getItemKey(item, idx()) : idx()}
                    class={cn('min-w-0', props.classNames?.item)}
                  >
                    {props.renderItem(item, idx())}
                  </div>
                )}
              </For>
            </div>

            {/* Incremental Loading -> Mandatory Bottom Skeleton Content */}
            <Show when={props.loadingMore}>
              <div class="mt-3">
                <InfiniteScrollSkeleton
                  count={props.loadMoreSkeletonCount ?? 3}
                  variant={props.skeletonVariant}
                  layout={layout()}
                  gridColsClass={gridColsClass()}
                  gapClass={gapClass()}
                  renderSkeleton={props.renderSkeleton}
                  class={props.classNames?.skeleton}
                />
              </div>
            </Show>

            {/* Load-More Error Banner (keeps existing items visible) */}
            <Show when={props.error && props.items.length > 0}>
              <div
                role="alert"
                class={cn(
                  'mt-3 acrylic-tint-sakura rounded-xl p-3 flex flex-wrap items-center justify-between gap-2',
                  props.classNames?.error
                )}
              >
                <div class="flex items-center gap-2 text-xs text-[#131B14]">
                  <AlertTriangle class="w-4 h-4 text-sakura-600 shrink-0" />
                  <span>{resolveError(props.error).detail ?? resolveError(props.error).title}</span>
                </div>
                <Show when={props.onRetry}>
                  <Button variant="outline" size="sm" leftIcon={<RefreshCw class="w-3.5 h-3.5" />} onClick={props.onRetry}>
                    Coba Lagi
                  </Button>
                </Show>
              </div>
            </Show>

            {/* IntersectionObserver Sentinel */}
            <div ref={sentinelEl} class={cn('h-2 w-full', props.classNames?.sentinel)} aria-hidden="true" />

            {/* Optional Manual Load More Fallback Button */}
            <Show when={props.showManualTrigger && props.hasMore && !props.loadingMore && !props.error}>
              <div class="pt-2 flex justify-center">
                <Button
                  variant="outline"
                  size="md"
                  disabled={props.disabled}
                  onClick={() => void props.onLoadMore()}
                  class={props.classNames?.loadMoreButton}
                >
                  {props.loadMoreLabel ?? 'Muat Lebih Banyak'}
                </Button>
              </div>
            </Show>

            {/* End of List Message */}
            <Show when={!props.hasMore && !props.loadingMore && props.endMessage !== null}>
              <div
                class={cn(
                  'py-3 text-center text-xs text-[#5F6F62]',
                  props.classNames?.endMessage
                )}
              >
                {props.endMessage ?? 'Semua data telah ditampilkan'}
              </div>
            </Show>
          </Show>
        </Show>
      </Show>

      {props.footer}
    </div>
  );
}
