import { For, Show, untrack } from 'solid-js';
import { cn } from '@/shared/utils/cn';
import { TableSkeleton } from '../TableSkeleton';
import type { DataTableProps } from './types';
import type { DataTableState } from './useDataTable';

export function DataTableMobileList<T>(props: DataTableProps<T> & { state: DataTableState<T> }) {
  const state = () => props.state;

  return (
    <div class={cn('md:hidden space-y-3', props.classNames?.mobileList)}>
      <For each={state().paginatedData()}>
        {(row, i) => {
          const index = untrack(() => i());
          const id = state().resolveRowId(row, index);
          return props.renderMobileCard(row, index, {
            selected: state().selectedSet().has(id),
            toggleSelect: () => state().toggleRowSelection(id),
            expanded: state().expandedSet().has(id),
            toggleExpand: () => state().toggleRowExpand(id),
          });
        }}
      </For>
      <Show when={state().isLoadingMore()}>
        <TableSkeleton
          columns={state().visibleColumns()}
          rows={props.loadMoreSkeletonRows ?? 2}
          density={props.density}
        />
      </Show>
    </div>
  );
}
