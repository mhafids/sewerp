package controller

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/hikuga/sewerp/backend/internal/infrastructure/http/middleware"
	"github.com/hikuga/sewerp/backend/internal/modules/billing/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/billing/model"
	"github.com/hikuga/sewerp/backend/internal/modules/billing/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

var (
	allowedPaymentListQueries = map[string]struct{}{
		"page": {}, "per_page": {}, "search": {},
		"status": {}, "method": {}, "order_id": {},
		"date_from": {}, "date_to": {},
		"sort_by": {}, "sort_dir": {},
	}
	allowedGatewayListQueries = map[string]struct{}{
		"page": {}, "per_page": {}, "search": {},
		"channel_type": {}, "fee_type": {}, "environment": {},
		"status": {}, "sort_by": {}, "sort_dir": {},
	}
)

type BillingController struct {
	usecase   usecases.BillingUsecase
	connector model.BillingModelConnector
	validator sharedmodel.StrictValidator
}

func NewBillingController(
	usecase usecases.BillingUsecase,
	connector model.BillingModelConnector,
	validator sharedmodel.StrictValidator,
) BillingController {
	return BillingController{
		usecase:   usecase,
		connector: connector,
		validator: validator,
	}
}

func (ctl BillingController) ListPayments(c *fiber.Ctx) error {
	if prob, bad := sharedmodel.ValidateAllowedQueryParams(c, allowedPaymentListQueries); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	var q model.PaymentListQuery
	if err := c.QueryParser(&q); err != nil {
		return invalidQueryProblem(c)
	}
	q = q.NormalizeAndSync()
	if prob, bad := ctl.validator.ValidateStruct(&q); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	if q.DateFrom != "" && q.DateTo != "" && q.DateFrom > q.DateTo {
		return validationProblem(c, "date_from tidak boleh lebih besar dari date_to.", "date_from", "")
	}

	var orderIDPtr *uuid.UUID
	if q.OrderID != "" {
		oid, _ := sharedentities.ParseUUIDv7(q.OrderID)
		orderIDPtr = &oid
	}

	items, meta, err := ctl.usecase.ListPayments(c.UserContext(), entities.PaymentListFilter{
		Page:     q.Page,
		PerPage:  q.PerPage,
		Search:   q.Search,
		Status:   q.Status,
		Method:   q.Method,
		OrderID:  orderIDPtr,
		DateFrom: q.DateFrom,
		DateTo:   q.DateTo,
		SortBy:   q.SortBy,
		SortDir:  q.SortDir,
	})
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ctl.connector.ToPaymentListResponse(items, meta))
}

func (ctl BillingController) GetPaymentDetail(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidBillingIDProblem(c, "id")
	}
	item, err := ctl.usecase.GetPaymentDetail(c.UserContext(), id)
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.PaymentResponse]{
		Data: ctl.connector.ToPaymentResponse(item),
	})
}

func (ctl BillingController) CreatePayment(c *fiber.Ctx) error {
	var req model.CreatePaymentRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	tx, _ := req.EffectiveTransaction()
	if prob, bad := ctl.validator.ValidateStruct(tx); bad {
		return sharedmodel.SendProblem(c, prob)
	}

	methodStr := strings.TrimSpace(tx.Method)
	if methodStr == "" {
		methodStr = strings.TrimSpace(tx.PaymentMethod)
	}
	if methodStr == "" {
		return validationProblem(c, "method wajib diisi.", "method", "required")
	}

	orderID, err := sharedentities.ParseUUIDv7(tx.OrderID)
	if err != nil {
		return invalidBillingIDProblem(c, "order_id")
	}

	var proofAssetID *uuid.UUID
	if strings.TrimSpace(tx.ProofAssetID) != "" {
		parsed, err := sharedentities.ParseUUIDv7(tx.ProofAssetID)
		if err != nil {
			return invalidBillingIDProblem(c, "proof_asset_id")
		}
		proofAssetID = &parsed
	}

	ref := strings.TrimSpace(tx.ReferenceNumber)
	if ref == "" {
		ref = strings.TrimSpace(tx.Reference)
	}

	created, err := ctl.usecase.RecordPayment(c.UserContext(), usecases.RecordPaymentInput{
		OrderID:         orderID,
		Amount:          tx.Amount,
		Method:          entities.PaymentMethod(methodStr),
		ReferenceNumber: ref,
		PaymentDate:     tx.PaymentDate,
		ProofFilePath:   tx.ProofFilePath,
		ProofAssetID:    proofAssetID,
		RecordedBy:      extractActorUUID(c),
	})
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[model.PaymentResponse]{
		Data: ctl.connector.ToPaymentResponse(created),
	})
}

func (ctl BillingController) VerifyPayment(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidBillingIDProblem(c, "id")
	}
	updated, err := ctl.usecase.VerifyPayment(c.UserContext(), id, extractActorUUID(c))
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.PaymentResponse]{
		Data: ctl.connector.ToPaymentResponse(updated),
	})
}

func (ctl BillingController) VoidPayment(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidBillingIDProblem(c, "id")
	}
	var req model.VoidPaymentRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	reason := req.EffectiveReason()
	if len(reason) < 5 || len(reason) > 300 {
		return validationProblem(c, "Alasan pembatalan harus antara 5 hingga 300 karakter.", "reason", "must be between 5 and 300 characters")
	}
	updated, err := ctl.usecase.VoidPayment(c.UserContext(), id, extractActorUUID(c), reason)
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.PaymentResponse]{
		Data: ctl.connector.ToPaymentResponse(updated),
	})
}

func (ctl BillingController) ListPaymentGateways(c *fiber.Ctx) error {
	if prob, bad := sharedmodel.ValidateAllowedQueryParams(c, allowedGatewayListQueries); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	var q model.PaymentGatewayListQuery
	if err := c.QueryParser(&q); err != nil {
		return invalidQueryProblem(c)
	}
	q = q.NormalizeAndSync()
	if prob, bad := ctl.validator.ValidateStruct(&q); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	items, meta, err := ctl.usecase.ListPaymentGateways(c.UserContext(), entities.PaymentGatewayListFilter{
		Page:        q.Page,
		PerPage:     q.PerPage,
		Search:      q.Search,
		ChannelType: q.ChannelType,
		FeeType:     q.FeeType,
		Environment: q.Environment,
		Status:      q.Status,
		SortBy:      q.SortBy,
		SortDir:     q.SortDir,
	})
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ctl.connector.ToGatewayListResponse(items, meta))
}

func (ctl BillingController) GetPaymentGatewayDetail(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidBillingIDProblem(c, "id")
	}
	gw, err := ctl.usecase.GetPaymentGatewayDetail(c.UserContext(), id)
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.PaymentGatewayResponse]{
		Data: ctl.connector.ToGatewayResponse(gw),
	})
}

func (ctl BillingController) ListBillingOrders(c *fiber.Ctx) error {
	var q sharedmodel.PaginationQuery
	if err := c.QueryParser(&q); err != nil {
		return invalidQueryProblem(c)
	}
	q.Normalize("created_at")
	items, meta, err := ctl.usecase.ListBillingOrders(c.UserContext(), entities.OrderListFilter{
		Page:    q.Page,
		PerPage: q.PerPage,
		Search:  strings.TrimSpace(c.Query("search")),
		Status:  strings.TrimSpace(c.Query("status")),
	})
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ctl.connector.ToBillingOrderListResponse(items, meta))
}

func (ctl BillingController) GetBillingOrderDetail(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidBillingIDProblem(c, "id")
	}
	ord, err := ctl.usecase.GetBillingOrderDetail(c.UserContext(), id)
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.BillingOrderSummaryResponse]{
		Data: ctl.connector.ToBillingOrderResponse(ord),
	})
}

func (ctl BillingController) UpdatePaymentGatewayStatus(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidBillingIDProblem(c, "id")
	}
	var req model.UpdatePaymentGatewayStatusRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	gw, err := ctl.usecase.UpdatePaymentGatewayStatus(c.UserContext(), id, entities.PaymentGatewayStatus(req.Status))
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.PaymentGatewayResponse]{
		Data: ctl.connector.ToGatewayResponse(gw),
	})
}

func (ctl BillingController) UpdatePaymentGatewayFee(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidBillingIDProblem(c, "id")
	}
	var req model.UpdatePaymentGatewayFeeRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	gw, err := ctl.usecase.UpdatePaymentGatewayFee(c.UserContext(), id, req.FeeType, req.FeeFlat, req.FeePercent, req.FeeBearer, extractActorUUID(c))
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.PaymentGatewayResponse]{
		Data: ctl.connector.ToGatewayResponse(gw),
	})
}

func (ctl BillingController) ListManualTransferAccounts(c *fiber.Ctx) error {
	items, err := ctl.usecase.ListActiveManualTransferAccounts(c.UserContext())
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ctl.connector.ToGatewayAccountListResponse(items))
}

func (ctl BillingController) ListGatewayAccounts(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidBillingIDProblem(c, "id")
	}
	items, err := ctl.usecase.ListGatewayAccounts(c.UserContext(), id)
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ctl.connector.ToGatewayAccountListResponse(items))
}

func (ctl BillingController) CreateGatewayAccount(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidBillingIDProblem(c, "id")
	}
	var req model.CreatePaymentGatewayAccountRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	isPrimary := req.IsPrimary != nil && *req.IsPrimary
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	acc, err := ctl.usecase.CreateGatewayAccount(c.UserContext(), id, req.AccountNumber, req.AccountHolder, isPrimary, isActive, extractActorUUID(c))
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[model.PaymentGatewayAccountResponse]{Data: ctl.connector.ToGatewayAccountResponse(acc)})
}

func (ctl BillingController) UpdateGatewayAccount(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidBillingIDProblem(c, "id")
	}
	accountID, err := uuid.Parse(c.Params("account_id"))
	if err != nil {
		return invalidBillingIDProblem(c, "account_id")
	}
	var req model.UpdatePaymentGatewayAccountRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	existing, err := ctl.usecase.GetGatewayAccountForUpdate(c.UserContext(), id, accountID)
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	isPrimary := existing.IsPrimary
	if req.IsPrimary != nil {
		isPrimary = *req.IsPrimary
	}
	isActive := existing.IsActive
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	acc, err := ctl.usecase.UpdateGatewayAccount(c.UserContext(), id, accountID, req.AccountNumber, req.AccountHolder, isPrimary, isActive, extractActorUUID(c))
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.PaymentGatewayAccountResponse]{Data: ctl.connector.ToGatewayAccountResponse(acc)})
}

func (ctl BillingController) DeleteGatewayAccount(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidBillingIDProblem(c, "id")
	}
	accountID, err := uuid.Parse(c.Params("account_id"))
	if err != nil {
		return invalidBillingIDProblem(c, "account_id")
	}
	if err := ctl.usecase.DeleteGatewayAccount(c.UserContext(), id, accountID, extractActorUUID(c)); err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[map[string]any]{Data: map[string]any{"deleted": true}})
}

// ---- Belibayar operational endpoints ---------------------------------------

func (ctl BillingController) BelibayarStatus(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[map[string]any]{Data: ctl.usecase.BelibayarStatus()})
}

func (ctl BillingController) ListBelibayarChannels(c *fiber.Ctx) error {
	channels, err := ctl.usecase.BelibayarChannels(c.UserContext())
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[map[string]any]{Data: map[string]any{"channels": channels}})
}

func (ctl BillingController) GetBelibayarBalance(c *fiber.Ctx) error {
	balance, err := ctl.usecase.BelibayarBalance(c.UserContext())
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[any]{Data: balance})
}

func (ctl BillingController) SyncBelibayarGateways(c *fiber.Ctx) error {
	res, err := ctl.usecase.SyncBelibayarGateways(c.UserContext(), extractActorUUID(c))
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[map[string]any]{Data: res})
}

func (ctl BillingController) CreateBelibayarPayment(c *fiber.Ctx) error {
	var req model.CreateBelibayarPaymentRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	orderID, err := sharedentities.ParseUUIDv7(req.OrderID)
	if err != nil {
		return invalidBillingIDProblem(c, "order_id")
	}
	gatewayID, err := sharedentities.ParseUUIDv7(req.GatewayID)
	if err != nil {
		return invalidBillingIDProblem(c, "gateway_id")
	}
	p, err := ctl.usecase.CreateBelibayarPayment(c.UserContext(), usecases.BelibayarPaymentInput{
		OrderID:          orderID,
		GatewayID:        gatewayID,
		Amount:           req.Amount,
		ExpiresInMinutes: req.ExpiresInMinutes,
		CallbackURL:      req.CallbackURL,
		SuccessReturnURL: req.SuccessReturnURL,
		CancelReturnURL:  req.CancelReturnURL,
		RecordedBy:       extractActorUUID(c),
	})
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[model.PaymentResponse]{
		Data: ctl.connector.ToPaymentResponse(p),
	})
}

func (ctl BillingController) GetBelibayarPaymentStatus(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidBillingIDProblem(c, "id")
	}
	p, err := ctl.usecase.GetBelibayarPaymentStatus(c.UserContext(), id)
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.PaymentResponse]{
		Data: ctl.connector.ToPaymentResponse(p),
	})
}

func (ctl BillingController) CancelBelibayarPayment(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidBillingIDProblem(c, "id")
	}
	var req model.CancelBelibayarPaymentRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	p, err := ctl.usecase.CancelBelibayarPayment(c.UserContext(), id, extractActorUUID(c), req.Reason)
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.PaymentResponse]{
		Data: ctl.connector.ToPaymentResponse(p),
	})
}

func (ctl BillingController) SimulateBelibayarPayment(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidBillingIDProblem(c, "id")
	}
	var req model.SimulateBelibayarPaymentRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	p, err := ctl.usecase.SimulateBelibayarPayment(c.UserContext(), id, extractActorUUID(c), req.Action)
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.PaymentResponse]{
		Data: ctl.connector.ToPaymentResponse(p),
	})
}

func (ctl BillingController) GetPendingBelibayarPayment(c *fiber.Ctx) error {
	orderID, err := sharedentities.ParseUUIDv7(c.Params("orderId"))
	if err != nil {
		return invalidBillingIDProblem(c, "orderId")
	}
	p, err := ctl.usecase.FindPendingBelibayarPayment(c.UserContext(), orderID)
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.PaymentResponse]{
		Data: ctl.connector.ToPaymentResponse(p),
	})
}

func (ctl BillingController) HandleBelibayarWebhook(c *fiber.Ctx) error {
	rawBody := append([]byte(nil), c.Body()...)
	result, err := ctl.usecase.HandleBelibayarWebhook(c.UserContext(), rawBody, strings.TrimSpace(c.Get("X-Belibayar-Signature")), c.IP())
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[map[string]any]{Data: result})
}

func (ctl BillingController) ListBelibayarTransactions(c *fiber.Ctx) error {
	var q model.BelibayarTransactionListQuery
	if err := c.QueryParser(&q); err != nil {
		return invalidQueryProblem(c)
	}
	q = q.NormalizeAndSync()
	if prob, bad := ctl.validator.ValidateStruct(&q); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	items, meta, err := ctl.usecase.ListBelibayarTransactions(c.UserContext(), entities.BelibayarTransactionFilter{
		Page: q.Page, PerPage: q.PerPage, Search: q.Search, Kind: q.Kind, Status: q.Status,
		DateFrom: q.DateFrom, DateTo: q.DateTo,
	})
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.PaginatedResponse[entities.BelibayarTransaction]{Data: items, Meta: meta})
}

func (ctl BillingController) CreateBelibayarPaymentLink(c *fiber.Ctx) error {
	var req model.CreateBelibayarPaymentLinkRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	link, err := ctl.usecase.CreateBelibayarPaymentLink(c.UserContext(), usecases.BelibayarLinkInput{
		Reference: req.Reference, Amount: req.Amount, ChannelsAllowed: req.ChannelsAllowed,
		Description: req.Description, CustomerName: req.CustomerName, CustomerEmail: req.CustomerEmail,
		CustomerPhone: req.CustomerPhone, ExpiryMinutes: req.ExpiryMinutes,
		SuccessURL: req.SuccessURL, FailureURL: req.FailureURL, CreatedBy: extractActorUUID(c),
	})
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[entities.BelibayarPaymentLink]{Data: link})
}

func (ctl BillingController) ListBelibayarPaymentLinks(c *fiber.Ctx) error {
	var q sharedmodel.PaginationQuery
	if err := c.QueryParser(&q); err != nil {
		return invalidQueryProblem(c)
	}
	q.Normalize("created_at")
	items, meta, err := ctl.usecase.ListBelibayarPaymentLinks(c.UserContext(), q.Page, q.PerPage, strings.TrimSpace(c.Query("status")), strings.TrimSpace(c.Query("search")))
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.PaginatedResponse[entities.BelibayarPaymentLink]{Data: items, Meta: meta})
}

func (ctl BillingController) GetBelibayarPaymentLinkStatus(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidBillingIDProblem(c, "id")
	}
	link, err := ctl.usecase.GetBelibayarPaymentLinkStatus(c.UserContext(), id)
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[entities.BelibayarPaymentLink]{Data: link})
}

func (ctl BillingController) CancelBelibayarPaymentLink(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidBillingIDProblem(c, "id")
	}
	var req model.PaymentLinkStatusRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	link, err := ctl.usecase.CancelBelibayarPaymentLink(c.UserContext(), id, extractActorUUID(c), req.Reason)
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[entities.BelibayarPaymentLink]{Data: link})
}

func (ctl BillingController) CreateBelibayarStaticQR(c *fiber.Ctx) error {
	var req model.CreateStaticQRRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	qr, err := ctl.usecase.CreateBelibayarStaticQR(c.UserContext(), usecases.BelibayarStaticQRInput{
		Label: req.Label, Reference: req.Reference, CreatedBy: extractActorUUID(c),
	})
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[entities.BelibayarStaticQR]{Data: qr})
}

func (ctl BillingController) ListBelibayarStaticQR(c *fiber.Ctx) error {
	var q sharedmodel.PaginationQuery
	if err := c.QueryParser(&q); err != nil {
		return invalidQueryProblem(c)
	}
	q.Normalize("created_at")
	items, meta, err := ctl.usecase.ListBelibayarStaticQR(c.UserContext(), q.Page, q.PerPage, strings.TrimSpace(c.Query("status")), strings.TrimSpace(c.Query("search")))
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.PaginatedResponse[entities.BelibayarStaticQR]{Data: items, Meta: meta})
}

func (ctl BillingController) GetBelibayarStaticQRDetail(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidBillingIDProblem(c, "id")
	}
	detail, err := ctl.usecase.GetBelibayarStaticQRDetail(c.UserContext(), id)
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[map[string]any]{Data: detail})
}

func (ctl BillingController) DeactivateBelibayarStaticQR(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidBillingIDProblem(c, "id")
	}
	qr, err := ctl.usecase.DeactivateBelibayarStaticQR(c.UserContext(), id, extractActorUUID(c))
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[entities.BelibayarStaticQR]{Data: qr})
}

func (ctl BillingController) SimulateBelibayarStaticQR(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidBillingIDProblem(c, "id")
	}
	var req model.SimulateStaticQRRequest
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	res, err := ctl.usecase.SimulateBelibayarStaticQR(c.UserContext(), id, req.Amount, extractActorUUID(c))
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[any]{Data: res})
}

func (ctl BillingController) GetBelibayarWithdrawBanks(c *fiber.Ctx) error {
	banks, err := ctl.usecase.BelibayarBanks(c.UserContext())
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[any]{Data: banks})
}

func (ctl BillingController) WithdrawInquiry(c *fiber.Ctx) error {
	var req model.WithdrawInquiryInput
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	res, err := ctl.usecase.WithdrawInquiry(c.UserContext(), usecases.WithdrawInquiryInput{
		DestinationType: req.DestinationType, BankCode: req.BankCode, AccountNo: req.AccountNo, Amount: req.Amount,
	}, extractActorUUID(c))
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[any]{Data: res})
}

func (ctl BillingController) Withdraw(c *fiber.Ctx) error {
	var req model.WithdrawInput
	if prob, bad := ctl.validator.DecodeStrictJSONBadRequestOnUnknown(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	res, err := ctl.usecase.Withdraw(c.UserContext(), usecases.WithdrawInput{
		Reference: req.Reference, Amount: req.Amount, InquiryID: req.InquiryID,
		AccountName: req.AccountName, Type: req.Type, Gratis: req.Gratis, Remark: req.Remark,
	}, extractActorUUID(c))
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[any]{Data: res})
}

func (ctl BillingController) WithdrawStatus(c *fiber.Ctx) error {
	reference := strings.TrimSpace(c.Params("reference"))
	if reference == "" {
		return invalidBillingIDProblem(c, "reference")
	}
	res, err := ctl.usecase.WithdrawStatus(c.UserContext(), reference)
	if err != nil {
		return handleBillingDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[any]{Data: res})
}

func extractActorUUID(c *fiber.Ctx) uuid.UUID {
	raw, ok := c.Locals(middleware.AuthUserIDKey).(uuid.UUID)
	if ok {
		return raw
	}
	if s, ok := c.Locals(middleware.AuthUserIDKey).(string); ok {
		if parsed, err := uuid.Parse(strings.TrimSpace(s)); err == nil {
			return parsed
		}
	}
	return uuid.Nil
}

func invalidBillingIDProblem(c *fiber.Ctx, field string) error {
	return validationProblem(c, field+" harus berupa UUIDv7 yang valid.", field, "must be a valid UUIDv7")
}

func validationProblem(c *fiber.Ctx, detail, field, reason string) error {
	params := []sharedmodel.InvalidParam{}
	if field != "" {
		params = append(params, sharedmodel.InvalidParam{Name: field, Reason: reason})
	}
	return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
		Type: "https://sewerp.app/errors/validation_failed", Title: "Validation Failed",
		Status: fiber.StatusUnprocessableEntity, Detail: detail, Code: "VALIDATION_FAILED",
		InvalidParams: params,
	})
}

func invalidQueryProblem(c *fiber.Ctx) error {
	return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
		Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Query Parameters",
		Status: fiber.StatusUnprocessableEntity, Detail: "Unable to parse query parameters.", Code: "INVALID_QUERY",
	})
}

func handleBillingDomainError(c *fiber.Ctx, err error) error {
	return sharedmodel.HandleDomainError(c, err, sharedmodel.DomainProblemConfig{
		NotFound: &sharedmodel.ProblemDetails{
			Type:   "https://sewerp.app/errors/not_found",
			Title:  "Not Found",
			Status: fiber.StatusNotFound,
			Detail: "Data billing tidak ditemukan.",
			Code:   "NOT_FOUND",
		},
		Internal: &sharedmodel.ProblemDetails{
			Type:   "https://sewerp.app/errors/internal_error",
			Title:  "Internal Server Error",
			Status: fiber.StatusInternalServerError,
			Detail: "Terjadi kesalahan internal pada modul billing.",
			Code:   "INTERNAL_ERROR",
		},
		Extras: []sharedmodel.ProblemMapper{
			sharedmodel.OnError(sharedentities.ErrUnauthorized, sharedmodel.ProblemDetails{
				Type:   "https://sewerp.app/errors/unauthorized",
				Title:  "Unauthorized",
				Status: fiber.StatusUnauthorized,
				Detail: "Signature atau kredensial tidak valid.",
				Code:   "UNAUTHORIZED",
			}),
			sharedmodel.OnError(sharedentities.ErrForbidden, sharedmodel.ProblemDetails{
				Type:   "https://sewerp.app/errors/forbidden",
				Title:  "Forbidden",
				Status: fiber.StatusForbidden,
				Detail: "Anda tidak memiliki izin untuk aksi ini.",
				Code:   "FORBIDDEN",
			}),
			sharedmodel.OnError(sharedentities.ErrPreconditionFailed, sharedmodel.ProblemDetails{
				Type:   "https://sewerp.app/errors/belibayar_not_configured",
				Title:  "Belibayar Belum Dikonfigurasi",
				Status: fiber.StatusPreconditionFailed,
				Detail: err.Error(),
				Code:   "BELIBAYAR_NOT_CONFIGURED",
			}),
			sharedmodel.OnError(sharedentities.ErrBadGateway, sharedmodel.ProblemDetails{
				Type:   "https://sewerp.app/errors/bad_gateway",
				Title:  "Payment Gateway Upstream Error",
				Status: fiber.StatusBadGateway,
				Detail: err.Error(),
				Code:   "BAD_GATEWAY",
			}),
			sharedmodel.OnError(sharedentities.ErrConflict, sharedmodel.ProblemDetails{
				Type:   "https://sewerp.app/errors/conflict",
				Title:  "Conflict",
				Status: fiber.StatusConflict,
				Detail: err.Error(),
				Code:   "CONFLICT",
			}),
			sharedmodel.OnError(sharedentities.ErrPaymentPending, sharedmodel.ProblemDetails{
				Type:   "https://sewerp.app/errors/payment_pending",
				Title:  "Pembayaran Pending Masih Ada",
				Status: fiber.StatusConflict,
				Detail: err.Error(),
				Code:   "PAYMENT_PENDING",
			}),
		},
	})
}
