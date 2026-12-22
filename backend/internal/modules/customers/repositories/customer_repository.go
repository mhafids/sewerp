package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/modules/customers/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type CustomerRepository struct {
	db *bun.DB
}

func NewCustomerRepository(db *bun.DB) CustomerRepository {
	return CustomerRepository{db: db}
}

func (r CustomerRepository) List(ctx context.Context, filter entities.CustomerListFilter) (entities.CustomerListResult, error) {
	// Strict whitelist for ORDER BY column & direction (SQL-injection proof)
	sortColMap := map[string]string{
		"created_at": "c.created_at",
		"updated_at": "c.updated_at",
		"name":       "c.name",
		"code":       "c.code",
		"category":   "c.category",
		"status":     "c.status",
	}
	orderCol, ok := sortColMap[filter.SortBy]
	if !ok {
		orderCol = "c.created_at"
	}
	orderDir := "DESC"
	if strings.EqualFold(filter.SortDir, "asc") {
		orderDir = "ASC"
	}

	applyFilters := func(q *bun.SelectQuery) *bun.SelectQuery {
		if filter.Status != "" && filter.Status != "all" {
			q = q.Where("c.status = ?", filter.Status)
		}
		if filter.Category != "" && filter.Category != "all" {
			q = q.Where("c.category = ?", filter.Category)
		}
		switch filter.AddressType {
		case "multi":
			q = q.Where("c.address_count > 1")
		case "single":
			q = q.Where("c.address_count = 1")
		}
		if filter.Search != "" {
			pattern := "%" + strings.ToLower(filter.Search) + "%"
			q = q.Where("(to_tsvector('simple', c.name) @@ plainto_tsquery('simple', ?) OR LOWER(c.name) LIKE ? OR LOWER(c.code) LIKE ?)", filter.Search, pattern, pattern)
		}
		return q
	}

	totalMatching, err := applyFilters(r.db.NewSelect().Model((*customerBunModel)(nil))).Count(ctx)
	if err != nil {
		return entities.CustomerListResult{}, fmt.Errorf("count customers: %w", err)
	}

	// Enforce hard 1000-row deliverable cap via bounded subquery
	offset := (filter.Page - 1) * filter.PerPage
	limit := filter.PerPage
	if offset+limit > sharedmodel.MaxDeliverableRows {
		limit = sharedmodel.MaxDeliverableRows - offset
		if limit < 0 {
			limit = 0
		}
	}

	var rows []customerBunModel
	if limit > 0 {
		cappedIDs := applyFilters(
			r.db.NewSelect().
				Model((*customerBunModel)(nil)).
				Column("c.id"),
		).
			OrderExpr(fmt.Sprintf("%s %s, c.id ASC", orderCol, orderDir)).
			Limit(sharedmodel.MaxDeliverableRows)

		err = r.db.NewSelect().
			With("capped", cappedIDs).
			Model(&rows).
			Join("JOIN capped ON capped.id = c.id").
			Relation("Addresses", func(sq *bun.SelectQuery) *bun.SelectQuery {
				return sq.OrderExpr("ca.is_default DESC, ca.created_at ASC")
			}).
			OrderExpr(fmt.Sprintf("%s %s, c.id ASC", orderCol, orderDir)).
			Limit(int64(limit)).
			Offset(int64(offset)).
			Scan(ctx)
		if err != nil {
			return entities.CustomerListResult{}, fmt.Errorf("list customers: %w", err)
		}
	}

	records := make([]entities.CustomerRecord, 0, len(rows))
	for i := range rows {
		records = append(records, toEntityRecord(rows[i]))
	}
	return entities.CustomerListResult{
		Records:       records,
		TotalMatching: int(totalMatching),
	}, nil
}

func (r CustomerRepository) Lookup(ctx context.Context, search string, limit int) ([]entities.CustomerRecord, error) {
	if limit <= 0 || limit > 20 {
		limit = 20
	}
	var rows []customerBunModel
	q := r.db.NewSelect().
		Model(&rows).
		Where("c.status != ?", string(entities.StatusArchived)).
		OrderExpr("c.name ASC").
		Limit(int64(limit))

	if search != "" {
		pattern := "%" + strings.ToLower(search) + "%"
		q = q.Where("(to_tsvector('simple', c.name) @@ plainto_tsquery('simple', ?) OR LOWER(c.name) LIKE ? OR LOWER(c.code) LIKE ?)", search, pattern, pattern)
	}

	if err := q.Scan(ctx); err != nil {
		return nil, fmt.Errorf("lookup customers: %w", err)
	}

	records := make([]entities.CustomerRecord, 0, len(rows))
	for i := range rows {
		records = append(records, toEntityRecord(rows[i]))
	}
	return records, nil
}

func (r CustomerRepository) FindByID(ctx context.Context, id uuid.UUID) (entities.CustomerRecord, error) {
	var row customerBunModel
	err := r.db.NewSelect().
		Model(&row).
		Relation("Addresses", func(sq *bun.SelectQuery) *bun.SelectQuery {
			return sq.OrderExpr("ca.is_default DESC, ca.created_at ASC")
		}).
		Where("c.id = ?", id).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.CustomerRecord{}, sharedentities.ErrNotFound
		}
		return entities.CustomerRecord{}, fmt.Errorf("find customer by id: %w", err)
	}
	rec := toEntityRecord(row)
	return rec, nil
}

func (r CustomerRepository) Create(ctx context.Context, record entities.CustomerRecord) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		row := toBunModel(record)
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return fmt.Errorf("insert customer: %w", err)
		}
		if len(row.Addresses) > 0 {
			if _, err := tx.NewInsert().Model(&row.Addresses).Exec(ctx); err != nil {
				return fmt.Errorf("insert customer addresses: %w", err)
			}
		}
		return nil
	})
}

func (r CustomerRepository) Update(ctx context.Context, record entities.CustomerRecord) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var lockRow customerBunModel
		if err := tx.NewSelect().
			Model(&lockRow).
			Where("id = ?", record.ID).
			For("UPDATE").
			Scan(ctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock customer: %w", err)
		}

		row := toBunModel(record)
		res, err := tx.NewUpdate().
			Model(&row).
			Column("name", "category", "status", "phone_enc", "email_enc", "notes_enc", "phone_blind_index", "encrypted_dek", "kek_version", "address_count", "updated_at").
			WherePK().
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("update customer: %w", err)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return sharedentities.ErrNotFound
		}

		if _, err := tx.NewDelete().
			Model((*customerAddressBunModel)(nil)).
			Where("customer_id = ?", record.ID).
			Exec(ctx); err != nil {
			return fmt.Errorf("delete old addresses: %w", err)
		}
		if len(row.Addresses) > 0 {
			if _, err := tx.NewInsert().Model(&row.Addresses).Exec(ctx); err != nil {
				return fmt.Errorf("insert updated addresses: %w", err)
			}
		}
		return nil
	})
}

func (r CustomerRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status entities.CustomerStatus) (entities.CustomerRecord, error) {
	var updated customerBunModel
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var row customerBunModel
		if err := tx.NewSelect().
			Model(&row).
			Where("id = ?", id).
			For("UPDATE").
			Scan(ctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock customer: %w", err)
		}

		if _, err := tx.NewUpdate().
			Model((*customerBunModel)(nil)).
			Set("status = ?", string(status)).
			Set("updated_at = NOW()").
			Where("id = ?", id).
			Exec(ctx); err != nil {
			return fmt.Errorf("update customer status: %w", err)
		}

		if err := tx.NewSelect().
			Model(&updated).
			Relation("Addresses", func(sq *bun.SelectQuery) *bun.SelectQuery {
				return sq.OrderExpr("ca.is_default DESC, ca.created_at ASC")
			}).
			Where("c.id = ?", id).
			Scan(ctx); err != nil {
			return fmt.Errorf("reload customer status: %w", err)
		}
		return nil
	})
	if err != nil {
		return entities.CustomerRecord{}, err
	}
	rec := toEntityRecord(updated)
	return rec, nil
}

func (r CustomerRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var row customerBunModel
		if err := tx.NewSelect().
			Model(&row).
			Where("id = ?", id).
			For("UPDATE").
			Scan(ctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock customer: %w", err)
		}

		if _, err := tx.NewDelete().
			Model((*customerBunModel)(nil)).
			Where("id = ?", id).
			Exec(ctx); err != nil {
			return fmt.Errorf("soft delete customer: %w", err)
		}
		return nil
	})
}

func toBunModel(rec entities.CustomerRecord) customerBunModel {
	addrs := make([]customerAddressBunModel, 0, len(rec.Addresses))
	for _, a := range rec.Addresses {
		addrs = append(addrs, customerAddressBunModel{
			ID:                a.ID,
			CustomerID:        rec.ID,
			LabelEnc:          a.LabelEnc,
			RecipientNameEnc:  a.RecipientNameEnc,
			RecipientPhoneEnc: a.RecipientPhoneEnc,
			StreetEnc:         a.StreetEnc,
			CityEnc:           a.CityEnc,
			ProvinceEnc:       a.ProvinceEnc,
			PostalCodeEnc:     a.PostalCodeEnc,
			IsDefault:         a.IsDefault,
			CreatedAt:         a.CreatedAt,
			UpdatedAt:         a.UpdatedAt,
		})
	}
	var emailPtr, notesPtr *string
	if rec.EmailEnc != "" {
		emailPtr = &rec.EmailEnc
	}
	if rec.NotesEnc != "" {
		notesPtr = &rec.NotesEnc
	}
	return customerBunModel{
		ID:              rec.ID,
		Code:            rec.Code,
		Name:            rec.Name,
		Category:        string(rec.Category),
		Status:          string(rec.Status),
		PhoneEnc:        rec.PhoneEnc,
		EmailEnc:        emailPtr,
		NotesEnc:        notesPtr,
		PhoneBlindIndex: rec.PhoneBlindIndex,
		EncryptedDEK:    rec.EncryptedDEK,
		KEKVersion:      rec.KEKVersion,
		AddressCount:    rec.AddressCount,
		CreatedAt:       rec.CreatedAt,
		UpdatedAt:       rec.UpdatedAt,
		Addresses:       addrs,
	}
}

func toEntityRecord(row customerBunModel) entities.CustomerRecord {
	addrs := make([]entities.CustomerAddressRecord, 0, len(row.Addresses))
	for _, a := range row.Addresses {
		addrs = append(addrs, entities.CustomerAddressRecord{
			ID:                a.ID,
			CustomerID:        a.CustomerID,
			LabelEnc:          a.LabelEnc,
			RecipientNameEnc:  a.RecipientNameEnc,
			RecipientPhoneEnc: a.RecipientPhoneEnc,
			StreetEnc:         a.StreetEnc,
			CityEnc:           a.CityEnc,
			ProvinceEnc:       a.ProvinceEnc,
			PostalCodeEnc:     a.PostalCodeEnc,
			IsDefault:         a.IsDefault,
			CreatedAt:         a.CreatedAt,
			UpdatedAt:         a.UpdatedAt,
		})
	}
	var emailEnc, notesEnc string
	if row.EmailEnc != nil {
		emailEnc = *row.EmailEnc
	}
	if row.NotesEnc != nil {
		notesEnc = *row.NotesEnc
	}
	return entities.CustomerRecord{
		ID:              row.ID,
		Code:            row.Code,
		Name:            row.Name,
		Category:        entities.CustomerCategory(row.Category),
		Status:          entities.CustomerStatus(row.Status),
		PhoneEnc:        row.PhoneEnc,
		EmailEnc:        emailEnc,
		NotesEnc:        notesEnc,
		PhoneBlindIndex: row.PhoneBlindIndex,
		EncryptedDEK:    row.EncryptedDEK,
		KEKVersion:      row.KEKVersion,
		AddressCount:    row.AddressCount,
		Addresses:       addrs,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
		DeletedAt:       row.DeletedAt,
	}
}
