import { createEffect, createSignal, For, mergeProps, Show, untrack, type JSX } from 'solid-js';
import { Printer } from 'lucide-solid';
import { Button } from '@/shared/components/ui/Button';
import { cn } from '@/shared/utils/cn';
import {
  buildPageStyle,
  effectiveColorMode,
  isThermalPaper,
  PRINT_PAPER_OPTIONS,
  printPaperOption,
  resolveInitialPrintPreferences,
  writePrintPreferences,
  type PrintColorMode,
  type PrintPaperSize,
} from './printPreferences';

export interface PrintLayoutProps {
  title: string;
  /** @deprecated Gunakan defaultPaperSize. Dipertahankan agar halaman lama tetap jalan. */
  paperSize?: PrintPaperSize;
  defaultPaperSize?: PrintPaperSize;
  colorMode?: PrintColorMode;
  header?: JSX.Element;
  footer?: JSX.Element;
  actions?: JSX.Element;
  onPrint?: () => void;
  children: JSX.Element;
  class?: string;
}

export function PrintLayout(rawProps: PrintLayoutProps) {
  const props = mergeProps({ defaultPaperSize: 'A4' as PrintPaperSize }, rawProps);
  const defaults = untrack(() => resolveInitialPrintPreferences(props.paperSize ?? props.defaultPaperSize));

  const [paperSize, setPaperSize] = createSignal<PrintPaperSize>(defaults.paperSize);
  const [colorMode, setColorMode] = createSignal<PrintColorMode>(defaults.colorMode);

  const paper = () => printPaperOption(paperSize());
  const thermal = () => isThermalPaper(paperSize());
  const effectiveColor = () => effectiveColorMode(paperSize(), colorMode());

  createEffect(() => {
    writePrintPreferences({ paperSize: paperSize(), colorMode: colorMode() });
  });

  const pageStyle = () => buildPageStyle({ paperSize: paperSize(), colorMode: effectiveColor() });

  return (
    <>
      <style>{pageStyle()}</style>
      <div class="min-h-screen bg-slate-100 p-2.5 sm:p-4 print:bg-white print:p-0">
        <div class="no-print max-w-4xl mx-auto mb-3 sm:mb-4 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2.5">
          <h1 class="text-base sm:text-lg font-bold text-[#131B14] min-w-0 break-words leading-snug">{props.title}</h1>
          <div class="flex flex-wrap items-center gap-2 w-full sm:w-auto sm:justify-end">
            {props.actions}
            <label class="flex items-center gap-1.5 text-xs font-medium text-slate-600">
              <span>Kertas</span>
              <select
                class="h-9 rounded-lg border border-slate-300 bg-white px-2 text-xs font-semibold text-slate-800 shadow-sm focus:outline-none focus:ring-2 focus:ring-matcha-400"
                value={paperSize()}
                onChange={(e) => {
                  const next = e.currentTarget.value as PrintPaperSize;
                  setPaperSize(next);
                  if (isThermalPaper(next)) setColorMode('mono');
                }}
              >
                <For each={PRINT_PAPER_OPTIONS}>{(opt) => <option value={opt.value}>{opt.label}</option>}</For>
              </select>
            </label>
            <label class="flex items-center gap-1.5 text-xs font-medium text-slate-600">
              <span>Warna</span>
              <select
                class="h-9 rounded-lg border border-slate-300 bg-white px-2 text-xs font-semibold text-slate-800 shadow-sm focus:outline-none focus:ring-2 focus:ring-matcha-400 disabled:cursor-not-allowed disabled:bg-slate-100 disabled:text-slate-500"
                value={effectiveColor()}
                disabled={thermal()}
                title={thermal() ? 'Printer thermal hanya mendukung hitam-putih' : undefined}
                onChange={(e) => setColorMode(e.currentTarget.value as PrintColorMode)}
              >
                <option value="color">Warna</option>
                <option value="mono">Hitam-putih</option>
              </select>
            </label>
            <Button
              variant="primary"
              leftIcon={<Printer class="w-4 h-4" />}
              onClick={() => (props.onPrint ? props.onPrint() : window.print())}
            >
              Cetak
            </Button>
          </div>
        </div>
        <div class="no-print max-w-4xl mx-auto mb-3">
          <p class="text-[11px] text-slate-500">
            {thermal()
              ? 'Mode thermal/label: hitam-putih, layout ringkas. Pilih printer thermal di dialog cetak.'
              : 'Pilih ukuran kertas dan mode warna sebelum mencetak. Preferensi tersimpan di perangkat ini.'}
          </p>
        </div>
        <main
          data-print-paper={paperSize()}
          class={cn(
            'print-page mx-auto bg-white text-black shadow-sm print:shadow-none max-w-full',
            thermal()
              ? 'print-thermal rounded-sm px-2 py-2.5 sm:py-3 print:p-0'
              : 'print-sheet rounded-sm p-3 sm:p-6 print:p-0',
            !thermal() && effectiveColor() === 'mono' && 'print-mono',
            !thermal() && effectiveColor() === 'color' && 'print-color',
            props.class
          )}
          style={{ width: '100%', 'max-width': paper().cssWidth }}
        >
          <Show when={props.header}>{props.header}</Show>
          {props.children}
          <Show when={props.footer}>{props.footer}</Show>
        </main>
      </div>
    </>
  );
}
