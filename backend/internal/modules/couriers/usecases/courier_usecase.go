package usecases

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	infracrypto "github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/modules/couriers/entities"
	currepo "github.com/hikuga/sewerp/backend/internal/modules/couriers/repositories"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

const (
	// SearchMaxLimit caps the active-courier lookup endpoint.
	SearchMaxLimit = 20
)

type CourierUsecase struct {
	repo          currepo.CourierRepository
	envelope      infracrypto.EnvelopeCrypto
	blindIndexKey []byte
}

func NewCourierUsecase(
	repo currepo.CourierRepository,
	envelope infracrypto.EnvelopeCrypto,
	blindIndexKey []byte,
) CourierUsecase {
	return CourierUsecase{repo: repo, envelope: envelope, blindIndexKey: blindIndexKey}
}

// ---------------------------------------------------------------------------
// Courier master (list / search / detail / status)
// ---------------------------------------------------------------------------

func (u CourierUsecase) ListCouriers(ctx context.Context, filter entities.CourierListFilter) ([]entities.Courier, sharedmodel.PaginationMeta, error) {
	offset := (filter.Page - 1) * filter.PerPage
	if offset >= sharedmodel.MaxDeliverableRows {
		return nil, sharedmodel.PaginationMeta{}, sharedentities.ErrPaginationCapExceeded
	}
	res, err := u.repo.List(ctx, filter)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, err
	}
	items, err := u.decryptCouriers(ctx, res.Records)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, err
	}
	meta := sharedmodel.NewPaginationMeta(filter.Page, filter.PerPage, res.TotalMatching, sharedmodel.MaxDeliverableRows)
	return items, meta, nil
}

func (u CourierUsecase) SearchActiveCouriers(ctx context.Context, search string) ([]entities.Courier, error) {
	records, err := u.repo.SearchActive(ctx, strings.TrimSpace(search), SearchMaxLimit)
	if err != nil {
		return nil, err
	}
	return u.decryptCouriers(ctx, records)
}

func (u CourierUsecase) GetCourierDetail(ctx context.Context, id uuid.UUID) (entities.Courier, error) {
	rec, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return entities.Courier{}, err
	}
	items, err := u.decryptCouriers(ctx, []entities.CourierRecord{rec})
	if err != nil {
		return entities.Courier{}, err
	}
	return items[0], nil
}

func (u CourierUsecase) UpdateCourierStatus(ctx context.Context, id uuid.UUID, status entities.CourierStatus) (entities.Courier, error) {
	rec, err := u.repo.UpdateStatus(ctx, id, status)
	if err != nil {
		return entities.Courier{}, err
	}
	items, err := u.decryptCouriers(ctx, []entities.CourierRecord{rec})
	if err != nil {
		return entities.Courier{}, err
	}
	return items[0], nil
}

// CreateCourier is an internal operation (seeder / future admin endpoint).
func (u CourierUsecase) CreateCourier(ctx context.Context, input entities.Courier) (entities.Courier, error) {
	if err := input.ValidateInvariants(); err != nil {
		return entities.Courier{}, err
	}
	if input.ID == uuid.Nil {
		id, err := sharedentities.NewUUIDv7()
		if err != nil {
			return entities.Courier{}, err
		}
		input.ID = id
	}
	now := time.Now().UTC()
	if input.CreatedAt.IsZero() {
		input.CreatedAt = now
	}
	if input.UpdatedAt.IsZero() {
		input.UpdatedAt = now
	}

	rec, err := u.encryptCourier(input, nil)
	if err != nil {
		return entities.Courier{}, err
	}
	if err := u.repo.Create(ctx, rec); err != nil {
		return entities.Courier{}, err
	}
	return input, nil
}

// ---------------------------------------------------------------------------
// Courier master encryption (per-courier DEK wrapped by KEK, AAD = courier ID)
// ---------------------------------------------------------------------------

func (u CourierUsecase) encryptCourier(c entities.Courier, existingDEK []byte) (entities.CourierRecord, error) {
	var dek []byte
	var err error
	if len(existingDEK) == infracrypto.DEKSize {
		dek = make([]byte, infracrypto.DEKSize)
		copy(dek, existingDEK)
	} else {
		dek, err = u.envelope.GenerateDEK()
		if err != nil {
			return entities.CourierRecord{}, err
		}
	}
	defer infracrypto.ZeroBytes(dek)

	crIDStr := c.ID.String()
	prefix := crIDStr

	apiKeyEnc, err := u.envelope.EncryptField(dek, c.APIKey, prefix+":api_key")
	if err != nil {
		return entities.CourierRecord{}, err
	}
	apiSecretEnc, err := u.envelope.EncryptField(dek, c.APISecret, prefix+":api_secret")
	if err != nil {
		return entities.CourierRecord{}, err
	}
	picNameEnc, err := u.envelope.EncryptField(dek, c.PICName, prefix+":pic_name")
	if err != nil {
		return entities.CourierRecord{}, err
	}
	contactEmailEnc, err := u.envelope.EncryptField(dek, c.ContactEmail, prefix+":contact_email")
	if err != nil {
		return entities.CourierRecord{}, err
	}
	contactPhoneEnc, err := u.envelope.EncryptField(dek, c.ContactPhone, prefix+":contact_phone")
	if err != nil {
		return entities.CourierRecord{}, err
	}

	phoneBlind := ""
	if strings.TrimSpace(c.ContactPhone) != "" {
		phoneBlind = infracrypto.ComputeBlindIndex(u.blindIndexKey, infracrypto.NormalizePhone(c.ContactPhone))
	}

	var logoURL, apiBaseURL *string
	if strings.TrimSpace(c.LogoURL) != "" {
		tmp := strings.TrimSpace(c.LogoURL)
		logoURL = &tmp
	}
	if strings.TrimSpace(c.APIBaseURL) != "" {
		tmp := strings.TrimSpace(c.APIBaseURL)
		apiBaseURL = &tmp
	}

	wrappedDEK, kekVer, err := u.envelope.WrapDEK(dek, crIDStr)
	if err != nil {
		return entities.CourierRecord{}, err
	}

	return entities.CourierRecord{
		ID:                     c.ID,
		Code:                   strings.ToUpper(strings.TrimSpace(c.Code)),
		Name:                   c.Name,
		Type:                   c.Type,
		Status:                 c.Status,
		Provider:               c.Provider,
		ExternalCourierCode:    c.ExternalCourierCode,
		LogoURL:                logoURL,
		APIBaseURL:             apiBaseURL,
		APIKeyEnc:              apiKeyEnc,
		APISecretEnc:           apiSecretEnc,
		PICNameEnc:             picNameEnc,
		ContactEmailEnc:        contactEmailEnc,
		ContactPhoneEnc:        contactPhoneEnc,
		ContactPhoneBlindIndex: phoneBlind,
		EncryptedDEK:           wrappedDEK,
		KEKVersion:             kekVer,
		CreatedAt:              c.CreatedAt,
		UpdatedAt:              c.UpdatedAt,
	}, nil
}

func (u CourierUsecase) decryptCouriers(ctx context.Context, records []entities.CourierRecord) ([]entities.Courier, error) {
	out := make([]entities.Courier, 0, len(records))
	for i := range records {
		out = append(out, u.decryptCourier(records[i]))
	}
	return out, nil
}

func (u CourierUsecase) decryptCourier(rec entities.CourierRecord) entities.Courier {
	crIDStr := rec.ID.String()
	dek, err := u.envelope.UnwrapDEK(rec.EncryptedDEK, rec.KEKVersion, crIDStr)
	if err != nil {
		// Master kurir tanpa kredensial (DEK korup) tetap tampil sebagai metadata;
		// field sensitif dikosongkan supaya list/detail tidak ikut gagal.
		return courierWithoutSensitive(rec)
	}
	defer infracrypto.ZeroBytes(dek)

	apiKey, _ := u.envelope.DecryptField(dek, rec.APIKeyEnc, crIDStr+":api_key")
	apiSecret, _ := u.envelope.DecryptField(dek, rec.APISecretEnc, crIDStr+":api_secret")
	picName, _ := u.envelope.DecryptField(dek, rec.PICNameEnc, crIDStr+":pic_name")
	contactEmail, _ := u.envelope.DecryptField(dek, rec.ContactEmailEnc, crIDStr+":contact_email")
	contactPhone, _ := u.envelope.DecryptField(dek, rec.ContactPhoneEnc, crIDStr+":contact_phone")

	var logoURL, apiBaseURL string
	if rec.LogoURL != nil {
		logoURL = *rec.LogoURL
	}
	if rec.APIBaseURL != nil {
		apiBaseURL = *rec.APIBaseURL
	}

	return entities.Courier{
		ID:                  rec.ID,
		Code:                rec.Code,
		Name:                rec.Name,
		Type:                rec.Type,
		Status:              rec.Status,
		Provider:            rec.Provider,
		ExternalCourierCode: rec.ExternalCourierCode,
		LogoURL:             logoURL,
		APIBaseURL:          apiBaseURL,
		APIKey:              apiKey,
		APISecret:           apiSecret,
		PICName:             picName,
		ContactEmail:        contactEmail,
		ContactPhone:        contactPhone,
		Services:            mapServiceRecordsToEntities(rec.Services),
		CreatedAt:           rec.CreatedAt,
		UpdatedAt:           rec.UpdatedAt,
	}
}

func courierWithoutSensitive(rec entities.CourierRecord) entities.Courier {
	var logoURL, apiBaseURL string
	if rec.LogoURL != nil {
		logoURL = *rec.LogoURL
	}
	if rec.APIBaseURL != nil {
		apiBaseURL = *rec.APIBaseURL
	}
	return entities.Courier{
		ID:                  rec.ID,
		Code:                rec.Code,
		Name:                rec.Name,
		Type:                rec.Type,
		Status:              rec.Status,
		Provider:            rec.Provider,
		ExternalCourierCode: rec.ExternalCourierCode,
		LogoURL:             logoURL,
		APIBaseURL:          apiBaseURL,
		Services:            mapServiceRecordsToEntities(rec.Services),
		CreatedAt:           rec.CreatedAt,
		UpdatedAt:           rec.UpdatedAt,
	}
}

func mapServiceRecordsToEntities(recs []entities.CourierServiceRecord) []entities.CourierService {
	out := make([]entities.CourierService, 0, len(recs))
	for _, r := range recs {
		out = append(out, entities.CourierService{
			ID:                  r.ID,
			CourierID:           r.CourierID,
			Code:                r.Code,
			Name:                r.Name,
			ServiceType:         r.ServiceType,
			SLAMinDays:          r.SLAMinDays,
			SLAMaxDays:          r.SLAMaxDays,
			SLALabel:            r.SLALabel,
			Status:              r.Status,
			Description:         r.Description,
			IntegrationProvider: r.IntegrationProvider,
			ExternalCourierCode: r.ExternalCourierCode,
			ExternalServiceCode: r.ExternalServiceCode,
			ExternalStatus:      r.ExternalStatus,
			ExternalVerifiedAt:  r.ExternalVerifiedAt,
			CreatedAt:           r.CreatedAt,
			UpdatedAt:           r.UpdatedAt,
		})
	}
	return out
}
