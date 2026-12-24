package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/modules/couriers/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

type biteshipSettingsBunModel struct {
	bun.BaseModel `bun:"table:fulfillment.biteship_settings,alias:bs"`

	ID              int16      `bun:"id,pk"`
	SettingsEnc     string     `bun:"settings_enc"`
	EncryptedDEK    string     `bun:"encrypted_dek"`
	KEKVersion      int16      `bun:"kek_version"`
	UpdatedByUserID *uuid.UUID `bun:"updated_by_user_id,type:uuid"`
	UpdatedAt       time.Time  `bun:"updated_at"`
}

type biteshipQuoteBunModel struct {
	bun.BaseModel `bun:"table:fulfillment.biteship_quotes,alias:bq"`

	ID              uuid.UUID  `bun:"id,pk,type:uuid"`
	OrderID         *uuid.UUID `bun:"order_id,type:uuid"`
	RequestEnc      string     `bun:"request_enc"`
	ResponseEnc     string     `bun:"response_enc"`
	PricingEnc      string     `bun:"pricing_enc"`
	ExpiresAt       time.Time  `bun:"expires_at"`
	CreatedByUserID *uuid.UUID `bun:"created_by_user_id,type:uuid"`
	EncryptedDEK    string     `bun:"encrypted_dek"`
	KEKVersion      int16      `bun:"kek_version"`
	CreatedAt       time.Time  `bun:"created_at"`
}

type biteshipOrderBunModel struct {
	bun.BaseModel `bun:"table:fulfillment.biteship_orders,alias:bo"`

	ID                   uuid.UUID  `bun:"id,pk,type:uuid"`
	OrderID              *uuid.UUID `bun:"order_id,type:uuid"`
	ShipmentID           *uuid.UUID `bun:"shipment_id,type:uuid"`
	ReferenceID          string     `bun:"reference_id"`
	BiteshipOrderIDEnc   string     `bun:"biteship_order_id_enc"`
	BiteshipOrderIDBlind string     `bun:"biteship_order_id_blind_index"`
	TrackingIDEnc        string     `bun:"tracking_id_enc"`
	TrackingIDBlind      string     `bun:"tracking_id_blind_index"`
	WaybillIDEnc         string     `bun:"waybill_id_enc"`
	WaybillIDBlind       string     `bun:"waybill_id_blind_index"`
	StatusEnc            string     `bun:"status_enc"`
	PayloadEnc           string     `bun:"payload_enc"`
	TrackingPayloadEnc   string     `bun:"tracking_payload_enc"`
	TrackingUpdatedAt    *time.Time `bun:"tracking_updated_at"`
	CancelledAt          *time.Time `bun:"cancelled_at"`
	EncryptedDEK         string     `bun:"encrypted_dek"`
	KEKVersion           int16      `bun:"kek_version"`
	CreatedAt            time.Time  `bun:"created_at"`
	UpdatedAt            time.Time  `bun:"updated_at"`
}

type biteshipWebhookBunModel struct {
	bun.BaseModel `bun:"table:fulfillment.biteship_webhook_deliveries,alias:bw"`

	ID              uuid.UUID `bun:"id,pk,type:uuid"`
	DeliveryIDBlind string    `bun:"delivery_id_blind_index"`
	PayloadEnc      string    `bun:"payload_enc"`
	ResultEnc       string    `bun:"result_enc"`
	EncryptedDEK    string    `bun:"encrypted_dek"`
	KEKVersion      int16     `bun:"kek_version"`
	CreatedAt       time.Time `bun:"created_at"`
}

func (r CourierRepository) GetBiteshipSettingsRecord(ctx context.Context) (entities.BiteshipSettingsRecord, bool, error) {
	var row biteshipSettingsBunModel
	err := r.db.NewSelect().Model(&row).Where("bs.id = 1").Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.BiteshipSettingsRecord{}, false, nil
		}
		return entities.BiteshipSettingsRecord{}, false, fmt.Errorf("get biteship settings: %w", err)
	}
	return entities.BiteshipSettingsRecord{
		SettingsEnc: row.SettingsEnc, EncryptedDEK: row.EncryptedDEK, KEKVersion: row.KEKVersion,
		UpdatedByUserID: row.UpdatedByUserID, UpdatedAt: row.UpdatedAt,
	}, true, nil
}

func (r CourierRepository) UpsertBiteshipSettingsRecord(ctx context.Context, rec entities.BiteshipSettingsRecord) error {
	row := biteshipSettingsBunModel{
		ID: 1, SettingsEnc: rec.SettingsEnc, EncryptedDEK: rec.EncryptedDEK,
		KEKVersion: rec.KEKVersion, UpdatedByUserID: rec.UpdatedByUserID, UpdatedAt: rec.UpdatedAt,
	}
	_, err := r.db.NewInsert().Model(&row).
		On("CONFLICT (id) DO UPDATE").
		Set("settings_enc = EXCLUDED.settings_enc").
		Set("encrypted_dek = EXCLUDED.encrypted_dek").
		Set("kek_version = EXCLUDED.kek_version").
		Set("updated_by_user_id = EXCLUDED.updated_by_user_id").
		Set("updated_at = EXCLUDED.updated_at").
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("upsert biteship settings: %w", err)
	}
	return nil
}

func (r CourierRepository) CreateBiteshipQuote(ctx context.Context, rec entities.BiteshipQuoteRecord) error {
	row := biteshipQuoteBunModel{
		ID: rec.ID, OrderID: rec.OrderID, RequestEnc: rec.RequestEnc, ResponseEnc: rec.ResponseEnc,
		PricingEnc: rec.PricingEnc, ExpiresAt: rec.ExpiresAt, CreatedByUserID: rec.CreatedByUserID,
		EncryptedDEK: rec.EncryptedDEK, KEKVersion: rec.KEKVersion, CreatedAt: rec.CreatedAt,
	}
	if _, err := r.db.NewInsert().Model(&row).Exec(ctx); err != nil {
		return fmt.Errorf("insert biteship quote: %w", err)
	}
	return nil
}

func (r CourierRepository) FindBiteshipQuoteByID(ctx context.Context, id uuid.UUID) (entities.BiteshipQuoteRecord, error) {
	var row biteshipQuoteBunModel
	if err := r.db.NewSelect().Model(&row).Where("bq.id = ?", id).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.BiteshipQuoteRecord{}, sharedentities.ErrNotFound
		}
		return entities.BiteshipQuoteRecord{}, fmt.Errorf("find biteship quote: %w", err)
	}
	return entities.BiteshipQuoteRecord{
		ID: row.ID, OrderID: row.OrderID, RequestEnc: row.RequestEnc, ResponseEnc: row.ResponseEnc,
		PricingEnc: row.PricingEnc, ExpiresAt: row.ExpiresAt, CreatedByUserID: row.CreatedByUserID,
		EncryptedDEK: row.EncryptedDEK, KEKVersion: row.KEKVersion, CreatedAt: row.CreatedAt,
	}, nil
}

func (r CourierRepository) CreateBiteshipOrder(ctx context.Context, rec entities.BiteshipOrderRecord) error {
	row := toBiteshipOrderRow(rec)
	if _, err := r.db.NewInsert().Model(&row).Exec(ctx); err != nil {
		return fmt.Errorf("insert biteship order: %w", err)
	}
	return nil
}

func (r CourierRepository) UpdateBiteshipOrder(ctx context.Context, rec entities.BiteshipOrderRecord) error {
	row := toBiteshipOrderRow(rec)
	_, err := r.db.NewUpdate().Model(&row).WherePK().Exec(ctx)
	if err != nil {
		return fmt.Errorf("update biteship order: %w", err)
	}
	return nil
}

func (r CourierRepository) FindBiteshipOrderByID(ctx context.Context, id uuid.UUID) (entities.BiteshipOrderRecord, error) {
	var row biteshipOrderBunModel
	if err := r.db.NewSelect().Model(&row).Where("bo.id = ?", id).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.BiteshipOrderRecord{}, sharedentities.ErrNotFound
		}
		return entities.BiteshipOrderRecord{}, fmt.Errorf("find biteship order: %w", err)
	}
	return toBiteshipOrderEntity(row), nil
}

func (r CourierRepository) FindBiteshipOrderByOrderID(ctx context.Context, orderID uuid.UUID) (entities.BiteshipOrderRecord, error) {
	var row biteshipOrderBunModel
	if err := r.db.NewSelect().Model(&row).Where("bo.order_id = ?", orderID).Order("bo.created_at DESC").Limit(1).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.BiteshipOrderRecord{}, sharedentities.ErrNotFound
		}
		return entities.BiteshipOrderRecord{}, fmt.Errorf("find biteship order by order: %w", err)
	}
	return toBiteshipOrderEntity(row), nil
}

func (r CourierRepository) FindBiteshipOrderByShipmentID(ctx context.Context, shipmentID uuid.UUID) (entities.BiteshipOrderRecord, error) {
	var row biteshipOrderBunModel
	if err := r.db.NewSelect().Model(&row).Where("bo.shipment_id = ?", shipmentID).Order("bo.created_at DESC").Limit(1).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.BiteshipOrderRecord{}, sharedentities.ErrNotFound
		}
		return entities.BiteshipOrderRecord{}, fmt.Errorf("find biteship order by shipment: %w", err)
	}
	return toBiteshipOrderEntity(row), nil
}

func (r CourierRepository) FindBiteshipOrderByBiteshipIDBlind(ctx context.Context, blind string) (entities.BiteshipOrderRecord, error) {
	var row biteshipOrderBunModel
	if err := r.db.NewSelect().Model(&row).Where("bo.biteship_order_id_blind_index = ?", blind).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.BiteshipOrderRecord{}, sharedentities.ErrNotFound
		}
		return entities.BiteshipOrderRecord{}, fmt.Errorf("find biteship order by biteship id: %w", err)
	}
	return toBiteshipOrderEntity(row), nil
}

func (r CourierRepository) FindBiteshipOrderByTrackingBlind(ctx context.Context, blind string) (entities.BiteshipOrderRecord, error) {
	var row biteshipOrderBunModel
	if err := r.db.NewSelect().Model(&row).Where("bo.tracking_id_blind_index = ?", blind).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.BiteshipOrderRecord{}, sharedentities.ErrNotFound
		}
		return entities.BiteshipOrderRecord{}, fmt.Errorf("find biteship order by tracking id: %w", err)
	}
	return toBiteshipOrderEntity(row), nil
}

// InsertBiteshipWebhookDelivery returns false when the delivery was already processed.
func (r CourierRepository) InsertBiteshipWebhookDelivery(ctx context.Context, rec entities.BiteshipWebhookRecord) (bool, error) {
	row := biteshipWebhookBunModel{
		ID: rec.ID, DeliveryIDBlind: rec.DeliveryIDBlind, PayloadEnc: rec.PayloadEnc,
		ResultEnc: rec.ResultEnc, EncryptedDEK: rec.EncryptedDEK, KEKVersion: rec.KEKVersion,
		CreatedAt: rec.CreatedAt,
	}
	res, err := r.db.NewInsert().Model(&row).On("CONFLICT (delivery_id_blind_index) DO NOTHING").Exec(ctx)
	if err != nil {
		return false, fmt.Errorf("insert biteship webhook delivery: %w", err)
	}
	aff, _ := res.RowsAffected()
	return aff > 0, nil
}

func (r CourierRepository) UpsertBiteshipService(ctx context.Context, rec entities.CourierServiceRecord) (entities.CourierServiceRecord, error) {
	now := time.Now().UTC()
	var out courierServiceBunModel
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var existing courierServiceBunModel
		err := tx.NewSelect().Model(&existing).
			Where("csrv.courier_id = ? AND UPPER(csrv.code) = UPPER(?) AND csrv.deleted_at IS NULL", rec.CourierID, rec.Code).
			Scan(ctx)
		if err == nil {
			_, err = tx.NewUpdate().Model((*courierServiceBunModel)(nil)).
				Set("name = ?", rec.Name).Set("service_type = ?", string(rec.ServiceType)).
				Set("sla_min_days = ?", rec.SLAMinDays).Set("sla_max_days = ?", rec.SLAMaxDays).
				Set("sla_label = ?", rec.SLALabel).Set("description = ?", rec.Description).
				Set("integration_provider = ?", rec.IntegrationProvider).
				Set("external_courier_code = ?", rec.ExternalCourierCode).
				Set("external_service_code = ?", rec.ExternalServiceCode).
				Set("updated_at = ?", now).
				Where("id = ?", existing.ID).Exec(ctx)
			if err != nil {
				return fmt.Errorf("update biteship service: %w", err)
			}
			if err := tx.NewSelect().Model(&out).Where("csrv.id = ?", existing.ID).Scan(ctx); err != nil {
				return fmt.Errorf("re-read biteship service: %w", err)
			}
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("find biteship service: %w", err)
		}
		if rec.ID == uuid.Nil {
			id, err := sharedentities.NewUUIDv7()
			if err != nil {
				return err
			}
			rec.ID = id
		}
		rec.Status = entities.CourierStatusActive
		rec.ExternalStatus = "unknown"
		rec.CreatedAt = now
		rec.UpdatedAt = now
		row := toServiceBunModel(rec)
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return fmt.Errorf("insert biteship service: %w", err)
		}
		if err := tx.NewSelect().Model(&out).Where("csrv.id = ?", row.ID).Scan(ctx); err != nil {
			return fmt.Errorf("re-read new biteship service: %w", err)
		}
		return nil
	})
	if err != nil {
		return entities.CourierServiceRecord{}, err
	}
	return toServiceEntityRecord(out), nil
}

func (r CourierRepository) SetBiteshipServiceExternalStatus(ctx context.Context, courierID, serviceID uuid.UUID, status string) (entities.CourierServiceRecord, error) {
	now := time.Now().UTC()
	res, err := r.db.NewUpdate().Model((*courierServiceBunModel)(nil)).
		Set("external_status = ?", status).
		Set("external_verified_at = ?", now).
		Set("updated_at = ?", now).
		Where("id = ? AND courier_id = ?", serviceID, courierID).
		Exec(ctx)
	if err != nil {
		return entities.CourierServiceRecord{}, fmt.Errorf("set biteship service status: %w", err)
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return entities.CourierServiceRecord{}, sharedentities.ErrNotFound
	}
	return r.FindServiceByID(ctx, serviceID)
}

func (r CourierRepository) SetBiteshipCompanyExternalStatus(ctx context.Context, externalCourierCode, status string) error {
	now := time.Now().UTC()
	_, err := r.db.NewUpdate().Model((*courierServiceBunModel)(nil)).
		Set("external_status = ?", status).
		Set("external_verified_at = ?", now).
		Set("updated_at = ?", now).
		Where("integration_provider = 'biteship' AND LOWER(external_courier_code) = LOWER(?)", externalCourierCode).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("set biteship company status: %w", err)
	}
	return nil
}

func (r CourierRepository) ListRoutableBiteshipServices(ctx context.Context) ([]entities.CourierServiceRecord, error) {
	var rows []courierServiceBunModel
	err := r.db.NewSelect().
		Model(&rows).
		Join("JOIN fulfillment.couriers AS cr ON cr.id = csrv.courier_id").
		Where("cr.code = 'BITESHIP' AND cr.deleted_at IS NULL AND cr.status = 'active'").
		Where("csrv.deleted_at IS NULL AND csrv.status = 'active'").
		Where("csrv.integration_provider = 'biteship' AND csrv.external_status = 'active'").
		OrderExpr("csrv.external_courier_code ASC, csrv.name ASC").
		Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("list routable biteship services: %w", err)
	}
	out := make([]entities.CourierServiceRecord, 0, len(rows))
	for _, row := range rows {
		out = append(out, toServiceEntityRecord(row))
	}
	return out, nil
}

func toBiteshipOrderRow(rec entities.BiteshipOrderRecord) biteshipOrderBunModel {
	return biteshipOrderBunModel{
		ID: rec.ID, OrderID: rec.OrderID, ShipmentID: rec.ShipmentID, ReferenceID: rec.ReferenceID,
		BiteshipOrderIDEnc: rec.BiteshipOrderIDEnc, BiteshipOrderIDBlind: rec.BiteshipOrderIDBlind,
		TrackingIDEnc: rec.TrackingIDEnc, TrackingIDBlind: rec.TrackingIDBlind,
		WaybillIDEnc: rec.WaybillIDEnc, WaybillIDBlind: rec.WaybillIDBlind,
		StatusEnc: rec.StatusEnc, PayloadEnc: rec.PayloadEnc, TrackingPayloadEnc: rec.TrackingPayloadEnc,
		TrackingUpdatedAt: rec.TrackingUpdatedAt, CancelledAt: rec.CancelledAt,
		EncryptedDEK: rec.EncryptedDEK, KEKVersion: rec.KEKVersion, CreatedAt: rec.CreatedAt, UpdatedAt: rec.UpdatedAt,
	}
}

func toBiteshipOrderEntity(row biteshipOrderBunModel) entities.BiteshipOrderRecord {
	return entities.BiteshipOrderRecord{
		ID: row.ID, OrderID: row.OrderID, ShipmentID: row.ShipmentID, ReferenceID: row.ReferenceID,
		BiteshipOrderIDEnc: row.BiteshipOrderIDEnc, BiteshipOrderIDBlind: row.BiteshipOrderIDBlind,
		TrackingIDEnc: row.TrackingIDEnc, TrackingIDBlind: row.TrackingIDBlind,
		WaybillIDEnc: row.WaybillIDEnc, WaybillIDBlind: row.WaybillIDBlind,
		StatusEnc: row.StatusEnc, PayloadEnc: row.PayloadEnc, TrackingPayloadEnc: row.TrackingPayloadEnc,
		TrackingUpdatedAt: row.TrackingUpdatedAt, CancelledAt: row.CancelledAt,
		EncryptedDEK: row.EncryptedDEK, KEKVersion: row.KEKVersion, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}
