const BASE32_DIGITS = '0123456789ABCDEFGHIJKLMNOPQRSTUV';

/**
 * Encode payload angka menjadi Base32 numeric (0-9, A-V).
 * Dipakai untuk order code: ORD + Base32(YYYYMMDD + 1 digit seq + 5 digit random).
 */
export function encodeOrderCodePayload(payloadDigits: string): string {
  let n = BigInt(payloadDigits);
  if (n <= 0n) return BASE32_DIGITS.charAt(0);
  let out = '';
  while (n > 0n) {
    out = BASE32_DIGITS[Number(n % 32n)] + out;
    n /= 32n;
  }
  return out;
}

function padDigits(value: number, length: number): string {
  return String(Math.max(0, Math.floor(value)))
    .padStart(length, '0')
    .slice(-length);
}

function datePartsUTC(date: Date): { yyyy: string; mm: string; dd: string } {
  return {
    yyyy: String(date.getUTCFullYear()).padStart(4, '0'),
    mm: padDigits(date.getUTCMonth() + 1, 2),
    dd: padDigits(date.getUTCDate(), 2),
  };
}

/**
 * Order code: `ORD` + Base32(YYYYMMDD + 1 digit seq + 5 digit random).
 * Payload 14 digit dikodekan Base32 numeric menjadi 9-10 karakter.
 * Karena payload menaik per tanggal + seq, kode terurut kronologis per hari.
 *
 * @param date   Tanggal order (bagian tanggal dibaca dalam UTC).
 * @param seq    1 digit sequence (0-9), mis. digit ke-{seq} order hari itu.
 * @param random 5 digit random (0-99999).
 */
export function generateOrderCode(date: Date | string, seq = 0, random?: number): string {
  const resolved = typeof date === 'string' ? new Date(date) : date;
  if (Number.isNaN(resolved.getTime())) {
    throw new Error('Tanggal order code tidak valid');
  }
  const { yyyy, mm, dd } = datePartsUTC(resolved);
  const seqDigit = padDigits(seq, 1).slice(-1);
  const randomDigits = padDigits(random ?? Math.floor(Math.random() * 100000), 5);
  const payload = `${yyyy}${mm}${dd}${seqDigit}${randomDigits}`;
  return `ORD${encodeOrderCodePayload(payload)}`;
}

export const TR_ORDER_CODE_REGEX = /^TR[0-9A-V]+$/;

/**
 * Transaction / Order code: `TR` + Base32(YYYYMMDD + 1 digit seq + 5 digit random).
 */
export function generateTrOrderCode(date: Date | string = new Date(), seq = 0, random?: number): string {
  const resolved = typeof date === 'string' ? new Date(date) : date;
  if (Number.isNaN(resolved.getTime())) {
    throw new Error('Tanggal order code tidak valid');
  }
  const { yyyy, mm, dd } = datePartsUTC(resolved);
  const seqDigit = padDigits(seq, 1).slice(-1);
  const randomDigits = padDigits(random ?? Math.floor(Math.random() * 100000), 5);
  const payload = `${yyyy}${mm}${dd}${seqDigit}${randomDigits}`;
  return `TR${encodeOrderCodePayload(payload)}`;
}
