import { apiClient } from '../client';
import { API_ENDPOINTS } from '../endpoints';
import {
  decryptSensitiveJson,
  encryptSensitiveJson,
  isEncryptedEnvelope,
  maskSensitiveValue,
  redactSensitiveFields,
} from '@/shared/utils/crypto';
import type {
  SumopodAuditEventType,
  SumopodAuditLogEntry,
  SumopodDecryptedAuditDetail,
  SumopodQrisMethodCode,
  SumopodQrisPaymentResponse,
} from './billing.types';

const AUDIT_STORAGE_KEY = 'sewerp:sumopod:audit-logs';
const PENDING_QRIS_STORAGE_KEY = 'sewerp:sumopod:pending-qris';
const AUDIT_AAD = 'sewerp:sumopod:audit';
const PENDING_QRIS_AAD = 'sewerp:sumopod:pending';
const MAX_LOCAL_LOGS = 50;

export interface LogSumopodEventInput {
  event: SumopodAuditEventType;
  order_id: string;
  payment_method_type_code?: SumopodQrisMethodCode;
  amount?: number;
  fee?: number;
  net_amount?: number;
  status?: string;
  actor_user_id?: string;
  sensitiveDetail: SumopodDecryptedAuditDetail;
}

function readRawLogs(): SumopodAuditLogEntry[] {
  if (typeof localStorage === 'undefined') return [];
  try {
    const raw = localStorage.getItem(AUDIT_STORAGE_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw) as unknown;
    return Array.isArray(parsed) ? (parsed as SumopodAuditLogEntry[]) : [];
  } catch {
    return [];
  }
}

function writeRawLogs(logs: SumopodAuditLogEntry[]): void {
  if (typeof localStorage === 'undefined') return;
  try {
    localStorage.setItem(AUDIT_STORAGE_KEY, JSON.stringify(logs.slice(0, MAX_LOCAL_LOGS)));
  } catch {
    // ignore storage errors
  }
}

export async function logSumopodPaymentEvent(
  input: LogSumopodEventInput
): Promise<SumopodAuditLogEntry> {
  const sanitizedDetail = redactSensitiveFields({
    ...input.sensitiveDetail,
  });
  // Simpan detail penuh di dalam EncryptedEnvelope AES-256-GCM
  const encryptedPayload = await encryptSensitiveJson(input.sensitiveDetail, AUDIT_AAD);

  const entry: SumopodAuditLogEntry = {
    log_id:
      typeof globalThis.crypto?.randomUUID === 'function'
        ? globalThis.crypto.randomUUID()
        : `sumopod-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
    timestamp: new Date().toISOString(),
    event: input.event,
    order_id: input.order_id,
    payment_method_type_code: input.payment_method_type_code,
    amount: input.amount,
    fee: input.fee,
    net_amount: input.net_amount,
    status: input.status,
    masked_payment_id: input.sensitiveDetail.payment_id
      ? maskSensitiveValue(input.sensitiveDetail.payment_id, 6)
      : undefined,
    masked_link_url: input.sensitiveDetail.payment_link_url
      ? maskSensitiveValue(input.sensitiveDetail.payment_link_url, 8)
      : undefined,
    actor_user_id: input.actor_user_id,
    encrypted_payload: encryptedPayload,
  };

  const existing = readRawLogs();
  writeRawLogs([entry, ...existing]);

  // Best-effort kirim ke backend audit log dengan payload terenkripsi & metadata ter-masking
  try {
    await apiClient(API_ENDPOINTS.AUDIT_LOGS, {
      method: 'POST',
      body: JSON.stringify({
        audit_log: {
          domain: 'billing_sumopod_qris',
          event: entry.event,
          order_id: entry.order_id,
          masked_payment_id: entry.masked_payment_id,
          status: entry.status,
          amount: entry.amount,
          fee: entry.fee,
          net_amount: entry.net_amount,
          encrypted_payload: entry.encrypted_payload,
          redacted_preview: sanitizedDetail,
        },
      }),
    });
  } catch {
    // Audit log lokal terenkripsi tetap tersimpan meskipun backend audit endpoint offline/404
  }

  return entry;
}

export function getSumopodAuditLogs(orderId?: string): SumopodAuditLogEntry[] {
  const all = readRawLogs();
  if (!orderId) return all;
  return all.filter((item) => item.order_id === orderId);
}

export async function decryptSumopodAuditEntry(
  entry: SumopodAuditLogEntry
): Promise<SumopodDecryptedAuditDetail> {
  return decryptSensitiveJson<SumopodDecryptedAuditDetail>(entry.encrypted_payload, AUDIT_AAD);
}

export interface PendingQrisCacheItem extends SumopodQrisPaymentResponse {
  payment_method_type_code: SumopodQrisMethodCode;
  created_at: string;
}

export async function saveEncryptedQrisSession(item: PendingQrisCacheItem): Promise<void> {
  if (typeof localStorage === 'undefined') return;
  try {
    const existing = await loadAllEncryptedQrisSessions();
    const filtered = existing.filter(
      (x) => x.order_id !== item.order_id && new Date(x.expires_at).getTime() > Date.now()
    );
    const envelope = await encryptSensitiveJson([item, ...filtered], PENDING_QRIS_AAD);
    localStorage.setItem(PENDING_QRIS_STORAGE_KEY, JSON.stringify(envelope));
  } catch {
    // ignore storage errors
  }
}

export async function loadAllEncryptedQrisSessions(): Promise<PendingQrisCacheItem[]> {
  if (typeof localStorage === 'undefined') return [];
  try {
    const raw = localStorage.getItem(PENDING_QRIS_STORAGE_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw) as unknown;
    if (!isEncryptedEnvelope(parsed)) return [];
    const items = await decryptSensitiveJson<PendingQrisCacheItem[]>(parsed, PENDING_QRIS_AAD);
    return Array.isArray(items) ? items : [];
  } catch {
    return [];
  }
}

export async function findActivePendingQrisForOrder(
  orderId: string
): Promise<PendingQrisCacheItem | null> {
  const items = await loadAllEncryptedQrisSessions();
  const now = Date.now();
  return (
    items.find(
      (x) =>
        x.order_id === orderId &&
        x.status === 'pending' &&
        new Date(x.expires_at).getTime() > now
    ) ?? null
  );
}
