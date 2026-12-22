// 10-char Base-36 Crockford order number validator
export function validateOrderNumber(orderNumber: string): boolean {
  if (!orderNumber || typeof orderNumber !== 'string') return false;
  return /^[0-9A-Z]{10}$/.test(orderNumber);
}

export function formatOrderNumberDisplay(orderNumber: string): string {
  if (!orderNumber) return '';
  return `#${orderNumber.toUpperCase()}`;
}
