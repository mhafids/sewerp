package model

import (
	"github.com/hikuga/sewerp/backend/internal/modules/orders/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

// Enum keys used by order request validation tags.
const (
	EnumPaymentScheme        = "orders.payment_scheme"
	EnumWorkflowStatusFilter = "orders.workflow_status_filter"
	EnumPaymentStatusFilter  = "orders.payment_status_filter"
	EnumOrderSort            = "orders.order_sort"
)

func init() {
	sharedmodel.RegisterEnum(EnumPaymentScheme, "cash", "dp")

	sharedmodel.RegisterFilterEnum(EnumWorkflowStatusFilter,
		string(entities.StatusDraft),
		string(entities.StatusWaitingPayment),
		string(entities.StatusProcess),
		string(entities.StatusShipment),
		string(entities.StatusCompleted),
	)

	sharedmodel.RegisterEnum(EnumPaymentStatusFilter,
		entities.PaymentStatusAllUnpaid,
		string(entities.PaymentStatusUnpaid),
		string(entities.PaymentStatusPartial),
		string(entities.PaymentStatusPaid),
	)

	sharedmodel.RegisterEnum(EnumOrderSort, "created_at", "name", "customer_name", "grand_total", "status")
}
