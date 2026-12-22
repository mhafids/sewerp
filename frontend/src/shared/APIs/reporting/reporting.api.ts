import { apiClient, getAccessToken } from '../client';
import { API_ENDPOINTS } from '../endpoints';
import type {
  DashboardPeriod,
  DashboardReport,
  ReportFilterParams,
  ReportPreviewResult,
} from './reporting.types';

export async function fetchDashboardReport(params?: {
  period?: DashboardPeriod;
  date?: string;
  margin_percent?: number;
}): Promise<DashboardReport> {
  const res = await apiClient<DashboardReport>(API_ENDPOINTS.REPORTING_DASHBOARD, {
    method: 'GET',
    params: {
      period: params?.period ?? 'monthly',
      date: params?.date || undefined,
      margin_percent: params?.margin_percent ?? 30,
    },
  });
  return res.data;
}

export async function fetchReportPreview(
  params: ReportFilterParams
): Promise<ReportPreviewResult> {
  const res = await apiClient<ReportPreviewResult>(API_ENDPOINTS.REPORTING_PREVIEW, {
    method: 'GET',
    params: {
      type: params.type,
      date_from: params.date_from || undefined,
      date_to: params.date_to || undefined,
      status: params.status && params.status !== 'all' ? params.status : undefined,
      payment_status:
        params.payment_status && params.payment_status !== 'all'
          ? params.payment_status
          : undefined,
      method: params.method && params.method !== 'all' ? params.method : undefined,
      customer_id: params.customer_id || undefined,
      courier_id: params.courier_id || undefined,
      search: params.search?.trim() || undefined,
      margin_percent: params.margin_percent ?? 30,
      page: params.page ?? 1,
      per_page: params.per_page ?? 20,
    },
  });
  return res.data;
}

export async function downloadReportXlsx(params: ReportFilterParams): Promise<void> {
  const query = new URLSearchParams();
  query.set('type', params.type);
  if (params.date_from) query.set('date_from', params.date_from);
  if (params.date_to) query.set('date_to', params.date_to);
  if (params.status && params.status !== 'all') query.set('status', params.status);
  if (params.payment_status && params.payment_status !== 'all') {
    query.set('payment_status', params.payment_status);
  }
  if (params.method && params.method !== 'all') query.set('method', params.method);
  if (params.customer_id) query.set('customer_id', params.customer_id);
  if (params.courier_id) query.set('courier_id', params.courier_id);
  if (params.search?.trim()) query.set('search', params.search.trim());
  if (params.margin_percent) query.set('margin_percent', String(params.margin_percent));

  const baseUrl = (import.meta.env.VITE_API_BASE_URL as string | undefined) ?? '';
  const url = `${baseUrl}${API_ENDPOINTS.REPORTING_EXPORT}?${query.toString()}`;
  const token = getAccessToken();
  const res = await fetch(url, {
    method: 'GET',
    headers: token ? { Authorization: `Bearer ${token}` } : {},
  });

  if (!res.ok) {
    throw new Error('Gagal mengunduh file laporan XLSX.');
  }

  const blob = await res.blob();
  const disposition = res.headers.get('Content-Disposition') ?? '';
  const match = disposition.match(/filename="?([^"]+)"?/);
  const filename = match?.[1] ?? `laporan-${params.type}.xlsx`;

  const objectUrl = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = objectUrl;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(objectUrl);
}
