import { apiClient } from '@/shared/APIs/client';
import { API_ENDPOINTS } from '@/shared/APIs/endpoints';
import { ProductionJob, StageName } from '../types/production.types';
import { offlineQueue } from '@/shared/hooks/useOfflineQueue';

export const productionService = {
  async listJobs(params?: { status?: string; stage?: string }): Promise<ProductionJob[]> {
    const res = await apiClient<ProductionJob[]>(API_ENDPOINTS.PRODUCTION_JOBS, {
      method: 'GET',
      params,
    });
    return res.data;
  },

  async getMyQueue(): Promise<ProductionJob[]> {
    const res = await apiClient<ProductionJob[]>(API_ENDPOINTS.MY_QUEUE, {
      method: 'GET',
    });
    return res.data;
  },

  async advanceStage(
    jobId: string,
    data: {
      from_stage: StageName;
      to_stage: StageName;
      quantity_done: number;
      loss_quantity?: number;
    }
  ): Promise<void> {
    // If offline, buffer locally!
    if (!navigator.onLine) {
      await offlineQueue.enqueue({
        type: 'ADVANCE_STAGE',
        endpoint: API_ENDPOINTS.PRODUCTION_ADVANCE(jobId),
        payload: {
          stage: { from: data.from_stage, to: data.to_stage },
          metrics: {
            quantity_done: data.quantity_done,
            loss_quantity: data.loss_quantity || 0,
          },
        },
      });
      return;
    }

    await apiClient(API_ENDPOINTS.PRODUCTION_ADVANCE(jobId), {
      method: 'PUT',
      body: JSON.stringify({
        stage: { from: data.from_stage, to: data.to_stage },
        metrics: {
          quantity_done: data.quantity_done,
          loss_quantity: data.loss_quantity || 0,
        },
      }),
    });
  },

  async reportIssue(jobId: string, category: string, notes: string): Promise<void> {
    if (!navigator.onLine) {
      await offlineQueue.enqueue({
        type: 'REPORT_ISSUE',
        endpoint: API_ENDPOINTS.PRODUCTION_ISSUE(jobId),
        payload: { issue: { category, notes } },
      });
      return;
    }

    await apiClient(API_ENDPOINTS.PRODUCTION_ISSUE(jobId), {
      method: 'POST',
      body: JSON.stringify({ issue: { category, notes } }),
    });
  },

  async resolveIssue(jobId: string): Promise<void> {
    await apiClient(API_ENDPOINTS.PRODUCTION_RESOLVE_ISSUE(jobId), {
      method: 'PUT',
    });
  },
};
