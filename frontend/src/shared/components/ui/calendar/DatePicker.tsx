import { createSignal, Show } from 'solid-js';
import { Calendar as CalIcon } from 'lucide-solid';
import { Calendar } from './Calendar';
import { AdaptiveSheetModal } from '@/shared/components/ui/Modal';
import { cn } from '@/shared/utils/cn';

export interface DatePickerProps {
  label?: string | undefined;
  value?: Date | undefined;
  minDate?: Date | undefined;
  error?: string | undefined;
  onChange: (d: Date) => void;
  class?: string | undefined;
}

export function DatePicker(props: DatePickerProps) {
  const [open, setOpen] = createSignal(false);

  const applyOffset = (days: number) => {
    const base = props.minDate ? new Date(props.minDate) : new Date();
    const target = new Date(base);
    target.setDate(new Date().getDate() + days);
    if (props.minDate && target < props.minDate) {
      props.onChange(props.minDate);
    } else {
      props.onChange(target);
    }
    setOpen(false);
  };

  return (
    <div class={cn('space-y-1.5 min-w-0', props.class)}>
      <Show when={props.label}>
        <label class="block text-sm font-medium text-[#435246]">{props.label}</label>
      </Show>
      <button
        type="button"
        onClick={() => setOpen(true)}
        class={cn(
          'w-full h-12 md:h-10 px-3.5 rounded-xl md:rounded-lg border bg-white/90 text-base md:text-sm flex items-center justify-between gap-2',
          props.error ? 'border-rose-500' : 'border-matcha-200'
        )}
      >
        <span class="tabular-nums truncate">
          {props.value ? props.value.toLocaleDateString('id-ID') : 'Pilih tanggal'}
        </span>
        <CalIcon class="w-4 h-4 text-[#5F6F62] shrink-0" />
      </button>
      <Show when={props.error}>
        <p class="text-xs font-medium text-rose-600">{props.error}</p>
      </Show>
      <AdaptiveSheetModal
        isOpen={open()}
        onClose={() => setOpen(false)}
        title={props.label ?? 'Pilih Tanggal'}
        size="sm"
      >
        <div class="flex flex-wrap gap-1.5 mb-2">
          <button
            type="button"
            onClick={() => applyOffset(3)}
            class="h-8 px-2.5 rounded-lg bg-matcha-100 text-matcha-800 text-xs font-semibold"
          >
            +3 Hari
          </button>
          <button
            type="button"
            onClick={() => applyOffset(7)}
            class="h-8 px-2.5 rounded-lg bg-matcha-100 text-matcha-800 text-xs font-semibold"
          >
            +7 Hari
          </button>
          <button
            type="button"
            onClick={() => applyOffset(14)}
            class="h-8 px-2.5 rounded-lg bg-matcha-100 text-matcha-800 text-xs font-semibold"
          >
            +14 Hari
          </button>
        </div>
        <Calendar
          value={props.value}
          minDate={props.minDate}
          onChange={(val) => {
            if (!(val instanceof Date)) return;
            props.onChange(val);
            setOpen(false);
          }}
        />
      </AdaptiveSheetModal>
    </div>
  );
}
