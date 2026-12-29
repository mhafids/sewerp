import { createSignal, For, type JSX } from 'solid-js';
import { CalendarHeader } from './CalendarHeader';
import { cn } from '@/shared/utils/cn';

const DAYS = ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'];

export interface DayState {
  selected: boolean;
  disabled: boolean;
  isToday: boolean;
}

export type CalendarValue = Date | { start?: Date; end?: Date } | Date[];

export interface CalendarProps {
  mode?: 'single' | 'range' | 'multiple' | undefined;
  value?: CalendarValue | undefined;
  minDate?: Date | undefined;
  maxDate?: Date | undefined;
  disabledDates?: Date[] | undefined;
  renderDay?: ((date: Date, state: DayState) => JSX.Element) | undefined;
  onChange: (val: CalendarValue) => void;
  class?: string | undefined;
}

function startOfDay(d: Date): number {
  return new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
}

export function Calendar(props: CalendarProps) {
  const initialDate = () => {
    if (props.value instanceof Date) return props.value;
    if (Array.isArray(props.value) && props.value[0]) return props.value[0];
    if (props.value && typeof props.value === 'object' && 'start' in props.value && props.value.start) {
      return props.value.start;
    }
    return new Date();
  };

  const [viewDate, setViewDate] = createSignal(initialDate());

  const leadingBlanks = () => {
    const first = new Date(viewDate().getFullYear(), viewDate().getMonth(), 1);
    return Array.from({ length: (first.getDay() + 6) % 7 });
  };

  const daysInMonth = () => {
    const y = viewDate().getFullYear();
    const m = viewDate().getMonth();
    const count = new Date(y, m + 1, 0).getDate();
    return Array.from({ length: count }, (_, i) => new Date(y, m, i + 1));
  };

  const isDisabled = (d: Date) => {
    const t = startOfDay(d);
    if (props.minDate && t < startOfDay(props.minDate)) return true;
    if (props.maxDate && t > startOfDay(props.maxDate)) return true;
    if (props.disabledDates?.some((dd) => startOfDay(dd) === t)) return true;
    return false;
  };

  const isSelected = (d: Date) => {
    const t = startOfDay(d);
    if (props.value instanceof Date) return startOfDay(props.value) === t;
    if (Array.isArray(props.value)) return props.value.some((v) => startOfDay(v) === t);
    if (props.value && typeof props.value === 'object' && 'start' in props.value) {
      const s = props.value.start ? startOfDay(props.value.start) : null;
      const e = props.value.end ? startOfDay(props.value.end) : null;
      if (s !== null && e !== null) return t >= Math.min(s, e) && t <= Math.max(s, e);
      return s === t;
    }
    return false;
  };

  const handleSelect = (d: Date) => {
    if (props.mode === 'multiple') {
      const arr = Array.isArray(props.value) ? props.value : [];
      const exists = arr.some((v) => startOfDay(v) === startOfDay(d));
      props.onChange(exists ? arr.filter((v) => startOfDay(v) !== startOfDay(d)) : [...arr, d]);
      return;
    }
    props.onChange(d);
  };

  const todayTime = startOfDay(new Date());

  return (
    <div class={cn('p-3 select-none', props.class)}>
      <CalendarHeader
        viewDate={viewDate()}
        onChangeMonth={(offset) => setViewDate((d) => new Date(d.getFullYear(), d.getMonth() + offset, 1))}
        onToday={() => setViewDate(new Date())}
      />
      <div class="grid grid-cols-7 gap-1 text-center text-[11px] font-semibold text-[#5F6F62] mb-1">
        <For each={DAYS}>{(d) => <span>{d}</span>}</For>
      </div>
      <div class="grid grid-cols-7 gap-1">
        <For each={leadingBlanks()}>{() => <span class="h-10" />}</For>
        <For each={daysInMonth()}>
          {(d) => {
            const disabled = () => isDisabled(d);
            const selected = () => isSelected(d);
            const isToday = startOfDay(d) === todayTime;
            return (
              <button
                type="button"
                disabled={disabled()}
                onClick={() => handleSelect(d)}
                class={cn(
                  'h-10 min-h-[40px] rounded-xl text-sm font-mono tabular-nums inline-flex items-center justify-center disabled:opacity-30',
                  selected()
                    ? 'bg-matcha-600 text-white font-bold'
                    : isToday
                      ? 'ring-1 ring-matcha-500 text-matcha-800 hover:bg-matcha-50'
                      : 'hover:bg-matcha-50 text-[#131B14]'
                )}
              >
                {props.renderDay
                  ? props.renderDay(d, { selected: selected(), disabled: disabled(), isToday })
                  : d.getDate()}
              </button>
            );
          }}
        </For>
      </div>
    </div>
  );
}
