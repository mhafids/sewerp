import type { JSX } from 'solid-js';
import type { TablePaginationProps } from '../TablePagination';
import type { DataTableDensity } from '../TableBody';

export interface ColumnDef<T> {
  key: string;
  id?: string;
  header: string | (() => JSX.Element);
  accessorKey?: keyof T;
  accessorFn?: (row: T) => unknown;
  cell?: (row: T, idx: number) => JSX.Element;
  footer?: (rows: T[]) => JSX.Element;
  sortable?: boolean;
  sortValue?: (row: T) => string | number | Date | null | undefined;
  align?: 'left' | 'right' | 'center';
  numeric?: boolean;
  truncate?: boolean;
  width?: string;
  minWidth?: string;
  maxWidth?: string;
  sticky?: 'left' | 'right';
  visible?: boolean;
  hideable?: boolean;
  hideBelow?: 'lg' | 'xl';
  headerClass?: string;
  cellClass?: string | ((row: T, idx: number) => string);
  skeleton?: () => JSX.Element;
  skeletonWidth?: string;
  skeletonShape?: 'text' | 'badge' | 'code' | 'avatar-text';
}

export interface DataTableMobileCardContext {
  selected: boolean;
  toggleSelect: () => void;
  expanded: boolean;
  toggleExpand: () => void;
}

export interface DataTablePaginationConfig extends Omit<
  Partial<TablePaginationProps>,
  'page' | 'totalPages' | 'onPageChange' | 'onPageSizeChange'
> {
  page?: number;
  defaultPage?: number;
  pageSize?: number;
  defaultPageSize?: number;
  pageSizeOptions?: number[];
  totalItems?: number;
  totalPages?: number;
  autoSlice?: boolean;
  onPageChange?: (page: number, pageSize: number) => void | Promise<void>;
  onPageSizeChange?: (pageSize: number, page: number) => void | Promise<void>;
}

export interface DataTableInfiniteScrollConfig {
  hasMore: boolean;
  loadingMore?: boolean;
  onLoadMore: () => void;
  thresholdPx?: number;
  endMessage?: JSX.Element | string | null;
  showManualTrigger?: boolean;
}

export interface DataTableClassNames {
  root?: string;
  toolbar?: string;
  desktopWrapper?: string;
  table?: string;
  thead?: string;
  th?: string;
  tbody?: string;
  tr?: string;
  td?: string;
  tfoot?: string;
  mobileList?: string;
  pagination?: string;
  empty?: string;
  error?: string;
  skeleton?: string;
}

export interface DataTableProps<T> {
  data: T[];
  columns: ColumnDef<T>[];
  renderMobileCard: (row: T, idx: number, ctx: DataTableMobileCardContext) => JSX.Element;
  getRowId?: (row: T, idx: number) => string | number;

  // 4-State & Skeleton
  loading?: boolean;
  loadingMore?: boolean;
  skeletonRows?: number;
  loadMoreSkeletonRows?: number;
  renderSkeleton?: () => JSX.Element;
  empty?: JSX.Element;
  emptyTitle?: string;
  emptyDescription?: string;
  error?: string | { title?: string; detail?: string } | Error | null;
  onRetry?: () => void;
  renderError?: (err: unknown) => JSX.Element;

  // Sorting (controlled or uncontrolled)
  sortBy?: string;
  sortDir?: 'asc' | 'desc';
  defaultSortBy?: string;
  defaultSortDir?: 'asc' | 'desc';
  onSort?: (key: string) => void;

  // Search & Toolbar
  searchable?: boolean;
  searchValue?: string;
  onSearchChange?: (q: string) => void;
  searchPlaceholder?: string;
  filterFn?: (row: T, query: string) => boolean;
  columnToggle?: boolean;
  hiddenColumns?: string[];
  onHiddenColumnsChange?: (keys: string[]) => void;
  toolbar?: JSX.Element;
  toolbarActions?: JSX.Element;
  mobileToolbar?: JSX.Element;
  bulkActions?: (selectedRows: T[], clearSelection: () => void) => JSX.Element;

  // Selection & Expansion
  selectable?: boolean;
  selectedKeys?: Array<string | number>;
  onSelectionChange?: (keys: Array<string | number>, rows: T[]) => void;
  expandable?: boolean;
  expandedKeys?: Array<string | number>;
  onExpandChange?: (keys: Array<string | number>) => void;
  renderExpandedRow?: (row: T) => JSX.Element;

  // Visual & Layout
  density?: DataTableDensity;
  striped?: boolean;
  bordered?: boolean;
  stickyHeader?: boolean;
  maxHeight?: string;
  rowClass?: string | ((row: T, idx: number) => string);
  onRowClick?: (row: T, idx: number) => void;
  ariaLabel?: string;
  caption?: string;
  class?: string;
  classNames?: DataTableClassNames;

  // Pagination & Infinite Scroll
  pagination?: boolean | DataTablePaginationConfig;
  infiniteScroll?: DataTableInfiniteScrollConfig;
}
