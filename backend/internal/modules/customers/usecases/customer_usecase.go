package usecases

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	infracrypto "github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/modules/customers/entities"
	custrepo "github.com/hikuga/sewerp/backend/internal/modules/customers/repositories"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

const LookupMaxLimit = 20

type CustomerUsecase struct {
	repo          custrepo.CustomerRepository
	envelope      infracrypto.EnvelopeCrypto
	blindIndexKey []byte
}

func NewCustomerUsecase(
	repo custrepo.CustomerRepository,
	envelope infracrypto.EnvelopeCrypto,
	blindIndexKey []byte,
) CustomerUsecase {
	return CustomerUsecase{
		repo:          repo,
		envelope:      envelope,
		blindIndexKey: blindIndexKey,
	}
}

func (u CustomerUsecase) ListCustomers(ctx context.Context, filter entities.CustomerListFilter) ([]entities.Customer, sharedmodel.PaginationMeta, error) {
	offset := (filter.Page - 1) * filter.PerPage
	if offset >= sharedmodel.MaxDeliverableRows {
		return nil, sharedmodel.PaginationMeta{}, sharedentities.ErrPaginationCapExceeded
	}

	res, err := u.repo.List(ctx, filter)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, err
	}

	customers := make([]entities.Customer, 0, len(res.Records))
	for i := range res.Records {
		c, err := u.decryptRecord(res.Records[i])
		if err != nil {
			return nil, sharedmodel.PaginationMeta{}, err
		}
		customers = append(customers, c)
	}

	meta := sharedmodel.NewPaginationMeta(filter.Page, filter.PerPage, res.TotalMatching, sharedmodel.MaxDeliverableRows)
	return customers, meta, nil
}

func (u CustomerUsecase) LookupCustomers(ctx context.Context, search string) ([]entities.Customer, error) {
	records, err := u.repo.Lookup(ctx, search, LookupMaxLimit)
	if err != nil {
		return nil, err
	}
	customers := make([]entities.Customer, 0, len(records))
	for i := range records {
		c, err := u.decryptRecord(records[i])
		if err != nil {
			return nil, err
		}
		customers = append(customers, c)
	}
	return customers, nil
}

func (u CustomerUsecase) GetCustomerDetail(ctx context.Context, id uuid.UUID) (entities.Customer, error) {
	rec, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return entities.Customer{}, err
	}
	return u.decryptRecord(rec)
}

func (u CustomerUsecase) CreateCustomer(ctx context.Context, input entities.Customer) (entities.Customer, error) {
	if err := input.ValidateInvariants(); err != nil {
		return entities.Customer{}, err
	}

	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.Customer{}, err
	}
	now := time.Now().UTC()
	input.ID = id
	input.Code = entities.GenerateCustomerCode(now)
	input.CreatedAt = now
	input.UpdatedAt = now

	rec, err := u.encryptCustomer(input, nil, 0)
	if err != nil {
		return entities.Customer{}, err
	}

	if err := u.repo.Create(ctx, rec); err != nil {
		return entities.Customer{}, err
	}
	return input, nil
}

func (u CustomerUsecase) UpdateCustomer(ctx context.Context, id uuid.UUID, input entities.Customer) (entities.Customer, error) {
	if err := input.ValidateInvariants(); err != nil {
		return entities.Customer{}, err
	}

	existing, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return entities.Customer{}, err
	}

	// Unwrap existing DEK and re-wrap with active KEK (supports key rotation)
	dek, err := u.envelope.UnwrapDEK(existing.EncryptedDEK, existing.KEKVersion, existing.ID.String())
	if err != nil {
		return entities.Customer{}, fmt.Errorf("unwrap existing DEK: %w", err)
	}
	defer infracrypto.ZeroBytes(dek)

	now := time.Now().UTC()
	input.ID = existing.ID
	input.Code = existing.Code
	input.CreatedAt = existing.CreatedAt
	input.UpdatedAt = now

	rec, err := u.encryptCustomer(input, dek, existing.KEKVersion)
	if err != nil {
		return entities.Customer{}, err
	}

	if err := u.repo.Update(ctx, rec); err != nil {
		return entities.Customer{}, err
	}
	return input, nil
}

func (u CustomerUsecase) ArchiveCustomer(ctx context.Context, id uuid.UUID, archived bool) (entities.Customer, error) {
	targetStatus := entities.StatusActive
	if archived {
		targetStatus = entities.StatusArchived
	}
	rec, err := u.repo.UpdateStatus(ctx, id, targetStatus)
	if err != nil {
		return entities.Customer{}, err
	}
	return u.decryptRecord(rec)
}

func (u CustomerUsecase) DeleteCustomer(ctx context.Context, id uuid.UUID) error {
	return u.repo.SoftDelete(ctx, id)
}

func (u CustomerUsecase) encryptCustomer(c entities.Customer, existingDEK []byte, _ int16) (entities.CustomerRecord, error) {
	var dek []byte
	var err error
	if len(existingDEK) == infracrypto.DEKSize {
		dek = make([]byte, infracrypto.DEKSize)
		copy(dek, existingDEK)
	} else {
		dek, err = u.envelope.GenerateDEK()
		if err != nil {
			return entities.CustomerRecord{}, err
		}
	}
	defer infracrypto.ZeroBytes(dek)

	custIDStr := c.ID.String()
	wrappedDEK, kekVer, err := u.envelope.WrapDEK(dek, custIDStr)
	if err != nil {
		return entities.CustomerRecord{}, err
	}

	phoneEnc, err := u.envelope.EncryptField(dek, c.Phone, custIDStr+":phone")
	if err != nil {
		return entities.CustomerRecord{}, err
	}

	var emailEnc string
	if c.Email != "" {
		emailEnc, err = u.envelope.EncryptField(dek, c.Email, custIDStr+":email")
		if err != nil {
			return entities.CustomerRecord{}, err
		}
	}

	var notesEnc string
	if c.Notes != "" {
		notesEnc, err = u.envelope.EncryptField(dek, c.Notes, custIDStr+":notes")
		if err != nil {
			return entities.CustomerRecord{}, err
		}
	}

	normPhone := infracrypto.NormalizePhone(c.Phone)
	blindIdx := infracrypto.ComputeBlindIndex(u.blindIndexKey, normPhone)

	addrRecords := make([]entities.CustomerAddressRecord, 0, len(c.Addresses))
	for _, a := range c.Addresses {
		addrPrefix := custIDStr + ":addr:" + a.ID.String()
		labelEnc, err := u.envelope.EncryptField(dek, a.Label, addrPrefix+":label")
		if err != nil {
			return entities.CustomerRecord{}, err
		}
		recNameEnc, err := u.envelope.EncryptField(dek, a.RecipientName, addrPrefix+":recipient_name")
		if err != nil {
			return entities.CustomerRecord{}, err
		}
		recPhoneEnc, err := u.envelope.EncryptField(dek, a.RecipientPhone, addrPrefix+":recipient_phone")
		if err != nil {
			return entities.CustomerRecord{}, err
		}
		streetEnc, err := u.envelope.EncryptField(dek, a.Street, addrPrefix+":street")
		if err != nil {
			return entities.CustomerRecord{}, err
		}
		cityEnc, err := u.envelope.EncryptField(dek, a.City, addrPrefix+":city")
		if err != nil {
			return entities.CustomerRecord{}, err
		}
		provEnc, err := u.envelope.EncryptField(dek, a.Province, addrPrefix+":province")
		if err != nil {
			return entities.CustomerRecord{}, err
		}
		postalEnc, err := u.envelope.EncryptField(dek, a.PostalCode, addrPrefix+":postal_code")
		if err != nil {
			return entities.CustomerRecord{}, err
		}

		addrRecords = append(addrRecords, entities.CustomerAddressRecord{
			ID:                a.ID,
			CustomerID:        c.ID,
			LabelEnc:          labelEnc,
			RecipientNameEnc:  recNameEnc,
			RecipientPhoneEnc: recPhoneEnc,
			StreetEnc:         streetEnc,
			CityEnc:           cityEnc,
			ProvinceEnc:       provEnc,
			PostalCodeEnc:     postalEnc,
			IsDefault:         a.IsDefault,
			CreatedAt:         c.CreatedAt,
			UpdatedAt:         c.UpdatedAt,
		})
	}

	return entities.CustomerRecord{
		ID:              c.ID,
		Code:            c.Code,
		Name:            c.Name,
		Category:        c.Category,
		Status:          c.Status,
		PhoneEnc:        phoneEnc,
		EmailEnc:        emailEnc,
		NotesEnc:        notesEnc,
		PhoneBlindIndex: blindIdx,
		EncryptedDEK:    wrappedDEK,
		KEKVersion:      kekVer,
		AddressCount:    len(addrRecords),
		Addresses:       addrRecords,
		CreatedAt:       c.CreatedAt,
		UpdatedAt:       c.UpdatedAt,
	}, nil
}

func (u CustomerUsecase) decryptRecord(rec entities.CustomerRecord) (entities.Customer, error) {
	custIDStr := rec.ID.String()
	if rec.EncryptedDEK == "" {
		return entities.Customer{
			ID:        rec.ID,
			Code:      rec.Code,
			Name:      rec.Name,
			Category:  rec.Category,
			Status:    rec.Status,
			Addresses: []entities.CustomerAddress{},
			CreatedAt: rec.CreatedAt,
			UpdatedAt: rec.UpdatedAt,
		}, nil
	}
	dek, err := u.envelope.UnwrapDEK(rec.EncryptedDEK, rec.KEKVersion, custIDStr)
	if err != nil {
		return entities.Customer{
			ID:        rec.ID,
			Code:      rec.Code,
			Name:      rec.Name,
			Category:  rec.Category,
			Status:    rec.Status,
			Addresses: []entities.CustomerAddress{},
			CreatedAt: rec.CreatedAt,
			UpdatedAt: rec.UpdatedAt,
		}, nil
	}
	defer infracrypto.ZeroBytes(dek)

	phone, err := u.envelope.DecryptField(dek, rec.PhoneEnc, custIDStr+":phone")
	if err != nil {
		return entities.Customer{}, err
	}

	var email string
	if len(rec.EmailEnc) > 0 {
		email, err = u.envelope.DecryptField(dek, rec.EmailEnc, custIDStr+":email")
		if err != nil {
			return entities.Customer{}, err
		}
	}

	var notes string
	if len(rec.NotesEnc) > 0 {
		notes, err = u.envelope.DecryptField(dek, rec.NotesEnc, custIDStr+":notes")
		if err != nil {
			return entities.Customer{}, err
		}
	}

	addrs := make([]entities.CustomerAddress, 0, len(rec.Addresses))
	for _, a := range rec.Addresses {
		addrPrefix := custIDStr + ":addr:" + a.ID.String()
		label, err := u.envelope.DecryptField(dek, a.LabelEnc, addrPrefix+":label")
		if err != nil {
			return entities.Customer{}, err
		}
		recName, err := u.envelope.DecryptField(dek, a.RecipientNameEnc, addrPrefix+":recipient_name")
		if err != nil {
			return entities.Customer{}, err
		}
		recPhone, err := u.envelope.DecryptField(dek, a.RecipientPhoneEnc, addrPrefix+":recipient_phone")
		if err != nil {
			return entities.Customer{}, err
		}
		street, err := u.envelope.DecryptField(dek, a.StreetEnc, addrPrefix+":street")
		if err != nil {
			return entities.Customer{}, err
		}
		city, err := u.envelope.DecryptField(dek, a.CityEnc, addrPrefix+":city")
		if err != nil {
			return entities.Customer{}, err
		}
		prov, err := u.envelope.DecryptField(dek, a.ProvinceEnc, addrPrefix+":province")
		if err != nil {
			return entities.Customer{}, err
		}
		postal, err := u.envelope.DecryptField(dek, a.PostalCodeEnc, addrPrefix+":postal_code")
		if err != nil {
			return entities.Customer{}, err
		}

		addrs = append(addrs, entities.CustomerAddress{
			ID:             a.ID,
			Label:          label,
			RecipientName:  recName,
			RecipientPhone: recPhone,
			Street:         street,
			City:           city,
			Province:       prov,
			PostalCode:     postal,
			IsDefault:      a.IsDefault,
		})
	}

	return entities.Customer{
		ID:        rec.ID,
		Code:      rec.Code,
		Name:      rec.Name,
		Phone:     phone,
		Email:     email,
		Category:  rec.Category,
		Status:    rec.Status,
		Notes:     notes,
		Addresses: addrs,
		CreatedAt: rec.CreatedAt,
		UpdatedAt: rec.UpdatedAt,
	}, nil
}
