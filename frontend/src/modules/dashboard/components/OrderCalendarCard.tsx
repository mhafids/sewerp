import { createMemo, createSignal, For, Show } from 'solid-js';
import { useNavigate } from '@solidjs/router';
import { CalendarDays, ChevronLeft, ChevronRight, Pause } from 'lucide-solid';
import {
  createHolidaysQuery,
  createOrderCalendarQuery,
  createWeekendDaysQuery,
  type OrderCalendarItem,
} from '@/shared/APIs';
import { AdaptiveCard, Button, Heading, Text } from '@/shared/components';

const MONTH_NAMES = [
  'Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni',
  'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember',
];
const WEEKDAY_LABELS = ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'];

function dateKey(year: number, month: number, day: number): string {
  return `${year}-${String(month).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
}

export function OrderCalendarCard() {
  const navigate = useNavigate();
  const today = new Date();
  const [year, setYear] = createSignal(today.getFullYear());
  const [month, setMonth] = createSignal(today.getMonth() + 1);

  const holidaysQuery = createHolidaysQuery(() => year());
  const weekendQuery = createWeekendDaysQuery();
  const calendarQuery = createOrderCalendarQuery(year, month);

  const holidayMap = createMemo(
    () => new Map((holidaysQuery.data ?? []).map((h) => [h.date, h]))
  );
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

  const shiftMonth = (delta: number) => {
    let y = year();
    let m = month() + delta;
    if (m < 1) { m = 12; y -= 1; }
    if (m > 12) { m = 1; y += 1; }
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
          {(label) => (
            <div class="text-center text-[11px] font-semibold text-[#5F6F62] py-1">{label}</div>
          )}
        </For>
      </div>

      <div class="grid grid-cols-7 gap-1">
        <For each={cells()}>
          {(cell) => {
            if (!cell) return <div class="min-h-[86px] rounded-lg bg-slate-50/40" />;
            const holiday = () => holidayMap().get(cell.key);
            const isWeekend = () => weekendSet().has(cell.weekday);
            const isOffDay = () => Boolean(holiday()) || isWeekend();
            const dayOrders = () => (isOffDay() ? [] : ordersByDay().get(cell.key) ?? []);
            const isToday = () => cell.key === todayKey();
            return (
              <div
                class={`min-h-[86px] rounded-lg border p-1.5 flex flex-col gap-1 ${
                  holiday()
                    ? 'bg-rose-50 border-rose-200'
                    : isWeekend()
                    ? 'bg-slate-100 border-slate-200'
                    : 'bg-white border-[#DCE5DD]'
                } ${isToday() ? 'ring-2 ring-matcha-500' : ''}`}
              >
                <div class="flex items-center justify-between gap-1">
                  <span class={`text-xs font-semibold ${holiday() ? 'text-rose-700' : isWeekend() ? 'text-slate-500' : 'text-[#131B14]'}`}>
                    {cell.dayNum}
                  </span>
                  <Show when={holiday()}>
                    <span class="text-[9px] font-semibold text-rose-700 truncate max-w-[52px]" title={holiday()!.name}>
                      Libur
                    </span>
                  </Show>
                </div>
                <Show when={holiday()}>
                  <div class="text-[9px] leading-tight text-rose-700 line-clamp-2" title={holiday()!.name}>
                    {holiday()!.name}
                  </div>
                </Show>
                <For each={dayOrders().slice(0, 3)}>
                  {(o) => (
                    <button
                      type="button"
                      onClick={() => navigate(`/orders/${o.id}`)}
                      class={`text-left text-[9px] font-semibold px-1 py-0.5 rounded truncate ${
                        o.paused_at ? 'bg-amber-100 text-amber-800' : 'bg-matcha-100 text-matcha-800'
                      }`}
                      title={`${o.code} • ${o.estimated_days} hari kerja${o.paused_at ? ' (dijeda)' : ''}`}
                    >
                      <Show when={o.paused_at}>
                        <Pause class="inline w-2.5 h-2.5 mr-0.5" />
                      </Show>
                      {o.code}
                    </button>
                  )}
                </For>
                <Show when={dayOrders().length > 3}>
                  <span class="text-[9px] text-[#5F6F62]">+{dayOrders().length - 3} lagi</span>
                </Show>
              </div>
            );
          }}
        </For>
      </div>

      <div class="flex flex-wrap items-center gap-3 mt-3 text-[11px] text-[#5F6F62]">
        <span class="inline-flex items-center gap-1"><span class="w-3 h-3 rounded bg-slate-100 border border-slate-300" /> Akhir pekan</span>
        <span class="inline-flex items-center gap-1"><span class="w-3 h-3 rounded bg-rose-50 border border-rose-300" /> Libur nasional</span>
        <span class="inline-flex items-center gap-1"><span class="w-3 h-3 rounded bg-matcha-100 border border-matcha-300" /> Pesanan diproses</span>
        <span class="inline-flex items-center gap-1"><span class="w-3 h-3 rounded bg-amber-100 border border-amber-300" /> Pesanan dijeda</span>
      </div>
      <Show when={holidayMap().size > 0}>
        <Text variant="caption" class="mt-2 block">
          Libur nasional dihitung otomatis; cuti bersama tidak dihitung.
        </Text>
      </Show>
    </AdaptiveCard>
  );
}
