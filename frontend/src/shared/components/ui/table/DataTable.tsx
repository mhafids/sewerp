import { Show, createEffect, onCleanup, onMount } from 'solid-js';
import { EmptyState } from '@/shared/components/feedback/EmptyState';
import { Button } from '@/shared/components/ui/Button';
import { cn } from '@/shared/utils/cn';
import { DEFAULT_PAGE_SIZE_OPTIONS, TablePagination } from './TablePagination';
import { TableSkeleton } from './TableSkeleton';
import type { DataTablePaginationConfig, DataTableProps } from './DataTable/types';
import { DataTableToolbar } from './DataTable/DataTableToolbar';
import { DataTableErrorState } from './DataTable/DataTableErrorState';
import { DataTableMobileList } from './DataTable/DataTableMobileList';
import { DataTableDesktop } from './DataTable/DataTableDesktop';
import { useDataTable } from './DataTable/useDataTable';

export type {
  ColumnDef,
  DataTableMobileCardContext,
  DataTablePaginationConfig,
  DataTableInfiniteScrollConfig,
  DataTableClassNames,
  DataTableProps,
} from './DataTable/types';

export function DataTable<T>(props: DataTableProps<T>) {
  const state = useDataTable(props);

  // Infinite scroll sentinel observer inside DataTable
  let sentinelEl: HTMLDivElement | undefined;
  let scrollContainerEl: HTMLDivElement | undefined;
  let observer: IntersectionObserver | undefined;

  const setupObserver = () => {
    observer?.disconnect();
    const cfg = props.infiniteScroll;
    if (!cfg || !sentinelEl || typeof IntersectionObserver === 'undefined') return;

    const margin = `${cfg.thresholdPx ?? 200}px`;
    observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((e) => e.isIntersecting) && cfg.hasMore && !cfg.loadingMore && !props.loading) {
          cfg.onLoadMore();
        }
      },
      {
        root: props.maxHeight ? scrollContainerEl ?? null : null,
        rootMargin: `0px 0px ${margin} 0px`,
      }
    );
    observer.observe(sentinelEl);
  };

  onMount(() => setupObserver());
  createEffect(() => {
    props.infiniteScroll?.hasMore;
    props.maxHeight;
    setupObserver();
  });
  onCleanup(() => observer?.disconnect());

  return (
    <div class={cn('min-w-0 space-y-3', props.class, props.classNames?.root)}>
      <DataTableToolbar {...props} state={state} />

      {/* State 1: Initial Loading -> Mandatory Skeleton Content */}
      <Show
        when={!state.isTableLoading()}
        fallback={
          props.renderSkeleton ? (
            props.renderSkeleton()
          ) : (
            <TableSkeleton
              columns={state.visibleColumns()}
              rows={props.skeletonRows ?? Math.min(state.activePageSize(), 10)}
              density={props.density}
              selectable={props.selectable}
              class={props.classNames?.skeleton}
            />
          )
        }
      >
        {/* State 2: Error */}
        <Show
          when={!state.activeError()}
          fallback={
            props.renderError ? (
              props.renderError(state.activeError())
            ) : (
              <DataTableErrorState
                error={state.activeError()}
                onRetry={props.onRetry}
                lastFailedFetch={state.lastFailedFetch()}
                classNames={props.classNames}
              />
            )
          }
        >
          {/* State 3: Empty */}
          <Show
            when={state.paginatedData().length > 0}
            fallback={
              props.empty ?? (
                <EmptyState
                  title="Belum ada data"
                  description="Data belum tersedia atau tidak sesuai filter."
                  class={props.classNames?.empty}
                />
              )
            }
          >
            {/* State 4A: Mobile Adaptive Cards (< 768px) */}
            <DataTableMobileList {...props} state={state} />

            {/* State 4B: Desktop Table (>= 768px) */}
            <DataTableDesktop
              {...props}
              state={state}
              onScrollContainerRef={(el) => (scrollContainerEl = el)}
            />

            {/* Infinite Scroll Sentinel & End/Manual Controls */}
            <Show when={props.infiniteScroll}>
              {(cfg) => (
                <div class="pt-1 flex flex-col items-center gap-2">
                  <div ref={sentinelEl} class="h-1 w-full" aria-hidden="true" />
                  <Show when={cfg().showManualTrigger && cfg().hasMore && !cfg().loadingMore}>
                    <Button variant="outline" size="sm" onClick={cfg().onLoadMore}>
                      Muat Lebih Banyak
                    </Button>
                  </Show>
                  <Show when={!cfg().hasMore && cfg().endMessage !== null}>
                    <p class="text-xs text-[#5F6F62] py-2">
                      {cfg().endMessage ?? 'Semua data telah ditampilkan'}
                    </p>
                  </Show>
                </div>
              )}
            </Show>
          </Show>
        </Show>
      </Show>

      {/* Integrated Pagination (stays anchored during page-change loading for CLS = 0) */}
      <Show when={state.paginationConfig()}>
        {(cfg) => (
          <TablePagination
            page={state.activePage()}
            totalPages={state.computedTotalPages()}
            totalItems={state.computedTotalItems()}
            pageSize={state.activePageSize()}
            pageSizeOptions={(cfg() as DataTablePaginationConfig).pageSizeOptions ?? [...DEFAULT_PAGE_SIZE_OPTIONS]}
            showPageSizeSelector={cfg().showPageSizeSelector ?? true}
            pageSizeLabel={cfg().pageSizeLabel}
            prevLabel={cfg().prevLabel}
            nextLabel={cfg().nextLabel}
            showPageNumbers={cfg().showPageNumbers ?? true}
            loading={state.isTableLoading()}
            onPageChange={state.handlePageChange}
            onPageSizeChange={state.handlePageSizeChange}
            class={cn(props.classNames?.pagination, cfg().class)}
            classNames={cfg().classNames}
          />
        )}
      </Show>
    </div>
  );
}