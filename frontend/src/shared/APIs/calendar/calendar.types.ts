export interface CalendarHoliday {
  date: string;
  name: string;
  type: 'libur_nasional' | 'cuti_bersama' | 'custom' | string;
  source: string;
  is_active: boolean;
  synced_at?: string;
}

export interface CalendarSyncLog {
  id: string;
  year: number;
  source: string;
  status: string;
  total_rows: number;
  message: string;
  synced_at: string;
}

export interface WeekendDaysResponse {
  weekend_days: number[];
}
