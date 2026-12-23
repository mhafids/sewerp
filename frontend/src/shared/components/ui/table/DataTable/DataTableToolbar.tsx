import { For, Show } from 'solid-js';
import { Columns3 } from 'lucide-solid';
import { SearchInput } from '@/shared/components/ui/input/SearchInput';
import { Dropdown, DropdownItem, DropdownMenu, DropdownTrigger } from '@/shared/components/ui/dropdown';
import { cn } from '@/shared/utils/cn';
import type { DataTableState } from './useDataTable';
import type { DataTableProps } from './types';
import { getColumnId } from './utils';

export function DataTableToolbar<T>(props: DataTableProps<T> & { state: DataTableState<T> }) {
  const state = props.state;

  return (
    <Show when={state.showToolbar()}>
      <div class={cn('flex flex-wrap items-center justify-between gap-2.5 min-w-0', props.classNames?.toolbar)}>
        <Show when={props.mobileToolbar}>
          <div class="w-full md:hidden space-y-2">{props.mobileToolbar}</div>
        </Show>
        <div class="flex flex-wrap items-center gap-2 flex-1 min-w-0">
          <Show when={props.searchable}>
            <SearchInput
              value={state.activeSearch()}
              placeholder={props.searchPlaceholder ?? 'Cari data...'}
              onSearch={state.handleSearch}
              class="w-full sm:w-64"
            />
          </Show>
          <Show when={props.selectable && state.selectedRows().length > 0 && props.bulkActions}>
            <div class="flex items-center gap-2 px-3 py-1.5 rounded-xl bg-matcha-100/80 border border-matcha-200 text-xs font-medium text-matcha-900">
              <span>{state.selectedRows().length} dipilih</span>
              {props.bulkActions!(state.selectedRows(), () => state.updateSelection([]))}
            </div>
          </Show>
          {props.toolbar}
        </div>

        <div class="flex items-center gap-2 shrink-0">
          {props.toolbarActions}
          <Show when={props.columnToggle}>
            <Dropdown>
              <DropdownTrigger
                aria-label="Atur kolom tabel"
                class="hidden md:inline-flex h-10 px-3 rounded-xl border border-matcha-200 bg-white/90 text-xs font-semibold text-[#435246] hover:bg-matcha-50 gap-1.5 transition-colors"
              >
                <Columns3 class="w-4 h-4" />
                <span class="hidden sm:inline">Kolom</span>
              </DropdownTrigger>
              <DropdownMenu align="end" class="w-52">
                <For each={props.columns.filter((c) => c.hideable !== false)}>
                  {(col) => {
                    const colId = getColumnId(col);
                    const isVisible = () => !state.activeHiddenCols().includes(colId);
                    return (
                      <DropdownItem onSelect={() => state.toggleColumnVisibility(colId)}>
                        <span class="flex items-center justify-between w-full gap-2">
                          <span class="truncate">
                            {typeof col.header === 'function' ? col.key : col.header}
                          </span>
                          <span
                            class={cn(
                              'w-4 h-4 rounded border flex items-center justify-center text-[10px]',
                              isVisible()
                                ? 'bg-matcha-600 border-matcha-600 text-white'
                                : 'border-matcha-300 bg-white'
                            )}
                          >
                            {isVisible() ? '✓' : ''}
                          </span>
                        </span>
                      </DropdownItem>
                    );
                  }}
                </For>
              </DropdownMenu>
            </Dropdown>
          </Show>
        </div>
      </div>
    </Show>
  );
}