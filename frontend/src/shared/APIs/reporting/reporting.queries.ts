import { createQuery } from '@tanstack/solid-query';
import { fetchDashboardReport, fetchReportPreview } from './reporting.api';
import type { DashboardPeriod, ReportFilterParams } from './reporting.types';

export const REPORTING_QUERY_KEYS = {
  dashboard: (params: { period: DashboardPeriod; date?: string; margin_percent: number }) =>
    ['reporting', 'dashboard', params] as const,
  preview: (params: ReportFilterParams) => ['reporting', 'preview', params] as const,
};

export function createDashboardReportQuery(
  params: () => { period: DashboardPeriod; date?: string; margin_percent: number }
) {
  return createQuery(() => ({
    queryKey: REPORTING_QUERY_KEYS.dashboard(params()),
    queryFn: () => fetchDashboardReport(params()),
    retry: 1,
  }));
}

export function createReportPreviewQuery(params: () => ReportFilterParams) {
  return createQuery(() => ({
    queryKey: REPORTING_QUERY_KEYS.preview(params()),
    queryFn: () => fetchReportPreview(params()),
    retry: 1,
  }));
}
