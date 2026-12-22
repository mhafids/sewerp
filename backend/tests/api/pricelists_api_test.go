package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	custmodel "github.com/hikuga/sewerp/backend/internal/modules/customers/model"
	plmodel "github.com/hikuga/sewerp/backend/internal/modules/pricelists/model"
	srgmodel "github.com/hikuga/sewerp/backend/internal/modules/surcharges/model"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

func TestPriceListsAPIScenarios(t *testing.T) {
	app, _, _, cleanup := setupFullTestApp(t)
	defer cleanup()

	// Seed prerequisite Customer & per_size Surcharge
	custResp, custRaw := doReq(t, app, http.MethodPost, "/api/v1/crm/customers", map[string]any{
		"name": "PT PriceList Test", "phone": "081234569991", "category": "b2b", "status": "active",
		"addresses": []map[string]any{{"label": "HQ", "recipient_name": "Budi", "recipient_phone": "081234569991", "street": "Jl. Test No. 1", "city": "Bandung", "province": "Jabar", "postal_code": "40111", "is_default": true}},
	}, map[string]string{"Idempotency-Key": newUUIDv7String(t)})
	require.Equal(t, http.StatusCreated, custResp.StatusCode, string(custRaw))
	var custEnv struct{ Data custmodel.CustomerResponse }
	require.NoError(t, json.Unmarshal(custRaw, &custEnv))
	defer func() { _, _ = doReq(t, app, http.MethodDelete, "/api/v1/crm/customers/"+custEnv.Data.ID, nil, nil) }()

	srgResp, srgRaw := doReq(t, app, http.MethodPost, "/api/v1/crm/surcharges", map[string]any{
		"name": "Upcharge XXL Test", "scope": "per_size", "amount": 15000, "status": "active",
	}, map[string]string{"Idempotency-Key": newUUIDv7String(t)})
	require.Equal(t, http.StatusCreated, srgResp.StatusCode, string(srgRaw))
	var srgEnv struct{ Data srgmodel.SurchargeResponse }
	require.NoError(t, json.Unmarshal(srgRaw, &srgEnv))

	srgItemResp, srgItemRaw := doReq(t, app, http.MethodPost, "/api/v1/crm/surcharges", map[string]any{
		"name": "Lengan Panjang Test", "scope": "per_item", "amount": 12000, "status": "active",
	}, map[string]string{"Idempotency-Key": newUUIDv7String(t)})
	require.Equal(t, http.StatusCreated, srgItemResp.StatusCode, string(srgItemRaw))
	var srgItemEnv struct{ Data srgmodel.SurchargeResponse }
	require.NoError(t, json.Unmarshal(srgItemRaw, &srgItemEnv))
	defer func() {
		_, _ = doReq(t, app, http.MethodDelete, "/api/v1/crm/surcharges/"+srgItemEnv.Data.ID, nil, nil)
	}()

	// 1. Positive: Create PriceList with Idempotency-Key (auto-generated unique PL code)
	plCode := ""
	createPayload := map[string]any{
		"code":        plCode,
		"customer_id": custEnv.Data.ID,
		"name":        "Daftar Harga Uji API",
		"description": "Kontrak harga test",
		"status":      "active",
		"items": []map[string]any{
			{
				"sku":           "SKU-API-01",
				"item_name":     "Kaos Combed 30s",
				"tiers":         []map[string]any{{"min_qty": 1, "unit_price": 80000}, {"min_qty": 24, "unit_price": 75000}},
				"description":   "Jahitan rantai ekspor",
				"mockups":       []map[string]any{},
				"surcharge_ids": []string{srgEnv.Data.ID, srgItemEnv.Data.ID},
			},
		},
	}
	k1 := newUUIDv7String(t)
	resp, raw := doReq(t, app, http.MethodPost, "/api/v1/crm/price-lists", createPayload, map[string]string{"Idempotency-Key": k1})
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(raw))

	var plEnv struct{ Data plmodel.PriceListResponse }
	require.NoError(t, json.Unmarshal(raw, &plEnv))
	require.Equal(t, "Daftar Harga Uji API", plEnv.Data.Name)
	require.Len(t, plEnv.Data.Items, 1)
	require.Len(t, plEnv.Data.Items[0].Tiers, 2)
	require.Equal(t, 1, plEnv.Data.Items[0].Tiers[0].MinQty)
	require.Equal(t, int64(80000), plEnv.Data.Items[0].Tiers[0].UnitPrice)
	require.Equal(t, 24, plEnv.Data.Items[0].Tiers[1].MinQty)
	require.Equal(t, int64(75000), plEnv.Data.Items[0].Tiers[1].UnitPrice)
	require.Equal(t, 1, plEnv.Data.Items[0].MinQty)
	require.Equal(t, int64(80000), plEnv.Data.Items[0].UnitPrice)
	require.Len(t, plEnv.Data.Items[0].Surcharges, 2)
	require.ElementsMatch(
		t,
		[]string{"per_size", "per_item"},
		[]string{plEnv.Data.Items[0].Surcharges[0].Scope, plEnv.Data.Items[0].Surcharges[1].Scope},
	)

	// 2. Positive: Idempotency replay
	respReplay, rawReplay := doReq(t, app, http.MethodPost, "/api/v1/crm/price-lists", createPayload, map[string]string{"Idempotency-Key": k1})
	require.Equal(t, http.StatusCreated, respReplay.StatusCode)
	require.Equal(t, "true", respReplay.Header.Get("X-Idempotency-Replayed"))
	require.JSONEq(t, string(raw), string(rawReplay))

	// 3. Negative: Conflict deleting surcharge still in use
	respDelSrgConflict, _ := doReq(t, app, http.MethodDelete, "/api/v1/crm/surcharges/"+srgEnv.Data.ID, nil, nil)
	require.Equal(t, http.StatusConflict, respDelSrgConflict.StatusCode)

	// 4. Positive: Detail view-only
	respDet, _ := doReq(t, app, http.MethodGet, "/api/v1/crm/price-lists/"+plEnv.Data.ID, nil, nil)
	require.Equal(t, http.StatusOK, respDet.StatusCode)

	// 5. Positive: Lookup requiring customer_id (limit 20) & Negative: missing customer_id
	respLookupBad, _ := doReq(t, app, http.MethodGet, "/api/v1/crm/price-lists/search?q=Uji", nil, nil)
	require.Equal(t, http.StatusUnprocessableEntity, respLookupBad.StatusCode)

	respLookup, rawLookup := doReq(t, app, http.MethodGet, fmt.Sprintf("/api/v1/crm/price-lists/search?customer_id=%s&q=%s", custEnv.Data.ID, plEnv.Data.Code), nil, nil)
	require.Equal(t, http.StatusOK, respLookup.StatusCode, string(rawLookup))
	var lookupEnv struct{ Data []plmodel.PriceListLookupItem }
	require.NoError(t, json.Unmarshal(rawLookup, &lookupEnv))
	require.LessOrEqual(t, len(lookupEnv.Data), 20)
	require.NotEmpty(t, lookupEnv.Data)

	// 6. Positive: Available customers
	respAvail, _ := doReq(t, app, http.MethodGet, "/api/v1/crm/price-lists/available-customers", nil, nil)
	require.Equal(t, http.StatusOK, respAvail.StatusCode)

	// 7. Positive: List with pagination, filters, search, order_by
	respList, rawList := doReq(t, app, http.MethodGet, fmt.Sprintf("/api/v1/crm/price-lists?page=1&per_page=10&customer_ids=%s&status=active&has_upcharge=yes&sort_by=customer_name&sort_dir=asc", custEnv.Data.ID), nil, nil)
	require.Equal(t, http.StatusOK, respList.StatusCode, string(rawList))
	var listEnv sharedmodel.PaginatedResponse[plmodel.PriceListResponse]
	require.NoError(t, json.Unmarshal(rawList, &listEnv))
	require.Equal(t, 1000, listEnv.Meta.MaxDeliverable)

	// 8. Negative: 1000-row cap
	respCap, _ := doReq(t, app, http.MethodGet, "/api/v1/crm/price-lists?page=11&per_page=100", nil, nil)
	require.Equal(t, http.StatusUnprocessableEntity, respCap.StatusCode)

	// 9. Positive: Update with Idempotency-Key (item & tier ids echoed back must be accepted)
	createPayload["name"] = "Daftar Harga Uji Updated"
	updateItems := createPayload["items"].([]map[string]any)
	updateItems[0]["id"] = plEnv.Data.Items[0].ID
	updateItems[0]["tiers"] = []map[string]any{
		{"id": plEnv.Data.Items[0].Tiers[0].ID, "min_qty": 1, "unit_price": 80000},
		{"id": plEnv.Data.Items[0].Tiers[1].ID, "min_qty": 24, "unit_price": 75000},
	}
	respUpd, rawUpd := doReq(t, app, http.MethodPut, "/api/v1/crm/price-lists/"+plEnv.Data.ID, createPayload, map[string]string{"Idempotency-Key": newUUIDv7String(t)})
	require.Equal(t, http.StatusOK, respUpd.StatusCode, string(rawUpd))

	// 10. Negative: overlapping min_qty tiers are rejected
	dupTierPayload := map[string]any{
		"customer_id": custEnv.Data.ID,
		"name":        "Daftar Harga Tier Duplikat",
		"status":      "active",
		"items": []map[string]any{{
			"sku":           "SKU-DUP-TIER",
			"item_name":     "Kaos Tier Duplikat",
			"tiers":         []map[string]any{{"min_qty": 1, "unit_price": 80000}, {"min_qty": 1, "unit_price": 75000}},
			"description":   "Tier dengan min qty sama",
			"mockups":       []map[string]any{},
			"surcharge_ids": []string{},
		}},
	}
	respDupTier, _ := doReq(t, app, http.MethodPost, "/api/v1/crm/price-lists", dupTierPayload, map[string]string{"Idempotency-Key": newUUIDv7String(t)})
	require.Equal(t, http.StatusUnprocessableEntity, respDupTier.StatusCode)

	// 11. Negative: tiers without min_qty 1 are rejected
	missingBasePayload := map[string]any{
		"customer_id": custEnv.Data.ID,
		"name":        "Daftar Harga Tanpa Tier Dasar",
		"status":      "active",
		"items": []map[string]any{{
			"sku":           "SKU-NO-BASE",
			"item_name":     "Kaos Tanpa Tier Dasar",
			"tiers":         []map[string]any{{"min_qty": 12, "unit_price": 75000}},
			"description":   "Tidak ada tier qty 1",
			"mockups":       []map[string]any{},
			"surcharge_ids": []string{},
		}},
	}
	respMissingBase, _ := doReq(t, app, http.MethodPost, "/api/v1/crm/price-lists", missingBasePayload, map[string]string{"Idempotency-Key": newUUIDv7String(t)})
	require.Equal(t, http.StatusUnprocessableEntity, respMissingBase.StatusCode)

	// 12. Cleanup
	respDel, _ := doReq(t, app, http.MethodDelete, "/api/v1/crm/price-lists/"+plEnv.Data.ID, nil, nil)
	require.Equal(t, http.StatusOK, respDel.StatusCode)
	respDelSrg, _ := doReq(t, app, http.MethodDelete, "/api/v1/crm/surcharges/"+srgEnv.Data.ID, nil, nil)
	require.Equal(t, http.StatusOK, respDelSrg.StatusCode)
}
