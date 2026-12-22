export type StageName = 'cutting' | 'embellishment' | 'sewing' | 'finishing';
export type StageStatus = 'pending' | 'in_progress' | 'blocked' | 'done';
export type JobStatus = 'queued' | 'in_progress' | 'blocked' | 'completed' | 'cancelled';

export interface ProductionJob {
  id: string;
  spk_number: string;
  order_item_id: string;
  order_number_snapshot: string;
  status: JobStatus;
  current_stage: StageName;
  stage_status: StageStatus;
  target_quantity: number;
  completed_quantity: number;
  issue_notes?: string;
  product_name?: string;
  size_breakdown_summary?: string;
  assigned_operator_id?: string;
  started_at?: string;
  completed_at?: string;
  created_at: string;
}
