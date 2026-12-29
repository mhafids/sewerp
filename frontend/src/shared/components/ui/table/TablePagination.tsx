import { For, Show, createMemo } from 'solid-js';
import { Button } from '@/shared/components/ui/Button';
import { cn } from '@/shared/utils/cn';

export const DEFAULT_PAGE_SIZE_OPTIONS = [10, 20, 50, 100] as const;

export interface TablePaginationProps {
  page: number;
  totalPages: number;
  onPageChange: (p: number) => void | Promise<void>;
  totalItems?: number | undefined;
  pageSize?: number | undefined;
  pageSizeOptions?: number[] | undefined;
  onPageSizeChange?: ((size: number) => void | Promise<void>) | undefined;
  showPageSizeSelector?: boolean | undefined;
  pageSizeLabel?: string | undefined;
  prevLabel?: string | undefined;
  nextLabel?: string | undefined;
  showPageNumbers?: boolean | undefined;
  loading?: boolean | undefined;
  class?: string | undefined;
  classNames?:
    | {
        root?: string | undefined;
        info?: string | undefined;
        controls?: string | undefined;
      }
    | undefined;
}

export function TablePagination(props: TablePaginationProps) {
  const sizeOptions = createMemo(() =>
    props.pageSizeOptions && props.pageSizeOptions.length > 0 ? props.pageSizeOptions : [...DEFAULT_PAGE_SIZE_OPTIONS]
  );

  const activePageSize = () => props.pageSize ?? sizeOptions()[0] ?? 10;

  const showSizeSelector = () => {
    if (props.showPageSizeSelector !== undefined) return props.showPageSizeSelector;
    return Boolean(props.onPageSizeChange);
  };

  const rangeText = createMemo(() => {
    if (props.totalItems === undefined) {
      return `Halaman ${props.page} dari ${Math.max(1, props.totalPages)}`;
    }
    if (props.totalItems === 0) return '0 data';
    const size = activePageSize();
    const start = (props.page - 1) * size + 1;
    const end = Math.min(props.page * size, props.totalItems);
    return `Menampilkan ${start}–${end} dari ${props.totalItems} data`;
  });

  const pageNumbers = createMemo(() => {
    const total = Math.max(1, props.totalPages);
    if (!props.showPageNumbers || total <= 1) return [];
    const current = props.page;
    const pages: Array<number | 'ellipsis'> = [];
    for (let i = 1; i <= total; i++) {
      if (i === 1 || i === total || (i >= current - 1 && i <= current + 1)) {
        pages.push(i);
      } else if (pages[pages.length - 1] !== 'ellipsis') {
        pages.push('ellipsis');
      }
    }
    return pages;
  });

  return (
    <div class={cn('flex flex-wrap items-center justify-between gap-3 pt-3', props.class, props.classNames?.root)}>
      <div class={cn('flex flex-wrap items-center gap-3 text-xs text-[#5F6F62] tabular-nums', props.classNames?.info)}>
        <Show when={showSizeSelector()}>
          <label class="inline-flex items-center gap-1.5">
            <span>{props.pageSizeLabel ?? 'Tampilkan'}</span>
            <select
              aria-label="Jumlah data per halaman"
              value={activePageSize()}
              disabled={props.loading}
              onChange={(e) => void props.onPageSizeChange?.(Number(e.currentTarget.value))}
              class="h-8 px-2 rounded-lg border border-matcha-200 bg-white text-xs font-medium text-[#131B14] focus:outline-none focus:ring-2 focus:ring-matcha-500 disabled:opacity-50"
            >
              <For each={sizeOptions()}>{(opt) => <option value={opt}>{opt}</option>}</For>
            </select>
            <span class="hidden sm:inline">data</span>
          </label>
        </Show>
        <span>{rangeText()}</span>
      </div>

      <div class={cn('flex items-center gap-1.5', props.classNames?.controls)}>
        <Button
          variant="outline"
          size="sm"
          disabled={props.loading || props.page <= 1}
          onClick={() => void props.onPageChange(props.page - 1)}
        >
          {props.prevLabel ?? 'Sebelumnya'}
        </Button>

        <Show when={pageNumbers().length > 0}>
          <div class="hidden sm:flex items-center gap-1">
            <For each={pageNumbers()}>
              {(item) =>
                item === 'ellipsis' ? (
                  <span class="px-1.5 text-xs text-[#5F6F62]">…</span>
                ) : (
                  <button
                    type="button"
                    disabled={props.loading}
                    aria-current={item === props.page ? 'page' : undefined}
                    onClick={() => void props.onPageChange(item)}
                    class={cn(
                      'h-8 min-w-[32px] px-2 rounded-lg text-xs font-medium tabular-nums transition-colors disabled:opacity-50',
                      item === props.page
                        ? 'bg-matcha-600 text-white'
                        : 'text-[#435246] hover:bg-matcha-50 border border-matcha-200 bg-white/80'
                    )}
                  >
                    {item}
                  </button>
                )
              }
            </For>
          </div>
        </Show>

        <Button
          variant="outline"
          size="sm"
          loading={props.loading}
          disabled={props.loading || props.page >= props.totalPages}
          onClick={() => void props.onPageChange(props.page + 1)}
        >
          {props.nextLabel ?? 'Selanjutnya'}
        </Button>
      </div>
    </div>
  );
}
