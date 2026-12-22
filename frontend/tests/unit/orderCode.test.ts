import { describe, expect, it } from 'vitest';
import { encodeOrderCodePayload, generateOrderCode } from '@/shared/utils/orderCode';

describe('Order Code (ORD + Base32)', () => {
  it('menghasilkan format ORD + Base32 numeric', () => {
    const code = generateOrderCode('2026-12-06T10:00:00+07:00', 1, 84210);
    expect(code).toMatch(/^ORD[0-9A-V]{9,10}$/);
  });

  it('deterministik untuk input yang sama', () => {
    const a = generateOrderCode('2026-12-03T16:00:00+07:00', 1, 84210);
    const b = generateOrderCode('2026-12-03T16:00:00+07:00', 1, 84210);
    expect(a).toBe(b);
    expect(a).toBe(generateOrderCode(new Date('2026-12-03T09:00:00.000Z'), 1, 84210));
  });

  it('payload 14 digit = YYYYMMDD + seq + random', () => {
    // 20261206 + 1 + 84210 -> "20261206184210"
    const encoded = encodeOrderCodePayload('20261206184210');
    expect(encoded).toMatch(/^[0-9A-V]+$/);
    // decode balik harus menghasilkan payload yang sama
    let n = 0n;
    for (const ch of encoded) {
      n = n * 32n + BigInt('0123456789ABCDEFGHIJKLMNOPQRSTUV'.indexOf(ch));
    }
    expect(n.toString()).toBe('20261206184210');
  });

  it('kode untuk seq lebih besar pada hari yang sama terurut naik', () => {
    const early = generateOrderCode('2026-12-06T08:00:00+07:00', 3, 50000);
    const late = generateOrderCode('2026-12-06T08:00:00+07:00', 7, 12345);
    expect(late > early).toBe(true);
  });

  it('random di luar rentang di-clamp ke 5 digit', () => {
    const tooBig = generateOrderCode('2026-12-06', 0, 123456);
    expect(tooBig).toMatch(/^ORD[0-9A-V]{9,10}$/);
    const negative = generateOrderCode('2026-12-06', 0, -7);
    expect(negative).toMatch(/^ORD[0-9A-V]{9,10}$/);
  });

  it('melempar error untuk tanggal tidak valid', () => {
    expect(() => generateOrderCode('bukan-tanggal', 0, 1)).toThrow();
  });
});
