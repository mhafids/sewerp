import { at } from '@/shared/utils/at';

export type PrintPaperSize = 'A4' | 'A5' | '58mm' | '80mm' | 'label' | '50x80mm';

export type PrintColorMode = 'color' | 'mono';

export interface PrintPreferences {
  paperSize: PrintPaperSize;
  colorMode: PrintColorMode;
}

export interface PrintPaperOption {
  value: PrintPaperSize;
  label: string;
  /** Nilai CSS `@page { size: ... }`. */
  pageSize: string;
  /** Lebar pratinjau di layar. */
  cssWidth: string;
  /** Margin cetak dalam milimeter. */
  margin: string;
  /** Kertas thermal/label: selalu hitam-putih dan memakai layout ringkas. */
  thermal: boolean;
}

export const PRINT_STORAGE_KEY = 'sewerp.print.prefs.v1';

export const PRINT_PAPER_OPTIONS: PrintPaperOption[] = [
  { value: 'A4', label: 'A4 (210×297mm)', pageSize: 'A4', cssWidth: '210mm', margin: '12mm', thermal: false },
  { value: 'A5', label: 'A5 (148×210mm)', pageSize: 'A5', cssWidth: '148mm', margin: '8mm', thermal: false },
  { value: '58mm', label: 'Thermal 58mm', pageSize: '58mm auto', cssWidth: '58mm', margin: '2mm', thermal: true },
  { value: '80mm', label: 'Thermal 80mm', pageSize: '80mm auto', cssWidth: '80mm', margin: '3mm', thermal: true },
  {
    value: 'label',
    label: 'Label 100×150mm',
    pageSize: '100mm 150mm',
    cssWidth: '100mm',
    margin: '2mm',
    thermal: true,
  },
  {
    value: '50x80mm',
    label: 'Label 50×80mm (2")',
    pageSize: '50mm 80mm',
    cssWidth: '50mm',
    margin: '2mm',
    thermal: true,
  },
];

export const DEFAULT_PRINT_PREFERENCES: PrintPreferences = {
  paperSize: 'A4',
  colorMode: 'color',
};

export function isPrintPaperSize(value: unknown): value is PrintPaperSize {
  return typeof value === 'string' && PRINT_PAPER_OPTIONS.some((opt) => opt.value === value);
}

export function isPrintColorMode(value: unknown): value is PrintColorMode {
  return value === 'color' || value === 'mono';
}

export function printPaperOption(paperSize: PrintPaperSize): PrintPaperOption {
  return PRINT_PAPER_OPTIONS.find((opt) => opt.value === paperSize) ?? at(PRINT_PAPER_OPTIONS, 0);
}

export function isThermalPaper(paperSize: PrintPaperSize): boolean {
  return printPaperOption(paperSize).thermal;
}

/** Kertas thermal/label tidak mendukung warna; paksa hitam-putih. */
export function effectiveColorMode(paperSize: PrintPaperSize, colorMode: PrintColorMode): PrintColorMode {
  return isThermalPaper(paperSize) ? 'mono' : colorMode;
}

export function buildPageStyle(prefs: PrintPreferences): string {
  const paper = printPaperOption(prefs.paperSize);
  return `@page { size: ${paper.pageSize}; margin: ${paper.margin}; }`;
}

export function parsePrintPreferencesQuery(search: string): Partial<PrintPreferences> {
  const params = new URLSearchParams(search);
  const out: Partial<PrintPreferences> = {};
  const paper = params.get('paper');
  const color = params.get('color');
  if (isPrintPaperSize(paper)) out.paperSize = paper;
  if (isPrintColorMode(color)) out.colorMode = color;
  return out;
}

function storage(): Storage | undefined {
  try {
    if (typeof localStorage === 'undefined') return undefined;
    return localStorage;
  } catch {
    return undefined;
  }
}

/** Baca preferensi tersimpan; null bila belum pernah disimpan atau data rusak. */
export function readStoredPrintPreferences(): Partial<PrintPreferences> | null {
  const store = storage();
  if (!store) return null;
  try {
    const raw = store.getItem(PRINT_STORAGE_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as Partial<PrintPreferences>;
    const out: Partial<PrintPreferences> = {};
    if (isPrintPaperSize(parsed.paperSize)) out.paperSize = parsed.paperSize;
    if (isPrintColorMode(parsed.colorMode)) out.colorMode = parsed.colorMode;
    return Object.keys(out).length > 0 ? out : null;
  } catch {
    return null;
  }
}

export function readPrintPreferences(): PrintPreferences {
  const stored = readStoredPrintPreferences();
  return {
    paperSize: stored?.paperSize ?? DEFAULT_PRINT_PREFERENCES.paperSize,
    colorMode: stored?.colorMode ?? DEFAULT_PRINT_PREFERENCES.colorMode,
  };
}

export function writePrintPreferences(prefs: PrintPreferences): void {
  const store = storage();
  if (!store) return;
  try {
    store.setItem(PRINT_STORAGE_KEY, JSON.stringify(prefs));
  } catch {
    // Penyimpanan bisa diblokir (mode privat); abaikan, preferensi tetap berlaku di sesi ini.
  }
}

export function resolveInitialPrintPreferences(
  defaultPaperSize: PrintPaperSize = DEFAULT_PRINT_PREFERENCES.paperSize,
  search: string = typeof window !== 'undefined' ? window.location.search : ''
): PrintPreferences {
  const stored = readStoredPrintPreferences();
  const query = parsePrintPreferencesQuery(search);
  return {
    paperSize: query.paperSize ?? stored?.paperSize ?? defaultPaperSize,
    colorMode: query.colorMode ?? stored?.colorMode ?? DEFAULT_PRINT_PREFERENCES.colorMode,
  };
}
