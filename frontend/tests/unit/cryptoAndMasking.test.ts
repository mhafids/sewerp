import { beforeEach, describe, expect, it } from 'vitest';
import {
  decryptSensitiveJson,
  encryptSensitiveJson,
  isEncryptedEnvelope,
  maskSensitiveValue,
  redactSensitiveFields,
} from '@/shared/utils/crypto';
import { offlineQueue } from '@/shared/hooks/useOfflineQueue';

describe('AES-256-GCM Sensitive Data Encryption & Redaction', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it('encrypts and decrypts sensitive JSON round-trip with AAD context binding', async () => {
    const secretPayload = {
      payment_id: 'pay-uuid-123456',
      payment_link_url: 'https://pay.belibayar.id/pay/secret-uuid',
      amount: 50000,
    };

    const envelope = await encryptSensitiveJson(secretPayload, 'sewerp:belibayar:audit');
    expect(isEncryptedEnvelope(envelope)).toBe(true);
    expect(envelope.alg).toBe('AES-256-GCM');
    expect(envelope.ct).not.toContain('secret-uuid');

    const decrypted = await decryptSensitiveJson<typeof secretPayload>(
      envelope,
      'sewerp:belibayar:audit'
    );
    expect(decrypted).toEqual(secretPayload);
  });

  it('produces different ciphertexts for identical plaintexts (unique random IV)', async () => {
    const payload = { token: 'abc-123' };
    const env1 = await encryptSensitiveJson(payload, 'sewerp:test');
    const env2 = await encryptSensitiveJson(payload, 'sewerp:test');
    expect(env1.iv).not.toBe(env2.iv);
    expect(env1.ct).not.toBe(env2.ct);
  });

  it('rejects decryption when AAD context does not match (Security)', async () => {
    const envelope = await encryptSensitiveJson({ secret: 'top' }, 'sewerp:belibayar:audit');
    await expect(decryptSensitiveJson(envelope, 'sewerp:wrong:context')).rejects.toThrow();
  });

  it('rejects tampered ciphertext (GCM authentication tag check)', async () => {
    const envelope = await encryptSensitiveJson({ amount: 50000 }, 'sewerp:belibayar:audit');
    const tampered = {
      ...envelope,
      ct: envelope.ct.slice(0, -2) + (envelope.ct.endsWith('AA') ? 'BB' : 'AA'),
    };
    await expect(decryptSensitiveJson(tampered, 'sewerp:belibayar:audit')).rejects.toThrow();
  });

  it('masks sensitive values and redacts nested sensitive fields', () => {
    expect(maskSensitiveValue('https://pay.belibayar.id/pay/12345678', 6)).toBe('••••345678');

    const raw = {
      order_id: 'INV-001',
      'X-Api-Key': 'sk_live_super_secret_key',
      nested: {
        payment_link_url: 'https://pay.belibayar.id/pay/abc123',
        reference_number: 'TRF-99887766',
        safe_field: 'ok',
      },
    };

    const redacted = redactSensitiveFields(raw);
    expect(redacted.order_id).toBe('INV-001');
    expect(redacted['X-Api-Key']).not.toContain('sk_live_super_secret_key');
    expect(redacted.nested.payment_link_url).not.toContain('https://pay.belibayar.id');
    expect(redacted.nested.reference_number).not.toContain('TRF-998877');
    expect(redacted.nested.safe_field).toBe('ok');
  });

  it('stores offlineQueue items encrypted in localStorage (no plain text)', async () => {
    await offlineQueue.enqueue({
      type: 'record_payment',
      endpoint: '/api/v1/billing/payments',
      payload: { order_id: 'ord-1', reference_number: 'SECRET-REF-999' },
    });

    const rawStored = localStorage.getItem('sewerp_offline_queue');
    expect(rawStored).toBeTruthy();
    expect(rawStored).not.toContain('SECRET-REF-999');
    const parsed = JSON.parse(rawStored!);
    expect(isEncryptedEnvelope(parsed)).toBe(true);
  });
});
