import { beforeEach, describe, expect, it } from 'vitest';
import {
  DEFAULT_PRINT_PREFERENCES,
  PRINT_PAPER_OPTIONS,
  PRINT_STORAGE_KEY,
  buildPageStyle,
  effectiveColorMode,
  isThermalPaper,
  parsePrintPreferencesQuery,
  printPaperOption,
  readPrintPreferences,
  readStoredPrintPreferences,
  resolveInitialPrintPreferences,
  writePrintPreferences,
} from '@/shared/components/print/printPreferences';

function installStorage() {
  const store = new Map<string, string>();
  Object.defineProperty(globalThis, 'localStorage', {
    configurable: true,
    value: {
      getItem: (k: string) => store.get(k) ?? null,
      setItem: (k: string, v: string) => void store.set(k, String(v)),
      removeItem: (k: string) => void store.delete(k),
      clear: () => store.clear(),
      key: (i: number) => Array.from(store.keys())[i] ?? null,
      get length() {
        return store.size;
      },
    },
  });
}

describe('Print preferences', () => {
  beforeEach(() => {
    installStorage();
    globalThis.localStorage.clear();
  });

  it('exposes A4, A5, 58mm, 80mm, label and 50x80mm paper options', () => {
    expect(PRINT_PAPER_OPTIONS.map((opt) => opt.value)).toEqual([
      'A4',
      'A5',
      '58mm',
      '80mm',
      'label',
      '50x80mm',
    ]);
  });

  it('marks thermal sizes and forces black-and-white', () => {
    expect(isThermalPaper('58mm')).toBe(true);
    expect(isThermalPaper('80mm')).toBe(true);
    expect(isThermalPaper('label')).toBe(true);
    expect(isThermalPaper('50x80mm')).toBe(true);
    expect(isThermalPaper('A4')).toBe(false);
    expect(effectiveColorMode('80mm', 'color')).toBe('mono');
    expect(effectiveColorMode('50x80mm', 'color')).toBe('mono');
    expect(effectiveColorMode('A4', 'color')).toBe('color');
    expect(effectiveColorMode('A4', 'mono')).toBe('mono');
  });

  it('builds @page rules for roll and sheet paper', () => {
    expect(buildPageStyle({ paperSize: '58mm', colorMode: 'mono' })).toBe(
      '@page { size: 58mm auto; margin: 2mm; }'
    );
    expect(buildPageStyle({ paperSize: '80mm', colorMode: 'mono' })).toContain('80mm auto');
    expect(buildPageStyle({ paperSize: 'label', colorMode: 'mono' })).toContain(
      '100mm 150mm'
    );
    expect(buildPageStyle({ paperSize: '50x80mm', colorMode: 'mono' })).toBe(
      '@page { size: 50mm 80mm; margin: 2mm; }'
    );
    expect(buildPageStyle({ paperSize: 'A4', colorMode: 'color' })).toContain('size: A4');
  });

  it('ignores unknown query values', () => {
    expect(parsePrintPreferencesQuery('?paper=80mm&color=mono')).toEqual({
      paperSize: '80mm',
      colorMode: 'mono',
    });
    expect(parsePrintPreferencesQuery('?paper=A3&color=rainbow')).toEqual({});
  });

  it('persists and restores preferences per device', () => {
    writePrintPreferences({ paperSize: '58mm', colorMode: 'mono' });
    expect(globalThis.localStorage.getItem(PRINT_STORAGE_KEY)).toContain('58mm');
    expect(readStoredPrintPreferences()).toEqual({ paperSize: '58mm', colorMode: 'mono' });
    expect(readPrintPreferences()).toEqual({ paperSize: '58mm', colorMode: 'mono' });
  });

  it('falls back to defaults when storage is empty or broken', () => {
    expect(readStoredPrintPreferences()).toBeNull();
    globalThis.localStorage.setItem(PRINT_STORAGE_KEY, '{not json');
    expect(readPrintPreferences()).toEqual(DEFAULT_PRINT_PREFERENCES);
  });

  it('lets the URL override stored preferences', () => {
    writePrintPreferences({ paperSize: 'A4', colorMode: 'color' });
    expect(resolveInitialPrintPreferences('A5', '?paper=80mm&color=mono')).toEqual({
      paperSize: '80mm',
      colorMode: 'mono',
    });
  });

  it('uses the page default only when nothing is stored', () => {
    expect(resolveInitialPrintPreferences('label', '')).toEqual({
      paperSize: 'label',
      colorMode: 'color',
    });
    writePrintPreferences({ paperSize: 'A5', colorMode: 'mono' });
    expect(resolveInitialPrintPreferences('label', '')).toEqual({
      paperSize: 'A5',
      colorMode: 'mono',
    });
  });

  it('returns A4 metadata for unknown paper values', () => {
    expect(printPaperOption('A4').cssWidth).toBe('210mm');
  });
});
