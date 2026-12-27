import { createMutation } from '@tanstack/solid-query';
import { fetchShippingRates, fetchShippingTracking } from './shipping.api';

export function createShippingRatesMutation() {
  return createMutation(() => ({ mutationFn: fetchShippingRates }));
}

export function createShippingTrackingMutation() {
  return createMutation(() => ({ mutationFn: fetchShippingTracking }));
}
