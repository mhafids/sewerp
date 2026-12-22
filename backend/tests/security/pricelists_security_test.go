package security_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	infrahttp "github.com/hikuga/sewerp/backend/internal/infrastructure/http"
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

func TestPriceListsSecurityAndValidation(t *testing.T) {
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
	plRepo := plrepo.NewPriceListRepository(db)
	plUC := pluc.NewPriceListUsecase(plRepo, custRepo, srgRepo, srgUC, envelope, cfg.BlindIndexKey)
	plCtl := plctl.NewPriceListController(plUC, plmodel.NewPriceListModelConnector(), validator)
	app := infrahttp.NewFiberApp(cfg)
	infrahttp.RegisterCustomerRoutes(app, custCtl, idempRepo)
	infrahttp.RegisterSurchargeRoutes(app, srgCtl, idempRepo)
	infrahttp.RegisterPriceListRoutes(app, plCtl, idempRepo)

	// Create Customer + per_order Surcharge
	kc, _ := uuid.NewV7()
	cResp, cRaw := sendRaw(t, app, http.MethodPost, "/api/v1/crm/customers", "application/json", []byte(`{"name":"PT Sec PL","phone":"081234568881","category":"b2b","status":"active","addresses":[{"label":"HQ","recipient_name":"Andi","recipient_phone":"081234568881","street":"Jl. Sec No. 1","city":"Bandung","province":"Jabar","postal_code":"40111","is_default":true}]}`), map[string]string{"Idempotency-Key": kc.String()})
	require.Equal(t, http.StatusCreated, cResp.StatusCode)
	var cEnv struct{ Data model.CustomerResponse }
	require.NoError(t, json.Unmarshal(cRaw, &cEnv))
	defer func() { _, _ = sendRaw(t, app, http.MethodDelete, "/api/v1/crm/customers/"+cEnv.Data.ID, "", nil, nil) }()

	ks, _ := uuid.NewV7()
	sResp, sRaw := sendRaw(t, app, http.MethodPost, "/api/v1/crm/surcharges", "application/json", []byte(`{"name":"Order Fee","scope":"per_order","amount":50000,"status":"active"}`), map[string]string{"Idempotency-Key": ks.String()})
	require.Equal(t, http.StatusCreated, sResp.StatusCode)
	var sEnv struct{ Data srgmodel.SurchargeResponse }
	require.NoError(t, json.Unmarshal(sRaw, &sEnv))
	defer func() {
		_, _ = sendRaw(t, app, http.MethodDelete, "/api/v1/crm/surcharges/"+sEnv.Data.ID, "", nil, nil)
	}()

	// 1. Negative: Reject per_order surcharge (price list items only accept per_size/per_item)
	k1, _ := uuid.NewV7()
	badSrgPayload, _ := json.Marshal(map[string]any{
		"code": "PLSEC001", "customer_id": cEnv.Data.ID, "name": "Sec PL", "status": "active",
		"items": []map[string]any{{"sku": "SEC-01", "item_name": "Kaos", "tiers": []map[string]any{{"min_qty": 1, "unit_price": 77777}}, "description": "Secret spec", "mockups": []any{}, "surcharge_ids": []string{sEnv.Data.ID}}},
	})
	rBadSrg, _ := sendRaw(t, app, http.MethodPost, "/api/v1/crm/price-lists", "application/json", badSrgPayload, map[string]string{"Idempotency-Key": k1.String()})
	require.Equal(t, http.StatusUnprocessableEntity, rBadSrg.StatusCode)

	// 2. Negative: Reject XSS javascript: URL in mockups
	k2, _ := uuid.NewV7()
	xssPayload, _ := json.Marshal(map[string]any{
		"code": "PLSEC002", "customer_id": cEnv.Data.ID, "name": "Sec PL", "status": "active",
		"items": []map[string]any{{"sku": "SEC-02", "item_name": "Kaos", "tiers": []map[string]any{{"min_qty": 1, "unit_price": 77777}}, "description": "Secret spec", "mockups": []map[string]any{{"file_name": "x.webp", "mime_type": "image/webp", "url": "javascript:alert(1)", "size_bytes": 100}}, "surcharge_ids": []string{}}},
	})
	rXSS, _ := sendRaw(t, app, http.MethodPost, "/api/v1/crm/price-lists", "application/json", xssPayload, map[string]string{"Idempotency-Key": k2.String()})
	require.Equal(t, http.StatusUnprocessableEntity, rXSS.StatusCode)

	// 3. Positive create + verify zero plaintext pricing/SKU/description in PostgreSQL
	k3, _ := uuid.NewV7()
	okPayload, _ := json.Marshal(map[string]any{
		"customer_id": cEnv.Data.ID, "name": "Sec PL", "description": "Top secret contract", "status": "active",
		"items": []map[string]any{{"sku": "SECRET-SKU-99", "item_name": "Secret Garment", "tiers": []map[string]any{{"min_qty": 1, "unit_price": 88888}}, "description": "Secret spec", "mockups": []any{}, "surcharge_ids": []string{}}},
	})
	rOK, okRaw := sendRaw(t, app, http.MethodPost, "/api/v1/crm/price-lists", "application/json", okPayload, map[string]string{"Idempotency-Key": k3.String()})
	require.Equal(t, http.StatusCreated, rOK.StatusCode, string(okRaw))
	var plEnv struct{ Data plmodel.PriceListResponse }
	require.NoError(t, json.Unmarshal(okRaw, &plEnv))
	defer func() {
		_, _ = sendRaw(t, app, http.MethodDelete, "/api/v1/crm/price-lists/"+plEnv.Data.ID, "", nil, nil)
	}()

	var dbRow struct {
		SKUEnc       string `bun:"sku_enc"`
		UnitPriceEnc string `bun:"unit_price_enc"`
	}
	err = db.NewSelect().TableExpr("crm.price_list_items").Column("sku_enc", "unit_price_enc").Where("price_list_id = ?", plEnv.Data.ID).Scan(context.Background(), &dbRow)
	require.NoError(t, err)
	require.NotContains(t, dbRow.SKUEnc, "SECRET-SKU-99")
	require.NotContains(t, dbRow.UnitPriceEnc, "88888")

	var tierRow struct {
		MinQtyEnc    string `bun:"min_qty_enc"`
		UnitPriceEnc string `bun:"unit_price_enc"`
	}
	err = db.NewSelect().
		TableExpr("crm.price_list_item_tiers AS t").
		Column("t.min_qty_enc", "t.unit_price_enc").
		Join("JOIN crm.price_list_items AS i ON i.id = t.price_list_item_id").
		Where("i.price_list_id = ?", plEnv.Data.ID).
		Limit(1).
		Scan(context.Background(), &tierRow)
	require.NoError(t, err)
	require.NotContains(t, tierRow.UnitPriceEnc, "88888")
	_ = crypto.ZeroBytes
}
