package main

import (
	"context"

	ordctl "github.com/hikuga/sewerp/backend/internal/modules/orders/controller"
	ordrepo "github.com/hikuga/sewerp/backend/internal/modules/orders/repositories"
	orduc "github.com/hikuga/sewerp/backend/internal/modules/orders/usecases"
)

// buildFulfillment wires ordering. Orders depend on the customer, surcharge,
// courier and notification usecases built by the earlier groups.
func (d *dependencies) buildFulfillment() {
	ordRepo := ordrepo.NewOrderRepository(d.db, d.envelope, d.cfg.BlindIndexKey)
	ordUC := orduc.NewOrderUsecase(
		ordRepo,
		d.customerUC,
		d.surchargeUC,
		d.courierUC,
		d.notificationUC,
		orduc.OrderOptions{EnableCourierSync: true, EnableNotifications: true},
	)

	// Link any order_shipments rows created outside the ordering flow.
	if synced, err := ordUC.SyncUnlinkedShipments(context.Background()); err != nil {
		d.boot.Warn().Err(err).Msg("gagal sinkronisasi order_shipments ke fulfillment")
	} else if synced > 0 {
		d.boot.Info().Int("synced", synced).Msg("berhasil sinkronisasi order_shipments ke fulfillment")
	}

	d.orders = ordctl.NewOrderController(ordUC, d.validator)
}
