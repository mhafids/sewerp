package usecases

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	infracrypto "github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/modules/surcharges/entities"
	srgrepo "github.com/hikuga/sewerp/backend/internal/modules/surcharges/repositories"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

const LookupMaxLimit = 20

type SurchargeUsecase struct {
	repo     srgrepo.SurchargeRepository
	envelope infracrypto.EnvelopeCrypto
}

func NewSurchargeUsecase(repo srgrepo.SurchargeRepository, envelope infracrypto.EnvelopeCrypto) SurchargeUsecase {
	return SurchargeUsecase{repo: repo, envelope: envelope}
}

func (u SurchargeUsecase) ListSurcharges(ctx context.Context, filter entities.SurchargeListFilter) ([]entities.Surcharge, sharedmodel.PaginationMeta, error) {
	offset := (filter.Page - 1) * filter.PerPage
	if offset >= sharedmodel.MaxDeliverableRows {
		return nil, sharedmodel.PaginationMeta{}, sharedentities.ErrPaginationCapExceeded
	}

	if filter.SortBy == "amount" {
		res, err := u.repo.ListAllCapped(ctx, filter, sharedmodel.MaxDeliverableRows)
		if err != nil {
			return nil, sharedmodel.PaginationMeta{}, err
		}
		items, err := u.DecryptRecords(res.Records)
		if err != nil {
			return nil, sharedmodel.PaginationMeta{}, err
		}
		asc := strings.EqualFold(filter.SortDir, "asc")
		sort.SliceStable(items, func(i, j int) bool {
			if items[i].Amount == items[j].Amount {
				return items[i].ID.String() < items[j].ID.String()
			}
			if asc {
				return items[i].Amount < items[j].Amount
			}
			return items[i].Amount > items[j].Amount
		})
		end := offset + filter.PerPage
		if end > len(items) {
			end = len(items)
		}
		var paged []entities.Surcharge
		if offset < len(items) {
			paged = items[offset:end]
		} else {
			paged = []entities.Surcharge{}
		}
		meta := sharedmodel.NewPaginationMeta(filter.Page, filter.PerPage, res.TotalMatching, sharedmodel.MaxDeliverableRows)
		return paged, meta, nil
	}

	res, err := u.repo.List(ctx, filter)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, err
	}
	items, err := u.DecryptRecords(res.Records)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, err
	}
	meta := sharedmodel.NewPaginationMeta(filter.Page, filter.PerPage, res.TotalMatching, sharedmodel.MaxDeliverableRows)
	return items, meta, nil
}

func (u SurchargeUsecase) LookupSurcharges(ctx context.Context, search string, scope string) ([]entities.Surcharge, error) {
	records, err := u.repo.Lookup(ctx, search, scope, LookupMaxLimit)
	if err != nil {
		return nil, err
	}
	return u.DecryptRecords(records)
}

// GetSurchargesByIDs memuat surcharge berdasarkan ID.
// Record yang sudah soft-deleted tidak dikembalikan.
func (u SurchargeUsecase) GetSurchargesByIDs(ctx context.Context, ids []uuid.UUID) ([]entities.Surcharge, error) {
	if len(ids) == 0 {
		return []entities.Surcharge{}, nil
	}
	records, err := u.repo.FindByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	live := make([]entities.SurchargeRecord, 0, len(records))
	for i := range records {
		if records[i].DeletedAt != nil {
			continue
		}
		live = append(live, records[i])
	}
	return u.DecryptRecords(live)
}

func (u SurchargeUsecase) GetSurchargeDetail(ctx context.Context, id uuid.UUID) (entities.Surcharge, error) {
	rec, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return entities.Surcharge{}, err
	}
	return u.decryptRecord(rec)
}

func (u SurchargeUsecase) CreateSurcharge(ctx context.Context, input entities.Surcharge) (entities.Surcharge, error) {
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.Surcharge{}, err
	}
	now := time.Now().UTC()
	input.ID = id
	input.CreatedAt = now
	input.UpdatedAt = now

	rec, err := u.encryptSurcharge(input, nil)
	if err != nil {
		return entities.Surcharge{}, err
	}
	if err := u.repo.Create(ctx, rec); err != nil {
		return entities.Surcharge{}, err
	}
	return input, nil
}

func (u SurchargeUsecase) UpdateSurcharge(ctx context.Context, id uuid.UUID, input entities.Surcharge) (entities.Surcharge, error) {
	existing, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return entities.Surcharge{}, err
	}
	dek, err := u.envelope.UnwrapDEK(existing.EncryptedDEK, existing.KEKVersion, existing.ID.String())
	if err != nil {
		return entities.Surcharge{}, fmt.Errorf("unwrap existing DEK: %w", err)
	}
	defer infracrypto.ZeroBytes(dek)

	input.ID = existing.ID
	input.CreatedAt = existing.CreatedAt
	input.UpdatedAt = time.Now().UTC()

	rec, err := u.encryptSurcharge(input, dek)
	if err != nil {
		return entities.Surcharge{}, err
	}
	if err := u.repo.Update(ctx, rec); err != nil {
		return entities.Surcharge{}, err
	}
	return input, nil
}

func (u SurchargeUsecase) ArchiveSurcharge(ctx context.Context, id uuid.UUID, archived bool) (entities.Surcharge, error) {
	targetStatus := entities.StatusActive
	if archived {
		targetStatus = entities.StatusArchived
	}
	rec, err := u.repo.UpdateStatus(ctx, id, targetStatus)
	if err != nil {
		return entities.Surcharge{}, err
	}
	return u.decryptRecord(rec)
}

func (u SurchargeUsecase) DeleteSurcharge(ctx context.Context, id uuid.UUID) error {
	return u.repo.SoftDelete(ctx, id)
}

func (u SurchargeUsecase) DecryptRecords(records []entities.SurchargeRecord) ([]entities.Surcharge, error) {
	out := make([]entities.Surcharge, 0, len(records))
	for i := range records {
		s, err := u.decryptRecord(records[i])
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func (u SurchargeUsecase) encryptSurcharge(s entities.Surcharge, existingDEK []byte) (entities.SurchargeRecord, error) {
	var dek []byte
	var err error
	if len(existingDEK) == infracrypto.DEKSize {
		dek = make([]byte, infracrypto.DEKSize)
		copy(dek, existingDEK)
	} else {
		dek, err = u.envelope.GenerateDEK()
		if err != nil {
			return entities.SurchargeRecord{}, err
		}
	}
	defer infracrypto.ZeroBytes(dek)

	idStr := s.ID.String()
	wrappedDEK, kekVer, err := u.envelope.WrapDEK(dek, idStr)
	if err != nil {
		return entities.SurchargeRecord{}, err
	}

	amountEnc, err := u.envelope.EncryptField(dek, strconv.FormatInt(s.Amount, 10), idStr+":surcharge:amount")
	if err != nil {
		return entities.SurchargeRecord{}, err
	}

	var descEnc string
	if s.Description != "" {
		descEnc, err = u.envelope.EncryptField(dek, s.Description, idStr+":surcharge:description")
		if err != nil {
			return entities.SurchargeRecord{}, err
		}
	}

	return entities.SurchargeRecord{
		ID:             s.ID,
		Name:           s.Name,
		Scope:          s.Scope,
		Status:         s.Status,
		AmountEnc:      amountEnc,
		DurationDays:   s.DurationDays,
		DescriptionEnc: descEnc,
		EncryptedDEK:   wrappedDEK,
		KEKVersion:     kekVer,
		CreatedAt:      s.CreatedAt,
		UpdatedAt:      s.UpdatedAt,
	}, nil
}

func (u SurchargeUsecase) decryptRecord(rec entities.SurchargeRecord) (entities.Surcharge, error) {
	idStr := rec.ID.String()
	dek, err := u.envelope.UnwrapDEK(rec.EncryptedDEK, rec.KEKVersion, idStr)
	if err != nil {
		return entities.Surcharge{}, fmt.Errorf("unwrap DEK for surcharge %s: %w", idStr, err)
	}
	defer infracrypto.ZeroBytes(dek)

	amountStr, err := u.envelope.DecryptField(dek, rec.AmountEnc, idStr+":surcharge:amount")
	if err != nil {
		return entities.Surcharge{}, err
	}
	amount, err := strconv.ParseInt(amountStr, 10, 64)
	if err != nil {
		return entities.Surcharge{}, fmt.Errorf("parse decrypted surcharge amount: %w", err)
	}

	var desc string
	if rec.DescriptionEnc != "" {
		desc, err = u.envelope.DecryptField(dek, rec.DescriptionEnc, idStr+":surcharge:description")
		if err != nil {
			return entities.Surcharge{}, err
		}
	}

	return entities.Surcharge{
		ID:           rec.ID,
		Name:         rec.Name,
		Scope:        rec.Scope,
		Amount:       amount,
		DurationDays: rec.DurationDays,
		Description:  desc,
		Status:       rec.Status,
		CreatedAt:    rec.CreatedAt,
		UpdatedAt:    rec.UpdatedAt,
	}, nil
}
