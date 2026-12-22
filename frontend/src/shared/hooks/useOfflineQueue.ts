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
  payload: unknown;
  timestamp: number;
}

const STORAGE_KEY = 'sewerp_offline_queue';
const OFFLINE_QUEUE_AAD = 'sewerp:offline:queue';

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
    // ignore storage errors
  }
}

const [queueLength, setQueueLength] = createSignal(0);
const [isOnline, setIsOnline] = createSignal(
  typeof navigator !== 'undefined' ? navigator.onLine : true
);

if (typeof window !== 'undefined') {
  void loadQueue().then((items) => setQueueLength(items.length));
  window.addEventListener('online', () => {
    setIsOnline(true);
    void offlineQueue.sync();
  });
  window.addEventListener('offline', () => {
    setIsOnline(false);
  });
}

export const offlineQueue = {
  isOnline,
  queueLength,

  async enqueue(action: Omit<OfflineAction, 'id' | 'timestamp'>) {
    const item: OfflineAction = {
      ...action,
      id: Math.random().toString(36).substring(2, 9),
      timestamp: Date.now(),
    };
    const current = await loadQueue();
    current.push(item);
    await saveQueue(current);
    setQueueLength(current.length);
  },

  async sync() {
    if (typeof navigator !== 'undefined' && !navigator.onLine) return;
    const current = await loadQueue();
    if (current.length === 0) return;

    const remaining: OfflineAction[] = [];
    for (const item of current) {
      try {
        await apiClient(item.endpoint, {
          method: 'POST',
          body: JSON.stringify(item.payload),
        });
      } catch {
        remaining.push(item);
      }
    }

    await saveQueue(remaining);
    setQueueLength(remaining.length);
  },
};

export function useOfflineQueue() {
  return offlineQueue;
}
