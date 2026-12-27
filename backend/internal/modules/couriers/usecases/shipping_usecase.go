package usecases

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/google/uuid"

	infracrypto "github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/modules/couriers/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/couriers/model"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

// ErrTrackingCourierNotDetected is returned when a waybill is not found in
// local SewERP shipments and the caller did not pick a courier.
var ErrTrackingCourierNotDetected = fmt.Errorf("%w: Kurir belum terdeteksi, pilih kurir dulu", sharedentities.ErrValidation)

const (
	ShippingProviderBiteship = "biteship"
	ShippingProviderKalog    = "kalog"
)

// shippingRepo is the subset of courier persistence the shipping aggregator
// needs. Keeping it narrow makes the usecase unit-testable.
type shippingRepo interface {
	FindShipmentsByTrackingBlind(ctx context.Context, trackingBlind string) ([]entities.CourierShipmentRecord, error)
	FindByID(ctx context.Context, id uuid.UUID) (entities.CourierRecord, error)
}

type shippingBiteship interface {
	GetRateQuote(ctx context.Context, req model.BiteshipRateRequest, actor *uuid.UUID) (model.BiteshipRateQuoteResponse, error)
	TrackByWaybill(ctx context.Context, waybill, externalCourierCode string) (model.BiteshipTrackingResponse, error)
}

type shippingKalog interface {
	GetRate(ctx context.Context, req model.KalogRateRequest) (model.KalogRateResponse, error)
	Track(ctx context.Context, waybill string) (model.BiteshipTrackingResponse, error)
}

type ShippingUsecase struct {
	repo          shippingRepo
	blindIndexKey []byte
	biteship      shippingBiteship
	kalog         shippingKalog
}

func NewShippingUsecase(
	repo shippingRepo,
	blindIndexKey []byte,
	biteship shippingBiteship,
	kalog shippingKalog,
) ShippingUsecase {
	return ShippingUsecase{repo: repo, blindIndexKey: blindIndexKey, biteship: biteship, kalog: kalog}
}

func providerLabel(provider string) string {
	if provider == ShippingProviderKalog {
		return "KALOG"
	}
	return "Biteship"
}

func providerErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	msg := strings.TrimSpace(err.Error())
	msg = strings.TrimPrefix(msg, sharedentities.ErrValidation.Error()+": ")
	return msg
}

func ceilWeightKG(weightGrams int) int {
	if weightGrams <= 0 {
		return 1
	}
	kg := (weightGrams + 999) / 1000
	if kg < 1 {
		return 1
	}
	return kg
}

// GetRates queries Biteship and KALOG in parallel, isolates per-provider
// failures, and returns one cheapest-first list.
func (u ShippingUsecase) GetRates(ctx context.Context, req model.ShippingRateRequest, actor *uuid.UUID) (model.ShippingRatesResponse, error) {
	res := model.ShippingRatesResponse{
		Items:          make([]model.ShippingRateItemResponse, 0),
		ProviderErrors: make([]model.ShippingRateProviderError, 0, 2),
	}

	var (
		wg            sync.WaitGroup
		biteshipItems []model.ShippingRateItemResponse
		biteshipErr   error
		kalogItems    []model.ShippingRateItemResponse
		kalogErr      error
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		biteshipItems, biteshipErr = u.fetchBiteshipRates(ctx, req, actor)
	}()
	go func() {
		defer wg.Done()
		kalogItems, kalogErr = u.fetchKalogRates(ctx, req)
	}()
	wg.Wait()

	res.Items = append(res.Items, biteshipItems...)
	res.Items = append(res.Items, kalogItems...)
	if biteshipErr != nil {
		res.ProviderErrors = append(res.ProviderErrors, model.ShippingRateProviderError{
			Provider: ShippingProviderBiteship, ProviderLabel: providerLabel(ShippingProviderBiteship),
			Message: providerErrorMessage(biteshipErr),
		})
	}
	if kalogErr != nil {
		res.ProviderErrors = append(res.ProviderErrors, model.ShippingRateProviderError{
			Provider: ShippingProviderKalog, ProviderLabel: providerLabel(ShippingProviderKalog),
			Message: providerErrorMessage(kalogErr),
		})
	}

	sortRateItems(res.Items)
	return res, nil
}

func sortRateItems(items []model.ShippingRateItemResponse) {
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Price != items[j].Price {
			return items[i].Price < items[j].Price
		}
		if items[i].Provider != items[j].Provider {
			return items[i].Provider < items[j].Provider
		}
		if items[i].CourierName != items[j].CourierName {
			return items[i].CourierName < items[j].CourierName
		}
		return items[i].ServiceName < items[j].ServiceName
	})
}

func (u ShippingUsecase) fetchBiteshipRates(ctx context.Context, req model.ShippingRateRequest, actor *uuid.UUID) ([]model.ShippingRateItemResponse, error) {
	if req.DestinationPostalCode == nil || *req.DestinationPostalCode < 10000 || *req.DestinationPostalCode > 99999 {
		return nil, fmt.Errorf("%w: kode pos tujuan Biteship wajib diisi (5 digit).", sharedentities.ErrValidation)
	}
	weight := req.WeightGrams
	biteshipReq := model.BiteshipRateRequest{
		DestinationPostalCode: *req.DestinationPostalCode,
		DestinationAreaID:     strings.TrimSpace(req.DestinationAreaID),
		DestinationLatitude:   req.DestinationLatitude,
		DestinationLongitude:  req.DestinationLongitude,
		WeightGrams:           &weight,
		LengthCm:              req.LengthCm,
		WidthCm:               req.WidthCm,
		HeightCm:              req.HeightCm,
		Items: []model.BiteshipRateItemInput{{
			Name: "Paket", Quantity: 1, Value: req.ItemValue,
		}},
		ServiceIDs: req.ServiceIDs,
	}
	quote, err := u.biteship.GetRateQuote(ctx, biteshipReq, actor)
	if err != nil {
		return nil, err
	}
	items := make([]model.ShippingRateItemResponse, 0, len(quote.Pricing))
	for _, opt := range quote.Pricing {
		items = append(items, model.ShippingRateItemResponse{
			Provider:      ShippingProviderBiteship,
			ProviderLabel: providerLabel(ShippingProviderBiteship),
			QuoteID:       firstNonEmpty(opt.QuoteID, quote.QuoteID),
			CourierID:     opt.CourierID,
			ServiceID:     opt.ServiceID,
			CourierCode:   opt.CourierCode,
			ServiceCode:   opt.ServiceCode,
			CourierName:   opt.CourierName,
			ServiceName:   opt.ServiceName,
			Description:   opt.Description,
			Duration:      opt.Duration,
			Price:         opt.Price,
			ServiceType:   opt.ServiceType,
			Disclaimer:    quote.Disclaimer,
		})
	}
	return items, nil
}

func (u ShippingUsecase) fetchKalogRates(ctx context.Context, req model.ShippingRateRequest) ([]model.ShippingRateItemResponse, error) {
	destination := strings.TrimSpace(req.KalogDestinationCode)
	if destination == "" {
		return nil, fmt.Errorf("%w: kota tujuan KALOG wajib dipilih.", sharedentities.ErrValidation)
	}
	rate, err := u.kalog.GetRate(ctx, model.KalogRateRequest{
		ProductCode:     strings.TrimSpace(req.KalogProductCode),
		OriginCode:      strings.TrimSpace(req.KalogOriginCode),
		DestinationCode: destination,
		WeightKG:        ceilWeightKG(req.WeightGrams),
	})
	if err != nil {
		return nil, err
	}
	return []model.ShippingRateItemResponse{{
		Provider:      ShippingProviderKalog,
		ProviderLabel: providerLabel(ShippingProviderKalog),
		CourierID:     rate.CourierID,
		ServiceID:     rate.ServiceID,
		CourierCode:   rate.CourierCode,
		ServiceCode:   rate.ServiceCode,
		CourierName:   rate.CourierName,
		ServiceName:   rate.ServiceName,
		Price:         rate.Price,
		ProductCode:   rate.ProductCode,
		ProductLabel:  rate.ProductLabel,
		WeightKG:      rate.WeightKG,
		Disclaimer:    rate.Disclaimer,
	}}, nil
}

// Track performs one read-only tracking check. It first auto-detects a local
// SewERP shipment by normalized waybill; otherwise the caller must choose a
// master courier so at most one external provider request is made.
func (u ShippingUsecase) Track(ctx context.Context, req model.ShippingTrackingRequest) (model.BiteshipTrackingResponse, error) {
	normalized := NormalizeTrackingNumber(req.TrackingNumber)
	if normalized == "" {
		return model.BiteshipTrackingResponse{}, fmt.Errorf("%w: nomor resi wajib diisi", sharedentities.ErrValidation)
	}
	blind := infracrypto.ComputeBlindIndex(u.blindIndexKey, normalized)
	shipments, err := u.repo.FindShipmentsByTrackingBlind(ctx, blind)
	if err != nil {
		return model.BiteshipTrackingResponse{}, err
	}
	if len(shipments) > 0 {
		return u.trackLocalShipment(ctx, normalized, shipments[0], req.CourierID)
	}
	if strings.TrimSpace(req.CourierID) == "" {
		return model.BiteshipTrackingResponse{}, ErrTrackingCourierNotDetected
	}
	courierID, err := uuid.Parse(strings.TrimSpace(req.CourierID))
	if err != nil {
		return model.BiteshipTrackingResponse{}, fmt.Errorf("%w: ID kurir tidak valid", sharedentities.ErrValidation)
	}
	courier, err := u.repo.FindByID(ctx, courierID)
	if err != nil {
		return model.BiteshipTrackingResponse{}, err
	}
	return u.trackWithCourier(ctx, normalized, courier)
}

func (u ShippingUsecase) trackLocalShipment(ctx context.Context, waybill string, rec entities.CourierShipmentRecord, selectedCourierID string) (model.BiteshipTrackingResponse, error) {
	provider := strings.ToLower(strings.TrimSpace(rec.CourierProvider))
	if strings.TrimSpace(rec.ServiceProvider) != "" {
		provider = strings.ToLower(strings.TrimSpace(rec.ServiceProvider))
	}
	if provider == ShippingProviderKalog || strings.EqualFold(strings.TrimSpace(rec.CourierCode), "KLG") {
		return u.kalog.Track(ctx, waybill)
	}
	if provider == ShippingProviderBiteship {
		extCode := strings.TrimSpace(rec.CourierExternalCode)
		if strings.TrimSpace(rec.ServiceExternalCode) != "" {
			extCode = strings.TrimSpace(rec.ServiceExternalCode)
		}
		if extCode == "" && strings.TrimSpace(selectedCourierID) != "" {
			if courierID, err := uuid.Parse(strings.TrimSpace(selectedCourierID)); err == nil {
				if courier, err := u.repo.FindByID(ctx, courierID); err == nil {
					extCode = strings.TrimSpace(courier.ExternalCourierCode)
				}
			}
		}
		return u.biteship.TrackByWaybill(ctx, waybill, extCode)
	}
	return model.BiteshipTrackingResponse{}, fmt.Errorf("%w: Kurir ini belum mendukung cek resi.", sharedentities.ErrValidation)
}

func (u ShippingUsecase) trackWithCourier(ctx context.Context, waybill string, courier entities.CourierRecord) (model.BiteshipTrackingResponse, error) {
	provider := strings.ToLower(strings.TrimSpace(courier.Provider))
	if provider == "" || provider == "internal" {
		if strings.EqualFold(strings.TrimSpace(courier.Code), "KLG") {
			provider = ShippingProviderKalog
		} else if strings.TrimSpace(courier.ExternalCourierCode) != "" {
			provider = ShippingProviderBiteship
		}
	}
	switch provider {
	case ShippingProviderKalog:
		return u.kalog.Track(ctx, waybill)
	case ShippingProviderBiteship:
		return u.biteship.TrackByWaybill(ctx, waybill, courier.ExternalCourierCode)
	default:
		return model.BiteshipTrackingResponse{}, fmt.Errorf("%w: Kurir ini belum mendukung cek resi.", sharedentities.ErrValidation)
	}
}
