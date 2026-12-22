import {
  fetchPayments,
  recordPayment,
  uploadPaymentProof,
  verifyPayment,
  voidPayment,
} from '@/shared/APIs/billing';

export const billingService = {
  listPayments: fetchPayments,
  recordPayment,
  verifyPayment,
  voidPayment: (paymentId: string, reason: string) => voidPayment(paymentId, { reason }),
  uploadPaymentProof,
};
