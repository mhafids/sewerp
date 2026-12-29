import { createMemo, createSignal, untrack } from 'solid-js';
import { DEFAULT_PAGE_SIZE_OPTIONS } from '../TablePagination';
import type { DataTablePaginationConfig, DataTableProps, ColumnDef } from './types';
import { filterRows, getColumnId, sortRows } from './utils';

export function useDataTable<T>(props: DataTableProps<T>) {
  const initialPagination = untrack(() => props.pagination);
  const [internalSortBy, setInternalSortBy] = createSignal<string | undefined>(untrack(() => props.defaultSortBy));
  const [internalSortDir, setInternalSortDir] = createSignal<'asc' | 'desc'>(
    untrack(() => props.defaultSortDir ?? 'asc')
  );
  const [internalSearch, setInternalSearch] = createSignal('');
  const [internalHiddenCols, setInternalHiddenCols] = createSignal<string[]>([]);
  const [internalSelected, setInternalSelected] = createSignal<Array<string | number>>([]);
  const [internalExpanded, setInternalExpanded] = createSignal<Array<string | number>>([]);
  const [internalPage, setInternalPage] = createSignal(
    typeof initialPagination === 'object' ? (initialPagination.defaultPage ?? 1) : 1
  );
  const [internalPageSize, setInternalPageSize] = createSignal(
    typeof initialPagination === 'object'
      ? (initialPagination.defaultPageSize ?? initialPagination.pageSizeOptions?.[0] ?? DEFAULT_PAGE_SIZE_OPTIONS[0])
      : DEFAULT_PAGE_SIZE_OPTIONS[0]
  );
  const [internalPageLoading, setInternalPageLoading] = createSignal(false);
  const [internalPageError, setInternalPageError] = createSignal<unknown>(null);
  let pageRequestSeq = 0;
  let lastFailedFetch: (() => Promise<void>) | undefined;

  const activeSortBy = () => (props.sortBy !== undefined ? props.sortBy : internalSortBy());
  const activeSortDir = () => (props.sortDir !== undefined ? props.sortDir : internalSortDir());
  const activeSearch = () => (props.searchValue !== undefined ? props.searchValue : internalSearch());
  const activeHiddenCols = () => (props.hiddenColumns !== undefined ? props.hiddenColumns : internalHiddenCols());
  const activeSelectedKeys = () => (props.selectedKeys !== undefined ? props.selectedKeys : internalSelected());
  const activeExpandedKeys = () => (props.expandedKeys !== undefined ? props.expandedKeys : internalExpanded());

  const resolveRowId = (row: T, idx: number): string | number => {
    if (props.getRowId) return props.getRowId(row, idx);
    const maybe = (row as Record<string, unknown>)?.['id'];
    if (typeof maybe === 'string' || typeof maybe === 'number') return maybe;
    return idx;
  };

  const visibleColumns = createMemo(() => {
    const hidden = new Set(activeHiddenCols());
    return props.columns.filter((col) => col.visible !== false && !hidden.has(getColumnId(col)));
  });

  const handleSortClick = (key: string) => {
    if (props.onSort) {
      props.onSort(key);
      return;
    }
    if (internalSortBy() === key) {
      setInternalSortDir((d) => (d === 'asc' ? 'desc' : 'asc'));
    } else {
      setInternalSortBy(key);
      setInternalSortDir('asc');
    }
  };

  const handleSearch = (q: string) => {
    if (props.onSearchChange) {
      props.onSearchChange(q);
    } else {
      setInternalSearch(q);
    }
  };

  const toggleColumnVisibility = (colId: string) => {
    const current = activeHiddenCols();
    const next = current.includes(colId) ? current.filter((k) => k !== colId) : [...current, colId];
    if (props.onHiddenColumnsChange) {
      props.onHiddenColumnsChange(next);
    } else {
      setInternalHiddenCols(next);
    }
  };

  const processedData = createMemo(() => {
    let list = props.data;

    // Client-side search if searchable and uncontrolled (or filterFn provided)
    if (activeSearch().trim() && (props.filterFn || !props.onSearchChange)) {
      list = filterRows(list, props.columns, activeSearch(), props.filterFn);
    }

    // Client-side sort if uncontrolled
    const sKey = activeSortBy();
    if (sKey && !props.onSort) {
      list = sortRows(list, props.columns, sKey, activeSortDir());
    }

    return list;
  });

  const paginationConfig = createMemo<DataTablePaginationConfig | null>(() => {
    if (!props.pagination) return null;
    if (props.pagination === true) return {};
    return props.pagination;
  });

  const activePage = () => paginationConfig()?.page ?? internalPage();
  const activePageSize = () =>
    paginationConfig()?.pageSize ??
    internalPageSize() ??
    paginationConfig()?.pageSizeOptions?.[0] ??
    DEFAULT_PAGE_SIZE_OPTIONS[0];

  const isTableLoading = () => Boolean(props.loading || internalPageLoading());
  const activeError = () => props.error ?? internalPageError();

  const runAsyncPageAction = async (fn: () => void | Promise<void>) => {
    const seq = ++pageRequestSeq;
    lastFailedFetch = async () => runAsyncPageAction(fn);
    setInternalPageError(null);
    try {
      const res = fn();
      if (res && typeof (res as Promise<void>).then === 'function') {
        setInternalPageLoading(true);
        await res;
      }
      if (seq === pageRequestSeq) {
        lastFailedFetch = undefined;
      }
    } catch (err) {
      if (seq === pageRequestSeq) {
        setInternalPageError(err ?? 'Gagal memuat data halaman');
      }
    } finally {
      if (seq === pageRequestSeq) {
        setInternalPageLoading(false);
      }
    }
  };

  const handlePageChange = (nextPage: number) => {
    const cfg = paginationConfig();
    if (!cfg) return;
    const size = activePageSize();
    if (cfg.page === undefined) {
      setInternalPage(nextPage);
    }
    if (cfg.onPageChange) {
      void runAsyncPageAction(() => cfg.onPageChange!(nextPage, size));
    }
  };

  const handlePageSizeChange = (nextSize: number) => {
    const cfg = paginationConfig();
    if (!cfg) return;
    if (cfg.pageSize === undefined) {
      setInternalPageSize(nextSize);
    }
    if (cfg.page === undefined) {
      setInternalPage(1);
    }
    if (cfg.onPageSizeChange) {
      void runAsyncPageAction(() => cfg.onPageSizeChange!(nextSize, 1));
    } else if (cfg.onPageChange) {
      void runAsyncPageAction(() => cfg.onPageChange!(1, nextSize));
    }
  };

  const paginatedData = createMemo(() => {
    const list = processedData();
    const cfg = paginationConfig();
    if (!cfg) return list;
    const shouldAutoSlice = cfg.autoSlice ?? !cfg.onPageChange;
    if (!shouldAutoSlice) return list;
    const size = activePageSize();
    const start = (activePage() - 1) * size;
    return list.slice(start, start + size);
  });

  const computedTotalItems = () => paginationConfig()?.totalItems ?? processedData().length;
  const computedTotalPages = () =>
    paginationConfig()?.totalPages ?? Math.max(1, Math.ceil(computedTotalItems() / activePageSize()));

  const selectedSet = createMemo(() => new Set(activeSelectedKeys()));
  const expandedSet = createMemo(() => new Set(activeExpandedKeys()));

  const updateSelection = (nextKeys: Array<string | number>) => {
    const keySet = new Set(nextKeys);
    const rows = processedData().filter((r, i) => keySet.has(resolveRowId(r, i)));
    if (props.onSelectionChange) {
      props.onSelectionChange(nextKeys, rows);
    } else {
      setInternalSelected(nextKeys);
    }
  };

  const toggleRowSelection = (id: string | number) => {
    const current = activeSelectedKeys();
    const next = current.includes(id) ? current.filter((k) => k !== id) : [...current, id];
    updateSelection(next);
  };

  const allSelected = createMemo(() => {
    const rows = processedData();
    if (rows.length === 0) return false;
    const set = selectedSet();
    return rows.every((r, i) => set.has(resolveRowId(r, i)));
  });

  const toggleSelectAll = () => {
    if (allSelected()) {
      updateSelection([]);
    } else {
      updateSelection(processedData().map((r, i) => resolveRowId(r, i)));
    }
  };

  const toggleRowExpand = (id: string | number) => {
    const current = activeExpandedKeys();
    const next = current.includes(id) ? current.filter((k) => k !== id) : [...current, id];
    if (props.onExpandChange) {
      props.onExpandChange(next);
    } else {
      setInternalExpanded(next);
    }
  };

  const selectedRows = createMemo(() => {
    const set = selectedSet();
    return processedData().filter((r, i) => set.has(resolveRowId(r, i)));
  });

  const hasFooter = createMemo(() => visibleColumns().some((c) => typeof c.footer === 'function'));
  const totalColSpan = createMemo(
    () => visibleColumns().length + (props.selectable ? 1 : 0) + (props.expandable ? 1 : 0)
  );
  const isLoadingMore = () => Boolean(props.loadingMore || props.infiniteScroll?.loadingMore);

  const showToolbar = () =>
    Boolean(
      props.toolbar ||
      props.searchable ||
      props.columnToggle ||
      props.toolbarActions ||
      (props.selectable && selectedRows().length > 0 && props.bulkActions)
    );

  return {
    props,
    activeSortBy,
    activeSortDir,
    activeSearch,
    activeHiddenCols,
    visibleColumns,
    handleSortClick,
    handleSearch,
    toggleColumnVisibility,
    processedData,
    paginationConfig,
    activePage,
    activePageSize,
    isTableLoading,
    activeError,
    lastFailedFetch: () => lastFailedFetch,
    runAsyncPageAction,
    handlePageChange,
    handlePageSizeChange,
    paginatedData,
    computedTotalItems,
    computedTotalPages,
    selectedSet,
    expandedSet,
    updateSelection,
    toggleRowSelection,
    allSelected,
    toggleSelectAll,
    toggleRowExpand,
    selectedRows,
    hasFooter,
    totalColSpan,
    isLoadingMore,
    showToolbar,
    resolveRowId,
  } as const;
}

export type DataTableState<T> = ReturnType<typeof useDataTable<T>>;

export type { ColumnDef };
