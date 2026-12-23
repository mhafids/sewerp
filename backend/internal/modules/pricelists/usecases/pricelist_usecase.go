package usecases

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	infracrypto "github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	custentities "github.com/hikuga/sewerp/backend/internal/modules/customers/entities"
	custrepo "github.com/hikuga/sewerp/backend/internal/modules/customers/repositories"
	"github.com/hikuga/sewerp/backend/internal/modules/pricelists/entities"
	plrepo "github.com/hikuga/sewerp/backend/internal/modules/pricelists/repositories"
	srgentities "github.com/hikuga/sewerp/backend/internal/modules/surcharges/entities"
	srgrepo "github.com/hikuga/sewerp/backend/internal/modules/surcharges/repositories"
	srgusecases "github.com/hikuga/sewerp/backend/internal/modules/surcharges/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

const LookupMaxLimit = 20

type PriceListUsecase struct {
	repo          plrepo.PriceListRepository
	custRepo      custrepo.CustomerRepository
	srgRepo       srgrepo.SurchargeRepository
	srgUC         srgusecases.SurchargeUsecase
	envelope      infracrypto.EnvelopeCrypto
	blindIndexKey []byte
}

func NewPriceListUsecase(
	repo plrepo.PriceListRepository,
	custRepo custrepo.CustomerRepository,
	srgRepo srgrepo.SurchargeRepository,
	srgUC srgusecases.SurchargeUsecase,
	envelope infracrypto.EnvelopeCrypto,
	blindIndexKey []byte,
) PriceListUsecase {
	return PriceListUsecase{
		repo:          repo,
		custRepo:      custRepo,
		srgRepo:       srgRepo,
		srgUC:         srgUC,
		envelope:      envelope,
		blindIndexKey: blindIndexKey,
	}
}

func (u PriceListUsecase) ListPriceLists(ctx context.Context, filter entities.PriceListListFilter) ([]entities.PriceList, sharedmodel.PaginationMeta, error) {
	offset := (filter.Page - 1) * filter.PerPage
	if offset >= sharedmodel.MaxDeliverableRows {
		return nil, sharedmodel.PaginationMeta{}, sharedentities.ErrPaginationCapExceeded
	}
	res, err := u.repo.List(ctx, filter)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, err
	}
	items, err := u.decryptRecords(ctx, res.Records)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, err
	}
	meta := sharedmodel.NewPaginationMeta(filter.Page, filter.PerPage, res.TotalMatching, sharedmodel.MaxDeliverableRows)
	return items, meta, nil
}

func (u PriceListUsecase) LookupPriceListsByCustomer(ctx context.Context, customerID uuid.UUID, search string) ([]entities.PriceList, error) {
	records, err := u.repo.LookupByCustomer(ctx, customerID, search, LookupMaxLimit)
	if err != nil {
		return nil, err
	}
	return u.decryptRecords(ctx, records)
}

func (u PriceListUsecase) GetAvailableCustomers(ctx context.Context) ([]entities.AvailableCustomer, error) {
	return u.repo.AvailableCustomers(ctx)
}

func (u PriceListUsecase) GetPriceListDetail(ctx context.Context, id uuid.UUID) (entities.PriceList, error) {
	rec, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return entities.PriceList{}, err
	}
	items, err := u.decryptRecords(ctx, []entities.PriceListRecord{rec})
	if err != nil {
		return entities.PriceList{}, err
	}
	return items[0], nil
}

func (u PriceListUsecase) CreatePriceList(ctx context.Context, input entities.PriceList) (entities.PriceList, error) {
	if err := input.ValidateInvariants(); err != nil {
		return entities.PriceList{}, err
	}
	cust, err := u.validateRelations(ctx, input)
	if err != nil {
		return entities.PriceList{}, err
	}

	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.PriceList{}, err
	}
	now := time.Now().UTC()
	input.ID = id
	if input.Code == "" {
		input.Code = entities.GeneratePriceListCode(now)
	}
	input.CustomerName = cust.Name
	input.CustomerCode = cust.Code
	input.CreatedAt = now
	input.UpdatedAt = now

	rec, err := u.encryptPriceList(input, nil)
	if err != nil {
		return entities.PriceList{}, err
	}
	if err := u.repo.Create(ctx, rec); err != nil {
		return entities.PriceList{}, err
	}
	return input, nil
}

func (u PriceListUsecase) UpdatePriceList(ctx context.Context, id uuid.UUID, input entities.PriceList) (entities.PriceList, error) {
	if err := input.ValidateInvariants(); err != nil {
		return entities.PriceList{}, err
	}
	cust, err := u.validateRelations(ctx, input)
	if err != nil {
		return entities.PriceList{}, err
	}

	existing, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return entities.PriceList{}, err
	}
	dek, err := u.envelope.UnwrapDEK(existing.EncryptedDEK, existing.KEKVersion, existing.ID.String())
	if err != nil {
		return entities.PriceList{}, fmt.Errorf("unwrap existing DEK: %w", err)
	}
	defer infracrypto.ZeroBytes(dek)

	input.ID = existing.ID
	input.Code = existing.Code
	input.CustomerName = cust.Name
	input.CustomerCode = cust.Code
	input.CreatedAt = existing.CreatedAt
	input.UpdatedAt = time.Now().UTC()

	rec, err := u.encryptPriceList(input, dek)
	if err != nil {
		return entities.PriceList{}, err
	}
	if err := u.repo.Update(ctx, rec); err != nil {
		return entities.PriceList{}, err
	}
	return input, nil
}

func (u PriceListUsecase) ArchivePriceList(ctx context.Context, id uuid.UUID, archived bool) (entities.PriceList, error) {
	targetStatus := entities.StatusActive
	if archived {
		targetStatus = entities.StatusArchived
	}
	rec, err := u.repo.UpdateStatus(ctx, id, targetStatus)
	if err != nil {
		return entities.PriceList{}, err
	}
	items, err := u.decryptRecords(ctx, []entities.PriceListRecord{rec})
	if err != nil {
		return entities.PriceList{}, err
	}
	return items[0], nil
}

func (u PriceListUsecase) DeletePriceList(ctx context.Context, id uuid.UUID) error {
	return u.repo.SoftDelete(ctx, id)
}

func (u PriceListUsecase) validateRelations(ctx context.Context, input entities.PriceList) (custentities.CustomerRecord, error) {
	cust, err := u.custRepo.FindByID(ctx, input.CustomerID)
	if err != nil {
		if errors.Is(err, sharedentities.ErrNotFound) {
			return custentities.CustomerRecord{}, fmt.Errorf("%w: pelanggan tidak ditemukan", sharedentities.ErrValidation)
		}
		return custentities.CustomerRecord{}, err
	}

	srgSet := make(map[uuid.UUID]struct{})
	var srgIDs []uuid.UUID
	for _, it := range input.Items {
		for _, sid := range it.SurchargeIDs {
			if _, ok := srgSet[sid]; !ok {
				srgSet[sid] = struct{}{}
				srgIDs = append(srgIDs, sid)
			}
		}
	}

	if len(srgIDs) > 0 {
		srgRecs, err := u.srgRepo.FindByIDs(ctx, srgIDs)
		if err != nil {
			return custentities.CustomerRecord{}, err
		}
		if len(srgRecs) != len(srgIDs) {
			return custentities.CustomerRecord{}, fmt.Errorf("%w: satu atau lebih biaya tambahan tidak ditemukan", sharedentities.ErrValidation)
		}
		decryptedSrgs, err := u.srgUC.DecryptRecords(srgRecs)
		if err != nil {
			return custentities.CustomerRecord{}, err
		}
		srgMap := make(map[uuid.UUID]entities.SurchargeSummary, len(decryptedSrgs))
		for _, s := range decryptedSrgs {
			if s.Scope != srgentities.ScopePerSize && s.Scope != srgentities.ScopePerItem {
				return custentities.CustomerRecord{}, fmt.Errorf("%w: biaya tambahan %q harus bertipe per_size atau per_item", sharedentities.ErrValidation, s.Name)
			}
			srgMap[s.ID] = entities.SurchargeSummary{
				ID:     s.ID,
				Name:   s.Name,
				Scope:  string(s.Scope),
				Amount: s.Amount,
				Status: string(s.Status),
			}
		}
		for i := range input.Items {
			summaries := make([]entities.SurchargeSummary, 0, len(input.Items[i].SurchargeIDs))
			for _, sid := range input.Items[i].SurchargeIDs {
				summaries = append(summaries, srgMap[sid])
			}
			input.Items[i].Surcharges = summaries
		}
	}

	return cust, nil
}

type mockupJSON struct {
	AssetID   string `json:"asset_id,omitempty"`
	FileName  string `json:"file_name"`
	MimeType  string `json:"mime_type"`
	URL       string `json:"url"`
	SizeBytes int64  `json:"size_bytes"`
}

func (u PriceListUsecase) encryptPriceList(p entities.PriceList, existingDEK []byte) (entities.PriceListRecord, error) {
	var dek []byte
	var err error
	if len(existingDEK) == infracrypto.DEKSize {
		dek = make([]byte, infracrypto.DEKSize)
		copy(dek, existingDEK)
	} else {
		dek, err = u.envelope.GenerateDEK()
		if err != nil {
			return entities.PriceListRecord{}, err
		}
	}
	defer infracrypto.ZeroBytes(dek)

	plIDStr := p.ID.String()
	wrappedDEK, kekVer, err := u.envelope.WrapDEK(dek, plIDStr)
	if err != nil {
		return entities.PriceListRecord{}, err
	}

	var descEnc string
	if p.Description != "" {
		descEnc, err = u.envelope.EncryptField(dek, p.Description, plIDStr+":description")
		if err != nil {
			return entities.PriceListRecord{}, err
		}
	}

	hasUpcharge := false
	itemRecords := make([]entities.PriceListItemRecord, 0, len(p.Items))
	for idx, it := range p.Items {
		if len(it.SurchargeIDs) > 0 {
			hasUpcharge = true
		}
		prefix := plIDStr + ":item:" + it.ID.String()

		skuEnc, err := u.envelope.EncryptField(dek, it.SKU, prefix+":sku")
		if err != nil {
			return entities.PriceListRecord{}, err
		}
		itemNameEnc, err := u.envelope.EncryptField(dek, it.ItemName, prefix+":item_name")
		if err != nil {
			return entities.PriceListRecord{}, err
		}

		baseTier := it.Tiers[0]
		minQtyEnc, err := u.envelope.EncryptField(dek, strconv.Itoa(baseTier.MinQty), prefix+":min_qty")
		if err != nil {
			return entities.PriceListRecord{}, err
		}
		unitPriceEnc, err := u.envelope.EncryptField(dek, strconv.FormatInt(baseTier.UnitPrice, 10), prefix+":unit_price")
		if err != nil {
			return entities.PriceListRecord{}, err
		}

		tierRecords := make([]entities.PriceListItemTierRecord, 0, len(it.Tiers))
		for tIdx, tier := range it.Tiers {
			tierID := tier.ID
			if tierID == uuid.Nil {
				tierID, err = sharedentities.NewUUIDv7()
				if err != nil {
					return entities.PriceListRecord{}, err
				}
			}
			tierPrefix := prefix + ":tier:" + tierID.String()
			tierMinQtyEnc, err := u.envelope.EncryptField(dek, strconv.Itoa(tier.MinQty), tierPrefix+":min_qty")
			if err != nil {
				return entities.PriceListRecord{}, err
			}
			tierUnitPriceEnc, err := u.envelope.EncryptField(dek, strconv.FormatInt(tier.UnitPrice, 10), tierPrefix+":unit_price")
			if err != nil {
				return entities.PriceListRecord{}, err
			}
			tierRecords = append(tierRecords, entities.PriceListItemTierRecord{
				ID:              tierID,
				PriceListItemID: it.ID,
				SortOrder:       tIdx,
				MinQtyEnc:       tierMinQtyEnc,
				UnitPriceEnc:    tierUnitPriceEnc,
				CreatedAt:       p.CreatedAt,
				UpdatedAt:       p.UpdatedAt,
			})
		}

		itemDescEnc, err := u.envelope.EncryptField(dek, it.Description, prefix+":description")
		if err != nil {
			return entities.PriceListRecord{}, err
		}

		mockupsSlice := make([]mockupJSON, 0, len(it.Mockups))
		for _, m := range it.Mockups {
			var aid string
			if m.AssetID != nil {
				aid = m.AssetID.String()
			}
			mockupsSlice = append(mockupsSlice, mockupJSON{
				AssetID:   aid,
				FileName:  m.FileName,
				MimeType:  m.MimeType,
				URL:       m.URL,
				SizeBytes: m.SizeBytes,
			})
		}
		mockupsBytes, err := json.Marshal(mockupsSlice)
		if err != nil {
			return entities.PriceListRecord{}, err
		}
		mockupsEnc, err := u.envelope.EncryptField(dek, string(mockupsBytes), prefix+":mockups")
		if err != nil {
			return entities.PriceListRecord{}, err
		}

		skuBlind := infracrypto.ComputeBlindIndex(u.blindIndexKey, strings.ToLower(strings.TrimSpace(it.SKU)))

		itemRecords = append(itemRecords, entities.PriceListItemRecord{
			ID:             it.ID,
			PriceListID:    p.ID,
			SortOrder:      idx,
			SKUEnc:         skuEnc,
			SKUBlindIndex:  skuBlind,
			ItemNameEnc:    itemNameEnc,
			DurationDays:   it.DurationDays,
			MinQtyEnc:      minQtyEnc,
			UnitPriceEnc:   unitPriceEnc,
			DescriptionEnc: itemDescEnc,
			MockupsEnc:     mockupsEnc,
			Tiers:          tierRecords,
			SurchargeIDs:   it.SurchargeIDs,
			CreatedAt:      p.CreatedAt,
			UpdatedAt:      p.UpdatedAt,
		})
	}

	return entities.PriceListRecord{
		ID:             p.ID,
		Code:           p.Code,
		Name:           p.Name,
		CustomerID:     p.CustomerID,
		Status:         p.Status,
		HasUpcharge:    hasUpcharge,
		ItemCount:      len(itemRecords),
		DescriptionEnc: descEnc,
		EncryptedDEK:   wrappedDEK,
		KEKVersion:     kekVer,
		Items:          itemRecords,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}, nil
}

func (u PriceListUsecase) decryptRecords(ctx context.Context, records []entities.PriceListRecord) ([]entities.PriceList, error) {
	srgSet := make(map[uuid.UUID]struct{})
	var allSrgIDs []uuid.UUID
	for i := range records {
		for j := range records[i].Items {
			for _, sid := range records[i].Items[j].SurchargeIDs {
				if _, ok := srgSet[sid]; !ok {
					srgSet[sid] = struct{}{}
					allSrgIDs = append(allSrgIDs, sid)
				}
			}
		}
	}

	srgMap := make(map[uuid.UUID]entities.SurchargeSummary)
	if len(allSrgIDs) > 0 {
		srgRecs, err := u.srgRepo.FindByIDs(ctx, allSrgIDs)
		if err == nil {
			if decSrgs, err := u.srgUC.DecryptRecords(srgRecs); err == nil {
				for _, s := range decSrgs {
					srgMap[s.ID] = entities.SurchargeSummary{
						ID:     s.ID,
						Name:   s.Name,
						Scope:  string(s.Scope),
						Amount: s.Amount,
						Status: string(s.Status),
					}
				}
			}
		}
	}

	out := make([]entities.PriceList, 0, len(records))
	for i := range records {
		pl, err := u.decryptSingle(records[i], srgMap)
		if err != nil {
			return nil, err
		}
		out = append(out, pl)
	}
	return out, nil
}

func (u PriceListUsecase) decryptSingle(rec entities.PriceListRecord, srgMap map[uuid.UUID]entities.SurchargeSummary) (entities.PriceList, error) {
	plIDStr := rec.ID.String()
	dek, err := u.envelope.UnwrapDEK(rec.EncryptedDEK, rec.KEKVersion, plIDStr)
	if err != nil {
		return entities.PriceList{}, fmt.Errorf("unwrap DEK for price list %s: %w", plIDStr, err)
	}
	defer infracrypto.ZeroBytes(dek)

	var desc string
	if rec.DescriptionEnc != "" {
		desc, err = u.envelope.DecryptField(dek, rec.DescriptionEnc, plIDStr+":description")
		if err != nil {
			return entities.PriceList{}, err
		}
	}

	items := make([]entities.PriceListItem, 0, len(rec.Items))
	for _, it := range rec.Items {
		prefix := plIDStr + ":item:" + it.ID.String()

		sku, err := u.envelope.DecryptField(dek, it.SKUEnc, prefix+":sku")
		if err != nil {
			return entities.PriceList{}, err
		}
		itemName, err := u.envelope.DecryptField(dek, it.ItemNameEnc, prefix+":item_name")
		if err != nil {
			return entities.PriceList{}, err
		}

		tiers := make([]entities.PriceListItemTier, 0, len(it.Tiers))
		if len(it.Tiers) > 0 {
			for _, tierRec := range it.Tiers {
				tierPrefix := prefix + ":tier:" + tierRec.ID.String()
				tierMinQtyStr, err := u.envelope.DecryptField(dek, tierRec.MinQtyEnc, tierPrefix+":min_qty")
				if err != nil {
					return entities.PriceList{}, err
				}
				tierMinQty, err := strconv.Atoi(tierMinQtyStr)
				if err != nil {
					return entities.PriceList{}, fmt.Errorf("parse tier min_qty: %w", err)
				}
				tierUnitPriceStr, err := u.envelope.DecryptField(dek, tierRec.UnitPriceEnc, tierPrefix+":unit_price")
				if err != nil {
					return entities.PriceList{}, err
				}
				tierUnitPrice, err := strconv.ParseInt(tierUnitPriceStr, 10, 64)
				if err != nil {
					return entities.PriceList{}, fmt.Errorf("parse tier unit_price: %w", err)
				}
				tiers = append(tiers, entities.PriceListItemTier{
					ID:        tierRec.ID,
					MinQty:    tierMinQty,
					UnitPrice: tierUnitPrice,
				})
			}
		} else {
			// Backward compatibility for rows created before tier storage existed.
			minQtyStr, err := u.envelope.DecryptField(dek, it.MinQtyEnc, prefix+":min_qty")
			if err != nil {
				return entities.PriceList{}, err
			}
			minQty, err := strconv.Atoi(minQtyStr)
			if err != nil {
				return entities.PriceList{}, fmt.Errorf("parse min_qty: %w", err)
			}
			unitPriceStr, err := u.envelope.DecryptField(dek, it.UnitPriceEnc, prefix+":unit_price")
			if err != nil {
				return entities.PriceList{}, err
			}
			unitPrice, err := strconv.ParseInt(unitPriceStr, 10, 64)
			if err != nil {
				return entities.PriceList{}, fmt.Errorf("parse unit_price: %w", err)
			}
			fallbackID, err := sharedentities.NewUUIDv7()
			if err != nil {
				return entities.PriceList{}, err
			}
			tiers = append(tiers, entities.PriceListItemTier{
				ID:        fallbackID,
				MinQty:    minQty,
				UnitPrice: unitPrice,
			})
		}

		itemDesc, err := u.envelope.DecryptField(dek, it.DescriptionEnc, prefix+":description")
		if err != nil {
			return entities.PriceList{}, err
		}
		mockupsStr, err := u.envelope.DecryptField(dek, it.MockupsEnc, prefix+":mockups")
		if err != nil {
			return entities.PriceList{}, err
		}
		var mJSON []mockupJSON
		if err := json.Unmarshal([]byte(mockupsStr), &mJSON); err != nil {
			return entities.PriceList{}, fmt.Errorf("unmarshal mockups: %w", err)
		}
		mockups := make([]entities.PriceListMockup, 0, len(mJSON))
		for _, m := range mJSON {
			var aid *uuid.UUID
			if m.AssetID != "" {
				if parsed, err := uuid.Parse(m.AssetID); err == nil {
					aid = &parsed
				}
			}
			mockups = append(mockups, entities.PriceListMockup{
				AssetID:   aid,
				FileName:  m.FileName,
				MimeType:  m.MimeType,
				URL:       m.URL,
				SizeBytes: m.SizeBytes,
			})
		}

		summaries := make([]entities.SurchargeSummary, 0, len(it.SurchargeIDs))
		for _, sid := range it.SurchargeIDs {
			if s, ok := srgMap[sid]; ok {
				summaries = append(summaries, s)
			}
		}

		items = append(items, entities.PriceListItem{
			ID:           it.ID,
			SKU:          sku,
			ItemName:     itemName,
			DurationDays: it.DurationDays,
			Tiers:        tiers,
			Description:  itemDesc,
			Mockups:      mockups,
			SurchargeIDs: it.SurchargeIDs,
			Surcharges:   summaries,
		})
	}

	return entities.PriceList{
		ID:           rec.ID,
		Code:         rec.Code,
		Name:         rec.Name,
		CustomerID:   rec.CustomerID,
		CustomerName: rec.CustomerName,
		CustomerCode: rec.CustomerCode,
		Description:  desc,
		Status:       rec.Status,
		Items:        items,
		CreatedAt:    rec.CreatedAt,
		UpdatedAt:    rec.UpdatedAt,
	}, nil
}
