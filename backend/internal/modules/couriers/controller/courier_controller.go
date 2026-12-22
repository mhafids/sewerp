package controller

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/hikuga/sewerp/backend/internal/modules/couriers/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/couriers/model"
	"github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

var (
	allowedListQueries = map[string]struct{}{
		"page": {}, "per_page": {}, "search": {},
		"type": {}, "status": {},
		"sort_by": {}, "sort_dir": {},
	}
	allowedSearchQueries = map[string]struct{}{
		"q": {}, "search": {},
	}
	allowedShipmentListQueries = map[string]struct{}{
		"page": {}, "per_page": {}, "order_number": {},
		"search": {}, "date_from": {}, "date_to": {},
		"courier_id": {}, "service_type": {}, "ongoing_only": {},
	}
)

type CourierController struct {
	usecase   usecases.CourierUsecase
	connector model.CourierModelConnector
	validator sharedmodel.StrictValidator
}

func NewCourierController(
	usecase usecases.CourierUsecase,
	connector model.CourierModelConnector,
	validator sharedmodel.StrictValidator,
) CourierController {
	return CourierController{usecase: usecase, connector: connector, validator: validator}
}

func (ctl CourierController) List(c *fiber.Ctx) error {
	if prob, bad := sharedmodel.ValidateAllowedQueryParams(c, allowedListQueries); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	var q model.CourierListQuery
	if err := c.QueryParser(&q); err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Query Parameters",
			Status: fiber.StatusUnprocessableEntity, Detail: "Unable to parse query parameters.", Code: "INVALID_QUERY",
		})
	}
	q = q.NormalizeAndSync()
	if prob, bad := ctl.validator.ValidateStruct(&q); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	items, meta, err := ctl.usecase.ListCouriers(c.UserContext(), ctl.connector.ToListFilter(q))
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ctl.connector.ToListResponse(items, meta))
}

func (ctl CourierController) Search(c *fiber.Ctx) error {
	if prob, bad := sharedmodel.ValidateAllowedQueryParams(c, allowedSearchQueries); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	var q model.CourierSearchQuery
	if err := c.QueryParser(&q); err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Query Parameters",
			Status: fiber.StatusUnprocessableEntity, Detail: "Unable to parse lookup query parameters.", Code: "INVALID_QUERY",
		})
	}
	if prob, bad := ctl.validator.ValidateStruct(&q); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	items, err := ctl.usecase.SearchActiveCouriers(c.UserContext(), q.EffectiveSearch())
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ctl.connector.ToLookupResponse(items))
}

func (ctl CourierController) Detail(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidCourierIDProblem(c)
	}
	item, err := ctl.usecase.GetCourierDetail(c.UserContext(), id)
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.CourierDetailResponse]{
		Data: ctl.connector.ToDetailResponse(item),
	})
}

func (ctl CourierController) UpdateStatus(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidCourierIDProblem(c)
	}
	var req model.UpdateCourierStatusRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	updated, err := ctl.usecase.UpdateCourierStatus(c.UserContext(), id, ctl.connector.ToStatusEntity(req.Status))
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.CourierResponse]{
		Data: ctl.connector.ToResponse(updated),
	})
}

func (ctl CourierController) Shipments(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidCourierIDProblem(c)
	}
	ongoingOnly := true
	if v := strings.TrimSpace(c.Query("ongoing_only")); v != "" {
		switch strings.ToLower(v) {
		case "true", "1", "yes":
			ongoingOnly = true
		case "false", "0", "no":
			ongoingOnly = false
		default:
			return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
				Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Query Parameter",
				Status: fiber.StatusUnprocessableEntity,
				Detail: "ongoing_only must be a boolean value.",
				Code:   "VALIDATION_FAILED",
				InvalidParams: []sharedmodel.InvalidParam{{
					Name:   "ongoing_only",
					Reason: "must be true or false",
				}},
			})
		}
	}
	items, err := ctl.usecase.ListShipments(c.UserContext(), id, ongoingOnly)
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ctl.connector.ToShipmentsResponse(items))
}

func (ctl CourierController) OngoingCounts(c *fiber.Ctx) error {
	counts, err := ctl.usecase.GetOngoingCounts(c.UserContext())
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ctl.connector.ToOngoingCountsResponse(counts))
}

func (ctl CourierController) ListServices(c *fiber.Ctx) error {
	courierID, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidCourierIDProblem(c)
	}
	items, err := ctl.usecase.ListServices(c.UserContext(), courierID)
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ctl.connector.ToServicesResponse(items))
}

func (ctl CourierController) CreateService(c *fiber.Ctx) error {
	courierID, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidCourierIDProblem(c)
	}
	var req model.CreateCourierServiceRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	status := entities.CourierStatusActive
	if req.Status != "" {
		status = entities.CourierStatus(req.Status)
	}
	created, err := ctl.usecase.CreateService(c.UserContext(), entities.CourierService{
		CourierID:   courierID,
		Code:        req.Code,
		Name:        req.Name,
		ServiceType: entities.CourierServiceType(req.ServiceType),
		SLAMinDays:  req.SLAMinDays,
		SLAMaxDays:  req.SLAMaxDays,
		SLALabel:    req.SLALabel,
		Status:      status,
		Description: req.Description,
	})
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[model.CourierServiceResponse]{
		Data: ctl.connector.ToServiceResponse(created),
	})
}

func (ctl CourierController) UpdateService(c *fiber.Ctx) error {
	courierID, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidCourierIDProblem(c)
	}
	serviceID, err := sharedentities.ParseUUIDv7(c.Params("service_id"))
	if err != nil {
		return invalidServiceIDProblem(c)
	}
	var req model.UpdateCourierServiceRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	updated, err := ctl.usecase.UpdateService(c.UserContext(), entities.CourierService{
		ID:          serviceID,
		CourierID:   courierID,
		Code:        req.Code,
		Name:        req.Name,
		ServiceType: entities.CourierServiceType(req.ServiceType),
		SLAMinDays:  req.SLAMinDays,
		SLAMaxDays:  req.SLAMaxDays,
		SLALabel:    req.SLALabel,
		Status:      entities.CourierStatus(req.Status),
		Description: req.Description,
	})
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.CourierServiceResponse]{
		Data: ctl.connector.ToServiceResponse(updated),
	})
}

func (ctl CourierController) UpdateServiceStatus(c *fiber.Ctx) error {
	courierID, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidCourierIDProblem(c)
	}
	serviceID, err := sharedentities.ParseUUIDv7(c.Params("service_id"))
	if err != nil {
		return invalidServiceIDProblem(c)
	}
	var req model.UpdateCourierServiceStatusRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	updated, err := ctl.usecase.UpdateServiceStatus(c.UserContext(), courierID, serviceID, entities.CourierStatus(req.Status))
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.CourierServiceResponse]{
		Data: ctl.connector.ToServiceResponse(updated),
	})
}

func (ctl CourierController) ListAllShipments(c *fiber.Ctx) error {
	if prob, bad := sharedmodel.ValidateAllowedQueryParams(c, allowedShipmentListQueries); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	var q model.ShipmentListQuery
	if err := c.QueryParser(&q); err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Query Parameters",
			Status: fiber.StatusUnprocessableEntity, Detail: "Unable to parse query parameters.", Code: "INVALID_QUERY",
		})
	}
	q.PaginationQuery.Normalize("shipped_at")
	if prob, bad := ctl.validator.ValidateStruct(&q); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	var courierUUID *uuid.UUID
	if q.CourierID != "" {
		parsed, _ := uuid.Parse(q.CourierID)
		courierUUID = &parsed
	}
	ongoingOnly := false
	switch strings.ToLower(strings.TrimSpace(q.OngoingOnly)) {
	case "true", "1", "yes":
		ongoingOnly = true
	}

	wib := time.FixedZone("WIB", 7*3600)
	var dateFrom, dateTo *time.Time
	if q.DateFrom != "" {
		parsedFrom, err := time.ParseInLocation("2006-01-02", q.DateFrom, wib)
		if err != nil {
			return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
				Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Date Format",
				Status: fiber.StatusUnprocessableEntity, Detail: "Format date_from harus YYYY-MM-DD.", Code: "INVALID_DATE_RANGE",
			})
		}
		dateFrom = &parsedFrom
	}
	if q.DateTo != "" {
		parsedTo, err := time.ParseInLocation("2006-01-02", q.DateTo, wib)
		if err != nil {
			return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
				Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Date Format",
				Status: fiber.StatusUnprocessableEntity, Detail: "Format date_to harus YYYY-MM-DD.", Code: "INVALID_DATE_RANGE",
			})
		}
		if dateFrom != nil && dateFrom.After(parsedTo) {
			return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
				Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Date Range",
				Status: fiber.StatusUnprocessableEntity, Detail: "date_from tidak boleh lebih besar dari date_to.", Code: "INVALID_DATE_RANGE",
			})
		}
		endExclusive := parsedTo.AddDate(0, 0, 1)
		dateTo = &endExclusive
	}

	items, meta, err := ctl.usecase.ListAllShipments(c.UserContext(), entities.ShipmentListFilter{
		OrderNumber: q.OrderNumber,
		Search:      strings.TrimSpace(q.Search),
		DateFrom:    dateFrom,
		DateTo:      dateTo,
		CourierID:   courierUUID,
		ServiceType: q.ServiceType,
		OngoingOnly: ongoingOnly,
		Page:        q.Page,
		PerPage:     q.PerPage,
	})
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(ctl.connector.ToShipmentsPaginatedResponse(items, meta))
}

func (ctl CourierController) GetShipmentDetail(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidShipmentIDProblem(c)
	}
	ship, err := ctl.usecase.GetShipmentDetail(c.UserContext(), id)
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.CourierShipmentResponse]{
		Data: ctl.connector.ToShipmentResponse(ship),
	})
}

func (ctl CourierController) CreateShipmentsBatch(c *fiber.Ctx) error {
	var req model.CreateShipmentsBatchRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	inputs := make([]entities.CourierShipment, 0, len(req.Shipments))
	for _, s := range req.Shipments {
		var courierUUID *uuid.UUID
		if s.CourierID != "" {
			parsed, _ := uuid.Parse(s.CourierID)
			courierUUID = &parsed
		}
		var serviceUUID *uuid.UUID
		if s.ServiceID != "" {
			parsed, _ := uuid.Parse(s.ServiceID)
			serviceUUID = &parsed
		}
		pkgs := make([]entities.CourierShipmentPackage, 0, len(s.Packages))
		for idx, p := range s.Packages {
			pkgs = append(pkgs, entities.CourierShipmentPackage{
				PackageNumber:     idx + 1,
				PackageCode:       p.PackageCode,
				SubTrackingNumber: p.SubTrackingNumber,
				ContentsSummary:   p.ContentsSummary,
				Quantity:          p.Quantity,
				WeightGrams:       p.WeightGrams,
				DimensionsCm:      p.DimensionsCm,
			})
		}
		photos := make([]entities.ShipmentReceiptPhoto, 0, len(s.ReceiptPhotos))
		for _, rp := range s.ReceiptPhotos {
			photos = append(photos, entities.ShipmentReceiptPhoto{
				AssetID:   rp.AssetID,
				FileName:  rp.FileName,
				MimeType:  rp.MimeType,
				URL:       rp.URL,
				SizeBytes: rp.SizeBytes,
			})
		}
		inputs = append(inputs, entities.CourierShipment{
			CourierID:        courierUUID,
			ServiceID:        serviceUUID,
			DeliveryMethod:   entities.DeliveryMethod(s.DeliveryMethod),
			ShippingCost:     s.ShippingCost,
			RecipientName:    s.RecipientName,
			RecipientAddress: s.RecipientAddress,
			RecipientPhone:   s.RecipientPhone,
			Destination:      s.Destination,
			TrackingNumber:   s.TrackingNumber,
			ReceiptPhotos:    photos,
			Notes:            s.Notes,
			Packages:         pkgs,
		})
	}
	created, err := ctl.usecase.CreateOrderShipments(c.UserContext(), req.OrderNumber, inputs)
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	resp := make([]model.CourierShipmentResponse, 0, len(created))
	for _, item := range created {
		resp = append(resp, ctl.connector.ToShipmentResponse(item))
	}
	return c.Status(fiber.StatusCreated).JSON(sharedmodel.APIResponse[[]model.CourierShipmentResponse]{
		Data: resp,
	})
}

func (ctl CourierController) UpdateShipmentStatus(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidShipmentIDProblem(c)
	}
	var req model.UpdateShipmentStatusRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	updated, err := ctl.usecase.UpdateShipmentStatus(c.UserContext(), id, entities.ShipmentStatus(req.Status))
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.CourierShipmentResponse]{
		Data: ctl.connector.ToShipmentResponse(updated),
	})
}

func (ctl CourierController) UpdateShipmentReceipt(c *fiber.Ctx) error {
	id, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidShipmentIDProblem(c)
	}
	var req model.UpdateShipmentReceiptRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	photos := make([]entities.ShipmentReceiptPhoto, 0, len(req.ReceiptPhotos))
	for _, rp := range req.ReceiptPhotos {
		photos = append(photos, entities.ShipmentReceiptPhoto{
			AssetID:   rp.AssetID,
			FileName:  rp.FileName,
			MimeType:  rp.MimeType,
			URL:       rp.URL,
			SizeBytes: rp.SizeBytes,
		})
	}
	updated, err := ctl.usecase.UpdateShipmentReceipt(c.UserContext(), id, req.TrackingNumber, photos)
	if err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[model.CourierShipmentResponse]{
		Data: ctl.connector.ToShipmentResponse(updated),
	})
}

func (ctl CourierController) UpdatePackageStatus(c *fiber.Ctx) error {
	shipmentID, err := sharedentities.ParseUUIDv7(c.Params("id"))
	if err != nil {
		return invalidShipmentIDProblem(c)
	}
	packageID, err := sharedentities.ParseUUIDv7(c.Params("package_id"))
	if err != nil {
		return invalidPackageIDProblem(c)
	}
	var req model.UpdatePackageStatusRequest
	if prob, bad := ctl.validator.DecodeStrictJSON(c, &req); bad {
		return sharedmodel.SendProblem(c, prob)
	}
	if err := ctl.usecase.UpdatePackageStatus(c.UserContext(), shipmentID, packageID, entities.ShipmentStatus(req.Status)); err != nil {
		return handleCourierDomainError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"data": fiber.Map{"status": req.Status}})
}

func invalidServiceIDProblem(c *fiber.Ctx) error {
	return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
		Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Service ID",
		Status: fiber.StatusUnprocessableEntity, Detail: "Service ID must be a valid UUIDv7.", Code: "INVALID_ID",
		InvalidParams: []sharedmodel.InvalidParam{{Name: "service_id", Reason: "must be a valid UUIDv7"}},
	})
}

func invalidShipmentIDProblem(c *fiber.Ctx) error {
	return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
		Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Shipment ID",
		Status: fiber.StatusUnprocessableEntity, Detail: "Shipment ID must be a valid UUIDv7.", Code: "INVALID_ID",
		InvalidParams: []sharedmodel.InvalidParam{{Name: "id", Reason: "must be a valid UUIDv7"}},
	})
}

func invalidPackageIDProblem(c *fiber.Ctx) error {
	return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
		Type: "https://sewerp.app/errors/validation_failed", Title: "Invalid Package ID",
		Status: fiber.StatusUnprocessableEntity, Detail: "Package ID must be a valid UUIDv7.", Code: "INVALID_ID",
		InvalidParams: []sharedmodel.InvalidParam{{Name: "package_id", Reason: "must be a valid UUIDv7"}},
	})
}

func invalidCourierIDProblem(c *fiber.Ctx) error {
	return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
		Type:   "https://sewerp.app/errors/validation_failed",
		Title:  "Invalid Courier ID",
		Status: fiber.StatusUnprocessableEntity,
		Detail: "Courier ID must be a valid UUIDv7.",
		Code:   "INVALID_ID",
		InvalidParams: []sharedmodel.InvalidParam{{
			Name:   "id",
			Reason: "must be a valid UUIDv7",
		}},
	})
}

func handleCourierDomainError(c *fiber.Ctx, err error) error {
	return sharedmodel.HandleDomainError(c, err, sharedmodel.DomainProblemConfig{
		NotFound: &sharedmodel.ProblemDetails{
			Type:   "https://sewerp.app/errors/not_found",
			Title:  "Kurir Tidak Ditemukan",
			Status: fiber.StatusNotFound,
			Detail: "Data kurir / pengiriman tidak ditemukan.",
			Code:   "NOT_FOUND",
		},
	})
}
