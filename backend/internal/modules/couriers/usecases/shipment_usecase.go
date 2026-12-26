package usecases

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	infracrypto "github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/modules/couriers/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

// NormalizeTrackingNumber canonicalizes a waybill before blind indexing/lookup.
func NormalizeTrackingNumber(raw string) string {
	return strings.ToUpper(strings.TrimSpace(raw))
}

// ---------------------------------------------------------------------------
// Shipments & tracking events
// ---------------------------------------------------------------------------

func (u CourierUsecase) ListShipments(ctx context.Context, courierID uuid.UUID, ongoingOnly bool) ([]entities.CourierShipment, error) {
	records, err := u.repo.ListShipmentsByCourier(ctx, courierID, ongoingOnly)
	if err != nil {
		return nil, err
	}
	out := make([]entities.CourierShipment, 0, len(records))
	for i := range records {
		ship, err := u.decryptShipment(records[i])
		if err != nil {
			return nil, err
		}
		out = append(out, ship)
	}
	return out, nil
}

func (u CourierUsecase) ListAllShipments(ctx context.Context, filter entities.ShipmentListFilter) ([]entities.CourierShipment, sharedmodel.PaginationMeta, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PerPage < 1 {
		filter.PerPage = 20
	}
	offset := (filter.Page - 1) * filter.PerPage
	if offset >= sharedmodel.MaxDeliverableRows {
		return nil, sharedmodel.PaginationMeta{}, sharedentities.ErrPaginationCapExceeded
	}
	res, err := u.repo.ListAllShipments(ctx, filter)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, err
	}
	out := make([]entities.CourierShipment, 0, len(res.Records))
	for i := range res.Records {
		ship, err := u.decryptShipment(res.Records[i])
		if err != nil {
			return nil, sharedmodel.PaginationMeta{}, err
		}
		out = append(out, ship)
	}

	totalMatching := res.TotalMatching
	if needle := strings.ToLower(strings.TrimSpace(filter.Search)); needle != "" {
		needleNoHash := strings.TrimPrefix(needle, "#")
		filtered := make([]entities.CourierShipment, 0, len(out))
		for _, ship := range out {
			if matchesShipmentSearch(ship, needle, needleNoHash) {
				filtered = append(filtered, ship)
			}
		}
		totalMatching = len(filtered)
		if offset >= totalMatching {
			out = []entities.CourierShipment{}
		} else {
			end := offset + filter.PerPage
			if end > totalMatching {
				end = totalMatching
			}
			out = filtered[offset:end]
		}
	}

	meta := sharedmodel.NewPaginationMeta(filter.Page, filter.PerPage, totalMatching, sharedmodel.MaxDeliverableRows)
	return out, meta, nil
}

func matchesShipmentSearch(ship entities.CourierShipment, needle, needleNoHash string) bool {
	if strings.Contains(strings.ToLower(ship.TrackingNumber), needle) {
		return true
	}
	if needleNoHash != "" && strings.Contains(strings.ToLower(ship.OrderNumber), needleNoHash) {
		return true
	}
	if strings.Contains(strings.ToLower(ship.RecipientName), needle) {
		return true
	}
	for _, pkg := range ship.Packages {
		if pkg.SubTrackingNumber != "" && strings.Contains(strings.ToLower(pkg.SubTrackingNumber), needle) {
			return true
		}
	}
	return false
}

func (u CourierUsecase) GetShipmentDetail(ctx context.Context, shipmentID uuid.UUID) (entities.CourierShipment, error) {
	rec, err := u.repo.FindShipmentByID(ctx, shipmentID)
	if err != nil {
		return entities.CourierShipment{}, err
	}
	return u.decryptShipment(rec)
}

func (u CourierUsecase) ListServices(ctx context.Context, courierID uuid.UUID) ([]entities.CourierService, error) {
	if _, err := u.repo.FindByID(ctx, courierID); err != nil {
		return nil, err
	}
	recs, err := u.repo.ListServicesByCourier(ctx, courierID)
	if err != nil {
		return nil, err
	}
	return mapServiceRecordsToEntities(recs), nil
}

func (u CourierUsecase) CreateService(ctx context.Context, input entities.CourierService) (entities.CourierService, error) {
	if _, err := u.repo.FindByID(ctx, input.CourierID); err != nil {
		return entities.CourierService{}, err
	}
	input.Code = strings.ToUpper(strings.TrimSpace(input.Code))
	input.Name = strings.TrimSpace(input.Name)
	if input.Status == "" {
		input.Status = entities.CourierStatusActive
	}
	if err := input.ValidateInvariants(); err != nil {
		return entities.CourierService{}, err
	}
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.CourierService{}, err
	}
	now := time.Now().UTC()
	input.ID = id
	input.CreatedAt = now
	input.UpdatedAt = now
	rec := entities.CourierServiceRecord{
		ID:          input.ID,
		CourierID:   input.CourierID,
		Code:        input.Code,
		Name:        input.Name,
		ServiceType: input.ServiceType,
		SLAMinDays:  input.SLAMinDays,
		SLAMaxDays:  input.SLAMaxDays,
		SLALabel:    strings.TrimSpace(input.SLALabel),
		Status:      input.Status,
		Description: strings.TrimSpace(input.Description),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := u.repo.CreateService(ctx, rec); err != nil {
		return entities.CourierService{}, err
	}
	return input, nil
}

func (u CourierUsecase) UpdateService(ctx context.Context, input entities.CourierService) (entities.CourierService, error) {
	existing, err := u.repo.FindServiceByID(ctx, input.ID)
	if err != nil {
		return entities.CourierService{}, err
	}
	if existing.CourierID != input.CourierID {
		return entities.CourierService{}, sharedentities.ErrNotFound
	}
	input.Code = strings.ToUpper(strings.TrimSpace(input.Code))
	input.Name = strings.TrimSpace(input.Name)
	if input.Status == "" {
		input.Status = existing.Status
	}
	if err := input.ValidateInvariants(); err != nil {
		return entities.CourierService{}, err
	}
	now := time.Now().UTC()
	rec := entities.CourierServiceRecord{
		ID:          input.ID,
		CourierID:   input.CourierID,
		Code:        input.Code,
		Name:        input.Name,
		ServiceType: input.ServiceType,
		SLAMinDays:  input.SLAMinDays,
		SLAMaxDays:  input.SLAMaxDays,
		SLALabel:    strings.TrimSpace(input.SLALabel),
		Status:      input.Status,
		Description: strings.TrimSpace(input.Description),
		UpdatedAt:   now,
	}
	if err := u.repo.UpdateService(ctx, rec); err != nil {
		return entities.CourierService{}, err
	}
	updated, err := u.repo.FindServiceByID(ctx, input.ID)
	if err != nil {
		return entities.CourierService{}, err
	}
	mapped := mapServiceRecordsToEntities([]entities.CourierServiceRecord{updated})
	return mapped[0], nil
}

func (u CourierUsecase) UpdateServiceStatus(ctx context.Context, courierID uuid.UUID, serviceID uuid.UUID, status entities.CourierStatus) (entities.CourierService, error) {
	if status != entities.CourierStatusActive && status != entities.CourierStatusInactive {
		return entities.CourierService{}, fmt.Errorf("%w: status layanan tidak valid", sharedentities.ErrValidation)
	}
	rec, err := u.repo.UpdateServiceStatus(ctx, courierID, serviceID, status)
	if err != nil {
		return entities.CourierService{}, err
	}
	mapped := mapServiceRecordsToEntities([]entities.CourierServiceRecord{rec})
	return mapped[0], nil
}

func (u CourierUsecase) GetOngoingCounts(ctx context.Context) (map[string]int, error) {
	counts, err := u.repo.OngoingCounts(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[string]int, len(counts))
	for id, total := range counts {
		out[id.String()] = total
	}
	return out, nil
}

// CreateShipment is an internal operation (seeder now, orders module later).
func (u CourierUsecase) CreateShipment(ctx context.Context, input entities.CourierShipment) (entities.CourierShipment, error) {
	if input.DeliveryMethod == "" {
		input.DeliveryMethod = entities.DeliveryThirdPartyCourier
	}
	validated, err := input.ValidateInvariants()
	if err != nil {
		return entities.CourierShipment{}, err
	}
	input = validated
	if input.CourierID != nil && *input.CourierID != uuid.Nil {
		if _, err := u.repo.FindByID(ctx, *input.CourierID); err != nil {
			return entities.CourierShipment{}, err
		}
	}

	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.CourierShipment{}, err
	}
	now := time.Now().UTC()
	if input.CreatedAt.IsZero() {
		input.CreatedAt = now
	}
	if input.UpdatedAt.IsZero() {
		input.UpdatedAt = now
	}
	if input.ShippedAt.IsZero() {
		input.ShippedAt = now
	}
	if input.CurrentStatusAt.IsZero() {
		input.CurrentStatusAt = input.ShippedAt
	}
	input.ID = id
	for i := range input.Packages {
		if input.Packages[i].ID == uuid.Nil {
			pkgID, err := sharedentities.NewUUIDv7()
			if err != nil {
				return entities.CourierShipment{}, err
			}
			input.Packages[i].ID = pkgID
		}
		input.Packages[i].ShipmentID = id
		if input.Packages[i].CurrentStatus == "" {
			input.Packages[i].CurrentStatus = input.CurrentStatus
		}
		input.Packages[i].CreatedAt = now
		input.Packages[i].UpdatedAt = now
	}

	rec, err := u.encryptShipment(input, nil)
	if err != nil {
		return entities.CourierShipment{}, err
	}
	if err := u.repo.CreateShipment(ctx, rec); err != nil {
		return entities.CourierShipment{}, err
	}
	return input, nil
}

// CreateOrderShipments creates 1..N split shipments (each with 1..N packages) atomically for an order.
func (u CourierUsecase) CreateOrderShipments(ctx context.Context, orderNumber string, inputs []entities.CourierShipment) ([]entities.CourierShipment, error) {
	if len(inputs) == 0 {
		return nil, fmt.Errorf("%w: minimal 1 paket pengiriman harus dibuat", sharedentities.ErrValidation)
	}
	now := time.Now().UTC()
	records := make([]entities.CourierShipmentRecord, 0, len(inputs))
	for _, input := range inputs {
		input.OrderNumber = strings.ToUpper(strings.TrimSpace(orderNumber))
		if input.DeliveryMethod == "" {
			input.DeliveryMethod = entities.DeliveryThirdPartyCourier
		}
		if input.CurrentStatus == "" {
			input.CurrentStatus = entities.ShipmentStatusProcessing
		}
		if len(input.Packages) == 0 {
			return nil, fmt.Errorf("%w: setiap pengiriman wajib memiliki minimal 1 koli/paket", sharedentities.ErrValidation)
		}
		for i := range input.Packages {
			if input.Packages[i].PackageNumber == 0 {
				input.Packages[i].PackageNumber = i + 1
			}
			if input.Packages[i].CurrentStatus == "" {
				input.Packages[i].CurrentStatus = input.CurrentStatus
			}
		}
		validated, err := input.ValidateInvariants()
		if err != nil {
			return nil, err
		}
		input = validated

		if input.DeliveryMethod == entities.DeliveryThirdPartyCourier {
			courierRec, err := u.repo.FindByID(ctx, *input.CourierID)
			if err != nil {
				return nil, err
			}
			if courierRec.Status != entities.CourierStatusActive {
				return nil, fmt.Errorf("%w: kurir %s sedang nonaktif", sharedentities.ErrValidation, courierRec.Name)
			}
			input.CourierCode = courierRec.Code
			input.CourierName = courierRec.Name
			if input.ServiceID != nil && *input.ServiceID != uuid.Nil {
				srvRec, err := u.repo.FindServiceByID(ctx, *input.ServiceID)
				if err != nil {
					return nil, err
				}
				if srvRec.CourierID != courierRec.ID {
					return nil, fmt.Errorf("%w: layanan tidak dimiliki oleh kurir yang dipilih", sharedentities.ErrValidation)
				}
				if srvRec.Status != entities.CourierStatusActive {
					return nil, fmt.Errorf("%w: layanan %s sedang nonaktif", sharedentities.ErrValidation, srvRec.Name)
				}
				input.ServiceCode = srvRec.Code
				input.ServiceName = srvRec.Name
				input.ServiceType = srvRec.ServiceType
			}
		}

		id, err := sharedentities.NewUUIDv7()
		if err != nil {
			return nil, err
		}
		input.ID = id
		input.CreatedAt = now
		input.UpdatedAt = now
		if input.ShippedAt.IsZero() {
			input.ShippedAt = now
		}
		if input.CurrentStatusAt.IsZero() {
			input.CurrentStatusAt = now
		}
		for i := range input.Packages {
			pkgID, err := sharedentities.NewUUIDv7()
			if err != nil {
				return nil, err
			}
			input.Packages[i].ID = pkgID
			input.Packages[i].ShipmentID = id
			input.Packages[i].CreatedAt = now
			input.Packages[i].UpdatedAt = now
		}

		rec, err := u.encryptShipment(input, nil)
		if err != nil {
			return nil, err
		}
		records = append(records, rec)
	}

	if err := u.repo.CreateShipmentsBatch(ctx, records); err != nil {
		return nil, err
	}
	return inputs, nil
}

func (u CourierUsecase) UpdateShipmentStatus(ctx context.Context, shipmentID uuid.UUID, status entities.ShipmentStatus) (entities.CourierShipment, error) {
	if !entities.IsValidShipmentStatus(string(status)) {
		return entities.CourierShipment{}, fmt.Errorf("%w: status pengiriman tidak valid", sharedentities.ErrValidation)
	}
	if err := u.repo.UpdateShipmentStatus(ctx, shipmentID, status); err != nil {
		return entities.CourierShipment{}, err
	}
	return u.GetShipmentDetail(ctx, shipmentID)
}

func (u CourierUsecase) UpdatePackageStatus(ctx context.Context, shipmentID uuid.UUID, packageID uuid.UUID, status entities.ShipmentStatus) error {
	if !entities.IsValidShipmentStatus(string(status)) {
		return fmt.Errorf("%w: status paket tidak valid", sharedentities.ErrValidation)
	}
	return u.repo.UpdatePackageStatus(ctx, shipmentID, packageID, status)
}

func (u CourierUsecase) UpdateShipmentReceipt(ctx context.Context, shipmentID uuid.UUID, trackingNumber string, photos []entities.ShipmentReceiptPhoto) (entities.CourierShipment, error) {
	shipRec, err := u.repo.FindShipmentByID(ctx, shipmentID)
	if err != nil {
		return entities.CourierShipment{}, err
	}
	ship, err := u.decryptShipment(shipRec)
	if err != nil {
		return entities.CourierShipment{}, err
	}
	ship.TrackingNumber = strings.TrimSpace(trackingNumber)
	ship.ReceiptPhotos = photos
	validatedShip, err := ship.ValidateInvariants()
	if err != nil {
		return entities.CourierShipment{}, err
	}
	ship = validatedShip

	dek, err := u.envelope.UnwrapDEK(shipRec.EncryptedDEK, shipRec.KEKVersion, shipRec.ID.String())
	if err != nil {
		return entities.CourierShipment{}, fmt.Errorf("unwrap DEK for shipment %s: %w", shipRec.ID, err)
	}
	defer infracrypto.ZeroBytes(dek)

	shipIDStr := ship.ID.String()
	trackingEnc := ""
	trackingBlind := ""
	if ship.TrackingNumber != "" {
		trackingEnc, err = u.envelope.EncryptField(dek, ship.TrackingNumber, shipIDStr+":tracking_number")
		if err != nil {
			return entities.CourierShipment{}, err
		}
		trackingBlind = infracrypto.ComputeBlindIndex(u.blindIndexKey, NormalizeTrackingNumber(ship.TrackingNumber))
	}
	receiptPhotosEnc, err := u.encryptReceiptPhotos(dek, shipIDStr, ship.ReceiptPhotos)
	if err != nil {
		return entities.CourierShipment{}, err
	}
	if err := u.repo.UpdateShipmentReceipt(ctx, shipmentID, trackingEnc, trackingBlind, receiptPhotosEnc); err != nil {
		return entities.CourierShipment{}, err
	}
	return u.GetShipmentDetail(ctx, shipmentID)
}

// ---------------------------------------------------------------------------
// Shipment encryption (per-shipment DEK; events reuse the parent DEK)
// ---------------------------------------------------------------------------

func (u CourierUsecase) encryptShipment(s entities.CourierShipment, existingDEK []byte) (entities.CourierShipmentRecord, error) {
	var dek []byte
	var err error
	if len(existingDEK) == infracrypto.DEKSize {
		dek = make([]byte, infracrypto.DEKSize)
		copy(dek, existingDEK)
	} else {
		dek, err = u.envelope.GenerateDEK()
		if err != nil {
			return entities.CourierShipmentRecord{}, err
		}
	}
	defer infracrypto.ZeroBytes(dek)

	shipIDStr := s.ID.String()
	prefix := shipIDStr

	recipientEnc, err := u.envelope.EncryptField(dek, s.RecipientName, prefix+":recipient_name")
	if err != nil {
		return entities.CourierShipmentRecord{}, err
	}
	addressEnc, err := u.envelope.EncryptField(dek, s.RecipientAddress, prefix+":recipient_address")
	if err != nil {
		return entities.CourierShipmentRecord{}, err
	}
	phoneEnc, err := u.envelope.EncryptField(dek, s.RecipientPhone, prefix+":recipient_phone")
	if err != nil {
		return entities.CourierShipmentRecord{}, err
	}
	destinationEnc, err := u.envelope.EncryptField(dek, s.Destination, prefix+":destination")
	if err != nil {
		return entities.CourierShipmentRecord{}, err
	}
	notesEnc, err := u.envelope.EncryptField(dek, s.Notes, prefix+":notes")
	if err != nil {
		return entities.CourierShipmentRecord{}, err
	}
	trackingEnc := ""
	trackingBlind := ""
	if strings.TrimSpace(s.TrackingNumber) != "" {
		trackingEnc, err = u.envelope.EncryptField(dek, s.TrackingNumber, prefix+":tracking_number")
		if err != nil {
			return entities.CourierShipmentRecord{}, err
		}
		trackingBlind = infracrypto.ComputeBlindIndex(u.blindIndexKey, NormalizeTrackingNumber(s.TrackingNumber))
	}

	pkgRecs := make([]entities.CourierShipmentPackageRecord, 0, len(s.Packages))
	for _, pkg := range s.Packages {
		pkgPrefix := prefix + ":package:" + pkg.ID.String()
		contentsEnc, err := u.envelope.EncryptField(dek, pkg.ContentsSummary, pkgPrefix+":contents_summary")
		if err != nil {
			return entities.CourierShipmentRecord{}, err
		}
		subTrackEnc := ""
		if strings.TrimSpace(pkg.SubTrackingNumber) != "" {
			subTrackEnc, err = u.envelope.EncryptField(dek, pkg.SubTrackingNumber, pkgPrefix+":sub_tracking_number")
			if err != nil {
				return entities.CourierShipmentRecord{}, err
			}
		}
		pkgRecs = append(pkgRecs, entities.CourierShipmentPackageRecord{
			ID:                   pkg.ID,
			ShipmentID:           s.ID,
			PackageNumber:        pkg.PackageNumber,
			PackageCode:          pkg.PackageCode,
			SubTrackingNumberEnc: subTrackEnc,
			ContentsSummaryEnc:   contentsEnc,
			Quantity:             pkg.Quantity,
			WeightGrams:          pkg.WeightGrams,
			DimensionsCm:         pkg.DimensionsCm,
			CurrentStatus:        pkg.CurrentStatus,
			CreatedAt:            pkg.CreatedAt,
			UpdatedAt:            pkg.UpdatedAt,
		})
	}

	receiptPhotosEnc, err := u.encryptReceiptPhotos(dek, prefix, s.ReceiptPhotos)
	if err != nil {
		return entities.CourierShipmentRecord{}, err
	}

	wrappedDEK, kekVer, err := u.envelope.WrapDEK(dek, shipIDStr)
	if err != nil {
		return entities.CourierShipmentRecord{}, err
	}

	delMethod := s.DeliveryMethod
	if delMethod == "" {
		delMethod = entities.DeliveryThirdPartyCourier
	}

	return entities.CourierShipmentRecord{
		ID:                     s.ID,
		CourierID:              s.CourierID,
		CourierCode:            s.CourierCode,
		CourierName:            s.CourierName,
		ServiceID:              s.ServiceID,
		ServiceCode:            s.ServiceCode,
		ServiceName:            s.ServiceName,
		ServiceType:            s.ServiceType,
		DeliveryMethod:         delMethod,
		ShippingCost:           s.ShippingCost,
		OrderNumber:            strings.ToUpper(strings.TrimSpace(s.OrderNumber)),
		RecipientNameEnc:       recipientEnc,
		RecipientAddressEnc:    addressEnc,
		RecipientPhoneEnc:      phoneEnc,
		DestinationEnc:         destinationEnc,
		TrackingNumberEnc:      trackingEnc,
		TrackingNumberBlindIdx: trackingBlind,
		ReceiptPhotosEnc:       receiptPhotosEnc,
		NotesEnc:               notesEnc,
		CurrentStatus:          s.CurrentStatus,
		CurrentStatusAt:        s.CurrentStatusAt,
		ShippedAt:              s.ShippedAt,
		EncryptedDEK:           wrappedDEK,
		KEKVersion:             kekVer,
		Packages:               pkgRecs,
		CreatedAt:              s.CreatedAt,
		UpdatedAt:              s.UpdatedAt,
	}, nil
}

func (u CourierUsecase) decryptShipment(rec entities.CourierShipmentRecord) (entities.CourierShipment, error) {
	shipIDStr := rec.ID.String()
	dek, err := u.envelope.UnwrapDEK(rec.EncryptedDEK, rec.KEKVersion, shipIDStr)
	if err != nil {
		return entities.CourierShipment{}, fmt.Errorf("unwrap DEK for shipment %s: %w", shipIDStr, err)
	}
	defer infracrypto.ZeroBytes(dek)

	recipientName, err := u.envelope.DecryptField(dek, rec.RecipientNameEnc, shipIDStr+":recipient_name")
	if err != nil {
		return entities.CourierShipment{}, err
	}
	var recipientAddress, recipientPhone, notes string
	if rec.RecipientAddressEnc != "" {
		recipientAddress, err = u.envelope.DecryptField(dek, rec.RecipientAddressEnc, shipIDStr+":recipient_address")
		if err != nil {
			return entities.CourierShipment{}, err
		}
	}
	if rec.RecipientPhoneEnc != "" {
		recipientPhone, err = u.envelope.DecryptField(dek, rec.RecipientPhoneEnc, shipIDStr+":recipient_phone")
		if err != nil {
			return entities.CourierShipment{}, err
		}
	}
	if rec.NotesEnc != "" {
		notes, err = u.envelope.DecryptField(dek, rec.NotesEnc, shipIDStr+":notes")
		if err != nil {
			return entities.CourierShipment{}, err
		}
	}
	destination, err := u.envelope.DecryptField(dek, rec.DestinationEnc, shipIDStr+":destination")
	if err != nil {
		return entities.CourierShipment{}, err
	}
	var trackingNumber string
	if rec.TrackingNumberEnc != "" {
		trackingNumber, err = u.envelope.DecryptField(dek, rec.TrackingNumberEnc, shipIDStr+":tracking_number")
		if err != nil {
			return entities.CourierShipment{}, err
		}
	}

	packages := make([]entities.CourierShipmentPackage, 0, len(rec.Packages))
	for _, pkgRec := range rec.Packages {
		pkgPrefix := shipIDStr + ":package:" + pkgRec.ID.String()
		contentsSummary, err := u.envelope.DecryptField(dek, pkgRec.ContentsSummaryEnc, pkgPrefix+":contents_summary")
		if err != nil {
			return entities.CourierShipment{}, err
		}
		var subTrack string
		if pkgRec.SubTrackingNumberEnc != "" {
			subTrack, err = u.envelope.DecryptField(dek, pkgRec.SubTrackingNumberEnc, pkgPrefix+":sub_tracking_number")
			if err != nil {
				return entities.CourierShipment{}, err
			}
		}
		packages = append(packages, entities.CourierShipmentPackage{
			ID:                pkgRec.ID,
			ShipmentID:        pkgRec.ShipmentID,
			PackageNumber:     pkgRec.PackageNumber,
			PackageCode:       pkgRec.PackageCode,
			SubTrackingNumber: subTrack,
			ContentsSummary:   contentsSummary,
			Quantity:          pkgRec.Quantity,
			WeightGrams:       pkgRec.WeightGrams,
			DimensionsCm:      pkgRec.DimensionsCm,
			CurrentStatus:     pkgRec.CurrentStatus,
			CreatedAt:         pkgRec.CreatedAt,
			UpdatedAt:         pkgRec.UpdatedAt,
		})
	}

	receiptPhotos, err := u.decryptReceiptPhotos(dek, shipIDStr, rec.ReceiptPhotosEnc)
	if err != nil {
		return entities.CourierShipment{}, err
	}

	return entities.CourierShipment{
		ID:                  rec.ID,
		CourierID:           rec.CourierID,
		CourierCode:         rec.CourierCode,
		CourierName:         rec.CourierName,
		CourierProvider:     rec.CourierProvider,
		CourierExternalCode: rec.CourierExternalCode,
		TrackingAvailable:   trackingAvailable(rec),
		ServiceID:           rec.ServiceID,
		ServiceCode:         rec.ServiceCode,
		ServiceName:         rec.ServiceName,
		ServiceType:         rec.ServiceType,
		DeliveryMethod:      rec.DeliveryMethod,
		ShippingCost:        rec.ShippingCost,
		OrderNumber:         rec.OrderNumber,
		RecipientName:       recipientName,
		RecipientAddress:    recipientAddress,
		RecipientPhone:      recipientPhone,
		Destination:         destination,
		TrackingNumber:      trackingNumber,
		ReceiptPhotos:       receiptPhotos,
		Notes:               notes,
		CurrentStatus:       rec.CurrentStatus,
		CurrentStatusAt:     rec.CurrentStatusAt,
		ShippedAt:           rec.ShippedAt,
		Packages:            packages,
		CreatedAt:           rec.CreatedAt,
		UpdatedAt:           rec.UpdatedAt,
	}, nil
}

type receiptPhotoJSON struct {
	AssetID   string `json:"asset_id,omitempty"`
	FileName  string `json:"file_name"`
	MimeType  string `json:"mime_type"`
	URL       string `json:"url"`
	SizeBytes int64  `json:"size_bytes"`
}

func (u CourierUsecase) encryptReceiptPhotos(dek []byte, shipIDStr string, photos []entities.ShipmentReceiptPhoto) (string, error) {
	slice := make([]receiptPhotoJSON, 0, len(photos))
	for _, p := range photos {
		slice = append(slice, receiptPhotoJSON{
			AssetID:   p.AssetID,
			FileName:  p.FileName,
			MimeType:  p.MimeType,
			URL:       p.URL,
			SizeBytes: p.SizeBytes,
		})
	}
	raw, err := json.Marshal(slice)
	if err != nil {
		return "", fmt.Errorf("marshal receipt photos: %w", err)
	}
	return u.envelope.EncryptField(dek, string(raw), shipIDStr+":receipt_photos")
}

func (u CourierUsecase) decryptReceiptPhotos(dek []byte, shipIDStr, enc string) ([]entities.ShipmentReceiptPhoto, error) {
	if strings.TrimSpace(enc) == "" {
		return []entities.ShipmentReceiptPhoto{}, nil
	}
	raw, err := u.envelope.DecryptField(dek, enc, shipIDStr+":receipt_photos")
	if err != nil {
		return nil, err
	}
	var slice []receiptPhotoJSON
	if err := json.Unmarshal([]byte(raw), &slice); err != nil {
		return nil, fmt.Errorf("unmarshal receipt photos: %w", err)
	}
	out := make([]entities.ShipmentReceiptPhoto, 0, len(slice))
	for _, p := range slice {
		out = append(out, entities.ShipmentReceiptPhoto{
			AssetID:   p.AssetID,
			FileName:  p.FileName,
			MimeType:  p.MimeType,
			URL:       p.URL,
			SizeBytes: p.SizeBytes,
		})
	}
	return out, nil
}

func trackingAvailable(rec entities.CourierShipmentRecord) bool {
	if rec.DeliveryMethod != entities.DeliveryThirdPartyCourier || rec.TrackingNumberEnc == "" {
		return false
	}
	provider := rec.CourierProvider
	if rec.ServiceProvider != "" {
		provider = rec.ServiceProvider
	}
	ext := rec.CourierExternalCode
	if rec.ServiceExternalCode != "" {
		ext = rec.ServiceExternalCode
	}
	if strings.EqualFold(provider, "kalog") || strings.EqualFold(rec.CourierCode, "KLG") {
		return true
	}
	return provider == "biteship" && ext != ""
}
