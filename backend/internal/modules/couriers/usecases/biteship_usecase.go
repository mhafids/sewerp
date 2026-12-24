package usecases

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	infracrypto "github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/logging"
	"github.com/hikuga/sewerp/backend/internal/integration/biteship"
	"github.com/hikuga/sewerp/backend/internal/modules/couriers/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/couriers/model"
	currepo "github.com/hikuga/sewerp/backend/internal/modules/couriers/repositories"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

const (
	BiteshipQuoteTTL        = 30 * time.Minute
	BiteshipDefaultWeight   = 700
	BiteshipMinWeightGrams  = 1000
	BiteshipDefaultLengthCm = 30
	BiteshipDefaultWidthCm  = 25
	BiteshipDefaultHeightCm = 10
	BiteshipDisclaimer      = "Berat masih perkiraan. Kami pakai rata-rata seragam fullset 700 gram per pcs. Ongkir bisa berubah setelah ditimbang kurir."
)

type BiteshipUsecase struct {
	repo          currepo.CourierRepository
	envelope      infracrypto.EnvelopeCrypto
	blindIndexKey []byte
	client        *biteship.Client
	webhookKey    string
	webhookValue  string
	maxActive     int
}

func NewBiteshipUsecase(
	repo currepo.CourierRepository,
	envelope infracrypto.EnvelopeCrypto,
	blindIndexKey []byte,
	client *biteship.Client,
	webhookKey, webhookValue string,
	maxActive int,
) BiteshipUsecase {
	return BiteshipUsecase{
		repo: repo, envelope: envelope, blindIndexKey: blindIndexKey, client: client,
		webhookKey: strings.TrimSpace(webhookKey), webhookValue: webhookValue, maxActive: maxActive,
	}
}

func (u BiteshipUsecase) Status() model.BiteshipStatusResponse {
	if u.client == nil {
		return model.BiteshipStatusResponse{Configured: false, Mode: "unconfigured", WebhookReady: false, MaxActiveLocal: u.maxActive}
	}
	return model.BiteshipStatusResponse{
		Configured: u.client.Configured(), Mode: u.client.Mode(), BaseURL: u.client.BaseURL(),
		WebhookReady: strings.TrimSpace(u.webhookValue) != "", MaxActiveLocal: u.maxActive,
	}
}

func (u BiteshipUsecase) requireConfigured() error {
	if u.client == nil || !u.client.Configured() {
		return fmt.Errorf("%w: Biteship belum dikonfigurasi. Isi BITESHIP_API_KEY di env.", sharedentities.ErrValidation)
	}
	return nil
}

// ---- Origin settings ------------------------------------------------------

func (u BiteshipUsecase) GetSettings(ctx context.Context) (model.BiteshipOriginSettingsResponse, error) {
	rec, ok, err := u.repo.GetBiteshipSettingsRecord(ctx)
	if err != nil {
		return model.BiteshipOriginSettingsResponse{}, err
	}
	if !ok || rec.SettingsEnc == "" || rec.EncryptedDEK == "" {
		return model.BiteshipOriginSettingsResponse{}, nil
	}
	dek, err := u.envelope.UnwrapDEK(rec.EncryptedDEK, rec.KEKVersion, "1")
	if err != nil {
		return model.BiteshipOriginSettingsResponse{}, fmt.Errorf("unwrap biteship settings: %w", err)
	}
	defer infracrypto.ZeroBytes(dek)
	raw, err := u.envelope.DecryptField(dek, rec.SettingsEnc, "1:settings")
	if err != nil {
		return model.BiteshipOriginSettingsResponse{}, fmt.Errorf("decrypt biteship settings: %w", err)
	}
	var settings entities.BiteshipSettings
	if err := json.Unmarshal([]byte(raw), &settings); err != nil {
		return model.BiteshipOriginSettingsResponse{}, fmt.Errorf("decode biteship settings: %w", err)
	}
	t := rec.UpdatedAt
	return model.BiteshipOriginSettingsResponse{
		OriginContactName: settings.OriginContactName, OriginContactPhone: settings.OriginContactPhone,
		OriginContactEmail: settings.OriginContactEmail, OriginAddress: settings.OriginAddress,
		OriginNote: settings.OriginNote, OriginPostalCode: settings.OriginPostalCode,
		OriginAreaID: settings.OriginAreaID, OriginLatitude: settings.OriginLatitude,
		OriginLongitude: settings.OriginLongitude, UpdatedAt: &t,
	}, nil
}

func (u BiteshipUsecase) UpdateSettings(ctx context.Context, req model.BiteshipOriginSettingsRequest, actor *uuid.UUID) (model.BiteshipOriginSettingsResponse, error) {
	settings := entities.BiteshipSettings{
		OriginContactName: strings.TrimSpace(req.OriginContactName), OriginContactPhone: strings.TrimSpace(req.OriginContactPhone),
		OriginContactEmail: strings.TrimSpace(req.OriginContactEmail), OriginAddress: strings.TrimSpace(req.OriginAddress),
		OriginNote: strings.TrimSpace(req.OriginNote), OriginPostalCode: req.OriginPostalCode,
		OriginAreaID: strings.TrimSpace(req.OriginAreaID), OriginLatitude: req.OriginLatitude, OriginLongitude: req.OriginLongitude,
	}
	raw, err := json.Marshal(settings)
	if err != nil {
		return model.BiteshipOriginSettingsResponse{}, err
	}
	dek, err := u.envelope.GenerateDEK()
	if err != nil {
		return model.BiteshipOriginSettingsResponse{}, err
	}
	defer infracrypto.ZeroBytes(dek)
	wrapped, ver, err := u.envelope.WrapDEK(dek, "1")
	if err != nil {
		return model.BiteshipOriginSettingsResponse{}, err
	}
	enc, err := u.envelope.EncryptField(dek, string(raw), "1:settings")
	if err != nil {
		return model.BiteshipOriginSettingsResponse{}, err
	}
	now := time.Now().UTC()
	if err := u.repo.UpsertBiteshipSettingsRecord(ctx, entities.BiteshipSettingsRecord{
		SettingsEnc: enc, EncryptedDEK: wrapped, KEKVersion: ver, UpdatedByUserID: actor, UpdatedAt: now,
	}); err != nil {
		return model.BiteshipOriginSettingsResponse{}, err
	}
	return model.BiteshipOriginSettingsResponse{
		OriginContactName: settings.OriginContactName, OriginContactPhone: settings.OriginContactPhone,
		OriginContactEmail: settings.OriginContactEmail, OriginAddress: settings.OriginAddress,
		OriginNote: settings.OriginNote, OriginPostalCode: settings.OriginPostalCode,
		OriginAreaID: settings.OriginAreaID, OriginLatitude: settings.OriginLatitude,
		OriginLongitude: settings.OriginLongitude, UpdatedAt: &now,
	}, nil
}

func (u BiteshipUsecase) decryptedSettings(ctx context.Context) (entities.BiteshipSettings, error) {
	resp, err := u.GetSettings(ctx)
	if err != nil {
		return entities.BiteshipSettings{}, err
	}
	if strings.TrimSpace(resp.OriginAddress) == "" || resp.OriginPostalCode == 0 || strings.TrimSpace(resp.OriginContactName) == "" || strings.TrimSpace(resp.OriginContactPhone) == "" {
		return entities.BiteshipSettings{}, fmt.Errorf("%w: alamat asal Biteship belum diatur", sharedentities.ErrValidation)
	}
	return entities.BiteshipSettings{
		OriginContactName: resp.OriginContactName, OriginContactPhone: resp.OriginContactPhone,
		OriginContactEmail: resp.OriginContactEmail, OriginAddress: resp.OriginAddress,
		OriginNote: resp.OriginNote, OriginPostalCode: resp.OriginPostalCode,
		OriginAreaID: resp.OriginAreaID, OriginLatitude: resp.OriginLatitude, OriginLongitude: resp.OriginLongitude,
	}, nil
}

// ---- Areas & courier catalog ---------------------------------------------

func (u BiteshipUsecase) SearchAreas(ctx context.Context, input string) ([]model.BiteshipAreaResponse, error) {
	if err := u.requireConfigured(); err != nil {
		return nil, err
	}
	input = strings.TrimSpace(input)
	if len(input) < 2 {
		return []model.BiteshipAreaResponse{}, nil
	}
	areas, err := u.client.SearchAreas(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("%w: gagal mencari area Biteship: %v", sharedentities.ErrValidation, err)
	}
	out := make([]model.BiteshipAreaResponse, 0, len(areas))
	for _, a := range areas {
		out = append(out, model.BiteshipAreaResponse{ID: a.ID, Name: a.Name, PostalCode: a.PostalCode})
	}
	return out, nil
}

func (u BiteshipUsecase) SyncCouriers(ctx context.Context) (map[string]any, error) {
	if err := u.requireConfigured(); err != nil {
		return nil, err
	}
	list, err := u.client.GetCouriers(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: gagal ambil daftar kurir Biteship: %v", sharedentities.ErrValidation, err)
	}
	now := time.Now().UTC()
	synced := 0
	couriersSeen := map[string]struct{}{}
	for _, c := range list {
		extCourier := strings.ToLower(strings.TrimSpace(c.CourierCode))
		if extCourier == "" {
			continue
		}
		courierName := strings.TrimSpace(c.CourierName)
		if courierName == "" {
			courierName = strings.ToUpper(extCourier)
		}
		if len(courierName) > 120 {
			courierName = courierName[:120]
		}
		courierType := mapBiteshipCourierType(c.ServiceType, c.ShipmentDurationUnit)
		courierRec, err := u.repo.UpsertBiteshipCourier(ctx, extCourier, courierName, courierType)
		if err != nil {
			return nil, err
		}
		couriersSeen[extCourier] = struct{}{}

		code := buildBiteshipServiceCode(c.CourierServiceCode, "")
		if len(code) > 24 {
			code = code[:24]
		}
		name := strings.TrimSpace(c.CourierServiceName)
		if name == "" {
			name = strings.TrimSpace(c.CourierName) + " " + strings.TrimSpace(c.CourierServiceCode)
		}
		if len(name) > 120 {
			name = name[:120]
		}
		minD, maxD := biteship.ParseDurationDays(c.ShipmentDurationRange, c.ShipmentDurationUnit)
		desc := strings.TrimSpace(c.Description)
		if len(desc) > 500 {
			desc = desc[:500]
		}
		sla := strings.TrimSpace(c.ShipmentDurationRange)
		if sla != "" && strings.EqualFold(c.ShipmentDurationUnit, "days") {
			sla += " hari"
		} else if sla != "" && strings.EqualFold(c.ShipmentDurationUnit, "hours") {
			sla += " jam"
		}
		_, err = u.repo.UpsertBiteshipService(ctx, entities.CourierServiceRecord{
			CourierID: courierRec.ID, Code: code, Name: name,
			ServiceType: mapBiteshipServiceType(c.ServiceType, c.ShipmentDurationUnit),
			SLAMinDays:  minD, SLAMaxDays: maxD, SLALabel: sla, Description: desc,
			IntegrationProvider: "biteship", ExternalCourierCode: extCourier,
			ExternalServiceCode: strings.ToLower(c.CourierServiceCode), ExternalStatus: "unknown",
			UpdatedAt: now,
		})
		if err != nil {
			return nil, err
		}
		synced++
	}
	return map[string]any{"synced": synced, "couriers": len(couriersSeen), "synced_at": now}, nil
}

func mapBiteshipCourierType(serviceType, durationUnit string) entities.CourierType {
	switch strings.ToLower(strings.TrimSpace(serviceType)) {
	case "same_day", "instant":
		return entities.CourierTypeInstant
	case "cargo", "freight", "trucking":
		return entities.CourierTypeCargo
	default:
		if strings.EqualFold(durationUnit, "hours") {
			return entities.CourierTypeInstant
		}
		return entities.CourierTypeRegular
	}
}

func buildBiteshipServiceCode(courierCode, serviceCode string) string {
	raw := strings.ToUpper(strings.TrimSpace(courierCode) + "_" + strings.TrimSpace(serviceCode))
	var b strings.Builder
	lastUnderscore := false
	for _, r := range raw {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' {
			b.WriteRune(r)
			lastUnderscore = false
		} else if !lastUnderscore {
			b.WriteByte('_')
			lastUnderscore = true
		}
	}
	out := strings.Trim(b.String(), "_")
	if len(out) < 2 {
		out = "BTS_" + out
	}
	return out
}

func mapBiteshipServiceType(serviceType, durationUnit string) entities.CourierServiceType {
	switch strings.ToLower(strings.TrimSpace(serviceType)) {
	case "same_day", "instant":
		return entities.ServiceTypeSameDay
	case "next_day", "overnight":
		return entities.ServiceTypeNextDay
	case "economy":
		return entities.ServiceTypeEconomy
	case "cargo", "freight", "trucking":
		return entities.ServiceTypeCargo
	case "regular", "standard":
		return entities.ServiceTypeRegular
	default:
		if strings.EqualFold(durationUnit, "hours") {
			return entities.ServiceTypeInstant
		}
		return entities.ServiceTypeRegular
	}
}

func (u BiteshipUsecase) SetServiceExternalStatus(ctx context.Context, courierID, serviceID uuid.UUID, status string) (entities.CourierService, error) {
	if status != "unknown" && status != "active" && status != "inactive" {
		return entities.CourierService{}, fmt.Errorf("%w: status Biteship tidak valid", sharedentities.ErrValidation)
	}
	courierRec, err := u.repo.FindByID(ctx, courierID)
	if err != nil {
		return entities.CourierService{}, err
	}
	if !strings.EqualFold(courierRec.Provider, "biteship") {
		return entities.CourierService{}, fmt.Errorf("%w: hanya layanan dari provider Biteship yang bisa diubah status Biteship-nya", sharedentities.ErrValidation)
	}
	rec, err := u.repo.SetBiteshipServiceExternalStatus(ctx, courierID, serviceID, status)
	if err != nil {
		return entities.CourierService{}, err
	}
	mapped := mapServiceRecordsToEntities([]entities.CourierServiceRecord{rec})
	return mapped[0], nil
}

// ---- Quotes ---------------------------------------------------------------

type quoteSnapshot struct {
	Input        model.BiteshipRateRequest          `json:"input"`
	WeightGrams  int                                `json:"weight_grams"`
	WeightSource string                             `json:"weight_source"`
	LengthCm     int                                `json:"length_cm"`
	WidthCm      int                                `json:"width_cm"`
	HeightCm     int                                `json:"height_cm"`
	Items        []biteship.OrderItem               `json:"items"`
	Pricing      []model.BiteshipRateOptionResponse `json:"pricing"`
	Request      biteship.RateRequest               `json:"request"`
}

func (u BiteshipUsecase) GetRateQuote(ctx context.Context, req model.BiteshipRateRequest, actor *uuid.UUID) (model.BiteshipRateQuoteResponse, error) {
	if err := u.requireConfigured(); err != nil {
		return model.BiteshipRateQuoteResponse{}, err
	}
	settings, err := u.decryptedSettings(ctx)
	if err != nil {
		return model.BiteshipRateQuoteResponse{}, err
	}
	services, err := u.repo.ListRoutableBiteshipServices(ctx)
	if err != nil {
		return model.BiteshipRateQuoteResponse{}, err
	}
	if len(services) == 0 {
		return model.BiteshipRateQuoteResponse{}, fmt.Errorf("%w: belum ada kurir Biteship yang aktif di SewERP dan aktif di Biteship", sharedentities.ErrValidation)
	}
	serviceFilter := map[uuid.UUID]struct{}{}
	for _, raw := range req.ServiceIDs {
		if id, err := uuid.Parse(raw); err == nil {
			serviceFilter[id] = struct{}{}
		}
	}
	selected := make([]entities.CourierServiceRecord, 0, len(services))
	codeSet := map[string]struct{}{}
	serviceByKey := map[string]entities.CourierServiceRecord{}
	for _, s := range services {
		if len(serviceFilter) > 0 {
			if _, ok := serviceFilter[s.ID]; !ok {
				continue
			}
		}
		key := strings.ToLower(s.ExternalCourierCode + ":" + s.ExternalServiceCode)
		if _, ok := serviceByKey[key]; !ok {
			serviceByKey[key] = s
			selected = append(selected, s)
		}
		if _, ok := codeSet[strings.ToLower(s.ExternalCourierCode)]; !ok {
			codeSet[strings.ToLower(s.ExternalCourierCode)] = struct{}{}
		}
	}
	if len(selected) == 0 {
		return model.BiteshipRateQuoteResponse{}, fmt.Errorf("%w: tidak ada layanan Biteship aktif yang dipilih", sharedentities.ErrValidation)
	}
	courierCodes := make([]string, 0, len(codeSet))
	for code := range codeSet {
		courierCodes = append(courierCodes, code)
	}
	// deterministic order
	for i := 0; i < len(courierCodes); i++ {
		for j := i + 1; j < len(courierCodes); j++ {
			if courierCodes[j] < courierCodes[i] {
				courierCodes[i], courierCodes[j] = courierCodes[j], courierCodes[i]
			}
		}
	}

	totalQty := 0
	var totalValue int64
	for _, it := range req.Items {
		totalQty += it.Quantity
		totalValue += it.Value * int64(it.Quantity)
	}
	if totalQty < 1 {
		totalQty = 1
	}
	estimatedWeight := totalQty * BiteshipDefaultWeight
	if estimatedWeight < BiteshipMinWeightGrams {
		estimatedWeight = BiteshipMinWeightGrams
	}
	weight := estimatedWeight
	weightSource := "estimated"
	if req.WeightGrams != nil && *req.WeightGrams > 0 {
		weight = *req.WeightGrams
		if weight < BiteshipMinWeightGrams {
			weight = BiteshipMinWeightGrams
		}
		weightSource = "actual"
	}
	length, width, height := BiteshipDefaultLengthCm, BiteshipDefaultWidthCm, BiteshipDefaultHeightCm
	if req.LengthCm != nil && *req.LengthCm > 0 {
		length = *req.LengthCm
	}
	if req.WidthCm != nil && *req.WidthCm > 0 {
		width = *req.WidthCm
	}
	if req.HeightCm != nil && *req.HeightCm > 0 {
		height = *req.HeightCm
	}

	rateReq := biteship.RateRequest{
		Couriers: strings.Join(courierCodes, ","),
		Items: []biteship.Item{{
			Name: "Paket pesanan", Description: "Estimasi berat seragam fullset", Value: totalValue,
			Length: length, Width: width, Height: height, Weight: weight, Quantity: 1,
		}},
	}
	if settings.OriginAreaID != "" {
		rateReq.OriginAreaID = settings.OriginAreaID
	} else {
		rateReq.OriginPostalCode = settings.OriginPostalCode
	}
	if strings.TrimSpace(req.DestinationAreaID) != "" {
		rateReq.DestinationAreaID = req.DestinationAreaID
	} else {
		rateReq.DestinationPostalCode = req.DestinationPostalCode
	}
	if req.DestinationLatitude != nil && req.DestinationLongitude != nil {
		rateReq.DestinationLatitude = req.DestinationLatitude
		rateReq.DestinationLongitude = req.DestinationLongitude
	}
	if settings.OriginLatitude != nil && settings.OriginLongitude != nil {
		rateReq.OriginLatitude = settings.OriginLatitude
		rateReq.OriginLongitude = settings.OriginLongitude
	}

	resp, err := u.client.GetRates(ctx, rateReq)
	if err != nil {
		if len(courierCodes) == 1 && (biteship.IsCode(err, 40001070) || biteship.IsCode(err, 40002070)) {
			_ = u.repo.SetBiteshipCompanyExternalStatus(ctx, courierCodes[0], "inactive")
		}
		var ae *biteship.APIError
		if errors.As(err, &ae) && (ae.Code == 40001070 || ae.Code == 40002070) {
			return model.BiteshipRateQuoteResponse{}, fmt.Errorf("%w: kurir belum aktif di Biteship. Aktifkan di dashboard Biteship atau matikan di sini.", sharedentities.ErrValidation)
		}
		return model.BiteshipRateQuoteResponse{}, fmt.Errorf("%w: cek ongkir Biteship gagal: %v", sharedentities.ErrValidation, err)
	}

	// Mark companies that returned pricing as active.
	for _, p := range resp.Pricing {
		_ = u.repo.SetBiteshipCompanyExternalStatus(ctx, strings.ToLower(p.CourierCode), "active")
	}

	options := make([]model.BiteshipRateOptionResponse, 0, len(resp.Pricing))
	for _, p := range resp.Pricing {
		key := strings.ToLower(strings.TrimSpace(p.CourierCode) + ":" + strings.TrimSpace(p.CourierServiceCode))
		svc, ok := serviceByKey[key]
		if !ok {
			continue
		}
		options = append(options, model.BiteshipRateOptionResponse{
			CourierID: svc.CourierID.String(), ServiceID: svc.ID.String(),
			CourierCode: strings.ToLower(p.CourierCode), ServiceCode: strings.ToLower(p.CourierServiceCode),
			CourierName: p.CourierName, ServiceName: p.CourierServiceName, Description: p.Description,
			Duration: p.Duration, Price: p.Price, ShippingFee: p.ShippingFee, ServiceType: p.ServiceType,
			AvailableForInsurance: p.AvailableForInsurance, AvailableForCashOnDelivery: p.AvailableForCashOnDelivery,
			AvailableCollectionMethod: p.AvailableCollectionMethod,
		})
	}
	if len(options) == 0 {
		// Return all pricing when master service mapping is not exact but company is allowed.
		for _, p := range resp.Pricing {
			key := strings.ToLower(strings.TrimSpace(p.CourierCode) + ":" + strings.TrimSpace(p.CourierServiceCode))
			svc := selected[0]
			if s, ok := serviceByKey[key]; ok {
				svc = s
			}
			options = append(options, model.BiteshipRateOptionResponse{
				CourierID: svc.CourierID.String(), ServiceID: svc.ID.String(),
				CourierCode: strings.ToLower(p.CourierCode), ServiceCode: strings.ToLower(p.CourierServiceCode),
				CourierName: p.CourierName, ServiceName: p.CourierServiceName, Description: p.Description,
				Duration: p.Duration, Price: p.Price, ShippingFee: p.ShippingFee, ServiceType: p.ServiceType,
				AvailableForInsurance: p.AvailableForInsurance, AvailableForCashOnDelivery: p.AvailableForCashOnDelivery,
				AvailableCollectionMethod: p.AvailableCollectionMethod,
			})
		}
	}

	quoteID, err := sharedentities.NewUUIDv7()
	if err != nil {
		return model.BiteshipRateQuoteResponse{}, err
	}
	for i := range options {
		options[i].QuoteID = quoteID.String()
	}
	now := time.Now().UTC()
	expiresAt := now.Add(BiteshipQuoteTTL)

	orderItems := []biteship.OrderItem{{
		Name: "Paket pesanan", Description: "Seragam fullset", Value: totalValue, Quantity: 1,
		Weight: weight, Length: length, Width: width, Height: height,
	}}
	responseRaw, _ := json.Marshal(resp)
	snapshot := quoteSnapshot{
		Input: req, WeightGrams: weight, WeightSource: weightSource,
		LengthCm: length, WidthCm: width, HeightCm: height,
		Items: orderItems, Pricing: options, Request: rateReq,
	}
	requestRaw, _ := json.Marshal(snapshot)
	pricingRaw, _ := json.Marshal(options)

	dek, err := u.envelope.GenerateDEK()
	if err != nil {
		return model.BiteshipRateQuoteResponse{}, err
	}
	defer infracrypto.ZeroBytes(dek)
	wrapped, ver, err := u.envelope.WrapDEK(dek, quoteID.String())
	if err != nil {
		return model.BiteshipRateQuoteResponse{}, err
	}
	reqEnc, err := u.envelope.EncryptField(dek, string(requestRaw), quoteID.String()+":request")
	if err != nil {
		return model.BiteshipRateQuoteResponse{}, err
	}
	respEnc, err := u.envelope.EncryptField(dek, string(responseRaw), quoteID.String()+":response")
	if err != nil {
		return model.BiteshipRateQuoteResponse{}, err
	}
	pricingEnc, err := u.envelope.EncryptField(dek, string(pricingRaw), quoteID.String()+":pricing")
	if err != nil {
		return model.BiteshipRateQuoteResponse{}, err
	}
	var orderID *uuid.UUID
	if strings.TrimSpace(req.OrderID) != "" {
		if parsed, err := uuid.Parse(req.OrderID); err == nil {
			orderID = &parsed
		}
	}
	if err := u.repo.CreateBiteshipQuote(ctx, entities.BiteshipQuoteRecord{
		ID: quoteID, OrderID: orderID, RequestEnc: reqEnc, ResponseEnc: respEnc, PricingEnc: pricingEnc,
		ExpiresAt: expiresAt, CreatedByUserID: actor, EncryptedDEK: wrapped, KEKVersion: ver, CreatedAt: now,
	}); err != nil {
		return model.BiteshipRateQuoteResponse{}, err
	}

	return model.BiteshipRateQuoteResponse{
		QuoteID: quoteID.String(), ExpiresAt: expiresAt, EstimatedWeightGrams: estimatedWeight,
		WeightSource: weightSource, LengthCm: length, WidthCm: width, HeightCm: height,
		Disclaimer: BiteshipDisclaimer, Pricing: options,
	}, nil
}

// ---- Orders ---------------------------------------------------------------

func (u BiteshipUsecase) CreateOrderFromQuote(ctx context.Context, req model.BiteshipCreateOrderRequest, actor *uuid.UUID) (model.BiteshipCreateOrderResponse, error) {
	if err := u.requireConfigured(); err != nil {
		return model.BiteshipCreateOrderResponse{}, err
	}
	quoteID, err := uuid.Parse(req.QuoteID)
	if err != nil {
		return model.BiteshipCreateOrderResponse{}, fmt.Errorf("%w: quote_id tidak valid", sharedentities.ErrValidation)
	}
	quote, err := u.repo.FindBiteshipQuoteByID(ctx, quoteID)
	if err != nil {
		return model.BiteshipCreateOrderResponse{}, err
	}
	if !quote.ExpiresAt.After(time.Now().UTC()) {
		return model.BiteshipCreateOrderResponse{}, fmt.Errorf("%w: quote ongkir sudah kedaluwarsa. Silakan cek ongkir ulang.", sharedentities.ErrValidation)
	}
	dek, err := u.envelope.UnwrapDEK(quote.EncryptedDEK, quote.KEKVersion, quoteID.String())
	if err != nil {
		return model.BiteshipCreateOrderResponse{}, fmt.Errorf("unwrap biteship quote: %w", err)
	}
	defer infracrypto.ZeroBytes(dek)
	reqRaw, err := u.envelope.DecryptField(dek, quote.RequestEnc, quoteID.String()+":request")
	if err != nil {
		return model.BiteshipCreateOrderResponse{}, err
	}
	var snapshot quoteSnapshot
	if err := json.Unmarshal([]byte(reqRaw), &snapshot); err != nil {
		return model.BiteshipCreateOrderResponse{}, err
	}
	selected, ok := findPricingOption(snapshot.Pricing, req.CourierCode, req.ServiceCode)
	if !ok {
		return model.BiteshipCreateOrderResponse{}, fmt.Errorf("%w: layanan kurir tidak ada di quote ongkir", sharedentities.ErrValidation)
	}
	settings, err := u.decryptedSettings(ctx)
	if err != nil {
		return model.BiteshipCreateOrderResponse{}, err
	}
	var orderID *uuid.UUID
	if strings.TrimSpace(req.OrderID) != "" {
		if parsed, err := uuid.Parse(req.OrderID); err == nil {
			orderID = &parsed
			if _, err := u.repo.FindBiteshipOrderByOrderID(ctx, parsed); err == nil {
				return model.BiteshipCreateOrderResponse{}, fmt.Errorf("%w: pesanan ini sudah punya pengiriman Biteship", sharedentities.ErrValidation)
			}
		}
	}
	referenceID := quoteID.String()
	if orderID != nil {
		referenceID = orderID.String()
	}
	deliveryType := req.DeliveryType
	if deliveryType == "" {
		deliveryType = "now"
	}
	createReq := biteship.CreateOrderRequest{
		ShipperContactName: settings.OriginContactName, ShipperContactPhone: settings.OriginContactPhone,
		ShipperContactEmail: settings.OriginContactEmail,
		OriginContactName:   settings.OriginContactName, OriginContactPhone: settings.OriginContactPhone,
		OriginContactEmail: settings.OriginContactEmail, OriginAddress: settings.OriginAddress,
		OriginNote: settings.OriginNote, OriginPostalCode: settings.OriginPostalCode,
		OriginAreaID:           settings.OriginAreaID,
		DestinationContactName: req.DestinationContactName, DestinationContactPhone: req.DestinationContactPhone,
		DestinationContactEmail: req.DestinationContactEmail, DestinationAddress: req.DestinationAddress,
		DestinationNote: req.DestinationNote, DestinationPostalCode: req.DestinationPostalCode,
		DestinationAreaID: req.DestinationAreaID,
		CourierCompany:    strings.ToLower(selected.CourierCode), CourierType: strings.ToLower(selected.ServiceCode),
		DeliveryType: deliveryType, DeliveryDate: req.DeliveryDate, DeliveryTime: req.DeliveryTime,
		OrderNote: req.OrderNote, ReferenceID: referenceID, Items: snapshot.Items,
		CourierInsurance: req.CourierInsurance,
	}
	if settings.OriginLatitude != nil && settings.OriginLongitude != nil {
		createReq.OriginCoordinate = &biteship.Coordinate{Latitude: *settings.OriginLatitude, Longitude: *settings.OriginLongitude}
	}
	if req.DestinationLatitude != nil && req.DestinationLongitude != nil {
		createReq.DestinationCoordinate = &biteship.Coordinate{Latitude: *req.DestinationLatitude, Longitude: *req.DestinationLongitude}
	}
	resp, err := u.client.CreateOrder(ctx, createReq)
	if err != nil {
		return model.BiteshipCreateOrderResponse{}, fmt.Errorf("%w: buat pengiriman Biteship gagal: %v", sharedentities.ErrValidation, err)
	}
	now := time.Now().UTC()
	recordID, err := sharedentities.NewUUIDv7()
	if err != nil {
		return model.BiteshipCreateOrderResponse{}, err
	}
	record, err := u.buildBiteshipOrderRecord(recordID, orderID, nil, referenceID, now)
	if err != nil {
		return model.BiteshipCreateOrderResponse{}, err
	}
	payloadRaw, _ := json.Marshal(resp)
	if err := u.encryptBiteshipOrderFields(&record, resp.ID, resp.Courier.TrackingID, resp.Courier.WaybillID, resp.Status, string(payloadRaw)); err != nil {
		return model.BiteshipCreateOrderResponse{}, err
	}
	if err := u.repo.CreateBiteshipOrder(ctx, record); err != nil {
		return model.BiteshipCreateOrderResponse{}, err
	}
	_ = u.repo.SetBiteshipCompanyExternalStatus(ctx, selected.CourierCode, "active")
	return model.BiteshipCreateOrderResponse{
		ID: recordID.String(), BiteshipOrderID: resp.ID, TrackingID: resp.Courier.TrackingID,
		WaybillID: resp.Courier.WaybillID, Status: resp.Status, Price: resp.Price,
		CourierCode: selected.CourierCode, ServiceCode: selected.ServiceCode, ReferenceID: referenceID,
	}, nil
}

func (u BiteshipUsecase) ValidateQuoteSelection(ctx context.Context, quoteID uuid.UUID, courierCode, serviceCode string) (model.BiteshipRateOptionResponse, error) {
	quote, err := u.repo.FindBiteshipQuoteByID(ctx, quoteID)
	if err != nil {
		return model.BiteshipRateOptionResponse{}, err
	}
	if !quote.ExpiresAt.After(time.Now().UTC()) {
		return model.BiteshipRateOptionResponse{}, fmt.Errorf("%w: quote ongkir sudah kedaluwarsa. Silakan cek ongkir ulang.", sharedentities.ErrValidation)
	}
	dek, err := u.envelope.UnwrapDEK(quote.EncryptedDEK, quote.KEKVersion, quoteID.String())
	if err != nil {
		return model.BiteshipRateOptionResponse{}, err
	}
	defer infracrypto.ZeroBytes(dek)
	raw, err := u.envelope.DecryptField(dek, quote.PricingEnc, quoteID.String()+":pricing")
	if err != nil {
		return model.BiteshipRateOptionResponse{}, err
	}
	var options []model.BiteshipRateOptionResponse
	if err := json.Unmarshal([]byte(raw), &options); err != nil {
		return model.BiteshipRateOptionResponse{}, err
	}
	opt, ok := findPricingOption(options, courierCode, serviceCode)
	if !ok {
		return model.BiteshipRateOptionResponse{}, fmt.Errorf("%w: layanan kurir tidak ada di quote ongkir", sharedentities.ErrValidation)
	}
	return opt, nil
}

func findPricingOption(options []model.BiteshipRateOptionResponse, courierCode, serviceCode string) (model.BiteshipRateOptionResponse, bool) {
	for _, o := range options {
		if strings.EqualFold(o.CourierCode, courierCode) && strings.EqualFold(o.ServiceCode, serviceCode) {
			return o, true
		}
	}
	return model.BiteshipRateOptionResponse{}, false
}

func (u BiteshipUsecase) buildBiteshipOrderRecord(id uuid.UUID, orderID, shipmentID *uuid.UUID, referenceID string, now time.Time) (entities.BiteshipOrderRecord, error) {
	dek, err := u.envelope.GenerateDEK()
	if err != nil {
		return entities.BiteshipOrderRecord{}, err
	}
	defer infracrypto.ZeroBytes(dek)
	wrapped, ver, err := u.envelope.WrapDEK(dek, id.String())
	if err != nil {
		return entities.BiteshipOrderRecord{}, err
	}
	rec := entities.BiteshipOrderRecord{
		ID: id, OrderID: orderID, ShipmentID: shipmentID, ReferenceID: referenceID,
		EncryptedDEK: wrapped, KEKVersion: ver, CreatedAt: now, UpdatedAt: now,
	}
	// Keep DEK inside ciphertext fields context only via helper below; stored fields are populated by encryptBiteshipOrderFields.
	return rec, nil
}

func (u BiteshipUsecase) encryptBiteshipOrderFields(rec *entities.BiteshipOrderRecord, biteshipOrderID, trackingID, waybillID, status, payload string) error {
	dek, err := u.envelope.UnwrapDEK(rec.EncryptedDEK, rec.KEKVersion, rec.ID.String())
	if err != nil {
		return fmt.Errorf("unwrap biteship order dek: %w", err)
	}
	defer infracrypto.ZeroBytes(dek)
	encField := func(plain, suffix string) (string, error) {
		if plain == "" {
			return "", nil
		}
		return u.envelope.EncryptField(dek, plain, rec.ID.String()+":"+suffix)
	}
	if rec.BiteshipOrderIDEnc, err = encField(biteshipOrderID, "biteship_order_id"); err != nil {
		return err
	}
	if rec.TrackingIDEnc, err = encField(trackingID, "tracking_id"); err != nil {
		return err
	}
	if rec.WaybillIDEnc, err = encField(waybillID, "waybill_id"); err != nil {
		return err
	}
	if rec.StatusEnc, err = encField(status, "status"); err != nil {
		return err
	}
	if rec.PayloadEnc, err = encField(payload, "payload"); err != nil {
		return err
	}
	rec.BiteshipOrderIDBlind = blindBiteshipID(u.blindIndexKey, biteshipOrderID)
	rec.TrackingIDBlind = blindBiteshipID(u.blindIndexKey, trackingID)
	rec.WaybillIDBlind = blindBiteshipID(u.blindIndexKey, waybillID)
	return nil
}

func blindBiteshipID(key []byte, value string) string {
	value = strings.ToUpper(strings.TrimSpace(value))
	if value == "" || len(key) == 0 {
		return ""
	}
	return infracrypto.ComputeBlindIndex(key, value)
}

func (u BiteshipUsecase) decryptOrderStrings(rec entities.BiteshipOrderRecord) (biteshipOrderID, trackingID, waybillID, status, payload string, err error) {
	dek, err := u.envelope.UnwrapDEK(rec.EncryptedDEK, rec.KEKVersion, rec.ID.String())
	if err != nil {
		return "", "", "", "", "", err
	}
	defer infracrypto.ZeroBytes(dek)
	dec := func(enc, suffix string) (string, error) {
		if enc == "" {
			return "", nil
		}
		return u.envelope.DecryptField(dek, enc, rec.ID.String()+":"+suffix)
	}
	if biteshipOrderID, err = dec(rec.BiteshipOrderIDEnc, "biteship_order_id"); err != nil {
		return
	}
	if trackingID, err = dec(rec.TrackingIDEnc, "tracking_id"); err != nil {
		return
	}
	if waybillID, err = dec(rec.WaybillIDEnc, "waybill_id"); err != nil {
		return
	}
	if status, err = dec(rec.StatusEnc, "status"); err != nil {
		return
	}
	if payload, err = dec(rec.PayloadEnc, "payload"); err != nil {
		return
	}
	return
}

// LinkOrderToShipment connects a Biteship order created from an order draft to the
// fulfilment shipment row so webhooks and tracking refresh can update it.
func (u BiteshipUsecase) LinkOrderToShipment(ctx context.Context, orderID, shipmentID uuid.UUID, trackingNumber string) error {
	rec, err := u.repo.FindBiteshipOrderByOrderID(ctx, orderID)
	if err != nil {
		if errors.Is(err, sharedentities.ErrNotFound) {
			return nil
		}
		return err
	}
	rec.ShipmentID = &shipmentID
	rec.UpdatedAt = time.Now().UTC()
	if strings.TrimSpace(trackingNumber) != "" {
		if err := u.replaceWaybillEncrypted(&rec, strings.TrimSpace(trackingNumber)); err != nil {
			return err
		}
	}
	return u.repo.UpdateBiteshipOrder(ctx, rec)
}

func (u BiteshipUsecase) CancelOrder(ctx context.Context, orderRecordID uuid.UUID, reasonCode, reason string, actor *uuid.UUID) (map[string]any, error) {
	if err := u.requireConfigured(); err != nil {
		return nil, err
	}
	rec, err := u.repo.FindBiteshipOrderByID(ctx, orderRecordID)
	if err != nil {
		return nil, err
	}
	biteshipID, _, _, _, _, err := u.decryptOrderStrings(rec)
	if err != nil {
		return nil, err
	}
	resp, err := u.client.CancelOrder(ctx, biteshipID, reasonCode, reason)
	if err != nil {
		return nil, fmt.Errorf("%w: batalkan order Biteship gagal: %v", sharedentities.ErrValidation, err)
	}
	now := time.Now().UTC()
	rec.CancelledAt = &now
	rec.UpdatedAt = now
	if err := u.updateOrderStatusEncrypted(&rec, resp.Status); err != nil {
		return nil, err
	}
	if err := u.repo.UpdateBiteshipOrder(ctx, rec); err != nil {
		return nil, err
	}
	return map[string]any{"status": resp.Status, "cancelled_at": now}, nil
}

func (u BiteshipUsecase) updateOrderStatusEncrypted(rec *entities.BiteshipOrderRecord, status string) error {
	dek, err := u.envelope.UnwrapDEK(rec.EncryptedDEK, rec.KEKVersion, rec.ID.String())
	if err != nil {
		return err
	}
	defer infracrypto.ZeroBytes(dek)
	if status != "" {
		enc, err := u.envelope.EncryptField(dek, status, rec.ID.String()+":status")
		if err != nil {
			return err
		}
		rec.StatusEnc = enc
	}
	return nil
}

// ---- Tracking & webhook ---------------------------------------------------

func (u BiteshipUsecase) RefreshTrackingByShipment(ctx context.Context, shipmentID uuid.UUID) (model.BiteshipTrackingResponse, error) {
	if err := u.requireConfigured(); err != nil {
		return model.BiteshipTrackingResponse{}, err
	}
	now := time.Now().UTC()
	if rec, err := u.repo.FindBiteshipOrderByShipmentID(ctx, shipmentID); err == nil {
		_, trackingID, waybillID, _, _, decErr := u.decryptOrderStrings(rec)
		if decErr != nil {
			return model.BiteshipTrackingResponse{}, decErr
		}
		if strings.TrimSpace(trackingID) != "" {
			track, err := u.client.GetTracking(ctx, trackingID)
			if err != nil {
				return model.BiteshipTrackingResponse{}, fmt.Errorf("%w: cek resi Biteship gagal: %v", sharedentities.ErrValidation, err)
			}
			trackRaw, _ := json.Marshal(track)
			if err := u.updateTrackingPayload(&rec, string(trackRaw), track.Status, now); err != nil {
				return model.BiteshipTrackingResponse{}, err
			}
			rec.TrackingUpdatedAt = &now
			rec.UpdatedAt = now
			if err := u.repo.UpdateBiteshipOrder(ctx, rec); err != nil {
				return model.BiteshipTrackingResponse{}, err
			}
			_ = u.syncShipmentStatus(ctx, shipmentID, track.Status)
			_ = u.saveTrackingLogs(ctx, shipmentID, "biteship_order", track.History, track.Status, now)
			return buildTrackingResponse(track, firstNonEmpty(track.WaybillID, waybillID), trackingID, now), nil
		}
	} else if !errors.Is(err, sharedentities.ErrNotFound) {
		return model.BiteshipTrackingResponse{}, err
	}

	// Manual shipment fallback: use public tracking with waybill + courier code.
	shipRec, err := u.repo.FindShipmentByID(ctx, shipmentID)
	if err != nil {
		return model.BiteshipTrackingResponse{}, err
	}
	waybill, err := u.decryptShipmentTrackingNumber(shipRec)
	if err != nil {
		return model.BiteshipTrackingResponse{}, err
	}
	provider := shipRec.CourierProvider
	if shipRec.ServiceProvider != "" {
		provider = shipRec.ServiceProvider
	}
	extCode := shipRec.CourierExternalCode
	if shipRec.ServiceExternalCode != "" {
		extCode = shipRec.ServiceExternalCode
	}
	if strings.TrimSpace(waybill) == "" || provider != "biteship" || strings.TrimSpace(extCode) == "" {
		return model.BiteshipTrackingResponse{}, fmt.Errorf("%w: Kurir ini belum mendukung cek resi via Biteship.", sharedentities.ErrValidation)
	}
	track, err := u.client.GetPublicTracking(ctx, waybill, extCode)
	if err != nil {
		var ae *biteship.APIError
		if errors.As(err, &ae) && ae.Code == 40003002 {
			return model.BiteshipTrackingResponse{}, fmt.Errorf("%w: cek resi untuk kurir ini sedang tidak tersedia.", sharedentities.ErrValidation)
		}
		return model.BiteshipTrackingResponse{}, fmt.Errorf("%w: cek resi Biteship gagal: %v", sharedentities.ErrValidation, err)
	}
	_ = u.syncShipmentStatus(ctx, shipmentID, track.Status)
	_ = u.saveTrackingLogs(ctx, shipmentID, "biteship_public", track.History, track.Status, now)
	return buildTrackingResponse(track, firstNonEmpty(track.WaybillID, waybill), "", now), nil
}

func buildTrackingResponse(track biteship.TrackingResponse, waybill, trackingID string, now time.Time) model.BiteshipTrackingResponse {
	out := model.BiteshipTrackingResponse{
		WaybillID: waybill, Status: track.Status, CourierCode: track.Courier.Company,
		TrackingID: trackingID, Link: track.Link, DriverName: track.Courier.DriverName,
		DriverPhone: track.Courier.DriverPhone, DriverPhotoURL: track.Courier.DriverPhotoURL,
		DriverPlateNumber: track.Courier.DriverPlateNumber, UpdatedAt: now.Format(time.RFC3339), Source: "biteship",
	}
	for _, h := range track.History {
		out.History = append(out.History, model.BiteshipTrackingEventResponse{Status: h.Status, Note: h.Note, UpdatedAt: h.UpdatedAt})
	}
	if out.History == nil {
		out.History = []model.BiteshipTrackingEventResponse{}
	}
	return out
}

func (u BiteshipUsecase) decryptShipmentTrackingNumber(rec entities.CourierShipmentRecord) (string, error) {
	if rec.TrackingNumberEnc == "" {
		return "", nil
	}
	dek, err := u.envelope.UnwrapDEK(rec.EncryptedDEK, rec.KEKVersion, rec.ID.String())
	if err != nil {
		return "", fmt.Errorf("unwrap shipment dek: %w", err)
	}
	defer infracrypto.ZeroBytes(dek)
	return u.envelope.DecryptField(dek, rec.TrackingNumberEnc, rec.ID.String()+":tracking_number")
}

func (u BiteshipUsecase) saveTrackingLogs(ctx context.Context, shipmentID uuid.UUID, source string, history []biteship.TrackingHistory, fallbackStatus string, now time.Time) error {
	if len(history) == 0 {
		history = []biteship.TrackingHistory{{Status: fallbackStatus, Note: "", UpdatedAt: now.Format(time.RFC3339)}}
	}
	records := make([]entities.ShipmentTrackingLogRecord, 0, len(history))
	for i, h := range history {
		id, err := sharedentities.NewUUIDv7()
		if err != nil {
			return err
		}
		occurred := now
		if parsed, err := time.Parse(time.RFC3339, h.UpdatedAt); err == nil {
			occurred = parsed
		}
		dek, err := u.envelope.GenerateDEK()
		if err != nil {
			return err
		}
		noteEnc, err := u.envelope.EncryptField(dek, h.Note, id.String()+":note")
		if err != nil {
			infracrypto.ZeroBytes(dek)
			return err
		}
		locEnc, err := u.envelope.EncryptField(dek, "", id.String()+":location")
		if err != nil {
			infracrypto.ZeroBytes(dek)
			return err
		}
		wrapped, ver, err := u.envelope.WrapDEK(dek, id.String())
		infracrypto.ZeroBytes(dek)
		if err != nil {
			return err
		}
		eventKey := fmt.Sprintf("%s|%s|%s|%d", shipmentID.String(), h.Status, occurred.UTC().Format(time.RFC3339), i)
		records = append(records, entities.ShipmentTrackingLogRecord{
			ID: id, ShipmentID: shipmentID, Source: source, Status: h.Status,
			NoteEnc: noteEnc, LocationEnc: locEnc, OccurredAt: occurred,
			EventKeyBlind: blindBiteshipID(u.blindIndexKey, eventKey),
			EncryptedDEK:  wrapped, KEKVersion: ver, CreatedAt: now,
		})
	}
	return u.repo.InsertShipmentTrackingLogs(ctx, records)
}

func (u BiteshipUsecase) updateTrackingPayload(rec *entities.BiteshipOrderRecord, trackingJSON, status string, now time.Time) error {
	dek, err := u.envelope.UnwrapDEK(rec.EncryptedDEK, rec.KEKVersion, rec.ID.String())
	if err != nil {
		return err
	}
	defer infracrypto.ZeroBytes(dek)
	enc, err := u.envelope.EncryptField(dek, trackingJSON, rec.ID.String()+":tracking_payload")
	if err != nil {
		return err
	}
	rec.TrackingPayloadEnc = enc
	rec.TrackingUpdatedAt = &now
	if status != "" {
		statusEnc, err := u.envelope.EncryptField(dek, status, rec.ID.String()+":status")
		if err != nil {
			return err
		}
		rec.StatusEnc = statusEnc
	}
	return nil
}

func (u BiteshipUsecase) syncShipmentStatus(ctx context.Context, shipmentID uuid.UUID, biteshipStatus string) error {
	var next entities.ShipmentStatus
	switch strings.ToLower(strings.ReplaceAll(biteshipStatus, "_", "")) {
	case "delivered":
		next = entities.ShipmentStatusDelivered
	case "confirmed", "allocated", "pickingup":
		next = entities.ShipmentStatusProcessing
	default:
		next = entities.ShipmentStatusShipped
	}
	return u.repo.UpdateShipmentStatus(ctx, shipmentID, next)
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func (u BiteshipUsecase) VerifyWebhookHeader(headerValue string) bool {
	if strings.TrimSpace(u.webhookValue) == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(headerValue), []byte(u.webhookValue)) == 1
}

func (u BiteshipUsecase) HandleWebhook(ctx context.Context, deliveryID string, rawBody []byte) (map[string]any, error) {
	// Empty body is Biteship's URL verification handshake.
	if len(strings.TrimSpace(string(rawBody))) == 0 {
		return map[string]any{"verified": true}, nil
	}
	var payload map[string]any
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		return nil, fmt.Errorf("%w: payload webhook Biteship tidak valid", sharedentities.ErrValidation)
	}
	event := stringValue(payload["event"])
	orderID := stringValue(payload["order_id"])
	trackingID := stringValue(payload["courier_tracking_id"])
	status := stringValue(payload["status"])
	waybill := stringValue(payload["courier_waybill_id"])
	now := time.Now().UTC()

	if strings.TrimSpace(deliveryID) != "" {
		recID, _ := sharedentities.NewUUIDv7()
		dek, err := u.envelope.GenerateDEK()
		if err != nil {
			return nil, err
		}
		defer infracrypto.ZeroBytes(dek)
		wrapped, ver, err := u.envelope.WrapDEK(dek, recID.String())
		if err != nil {
			return nil, err
		}
		payloadEnc, err := u.envelope.EncryptField(dek, string(rawBody), recID.String()+":payload")
		if err != nil {
			return nil, err
		}
		inserted, err := u.repo.InsertBiteshipWebhookDelivery(ctx, entities.BiteshipWebhookRecord{
			ID: recID, DeliveryIDBlind: blindBiteshipID(u.blindIndexKey, deliveryID), PayloadEnc: payloadEnc,
			EncryptedDEK: wrapped, KEKVersion: ver, CreatedAt: now,
		})
		if err != nil {
			return nil, err
		}
		if !inserted {
			return map[string]any{"duplicate": true}, nil
		}
	}

	var rec entities.BiteshipOrderRecord
	var err error
	found := false
	if orderID != "" {
		rec, err = u.repo.FindBiteshipOrderByBiteshipIDBlind(ctx, blindBiteshipID(u.blindIndexKey, orderID))
		if err == nil {
			found = true
		}
	}
	if !found && trackingID != "" {
		rec, err = u.repo.FindBiteshipOrderByTrackingBlind(ctx, blindBiteshipID(u.blindIndexKey, trackingID))
		if err == nil {
			found = true
		}
	}
	if !found {
		logging.Warn(ctx).Str("event", "biteship_webhook_order_not_found").Str("biteship_event", event).Msg("order Biteship tidak ditemukan")
		return map[string]any{"processed": false, "reason": "order_not_found"}, nil
	}

	if event == "order.waybill_id" && waybill != "" {
		if err := u.replaceWaybillEncrypted(&rec, waybill); err != nil {
			return nil, err
		}
	}
	if event == "order.price" {
		if err := u.updateTrackingPayload(&rec, string(rawBody), status, now); err != nil {
			return nil, err
		}
	} else if status != "" || event == "order.status" {
		if status == "" {
			status = stringValue(payload["status"])
		}
		if err := u.updateTrackingPayload(&rec, string(rawBody), status, now); err != nil {
			return nil, err
		}
	}
	rec.UpdatedAt = now
	if err := u.repo.UpdateBiteshipOrder(ctx, rec); err != nil {
		return nil, err
	}
	if rec.ShipmentID != nil && status != "" {
		_ = u.syncShipmentStatus(ctx, *rec.ShipmentID, status)
		_ = u.saveTrackingLogs(ctx, *rec.ShipmentID, "biteship_webhook", []biteship.TrackingHistory{{Status: status, Note: event, UpdatedAt: now.Format(time.RFC3339)}}, status, now)
	}
	return map[string]any{"processed": true, "event": event, "status": status}, nil
}

func (u BiteshipUsecase) replaceWaybillEncrypted(rec *entities.BiteshipOrderRecord, waybill string) error {
	dek, err := u.envelope.UnwrapDEK(rec.EncryptedDEK, rec.KEKVersion, rec.ID.String())
	if err != nil {
		return err
	}
	defer infracrypto.ZeroBytes(dek)
	enc, err := u.envelope.EncryptField(dek, waybill, rec.ID.String()+":waybill_id")
	if err != nil {
		return err
	}
	rec.WaybillIDEnc = enc
	rec.WaybillIDBlind = blindBiteshipID(u.blindIndexKey, waybill)
	return nil
}

func stringValue(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case int:
		return strconv.Itoa(t)
	default:
		return ""
	}
}
