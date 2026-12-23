package controller

import (
	"github.com/hikuga/sewerp/backend/internal/modules/auditlogs/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

// Enum keys used by audit log request validation tags.
const (
	EnumEnvelopeAlg           = "audit.envelope_alg"
	EnumEnvelopeKDF           = "audit.envelope_kdf"
	EnumPaymentMethodTypeCode = "audit.payment_method_type_code"
)

func init() {
	sharedmodel.RegisterEnum(EnumEnvelopeAlg, entities.EnvelopeAlgAES256GCM)
	sharedmodel.RegisterEnum(EnumEnvelopeKDF,
		entities.EnvelopeKDFPBKDF2SHA256,
		entities.EnvelopeKDFSessionKey,
	)
	sharedmodel.RegisterEnum(EnumPaymentMethodTypeCode,
		entities.PaymentMethodCodeQRIS,
		entities.PaymentMethodCodeQRISInstant,
	)
}
