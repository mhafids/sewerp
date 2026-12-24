package model

import (
	"github.com/hikuga/sewerp/backend/internal/modules/couriers/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

// Enum keys used by courier request validation tags.
const (
	EnumCourierStatus         = "couriers.courier_status"
	EnumCourierStatusFilter   = "couriers.courier_status_filter"
	EnumCourierTypeFilter     = "couriers.courier_type_filter"
	EnumCourierSort           = "couriers.courier_sort"
	EnumServiceType           = "couriers.service_type"
	EnumServiceTypeFilter     = "couriers.service_type_filter"
	EnumDeliveryMethod        = "couriers.delivery_method"
	EnumShipmentStatus        = "couriers.shipment_status"
	EnumBiteshipDeliveryType  = "couriers.biteship_delivery_type"
	EnumBiteshipCancelReason  = "couriers.biteship_cancel_reason"
	EnumBiteshipServiceStatus = "couriers.biteship_service_status"
)

func init() {
	courierStatuses := []string{
		string(entities.CourierStatusActive),
		string(entities.CourierStatusInactive),
	}
	sharedmodel.RegisterEnum(EnumCourierStatus, courierStatuses...)
	sharedmodel.RegisterFilterEnum(EnumCourierStatusFilter, courierStatuses...)

	sharedmodel.RegisterFilterEnum(EnumCourierTypeFilter,
		string(entities.CourierTypeRegular),
		string(entities.ServiceTypeEconomy),
		string(entities.ServiceTypeNextDay),
		string(entities.ServiceTypeSameDay),
		string(entities.CourierTypeInstant),
		string(entities.CourierTypeCargo),
		string(entities.CourierTypeRail),
		string(entities.CourierTypeAggregator),
	)
	sharedmodel.RegisterEnum(EnumCourierSort, "id", "code", "name", "type", "status", "updated_at")

	serviceTypes := []string{
		string(entities.ServiceTypeRegular),
		string(entities.ServiceTypeEconomy),
		string(entities.ServiceTypeNextDay),
		string(entities.ServiceTypeSameDay),
		string(entities.ServiceTypeInstant),
		string(entities.ServiceTypeCargo),
		string(entities.ServiceTypeRail),
	}
	sharedmodel.RegisterEnum(EnumServiceType, serviceTypes...)
	sharedmodel.RegisterFilterEnum(EnumServiceTypeFilter, serviceTypes...)

	sharedmodel.RegisterEnum(EnumDeliveryMethod,
		string(entities.DeliveryThirdPartyCourier),
		string(entities.DeliveryWorkshopDriver),
		string(entities.DeliverySelfPickup),
	)

	sharedmodel.RegisterEnum(EnumShipmentStatus,
		string(entities.ShipmentStatusProcessing),
		string(entities.ShipmentStatusShipped),
		string(entities.ShipmentStatusDelivered),
	)
	sharedmodel.RegisterEnum(EnumBiteshipDeliveryType, "now", "scheduled")
	sharedmodel.RegisterEnum(EnumBiteshipCancelReason, "change_courier", "pickup_delay", "change_address", "others")
	sharedmodel.RegisterEnum(EnumBiteshipServiceStatus, "unknown", "active", "inactive")
}
