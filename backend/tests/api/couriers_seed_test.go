package api_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/database"
	curentities "github.com/hikuga/sewerp/backend/internal/modules/couriers/entities"
	currepo "github.com/hikuga/sewerp/backend/internal/modules/couriers/repositories"
	curuc "github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
)

// seedCouriersForTest seeds the courier master plus a small shipment fixture.
// Production no longer seeds dummy shipments.
func seedCouriersForTest(t *testing.T, db *bun.DB, cfg config.Config) {
	t.Helper()
	envelope, err := crypto.NewEnvelopeCrypto(cfg.KEKs, cfg.ActiveKEKVer)
	require.NoError(t, err)
	repo := currepo.NewCourierRepository(db)
	uc := curuc.NewCourierUsecase(repo, envelope, cfg.BlindIndexKey)
	require.NoError(t, database.SeedCouriers(context.Background(), db, uc))
	seedShipmentFixtures(t, uc, db)
}

func seedShipmentFixtures(t *testing.T, uc curuc.CourierUsecase, db *bun.DB) {
	t.Helper()
	var count int
	require.NoError(t, db.NewSelect().TableExpr("fulfillment.courier_shipments").ColumnExpr("COUNT(*)").Scan(context.Background(), &count))
	if count > 0 {
		return
	}
	ids := map[string]uuid.UUID{}
	var rows []struct {
		ID   uuid.UUID `bun:"id"`
		Code string    `bun:"code"`
	}
	require.NoError(t, db.NewSelect().TableExpr("fulfillment.couriers").Column("id", "code").Scan(context.Background(), &rows))
	for _, r := range rows {
		ids[r.Code] = r.ID
	}
	photo := []curentities.ShipmentReceiptPhoto{{FileName: "resi.webp", MimeType: "image/webp", URL: "/api/v1/supporting/assets/seed/view", SizeBytes: 24576}}
	type fixture struct {
		code, order, recipient, destination, tracking string
		cost                                          int64
		status                                        curentities.ShipmentStatus
		shippedAt, statusAt                           string
	}
	fixtures := []fixture{
		{"JNE", "ORDIDLMT32II", "Toko Kaos Kita — Bandung", "Bandung", "JNE2606123456", 145000, curentities.ShipmentStatusShipped, "2026-12-03T16:00:00+07:00", "2026-12-05T10:15:00+07:00"},
		{"JNE", "ORDIDLMS6635", "CV Maju Apparel — Surabaya", "Surabaya", "JNE2606123999", 85000, curentities.ShipmentStatusShipped, "2026-12-02T13:30:00+07:00", "2026-12-06T08:40:00+07:00"},
		{"JNE", "ORDIDLN07V0F", "Ibu Sari — Yogyakarta", "Yogyakarta", "JNE2606130001", 42000, curentities.ShipmentStatusProcessing, "2026-12-06T07:00:00+07:00", "2026-12-06T07:00:00+07:00"},
		{"SCP", "ORDIDLMRJDT4", "Gudang Retail Nusantara — Medan", "Medan", "SCP88123400551", 310000, curentities.ShipmentStatusShipped, "2026-12-01T09:00:00+07:00", "2026-12-05T21:10:00+07:00"},
		{"KLG", "ORDIDLMUM3FJ", "PT Logistik Kereta Sejahtera — Semarang", "Semarang", "KLG2026120007", 220000, curentities.ShipmentStatusShipped, "2026-12-04T17:20:00+07:00", "2026-12-06T05:45:00+07:00"},
		{"GRB", "ORDIDLMVO1I5", "Butik Larissa — Jakarta Selatan", "Jakarta Selatan", "GRB-INST-90211", 35000, curentities.ShipmentStatusDelivered, "2026-12-05T11:30:00+07:00", "2026-12-05T15:05:00+07:00"},
	}
	for _, f := range fixtures {
		shippedAt, _ := time.Parse(time.RFC3339, f.shippedAt)
		statusAt, _ := time.Parse(time.RFC3339, f.statusAt)
		courierID := ids[f.code]
		_, err := uc.CreateShipment(context.Background(), curentities.CourierShipment{
			CourierID: &courierID, DeliveryMethod: curentities.DeliveryThirdPartyCourier,
			ShippingCost: f.cost, OrderNumber: f.order, RecipientName: f.recipient,
			Destination: f.destination, TrackingNumber: f.tracking, ReceiptPhotos: photo,
			CurrentStatus: f.status, CurrentStatusAt: statusAt, ShippedAt: shippedAt,
			Packages: []curentities.CourierShipmentPackage{{PackageNumber: 1, PackageCode: "KOLI-1", ContentsSummary: "Paket", Quantity: 10, WeightGrams: 5000, CurrentStatus: f.status}},
		})
		require.NoError(t, err)
	}
}

// seedCourierIDByCode resolves a seeded courier ID directly from the DB.
func seedCourierIDByCode(t *testing.T, db *bun.DB, code string) string {
	t.Helper()
	var row struct {
		ID uuid.UUID `bun:"id"`
	}
	err := db.NewSelect().TableExpr("fulfillment.couriers").Column("id").Where("code = ?", code).Scan(context.Background(), &row)
	require.NoError(t, err)
	return row.ID.String()
}
