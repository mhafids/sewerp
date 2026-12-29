import type { ColumnDef } from './types';

export function getColumnId<T>(col: ColumnDef<T>): string {
  return col.id ?? col.key;
}

export function resolveErrorMessage(err: unknown): { title: string; detail?: string | undefined } {
  if (typeof err === 'string') return { title: 'Gagal memuat data', detail: err };
  if (err instanceof Error) return { title: 'Gagal memuat data', detail: err.message };
  if (err && typeof err === 'object') {
    const obj = err as { title?: string | undefined; detail?: string | undefined };
    return { title: obj.title ?? 'Gagal memuat data', detail: obj.detail };
  }
  return { title: 'Gagal memuat data' };
}

function cellValue<T>(row: T, col: ColumnDef<T>): unknown {
  return col.accessorFn
    ? col.accessorFn(row)
    : col.accessorKey
      ? row[col.accessorKey]
      : (row as Record<string, unknown>)[col.key];
}

export function filterRows<T>(
  rows: T[],
  columns: ColumnDef<T>[],
  query: string,
  filterFn?: (row: T, query: string) => boolean
): T[] {
  const q = query.trim().toLowerCase();
  if (!q) return rows;
  return rows.filter((row) => {
    if (filterFn) return filterFn(row, q);
    return columns.some((col) => {
      const val = cellValue(row, col);
      return val != null && String(val).toLowerCase().includes(q);
    });
  });
}

export function sortRows<T>(rows: T[], columns: ColumnDef<T>[], key: string, dir: 'asc' | 'desc'): T[] {
  const col = columns.find((c) => getColumnId(c) === key || c.key === key);
  if (!col) return rows;
  const factor = dir === 'desc' ? -1 : 1;
  return [...rows].sort((a, b) => {
    const va = col.sortValue ? col.sortValue(a) : cellValue(a, col);
    const vb = col.sortValue ? col.sortValue(b) : cellValue(b, col);
    if (va == null && vb == null) return 0;
    if (va == null) return -1 * factor;
    if (vb == null) return 1 * factor;
    if (typeof va === 'number' && typeof vb === 'number') return (va - vb) * factor;
    if (va instanceof Date && vb instanceof Date) return (va.getTime() - vb.getTime()) * factor;
    return String(va).localeCompare(String(vb), 'id-ID') * factor;
  });
}
