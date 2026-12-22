import { createSignal } from 'solid-js';
import { DEFAULT_PAGE_SIZE_OPTIONS } from '@/shared/components/ui/table';

export const STANDARD_PAGE_SIZE_DEFAULT = 10 as const;
export const STANDARD_PAGE_SIZE_OPTIONS = DEFAULT_PAGE_SIZE_OPTIONS;

export interface UseStandardPaginationOptions {
  defaultPageSize?: (typeof STANDARD_PAGE_SIZE_OPTIONS)[number];
  storageKey?: string;
}

function readStoredPageSize(
  storageKey: string | undefined,
  fallback: (typeof STANDARD_PAGE_SIZE_OPTIONS)[number]
): number {
  if (!storageKey || typeof window === 'undefined') return fallback;
  try {
    const raw = Number(window.localStorage.getItem(storageKey));
    if ((STANDARD_PAGE_SIZE_OPTIONS as readonly number[]).includes(raw)) {
      return raw;
    }
  } catch {
    // ignore storage errors
  }
  return fallback;
}

export function useStandardPagination(options?: UseStandardPaginationOptions) {
  const fallback = options?.defaultPageSize ?? STANDARD_PAGE_SIZE_DEFAULT;
  const [page, setPage] = createSignal(1);
  const [perPage, setPerPage] = createSignal(readStoredPageSize(options?.storageKey, fallback));

  const resetPage = () => setPage(1);

  const handlePageSizeChange = (nextSize: number) => {
    const safeSize = (STANDARD_PAGE_SIZE_OPTIONS as readonly number[]).includes(nextSize)
      ? nextSize
      : fallback;
    setPerPage(safeSize);
    setPage(1);
    if (options?.storageKey && typeof window !== 'undefined') {
      try {
        window.localStorage.setItem(options.storageKey, String(safeSize));
      } catch {
        // ignore storage errors
      }
    }
  };

  const tableProps = (meta?: { total?: number; total_pages?: number }) => ({
    page: page(),
    pageSize: perPage(),
    pageSizeOptions: [...STANDARD_PAGE_SIZE_OPTIONS],
    showPageSizeSelector: true,
    showPageNumbers: true,
    totalItems: meta?.total ?? 0,
    totalPages: meta?.total_pages ?? 1,
    autoSlice: false as const,
    onPageChange: (next: number) => {
      setPage(next);
    },
    onPageSizeChange: handlePageSizeChange,
  });

  return {
    page,
    setPage,
    perPage,
    setPerPage,
    resetPage,
    handlePageSizeChange,
    tableProps,
  };
}
