package security_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/database"
	infrahttp "github.com/hikuga/sewerp/backend/internal/infrastructure/http"
	curctl "github.com/hikuga/sewerp/backend/internal/modules/couriers/controller"
	curentities "github.com/hikuga/sewerp/backend/internal/modules/couriers/entities"
	curmodel "github.com/hikuga/sewerp/backend/internal/modules/couriers/model"
	currepo "github.com/hikuga/sewerp/backend/internal/modules/couriers/repositories"
	curuc "github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
	custctl "github.com/hikuga/sewerp/backend/internal/modules/customers/controller"
	custmodel "github.com/hikuga/sewerp/backend/internal/modules/customers/model"
	custrepo "github.com/hikuga/sewerp/backend/internal/modules/customers/repositories"
	custuc "github.com/hikuga/sewerp/backend/internal/modules/customers/usecases"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

func setupCourierSecurityApp(t *testing.T) (*bun.DB, config.Config, crypto.EnvelopeCrypto, func()) {
	t.Helper()
	_, db, envelope, cleanup := setupSecurityApp(t)
	cfg, err := config.Load()
	require.NoError(t, err)
	return db, cfg, envelope, cleanup
}

func TestCouriersEncryptionAtRest(t *testing.T) {
	db, cfg, envelope, cleanup := setupCourierSecurityApp(t)
	defer cleanup()

	repo := currepo.NewCourierRepository(db)
	uc := curuc.NewCourierUsecase(repo, envelope, cfg.BlindIndexKey)
	require.NoError(t, database.SeedCouriers(context.Background(), db, uc))
	createSecurityShipmentFixture(t, db, uc)

	ctx := context.Background()

	// 1. Courier master: zero plaintext credentials/PII in PostgreSQL
	var courierRow struct {
		APIKeyEnc  string `bun:"api_key_enc"`
		APISecEnc  string `bun:"api_secret_enc"`
		PICNameEnc string `bun:"pic_name_enc"`
		PhoneEnc   string `bun:"contact_phone_enc"`
	}
	err := db.NewSelect().
		TableExpr("fulfillment.couriers").
		Column("api_key_enc", "api_secret_enc", "pic_name_enc", "contact_phone_enc").
		Where("code = 'JNE'").
		Scan(ctx, &courierRow)
	require.NoError(t, err)
	require.NotContains(t, courierRow.APIKeyEnc, "sk_jne_seed_0001")
	require.NotContains(t, courierRow.APISecEnc, "ss_jne_seed_0001")
	require.NotContains(t, courierRow.PICNameEnc, "Rina Kartika")
	require.NotContains(t, courierRow.PhoneEnc, "021-29278888")

	// 2. Shipment PII: recipient/destination/tracking never plaintext
	var shipRow struct {
		ID           uuid.UUID `bun:"id"`
		RecipientEnc string    `bun:"recipient_name_enc"`
		DestEnc      string    `bun:"destination_enc"`
		TrackEnc     string    `bun:"tracking_number_enc"`
		EncDEK       string    `bun:"encrypted_dek"`
	}
	err = db.NewSelect().
		TableExpr("fulfillment.courier_shipments AS cs").
		Join("JOIN fulfillment.couriers AS cr ON cr.id = cs.courier_id").
		Column("cs.id", "cs.recipient_name_enc", "cs.destination_enc", "cs.tracking_number_enc", "cs.encrypted_dek").
		Where("cr.code = 'JNE'").
		OrderExpr("cs.shipped_at DESC").
		Limit(1).
		Scan(ctx, &shipRow)
	require.NoError(t, err)
	require.NotContains(t, shipRow.RecipientEnc, "Toko Kaos Kita")
	require.NotContains(t, shipRow.DestEnc, "Bandung")
	require.NotContains(t, shipRow.TrackEnc, "JNE2606123456")

	// 3. Tampering ciphertext -> GCM auth failure
	dek, err := envelope.UnwrapDEK(shipRow.EncDEK, 1, shipRow.ID.String())
	require.NoError(t, err)
	defer crypto.ZeroBytes(dek)

	tampered := "AAAA" + shipRow.TrackEnc[4:]
	_, err = envelope.DecryptField(dek, tampered, shipRow.ID.String()+":tracking_number")
	require.ErrorIs(t, err, crypto.ErrInvalidCiphertext)

	// 4. Column swap (wrong AAD) -> GCM auth failure
	_, err = envelope.DecryptField(dek, shipRow.TrackEnc, shipRow.ID.String()+":recipient_name")
	require.ErrorIs(t, err, crypto.ErrInvalidCiphertext)

	// 5. Wrong KEK -> GCM auth failure
	wrongEnv, err := crypto.NewEnvelopeCrypto(map[int16][]byte{1: []byte("wrong-kek-wrong-kek-wrong-kek-xx")}, 1)
	require.NoError(t, err)
	_, err = wrongEnv.UnwrapDEK(shipRow.EncDEK, 1, shipRow.ID.String())
	require.ErrorIs(t, err, crypto.ErrInvalidCiphertext)
}

func TestCouriersSecurityHardening(t *testing.T) {
	db, cfg, envelope, cleanup := setupCourierSecurityApp(t)
	defer cleanup()

	repo := currepo.NewCourierRepository(db)
	uc := curuc.NewCourierUsecase(repo, envelope, cfg.BlindIndexKey)
	require.NoError(t, database.SeedCouriers(context.Background(), db, uc))

	validator := sharedmodel.NewStrictValidator()
	idempRepo := custrepo.NewIdempotencyRepository(db)
	custRepo := custrepo.NewCustomerRepository(db)
	custUC := custuc.NewCustomerUsecase(custRepo, envelope, cfg.BlindIndexKey)
	custCtl := custctl.NewCustomerController(custUC, custmodel.NewCustomerModelConnector(), validator)
	curController := curctl.NewCourierController(uc, curmodel.NewCourierModelConnector(), validator)
	app := infrahttp.NewFiberApp(cfg)
	infrahttp.RegisterCustomerRoutes(app, custCtl, idempRepo)
	infrahttp.RegisterCourierRoutes(app, curController, idempRepo)

	jneID := seedCourierIDByCodeSecurity(t, db, "JNE")
	const base = "/api/v1/fulfillment/couriers"

	// 1. SQLi in search -> parameterized, returns 200/422 but never 500
	respSQLi, rawSQLi := sendRaw(t, app, http.MethodGet, base+"?search=%27%3BDROP%20TABLE%20fulfillment.couriers%3B--", "", nil, nil)
	require.NotEqual(t, http.StatusInternalServerError, respSQLi.StatusCode, string(rawSQLi))

	// 2. SQLi in sort_by -> rejected by whitelist validator
	respSortSQLi, _ := sendRaw(t, app, http.MethodGet, base+"?sort_by=code;DROP%20TABLE%20fulfillment.couriers", "", nil, nil)
	require.Equal(t, http.StatusUnprocessableEntity, respSortSQLi.StatusCode)

	// 3. Unknown query param -> 422
	respAdmin, rawAdmin := sendRaw(t, app, http.MethodGet, base+"?admin=true", "", nil, nil)
	t.Logf("ADMIN status=%d body=%q", respAdmin.StatusCode, string(rawAdmin))
	require.Equal(t, http.StatusUnprocessableEntity, respAdmin.StatusCode)

	// 4. Invalid UUID on detail -> 422
	respBadID, _ := sendRaw(t, app, http.MethodGet, base+"/'OR1=1--", "", nil, nil)
	require.Equal(t, http.StatusUnprocessableEntity, respBadID.StatusCode)

	// 5. Unknown field on PATCH status -> 422 (mass-assignment rejection)
	body := `{"status":"active","is_admin":true}`
	respUnknown, _ := sendRaw(t, app, http.MethodPatch, base+"/"+jneID+"/status", "application/json", []byte(body), nil)
	require.Equal(t, http.StatusUnprocessableEntity, respUnknown.StatusCode)

	// 6. Unsupported content type on PATCH status -> 415
	respCT, _ := sendRaw(t, app, http.MethodPatch, base+"/"+jneID+"/status", "text/plain", []byte(`status=active`), nil)
	require.Equal(t, http.StatusUnsupportedMediaType, respCT.StatusCode)

	// 7. Oversized JSON payload -> 413 (1MB JSON guard)
	huge := `{"status":"` + strings.Repeat("a", 1100*1024) + `"}`
	respHuge, _ := sendRaw(t, app, http.MethodPatch, base+"/"+jneID+"/status", "application/json", []byte(huge), nil)
	require.Equal(t, http.StatusRequestEntityTooLarge, respHuge.StatusCode)

	// 8. Table must still exist after injection attempts
	var count int
	require.NoError(t, db.NewSelect().TableExpr("fulfillment.couriers").ColumnExpr("COUNT(*)").Scan(context.Background(), &count))
	require.GreaterOrEqual(t, count, 8)

	// 9. Status toggle still works after hardening checks
	respToggle, rawToggle := sendRaw(t, app, http.MethodPatch, base+"/"+jneID+"/status", "application/json", []byte(`{"status":"inactive"}`), nil)
	require.Equal(t, http.StatusOK, respToggle.StatusCode, string(rawToggle))
	var env struct {
		Data curmodel.CourierResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rawToggle, &env))
	require.Equal(t, "inactive", env.Data.Status)
	respRestore, _ := sendRaw(t, app, http.MethodPatch, base+"/"+jneID+"/status", "application/json", []byte(`{"status":"active"}`), nil)
	require.Equal(t, http.StatusOK, respRestore.StatusCode)
}

func seedCourierIDByCodeSecurity(t *testing.T, db *bun.DB, code string) string {
	t.Helper()
	var row struct {
		ID uuid.UUID `bun:"id"`
	}
	err := db.NewSelect().
		TableExpr("fulfillment.couriers").
		Column("id").
		Where("code = ?", code).
		Scan(context.Background(), &row)
	require.NoError(t, err)
	return row.ID.String()
}

func createSecurityShipmentFixture(t *testing.T, db *bun.DB, uc curuc.CourierUsecase) {
	t.Helper()
	var row struct {
		ID uuid.UUID `bun:"id"`
	}
	require.NoError(t, db.NewSelect().TableExpr("fulfillment.couriers").Column("id").Where("code = 'JNE'").Scan(context.Background(), &row))
	_, err := db.NewDelete().Table("fulfillment.courier_shipments").
		Where("order_number = ?", "ORDIDLMT32II").Exec(context.Background())
	require.NoError(t, err)
	shippedAt, _ := time.Parse(time.RFC3339, "2026-12-03T16:00:00+07:00")
	_, err = uc.CreateShipment(context.Background(), curentities.CourierShipment{
		CourierID: &row.ID, DeliveryMethod: curentities.DeliveryThirdPartyCourier,
		OrderNumber: "ORDIDLMT32II", RecipientName: "Toko Kaos Kita", Destination: "Bandung",
		TrackingNumber: "JNE2606123456", CurrentStatus: curentities.ShipmentStatusShipped,
		ShippedAt: shippedAt, CurrentStatusAt: shippedAt, ShippingCost: 10000,
		ReceiptPhotos: []curentities.ShipmentReceiptPhoto{{FileName: "resi.webp", MimeType: "image/webp", URL: "/x", SizeBytes: 100}},
		Packages:      []curentities.CourierShipmentPackage{{PackageNumber: 1, PackageCode: "KOLI-1", ContentsSummary: "Paket", Quantity: 1, WeightGrams: 1000, CurrentStatus: curentities.ShipmentStatusShipped}},
	})
	require.NoError(t, err)
}
