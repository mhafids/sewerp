package model

import (
	"github.com/hikuga/sewerp/backend/internal/modules/billing/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

// Enum keys used by billing request validation tags.
const (
	EnumPaymentStatusFilter      = "billing.payment_status_filter"
	EnumPaymentMethod            = "billing.payment_method"
	EnumPaymentMethodFilter      = "billing.payment_method_filter"
	EnumPaymentSort              = "billing.payment_sort"
	EnumGatewayChannelFilter     = "billing.gateway_channel_type_filter"
	EnumGatewayFeeTypeFilter     = "billing.gateway_fee_type_filter"
	EnumGatewayEnvironmentFilter = "billing.gateway_environment_filter"
	EnumGatewayStatus            = "billing.gateway_status"
	EnumGatewayStatusFilter      = "billing.gateway_status_filter"
	EnumGatewaySort              = "billing.gateway_sort"
	EnumCurrency                 = "billing.currency"
	EnumGatewayFeeType           = "billing.gateway_fee_type"
	EnumFeeBearer                = "billing.fee_bearer"
	EnumBelibayarKind            = "billing.belibayar_kind"
	EnumBelibayarStatus          = "billing.belibayar_status"
	EnumBelibayarSimAction       = "billing.belibayar_sim_action"
	EnumPaymentLinkExpiry        = "billing.payment_link_expiry"
	EnumDestinationType          = "billing.destination_type"
)

func init() {
	paymentMethods := []string{
		string(entities.MethodManualTransfer),
		string(entities.MethodBankTransfer),
		string(entities.MethodCash),
		string(entities.MethodQRIS),
		string(entities.MethodVirtualAccount),
		string(entities.MethodEWallet),
		string(entities.MethodRetailOutlet),
		string(entities.MethodCreditCard),
	}
	sharedmodel.RegisterEnum(EnumPaymentMethod, paymentMethods...)
	sharedmodel.RegisterFilterEnum(EnumPaymentMethodFilter, paymentMethods...)

	sharedmodel.RegisterFilterEnum(EnumPaymentStatusFilter,
		string(entities.StatusRecorded),
		string(entities.StatusVerified),
		string(entities.StatusVoided),
	)

	sharedmodel.RegisterEnum(EnumPaymentSort, "payment_date", "amount", "status", "created_at")

	sharedmodel.RegisterFilterEnum(EnumGatewayChannelFilter,
		string(entities.ChannelVirtualAccount),
		string(entities.ChannelEWallet),
		string(entities.ChannelQRIS),
		string(entities.ChannelBankTransfer),
		string(entities.ChannelRetailOutlet),
		string(entities.ChannelCreditCard),
		string(entities.ChannelCash),
	)
	sharedmodel.RegisterFilterEnum(EnumGatewayFeeTypeFilter,
		string(entities.GatewayFeeNone),
		string(entities.GatewayFeeFlat),
		string(entities.GatewayFeePercentage),
		string(entities.GatewayFeeMixed),
	)
	sharedmodel.RegisterFilterEnum(EnumGatewayEnvironmentFilter,
		string(entities.GatewayEnvironmentSandbox),
		string(entities.GatewayEnvironmentProduction),
	)

	gatewayStatuses := []string{
		string(entities.GatewayActive),
		string(entities.GatewayInactive),
	}
	sharedmodel.RegisterEnum(EnumGatewayStatus, gatewayStatuses...)
	sharedmodel.RegisterFilterEnum(EnumGatewayStatusFilter, gatewayStatuses...)

	sharedmodel.RegisterEnum(EnumGatewaySort, "name", "channel_type", "status", "updated_at")

	sharedmodel.RegisterEnum(EnumCurrency, entities.CurrencyIDR)
	sharedmodel.RegisterEnum(EnumGatewayFeeType,
		string(entities.GatewayFeeNone),
		string(entities.GatewayFeeFlat),
		string(entities.GatewayFeePercentage),
		string(entities.GatewayFeeMixed),
	)
	sharedmodel.RegisterEnum(EnumFeeBearer, "customer", "merchant")
	sharedmodel.RegisterFilterEnum(EnumBelibayarKind,
		"payment", "static_qris_payment", "payment_link", "withdrawal", "withdrawal_inquiry", "sandbox_simulation",
	)
	sharedmodel.RegisterFilterEnum(EnumBelibayarStatus,
		"pending", "paid", "expired", "cancelled", "active", "selected",
		"success", "rejected", "approved", "processing", "failed", "simulated",
	)
	sharedmodel.RegisterEnum(EnumBelibayarSimAction, "success", "expire")
	sharedmodel.RegisterEnum(EnumPaymentLinkExpiry, "30", "60", "120", "360", "480", "720", "1440")
	sharedmodel.RegisterEnum(EnumDestinationType, "bank", "ewallet")
}
