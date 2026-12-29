export type DefectCategory = 'stitching' | 'sizing' | 'cleanliness' | 'fabric_flaw' | 'color_shade';
export type QcDisposition = 'passed' | 'rework' | 'scrap';

export interface DefectItem {
  category: DefectCategory;
  quantity: number;
  severity: 'minor' | 'major' | 'critical';
  notes?: string | undefined;
  photo_path?: string | undefined;
}

export interface QcCheckResult {
  id: string;
  production_id: string;
  inspector_user_id: string;
  quantity_checked: number;
  quantity_passed: number;
  quantity_failed: number;
  disposition: QcDisposition;
  rework_target_stage?: string;
  notes?: string;
  defects?: DefectItem[];
  created_at: string;
}
