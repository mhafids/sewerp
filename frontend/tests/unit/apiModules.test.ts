import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { at } from '@/shared/utils/at';

vi.mock('@/shared/APIs/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/shared/APIs/client')>();
  return { ...actual, apiClient: vi.fn(), getAccessToken: vi.fn() };
});

import { apiClient, getAccessToken } from '@/shared/APIs/client';
import { API_ENDPOINTS } from '@/shared/APIs/endpoints';
import { ProblemDetailsException } from '@/shared/APIs/types';
import {
  deleteSiteLogo,
  fetchPublicSiteSettings,
  fetchSiteSettings,
  updateSiteSettings,
  uploadSiteLogo,
} from '@/shared/APIs/site-settings/site-settings.api';
import {
  fetchNotifications,
  markAllNotificationsRead,
  markNotificationRead,
} from '@/shared/APIs/notifications/notifications.api';
import { fetchSidebarMenu } from '@/shared/APIs/navigation/navigation.api';
import { downloadReportXlsx, fetchDashboardReport, fetchReportPreview } from '@/shared/APIs/reporting/reporting.api';
import { productionService } from '@/modules/production/services/production.service';
import { qcService } from '@/modules/qc/services/qc.service';
import { offlineQueue } from '@/shared/hooks/useOfflineQueue';

const apiClientMock = vi.mocked(apiClient);
const getAccessTokenMock = vi.mocked(getAccessToken);

describe('site settings API and validation', () => {
  beforeEach(() => {
    apiClientMock.mockReset();
  });

  it('fetches public/private settings and deletes a logo', async () => {
    apiClientMock.mockResolvedValueOnce({ data: { company_name: 'Publik' } as never });
    await expect(fetchPublicSiteSettings()).resolves.toEqual({ company_name: 'Publik' });
    expect(apiClientMock).toHaveBeenCalledWith(API_ENDPOINTS.SITE_SETTINGS_PUBLIC, {
      method: 'GET',
      requiresAuth: false,
    });

    apiClientMock.mockResolvedValueOnce({ data: { company_name: 'Private' } as never });
    await expect(fetchSiteSettings()).resolves.toEqual({ company_name: 'Private' });
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.SITE_SETTINGS, { method: 'GET' });

    apiClientMock.mockResolvedValueOnce({ data: { company_name: 'Deleted' } as never });
    await expect(deleteSiteLogo('wide')).resolves.toEqual({ company_name: 'Deleted' });
    expect(apiClientMock).toHaveBeenCalledWith(API_ENDPOINTS.SITE_SETTINGS_LOGO('wide'), {
      method: 'DELETE',
    });
  });

  it('rejects invalid update payloads before calling API and sends valid payload', async () => {
    await expect(updateSiteSettings({ company_name: '' } as never)).rejects.toBeInstanceOf(ProblemDetailsException);
    await expect(updateSiteSettings({ company_name: 'Valid', unknown_field: true } as never)).rejects.toMatchObject({
      problem: { status: 422, title: 'Validasi Pengaturan Gagal' },
    });
    expect(apiClientMock).not.toHaveBeenCalled();

    apiClientMock.mockResolvedValueOnce({ data: { company_name: 'PT Baru' } as never });
    await expect(updateSiteSettings({ company_name: '  PT Baru  ', email: '' } as never)).resolves.toEqual({
      company_name: 'PT Baru',
    });
    const [, options] = at(apiClientMock.mock.calls, 0)!;
    expect(options?.method).toBe('PUT');
    expect(JSON.parse(String(options?.body))).toMatchObject({ company_name: 'PT Baru' });
  });

  it('validates logo size/mime and uploads valid logo as FormData', async () => {
    await expect(uploadSiteLogo('wide', new File([], 'empty.png', { type: 'image/png' }))).rejects.toMatchObject({
      problem: { title: 'Ukuran Logo Tidak Valid' },
    });
    const big = new File(['x'], 'big.png', { type: 'image/png' });
    Object.defineProperty(big, 'size', { value: 2 * 1024 * 1024 + 1 });
    await expect(uploadSiteLogo('wide', big)).rejects.toMatchObject({
      problem: { title: 'Ukuran Logo Tidak Valid' },
    });
    await expect(
      uploadSiteLogo('wide', new File(['x'], 'evil.exe', { type: 'application/x-msdownload' }))
    ).rejects.toMatchObject({ problem: { title: 'Format Logo Tidak Didukung' } });
    expect(apiClientMock).not.toHaveBeenCalled();

    apiClientMock.mockResolvedValueOnce({ data: { company_name: 'Logo' } as never });
    const valid = new File(['png'], 'logo.png', { type: 'image/png' });
    await expect(uploadSiteLogo('wide', valid)).resolves.toEqual({ company_name: 'Logo' });
    const [url, options] = at(apiClientMock.mock.calls, 0)!;
    expect(url).toBe(API_ENDPOINTS.SITE_SETTINGS_LOGO('wide'));
    expect(options?.method).toBe('POST');
    expect(options?.body).toBeInstanceOf(FormData);
  });
});

describe('notifications, navigation, reporting, production, and QC APIs', () => {
  beforeEach(() => {
    apiClientMock.mockReset();
    getAccessTokenMock.mockReset();
  });

  afterEach(() => {
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it('notifications endpoints return payloads and fallback defaults when data is missing', async () => {
    apiClientMock.mockResolvedValueOnce({ data: { items: [], unread_count: 3 } });
    await expect(fetchNotifications()).resolves.toEqual({ items: [], unread_count: 3 });
    apiClientMock.mockResolvedValueOnce({ data: undefined } as never);
    await expect(fetchNotifications()).resolves.toEqual({ items: [], unread_count: 0 });

    apiClientMock.mockResolvedValueOnce({ data: { unread_count: 2 } });
    await expect(markNotificationRead('n-1')).resolves.toEqual({ unread_count: 2 });
    apiClientMock.mockResolvedValueOnce({ data: undefined } as never);
    await expect(markNotificationRead('n-2')).resolves.toEqual({ unread_count: 0 });

    apiClientMock.mockResolvedValueOnce({ data: { updated_count: 5, unread_count: 0 } });
    await expect(markAllNotificationsRead()).resolves.toEqual({ updated_count: 5, unread_count: 0 });
    apiClientMock.mockResolvedValueOnce({ data: undefined } as never);
    await expect(markAllNotificationsRead()).resolves.toEqual({ updated_count: 0, unread_count: 0 });
  });

  it('navigation API returns server-provided payload', async () => {
    apiClientMock.mockResolvedValueOnce({ data: { brandTitle: 'SewERP', sections: [] } as never });
    await expect(fetchSidebarMenu()).resolves.toEqual({ brandTitle: 'SewERP', sections: [] });
  });

  it('reporting queries pass normalized params and defaults', async () => {
    apiClientMock.mockResolvedValueOnce({ data: { period: 'monthly' } as never });
    await fetchDashboardReport();
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.REPORTING_DASHBOARD, {
      method: 'GET',
      params: { period: 'monthly', date: undefined, margin_percent: 30 },
    });

    apiClientMock.mockResolvedValueOnce({ data: { rows: [] } as never });
    await fetchReportPreview({
      type: 'orders',
      status: 'all',
      payment_status: 'all',
      method: 'all',
      search: '  kaos  ',
    });
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.REPORTING_PREVIEW, {
      method: 'GET',
      params: {
        type: 'orders',
        date_from: undefined,
        date_to: undefined,
        status: undefined,
        payment_status: undefined,
        method: undefined,
        customer_id: undefined,
        courier_id: undefined,
        search: 'kaos',
        margin_percent: 30,
        page: 1,
        per_page: 20,
      },
    });
  });

  it('downloadReportXlsx throws on error and triggers browser download on success', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('err', { status: 500 })));
    await expect(downloadReportXlsx({ type: 'finance' })).rejects.toThrow('Gagal mengunduh file laporan XLSX.');

    getAccessTokenMock.mockReturnValue('token-xlsx');
    const blob = new Blob(['xlsx']);
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(blob, {
          status: 200,
          headers: { 'Content-Disposition': 'attachment; filename="laporan-keuangan.xlsx"' },
        })
      )
    );
    vi.stubGlobal('URL', {
      ...URL,
      createObjectURL: vi.fn().mockReturnValue('blob:xlsx'),
      revokeObjectURL: vi.fn(),
    });
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => undefined);
    await downloadReportXlsx({
      type: 'finance',
      status: 'paid',
      payment_status: 'partial',
      method: 'cash',
      customer_id: 'c1',
      courier_id: 'k1',
      search: '  budi ',
      margin_percent: 25,
    });
    expect(clickSpy).toHaveBeenCalledTimes(1);
    expect(URL.revokeObjectURL).toHaveBeenCalledWith('blob:xlsx');
    const fetchCall = at(vi.mocked(fetch).mock.calls, 0);
    expect(String(fetchCall[0])).toContain('search=budi');
    expect(String(fetchCall[0])).toContain('margin_percent=25');
    expect(fetchCall[1]?.headers).toEqual({ Authorization: 'Bearer token-xlsx' });
  });

  it('production service supports online and offline paths', async () => {
    apiClientMock.mockResolvedValue({ data: [] as never });
    await productionService.listJobs({ status: 'queued', stage: 'sewing' });
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.PRODUCTION_JOBS, {
      method: 'GET',
      params: { status: 'queued', stage: 'sewing' },
    });
    await productionService.getMyQueue();
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.MY_QUEUE, { method: 'GET' });

    Object.defineProperty(navigator, 'onLine', { value: true, configurable: true });
    await productionService.advanceStage('job-1', {
      from_stage: 'cutting',
      to_stage: 'sewing',
      quantity_done: 10,
    });
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.PRODUCTION_ADVANCE('job-1'), {
      method: 'PUT',
      body: JSON.stringify({
        stage: { from: 'cutting', to: 'sewing' },
        metrics: { quantity_done: 10, loss_quantity: 0 },
      }),
    });
    await productionService.reportIssue('job-2', 'machine_breakdown', 'rusak');
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.PRODUCTION_ISSUE('job-2'), {
      method: 'POST',
      body: JSON.stringify({ issue: { category: 'machine_breakdown', notes: 'rusak' } }),
    });
    await productionService.resolveIssue('job-2');
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.PRODUCTION_RESOLVE_ISSUE('job-2'), {
      method: 'PUT',
    });

    const enqueueSpy = vi.spyOn(offlineQueue, 'enqueue').mockResolvedValue({} as never);
    Object.defineProperty(navigator, 'onLine', { value: false, configurable: true });
    await productionService.advanceStage('job-off', {
      from_stage: 'sewing',
      to_stage: 'finishing',
      quantity_done: 5,
      loss_quantity: 1,
    });
    expect(enqueueSpy).toHaveBeenCalledWith({
      type: 'ADVANCE_STAGE',
      endpoint: API_ENDPOINTS.PRODUCTION_ADVANCE('job-off'),
      payload: {
        stage: { from: 'sewing', to: 'finishing' },
        metrics: { quantity_done: 5, loss_quantity: 1 },
      },
    });
    await productionService.reportIssue('job-off', 'material_defect', 'kurang');
    expect(enqueueSpy).toHaveBeenLastCalledWith({
      type: 'REPORT_ISSUE',
      endpoint: API_ENDPOINTS.PRODUCTION_ISSUE('job-off'),
      payload: { issue: { category: 'material_defect', notes: 'kurang' } },
    });
    enqueueSpy.mockRestore();
    Object.defineProperty(navigator, 'onLine', { value: true, configurable: true });
  });

  it('QC service lists queue and submits inspection payload', async () => {
    apiClientMock.mockResolvedValueOnce({ data: [{}] as never });
    await qcService.getQueue();
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.QC_QUEUE, { method: 'GET' });

    apiClientMock.mockResolvedValueOnce({ data: { id: 'qc-1' } as never });
    await expect(
      qcService.submitCheck({
        production_id: 'prod-1',
        quantity_checked: 10,
        quantity_passed: 9,
        quantity_failed: 1,
        disposition: 'rework',
        rework_target_stage: 'sewing',
        notes: 'jahitan lepas',
        defects: [{ code: 'A', quantity: 1 } as never],
      })
    ).resolves.toEqual({ id: 'qc-1' });
    expect(apiClientMock).toHaveBeenLastCalledWith(API_ENDPOINTS.QC_CHECKS, {
      method: 'POST',
      body: JSON.stringify({
        inspection: {
          production_id: 'prod-1',
          metrics: { quantity_checked: 10, quantity_passed: 9, quantity_failed: 1 },
          disposition: { status: 'rework', rework_target_stage: 'sewing' },
          notes: 'jahitan lepas',
          defects: [{ code: 'A', quantity: 1 }],
        },
      }),
    });
  });
});
