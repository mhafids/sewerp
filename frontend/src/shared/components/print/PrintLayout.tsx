import { mergeProps, Show, type JSX } from 'solid-js';
import { Printer } from 'lucide-solid';
import { Button } from '@/shared/components/ui/Button';
import { cn } from '@/shared/utils/cn';

export interface PrintLayoutProps {
  title: string;
  paperSize?: 'A4' | 'A5';
  header?: JSX.Element;
  footer?: JSX.Element;
  actions?: JSX.Element;
  onPrint?: () => void;
  children: JSX.Element;
  class?: string;
}

export function PrintLayout(rawProps: PrintLayoutProps) {
  const props = mergeProps({ paperSize: 'A4' as const }, rawProps);

  return (
    <div class="min-h-screen bg-slate-100 p-4 print:bg-white print:p-0">
      <div class="no-print max-w-4xl mx-auto mb-4 flex flex-wrap items-center justify-between gap-2">
        <h1 class="text-lg font-bold text-[#131B14] min-w-0 truncate">{props.title}</h1>
        <div class="flex items-center gap-2 shrink-0">
          {props.actions}
          <Button
            variant="primary"
            leftIcon={<Printer class="w-4 h-4" />}
            onClick={() => (props.onPrint ? props.onPrint() : window.print())}
          >
            Cetak
          </Button>
        </div>
      </div>
      <main
        class={cn(
          'mx-auto bg-white text-black p-6 shadow-sm print:shadow-none print:p-0',
          props.paperSize === 'A5' ? 'max-w-[148mm]' : 'max-w-[210mm]',
          props.class
        )}
      >
        <Show when={props.header}>{props.header}</Show>
        {props.children}
        <Show when={props.footer}>{props.footer}</Show>
      </main>
    </div>
  );
}
