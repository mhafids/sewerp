import { createMutation, createQuery, type QueryClient } from '@tanstack/solid-query';
import { resolveQueryClient } from '../queryClient';
import {
  fetchHolidays,
  fetchWeekendDays,
  syncHolidays,
  updateWeekendDays,
} from './calendar.api';

export const CALENDAR_QUERY_KEYS = {
  holidays: (year?: number) => ['calendar', 'holidays', year ?? 'all'] as const,
  weekendDays: ['calendar', 'weekend-days'] as const,
};

export function createHolidaysQuery(year: () => number | undefined, customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => ({
      queryKey: CALENDAR_QUERY_KEYS.holidays(year()),
      queryFn: () => fetchHolidays(year()),
      staleTime: 60_000,
    }),
    () => client
  );
}

export function createWeekendDaysQuery(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => ({
      queryKey: CALENDAR_QUERY_KEYS.weekendDays,
      queryFn: fetchWeekendDays,
    }),
    () => client
  );
}

export function createUpdateWeekendDaysMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (days: number[]) => updateWeekendDays(days),
      onSuccess: (days) => {
        client.setQueryData(CALENDAR_QUERY_KEYS.weekendDays, days);
        void client.invalidateQueries({ queryKey: ['calendar'] });
      },
    }),
    () => client
  );
}

export function createSyncHolidaysMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (year: number) => syncHolidays(year),
      onSuccess: () => {
        void client.invalidateQueries({ queryKey: ['calendar'] });
      },
    }),
    () => client
  );
}
