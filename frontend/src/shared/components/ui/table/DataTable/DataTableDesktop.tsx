import { For, Show } from 'solid-js';
import { ChevronDown, ChevronRight } from 'lucide-solid';
import { cn } from '@/shared/utils/cn';
import { TableHeader, Th } from '../TableHeader';
import { TableBody, TableFooter, Tr, Td } from '../TableBody';
import { TableSkeleton } from '../TableSkeleton';
import type { DataTableProps } from './types';
import type { DataTableState } from './useDataTable';
import { getColumnId } from './utils';

export interface DataTableDesktopProps<T> extends DataTableProps<T> {
  state: DataTableState<T>;
  onScrollContainerRef?: (el: HTMLDivElement) => void;
}

export function DataTableDesktop<T>(props: DataTableDesktopProps<T>) {
  const state = () => props.state;

  return (
    <div
      ref={(el) => props.onScrollContainerRef?.(el)}
      style={props.maxHeight ? { 'max-height': props.maxHeight } : undefined}
      class={cn(
        'hidden md:block acrylic-card rounded-2xl overflow-x-auto',
        props.maxHeight && 'overflow-y-auto',
        props.bordered && 'border border-matcha-200',
        props.classNames?.desktopWrapper
      )}
    >
      <table
        aria-label={props.ariaLabel}
        class={cn('hidden md:table w-full text-left border-collapse', props.classNames?.table)}
      >
        <Show when={props.caption}>
          <caption class="sr-only">{props.caption}</caption>
        </Show>
        <TableHeader sticky={props.stickyHeader !== false} class={props.classNames?.thead}>
          <tr>
            <Show when={props.expandable}>
              <th class="h-11 px-3 w-10" aria-label="Expand" />
            </Show>
            <Show when={props.selectable}>
              <th class="h-11 px-4 w-11">
                <input
                  type="checkbox"
                  aria-label="Pilih semua baris"
                  checked={state().allSelected()}
                  onChange={() => state().toggleSelectAll()}
                  class="w-4 h-4 rounded border-matcha-300 text-matcha-600 focus:ring-matcha-500 cursor-pointer"
                />
              </th>
            </Show>
            <For each={state().visibleColumns()}>
              {(col) => {
                const colId = getColumnId(col);
                return (
                  <Th
                    sortable={col.sortable}
                    sortDir={
                      state().activeSortBy() === colId || state().activeSortBy() === col.key
                        ? state().activeSortDir()
                        : null
                    }
                    align={col.align ?? (col.numeric ? 'right' : 'left')}
                    width={col.width}
                    minWidth={col.minWidth}
                    maxWidth={col.maxWidth}
                    sticky={col.sticky}
                    onSort={() => state().handleSortClick(colId)}
                    class={cn(
                      col.hideBelow === 'lg' && 'hidden lg:table-cell',
                      col.hideBelow === 'xl' && 'hidden xl:table-cell',
                      col.headerClass,
                      props.classNames?.th
                    )}
                  >
                    {typeof col.header === 'function' ? col.header() : col.header}
                  </Th>
                );
              }}
            </For>
          </tr>
        </TableHeader>

        <TableBody class={props.classNames?.tbody}>
          <For each={state().paginatedData()}>
            {(row, idx) => {
              const id = () => state().resolveRowId(row, idx());
              const isSelected = () => state().selectedSet().has(id());
              const isExpanded = () => state().expandedSet().has(id());
              const customRowCls = () =>
                typeof props.rowClass === 'function' ? props.rowClass(row, idx()) : props.rowClass;

              return (
                <>
                  <Tr
                    selected={isSelected()}
                    striped={props.striped}
                    density={props.density}
                    onClick={props.onRowClick ? () => props.onRowClick!(row, idx()) : undefined}
                    class={cn(customRowCls(), props.classNames?.tr)}
                  >
                    <Show when={props.expandable}>
                      <td
                        class="px-3 w-10"
                        onClick={(e) => {
                          e.stopPropagation();
                          state().toggleRowExpand(id());
                        }}
                      >
                        <button
                          type="button"
                          aria-label={isExpanded() ? 'Tutup detail baris' : 'Lihat detail baris'}
                          aria-expanded={isExpanded()}
                          class="w-7 h-7 rounded-lg flex items-center justify-center text-[#435246] hover:bg-matcha-100 transition-colors"
                        >
                          {isExpanded() ? <ChevronDown class="w-4 h-4" /> : <ChevronRight class="w-4 h-4" />}
                        </button>
                      </td>
                    </Show>
                    <Show when={props.selectable}>
                      <td class="px-4 w-11" onClick={(e) => e.stopPropagation()}>
                        <input
                          type="checkbox"
                          aria-label={`Pilih baris ${idx() + 1}`}
                          checked={isSelected()}
                          onChange={() => state().toggleRowSelection(id())}
                          class="w-4 h-4 rounded border-matcha-300 text-matcha-600 focus:ring-matcha-500 cursor-pointer"
                        />
                      </td>
                    </Show>
                    <For each={state().visibleColumns()}>
                      {(col) => {
                        const customCellCls = () =>
                          typeof col.cellClass === 'function' ? col.cellClass(row, idx()) : col.cellClass;
                        const fallbackValue = () => {
                          const v = col.accessorFn
                            ? col.accessorFn(row)
                            : col.accessorKey
                              ? row[col.accessorKey]
                              : (row as Record<string, unknown>)[col.key];
                          return v == null ? '-' : String(v);
                        };

                        return (
                          <Td
                            numeric={col.numeric || col.align === 'right'}
                            align={col.align}
                            truncate={col.truncate}
                            sticky={col.sticky}
                            width={col.width}
                            minWidth={col.minWidth}
                            maxWidth={col.maxWidth}
                            class={cn(
                              col.hideBelow === 'lg' && 'hidden lg:table-cell',
                              col.hideBelow === 'xl' && 'hidden xl:table-cell',
                              props.bordered && 'border-r border-matcha-100 last:border-r-0',
                              customCellCls(),
                              props.classNames?.td
                            )}
                          >
                            {col.cell ? col.cell(row, idx()) : fallbackValue()}
                          </Td>
                        );
                      }}
                    </For>
                  </Tr>
                  <Show when={props.expandable && isExpanded() && props.renderExpandedRow}>
                    <tr class="bg-matcha-50/40">
                      <td colSpan={state().totalColSpan()} class="px-4 py-3 text-sm text-[#131B14]">
                        {props.renderExpandedRow!(row)}
                      </td>
                    </tr>
                  </Show>
                </>
              );
            }}
          </For>

          {/* Append Skeleton Rows when loadingMore */}
          <Show when={state().isLoadingMore()}>
            <TableSkeleton
              mode="rowsOnly"
              columns={state().visibleColumns()}
              rows={props.loadMoreSkeletonRows ?? 2}
              density={props.density}
              selectable={props.selectable}
            />
          </Show>
        </TableBody>

        <Show when={state().hasFooter()}>
          <TableFooter class={props.classNames?.tfoot}>
            <tr>
              <Show when={props.expandable}>
                <td class="px-3 py-3" />
              </Show>
              <Show when={props.selectable}>
                <td class="px-4 py-3" />
              </Show>
              <For each={state().visibleColumns()}>
                {(col) => (
                  <td
                    class={cn(
                      'px-4 py-3 tabular-nums',
                      (col.numeric || col.align === 'right') && 'text-right font-mono',
                      col.align === 'center' && 'text-center'
                    )}
                  >
                    {col.footer ? col.footer(state().processedData()) : null}
                  </td>
                )}
              </For>
            </tr>
          </TableFooter>
        </Show>
      </table>
    </div>
  );
}
