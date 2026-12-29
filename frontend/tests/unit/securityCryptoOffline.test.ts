import { beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('@/shared/APIs/client', () => ({
  apiClient: vi.fn(),
}));

import { apiClient as mockedApiClient } from '@/shared/APIs/client';
import {
  decryptSensitiveJson,
  encryptSensitiveJson,
  isEncryptedEnvelope,
  maskSensitiveValue,
  redactSensitiveFields,
  type EncryptedEnvelope,
} from '@/shared/utils/crypto';
import { offlineQueue } from '@/shared/hooks/useOfflineQueue';

const apiClientMock = vi.mocked(mockedApiClient);

describe('crypto edge cases and negative paths', () => {
  it('rejects invalid envelopes and unsupported KDF/tampered values', async () => {
    await expect(decryptSensitiveJson({ v: 1 } as unknown as EncryptedEnvelope, 'ctx')).rejects.toThrow(
      'Format EncryptedEnvelope tidak valid.'
    );

    const envelope = await encryptSensitiveJson({ ok: true }, 'ctx');
    expect(envelope.kdf).toBe('SESSION-KEY');
    expect('salt' in envelope).toBe(false);

    await expect(
      decryptSensitiveJson({ ...envelope, kdf: 'PBKDF2-SHA256' } as unknown as EncryptedEnvelope, 'ctx')
    ).rejects.toThrow('Format EncryptedEnvelope tidak valid.');
    await expect(decryptSensitiveJson({ ...envelope, ct: 'not-valid-base64!!!' }, 'ctx')).rejects.toThrow();
  });

  it('isEncryptedEnvelope rejects malformed shapes', () => {
    expect(isEncryptedEnvelope(null)).toBe(false);
    expect(isEncryptedEnvelope('x')).toBe(false);
    expect(isEncryptedEnvelope({ v: 2, alg: 'AES-256-GCM', iv: '', aad: '', ct: '', kdf: 'SESSION-KEY' })).toBe(false);
    expect(isEncryptedEnvelope({ v: 1, alg: 'AES-256-GCM', iv: '', aad: '', ct: '', kdf: 'session-key' })).toBe(false);
  });

  it('masks short/empty values and redacts arrays/non-string sensitive fields', () => {
    expect(maskSensitiveValue(null)).toBe('-');
    expect(maskSensitiveValue('   ')).toBe('-');
    expect(maskSensitiveValue('1234', 4)).toBe('••••');
    expect(maskSensitiveValue('12345', 4)).toBe('••••2345');
    expect(
      redactSensitiveFields({
        items: [{ token: 'abcdefgh' }, null, 'plain'],
        password: 123456,
        nested: { phone: null, email: 'a@b.c', safe: 1 },
      })
    ).toEqual({
      items: [{ token: '••••efgh' }, null, 'plain'],
      password: '[REDACTED]',
      nested: { phone: '[REDACTED]', email: '••••@b.c', safe: 1 },
    });
    expect(redactSensitiveFields(null as unknown as Record<string, unknown>)).toBeNull();
    expect(redactSensitiveFields('text')).toBe('text');
  });
});

describe('offline queue positive and negative paths', () => {
  beforeEach(async () => {
    apiClientMock.mockReset();
    apiClientMock.mockResolvedValue({ data: {} });
    Object.defineProperty(navigator, 'onLine', { value: true, configurable: true });
    await offlineQueue.sync();
    localStorage.clear();
    apiClientMock.mockReset();
    apiClientMock.mockResolvedValue({ data: {} });
  });

  it('enqueues with UUID id, timestamp, method and encrypted payload; sync clears on success', async () => {
    const item = await offlineQueue.enqueue({
      type: 'update_order',
      endpoint: '/api/v1/orders/1',
      method: 'PATCH',
      payload: { note: 'SECRET-NOTE' },
    });
    expect(item.id).toMatch(/^[0-9a-f-]{20,}$/i);
    expect(item.timestamp).toBeGreaterThan(0);
    expect(offlineQueue.queueLength()).toBe(1);
    const raw = localStorage.getItem('sewerp_offline_queue') ?? '';
    expect(raw).not.toContain('SECRET-NOTE');
    expect(isEncryptedEnvelope(JSON.parse(raw))).toBe(true);

    await offlineQueue.sync();
    expect(apiClientMock).toHaveBeenCalledWith('/api/v1/orders/1', {
      method: 'PATCH',
      body: JSON.stringify({ note: 'SECRET-NOTE' }),
    });
    expect(offlineQueue.queueLength()).toBe(0);
    expect(localStorage.getItem('sewerp_offline_queue')).toBeNull();
  });

  it('keeps failed items in queue for retry and defaults to POST', async () => {
    await offlineQueue.enqueue({
      type: 'record_payment',
      endpoint: '/api/v1/payments',
      payload: { amount: 1000 },
    });
    apiClientMock.mockRejectedValueOnce(new Error('offline'));
    await offlineQueue.sync();
    expect(offlineQueue.queueLength()).toBe(1);

    apiClientMock.mockResolvedValueOnce({ data: {} });
    await offlineQueue.sync();
    expect(apiClientMock).toHaveBeenLastCalledWith('/api/v1/payments', {
      method: 'POST',
      body: JSON.stringify({ amount: 1000 }),
    });
    expect(offlineQueue.queueLength()).toBe(0);
  });

  it('does not send while navigator is offline', async () => {
    await offlineQueue.enqueue({
      type: 'x',
      endpoint: '/api/v1/x',
      payload: undefined,
    });
    apiClientMock.mockClear();
    Object.defineProperty(navigator, 'onLine', { value: false, configurable: true });
    await offlineQueue.sync();
    expect(apiClientMock).not.toHaveBeenCalled();
    expect(offlineQueue.queueLength()).toBe(1);
    Object.defineProperty(navigator, 'onLine', { value: true, configurable: true });
  });

  it('ignores corrupted or unknown plaintext storage during sync', async () => {
    localStorage.setItem('sewerp_offline_queue', '{"broken":true}');
    await offlineQueue.sync();
    expect(apiClientMock).not.toHaveBeenCalled();
    expect(offlineQueue.queueLength()).toBe(0);

    localStorage.setItem('sewerp_offline_queue', 'not-json');
    await offlineQueue.sync();
    expect(apiClientMock).not.toHaveBeenCalled();
  });

  it('surfaces storage write failures instead of silently dropping actions', async () => {
    const storagePrototype = Object.getPrototypeOf(localStorage) as Storage;
    const setItemSpy = vi.spyOn(storagePrototype, 'setItem').mockImplementation(() => {
      throw new Error('QuotaExceededError');
    });
    try {
      await expect(offlineQueue.enqueue({ type: 'x', endpoint: '/x', payload: { a: 1 } })).rejects.toThrow(
        'Gagal menyimpan antrean offline.'
      );
    } finally {
      setItemSpy.mockRestore();
    }
  });
});
