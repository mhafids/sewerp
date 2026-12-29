import { apiClient } from '@/shared/APIs/client';
import { API_ENDPOINTS } from '@/shared/APIs/endpoints';
import { QcCheckResult, DefectItem, QcDisposition } from '../types/qc.types';
import { ProductionJob } from '@/modules/production/types/production.types';

export const qcService = {
  async getQueue(): Promise<ProductionJob[]> {
    const res = await apiClient<ProductionJob[]>(API_ENDPOINTS.QC_QUEUE, {
      method: 'GET',
    });
    return res.data;
  },

  async submitCheck(payload: {
    production_id: string;
    quantity_checked: number;
    quantity_passed: number;
    quantity_failed: number;
    disposition: QcDisposition;
    rework_target_stage?: string | undefined;
    notes?: string | undefined;
    defects?: DefectItem[] | undefined;
  }): Promise<QcCheckResult> {
    const res = await apiClient<QcCheckResult>(API_ENDPOINTS.QC_CHECKS, {
      method: 'POST',
      body: JSON.stringify({
        inspection: {
          production_id: payload.production_id,
          metrics: {
            quantity_checked: payload.quantity_checked,
            quantity_passed: payload.quantity_passed,
            quantity_failed: payload.quantity_failed,
          },
          disposition: {
            status: payload.disposition,
            rework_target_stage: payload.rework_target_stage,
          },
          notes: payload.notes,
          defects: payload.defects,
        },
      }),
    });
    return res.data;
  },
};
