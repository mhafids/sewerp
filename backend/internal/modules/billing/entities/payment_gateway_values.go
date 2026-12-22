package entities

// GatewayChannelType is the payment channel category exposed by a gateway.
type GatewayChannelType string

const (
	ChannelVirtualAccount GatewayChannelType = "virtual_account"
	ChannelEWallet        GatewayChannelType = "ewallet"
	ChannelQRIS           GatewayChannelType = "qris"
	ChannelBankTransfer   GatewayChannelType = "bank_transfer"
	ChannelRetailOutlet   GatewayChannelType = "retail_outlet"
	ChannelCreditCard     GatewayChannelType = "credit_card"
	ChannelCash           GatewayChannelType = "cash"
)

// GatewayFeeType describes how a gateway charges its fee.
type GatewayFeeType string

const (
	GatewayFeeNone       GatewayFeeType = "none"
	GatewayFeeFlat       GatewayFeeType = "flat"
	GatewayFeePercentage GatewayFeeType = "percentage"
	GatewayFeeMixed      GatewayFeeType = "mixed"
)

// GatewayEnvironment is the environment a gateway configuration targets.
type GatewayEnvironment string

const (
	GatewayEnvironmentSandbox    GatewayEnvironment = "sandbox"
	GatewayEnvironmentProduction GatewayEnvironment = "production"
)

// CurrencyIDR is the only currency supported by the billing module.
const CurrencyIDR = "IDR"
