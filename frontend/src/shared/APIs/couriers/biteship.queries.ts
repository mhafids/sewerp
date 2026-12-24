import { createMutation, createQuery, type QueryClient } from '@tanstack/solid-query';
import { resolveQueryClient } from '../queryClient';
import {
  cancelBiteshipOrder,
  createBiteshipOrder,
  createBiteshipRateQuote,
  fetchBiteshipSettings,
  fetchBiteshipStatus,
  refreshShipmentTracking,
  searchBiteshipAreas,
  syncBiteshipCouriers,
  updateBiteshipSettings,
  updateCourierServiceBiteshipStatus,
} from './biteship.api';
import type { BiteshipOriginSettings, BiteshipCreateOrderInput } from './biteship.types';

export const BITESHIP_QUERY_KEYS = {
  status: ['biteship', 'status'] as const,
  settings: ['biteship', 'settings'] as const,
  areas: (input: string) => ['biteship', 'areas', input] as const,
};

export function createBiteshipStatusQuery(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => ({ queryKey: BITESHIP_QUERY_KEYS.status, queryFn: fetchBiteshipStatus, staleTime: 30_000 }),
    () => client
  );
}

export function createBiteshipSettingsQuery(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => ({ queryKey: BITESHIP_QUERY_KEYS.settings, queryFn: fetchBiteshipSettings }),
    () => client
  );
}

export function createBiteshipAreasQuery(input: () => string, customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const value = input().trim();
      return {
        queryKey: BITESHIP_QUERY_KEYS.areas(value),
        queryFn: () => searchBiteshipAreas(value),
        enabled: value.length >= 2,
      };
    },
    () => client
  );
}

export function createUpdateBiteshipSettingsMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (input: BiteshipOriginSettings) => updateBiteshipSettings(input),
      onSuccess: () => void client.invalidateQueries({ queryKey: BITESHIP_QUERY_KEYS.settings }),
    }),
    () => client
  );
}

export function createSyncBiteshipCouriersMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: syncBiteshipCouriers,
      onSuccess: () => void client.invalidateQueries({ queryKey: ['fulfillment', 'couriers'] }),
    }),
    () => client
  );
}

export function createBiteshipRateMutation() {
  return createMutation(() => ({ mutationFn: createBiteshipRateQuote }));
}

export function createBiteshipOrderMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (input: BiteshipCreateOrderInput) => createBiteshipOrder(input),
      onSuccess: () => {
        void client.invalidateQueries({ queryKey: ['fulfillment'] });
        void client.invalidateQueries({ queryKey: ['orders'] });
      },
    }),
    () => client
  );
}

export function createCancelBiteshipOrderMutation() {
  return createMutation(() => ({
    mutationFn: ({ id, reasonCode, reason }: { id: string; reasonCode: string; reason?: string }) =>
      cancelBiteshipOrder(id, { reason_code: reasonCode, reason }),
  }));
}

export function createRefreshShipmentTrackingMutation() {
  return createMutation(() => ({ mutationFn: refreshShipmentTracking }));
}

export function createUpdateCourierServiceBiteshipStatusMutation() {
  return createMutation(() => ({
    mutationFn: ({ courierId, serviceId, status }: { courierId: string; serviceId: string; status: 'unknown' | 'active' | 'inactive' }) =>
      updateCourierServiceBiteshipStatus(courierId, serviceId, status),
  }));
}
