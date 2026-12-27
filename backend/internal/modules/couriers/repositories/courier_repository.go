package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/modules/couriers/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type CourierRepository struct {
	db *bun.DB
}

func NewCourierRepository(db *bun.DB) CourierRepository {
	return CourierRepository{db: db}
}

func (r CourierRepository) List(ctx context.Context, filter entities.CourierListFilter) (entities.CourierListResult, error) {
	sortColMap := map[string]string{
		"id":         "cr.id",
		"code":       "cr.code",
		"name":       "cr.name",
		"type":       "cr.type",
		"status":     "cr.status",
		"updated_at": "cr.updated_at",
	}
	orderCol, ok := sortColMap[filter.SortBy]
	if !ok {
		orderCol = "cr.updated_at"
	}
	orderDir := "DESC"
	if strings.EqualFold(filter.SortDir, "asc") {
		orderDir = "ASC"
	}

	applyFilters := func(q *bun.SelectQuery) *bun.SelectQuery {
		if filter.Type != "" && filter.Type != "all" {
			q = q.Where("(cr.type = ? OR EXISTS (SELECT 1 FROM fulfillment.courier_services csrv WHERE csrv.courier_id = cr.id AND csrv.service_type = ? AND csrv.deleted_at IS NULL))", filter.Type, filter.Type)
		}
		if filter.Status != "" && filter.Status != "all" {
			q = q.Where("cr.status = ?", filter.Status)
		}
		if filter.Search != "" {
			pattern := "%" + strings.ToLower(filter.Search) + "%"
			q = q.Where("(to_tsvector('simple', cr.name) @@ plainto_tsquery('simple', ?) OR LOWER(cr.name) LIKE ? OR LOWER(cr.code) LIKE ?)", filter.Search, pattern, pattern)
		}
		return q
	}

	totalMatching, err := applyFilters(r.db.NewSelect().Model((*courierBunModel)(nil))).Count(ctx)
	if err != nil {
		return entities.CourierListResult{}, fmt.Errorf("count couriers: %w", err)
	}

	offset := (filter.Page - 1) * filter.PerPage
	limit := filter.PerPage
	if offset+limit > sharedmodel.MaxDeliverableRows {
		limit = sharedmodel.MaxDeliverableRows - offset
		if limit < 0 {
			limit = 0
		}
	}

	var rows []courierBunModel
	if limit > 0 {
		cappedIDs := applyFilters(
			r.db.NewSelect().
				Model((*courierBunModel)(nil)).
				Column("cr.id"),
		).
			OrderExpr(fmt.Sprintf("%s %s, cr.id ASC", orderCol, orderDir)).
			Limit(sharedmodel.MaxDeliverableRows)

		err = r.db.NewSelect().
			With("capped", cappedIDs).
			Model(&rows).
			Relation("Services", func(sq *bun.SelectQuery) *bun.SelectQuery {
				return sq.OrderExpr("csrv.service_type ASC, csrv.code ASC")
			}).
			Join("JOIN capped ON capped.id = cr.id").
			OrderExpr(fmt.Sprintf("%s %s, cr.id ASC", orderCol, orderDir)).
			Limit(int64(limit)).
			Offset(int64(offset)).
			Scan(ctx)
		if err != nil {
			return entities.CourierListResult{}, fmt.Errorf("list couriers: %w", err)
		}
	}

	records := make([]entities.CourierRecord, 0, len(rows))
	for i := range rows {
		records = append(records, toCourierEntityRecord(rows[i]))
	}
	return entities.CourierListResult{
		Records:       records,
		TotalMatching: int(totalMatching),
	}, nil
}

func (r CourierRepository) SearchActive(ctx context.Context, search string, limit int) ([]entities.CourierRecord, error) {
	if limit <= 0 || limit > 20 {
		limit = 20
	}
	var rows []courierBunModel
	q := r.db.NewSelect().
		Model(&rows).
		Relation("Services", func(sq *bun.SelectQuery) *bun.SelectQuery {
			return sq.Where("csrv.status = ?", string(entities.CourierStatusActive)).OrderExpr("csrv.service_type ASC, csrv.code ASC")
		}).
		Where("cr.status = ?", string(entities.CourierStatusActive)).
		OrderExpr("cr.name ASC").
		Limit(int64(limit))

	if search != "" {
		pattern := "%" + strings.ToLower(search) + "%"
		q = q.Where("(to_tsvector('simple', cr.name) @@ plainto_tsquery('simple', ?) OR LOWER(cr.name) LIKE ? OR LOWER(cr.code) LIKE ?)", search, pattern, pattern)
	}

	if err := q.Scan(ctx); err != nil {
		return nil, fmt.Errorf("search active couriers: %w", err)
	}

	records := make([]entities.CourierRecord, 0, len(rows))
	for i := range rows {
		records = append(records, toCourierEntityRecord(rows[i]))
	}
	return records, nil
}

func (r CourierRepository) FindByID(ctx context.Context, id uuid.UUID) (entities.CourierRecord, error) {
	var row courierBunModel
	err := r.db.NewSelect().
		Model(&row).
		Relation("Services", func(sq *bun.SelectQuery) *bun.SelectQuery {
			return sq.OrderExpr("csrv.service_type ASC, csrv.code ASC")
		}).
		Where("cr.id = ?", id).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.CourierRecord{}, sharedentities.ErrNotFound
		}
		return entities.CourierRecord{}, fmt.Errorf("find courier by id: %w", err)
	}
	rec := toCourierEntityRecord(row)
	return rec, nil
}

func (r CourierRepository) FindByCode(ctx context.Context, code string) (entities.CourierRecord, error) {
	var row courierBunModel
	err := r.db.NewSelect().
		Model(&row).
		Relation("Services", func(sq *bun.SelectQuery) *bun.SelectQuery {
			return sq.OrderExpr("csrv.service_type ASC, csrv.code ASC")
		}).
		Where("LOWER(cr.code) = LOWER(?)", strings.TrimSpace(code)).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.CourierRecord{}, sharedentities.ErrNotFound
		}
		return entities.CourierRecord{}, fmt.Errorf("find courier by code: %w", err)
	}
	rec := toCourierEntityRecord(row)
	return rec, nil
}

func (r CourierRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status entities.CourierStatus) (entities.CourierRecord, error) {
	var updated courierBunModel
	if err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var row courierBunModel
		err := tx.NewSelect().
			Model(&row).
			Where("cr.id = ?", id).
			For("UPDATE").
			Scan(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock courier: %w", err)
		}
		if _, err := tx.NewUpdate().
			Model((*courierBunModel)(nil)).
			Set("status = ?", string(status)).
			Set("updated_at = NOW()").
			Where("id = ?", id).
			Exec(ctx); err != nil {
			return fmt.Errorf("update courier status: %w", err)
		}
		err = tx.NewSelect().
			Model(&row).
			Relation("Services", func(sq *bun.SelectQuery) *bun.SelectQuery {
				return sq.OrderExpr("csrv.service_type ASC, csrv.code ASC")
			}).
			Where("cr.id = ?", id).
			Scan(ctx)
		if err != nil {
			return fmt.Errorf("re-read courier: %w", err)
		}
		updated = row
		return nil
	}); err != nil {
		return entities.CourierRecord{}, err
	}
	rec := toCourierEntityRecord(updated)
	return rec, nil
}

func (r CourierRepository) Create(ctx context.Context, record entities.CourierRecord) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		row := toCourierBunModel(record)
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			if strings.Contains(err.Error(), "23505") {
				return fmt.Errorf("%w: kode kurir sudah digunakan", sharedentities.ErrConflict)
			}
			return fmt.Errorf("insert courier: %w", err)
		}
		return nil
	})
}

const shipmentSelectCols = "cs.*, COALESCE(cr.code, '') AS courier_code, COALESCE(cr.name, '') AS courier_name, COALESCE(cr.provider, '') AS courier_provider, COALESCE(cr.external_courier_code, '') AS courier_external_code, COALESCE(csrv.code, '') AS service_code, COALESCE(csrv.name, '') AS service_name, COALESCE(csrv.service_type, '') AS service_type, COALESCE(csrv.integration_provider, '') AS service_provider, COALESCE(csrv.external_courier_code, '') AS service_external_code"

func (r CourierRepository) ListShipmentsByCourier(ctx context.Context, courierID uuid.UUID, ongoingOnly bool) ([]entities.CourierShipmentRecord, error) {
	var rows []courierShipmentBunModel
	q := r.db.NewSelect().
		Model(&rows).
		ColumnExpr(shipmentSelectCols).
		Join("LEFT JOIN fulfillment.couriers AS cr ON cr.id = cs.courier_id").
		Join("LEFT JOIN fulfillment.courier_services AS csrv ON csrv.id = cs.service_id").
		Relation("Packages", func(sq *bun.SelectQuery) *bun.SelectQuery {
			return sq.OrderExpr("csp.package_number ASC")
		}).
		Where("cs.courier_id = ?", courierID).
		OrderExpr("cs.shipped_at DESC")
	if ongoingOnly {
		q = q.Where("cs.current_status <> ?", string(entities.ShipmentStatusDelivered))
	}
	if err := q.Scan(ctx); err != nil {
		return nil, fmt.Errorf("list courier shipments: %w", err)
	}

	records := make([]entities.CourierShipmentRecord, 0, len(rows))
	for i := range rows {
		records = append(records, toShipmentEntityRecord(rows[i]))
	}
	return records, nil
}

func (r CourierRepository) ListAllShipments(ctx context.Context, filter entities.ShipmentListFilter) (entities.ShipmentListResult, error) {
	applyFilters := func(q *bun.SelectQuery) *bun.SelectQuery {
		if filter.OrderNumber != "" {
			q = q.Where("UPPER(cs.order_number) = UPPER(?)", strings.TrimSpace(filter.OrderNumber))
		}
		if filter.CourierID != nil && *filter.CourierID != uuid.Nil {
			q = q.Where("cs.courier_id = ?", *filter.CourierID)
		}
		if filter.ServiceType != "" && filter.ServiceType != "all" {
			q = q.Where("csrv.service_type = ?", filter.ServiceType)
		}
		if filter.OngoingOnly {
			q = q.Where("cs.current_status <> ?", string(entities.ShipmentStatusDelivered))
		}
		if filter.DateFrom != nil {
			q = q.Where("cs.shipped_at >= ?", *filter.DateFrom)
		}
		if filter.DateTo != nil {
			q = q.Where("cs.shipped_at < ?", *filter.DateTo)
		}
		return q
	}

	if strings.TrimSpace(filter.Search) != "" {
		var rows []courierShipmentBunModel
		q := applyFilters(
			r.db.NewSelect().
				Model(&rows).
				ColumnExpr(shipmentSelectCols).
				Join("LEFT JOIN fulfillment.couriers AS cr ON cr.id = cs.courier_id").
				Join("LEFT JOIN fulfillment.courier_services AS csrv ON csrv.id = cs.service_id").
				Relation("Packages", func(sq *bun.SelectQuery) *bun.SelectQuery {
					return sq.OrderExpr("csp.package_number ASC")
				}),
		).
			OrderExpr("cs.shipped_at DESC, cs.id ASC").
			Limit(sharedmodel.MaxDeliverableRows)

		if err := q.Scan(ctx); err != nil {
			return entities.ShipmentListResult{}, fmt.Errorf("list all shipments: %w", err)
		}

		records := make([]entities.CourierShipmentRecord, 0, len(rows))
		for i := range rows {
			records = append(records, toShipmentEntityRecord(rows[i]))
		}
		return entities.ShipmentListResult{
			Records:       records,
			TotalMatching: len(records),
		}, nil
	}

	countQ := applyFilters(
		r.db.NewSelect().
			Model((*courierShipmentBunModel)(nil)).
			Join("LEFT JOIN fulfillment.courier_services AS csrv ON csrv.id = cs.service_id"),
	)
	totalMatching, err := countQ.Count(ctx)
	if err != nil {
		return entities.ShipmentListResult{}, fmt.Errorf("count shipments: %w", err)
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	perPage := filter.PerPage
	if perPage < 1 {
		perPage = 20
	}
	offset := (page - 1) * perPage
	if offset >= sharedmodel.MaxDeliverableRows {
		return entities.ShipmentListResult{Records: []entities.CourierShipmentRecord{}, TotalMatching: int(totalMatching)}, nil
	}
	limit := perPage
	if offset+limit > sharedmodel.MaxDeliverableRows {
		limit = sharedmodel.MaxDeliverableRows - offset
	}

	var rows []courierShipmentBunModel
	q := applyFilters(
		r.db.NewSelect().
			Model(&rows).
			ColumnExpr(shipmentSelectCols).
			Join("LEFT JOIN fulfillment.couriers AS cr ON cr.id = cs.courier_id").
			Join("LEFT JOIN fulfillment.courier_services AS csrv ON csrv.id = cs.service_id").
			Relation("Packages", func(sq *bun.SelectQuery) *bun.SelectQuery {
				return sq.OrderExpr("csp.package_number ASC")
			}),
	).
		OrderExpr("cs.shipped_at DESC, cs.id ASC").
		Limit(int64(limit)).
		Offset(int64(offset))

	if err := q.Scan(ctx); err != nil {
		return entities.ShipmentListResult{}, fmt.Errorf("list all shipments: %w", err)
	}

	records := make([]entities.CourierShipmentRecord, 0, len(rows))
	for i := range rows {
		records = append(records, toShipmentEntityRecord(rows[i]))
	}
	return entities.ShipmentListResult{
		Records:       records,
		TotalMatching: int(totalMatching),
	}, nil
}

func (r CourierRepository) FindShipmentByID(ctx context.Context, id uuid.UUID) (entities.CourierShipmentRecord, error) {
	var row courierShipmentBunModel
	err := r.db.NewSelect().
		Model(&row).
		ColumnExpr(shipmentSelectCols).
		Join("LEFT JOIN fulfillment.couriers AS cr ON cr.id = cs.courier_id").
		Join("LEFT JOIN fulfillment.courier_services AS csrv ON csrv.id = cs.service_id").
		Relation("Packages", func(sq *bun.SelectQuery) *bun.SelectQuery {
			return sq.OrderExpr("csp.package_number ASC")
		}).
		Where("cs.id = ?", id).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.CourierShipmentRecord{}, sharedentities.ErrNotFound
		}
		return entities.CourierShipmentRecord{}, fmt.Errorf("find courier shipment by id: %w", err)
	}
	rec := toShipmentEntityRecord(row)
	return rec, nil
}

// FindShipmentsByTrackingBlind returns recent shipments that share the same
// normalized waybill blind index. The same waybill can exist for more than one
// courier, so callers should handle zero, one, or multiple rows.
func (r CourierRepository) FindShipmentsByTrackingBlind(ctx context.Context, trackingBlind string) ([]entities.CourierShipmentRecord, error) {
	var rows []courierShipmentBunModel
	err := r.db.NewSelect().
		Model(&rows).
		ColumnExpr(shipmentSelectCols).
		Join("LEFT JOIN fulfillment.couriers AS cr ON cr.id = cs.courier_id").
		Join("LEFT JOIN fulfillment.courier_services AS csrv ON csrv.id = cs.service_id").
		Where("cs.tracking_number_blind_index = ?", trackingBlind).
		OrderExpr("cs.created_at DESC, cs.id ASC").
		Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("find shipments by tracking blind index: %w", err)
	}
	records := make([]entities.CourierShipmentRecord, 0, len(rows))
	for i := range rows {
		records = append(records, toShipmentEntityRecord(rows[i]))
	}
	return records, nil
}

func (r CourierRepository) OngoingCounts(ctx context.Context) (map[uuid.UUID]int, error) {
	var rows []struct {
		CourierID uuid.UUID `bun:"courier_id"`
		Total     int       `bun:"total"`
	}
	err := r.db.NewSelect().
		TableExpr("fulfillment.courier_shipments AS cs").
		ColumnExpr("cs.courier_id, COUNT(*) AS total").
		Where("cs.courier_id IS NOT NULL").
		Where("cs.current_status <> ?", string(entities.ShipmentStatusDelivered)).
		GroupExpr("cs.courier_id").
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("count ongoing shipments: %w", err)
	}
	counts := make(map[uuid.UUID]int, len(rows))
	for _, row := range rows {
		counts[row.CourierID] = row.Total
	}
	return counts, nil
}

func (r CourierRepository) CreateShipment(ctx context.Context, record entities.CourierShipmentRecord) error {
	return r.CreateShipmentsBatch(ctx, []entities.CourierShipmentRecord{record})
}

func (r CourierRepository) CreateShipmentsBatch(ctx context.Context, records []entities.CourierShipmentRecord) error {
	if len(records) == 0 {
		return nil
	}
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		for _, record := range records {
			row := toShipmentBunModel(record)
			if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
				if strings.Contains(err.Error(), "23505") {
					return fmt.Errorf("%w: nomor resi sudah terdaftar untuk kurir ini", sharedentities.ErrConflict)
				}
				return fmt.Errorf("insert courier shipment: %w", err)
			}
			if err := insertShipmentPackages(ctx, tx, row.ID, record.Packages); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r CourierRepository) UpdateShipmentStatus(ctx context.Context, shipmentID uuid.UUID, status entities.ShipmentStatus) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var row courierShipmentBunModel
		err := tx.NewSelect().
			Model(&row).
			Where("cs.id = ?", shipmentID).
			For("UPDATE").
			Scan(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock shipment: %w", err)
		}
		res, err := tx.NewUpdate().
			Model((*courierShipmentBunModel)(nil)).
			Set("current_status = ?", string(status)).
			Set("current_status_at = NOW()").
			Set("delivered_at = CASE WHEN ? = 'delivered' THEN COALESCE(delivered_at, NOW()) ELSE delivered_at END", string(status)).
			Set("updated_at = NOW()").
			Where("id = ?", shipmentID).
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("update shipment status: %w", err)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return sharedentities.ErrNotFound
		}
		if _, err := tx.NewUpdate().
			Model((*courierShipmentPackageBunModel)(nil)).
			Set("current_status = ?", string(status)).
			Set("updated_at = NOW()").
			Where("shipment_id = ?", shipmentID).
			Where("current_status <> ?", string(entities.ShipmentStatusDelivered)).
			Exec(ctx); err != nil {
			return fmt.Errorf("sync package status: %w", err)
		}
		return nil
	})
}

func (r CourierRepository) UpdatePackageStatus(ctx context.Context, shipmentID uuid.UUID, packageID uuid.UUID, status entities.ShipmentStatus) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var row courierShipmentPackageBunModel
		err := tx.NewSelect().
			Model(&row).
			Where("csp.id = ?", packageID).
			Where("csp.shipment_id = ?", shipmentID).
			For("UPDATE").
			Scan(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock shipment package: %w", err)
		}
		res, err := tx.NewUpdate().
			Model((*courierShipmentPackageBunModel)(nil)).
			Set("current_status = ?", string(status)).
			Set("updated_at = NOW()").
			Where("id = ?", packageID).
			Where("shipment_id = ?", shipmentID).
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("update package status: %w", err)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return sharedentities.ErrNotFound
		}
		return nil
	})
}

func (r CourierRepository) UpdateShipmentReceipt(ctx context.Context, shipmentID uuid.UUID, trackingNumberEnc, trackingBlindIdx, receiptPhotosEnc string) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var row courierShipmentBunModel
		err := tx.NewSelect().
			Model(&row).
			Where("cs.id = ?", shipmentID).
			For("UPDATE").
			Scan(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock shipment: %w", err)
		}
		res, err := tx.NewUpdate().
			Model((*courierShipmentBunModel)(nil)).
			Set("tracking_number_enc = ?", trackingNumberEnc).
			Set("tracking_number_blind_index = ?", trackingBlindIdx).
			Set("receipt_photos_enc = ?", receiptPhotosEnc).
			Set("updated_at = NOW()").
			Where("id = ?", shipmentID).
			Exec(ctx)
		if err != nil {
			if strings.Contains(err.Error(), "23505") {
				return fmt.Errorf("%w: nomor resi sudah terdaftar untuk kurir ini", sharedentities.ErrConflict)
			}
			return fmt.Errorf("update shipment receipt: %w", err)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return sharedentities.ErrNotFound
		}
		return nil
	})
}

func (r CourierRepository) ListServicesByCourier(ctx context.Context, courierID uuid.UUID) ([]entities.CourierServiceRecord, error) {
	var rows []courierServiceBunModel
	err := r.db.NewSelect().
		Model(&rows).
		Where("csrv.courier_id = ?", courierID).
		OrderExpr("csrv.service_type ASC, csrv.code ASC").
		Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("list courier services: %w", err)
	}
	out := make([]entities.CourierServiceRecord, 0, len(rows))
	for i := range rows {
		out = append(out, toServiceEntityRecord(rows[i]))
	}
	return out, nil
}

func (r CourierRepository) FindServiceByID(ctx context.Context, serviceID uuid.UUID) (entities.CourierServiceRecord, error) {
	var row courierServiceBunModel
	err := r.db.NewSelect().
		Model(&row).
		Where("csrv.id = ?", serviceID).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.CourierServiceRecord{}, sharedentities.ErrNotFound
		}
		return entities.CourierServiceRecord{}, fmt.Errorf("find courier service by id: %w", err)
	}
	rec := toServiceEntityRecord(row)
	return rec, nil
}

func (r CourierRepository) CreateService(ctx context.Context, record entities.CourierServiceRecord) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		row := toServiceBunModel(record)
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			if strings.Contains(err.Error(), "23505") {
				return fmt.Errorf("%w: kode layanan sudah digunakan untuk kurir ini", sharedentities.ErrConflict)
			}
			return fmt.Errorf("insert courier service: %w", err)
		}
		return nil
	})
}

func (r CourierRepository) UpdateService(ctx context.Context, record entities.CourierServiceRecord) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var row courierServiceBunModel
		err := tx.NewSelect().
			Model(&row).
			Where("csrv.id = ?", record.ID).
			Where("csrv.courier_id = ?", record.CourierID).
			For("UPDATE").
			Scan(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock courier service: %w", err)
		}
		res, err := tx.NewUpdate().
			Model((*courierServiceBunModel)(nil)).
			Set("code = ?", record.Code).
			Set("name = ?", record.Name).
			Set("service_type = ?", string(record.ServiceType)).
			Set("sla_min_days = ?", record.SLAMinDays).
			Set("sla_max_days = ?", record.SLAMaxDays).
			Set("sla_label = ?", record.SLALabel).
			Set("status = ?", string(record.Status)).
			Set("description = ?", record.Description).
			Set("updated_at = NOW()").
			Where("id = ?", record.ID).
			Where("courier_id = ?", record.CourierID).
			Exec(ctx)
		if err != nil {
			if strings.Contains(err.Error(), "23505") {
				return fmt.Errorf("%w: kode layanan sudah digunakan untuk kurir ini", sharedentities.ErrConflict)
			}
			return fmt.Errorf("update courier service: %w", err)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return sharedentities.ErrNotFound
		}
		return nil
	})
}

func (r CourierRepository) UpdateServiceStatus(ctx context.Context, courierID uuid.UUID, serviceID uuid.UUID, status entities.CourierStatus) (entities.CourierServiceRecord, error) {
	var updated courierServiceBunModel
	if err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var row courierServiceBunModel
		err := tx.NewSelect().
			Model(&row).
			Where("csrv.id = ?", serviceID).
			Where("csrv.courier_id = ?", courierID).
			For("UPDATE").
			Scan(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return sharedentities.ErrNotFound
			}
			return fmt.Errorf("lock courier service: %w", err)
		}
		res, err := tx.NewUpdate().
			Model((*courierServiceBunModel)(nil)).
			Set("status = ?", string(status)).
			Set("updated_at = NOW()").
			Where("id = ?", serviceID).
			Where("courier_id = ?", courierID).
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("update courier service status: %w", err)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return sharedentities.ErrNotFound
		}
		if err := tx.NewSelect().
			Model(&row).
			Where("csrv.id = ?", serviceID).
			Scan(ctx); err != nil {
			return fmt.Errorf("re-read courier service: %w", err)
		}
		updated = row
		return nil
	}); err != nil {
		return entities.CourierServiceRecord{}, err
	}
	rec := toServiceEntityRecord(updated)
	return rec, nil
}

func insertShipmentPackages(ctx context.Context, tx bun.Tx, shipmentID uuid.UUID, records []entities.CourierShipmentPackageRecord) error {
	if len(records) == 0 {
		return nil
	}
	rows := make([]courierShipmentPackageBunModel, 0, len(records))
	for _, rec := range records {
		rows = append(rows, courierShipmentPackageBunModel{
			ID:                   rec.ID,
			ShipmentID:           shipmentID,
			PackageNumber:        rec.PackageNumber,
			PackageCode:          rec.PackageCode,
			SubTrackingNumberEnc: rec.SubTrackingNumberEnc,
			ContentsSummaryEnc:   rec.ContentsSummaryEnc,
			Quantity:             rec.Quantity,
			WeightGrams:          rec.WeightGrams,
			DimensionsCm:         rec.DimensionsCm,
			CurrentStatus:        string(rec.CurrentStatus),
			CreatedAt:            rec.CreatedAt,
			UpdatedAt:            rec.UpdatedAt,
		})
	}
	if _, err := tx.NewInsert().Model(&rows).Exec(ctx); err != nil {
		return fmt.Errorf("insert shipment packages: %w", err)
	}
	return nil
}

func toCourierBunModel(rec entities.CourierRecord) courierBunModel {
	provider := rec.Provider
	if provider == "" {
		provider = "internal"
	}
	return courierBunModel{
		ID:                     rec.ID,
		Code:                   rec.Code,
		Name:                   rec.Name,
		Type:                   string(rec.Type),
		Status:                 string(rec.Status),
		Provider:               provider,
		ExternalCourierCode:    rec.ExternalCourierCode,
		LogoURL:                rec.LogoURL,
		APIBaseURL:             rec.APIBaseURL,
		APIKeyEnc:              rec.APIKeyEnc,
		APISecretEnc:           rec.APISecretEnc,
		PICNameEnc:             rec.PICNameEnc,
		ContactEmailEnc:        rec.ContactEmailEnc,
		ContactPhoneEnc:        rec.ContactPhoneEnc,
		ContactPhoneBlindIndex: rec.ContactPhoneBlindIndex,
		EncryptedDEK:           rec.EncryptedDEK,
		KEKVersion:             rec.KEKVersion,
		CreatedAt:              rec.CreatedAt,
		UpdatedAt:              rec.UpdatedAt,
	}
}

func toCourierEntityRecord(row courierBunModel) entities.CourierRecord {
	services := make([]entities.CourierServiceRecord, 0, len(row.Services))
	for i := range row.Services {
		services = append(services, toServiceEntityRecord(row.Services[i]))
	}
	return entities.CourierRecord{
		ID:                     row.ID,
		Code:                   row.Code,
		Name:                   row.Name,
		Type:                   entities.CourierType(row.Type),
		Status:                 entities.CourierStatus(row.Status),
		Provider:               row.Provider,
		ExternalCourierCode:    row.ExternalCourierCode,
		LogoURL:                row.LogoURL,
		APIBaseURL:             row.APIBaseURL,
		APIKeyEnc:              row.APIKeyEnc,
		APISecretEnc:           row.APISecretEnc,
		PICNameEnc:             row.PICNameEnc,
		ContactEmailEnc:        row.ContactEmailEnc,
		ContactPhoneEnc:        row.ContactPhoneEnc,
		ContactPhoneBlindIndex: row.ContactPhoneBlindIndex,
		EncryptedDEK:           row.EncryptedDEK,
		KEKVersion:             row.KEKVersion,
		Services:               services,
		CreatedAt:              row.CreatedAt,
		UpdatedAt:              row.UpdatedAt,
		DeletedAt:              row.DeletedAt,
	}
}

func toServiceBunModel(rec entities.CourierServiceRecord) courierServiceBunModel {
	extStatus := rec.ExternalStatus
	if extStatus == "" {
		extStatus = "unknown"
	}
	return courierServiceBunModel{
		ID:                  rec.ID,
		CourierID:           rec.CourierID,
		Code:                rec.Code,
		Name:                rec.Name,
		ServiceType:         string(rec.ServiceType),
		SLAMinDays:          rec.SLAMinDays,
		SLAMaxDays:          rec.SLAMaxDays,
		SLALabel:            rec.SLALabel,
		Status:              string(rec.Status),
		Description:         rec.Description,
		IntegrationProvider: rec.IntegrationProvider,
		ExternalCourierCode: rec.ExternalCourierCode,
		ExternalServiceCode: rec.ExternalServiceCode,
		ExternalStatus:      extStatus,
		ExternalVerifiedAt:  rec.ExternalVerifiedAt,
		CreatedAt:           rec.CreatedAt,
		UpdatedAt:           rec.UpdatedAt,
	}
}

func toServiceEntityRecord(row courierServiceBunModel) entities.CourierServiceRecord {
	return entities.CourierServiceRecord{
		ID:                  row.ID,
		CourierID:           row.CourierID,
		Code:                row.Code,
		Name:                row.Name,
		ServiceType:         entities.CourierServiceType(row.ServiceType),
		SLAMinDays:          row.SLAMinDays,
		SLAMaxDays:          row.SLAMaxDays,
		SLALabel:            row.SLALabel,
		Status:              entities.CourierStatus(row.Status),
		Description:         row.Description,
		IntegrationProvider: row.IntegrationProvider,
		ExternalCourierCode: row.ExternalCourierCode,
		ExternalServiceCode: row.ExternalServiceCode,
		ExternalStatus:      row.ExternalStatus,
		ExternalVerifiedAt:  row.ExternalVerifiedAt,
		CreatedAt:           row.CreatedAt,
		UpdatedAt:           row.UpdatedAt,
		DeletedAt:           row.DeletedAt,
	}
}

func toShipmentBunModel(rec entities.CourierShipmentRecord) courierShipmentBunModel {
	delMethod := string(rec.DeliveryMethod)
	if delMethod == "" {
		delMethod = string(entities.DeliveryThirdPartyCourier)
	}
	return courierShipmentBunModel{
		ID:                     rec.ID,
		CourierID:              rec.CourierID,
		CourierCode:            rec.CourierCode,
		CourierName:            rec.CourierName,
		ServiceID:              rec.ServiceID,
		ServiceCode:            rec.ServiceCode,
		ServiceName:            rec.ServiceName,
		ServiceType:            string(rec.ServiceType),
		DeliveryMethod:         delMethod,
		ShippingCost:           rec.ShippingCost,
		OrderNumber:            rec.OrderNumber,
		RecipientNameEnc:       rec.RecipientNameEnc,
		RecipientAddressEnc:    rec.RecipientAddressEnc,
		RecipientPhoneEnc:      rec.RecipientPhoneEnc,
		DestinationEnc:         rec.DestinationEnc,
		TrackingNumberEnc:      rec.TrackingNumberEnc,
		TrackingNumberBlindIdx: rec.TrackingNumberBlindIdx,
		CourierProvider:        rec.CourierProvider,
		CourierExternalCode:    rec.CourierExternalCode,
		ServiceProvider:        rec.ServiceProvider,
		ServiceExternalCode:    rec.ServiceExternalCode,
		ReceiptPhotosEnc:       rec.ReceiptPhotosEnc,
		NotesEnc:               rec.NotesEnc,
		CurrentStatus:          string(rec.CurrentStatus),
		CurrentStatusAt:        rec.CurrentStatusAt,
		ShippedAt:              rec.ShippedAt,
		EncryptedDEK:           rec.EncryptedDEK,
		KEKVersion:             rec.KEKVersion,
		CreatedAt:              rec.CreatedAt,
		UpdatedAt:              rec.UpdatedAt,
	}
}

func toShipmentEntityRecord(row courierShipmentBunModel) entities.CourierShipmentRecord {
	packages := make([]entities.CourierShipmentPackageRecord, 0, len(row.Packages))
	for _, pkg := range row.Packages {
		packages = append(packages, toPackageEntityRecord(pkg))
	}
	return entities.CourierShipmentRecord{
		ID:                     row.ID,
		CourierID:              row.CourierID,
		CourierCode:            row.CourierCode,
		CourierName:            row.CourierName,
		ServiceID:              row.ServiceID,
		ServiceCode:            row.ServiceCode,
		ServiceName:            row.ServiceName,
		ServiceType:            entities.CourierServiceType(row.ServiceType),
		DeliveryMethod:         entities.DeliveryMethod(row.DeliveryMethod),
		ShippingCost:           row.ShippingCost,
		OrderNumber:            row.OrderNumber,
		RecipientNameEnc:       row.RecipientNameEnc,
		RecipientAddressEnc:    row.RecipientAddressEnc,
		RecipientPhoneEnc:      row.RecipientPhoneEnc,
		DestinationEnc:         row.DestinationEnc,
		TrackingNumberEnc:      row.TrackingNumberEnc,
		TrackingNumberBlindIdx: row.TrackingNumberBlindIdx,
		CourierProvider:        row.CourierProvider,
		CourierExternalCode:    row.CourierExternalCode,
		ServiceProvider:        row.ServiceProvider,
		ServiceExternalCode:    row.ServiceExternalCode,
		ReceiptPhotosEnc:       row.ReceiptPhotosEnc,
		NotesEnc:               row.NotesEnc,
		CurrentStatus:          entities.ShipmentStatus(row.CurrentStatus),
		CurrentStatusAt:        row.CurrentStatusAt,
		ShippedAt:              row.ShippedAt,
		EncryptedDEK:           row.EncryptedDEK,
		KEKVersion:             row.KEKVersion,
		Packages:               packages,
		CreatedAt:              row.CreatedAt,
		UpdatedAt:              row.UpdatedAt,
	}
}

func toPackageEntityRecord(row courierShipmentPackageBunModel) entities.CourierShipmentPackageRecord {
	return entities.CourierShipmentPackageRecord{
		ID:                   row.ID,
		ShipmentID:           row.ShipmentID,
		PackageNumber:        row.PackageNumber,
		PackageCode:          row.PackageCode,
		SubTrackingNumberEnc: row.SubTrackingNumberEnc,
		ContentsSummaryEnc:   row.ContentsSummaryEnc,
		Quantity:             row.Quantity,
		WeightGrams:          row.WeightGrams,
		DimensionsCm:         row.DimensionsCm,
		CurrentStatus:        entities.ShipmentStatus(row.CurrentStatus),
		CreatedAt:            row.CreatedAt,
		UpdatedAt:            row.UpdatedAt,
	}
}
