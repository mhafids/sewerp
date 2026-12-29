import { afterEach, describe, expect, it, vi } from 'vitest';
import { formatRupiah, parseRupiahInput } from '@/shared/utils/currency';
import { formatDateIndo, formatDateTimeIndo, formatRelativeDeadline } from '@/shared/utils/date';
import { formatOrderNumberDisplay, validateOrderNumber } from '@/shared/utils/orderNumber';
import { generatePriceListCode, PRICE_LIST_CODE_REGEX } from '@/shared/utils/priceListCode';
import { generateWaBillingText } from '@/shared/utils/waTemplates';
import { cn } from '@/shared/utils/cn';
import { haptics } from '@/shared/utils/haptics';

describe('currency utils', () => {
  it('formats positive, negative, zero, bigint, and invalid amounts safely', () => {
    expect(formatRupiah(1250000)).toContain('1.250.000');
    expect(formatRupiah(-1000)).toBe('-Rp 1.000');
    expect(formatRupiah(0)).toBe('Rp 0');
    expect(formatRupiah(12345n)).toContain('12.345');
    expect(formatRupiah(Number.NaN)).toBe('Rp 0');
    expect(formatRupiah(Number.POSITIVE_INFINITY)).toBe('Rp 0');
  });

  it('parses rupiah input by stripping non-digits', () => {
    expect(parseRupiahInput('Rp 12.500')).toBe(12500);
    expect(parseRupiahInput('abc')).toBe(0);
    expect(parseRupiahInput('')).toBe(0);
  });
});

describe('date utils', () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it('returns fallback for empty/invalid dates and formats valid dates', () => {
    expect(formatDateIndo(null)).toBe('-');
    expect(formatDateIndo('')).toBe('-');
    expect(formatDateIndo('not-a-date')).toBe('-');
    expect(formatDateIndo('2026-12-06T10:00:00Z')).toContain('2026');

    expect(formatDateTimeIndo(undefined)).toBe('-');
    expect(formatDateTimeIndo('invalid')).toBe('-');
    expect(formatDateTimeIndo('2026-12-06T10:00:00Z')).toContain('2026');
  });

  it('computes overdue, today, urgent, and non-urgent deadlines', () => {
    const base = new Date(2026, 11, 28, 12, 0, 0);
    vi.useFakeTimers();
    vi.setSystemTime(base);
    const dateWithOffset = (days: number) => {
      const d = new Date(2026, 11, 28, 0, 0, 0);
      d.setDate(d.getDate() + days);
      return d.toISOString();
    };

    expect(formatRelativeDeadline(dateWithOffset(-2))).toEqual({
      label: 'Lewat 2 Hari',
      isUrgent: true,
      isOverdue: true,
    });
    expect(formatRelativeDeadline(dateWithOffset(0))).toEqual({
      label: 'Hari Ini',
      isUrgent: true,
      isOverdue: false,
    });
    expect(formatRelativeDeadline(dateWithOffset(3))).toEqual({
      label: '3 Hari Lagi',
      isUrgent: true,
      isOverdue: false,
    });
    expect(formatRelativeDeadline(dateWithOffset(5))).toEqual({
      label: '5 Hari Lagi',
      isUrgent: false,
      isOverdue: false,
    });
    expect(formatRelativeDeadline('')).toEqual({
      label: '-',
      isUrgent: false,
      isOverdue: false,
    });
    expect(formatRelativeDeadline('invalid-date')).toEqual({
      label: '-',
      isUrgent: false,
      isOverdue: false,
    });
  });
});

describe('order number utils', () => {
  it('accepts 10-char Crockford Base32 and rejects invalid characters/lengths', () => {
    expect(validateOrderNumber('0123456789')).toBe(true);
    expect(validateOrderNumber('ABCDEFGHJK')).toBe(true);
    expect(validateOrderNumber('abcdefghjk')).toBe(false);
    expect(validateOrderNumber('ABCDEFGHJI')).toBe(false);
    expect(validateOrderNumber('ABCDEFGHJL')).toBe(false);
    expect(validateOrderNumber('ABCDEFGHJO')).toBe(false);
    expect(validateOrderNumber('ABCDEFGHJU')).toBe(false);
    expect(validateOrderNumber('SHORT')).toBe(false);
    expect(validateOrderNumber('01234567890')).toBe(false);
    expect(validateOrderNumber('')).toBe(false);
  });

  it('formats display with hash and uppercase, or empty for falsy', () => {
    expect(formatOrderNumberDisplay('abc123')).toBe('#ABC123');
    expect(formatOrderNumberDisplay('')).toBe('');
  });
});

describe('price list code', () => {
  it('generates PL + Base32 codes matching contract', () => {
    const code = generatePriceListCode(new Date('2026-12-05T10:00:00Z'));
    expect(code).toMatch(PRICE_LIST_CODE_REGEX);
    expect(code).toMatch(/^PL[0-9A-Z]+$/);
  });

  it('never uses negative or non-finite random input (crypto path)', () => {
    for (let i = 0; i < 20; i++) {
      expect(generatePriceListCode()).toMatch(PRICE_LIST_CODE_REGEX);
    }
  });
});

describe('WhatsApp billing template', () => {
  it('renders DP request when unpaid and default bank data', () => {
    const text = generateWaBillingText({
      orderNumber: 'ORD123',
      customerName: 'Budi',
      totalAmount: 200000,
      paidAmount: 0,
      deadline: '2026-12-30T00:00:00Z',
    });
    expect(text).toContain('*#ORD123*');
    expect(text).toContain('Rp 200.000');
    expect(text).toContain('Rp 100.000');
    expect(text).toContain('BCA');
    expect(text).toContain('123-456-7890');
    expect(text).toContain('Konveksi SewERP');
  });

  it('renders pelunasan reminder after partial payment and clamps overpayment', () => {
    const text = generateWaBillingText({
      orderNumber: 'ORD124',
      customerName: 'Siti',
      totalAmount: 150000,
      paidAmount: 100000,
      deadline: '2026-12-30T00:00:00Z',
      bankName: 'Mandiri',
      accountNumber: '999',
      accountHolder: 'CV Contoh',
    });
    expect(text).toContain('Rp 50.000');
    expect(text).toContain('pelunasan');
    expect(text).toContain('Mandiri');
    expect(text).toContain('CV Contoh');

    const overpaid = generateWaBillingText({
      orderNumber: 'ORD125',
      customerName: 'Siti',
      totalAmount: 100000,
      paidAmount: 200000,
      deadline: '',
    });
    expect(overpaid).toContain('Rp 0');
    expect(overpaid).not.toContain('Sisa Tagihan  : *-');
  });
});

describe('cn and haptics', () => {
  it('merges conflicting tailwind classes and ignores falsy values', () => {
    expect(cn('p-2', false, undefined, 'p-4', 'text-sm')).toBe('p-4 text-sm');
  });

  it('calls navigator.vibrate patterns when supported and fails silently otherwise', () => {
    const vibrate = vi.fn();
    const original = navigator.vibrate;
    Object.defineProperty(navigator, 'vibrate', { value: vibrate, configurable: true });
    haptics.light();
    haptics.success();
    haptics.warning();
    expect(vibrate).toHaveBeenNthCalledWith(1, 20);
    expect(vibrate).toHaveBeenNthCalledWith(2, [40, 20, 40]);
    expect(vibrate).toHaveBeenNthCalledWith(3, [60, 40, 60]);
    Object.defineProperty(navigator, 'vibrate', { value: original, configurable: true });

    Object.defineProperty(navigator, 'vibrate', { value: undefined, configurable: true });
    expect(() => haptics.light()).not.toThrow();
  });
});
