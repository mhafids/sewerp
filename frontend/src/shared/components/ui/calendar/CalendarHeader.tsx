import { ChevronLeft, ChevronRight } from 'lucide-solid';

export interface CalendarHeaderProps {
  viewDate: Date;
  onChangeMonth: (offset: number) => void;
  onToday?: () => void;
}

export function CalendarHeader(props: CalendarHeaderProps) {
  const label = () => props.viewDate.toLocaleDateString('id-ID', { month: 'long', year: 'numeric' });

  return (
    <div class="flex items-center justify-between mb-3 gap-2">
      <button
        type="button"
        aria-label="Bulan sebelumnya"
        onClick={() => props.onChangeMonth(-1)}
        class="w-10 h-10 rounded-xl hover:bg-matcha-50 flex items-center justify-center shrink-0"
      >
        <ChevronLeft class="w-4 h-4" />
      </button>
      <div class="flex items-center gap-2 min-w-0">
        <span class="text-sm font-semibold text-[#131B14] capitalize truncate">{label()}</span>
        {props.onToday && (
          <button
            type="button"
            onClick={props.onToday}
            class="px-2 py-1 rounded-lg bg-matcha-100 text-matcha-800 text-[11px] font-semibold shrink-0"
          >
            Hari Ini
          </button>
        )}
      </div>
      <button
        type="button"
        aria-label="Bulan berikutnya"
        onClick={() => props.onChangeMonth(1)}
        class="w-10 h-10 rounded-xl hover:bg-matcha-50 flex items-center justify-center shrink-0"
      >
        <ChevronRight class="w-4 h-4" />
      </button>
    </div>
  );
}
