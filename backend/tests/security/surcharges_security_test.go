package security_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	infrahttp "github.com/hikuga/sewerp/backend/internal/infrastructure/http"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/storages"
	assetctl "github.com/hikuga/sewerp/backend/internal/modules/assets/controller"
	assetmodel "github.com/hikuga/sewerp/backend/internal/modules/assets/model"
	assetrepo "github.com/hikuga/sewerp/backend/internal/modules/assets/repositories"
	assetuc "github.com/hikuga/sewerp/backend/internal/modules/assets/usecases"
	"github.com/hikuga/sewerp/backend/internal/modules/customers/controller"
	"github.com/hikuga/sewerp/backend/internal/modules/customers/model"
	"github.com/hikuga/sewerp/backend/internal/modules/customers/repositories"
	"github.com/hikuga/sewerp/backend/internal/modules/customers/usecases"
	plctl "github.com/hikuga/sewerp/backend/internal/modules/pricelists/controller"
	plmodel "github.com/hikuga/sewerp/backend/internal/modules/pricelists/model"
	plrepo "github.com/hikuga/sewerp/backend/internal/modules/pricelists/repositories"
	pluc "github.com/hikuga/sewerp/backend/internal/modules/pricelists/usecases"
	srgctl "github.com/hikuga/sewerp/backend/internal/modules/surcharges/controller"
	srgmodel "github.com/hikuga/sewerp/backend/internal/modules/surcharges/model"
	srgrepo "github.com/hikuga/sewerp/backend/internal/modules/surcharges/repositories"
	srguc "github.com/hikuga/sewerp/backend/internal/modules/surcharges/usecases"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

func TestSurchargesSecurityAndEncryption(t *testing.T) {
	_, db, envelope, cleanup := setupSecurityApp(t)
	defer cleanup()

	cfg, err := config.Load()
	require.NoError(t, err)
	validator := sharedmodel.NewStrictValidator()
	idempRepo := repositories.NewIdempotencyRepository(db)
	custRepo := repositories.NewCustomerRepository(db)
	custUC := usecases.NewCustomerUsecase(custRepo, envelope, cfg.BlindIndexKey)
	custCtl := controller.NewCustomerController(custUC, model.NewCustomerModelConnector(), validator)
	srgRepo := srgrepo.NewSurchargeRepository(db)
	srgUC := srguc.NewSurchargeUsecase(srgRepo, envelope)
	srgCtl := srgctl.NewSurchargeController(srgUC, srgmodel.NewSurchargeModelConnector(), validator)
	app := infrahttp.NewFiberApp(cfg)
	infrahttp.RegisterCustomerRoutes(app, custCtl, idempRepo)
	infrahttp.RegisterSurchargeRoutes(app, srgCtl, idempRepo)

	k1, _ := uuid.NewV7()
	payload := []byte(`{"name":"Sec Surcharge","scope":"per_size","amount":98765,"description":"Secret enterprise surcharge","status":"active"}`)
	resp, raw := sendRaw(t, app, http.MethodPost, "/api/v1/crm/surcharges", "application/json", payload, map[string]string{
		"Idempotency-Key": k1.String(),
	})
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(raw))

	var env struct{ Data srgmodel.SurchargeResponse }
	require.NoError(t, json.Unmarshal(raw, &env))
	defer func() {
		_, _ = sendRaw(t, app, http.MethodDelete, "/api/v1/crm/surcharges/"+env.Data.ID, "", nil, nil)
	}()

	// 1. Zero plaintext amount or description in PostgreSQL
	var row struct {
		AmountEnc      string `bun:"amount_enc"`
		DescriptionEnc string `bun:"description_enc"`
		EncryptedDEK   string `bun:"encrypted_dek"`
	}
	err = db.NewSelect().TableExpr("crm.surcharges").Column("amount_enc", "description_enc", "encrypted_dek").Where("id = ?", env.Data.ID).Scan(context.Background(), &row)
	require.NoError(t, err)
	require.NotContains(t, row.AmountEnc, "98765")
	require.NotContains(t, row.DescriptionEnc, "Secret enterprise")

	// 2. Ciphertext tamper & AAD swap detection
	dek, err := envelope.UnwrapDEK(row.EncryptedDEK, 1, env.Data.ID)
	require.NoError(t, err)
	defer crypto.ZeroBytes(dek)
	_, err = envelope.DecryptField(dek, "AAAA"+row.AmountEnc[4:], env.Data.ID+":surcharge:amount")
	require.ErrorIs(t, err, crypto.ErrInvalidCiphertext)
	_, err = envelope.DecryptField(dek, row.AmountEnc, env.Data.ID+":surcharge:description")
	require.ErrorIs(t, err, crypto.ErrInvalidCiphertext)

	// 3. Unknown field, SQLi, missing Idempotency-Key
	k2, _ := uuid.NewV7()
	rUnk, _ := sendRaw(t, app, http.MethodPost, "/api/v1/crm/surcharges", "application/json", []byte(`{"name":"X","scope":"per_size","amount":100,"status":"active","is_admin":true}`), map[string]string{"Idempotency-Key": k2.String()})
	require.Equal(t, http.StatusUnprocessableEntity, rUnk.StatusCode)

	rMiss, _ := sendRaw(t, app, http.MethodPost, "/api/v1/crm/surcharges", "application/json", payload, nil)
	require.Equal(t, http.StatusBadRequest, rMiss.StatusCode)

	rSQLi, _ := sendRaw(t, app, http.MethodGet, "/api/v1/crm/surcharges?sort_by=amount;DROP%20TABLE%20crm.surcharges", "", nil, nil)
	require.Equal(t, http.StatusUnprocessableEntity, rSQLi.StatusCode)

	// Unused imports guard
	_ = storages.ErrInvalidKey
	_ = plctl.NewPriceListController
	_ = plmodel.NewPriceListModelConnector
	_ = plrepo.NewPriceListRepository
	_ = pluc.NewPriceListUsecase
	_ = assetctl.NewAssetController
	_ = assetmodel.NewAssetModelConnector
	_ = assetrepo.NewAssetRepository
	_ = assetuc.NewAssetUsecase
	_ = bytes.Equal
}
