import { createEffect, createMemo, createSignal, For, Show } from 'solid-js';
import { useNavigate } from '@solidjs/router';
import { CalendarDays, ChevronLeft, ChevronRight, Pause } from 'lucide-solid';
import {
  createHolidaysQuery,
  createOrderCalendarQuery,
  createWeekendDaysQuery,
  type OrderCalendarItem,
} from '@/shared/APIs';
import { AdaptiveCard, Button, Heading, Text } from '@/shared/components';
import { useIsMobile } from '@/shared/hooks/useMediaQuery';
import { formatDateIndo } from '@/shared/utils/date';

const MONTH_NAMES = [
  'Januari',
  'Februari',
  'Maret',
  'April',
  'Mei',
  'Juni',
  'Juli',
  'Agustus',
  'September',
  'Oktober',
  'November',
  'Desember',
];
const WEEKDAY_LABELS = ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'];

function dateKey(year: number, month: number, day: number): string {
  return `${year}-${String(month).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
}

export function OrderCalendarCard() {
  const navigate = useNavigate();
  const isMobile = useIsMobile();
  const today = new Date();
  const [year, setYear] = createSignal(today.getFullYear());
  const [month, setMonth] = createSignal(today.getMonth() + 1);
  const [selectedKey, setSelectedKey] = createSignal('');

  const holidaysQuery = createHolidaysQuery(() => year());
  const weekendQuery = createWeekendDaysQuery();
  const calendarQuery = createOrderCalendarQuery(year, month);

  const holidayMap = createMemo(() => new Map((holidaysQuery.data ?? []).map((h) => [h.date, h])));
  const weekendSet = createMemo(() => new Set(weekendQuery.data ?? [0, 6]));

  const cells = createMemo(() => {
    const first = new Date(year(), month() - 1, 1);
    const daysInMonth = new Date(year(), month(), 0).getDate();
    const offset = (first.getDay() + 6) % 7;
    const out: Array<{ key: string; dayNum: number; weekday: number } | null> = [];
    for (let i = 0; i < 42; i++) {
      const dayNum = i - offset + 1;
      if (dayNum < 1 || dayNum > daysInMonth) {
        out.push(null);
        continue;
      }
      const d = new Date(year(), month() - 1, dayNum);
      out.push({ key: dateKey(year(), month(), dayNum), dayNum, weekday: d.getDay() });
    }
    return out;
  });

  const ordersByDay = createMemo(() => {
    const map = new Map<string, OrderCalendarItem[]>();
    for (const o of calendarQuery.data?.orders ?? []) {
      const start = new Date(`${o.start_date}T00:00:00`);
      const end = new Date(`${o.estimated_end_date ?? o.start_date}T00:00:00`);
      const cur = new Date(start);
      while (cur <= end) {
        const key = dateKey(cur.getFullYear(), cur.getMonth() + 1, cur.getDate());
        const list = map.get(key) ?? [];
        list.push(o);
        map.set(key, list);
        cur.setDate(cur.getDate() + 1);
      }
    }
    return map;
  });

  const todayKey = createMemo(() => dateKey(today.getFullYear(), today.getMonth() + 1, today.getDate()));

  const monthFirstKey = createMemo(() => dateKey(year(), month(), 1));
  const monthLastKey = createMemo(() => {
    const days = new Date(year(), month(), 0).getDate();
    return dateKey(year(), month(), days);
  });

  createEffect(() => {
    const first = monthFirstKey();
    const last = monthLastKey();
    const current = selectedKey();
    if (current >= first && current <= last) return;
    if (todayKey() >= first && todayKey() <= last) {
      setSelectedKey(todayKey());
      return;
    }
    const daysWithOrders = Array.from(ordersByDay().keys())
      .filter((key) => key >= first && key <= last)
      .sort();
    setSelectedKey(daysWithOrders[0] ?? first);
  });

  const selectedCell = createMemo(() => cells().find((c) => c?.key === selectedKey()) ?? null);
  const selectedDateLabel = createMemo(() => {
    const cell = selectedCell();
    if (!cell) return '';
    const d = new Date(year(), month() - 1, cell.dayNum);
    const weekdayFull = ['Minggu', 'Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat', 'Sabtu'][d.getDay()];
    return `${weekdayFull}, ${cell.dayNum} ${MONTH_NAMES[month() - 1]} ${year()}`;
  });
  const selectedHoliday = createMemo(() => {
    const cell = selectedCell();
    return cell ? holidayMap().get(cell.key) : undefined;
  });
  const monthHolidays = createMemo(() => {
    const first = monthFirstKey();
    const last = monthLastKey();
    return (holidaysQuery.data ?? []).filter((h) => h.date >= first && h.date <= last);
  });
  const selectedDayOrders = createMemo(() => {
    const cell = selectedCell();
    if (!cell) return [];
    const isOff = Boolean(holidayMap().get(cell.key)) || weekendSet().has(cell.weekday);
    if (isOff) return [];
    return ordersByDay().get(cell.key) ?? [];
  });

  const shiftMonth = (delta: number) => {
    let y = year();
    let m = month() + delta;
    if (m < 1) {
      m = 12;
      y -= 1;
    }
    if (m > 12) {
      m = 1;
      y += 1;
    }
    setYear(y);
    setMonth(m);
  };

  return (
    <AdaptiveCard>
      <div class="flex flex-wrap items-center justify-between gap-3 mb-4">
        <Heading level={2} class="flex items-center gap-2">
          <CalendarDays class="w-5 h-5 text-matcha-600" />
          <span>Kalender Kerja</span>
        </Heading>
        <div class="flex items-center gap-2">
          <Button variant="ghost" size="sm" aria-label="Bulan sebelumnya" onClick={() => shiftMonth(-1)}>
            <ChevronLeft class="w-4 h-4" />
          </Button>
          <span class="text-sm font-semibold min-w-[130px] text-center">
            {MONTH_NAMES[month() - 1]} {year()}
          </span>
          <Button variant="ghost" size="sm" aria-label="Bulan berikutnya" onClick={() => shiftMonth(1)}>
            <ChevronRight class="w-4 h-4" />
          </Button>
        </div>
      </div>

      <div class="grid grid-cols-7 gap-1 mb-1">
        <For each={WEEKDAY_LABELS}>
          {(label) => <div class="text-center text-[11px] font-semibold text-[#5F6F62] py-1">{label}</div>}
        </For>
      </div>

      <div class="grid grid-cols-7 gap-1">
        <For each={cells()}>
          {(cell) => {
            if (!cell) return <div class="min-h-[54px] md:min-h-[86px] rounded-lg bg-slate-50/40" />;
            const holiday = () => holidayMap().get(cell.key);
            const isCutiBersama = () => holiday()?.type === 'cuti_bersama';
            const isWeekend = () => weekendSet().has(cell.weekday);
            const isOffDay = () => Boolean(holiday()) || isWeekend();
            const dayOrders = () => (isOffDay() ? [] : (ordersByDay().get(cell.key) ?? []));
            const isToday = () => cell.key === todayKey();
            const isSelected = () => isMobile() && selectedKey() === cell.key;
            const hasPaused = () => dayOrders().some((o) => Boolean(o.paused_at));
            return (
              <button
                type="button"
                onClick={() => {
                  if (isMobile()) setSelectedKey(cell.key);
                }}
                class={`min-h-[54px] md:min-h-[86px] rounded-lg border p-1 md:p-1.5 flex flex-col gap-0.5 md:gap-1 text-left ${
                  isCutiBersama()
                    ? 'bg-amber-50 border-amber-300'
                    : holiday()
                      ? 'bg-rose-50 border-rose-200'
                      : isWeekend()
                        ? 'bg-slate-100 border-slate-200'
                        : 'bg-white border-[#DCE5DD]'
                } ${isToday() ? 'ring-2 ring-matcha-500' : ''} ${
                  isSelected() && !isToday() ? 'ring-2 ring-matcha-400' : ''
                } ${isMobile() ? 'cursor-pointer active:scale-[0.98] transition-transform' : 'cursor-default'}`}
              >
                <div class="flex items-center justify-between gap-1">
                  <span
                    class={`text-xs font-semibold ${
                      isCutiBersama()
                        ? 'text-amber-800'
                        : holiday()
                          ? 'text-rose-700'
                          : isWeekend()
                            ? 'text-slate-500'
                            : 'text-[#131B14]'
                    }`}
                  >
                    {cell.dayNum}
                  </span>
                  <Show when={holiday()}>
                    <span
                      class={`text-[9px] font-semibold px-1 py-0.5 rounded truncate max-w-[52px] ${
                        isCutiBersama() ? 'bg-amber-200/80 text-amber-900' : 'bg-rose-100 text-rose-700'
                      }`}
                      title={holiday()!.name}
                    >
                      {isCutiBersama() ? 'Cuti' : 'Libur'}
                    </span>
                  </Show>
                  <Show when={isMobile() && !holiday()}>
                    <span
                      class={`text-[9px] font-semibold leading-none rounded-full px-1 py-0.5 min-w-[16px] text-center ${
                        dayOrders().length > 0
                          ? hasPaused()
                            ? 'bg-amber-100 text-amber-800'
                            : 'bg-matcha-100 text-matcha-700'
                          : 'invisible'
                      }`}
                      aria-label={dayOrders().length > 0 ? `${dayOrders().length} pesanan` : undefined}
                    >
                      {dayOrders().length > 0 ? dayOrders().length : '0'}
                    </span>
                  </Show>
                </div>
                <Show when={holiday()}>
                  <div
                    class={`text-[8px] md:text-[9px] leading-tight line-clamp-1 md:line-clamp-2 ${
                      isCutiBersama() ? 'text-amber-800' : 'text-rose-700'
                    }`}
                    title={holiday()!.name}
                  >
                    {holiday()!.name}
                  </div>
                </Show>
                <Show when={!isMobile()}>
                  <For each={dayOrders().slice(0, 3)}>
                    {(o) => (
                      <span
                        onClick={() => navigate(`/orders/${o.id}`)}
                        class={`text-left text-[9px] font-semibold px-1 py-0.5 rounded truncate cursor-pointer ${
                          o.paused_at ? 'bg-amber-100 text-amber-800' : 'bg-matcha-100 text-matcha-800'
                        }`}
                        title={`${o.code} • Deadline ${formatDateIndo(o.estimated_end_date ?? o.start_date)}${o.paused_at ? ' (dijeda)' : ''}`}
                      >
                        <Show when={o.paused_at}>
                          <Pause class="inline w-2.5 h-2.5 mr-0.5" />
                        </Show>
                        {o.code}
                      </span>
                    )}
                  </For>
                  <Show when={dayOrders().length > 3}>
                    <span class="text-[9px] text-[#5F6F62]">+{dayOrders().length - 3} lagi</span>
                  </Show>
                </Show>
              </button>
            );
          }}
        </For>
      </div>

      <Show when={isMobile()}>
        <div class="mt-3 rounded-xl border border-matcha-200 bg-white p-3 space-y-2">
          <div class="flex items-center justify-between gap-2">
            <div class="text-xs font-semibold text-[#131B14]">{selectedDateLabel()}</div>
            <span class="text-[11px] text-[#5F6F62]">
              {selectedDayOrders().length > 0 ? `${selectedDayOrders().length} pesanan` : 'Tidak ada pesanan'}
            </span>
          </div>
          <Show when={selectedHoliday()}>
            {(h) => (
              <div
                class={`rounded-lg px-2.5 py-2 text-xs flex items-center gap-2 border ${
                  h().type === 'cuti_bersama'
                    ? 'bg-amber-50 border-amber-300 text-amber-900'
                    : 'bg-rose-50 border-rose-200 text-rose-800'
                }`}
              >
                <span
                  class={`px-1.5 py-0.5 rounded text-[10px] font-semibold shrink-0 ${
                    h().type === 'cuti_bersama' ? 'bg-amber-200 text-amber-900' : 'bg-rose-100 text-rose-700'
                  }`}
                >
                  {h().type === 'cuti_bersama' ? 'Cuti Bersama' : 'Libur Nasional'}
                </span>
                <span class="font-medium truncate">{h().name}</span>
              </div>
            )}
          </Show>
          <Show
            when={selectedDayOrders().length > 0}
            fallback={
              <p class="text-[11px] text-[#5F6F62]">
                {selectedCell() && (holidayMap().get(selectedKey()) || weekendSet().has(selectedCell()!.weekday))
                  ? 'Hari libur / akhir pekan tidak dihitung sebagai hari kerja.'
                  : 'Ketuk tanggal lain untuk melihat daftar pesanan.'}
              </p>
            }
          >
            <div class="space-y-1.5">
              <For each={selectedDayOrders()}>
                {(o) => (
                  <button
                    type="button"
                    onClick={() => navigate(`/orders/${o.id}`)}
                    class={`w-full text-left rounded-lg px-2.5 py-2 text-xs font-semibold flex items-center justify-between gap-2 ${
                      o.paused_at ? 'bg-amber-50 text-amber-800' : 'bg-matcha-50 text-matcha-800'
                    }`}
                  >
                    <span class="inline-flex items-center gap-1.5 min-w-0 truncate">
                      <Show when={o.paused_at}>
                        <Pause class="w-3 h-3 shrink-0" />
                      </Show>
                      <span class="truncate">{o.code}</span>
                    </span>
                    <span class="text-[10px] font-normal text-[#5F6F62] shrink-0">
                      Deadline {formatDateIndo(o.estimated_end_date ?? o.start_date)}
                      {o.paused_at ? ' · dijeda' : ''}
                    </span>
                  </button>
                )}
              </For>
            </div>
          </Show>
          <Show when={monthHolidays().length > 0}>
            <div class="pt-2 border-t border-matcha-100 space-y-1">
              <div class="text-[11px] font-semibold text-[#435246]">Libur &amp; Cuti Bersama Bulan Ini</div>
              <div class="space-y-1">
                <For each={monthHolidays()}>
                  {(h) => (
                    <div class="flex items-center justify-between gap-2 text-[11px]">
                      <span class="font-mono text-[#5F6F62] shrink-0">{formatDateIndo(h.date)}</span>
                      <span class="flex-1 truncate text-[#131B14]">{h.name}</span>
                      <span
                        class={`px-1.5 py-0.5 rounded text-[9px] font-semibold shrink-0 ${
                          h.type === 'cuti_bersama'
                            ? 'bg-amber-100 text-amber-800 border border-amber-300'
                            : 'bg-rose-50 text-rose-700 border border-rose-200'
                        }`}
                      >
                        {h.type === 'cuti_bersama' ? 'Cuti Bersama' : 'Libur'}
                      </span>
                    </div>
                  )}
                </For>
              </div>
            </div>
          </Show>
        </div>
      </Show>

      <div class="flex flex-wrap items-center gap-3 mt-3 text-[11px] text-[#5F6F62]">
        <span class="inline-flex items-center gap-1">
          <span class="w-3 h-3 rounded bg-slate-100 border border-slate-300" /> Akhir pekan
        </span>
        <span class="inline-flex items-center gap-1">
          <span class="w-3 h-3 rounded bg-rose-50 border border-rose-300" /> Libur nasional
        </span>
        <span class="inline-flex items-center gap-1">
          <span class="w-3 h-3 rounded bg-amber-100 border border-amber-300" /> Cuti bersama
        </span>
        <span class="inline-flex items-center gap-1">
          <span class="w-3 h-3 rounded bg-matcha-100 border border-matcha-300" /> Pesanan diproses
        </span>
        <span class="inline-flex items-center gap-1">
          <span class="w-3 h-3 rounded bg-amber-100 border border-amber-300" /> Pesanan dijeda
        </span>
      </div>
      <Show when={holidayMap().size > 0}>
        <Text variant="caption" class="mt-2 block">
          Libur nasional &amp; cuti bersama dihitung otomatis sebagai hari non-kerja.
        </Text>
      </Show>
    </AdaptiveCard>
  );
}
