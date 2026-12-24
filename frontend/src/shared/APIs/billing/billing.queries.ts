import { createMutation, createQuery, type QueryClient } from '@tanstack/solid-query';
import { ORDERS_QUERY_KEYS } from '../orders/orders.query-keys';
import { resolveQueryClient } from '../queryClient';
import {
  cancelBelibayarPayment,
  createBelibayarPayment,
  createBelibayarPaymentLink,
  fetchBelibayarBalance,
  fetchBelibayarChannels,
  fetchBelibayarPaymentLinks,
  fetchBelibayarPaymentStatus,
  fetchBelibayarStaticQR,
  fetchBelibayarStatus,
  fetchBelibayarTransactions,
  fetchBillingOrderById,
  fetchBillingOrders,
  fetchPaymentById,
  fetchGatewayAccounts,
  fetchManualTransferAccounts,
  createGatewayAccount,
  updateGatewayAccount,
  deleteGatewayAccount,
  fetchPaymentGatewayById,
  fetchPaymentGateways,
  fetchPayments,
  fetchPendingBelibayarPayment,
  recordPayment,
  simulateBelibayarPayment,
  updatePaymentGatewayFee,
  updatePaymentGatewayStatus,
  uploadPaymentProof,
  verifyPayment,
  voidPayment,
} from './billing.api';
import type {
  BelibayarTransactionListParams,
  BillingOrderListParams,
  CreateBelibayarPaymentInput,
  CreateBelibayarPaymentLinkInput,
  PaymentGatewayListParams,
  CreatePaymentGatewayAccountInput,
  UpdatePaymentGatewayAccountInput,
  PaymentListParams,
  RecordPaymentInput,
  UpdatePaymentGatewayFeeInput,
  UpdatePaymentGatewayStatusInput,
  VoidPaymentInput,
} from './billing.types';

export const BILLING_QUERY_KEYS = {
  all: ['billing'] as const,
  payments: () => ['billing', 'payments'] as const,
  paymentList: (params?: PaymentListParams) => ['billing', 'payments', 'list', params ?? {}] as const,
  paymentDetail: (id: string) => ['billing', 'payments', 'detail', id] as const,
  orders: (params?: BillingOrderListParams) => ['billing', 'orders', params ?? {}] as const,
  orderDetail: (id: string) => ['billing', 'orders', 'detail', id] as const,
  gateways: () => ['billing', 'payment-gateways'] as const,
  gatewayList: (params?: PaymentGatewayListParams) =>
    ['billing', 'payment-gateways', 'list', params ?? {}] as const,
  gatewayDetail: (id: string) => ['billing', 'payment-gateways', 'detail', id] as const,
  gatewayAccounts: (id: string) => ['billing', 'payment-gateways', 'accounts', id] as const,
  manualTransferAccounts: () => ['billing', 'payment-gateways', 'manual-transfer-accounts'] as const,
  belibayarStatus: () => ['billing', 'belibayar', 'status'] as const,
  belibayarBalance: () => ['billing', 'belibayar', 'balance'] as const,
  belibayarChannels: () => ['billing', 'belibayar', 'channels'] as const,
  belibayarTransactions: (params?: BelibayarTransactionListParams) =>
    ['billing', 'belibayar', 'transactions', params ?? {}] as const,
  belibayarLinks: (params?: Record<string, unknown>) =>
    ['billing', 'belibayar', 'payment-links', params ?? {}] as const,
  belibayarStaticQR: (params?: Record<string, unknown>) =>
    ['billing', 'belibayar', 'qris-static', params ?? {}] as const,
  belibayarPendingPayment: (orderId: string) =>
    ['billing', 'belibayar', 'pending', orderId] as const,
};

export function createPaymentsQuery(
  params?: () => PaymentListParams | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const current = params?.();
      return {
        queryKey: BILLING_QUERY_KEYS.paymentList(current),
        queryFn: () => fetchPayments(current),
      };
    },
    () => client
  );
}

export function createPaymentDetailQuery(
  id: () => string | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentId = id();
      return {
        queryKey: BILLING_QUERY_KEYS.paymentDetail(currentId ?? ''),
        queryFn: () => fetchPaymentById(currentId!),
        enabled: Boolean(currentId),
      };
    },
    () => client
  );
}

export function createBillingOrdersQuery(
  params?: () => BillingOrderListParams | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const current = params?.();
      return {
        queryKey: BILLING_QUERY_KEYS.orders(current),
        queryFn: () => fetchBillingOrders(current),
      };
    },
    () => client
  );
}

export function createBillingOrderDetailQuery(
  id: () => string | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentId = id();
      return {
        queryKey: BILLING_QUERY_KEYS.orderDetail(currentId ?? ''),
        queryFn: () => fetchBillingOrderById(currentId!),
        enabled: Boolean(currentId),
      };
    },
    () => client
  );
}

export function createRecordPaymentMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({
        input,
        idempotencyKey,
      }: {
        input: RecordPaymentInput;
        idempotencyKey?: string;
      }) => recordPayment(input, idempotencyKey),
      onSuccess: () => {
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.all });
        void client.invalidateQueries({ queryKey: ORDERS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createVerifyPaymentMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (paymentId: string) => verifyPayment(paymentId),
      onSuccess: (_data, paymentId) => {
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.paymentDetail(paymentId) });
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.all });
        void client.invalidateQueries({ queryKey: ORDERS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createVoidPaymentMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({ paymentId, input }: { paymentId: string; input: VoidPaymentInput }) =>
        voidPayment(paymentId, input),
      onSuccess: (_data, vars) => {
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.paymentDetail(vars.paymentId) });
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.all });
        void client.invalidateQueries({ queryKey: ORDERS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createUploadPaymentProofMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (file: File) => uploadPaymentProof(file),
    }),
    () => client
  );
}

export function createBelibayarStatusQuery(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => ({
      queryKey: BILLING_QUERY_KEYS.belibayarStatus(),
      queryFn: fetchBelibayarStatus,
    }),
    () => client
  );
}

export function createBelibayarBalanceQuery(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => ({
      queryKey: BILLING_QUERY_KEYS.belibayarBalance(),
      queryFn: fetchBelibayarBalance,
    }),
    () => client
  );
}

export function createBelibayarChannelsQuery(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => ({
      queryKey: BILLING_QUERY_KEYS.belibayarChannels(),
      queryFn: fetchBelibayarChannels,
    }),
    () => client
  );
}

export function createBelibayarTransactionsQuery(
  params?: () => BelibayarTransactionListParams | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const current = params?.();
      return {
        queryKey: BILLING_QUERY_KEYS.belibayarTransactions(current),
        queryFn: () => fetchBelibayarTransactions(current),
      };
    },
    () => client
  );
}

export function createBelibayarLinksQuery(
  params?: () => Record<string, unknown> | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const current = params?.();
      return {
        queryKey: BILLING_QUERY_KEYS.belibayarLinks(current),
        queryFn: () => fetchBelibayarPaymentLinks(current as never),
      };
    },
    () => client
  );
}

export function createBelibayarStaticQRQuery(
  params?: () => Record<string, unknown> | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const current = params?.();
      return {
        queryKey: BILLING_QUERY_KEYS.belibayarStaticQR(current),
        queryFn: () => fetchBelibayarStaticQR(current as never),
      };
    },
    () => client
  );
}

export function createPendingBelibayarPaymentQuery(
  orderId: () => string | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentId = orderId();
      return {
        queryKey: BILLING_QUERY_KEYS.belibayarPendingPayment(currentId ?? ''),
        queryFn: () => fetchPendingBelibayarPayment(currentId!),
        enabled: Boolean(currentId),
      };
    },
    () => client
  );
}

export function createBelibayarPaymentMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({
        input,
        idempotencyKey,
      }: {
        input: CreateBelibayarPaymentInput;
        idempotencyKey?: string;
      }) => createBelibayarPayment(input, idempotencyKey),
      onSuccess: () => {
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.all });
        void client.invalidateQueries({ queryKey: ORDERS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createBelibayarPaymentStatusMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (paymentId: string) => fetchBelibayarPaymentStatus(paymentId),
      onSuccess: (_data, paymentId) => {
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.paymentDetail(paymentId) });
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.all });
        void client.invalidateQueries({ queryKey: ORDERS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createBelibayarCancelPaymentMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({ paymentId, reason }: { paymentId: string; reason?: string }) =>
        cancelBelibayarPayment(paymentId, reason),
      onSuccess: (_data, vars) => {
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.paymentDetail(vars.paymentId) });
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.all });
        void client.invalidateQueries({ queryKey: ORDERS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createBelibayarSimulatePaymentMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({ paymentId, action }: { paymentId: string; action: 'success' | 'expire' }) =>
        simulateBelibayarPayment(paymentId, action),
      onSuccess: () => {
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.all });
        void client.invalidateQueries({ queryKey: ORDERS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createBelibayarPaymentLinkMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (input: CreateBelibayarPaymentLinkInput) => createBelibayarPaymentLink(input),
      onSuccess: () => {
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createPaymentGatewaysQuery(
  params?: () => PaymentGatewayListParams | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const current = params?.();
      return {
        queryKey: BILLING_QUERY_KEYS.gatewayList(current),
        queryFn: () => fetchPaymentGateways(current),
      };
    },
    () => client
  );
}

export function createPaymentGatewayDetailQuery(
  id: () => string | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentId = id();
      return {
        queryKey: BILLING_QUERY_KEYS.gatewayDetail(currentId ?? ''),
        queryFn: () => fetchPaymentGatewayById(currentId!),
        enabled: Boolean(currentId),
      };
    },
    () => client
  );
}

export function createUpdatePaymentGatewayStatusMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({ id, input }: { id: string; input: UpdatePaymentGatewayStatusInput }) =>
        updatePaymentGatewayStatus(id, input),
      onSuccess: (updated) => {
        client.setQueryData(BILLING_QUERY_KEYS.gatewayDetail(updated.id), updated);
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.gateways() });
      },
    }),
    () => client
  );
}

export function createUpdatePaymentGatewayFeeMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({ id, input }: { id: string; input: UpdatePaymentGatewayFeeInput }) =>
        updatePaymentGatewayFee(id, input),
      onSuccess: (updated) => {
        client.setQueryData(BILLING_QUERY_KEYS.gatewayDetail(updated.id), updated);
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.gateways() });
      },
    }),
    () => client
  );
}


export function createManualTransferAccountsQuery(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => ({
      queryKey: BILLING_QUERY_KEYS.manualTransferAccounts(),
      queryFn: fetchManualTransferAccounts,
      staleTime: 30_000,
    }),
    () => client
  );
}

export function createGatewayAccountsQuery(id: () => string | undefined, customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentId = id();
      return {
        queryKey: BILLING_QUERY_KEYS.gatewayAccounts(currentId ?? ''),
        queryFn: () => fetchGatewayAccounts(currentId!),
        enabled: Boolean(currentId),
      };
    },
    () => client
  );
}

export function createCreateGatewayAccountMutation(gatewayId: () => string, customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (input: CreatePaymentGatewayAccountInput) => createGatewayAccount(gatewayId(), input),
      onSuccess: () => {
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.gatewayAccounts(gatewayId()) });
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.manualTransferAccounts() });
      },
    }),
    () => client
  );
}

export function createUpdateGatewayAccountMutation(gatewayId: () => string, customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({ accountId, input }: { accountId: string; input: UpdatePaymentGatewayAccountInput }) =>
        updateGatewayAccount(gatewayId(), accountId, input),
      onSuccess: () => {
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.gatewayAccounts(gatewayId()) });
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.manualTransferAccounts() });
      },
    }),
    () => client
  );
}

export function createDeleteGatewayAccountMutation(gatewayId: () => string, customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (accountId: string) => deleteGatewayAccount(gatewayId(), accountId),
      onSuccess: () => {
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.gatewayAccounts(gatewayId()) });
        void client.invalidateQueries({ queryKey: BILLING_QUERY_KEYS.manualTransferAccounts() });
      },
    }),
    () => client
  );
}
