import { apiClient } from '../client';
import { API_ENDPOINTS } from '../endpoints';
import type { CalendarHoliday, CalendarSyncLog, WeekendDaysResponse } from './calendar.types';

export async function fetchHolidays(year?: number): Promise<CalendarHoliday[]> {
  const res = await apiClient<CalendarHoliday[]>(API_ENDPOINTS.CALENDAR_HOLIDAYS, {
    method: 'GET',
    params: year ? { year } : undefined,
  });
  return res.data ?? [];
}

export async function fetchWeekendDays(): Promise<number[]> {
  const res = await apiClient<WeekendDaysResponse>(API_ENDPOINTS.CALENDAR_WEEKEND_DAYS, {
    method: 'GET',
  });
  return res.data?.weekend_days ?? [];
}

export async function updateWeekendDays(weekendDays: number[]): Promise<number[]> {
  const res = await apiClient<WeekendDaysResponse>(API_ENDPOINTS.CALENDAR_WEEKEND_DAYS, {
    method: 'PUT',
    body: JSON.stringify({ weekend_days: weekendDays }),
  });
  return res.data?.weekend_days ?? [];
}

export async function syncHolidays(year: number): Promise<CalendarSyncLog> {
  const res = await apiClient<CalendarSyncLog>(API_ENDPOINTS.CALENDAR_HOLIDAYS_SYNC, {
    method: 'POST',
    body: JSON.stringify({ year }),
  });
  return res.data;
}
