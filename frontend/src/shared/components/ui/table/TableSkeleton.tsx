import { For, Show, type JSX } from 'solid-js';
import { cn } from '@/shared/utils/cn';
import { DENSITY_ROW_CLS, type DataTableDensity } from './TableBody';

export interface TableSkeletonColumn {
  key: string;
  header?: string | (() => JSX.Element);
  align?: 'left' | 'center' | 'right';
  numeric?: boolean;
  skeleton?: () => JSX.Element;
  skeletonWidth?: string;
  skeletonShape?: 'text' | 'badge' | 'code' | 'avatar-text';
}

export interface TableSkeletonProps {
  columns?: TableSkeletonColumn[] | undefined;
  rows?: number | undefined;
  density?: DataTableDensity | undefined;
  selectable?: boolean | undefined;
  mode?: 'standalone' | 'rowsOnly' | undefined;
  class?: string | undefined;
}

function renderCellSkeleton(col: TableSkeletonColumn, rowIndex: number) {
  if (col.skeleton) return col.skeleton();

  const alignRight = col.align === 'right' || col.numeric;
  const alignCenter = col.align === 'center';

  if (col.skeletonShape === 'badge') {
    return <div class={cn('h-6 w-20 rounded-full sw-shimmer', alignRight && 'ml-auto', alignCenter && 'mx-auto')} />;
  }

  if (col.skeletonShape === 'avatar-text') {
    return (
      <div class="flex items-center gap-2.5">
        <div class="w-8 h-8 rounded-full sw-shimmer shrink-0" />
        <div class="h-3.5 w-28 rounded sw-shimmer" />
      </div>
    );
  }

  const widths = ['w-24', 'w-36', 'w-28', 'w-20', 'w-32'];
  const widthCls = col.skeletonWidth ? undefined : widths[rowIndex % widths.length];

  return (
    <div
      style={col.skeletonWidth ? { width: col.skeletonWidth } : undefined}
      class={cn(
        'h-3.5 rounded sw-shimmer',
        widthCls,
        col.skeletonShape === 'code' && 'w-24',
        alignRight && 'ml-auto',
        alignCenter && 'mx-auto'
      )}
    />
  );
}

export function TableSkeleton(props: TableSkeletonProps) {
  const rowCount = () => Math.max(1, props.rows ?? 5);
  const cols = (): TableSkeletonColumn[] =>
    props.columns && props.columns.length > 0
      ? props.columns
      : [
          { key: 'col-1', skeletonShape: 'code' },
          { key: 'col-2', skeletonWidth: '140px' },
          { key: 'col-3', skeletonShape: 'badge' },
          { key: 'col-4', align: 'right', skeletonWidth: '96px' },
        ];

  const rowItems = () => Array.from({ length: rowCount() }, (_, i) => i);

  return (
    <Show
      when={props.mode === 'rowsOnly'}
      fallback={
        <div aria-busy="true" aria-label="Memuat data tabel" class={cn('min-w-0', props.class)}>
          {/* Mobile Card Skeletons (< 768px) */}
          <div class="md:hidden space-y-3">
            <For each={rowItems()}>
              {() => (
                <div class="acrylic-card rounded-2xl p-4 space-y-3 min-w-0">
                  <div class="flex items-center justify-between gap-2">
                    <div class="h-4 w-28 rounded sw-shimmer" />
                    <div class="h-6 w-20 rounded-full sw-shimmer" />
                  </div>
                  <div class="flex items-center justify-between gap-2">
                    <div class="h-3.5 w-36 rounded sw-shimmer" />
                    <div class="h-4 w-24 rounded sw-shimmer" />
                  </div>
                </div>
              )}
            </For>
          </div>

          {/* Desktop Table Skeleton (>= 768px) */}
          <div class="hidden md:block acrylic-card rounded-2xl overflow-hidden">
            <table class="hidden md:table w-full text-left border-collapse">
              <thead class="bg-matcha-50/90 border-b border-matcha-200 h-11">
                <tr>
                  <Show when={props.selectable}>
                    <th class="px-4 w-11">
                      <div class="w-4 h-4 rounded sw-shimmer" />
                    </th>
                  </Show>
                  <For each={cols()}>
                    {(col) => (
                      <th
                        class={cn(
                          'h-11 px-4 text-xs font-semibold text-[#435246] whitespace-nowrap',
                          (col.align === 'right' || col.numeric) && 'text-right',
                          col.align === 'center' && 'text-center'
                        )}
                      >
                        <Show when={col.header !== undefined} fallback={<div class="h-3.5 w-20 rounded sw-shimmer" />}>
                          {typeof col.header === 'function' ? col.header() : col.header}
                        </Show>
                      </th>
                    )}
                  </For>
                </tr>
              </thead>
              <tbody class="divide-y divide-matcha-100">
                <For each={rowItems()}>
                  {(rIdx) => (
                    <tr class={cn(DENSITY_ROW_CLS[props.density ?? 'comfortable'])}>
                      <Show when={props.selectable}>
                        <td class="px-4 w-11">
                          <div class="w-4 h-4 rounded sw-shimmer" />
                        </td>
                      </Show>
                      <For each={cols()}>{(col) => <td class="px-4">{renderCellSkeleton(col, rIdx)}</td>}</For>
                    </tr>
                  )}
                </For>
              </tbody>
            </table>
          </div>
        </div>
      }
    >
      <For each={rowItems()}>
        {(rIdx) => (
          <tr aria-hidden="true" class={cn(DENSITY_ROW_CLS[props.density ?? 'comfortable'])}>
            <Show when={props.selectable}>
              <td class="px-4 w-11">
                <div class="w-4 h-4 rounded sw-shimmer" />
              </td>
            </Show>
            <For each={cols()}>{(col) => <td class="px-4">{renderCellSkeleton(col, rIdx)}</td>}</For>
          </tr>
        )}
      </For>
    </Show>
  );
}
