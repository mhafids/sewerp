package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/modules/pricelists/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type PriceListRepository struct {
	db *bun.DB
}

func NewPriceListRepository(db *bun.DB) PriceListRepository {
	return PriceListRepository{db: db}
}

func (r PriceListRepository) List(ctx context.Context, filter entities.PriceListListFilter) (entities.PriceListListResult, error) {
	sortColMap := map[string]string{
		"created_at":    "pl.created_at",
		"updated_at":    "pl.updated_at",
		"name":          "pl.name",
		"code":          "pl.code",
		"customer_name": "c.name",
		"status":        "pl.status",
	}
	orderCol, ok := sortColMap[filter.SortBy]
	if !ok {
		orderCol = "pl.created_at"
	}
	orderDir := "DESC"
	if strings.EqualFold(filter.SortDir, "asc") {
		orderDir = "ASC"
	}

	applyFilters := func(q *bun.SelectQuery) *bun.SelectQuery {
		if filter.Status != "" && filter.Status != "all" {
			q = q.Where("pl.status = ?", filter.Status)
		}
		if len(filter.CustomerIDs) > 0 {
			q = q.Where("pl.customer_id IN (?)", bun.In(filter.CustomerIDs))
		}
		switch filter.HasUpcharge {
		case "yes":
			q = q.Where("pl.has_upcharge = true")
		case "no":
			q = q.Where("pl.has_upcharge = false")
		}
		if filter.Search != "" {
			pattern := "%" + strings.ToLower(filter.Search) + "%"
			q = q.Where("(to_tsvector('simple', pl.name) @@ plainto_tsquery('simple', ?) OR LOWER(pl.name) LIKE ? OR LOWER(pl.code) LIKE ?)", filter.Search, pattern, pattern)
		}
		return q
	}

	totalMatching, err := applyFilters(r.db.NewSelect().Model((*priceListBunModel)(nil))).Count(ctx)
	if err != nil {
		return entities.PriceListListResult{}, fmt.Errorf("count price lists: %w", err)
	}

	offset := (filter.Page - 1) * filter.PerPage
	limit := filter.PerPage
	if offset+limit > sharedmodel.MaxDeliverableRows {
		limit = sharedmodel.MaxDeliverableRows - offset
		if limit < 0 {
			limit = 0
		}
	}

	var rows []priceListBunModel
	if limit > 0 {
		cappedIDs := applyFilters(
			r.db.NewSelect().
				Model((*priceListBunModel)(nil)).
				Column("pl.id").
				Join("LEFT JOIN crm.customers AS c ON c.id = pl.customer_id"),
		).
			OrderExpr(fmt.Sprintf("%s %s, pl.id ASC", orderCol, orderDir)).
			Limit(sharedmodel.MaxDeliverableRows)

		err = r.db.NewSelect().
			With("capped", cappedIDs).
			Model(&rows).
			ColumnExpr("pl.*, COALESCE(c.name, '') AS customer_name, COALESCE(c.code, '') AS customer_code").
			Join("JOIN capped ON capped.id = pl.id").
			Join("LEFT JOIN crm.customers AS c ON c.id = pl.customer_id").
			Relation("Items", func(sq *bun.SelectQuery) *bun.SelectQuery {
				return sq.OrderExpr("pli.sort_order ASC")
			}).
			Relation("Items.Tiers", func(sq *bun.SelectQuery) *bun.SelectQuery {
				return sq.OrderExpr("plit.sort_order ASC")
			}).
			Relation("Items.SurchargeLinks", func(sq *bun.SelectQuery) *bun.SelectQuery {
				return sq.OrderExpr("plis.sort_order ASC")
			}).
			OrderExpr(fmt.Sprintf("%s %s, pl.id ASC", orderCol, orderDir)).
			Limit(int64(limit)).
			Offset(int64(offset)).
			Scan(ctx)
		if err != nil {
			return entities.PriceListListResult{}, fmt.Errorf("list price lists: %w", err)
		}
	}

	records := make([]entities.PriceListRecord, 0, len(rows))
	for i := range rows {
		records = append(records, toPriceListEntityRecord(rows[i]))
	}
	return entities.PriceListListResult{
		Records:       records,
		TotalMatching: int(totalMatching),
	}, nil
}

func (r PriceListRepository) LookupByCustomer(ctx context.Context, customerID uuid.UUID, search string, limit int) ([]entities.PriceListRecord, error) {
	if limit <= 0 || limit > 20 {
		limit = 20
	}
	var rows []priceListBunModel
	q := r.db.NewSelect().
		Model(&rows).
		ColumnExpr("pl.*, COALESCE(c.name, '') AS customer_name, COALESCE(c.code, '') AS customer_code").
		Join("LEFT JOIN crm.customers AS c ON c.id = pl.customer_id").
		Where("pl.customer_id = ?", customerID).
		Where("pl.status = ?", string(entities.StatusActive)).
		OrderExpr("pl.name ASC").
		Limit(int64(limit))

	if search != "" {
		pattern := "%" + strings.ToLower(search) + "%"
		q = q.Where("(to_tsvector('simple', pl.name) @@ plainto_tsquery('simple', ?) OR LOWER(pl.name) LIKE ? OR LOWER(pl.code) LIKE ?)", search, pattern, pattern)
	}

	if err := q.Scan(ctx); err != nil {
		return nil, fmt.Errorf("lookup price lists: %w", err)
	}

	records := make([]entities.PriceListRecord, 0, len(rows))
	for i := range rows {
		records = append(records, toPriceListEntityRecord(rows[i]))
	}
	return records, nil
}

func (r PriceListRepository) AvailableCustomers(ctx context.Context) ([]entities.AvailableCustomer, error) {
	var rows []struct {
		ID   uuid.UUID `bun:"id"`
		Code string    `bun:"code"`
		Name string    `bun:"name"`
	}
	err := r.db.NewSelect().
		TableExpr("crm.price_lists AS pl").
		Join("JOIN crm.customers AS c ON c.id = pl.customer_id").
		ColumnExpr("DISTINCT c.id, c.code, c.name").
		Where("pl.deleted_at IS NULL AND c.deleted_at IS NULL").
		OrderExpr("c.name ASC").
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("available price list customers: %w", err)
	}
	out := make([]entities.AvailableCustomer, 0, len(rows))
	for _, row := range rows {
		out = append(out, entities.AvailableCustomer{ID: row.ID, Code: row.Code, Name: row.Name})
	}
	return out, nil
}

func (r PriceListRepository) FindByID(ctx context.Context, id uuid.UUID) (entities.PriceListRecord, error) {
	var row priceListBunModel
	err := r.db.NewSelect().
		Model(&row).
		ColumnExpr("pl.*, COALESCE(c.name, '') AS customer_name, COALESCE(c.code, '') AS customer_code").
		Join("LEFT JOIN crm.customers AS c ON c.id = pl.customer_id").
		Relation("Items", func(sq *bun.SelectQuery) *bun.SelectQuery {
			return sq.OrderExpr("pli.sort_order ASC")
		}).
		Relation("Items.Tiers", func(sq *bun.SelectQuery) *bun.SelectQuery {
			return sq.OrderExpr("plit.sort_order ASC")
		}).
		Relation("Items.SurchargeLinks", func(sq *bun.SelectQuery) *bun.SelectQuery {
			return sq.OrderExpr("plis.sort_order ASC")
		}).
		Where("pl.id = ?", id).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.PriceListRecord{}, sharedentities.ErrNotFound
		}
		return entities.PriceListRecord{}, fmt.Errorf("find price list by id: %w", err)
	}
	rec := toPriceListEntityRecord(row)
	return rec, nil
}

func (r PriceListRepository) Create(ctx context.Context, record entities.PriceListRecord) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var lockRow priceListBunModel
		if err := tx.NewSelect().
			Model(&lockRow).
			Where("pl.id = ?", record.ID).
			For("UPDATE").
			Scan(ctx); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("lock price list: %w", err)
		}

		row := toPriceListBunModel(record)
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			if strings.Contains(err.Error(), "23505") {
				return fmt.Errorf("%w: kode daftar harga sudah digunakan", sharedentities.ErrConflict)
			}
			return fmt.Errorf("insert price list: %w", err)
		}
		if err := insertItemsAndLinks(ctx, tx, row.Items); err != nil {
			return err
		}
		return nil
	})
}

func (r PriceListRepository) Update(ctx context.Context, record entities.PriceListRecord) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var lockRow priceListBunModel
		if err := tx.NewSelect().
			Model(&lockRow).
			Where("pl.id = ?", record.ID).
			For("UPDATE").
			Scan(ctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock price list: %w", err)
		}

		row := toPriceListBunModel(record)
		res, err := tx.NewUpdate().
			Model(&row).
			Column("name", "customer_id", "status", "has_upcharge", "item_count", "description_enc", "encrypted_dek", "kek_version", "updated_at").
			WherePK().
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("update price list: %w", err)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return sharedentities.ErrNotFound
		}

		if _, err := tx.NewDelete().
			Model((*priceListItemBunModel)(nil)).
			Where("price_list_id = ?", record.ID).
			Exec(ctx); err != nil {
			return fmt.Errorf("delete old price list items: %w", err)
		}
		return insertItemsAndLinks(ctx, tx, row.Items)
	})
}

func insertItemsAndLinks(ctx context.Context, tx bun.Tx, items []priceListItemBunModel) error {
	if len(items) == 0 {
		return nil
	}
	if _, err := tx.NewInsert().Model(&items).Exec(ctx); err != nil {
		return fmt.Errorf("insert price list items: %w", err)
	}
	var links []priceListItemSurchargeBunModel
	var tiers []priceListItemTierBunModel
	for i := range items {
		links = append(links, items[i].SurchargeLinks...)
		tiers = append(tiers, items[i].Tiers...)
	}
	if len(tiers) > 0 {
		if _, err := tx.NewInsert().Model(&tiers).Exec(ctx); err != nil {
			return fmt.Errorf("insert price list item tiers: %w", err)
		}
	}
	if len(links) > 0 {
		if _, err := tx.NewInsert().Model(&links).Exec(ctx); err != nil {
			return fmt.Errorf("insert price list item surcharges: %w", err)
		}
	}
	return nil
}

func (r PriceListRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status entities.PriceListStatus) (entities.PriceListRecord, error) {
	var updated priceListBunModel
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var row priceListBunModel
		if err := tx.NewSelect().
			Model(&row).
			Where("pl.id = ?", id).
			For("UPDATE").
			Scan(ctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock price list: %w", err)
		}

		if _, err := tx.NewUpdate().
			Model((*priceListBunModel)(nil)).
			Set("status = ?", string(status)).
			Set("updated_at = NOW()").
			Where("id = ?", id).
			Exec(ctx); err != nil {
			return fmt.Errorf("update price list status: %w", err)
		}

		if err := tx.NewSelect().
			Model(&updated).
			ColumnExpr("pl.*, COALESCE(c.name, '') AS customer_name, COALESCE(c.code, '') AS customer_code").
			Join("LEFT JOIN crm.customers AS c ON c.id = pl.customer_id").
			Relation("Items", func(sq *bun.SelectQuery) *bun.SelectQuery {
				return sq.OrderExpr("pli.sort_order ASC")
			}).
			Relation("Items.Tiers", func(sq *bun.SelectQuery) *bun.SelectQuery {
				return sq.OrderExpr("plit.sort_order ASC")
			}).
			Relation("Items.SurchargeLinks", func(sq *bun.SelectQuery) *bun.SelectQuery {
				return sq.OrderExpr("plis.sort_order ASC")
			}).
			Where("pl.id = ?", id).
			Scan(ctx); err != nil {
			return fmt.Errorf("reload price list status: %w", err)
		}
		return nil
	})
	if err != nil {
		return entities.PriceListRecord{}, err
	}
	rec := toPriceListEntityRecord(updated)
	return rec, nil
}

func (r PriceListRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var row priceListBunModel
		if err := tx.NewSelect().
			Model(&row).
			Where("pl.id = ?", id).
			For("UPDATE").
			Scan(ctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock price list: %w", err)
		}

		if _, err := tx.NewDelete().
			Model((*priceListBunModel)(nil)).
			Where("id = ?", id).
			Exec(ctx); err != nil {
			return fmt.Errorf("soft delete price list: %w", err)
		}
		return nil
	})
}

func toPriceListBunModel(rec entities.PriceListRecord) priceListBunModel {
	items := make([]priceListItemBunModel, 0, len(rec.Items))
	for _, it := range rec.Items {
		links := make([]priceListItemSurchargeBunModel, 0, len(it.SurchargeIDs))
		for idx, sid := range it.SurchargeIDs {
			links = append(links, priceListItemSurchargeBunModel{
				PriceListItemID: it.ID,
				SurchargeID:     sid,
				SortOrder:       idx,
			})
		}
		tiers := make([]priceListItemTierBunModel, 0, len(it.Tiers))
		for _, tier := range it.Tiers {
			tiers = append(tiers, priceListItemTierBunModel{
				ID:              tier.ID,
				PriceListItemID: it.ID,
				SortOrder:       tier.SortOrder,
				MinQtyEnc:       tier.MinQtyEnc,
				UnitPriceEnc:    tier.UnitPriceEnc,
				CreatedAt:       tier.CreatedAt,
				UpdatedAt:       tier.UpdatedAt,
			})
		}
		items = append(items, priceListItemBunModel{
			ID:             it.ID,
			PriceListID:    rec.ID,
			SortOrder:      it.SortOrder,
			SKUEnc:         it.SKUEnc,
			SKUBlindIndex:  it.SKUBlindIndex,
			ItemNameEnc:    it.ItemNameEnc,
			DurationDays:   it.DurationDays,
			MinQtyEnc:      it.MinQtyEnc,
			UnitPriceEnc:   it.UnitPriceEnc,
			DescriptionEnc: it.DescriptionEnc,
			MockupsEnc:     it.MockupsEnc,
			CreatedAt:      it.CreatedAt,
			UpdatedAt:      it.UpdatedAt,
			Tiers:          tiers,
			SurchargeLinks: links,
		})
	}
	var descPtr *string
	if rec.DescriptionEnc != "" {
		descPtr = &rec.DescriptionEnc
	}
	return priceListBunModel{
		ID:             rec.ID,
		Code:           rec.Code,
		Name:           rec.Name,
		CustomerID:     rec.CustomerID,
		Status:         string(rec.Status),
		HasUpcharge:    rec.HasUpcharge,
		ItemCount:      rec.ItemCount,
		DescriptionEnc: descPtr,
		EncryptedDEK:   rec.EncryptedDEK,
		KEKVersion:     rec.KEKVersion,
		CreatedAt:      rec.CreatedAt,
		UpdatedAt:      rec.UpdatedAt,
		Items:          items,
	}
}

func toPriceListEntityRecord(row priceListBunModel) entities.PriceListRecord {
	items := make([]entities.PriceListItemRecord, 0, len(row.Items))
	for _, it := range row.Items {
		srgIDs := make([]uuid.UUID, 0, len(it.SurchargeLinks))
		for _, link := range it.SurchargeLinks {
			srgIDs = append(srgIDs, link.SurchargeID)
		}
		tiers := make([]entities.PriceListItemTierRecord, 0, len(it.Tiers))
		for _, tier := range it.Tiers {
			tiers = append(tiers, entities.PriceListItemTierRecord{
				ID:              tier.ID,
				PriceListItemID: tier.PriceListItemID,
				SortOrder:       tier.SortOrder,
				MinQtyEnc:       tier.MinQtyEnc,
				UnitPriceEnc:    tier.UnitPriceEnc,
				CreatedAt:       tier.CreatedAt,
				UpdatedAt:       tier.UpdatedAt,
			})
		}
		items = append(items, entities.PriceListItemRecord{
			ID:             it.ID,
			PriceListID:    it.PriceListID,
			SortOrder:      it.SortOrder,
			SKUEnc:         it.SKUEnc,
			SKUBlindIndex:  it.SKUBlindIndex,
			ItemNameEnc:    it.ItemNameEnc,
			DurationDays:   it.DurationDays,
			MinQtyEnc:      it.MinQtyEnc,
			UnitPriceEnc:   it.UnitPriceEnc,
			DescriptionEnc: it.DescriptionEnc,
			MockupsEnc:     it.MockupsEnc,
			Tiers:          tiers,
			SurchargeIDs:   srgIDs,
			CreatedAt:      it.CreatedAt,
			UpdatedAt:      it.UpdatedAt,
		})
	}
	var descEnc string
	if row.DescriptionEnc != nil {
		descEnc = *row.DescriptionEnc
	}
	return entities.PriceListRecord{
		ID:             row.ID,
		Code:           row.Code,
		Name:           row.Name,
		CustomerID:     row.CustomerID,
		CustomerName:   row.CustomerName,
		CustomerCode:   row.CustomerCode,
		Status:         entities.PriceListStatus(row.Status),
		HasUpcharge:    row.HasUpcharge,
		ItemCount:      row.ItemCount,
		DescriptionEnc: descEnc,
		EncryptedDEK:   row.EncryptedDEK,
		KEKVersion:     row.KEKVersion,
		Items:          items,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
		DeletedAt:      row.DeletedAt,
	}
}
