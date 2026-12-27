package usecases

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/hikuga/sewerp/backend/internal/modules/couriers/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/couriers/model"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

type fakeShippingRepo struct {
	shipments  []entities.CourierShipmentRecord
	byBlindErr error
	couriers   map[uuid.UUID]entities.CourierRecord
	courierErr error
}

func (f *fakeShippingRepo) FindShipmentsByTrackingBlind(context.Context, string) ([]entities.CourierShipmentRecord, error) {
	return f.shipments, f.byBlindErr
}

func (f *fakeShippingRepo) FindByID(_ context.Context, id uuid.UUID) (entities.CourierRecord, error) {
	if f.courierErr != nil {
		return entities.CourierRecord{}, f.courierErr
	}
	if c, ok := f.couriers[id]; ok {
		return c, nil
	}
	return entities.CourierRecord{}, sharedentities.ErrNotFound
}

type fakeShippingBiteship struct {
	quote      model.BiteshipRateQuoteResponse
	rateErr    error
	tracking   model.BiteshipTrackingResponse
	trackErr   error
	rateCalls  int
	trackCalls int
	lastRate   model.BiteshipRateRequest
	lastExt    string
}

func (f *fakeShippingBiteship) GetRateQuote(_ context.Context, req model.BiteshipRateRequest, _ *uuid.UUID) (model.BiteshipRateQuoteResponse, error) {
	f.rateCalls++
	f.lastRate = req
	return f.quote, f.rateErr
}

func (f *fakeShippingBiteship) TrackByWaybill(_ context.Context, _ string, externalCourierCode string) (model.BiteshipTrackingResponse, error) {
	f.trackCalls++
	f.lastExt = externalCourierCode
	return f.tracking, f.trackErr
}

type fakeShippingKalog struct {
	rate       model.KalogRateResponse
	rateErr    error
	tracking   model.BiteshipTrackingResponse
	trackErr   error
	rateCalls  int
	trackCalls int
	lastRate   model.KalogRateRequest
}

func (f *fakeShippingKalog) GetRate(_ context.Context, req model.KalogRateRequest) (model.KalogRateResponse, error) {
	f.rateCalls++
	f.lastRate = req
	return f.rate, f.rateErr
}

func (f *fakeShippingKalog) Track(context.Context, string) (model.BiteshipTrackingResponse, error) {
	f.trackCalls++
	return f.tracking, f.trackErr
}

func newShippingTestUsecase(repo shippingRepo, bs shippingBiteship, kl shippingKalog) ShippingUsecase {
	return ShippingUsecase{
		repo:          repo,
		blindIndexKey: []byte("test-blind-index-key"),
		biteship:      bs,
		kalog:         kl,
	}
}

func postalCode(v int) *int { return &v }

func TestShippingGetRatesMergesAndSortsCheapestFirst(t *testing.T) {
	bs := &fakeShippingBiteship{quote: model.BiteshipRateQuoteResponse{
		QuoteID: "quote-1",
		Pricing: []model.BiteshipRateOptionResponse{
			{CourierName: "JNE", ServiceName: "REG", Price: 20000, CourierCode: "jne", ServiceCode: "reg"},
			{CourierName: "SiCepat", ServiceName: "BEST", Price: 10000, CourierCode: "sicepat", ServiceCode: "best"},
		},
	}}
	kl := &fakeShippingKalog{rate: model.KalogRateResponse{
		CourierName: "KALOG", ServiceName: "RAIL", Price: 15000,
		CourierCode: "KLG", ServiceCode: "RAIL", WeightKG: 2,
	}}
	uc := newShippingTestUsecase(&fakeShippingRepo{}, bs, kl)

	res, err := uc.GetRates(context.Background(), model.ShippingRateRequest{
		WeightGrams:           1500,
		DestinationPostalCode: postalCode(40115),
		KalogDestinationCode:  "dest-1",
	}, nil)
	require.NoError(t, err)
	require.Len(t, res.Items, 3)
	require.Empty(t, res.ProviderErrors)
	require.Equal(t, int64(10000), res.Items[0].Price)
	require.Equal(t, ShippingProviderBiteship, res.Items[0].Provider)
	require.Equal(t, int64(15000), res.Items[1].Price)
	require.Equal(t, ShippingProviderKalog, res.Items[1].Provider)
	require.Equal(t, int64(20000), res.Items[2].Price)
	require.NotNil(t, bs.lastRate.WeightGrams)
	require.Equal(t, 1500, *bs.lastRate.WeightGrams)
	require.Equal(t, 2, kl.lastRate.WeightKG)
}

func TestShippingGetRatesIsolatesProviderFailure(t *testing.T) {
	bs := &fakeShippingBiteship{quote: model.BiteshipRateQuoteResponse{
		Pricing: []model.BiteshipRateOptionResponse{
			{CourierName: "JNE", ServiceName: "REG", Price: 12000},
		},
	}}
	kl := &fakeShippingKalog{rateErr: fmt.Errorf("%w: kota tujuan KALOG wajib dipilih.", sharedentities.ErrValidation)}
	uc := newShippingTestUsecase(&fakeShippingRepo{}, bs, kl)

	res, err := uc.GetRates(context.Background(), model.ShippingRateRequest{
		WeightGrams:           1000,
		DestinationPostalCode: postalCode(40115),
	}, nil)
	require.NoError(t, err)
	require.Len(t, res.Items, 1)
	require.Len(t, res.ProviderErrors, 1)
	require.Equal(t, ShippingProviderKalog, res.ProviderErrors[0].Provider)
	require.Equal(t, "kota tujuan KALOG wajib dipilih.", res.ProviderErrors[0].Message)
}

func TestShippingGetRatesKeepsBiteshipWhenDestinationMissing(t *testing.T) {
	bs := &fakeShippingBiteship{}
	kl := &fakeShippingKalog{rate: model.KalogRateResponse{Price: 9000, CourierName: "KALOG", ServiceName: "RAIL", WeightKG: 1}}
	uc := newShippingTestUsecase(&fakeShippingRepo{}, bs, kl)

	res, err := uc.GetRates(context.Background(), model.ShippingRateRequest{
		WeightGrams:          1000,
		KalogDestinationCode: "dest-1",
	}, nil)
	require.NoError(t, err)
	require.Equal(t, 0, bs.rateCalls)
	require.Equal(t, 1, kl.rateCalls)
	require.Len(t, res.Items, 1)
	require.Equal(t, ShippingProviderKalog, res.Items[0].Provider)
	require.Len(t, res.ProviderErrors, 1)
	require.Equal(t, ShippingProviderBiteship, res.ProviderErrors[0].Provider)
	require.Contains(t, res.ProviderErrors[0].Message, "kode pos tujuan Biteship")
	require.NotContains(t, res.ProviderErrors[0].Message, "validation failed")
}

func TestShippingTrackNotDetectedWithoutCourier(t *testing.T) {
	bs := &fakeShippingBiteship{}
	kl := &fakeShippingKalog{}
	uc := newShippingTestUsecase(&fakeShippingRepo{}, bs, kl)

	_, err := uc.Track(context.Background(), model.ShippingTrackingRequest{TrackingNumber: "  jne123 "})
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrTrackingCourierNotDetected))
	require.Contains(t, err.Error(), "Kurir belum terdeteksi, pilih kurir dulu")
	require.Equal(t, 0, bs.trackCalls)
	require.Equal(t, 0, kl.trackCalls)
}

func TestShippingTrackAutoDetectsLocalKalogShipment(t *testing.T) {
	bs := &fakeShippingBiteship{}
	kl := &fakeShippingKalog{tracking: model.BiteshipTrackingResponse{Source: "kalog", Status: "DITERIMA"}}
	uc := newShippingTestUsecase(&fakeShippingRepo{shipments: []entities.CourierShipmentRecord{{
		CourierCode:     "KLG",
		CourierProvider: "kalog",
	}}}, bs, kl)

	res, err := uc.Track(context.Background(), model.ShippingTrackingRequest{TrackingNumber: "klg-1"})
	require.NoError(t, err)
	require.Equal(t, "kalog", res.Source)
	require.Equal(t, 1, kl.trackCalls)
	require.Equal(t, 0, bs.trackCalls)
}

func TestShippingTrackLocalBiteshipShipmentUsesExternalCode(t *testing.T) {
	bs := &fakeShippingBiteship{tracking: model.BiteshipTrackingResponse{Source: "biteship"}}
	kl := &fakeShippingKalog{}
	uc := newShippingTestUsecase(&fakeShippingRepo{shipments: []entities.CourierShipmentRecord{{
		CourierCode:         "JNE",
		CourierProvider:     "biteship",
		CourierExternalCode: "jne",
	}}}, bs, kl)

	_, err := uc.Track(context.Background(), model.ShippingTrackingRequest{TrackingNumber: "jne-1"})
	require.NoError(t, err)
	require.Equal(t, 1, bs.trackCalls)
	require.Equal(t, "jne", bs.lastExt)
}

func TestShippingTrackSelectedCourierUsesProvider(t *testing.T) {
	courierID := uuid.MustParse("019b0000-0000-7000-8000-000000000001")
	bs := &fakeShippingBiteship{tracking: model.BiteshipTrackingResponse{Source: "biteship"}}
	kl := &fakeShippingKalog{}
	uc := newShippingTestUsecase(&fakeShippingRepo{couriers: map[uuid.UUID]entities.CourierRecord{
		courierID: {ID: courierID, Code: "JNE", Provider: "biteship", ExternalCourierCode: "jne"},
	}}, bs, kl)

	_, err := uc.Track(context.Background(), model.ShippingTrackingRequest{
		TrackingNumber: "jne-2",
		CourierID:      courierID.String(),
	})
	require.NoError(t, err)
	require.Equal(t, 1, bs.trackCalls)
	require.Equal(t, "jne", bs.lastExt)
	require.Equal(t, 0, kl.trackCalls)
}

func TestShippingTrackUnsupportedCourier(t *testing.T) {
	courierID := uuid.MustParse("019b0000-0000-7000-8000-000000000002")
	uc := newShippingTestUsecase(&fakeShippingRepo{couriers: map[uuid.UUID]entities.CourierRecord{
		courierID: {ID: courierID, Code: "GRB", Provider: "internal"},
	}}, &fakeShippingBiteship{}, &fakeShippingKalog{})

	_, err := uc.Track(context.Background(), model.ShippingTrackingRequest{
		TrackingNumber: "grb-1",
		CourierID:      courierID.String(),
	})
	require.Error(t, err)
	require.True(t, errors.Is(err, sharedentities.ErrValidation))
	require.Contains(t, err.Error(), "belum mendukung cek resi")
}

func TestCeilWeightKG(t *testing.T) {
	require.Equal(t, 1, ceilWeightKG(0))
	require.Equal(t, 1, ceilWeightKG(-100))
	require.Equal(t, 1, ceilWeightKG(1))
	require.Equal(t, 1, ceilWeightKG(1000))
	require.Equal(t, 2, ceilWeightKG(1001))
	require.Equal(t, 2, ceilWeightKG(1500))
	require.Equal(t, 3, ceilWeightKG(2001))
}

func TestSortRateItemsDeterministicTieBreakers(t *testing.T) {
	items := []model.ShippingRateItemResponse{
		{Price: 10000, Provider: "kalog", CourierName: "KALOG", ServiceName: "RAIL"},
		{Price: 10000, Provider: "biteship", CourierName: "SiCepat", ServiceName: "BEST"},
		{Price: 10000, Provider: "biteship", CourierName: "JNE", ServiceName: "REG"},
		{Price: 5000, Provider: "biteship", CourierName: "JNE", ServiceName: "OKE"},
	}
	sortRateItems(items)
	require.Equal(t, "OKE", items[0].ServiceName)
	require.Equal(t, "JNE", items[1].CourierName)
	require.Equal(t, "SiCepat", items[2].CourierName)
	require.Equal(t, "KALOG", items[3].CourierName)
}

func TestProviderErrorMessageStripsValidationPrefix(t *testing.T) {
	err := fmt.Errorf("%w: detail penting", sharedentities.ErrValidation)
	require.Equal(t, "detail penting", providerErrorMessage(err))
	require.True(t, strings.Contains(providerErrorMessage(err), "detail penting"))
}
