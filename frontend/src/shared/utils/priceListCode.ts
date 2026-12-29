export const PRICE_LIST_CODE_REGEX = /^PL[0-9A-Z]+$/;

/**
 * Generates an automatic Price List code with format:
 * PL + Base32(yyyymm + 3-digit random)
 */
export function generatePriceListCode(date: Date = new Date()): string {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, '0');
  const yyyymm = `${year}${month}`;
  let randomValue = Math.floor(Math.random() * 1000);
  if (typeof globalThis.crypto !== 'undefined' && typeof globalThis.crypto.getRandomValues === 'function') {
    const buf = new Uint32Array(1);
    globalThis.crypto.getRandomValues(buf);
    randomValue = (buf[0] ?? 0) % 1000;
  }
  const random3 = String(randomValue).padStart(3, '0');
  const encoded = Number(`${yyyymm}${random3}`).toString(32).toUpperCase();
  return `PL${encoded}`;
}
