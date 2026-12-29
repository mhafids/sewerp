import { createSignal } from 'solid-js';
import { Calendar } from './Calendar';
import { AdaptiveSheetModal } from '@/shared/components/ui/Modal';
import { cn } from '@/shared/utils/cn';

export interface DateRangePickerProps {
  value: { start?: Date; end?: Date };
  onChange: (r: { start: Date; end: Date }) => void;
  class?: string;
}

export function DateRangePicker(props: DateRangePickerProps) {
  const [open, setOpen] = createSignal(false);

  const applyPreset = (days: number) => {
    const end = new Date();
    const start = new Date();
    start.setDate(end.getDate() - days);
    props.onChange({ start, end });
    setOpen(false);
  };

  return (
    <>
      <button
        type="button"
        onClick={() => setOpen(true)}
        class={cn(
          'h-11 md:h-10 px-3.5 rounded-xl border border-matcha-200 bg-white/90 text-sm tabular-nums',
          props.class
        )}
      >
        {props.value.start
          ? `${props.value.start.toLocaleDateString('id-ID')} - ${props.value.end?.toLocaleDateString('id-ID') ?? '...'}`
          : 'Pilih Rentang Tanggal'}
      </button>
      <AdaptiveSheetModal isOpen={open()} onClose={() => setOpen(false)} title="Rentang Tanggal" size="sm">
        <div class="flex flex-wrap gap-2 mb-3">
          <button
            type="button"
            onClick={() => applyPreset(0)}
            class="h-9 px-3 rounded-lg bg-matcha-100 text-matcha-800 text-xs font-semibold"
          >
            Hari Ini
          </button>
          <button
            type="button"
            onClick={() => applyPreset(7)}
            class="h-9 px-3 rounded-lg bg-matcha-100 text-matcha-800 text-xs font-semibold"
          >
            7 Hari
          </button>
          <button
            type="button"
            onClick={() => applyPreset(30)}
            class="h-9 px-3 rounded-lg bg-matcha-100 text-matcha-800 text-xs font-semibold"
          >
            30 Hari
          </button>
        </div>
        <Calendar
          mode="range"
          value={props.value}
          onChange={(val) => {
            if (!(val instanceof Date)) return;
            const d = val;
            const start = props.value.start;
            if (!start || (props.value.start && props.value.end)) {
              props.onChange({ start: d, end: d });
            } else if (d < start) {
              props.onChange({ start: d, end: start });
            } else {
              props.onChange({ start, end: d });
            }
          }}
        />
      </AdaptiveSheetModal>
    </>
  );
}
