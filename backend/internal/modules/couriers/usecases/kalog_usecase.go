package usecases

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	infracrypto "github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/integration/kalog"
	"github.com/hikuga/sewerp/backend/internal/modules/couriers/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/couriers/model"
	currepo "github.com/hikuga/sewerp/backend/internal/modules/couriers/repositories"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

const (
	KalogDefaultOriginCode  = "1101486"
	KalogDefaultProductCode = "1000025"
	KalogDisclaimer         = "Tarif KALOG adalah estimasi dari situs resmi kailogistik.id dan dapat berubah setelah penimbangan."
)

type KalogUsecase struct {
	repo           currepo.CourierRepository
	envelope       infracrypto.EnvelopeCrypto
	blindIndexKey  []byte
	client         *kalog.Client
	defaultOrigin  string
	defaultProduct string
}

func NewKalogUsecase(
	repo currepo.CourierRepository,
	envelope infracrypto.EnvelopeCrypto,
	blindIndexKey []byte,
	client *kalog.Client,
	defaultOrigin, defaultProduct string,
) KalogUsecase {
	origin := strings.TrimSpace(defaultOrigin)
	if origin == "" {
		origin = KalogDefaultOriginCode
	}
	product := strings.TrimSpace(defaultProduct)
	if product == "" {
		product = KalogDefaultProductCode
	}
	return KalogUsecase{
		repo: repo, envelope: envelope, blindIndexKey: blindIndexKey,
		client: client, defaultOrigin: origin, defaultProduct: product,
	}
}

func (u KalogUsecase) configured() bool {
	return u.client != nil
}

func (u KalogUsecase) DefaultOriginCode() string  { return u.defaultOrigin }
func (u KalogUsecase) DefaultProductCode() string { return u.defaultProduct }

func toKalogOptionResponses(options []kalog.Option) []model.KalogOptionResponse {
	out := make([]model.KalogOptionResponse, 0, len(options))
	for _, o := range options {
		out = append(out, model.KalogOptionResponse{Code: o.Code, Label: o.Label})
	}
	return out
}

func (u KalogUsecase) Options(ctx context.Context) (model.KalogOptionsResponse, error) {
	if !u.configured() {
		return model.KalogOptionsResponse{}, fmt.Errorf("%w: integrasi KALOG belum tersedia", sharedentities.ErrValidation)
	}
	opts, err := u.client.GetOptions(ctx)
	if err != nil {
		return model.KalogOptionsResponse{}, fmt.Errorf("%w: gagal memuat layanan KALOG: %v", sharedentities.ErrValidation, err)
	}
	return model.KalogOptionsResponse{
		Products:       toKalogOptionResponses(opts.Products),
		Origins:        toKalogOptionResponses(opts.Origins),
		Destinations:   toKalogOptionResponses(opts.Destinations),
		DefaultProduct: u.defaultProduct,
		DefaultOrigin:  u.defaultOrigin,
		Disclaimer:     KalogDisclaimer,
	}, nil
}

func (u KalogUsecase) kalogCourierService(ctx context.Context) (entities.CourierRecord, *entities.CourierServiceRecord, error) {
	courier, err := u.repo.FindByCode(ctx, "KLG")
	if err != nil {
		return entities.CourierRecord{}, nil, fmt.Errorf("%w: kurir KALOG belum tersedia di master kurir", sharedentities.ErrValidation)
	}
	var chosen *entities.CourierServiceRecord
	for i := range courier.Services {
		svc := courier.Services[i]
		if svc.Status != entities.CourierStatusActive {
			continue
		}
		if strings.EqualFold(svc.Code, "RAIL") {
			chosen = &svc
			break
		}
		if chosen == nil {
			chosen = &svc
		}
	}
	return courier, chosen, nil
}

func findOption(options []kalog.Option, code string) (kalog.Option, bool) {
	for _, o := range options {
		if o.Code == code {
			return o, true
		}
	}
	return kalog.Option{}, false
}

// GetRate checks the KALOG tariff and resolves the matching master courier and
// service rows used by the order shipping plan.
func (u KalogUsecase) GetRate(ctx context.Context, req model.KalogRateRequest) (model.KalogRateResponse, error) {
	if !u.configured() {
		return model.KalogRateResponse{}, fmt.Errorf("%w: integrasi KALOG belum tersedia", sharedentities.ErrValidation)
	}
	product := strings.TrimSpace(req.ProductCode)
	if product == "" {
		product = u.defaultProduct
	}
	origin := strings.TrimSpace(req.OriginCode)
	if origin == "" {
		origin = u.defaultOrigin
	}
	destination := strings.TrimSpace(req.DestinationCode)
	if destination == "" {
		return model.KalogRateResponse{}, fmt.Errorf("%w: kota tujuan KALOG wajib dipilih", sharedentities.ErrValidation)
	}
	if req.WeightKG < 1 {
		return model.KalogRateResponse{}, fmt.Errorf("%w: berat KALOG minimal 1 kg", sharedentities.ErrValidation)
	}

	opts, err := u.client.GetOptions(ctx)
	if err != nil {
		return model.KalogRateResponse{}, fmt.Errorf("%w: gagal memuat layanan KALOG: %v", sharedentities.ErrValidation, err)
	}
	productOpt, ok := findOption(opts.Products, product)
	if !ok {
		return model.KalogRateResponse{}, fmt.Errorf("%w: jenis kiriman KALOG tidak dikenal", sharedentities.ErrValidation)
	}
	originOpt, ok := findOption(opts.Origins, origin)
	if !ok {
		return model.KalogRateResponse{}, fmt.Errorf("%w: kota asal KALOG tidak dikenal", sharedentities.ErrValidation)
	}
	destOpt, ok := findOption(opts.Destinations, destination)
	if !ok {
		return model.KalogRateResponse{}, fmt.Errorf("%w: kota tujuan KALOG tidak dikenal", sharedentities.ErrValidation)
	}

	rate, err := u.client.GetRate(ctx, kalog.RateRequest{
		ProductCode: product, OriginCode: origin, DestinationCode: destination, WeightKG: req.WeightKG,
	})
	if err != nil {
		return model.KalogRateResponse{}, fmt.Errorf("%w: cek ongkir KALOG gagal: %v", sharedentities.ErrValidation, err)
	}
	courier, service, err := u.kalogCourierService(ctx)
	if err != nil {
		return model.KalogRateResponse{}, err
	}
	resp := model.KalogRateResponse{
		Price: rate.Price, CourierCode: "kalog", ServiceCode: product,
		CourierName: "KALOG", ServiceName: productOpt.Label,
		ProductCode: product, ProductLabel: productOpt.Label,
		OriginCode: origin, OriginLabel: originOpt.Label,
		DestinationCode: destination, DestinationLabel: destOpt.Label,
		WeightKG: req.WeightKG, Disclaimer: KalogDisclaimer,
	}
	resp.CourierID = courier.ID.String()
	if service != nil {
		resp.ServiceID = service.ID.String()
		if strings.TrimSpace(service.Name) != "" {
			resp.ServiceName = productOpt.Label
		}
	}
	return resp, nil
}

// ValidateQuote resolves a KALOG selection for order persistence using the
// configured default origin. It returns the live tariff and master courier
// IDs so the order shipping plan can be trusted server-side.
func (u KalogUsecase) ValidateQuote(ctx context.Context, productCode, destinationCode string, weightKG int) (model.KalogRateResponse, error) {
	return u.GetRate(ctx, model.KalogRateRequest{
		ProductCode: productCode, OriginCode: u.defaultOrigin,
		DestinationCode: destinationCode, WeightKG: weightKG,
	})
}

// IsKalogShipment reports whether a shipment belongs to the KALOG provider.
func (u KalogUsecase) IsKalogShipment(ctx context.Context, shipmentID uuid.UUID) (bool, error) {
	rec, err := u.repo.FindShipmentByID(ctx, shipmentID)
	if err != nil {
		return false, err
	}
	return isKalogRecord(rec), nil
}

func isKalogRecord(rec entities.CourierShipmentRecord) bool {
	provider := rec.CourierProvider
	if strings.TrimSpace(rec.ServiceProvider) != "" {
		provider = rec.ServiceProvider
	}
	return strings.EqualFold(strings.TrimSpace(provider), "kalog") ||
		strings.EqualFold(strings.TrimSpace(rec.CourierProvider), "kalog") ||
		strings.EqualFold(strings.TrimSpace(rec.CourierCode), "KLG")
}

func kalogShipmentStatus(latest string) entities.ShipmentStatus {
	upper := strings.ToUpper(strings.TrimSpace(latest))
	switch {
	case strings.Contains(upper, "DELIVERED"), strings.Contains(upper, "DITERIMA OLEH"):
		return entities.ShipmentStatusDelivered
	case strings.Contains(upper, "PENDING"), strings.Contains(upper, "DIPROSES"):
		if strings.Contains(upper, "DIPROSES") {
			return entities.ShipmentStatusShipped
		}
		return entities.ShipmentStatusProcessing
	default:
		return entities.ShipmentStatusShipped
	}
}

// RefreshTrackingByShipment fetches the latest KALOG tracking history for a
// shipment, syncs its status, and stores deduplicated tracking log rows.
func (u KalogUsecase) RefreshTrackingByShipment(ctx context.Context, shipmentID uuid.UUID) (model.BiteshipTrackingResponse, error) {
	if !u.configured() {
		return model.BiteshipTrackingResponse{}, fmt.Errorf("%w: integrasi KALOG belum tersedia", sharedentities.ErrValidation)
	}
	rec, err := u.repo.FindShipmentByID(ctx, shipmentID)
	if err != nil {
		return model.BiteshipTrackingResponse{}, err
	}
	if !isKalogRecord(rec) {
		return model.BiteshipTrackingResponse{}, fmt.Errorf("%w: pengiriman ini bukan menggunakan KALOG", sharedentities.ErrValidation)
	}
	waybill, err := u.decryptShipmentTrackingNumber(rec)
	if err != nil {
		return model.BiteshipTrackingResponse{}, err
	}
	if strings.TrimSpace(waybill) == "" {
		return model.BiteshipTrackingResponse{}, fmt.Errorf("%w: nomor resi KALOG belum diisi", sharedentities.ErrValidation)
	}
	result, err := u.client.Track(ctx, waybill)
	if err != nil {
		if kalog.IsNotFound(err) {
			return model.BiteshipTrackingResponse{}, fmt.Errorf("%w: nomor resi KALOG tidak ditemukan", sharedentities.ErrNotFound)
		}
		return model.BiteshipTrackingResponse{}, fmt.Errorf("%w: cek resi KALOG gagal: %v", sharedentities.ErrValidation, err)
	}
	now := time.Now().UTC()
	out := model.BiteshipTrackingResponse{
		WaybillID: result.TrackingNumber, Status: result.Status,
		CourierCode: "kalog", UpdatedAt: now.Format(time.RFC3339), Source: "kalog",
		History: make([]model.BiteshipTrackingEventResponse, 0, len(result.History)),
	}
	latest := result.Status
	for _, ev := range result.History {
		out.History = append(out.History, model.BiteshipTrackingEventResponse{
			Status: ev.Status, Note: ev.Note, UpdatedAt: ev.UpdatedAt,
		})
		latest = ev.Status
	}
	_ = u.repo.UpdateShipmentStatus(ctx, shipmentID, kalogShipmentStatus(latest))
	_ = u.saveKalogTrackingLogs(ctx, shipmentID, "kalog", result.History, latest, now)
	return out, nil
}

// Track checks a KALOG waybill without touching shipment rows. It performs at
// most one external KALOG request and is used by the standalone Cek Resi page.
func (u KalogUsecase) Track(ctx context.Context, waybill string) (model.BiteshipTrackingResponse, error) {
	if !u.configured() {
		return model.BiteshipTrackingResponse{}, fmt.Errorf("%w: integrasi KALOG belum tersedia", sharedentities.ErrValidation)
	}
	waybill = strings.TrimSpace(waybill)
	if waybill == "" {
		return model.BiteshipTrackingResponse{}, fmt.Errorf("%w: nomor resi KALOG wajib diisi", sharedentities.ErrValidation)
	}
	result, err := u.client.Track(ctx, waybill)
	if err != nil {
		if kalog.IsNotFound(err) {
			return model.BiteshipTrackingResponse{}, fmt.Errorf("%w: nomor resi KALOG tidak ditemukan", sharedentities.ErrNotFound)
		}
		return model.BiteshipTrackingResponse{}, fmt.Errorf("%w: cek resi KALOG gagal: %v", sharedentities.ErrValidation, err)
	}
	now := time.Now().UTC()
	waybillID := firstNonEmpty(result.TrackingNumber, waybill)
	status := result.Status
	for _, ev := range result.History {
		if strings.TrimSpace(ev.Status) != "" {
			status = ev.Status
		}
	}
	out := model.BiteshipTrackingResponse{
		WaybillID: waybillID, Status: status,
		CourierCode: "kalog", UpdatedAt: now.Format(time.RFC3339), Source: "kalog",
		History: make([]model.BiteshipTrackingEventResponse, 0, len(result.History)),
	}
	for _, ev := range result.History {
		out.History = append(out.History, model.BiteshipTrackingEventResponse{
			Status: ev.Status, Note: ev.Note, UpdatedAt: ev.UpdatedAt,
		})
	}
	return out, nil
}

func (u KalogUsecase) decryptShipmentTrackingNumber(rec entities.CourierShipmentRecord) (string, error) {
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

func (u KalogUsecase) saveKalogTrackingLogs(ctx context.Context, shipmentID uuid.UUID, source string, history []kalog.TrackingEvent, fallbackStatus string, now time.Time) error {
	if len(history) == 0 {
		history = []kalog.TrackingEvent{{Status: fallbackStatus, Note: "", UpdatedAt: now.Format(time.RFC3339)}}
	}
	records := make([]entities.ShipmentTrackingLogRecord, 0, len(history))
	for i, h := range history {
		id, err := sharedentities.NewUUIDv7()
		if err != nil {
			return err
		}
		occurred := now
		if h.HasTime && !h.Occurred.IsZero() {
			occurred = h.Occurred.UTC()
		} else if parsed, err := time.Parse(time.RFC3339, h.UpdatedAt); err == nil {
			occurred = parsed.UTC()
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
