import {
  createMultiPackageShipments,
  fetchAllShipments,
  fetchShipmentById,
  updateShipmentPackageStatus,
  updateShipmentReceipt,
  updateShipmentStatus,
} from '@/shared/APIs/couriers/couriers.api';
import type {
  CreateShipmentsBatchInput,
  ShipmentListParams,
  ShipmentStatus,
  UpdateShipmentReceiptInput,
  UpdateShipmentStatusInput,
} from '@/shared/APIs/couriers/couriers.types';

export const fulfillmentService = {
  listShipments(params?: ShipmentListParams) {
    return fetchAllShipments(params);
  },

  getShipment(shipmentId: string) {
    return fetchShipmentById(shipmentId);
  },

  createShipmentsBatch(payload: CreateShipmentsBatchInput) {
    return createMultiPackageShipments(payload);
  },

  updateStatus(shipmentId: string, input: UpdateShipmentStatusInput) {
    return updateShipmentStatus(shipmentId, input);
  },

  updateReceipt(shipmentId: string, input: UpdateShipmentReceiptInput) {
    return updateShipmentReceipt(shipmentId, input);
  },

  updatePackageStatus(shipmentId: string, packageId: string, status: ShipmentStatus) {
    return updateShipmentPackageStatus(shipmentId, packageId, status);
  },
};
