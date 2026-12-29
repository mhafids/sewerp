// 10-char Crockford Base32 order number validator (excludes I, L, O, U)
export function validateOrderNumber(orderNumber: string): boolean {
  if (!orderNumber || typeof orderNumber !== 'string') return false;
  return /^[0-9A-HJKMNP-TV-Z]{10}$/.test(orderNumber);
}

export function formatOrderNumberDisplay(orderNumber: string): string {
  if (!orderNumber) return '';
  return `#${orderNumber.toUpperCase()}`;
}
