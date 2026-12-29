import { createSignal } from 'solid-js';
import { apiClient } from '@/shared/APIs/client';
import {
  decryptSensitiveJson,
  encryptSensitiveJson,
  isEncryptedEnvelope,
  type EncryptedEnvelope,
} from '@/shared/utils/crypto';

export interface OfflineAction {
  id: string;
  type: string;
  endpoint: string;
  method?: 'POST' | 'PUT' | 'PATCH' | 'DELETE';
  payload: unknown;
  timestamp: number;
}

const STORAGE_KEY = 'sewerp_offline_queue';
const OFFLINE_QUEUE_AAD = 'sewerp:offline:queue';

let operationQueue: Promise<unknown> = Promise.resolve();

function withQueueLock<T>(task: () => Promise<T>): Promise<T> {
  const next = operationQueue.then(task, task);
  operationQueue = next.then(
    () => undefined,
    () => undefined
  );
  return next;
}

function generateQueueId(): string {
  if (typeof globalThis.crypto !== 'undefined' && typeof globalThis.crypto.randomUUID === 'function') {
    return globalThis.crypto.randomUUID();
  }
  return `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`;
}

async function loadQueue(): Promise<OfflineAction[]> {
  if (typeof localStorage === 'undefined') return [];
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw) as unknown;
    if (isEncryptedEnvelope(parsed)) {
      const decrypted = await decryptSensitiveJson<OfflineAction[]>(parsed, OFFLINE_QUEUE_AAD);
      return Array.isArray(decrypted) ? decrypted : [];
    }
    return [];
  } catch {
    return [];
  }
}

async function saveQueue(queue: OfflineAction[]): Promise<void> {
  if (typeof localStorage === 'undefined') return;
  try {
    if (queue.length === 0) {
      localStorage.removeItem(STORAGE_KEY);
      return;
    }
    const envelope: EncryptedEnvelope = await encryptSensitiveJson(queue, OFFLINE_QUEUE_AAD);
    localStorage.setItem(STORAGE_KEY, JSON.stringify(envelope));
  } catch {
    throw new Error('Gagal menyimpan antrean offline.');
  }
}

const [queueLength, setQueueLength] = createSignal(0);
const [isOnline, setIsOnline] = createSignal(typeof navigator !== 'undefined' ? navigator.onLine : true);

if (typeof window !== 'undefined') {
  void loadQueue().then((items) => setQueueLength(items.length));
  window.addEventListener('online', () => {
    setIsOnline(true);
    void offlineQueue.sync().catch(() => undefined);
  });
  window.addEventListener('offline', () => {
    setIsOnline(false);
  });
}

export const offlineQueue = {
  isOnline,
  queueLength,

  async enqueue(action: Omit<OfflineAction, 'id' | 'timestamp'>) {
    return withQueueLock(async () => {
      const item: OfflineAction = {
        ...action,
        id: generateQueueId(),
        timestamp: Date.now(),
      };
      const current = await loadQueue();
      current.push(item);
      await saveQueue(current);
      setQueueLength(current.length);
      return item;
    });
  },

  async sync() {
    if (typeof navigator !== 'undefined' && !navigator.onLine) return;
    return withQueueLock(async () => {
      const current = await loadQueue();
      if (current.length === 0) return;

      const remaining: OfflineAction[] = [];
      for (const item of current) {
        try {
          await apiClient(item.endpoint, {
            method: item.method ?? 'POST',
            ...(item.payload === undefined ? {} : { body: JSON.stringify(item.payload) }),
          });
        } catch {
          remaining.push(item);
        }
      }

      await saveQueue(remaining);
      setQueueLength(remaining.length);
    });
  },
};

export function useOfflineQueue() {
  return offlineQueue;
}
