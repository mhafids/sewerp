export const PRICE_LIST_CODE_REGEX = /^PL[0-9A-Z]+$/;

/**
 * Generates an automatic Price List code with format:
 * PL + Base32(yyyymm + 3-digit random)
 */
export function generatePriceListCode(date: Date = new Date()): string {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, '0');
  const yyyymm = `${year}${month}`;
  const random3 = String(Math.floor(Math.random() * 1000)).padStart(3, '0');
  const encoded = Number(`${yyyymm}${random3}`).toString(32).toUpperCase();
  return `PL${encoded}`;
}
