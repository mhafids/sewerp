import { createMutation, createQuery, type QueryClient } from '@tanstack/solid-query';
import { resolveQueryClient } from '../queryClient';
import {
  createCourierService,
  createMultiPackageShipments,
  fetchAllShipments,
  fetchCourierById,
  fetchCourierOngoingCounts,
  fetchCourierShipments,
  fetchCouriers,
  fetchShipmentById,
  searchActiveCouriers,
  updateCourierService,
  updateCourierServiceStatus,
  updateCourierStatus,
  updateShipmentPackageStatus,
  updateShipmentReceipt,
  updateShipmentStatus,
  uploadShipmentReceiptPhoto,
} from './couriers.api';
import type {
  CourierListParams,
  CourierShipmentListParams,
  CourierStatus,
  CreateCourierServiceInput,
  CreateShipmentsBatchInput,
  ShipmentListParams,
  ShipmentStatus,
  UpdateCourierServiceInput,
  UpdateCourierStatusInput,
  UpdateShipmentReceiptInput,
  UpdateShipmentStatusInput,
} from './couriers.types';

export const COURIERS_QUERY_KEYS = {
  all: ['fulfillment', 'couriers'] as const,
  lists: () => ['fulfillment', 'couriers', 'list'] as const,
  list: (params?: CourierListParams) => ['fulfillment', 'couriers', 'list', params ?? {}] as const,
  search: (q?: string) => ['fulfillment', 'couriers', 'search', q ?? ''] as const,
  details: () => ['fulfillment', 'couriers', 'detail'] as const,
  detail: (id: string) => ['fulfillment', 'couriers', 'detail', id] as const,
  shipments: (courierId: string, params?: CourierShipmentListParams) =>
    ['fulfillment', 'couriers', 'shipments', courierId, params ?? {}] as const,
  allShipments: (params?: ShipmentListParams) =>
    ['fulfillment', 'shipments', 'list', params ?? {}] as const,
  shipmentDetail: (id: string) => ['fulfillment', 'shipments', 'detail', id] as const,
  ongoingCounts: () => ['fulfillment', 'couriers', 'ongoing-counts'] as const,
};

export function createCouriersQuery(
  params?: () => CourierListParams | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentParams = params?.();
      return {
        queryKey: COURIERS_QUERY_KEYS.list(currentParams),
        queryFn: () => fetchCouriers(currentParams),
      };
    },
    () => client
  );
}

export function createCourierDetailQuery(
  id: () => string | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentId = id();
      return {
        queryKey: COURIERS_QUERY_KEYS.detail(currentId ?? ''),
        queryFn: () => fetchCourierById(currentId!),
        enabled: Boolean(currentId),
      };
    },
    () => client
  );
}

export function createCourierShipmentsQuery(
  courierId: () => string | undefined,
  params?: () => CourierShipmentListParams | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentId = courierId();
      const currentParams = params?.();
      return {
        queryKey: COURIERS_QUERY_KEYS.shipments(currentId ?? '', currentParams),
        queryFn: () => fetchCourierShipments(currentId!, currentParams),
        enabled: Boolean(currentId),
      };
    },
    () => client
  );
}

export function createCourierOngoingCountsQuery(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => ({
      queryKey: COURIERS_QUERY_KEYS.ongoingCounts(),
      queryFn: () => fetchCourierOngoingCounts(),
    }),
    () => client
  );
}

export function createUpdateCourierStatusMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({ id, input }: { id: string; input: UpdateCourierStatusInput }) =>
        updateCourierStatus(id, input),
      onSuccess: (updated) => {
        client.setQueryData(COURIERS_QUERY_KEYS.detail(updated.id), updated);
        void client.invalidateQueries({ queryKey: COURIERS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createSearchActiveCouriersQuery(
  q?: () => string | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const search = q?.();
      return {
        queryKey: COURIERS_QUERY_KEYS.search(search),
        queryFn: () => searchActiveCouriers(search),
      };
    },
    () => client
  );
}

export function createCourierServiceMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({ courierId, input }: { courierId: string; input: CreateCourierServiceInput }) =>
        createCourierService(courierId, input),
      onSuccess: (_data, vars) => {
        void client.invalidateQueries({ queryKey: COURIERS_QUERY_KEYS.detail(vars.courierId) });
        void client.invalidateQueries({ queryKey: COURIERS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createUpdateCourierServiceMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({
        courierId,
        serviceId,
        input,
      }: {
        courierId: string;
        serviceId: string;
        input: UpdateCourierServiceInput;
      }) => updateCourierService(courierId, serviceId, input),
      onSuccess: (_data, vars) => {
        void client.invalidateQueries({ queryKey: COURIERS_QUERY_KEYS.detail(vars.courierId) });
        void client.invalidateQueries({ queryKey: COURIERS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createUpdateCourierServiceStatusMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({
        courierId,
        serviceId,
        status,
      }: {
        courierId: string;
        serviceId: string;
        status: CourierStatus;
      }) => updateCourierServiceStatus(courierId, serviceId, status),
      onSuccess: (_data, vars) => {
        void client.invalidateQueries({ queryKey: COURIERS_QUERY_KEYS.detail(vars.courierId) });
        void client.invalidateQueries({ queryKey: COURIERS_QUERY_KEYS.all });
      },
    }),
    () => client
  );
}

export function createAllShipmentsQuery(
  params?: () => ShipmentListParams | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentParams = params?.();
      return {
        queryKey: COURIERS_QUERY_KEYS.allShipments(currentParams),
        queryFn: () => fetchAllShipments(currentParams),
      };
    },
    () => client
  );
}

export function createShipmentDetailQuery(
  id: () => string | undefined,
  customClient?: QueryClient
) {
  const client = resolveQueryClient(customClient);
  return createQuery(
    () => {
      const currentId = id();
      return {
        queryKey: COURIERS_QUERY_KEYS.shipmentDetail(currentId ?? ''),
        queryFn: () => fetchShipmentById(currentId!),
        enabled: Boolean(currentId),
      };
    },
    () => client
  );
}

export function createMultiPackageShipmentsMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: (input: CreateShipmentsBatchInput) => createMultiPackageShipments(input),
      onSuccess: () => {
        void client.invalidateQueries({ queryKey: ['fulfillment'] });
      },
    }),
    () => client
  );
}

export function createUpdateShipmentStatusMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({ shipmentId, input }: { shipmentId: string; input: UpdateShipmentStatusInput }) =>
        updateShipmentStatus(shipmentId, input),
      onSuccess: () => {
        void client.invalidateQueries({ queryKey: ['fulfillment'] });
      },
    }),
    () => client
  );
}

export function createUpdatePackageStatusMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({
        shipmentId,
        packageId,
        status,
      }: {
        shipmentId: string;
        packageId: string;
        status: ShipmentStatus;
      }) => updateShipmentPackageStatus(shipmentId, packageId, status),
      onSuccess: () => {
        void client.invalidateQueries({ queryKey: ['fulfillment'] });
      },
    }),
    () => client
  );
}

export function createUploadShipmentReceiptMutation(customClient?: QueryClient) {
  return createMutation(() => ({
    mutationFn: (file: File) => uploadShipmentReceiptPhoto(file),
  }));
}

export function createUpdateShipmentReceiptMutation(customClient?: QueryClient) {
  const client = resolveQueryClient(customClient);
  return createMutation(
    () => ({
      mutationFn: ({
        shipmentId,
        input,
      }: {
        shipmentId: string;
        input: UpdateShipmentReceiptInput;
      }) => updateShipmentReceipt(shipmentId, input),
      onSuccess: () => {
        void client.invalidateQueries({ queryKey: ['fulfillment'] });
      },
    }),
    () => client
  );
}
