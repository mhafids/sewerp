import type { PaymentGateway } from './billing.types';

export function calculateGatewayFee(
  amount: number,
  gateway: Pick<PaymentGateway, 'fee_type' | 'fee_flat' | 'fee_percent'>
): { fee: number; netAmount: number } {
  if (!Number.isFinite(amount) || amount <= 0 || gateway.fee_type === 'none') {
    return { fee: 0, netAmount: Math.max(0, Math.round(amount || 0)) };
  }
  const flat = gateway.fee_flat ?? 0;
  const percent = gateway.fee_percent ?? 0;
  let fee = 0;

  if (gateway.fee_type === 'flat') {
    fee = flat;
  } else if (gateway.fee_type === 'percentage') {
    fee = Math.round((amount * percent) / 100);
  } else if (gateway.fee_type === 'mixed') {
    fee = Math.round((amount * percent) / 100) + flat;
  }

  return {
    fee,
    netAmount: Math.max(0, amount - fee),
  };
}

export function formatGatewayFeeLabel(
  gateway: Pick<PaymentGateway, 'fee_type' | 'fee_flat' | 'fee_percent'>
): string {
  if (gateway.fee_type === 'none') return 'Gratis (Rp 0)';
  const parts: string[] = [];
  if ((gateway.fee_percent ?? 0) > 0) {
    parts.push(`${gateway.fee_percent}%`);
  }
  if ((gateway.fee_flat ?? 0) > 0) {
    parts.push(`Rp ${new Intl.NumberFormat('id-ID').format(gateway.fee_flat!)}`);
  }
  return parts.length > 0 ? parts.join(' + ') : 'Gratis (Rp 0)';
}

/** Customer-facing total: principal plus fee when the customer bears it. */
export function calculateCustomerTotal(
  amount: number,
  gateway: Pick<PaymentGateway, 'fee_type' | 'fee_flat' | 'fee_percent' | 'fee_bearer'>
): { fee: number; total: number } {
  const { fee } = calculateGatewayFee(amount, gateway);
  const charged = gateway.fee_bearer === 'customer' ? fee : 0;
  return { fee: charged, total: Math.max(0, Math.round(amount || 0)) + charged };
}

export const BELIBAYAR_PROVIDER = 'Belibayar';

export const BELIBAYAR_CHANNEL_GROUP_LABEL: Record<string, string> = {
  virtual_account: 'Rekening Virtual',
  retail_outlet: 'Gerai Ritel',
  ewallet: 'Dompet Digital',
  qris: 'QRIS',
  credit_card: 'Kartu Kredit/Debit',
  bank_transfer: 'Transfer Bank',
  cash: 'Tunai',
};

export const BELIBAYAR_EXPIRY_OPTIONS = [
  { value: 30, label: '30 menit' },
  { value: 60, label: '1 jam' },
  { value: 120, label: '2 jam' },
  { value: 360, label: '6 jam' },
  { value: 480, label: '8 jam' },
  { value: 720, label: '12 jam' },
  { value: 1440, label: '24 jam' },
];

export const BELIBAYAR_LINK_STATUS_LABEL: Record<string, string> = {
  active: 'Aktif',
  selected: 'Dipilih',
  paid: 'Dibayar',
  expired: 'Kedaluwarsa',
  cancelled: 'Dibatalkan',
};
