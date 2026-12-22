package controller

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/hikuga/sewerp/backend/internal/modules/auditlogs/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/auditlogs/usecases"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

var allowedAuditListQueries = map[string]struct{}{
	"page": {}, "per_page": {}, "domain": {}, "event": {}, "order_id": {},
}

type EncryptedEnvelopeInput struct {
	V    int    `json:"v" validate:"required,eq=1"`
	Alg  string `json:"alg" validate:"required,enum=audit.envelope_alg"`
	KDF  string `json:"kdf" validate:"omitempty,enum=audit.envelope_kdf"`
	IV   string `json:"iv" validate:"required,min=1,max=200,no_ctrl"`
	Salt string `json:"salt,omitempty" validate:"omitempty,max=200,no_ctrl"`
	AAD  string `json:"aad" validate:"required,min=1,max=200,no_ctrl"`
	CT   string `json:"ct" validate:"required,min=1,no_ctrl"`
}

type AuditLogInput struct {
	Domain                string                  `json:"domain" validate:"required,min=1,max=80,no_ctrl"`
	Event                 string                  `json:"event" validate:"required,min=1,max=80,no_ctrl"`
	OrderID               string                  `json:"order_id" validate:"required,min=1,max=120,no_ctrl"`
	PaymentMethodTypeCode string                  `json:"payment_method_type_code,omitempty" validate:"omitempty,enum=audit.payment_method_type_code"`
	MaskedPaymentID       string                  `json:"masked_payment_id,omitempty" validate:"omitempty,max=120,no_ctrl"`
	MaskedLinkURL         string                  `json:"masked_link_url,omitempty" validate:"omitempty,max=255,no_ctrl"`
	Status                string                  `json:"status,omitempty" validate:"omitempty,max=40,no_ctrl"`
	Amount                *int64                  `json:"amount,omitempty" validate:"omitempty,min=0"`
	Fee                   *int64                  `json:"fee,omitempty" validate:"omitempty,min=0"`
	NetAmount             *int64                  `json:"net_amount,omitempty" validate:"omitempty,min=0"`
	EncryptedPayload      *EncryptedEnvelopeInput `json:"encrypted_payload" validate:"required"`
	RedactedPreview       map[string]any          `json:"redacted_preview,omitempty"`
}

type CreateAuditLogRequest struct {
	AuditLog *AuditLogInput `json:"audit_log" validate:"required"`
}

type AuditLogListQuery struct {
	sharedmodel.PaginationQuery
	Domain     string `query:"domain" validate:"omitempty,max=80,no_ctrl"`
	Event      string `query:"event" validate:"omitempty,max=80,no_ctrl"`
	OrderID    string `query:"order_id" validate:"omitempty,max=120,no_ctrl"`
	PerPageVal int    `validate:"omitempty,enum=per_page"`
}

type AuditLogResponse struct {
	ID                    string          `json:"id"`
	Domain                string          `json:"domain"`
	Event                 string          `json:"event"`
	OrderID               string          `json:"order_id"`
	PaymentMethodTypeCode string          `json:"payment_method_type_code,omitempty"`
	Amount                *int64          `json:"amount,omitempty"`
	Fee                   *int64          `json:"fee,omitempty"`
	NetAmount             *int64          `json:"net_amount,omitempty"`
	Status                string          `json:"status,omitempty"`
	MaskedPaymentID       string          `json:"masked_payment_id,omitempty"`
	MaskedLinkURL         string          `json:"masked_link_url,omitempty"`
	ActorUserID           string          `json:"actor_user_id,omitempty"`
	RedactedPreview       json.RawMessage `json:"redacted_preview,omitempty"`
	EncryptedPayload      json.RawMessage `json:"encrypted_payload,omitempty"`
	CreatedAt             time.Time       `json:"created_at"`
}

type AuditLogController struct {
	usecase   usecases.AuditLogUsecase
	validator sharedmodel.StrictValidator
}

func NewAuditLogController(usecase usecases.AuditLogUsecase, validator sharedmodel.StrictValidator) AuditLogController {
	return AuditLogController{usecase: usecase, validator: validator}
}

func (ctl AuditLogController) Create(c *fiber.Ctx) error {
	var req CreateAuditLogRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	in := req.AuditLog
	envBytes, _ := json.Marshal(in.EncryptedPayload)
	var previewBytes json.RawMessage
	if in.RedactedPreview != nil {
		previewBytes, _ = json.Marshal(in.RedactedPreview)
	}

	created, err := ctl.usecase.RecordAuditLog(c.UserContext(), entities.AuditLog{
		Domain:                  strings.TrimSpace(in.Domain),
		Event:                   strings.TrimSpace(in.Event),
		OrderID:                 strings.TrimSpace(in.OrderID),
		PaymentMethodTypeCode:   strings.TrimSpace(in.PaymentMethodTypeCode),
		Amount:                  in.Amount,
		Fee:                     in.Fee,
		NetAmount:               in.NetAmount,
		Status:                  strings.TrimSpace(in.Status),
		MaskedPaymentID:         strings.TrimSpace(in.MaskedPaymentID),
		MaskedLinkURL:           strings.TrimSpace(in.MaskedLinkURL),
		ActorUserID:             "",
		RedactedPreview:         previewBytes,
		ClientEncryptedEnvelope: envBytes,
		IPAddress:               c.IP(),
	})
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/internal_error", Title: "Internal Server Error",
			Status: fiber.StatusInternalServerError, Detail: "Gagal menyimpan audit log.", Code: "INTERNAL_ERROR",
		})
	}
	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[AuditLogResponse]{
		Data: toAuditResponse(created),
	})
}

func (ctl AuditLogController) List(c *fiber.Ctx) error {
	if prob, bad := sharedmodel.ValidateAllowedQueryParams(c, allowedAuditListQueries); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	var q AuditLogListQuery
	if err := c.QueryParser(&q); err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Query Parameters",
			Status: fiber.StatusUnprocessableEntity, Detail: "Unable to parse query parameters.", Code: "INVALID_QUERY",
		})
	}
	q.PaginationQuery.Normalize("created_at")
	q.PerPageVal = q.PerPage
	if prob, bad := ctl.validator.ValidateStruct(&q); bad {
		return sharedmodel.SendProblem(c, prob)
	}

	items, meta, err := ctl.usecase.ListAuditLogs(c.UserContext(), entities.AuditLogListFilter{
		Page:    q.Page,
		PerPage: q.PerPage,
		Domain:  strings.TrimSpace(q.Domain),
		Event:   strings.TrimSpace(q.Event),
		OrderID: strings.TrimSpace(q.OrderID),
	})
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/internal_error", Title: "Internal Server Error",
			Status: fiber.StatusInternalServerError, Detail: "Gagal mengambil audit log.", Code: "INTERNAL_ERROR",
		})
	}
	data := make([]AuditLogResponse, 0, len(items))
	for _, it := range items {
		data = append(data, toAuditResponse(it))
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.PaginatedResponse[AuditLogResponse]{
		Data: data,
		Meta: meta,
	})
}

func toAuditResponse(a entities.AuditLog) AuditLogResponse {
	return AuditLogResponse{
		ID:                    a.ID.String(),
		Domain:                a.Domain,
		Event:                 a.Event,
		OrderID:               a.OrderID,
		PaymentMethodTypeCode: a.PaymentMethodTypeCode,
		Amount:                a.Amount,
		Fee:                   a.Fee,
		NetAmount:             a.NetAmount,
		Status:                a.Status,
		MaskedPaymentID:       a.MaskedPaymentID,
		MaskedLinkURL:         a.MaskedLinkURL,
		ActorUserID:           a.ActorUserID,
		RedactedPreview:       a.RedactedPreview,
		EncryptedPayload:      a.ClientEncryptedEnvelope,
		CreatedAt:             a.CreatedAt,
	}
}
