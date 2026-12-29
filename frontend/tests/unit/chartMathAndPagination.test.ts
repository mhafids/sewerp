import { createRoot } from 'solid-js';
import { afterEach, describe, expect, it } from 'vitest';
import {
  bandScale,
  buildAreaPath,
  buildPolylinePath,
  clamp,
  computeNiceTicks,
  describeArc,
  describeDonutSlice,
  formatChartNumber,
  linearScale,
  safeNumber,
} from '@/shared/components/charts/utils/math';
import {
  STANDARD_PAGE_SIZE_DEFAULT,
  STANDARD_PAGE_SIZE_OPTIONS,
  useStandardPagination,
} from '@/shared/hooks/useStandardPagination';

describe('chart math utils', () => {
  it('clamps numbers and handles non-finite/fallback values', () => {
    expect(clamp(5, 0, 10)).toBe(5);
    expect(clamp(-1, 0, 10)).toBe(0);
    expect(clamp(99, 0, 10)).toBe(10);
    expect(clamp(Number.NaN, 2, 10)).toBe(2);
    expect(safeNumber(3, 7)).toBe(3);
    expect(safeNumber('3', 7)).toBe(7);
    expect(safeNumber(Infinity, 7)).toBe(7);
    expect(formatChartNumber(1500)).toContain('1.500');
    expect(formatChartNumber(Number.NaN)).toBe('0');
    expect(formatChartNumber(123456, 'id-ID', true).length).toBeGreaterThan(0);
    expect(formatChartNumber(10, 'invalid-locale')).toBe('10');
  });

  it('computes nice ticks for equal, reversed, and normal ranges', () => {
    const zero = computeNiceTicks(0, 0);
    expect(zero.min).toBe(0);
    expect(zero.max).toBeGreaterThan(0);
    expect(zero.ticks[0]).toBe(0);

    const samePositive = computeNiceTicks(100, 100);
    expect(samePositive.min).toBeLessThanOrEqual(100);
    expect(samePositive.max).toBeGreaterThanOrEqual(100);

    const sameNegative = computeNiceTicks(-100, -100);
    expect(sameNegative.min).toBeLessThanOrEqual(-100);
    expect(sameNegative.max).toBeGreaterThanOrEqual(0);

    const reversed = computeNiceTicks(100, 0);
    expect(reversed.min).toBeLessThanOrEqual(0);
    expect(reversed.max).toBeGreaterThanOrEqual(100);
    expect(reversed.ticks.length).toBeGreaterThan(1);
  });

  it('linear and band scales handle zero-width spans and out-of-range indices', () => {
    const linear = linearScale([0, 100], [0, 200]);
    expect(linear(50)).toBe(100);
    expect(linear(NaN)).toBe(0);
    expect(linearScale([10, 10], [0, 100])(10)).toBe(50);

    const band = bandScale(4, [0, 100]);
    expect(band.step).toBeGreaterThan(0);
    expect(band.bandwidth).toBeGreaterThan(0);
    expect(band.position(-5)).toBe(band.position(0));
    expect(band.position(99)).toBe(band.position(3));
    expect(bandScale(0, [0, 100]).step).toBeGreaterThan(0);
  });

  it('builds polyline, area, arc, and donut path strings', () => {
    expect(buildPolylinePath([])).toBe('');
    expect(buildPolylinePath([{ x: 1, y: 2 }])).toBe('M 1 2');
    expect(
      buildPolylinePath([
        { x: 0, y: 0 },
        { x: 10, y: 5 },
      ])
    ).toBe('M 0.00 0.00 L 10.00 5.00');
    expect(
      buildPolylinePath(
        [
          { x: 0, y: 0 },
          { x: 10, y: 5 },
          { x: 20, y: 2 },
        ],
        true
      )
    ).toContain(' C ');

    expect(buildAreaPath([], 100)).toBe('');
    expect(
      buildAreaPath(
        [
          { x: 0, y: 0 },
          { x: 10, y: 5 },
        ],
        100
      )
    ).toContain('Z');

    expect(describeArc(50, 50, 40, 0, 90)).toMatch(/^M /);
    expect(describeArc(50, 50, 40, 0, 360)).toContain('M ');
    expect(describeDonutSlice(50, 50, 40, 20, 0, 90)).toContain('A ');
    expect(describeDonutSlice(50, 50, 40, 0, 0, 90)).not.toContain('0.00 50.00 A');
    expect(describeDonutSlice(50, 50, 40, 20, 0, 360)).toContain('A ');
  });
});

describe('useStandardPagination', () => {
  afterEach(() => localStorage.clear());

  it('reads valid stored page size and falls back on invalid/missing values', () => {
    localStorage.setItem('page-size', '20');
    const { perPage, unmount } = createRoot((dispose) => {
      const pagination = useStandardPagination({ storageKey: 'page-size' });
      return { ...pagination, unmount: dispose };
    });
    expect(perPage()).toBe(20);
    unmount();

    localStorage.setItem('page-size', '999');
    createRoot((dispose) => {
      expect(useStandardPagination({ storageKey: 'page-size' }).perPage()).toBe(STANDARD_PAGE_SIZE_DEFAULT);
      dispose();
    });
  });

  it('validates page-size changes, resets page, persists, and exposes table props', () => {
    createRoot((dispose) => {
      const pagination = useStandardPagination({ storageKey: 'table-size', defaultPageSize: 10 });
      pagination.setPage(3);
      pagination.handlePageSizeChange(999);
      expect(pagination.perPage()).toBe(10);
      expect(pagination.page()).toBe(1);

      pagination.setPage(2);
      pagination.handlePageSizeChange(50);
      expect(pagination.perPage()).toBe(50);
      expect(localStorage.getItem('table-size')).toBe('50');
      expect(STANDARD_PAGE_SIZE_OPTIONS).toContain(50);

      const props = pagination.tableProps({ total: 123, total_pages: 4 });
      expect(props.totalItems).toBe(123);
      expect(props.totalPages).toBe(4);
      expect(props.autoSlice).toBe(false);
      props.onPageChange(3);
      expect(pagination.page()).toBe(3);
      props.onPageSizeChange(20);
      expect(pagination.perPage()).toBe(20);

      pagination.resetPage();
      expect(pagination.page()).toBe(1);

      const defaults = pagination.tableProps();
      expect(defaults.totalItems).toBe(0);
      expect(defaults.totalPages).toBe(1);
      dispose();
    });
  });
});
