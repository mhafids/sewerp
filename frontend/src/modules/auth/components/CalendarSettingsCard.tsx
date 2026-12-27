import { createEffect, createSignal, For, Show } from 'solid-js';
import { CalendarDays, RefreshCw, Save } from 'lucide-solid';
import {
  createHolidaysQuery,
  createSyncHolidaysMutation,
  createUpdateWeekendDaysMutation,
  createWeekendDaysQuery,
} from '@/shared/APIs';
import { Button, toast } from '@/shared/components';
import { Input } from '@/shared/components/ui/Input';
import { useAuth } from '@/shared/hooks/useAuth';
import { ProblemDetailsException } from '@/shared/APIs/types';

const DAYS = [
  { value: 0, label: 'Minggu' },
  { value: 1, label: 'Senin' },
  { value: 2, label: 'Selasa' },
  { value: 3, label: 'Rabu' },
  { value: 4, label: 'Kamis' },
  { value: 5, label: 'Jumat' },
  { value: 6, label: 'Sabtu' },
];

export function CalendarSettingsCard() {
  const auth = useAuth();
  const canWrite = () => auth.hasPermission('api.calendar.write');

  const weekendQuery = createWeekendDaysQuery();
  const updateWeekend = createUpdateWeekendDaysMutation();
  const syncMutation = createSyncHolidaysMutation();

  const [selected, setSelected] = createSignal<number[]>([]);
  const [hydrated, setHydrated] = createSignal(false);
  const [syncYear, setSyncYear] = createSignal(new Date().getFullYear());
  const holidaysQuery = createHolidaysQuery(() => syncYear());

  createEffect(() => {
    if (!hydrated() && weekendQuery.data) {
      setSelected([...weekendQuery.data]);
      setHydrated(true);
    }
  });

  const toggleDay = (day: number) => {
    if (!canWrite()) return;
    setSelected((prev) =>
      prev.includes(day) ? prev.filter((d) => d !== day) : [...prev, day].sort((a, b) => a - b)
    );
  };

  const saveWeekend = async () => {
    try {
      const saved = await updateWeekend.mutateAsync(selected());
      setSelected([...saved]);
      toast.success('Hari akhir pekan disimpan. Perkiraan pesanan aktif dihitung ulang.');
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal menyimpan pengaturan akhir pekan.');
    }
  };

  const runSync = async () => {
    const year = syncYear();
    if (!Number.isInteger(year) || year < 2020 || year > 2100) {
      toast.error('Tahun tidak valid.');
      return;
    }
    try {
      const log = await syncMutation.mutateAsync(year);
      toast.success(log.message || `Sinkronisasi libur ${year} berhasil.`);
    } catch (err) {
      if (err instanceof ProblemDetailsException) toast.fromProblemDetails(err.problem);
      else toast.error('Gagal memperbarui libur nasional.');
    }
  };

  return (
    <section class="rounded-2xl border border-slate-200 bg-white p-5 space-y-5">
      <div class="flex items-start justify-between gap-3">
        <div>
          <h2 class="font-semibold text-slate-900 flex items-center gap-2">
            <CalendarDays class="w-4 h-4 text-matcha-600" />
            Kalender Kerja &amp; Libur Nasional
          </h2>
          <p class="text-xs text-slate-500 mt-1">
            Akhir pekan, libur nasional, dan cuti bersama tidak dihitung dalam perkiraan pengerjaan pesanan.
          </p>
        </div>
      </div>

      <div class="space-y-2">
        <div class="text-sm font-medium text-slate-700">Hari Akhir Pekan</div>
        <div class="flex flex-wrap gap-2">
          <For each={DAYS}>
            {(day) => (
              <label
                class={`inline-flex items-center gap-2 px-3 h-9 rounded-lg border text-sm cursor-pointer ${
                  selected().includes(day.value)
                    ? 'border-matcha-400 bg-matcha-50 text-matcha-800 font-semibold'
                    : 'border-slate-300 bg-white text-slate-700'
                } ${!canWrite() ? 'opacity-60 cursor-not-allowed' : ''}`}
              >
                <input
                  type="checkbox"
                  checked={selected().includes(day.value)}
                  disabled={!canWrite()}
                  onChange={() => toggleDay(day.value)}
                  class="w-4 h-4 rounded border-slate-300"
                />
                {day.label}
              </label>
            )}
          </For>
        </div>
        <Show when={canWrite()}>
          <Button
            variant="primary"
            size="sm"
            leftIcon={<Save class="w-4 h-4" />}
            loading={updateWeekend.isPending}
            onClick={() => void saveWeekend()}
          >
            Simpan Akhir Pekan
          </Button>
        </Show>
      </div>

      <div class="border-t border-slate-200 pt-4 space-y-3">
        <div class="flex flex-wrap items-end gap-3">
          <div class="w-36">
            <Input
              label="Tahun Libur"
              type="number"
              min={2020}
              max={2100}
              value={syncYear()}
              onInput={(e) => setSyncYear(Number(e.currentTarget.value) || new Date().getFullYear())}
            />
          </div>
          <Show when={canWrite()}>
            <Button
              variant="outline"
              size="sm"
              leftIcon={<RefreshCw class={`w-4 h-4 ${syncMutation.isPending ? 'animate-spin' : ''}`} />}
              loading={syncMutation.isPending}
              onClick={() => void runSync()}
            >
              Perbarui Libur Nasional
            </Button>
          </Show>
        </div>

        <Show
          when={(holidaysQuery.data ?? []).length > 0}
          fallback={<p class="text-xs text-slate-500">Belum ada data libur untuk tahun ini.</p>}
        >
          <div class="rounded-xl border border-slate-200 divide-y divide-slate-100 max-h-72 overflow-auto">
            <For each={holidaysQuery.data ?? []}>
              {(h) => (
                <div class="flex items-center justify-between gap-3 px-3 py-2 text-xs">
                  <span class="font-mono text-slate-600">{h.date}</span>
                  <span class="flex-1 text-slate-800">{h.name}</span>
                  <span
                    class={`px-2 py-0.5 rounded font-medium ${
                      h.type === 'cuti_bersama'
                        ? 'bg-amber-100 text-amber-800 border border-amber-300'
                        : h.type === 'custom'
                        ? 'bg-slate-100 text-slate-600'
                        : 'bg-rose-50 text-rose-700 border border-rose-200'
                    }`}
                  >
                    {h.type === 'cuti_bersama'
                      ? 'Cuti Bersama'
                      : h.type === 'custom'
                      ? 'Khusus'
                      : 'Libur Nasional'}
                  </span>
                </div>
              )}
            </For>
          </div>
        </Show>
      </div>
    </section>
  );
}
