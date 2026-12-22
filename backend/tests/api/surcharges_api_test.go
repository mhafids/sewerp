package api_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	srgmodel "github.com/hikuga/sewerp/backend/internal/modules/surcharges/model"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

func TestSurchargesAPIScenarios(t *testing.T) {
	app, _, _, cleanup := setupFullTestApp(t)
	defer cleanup()

	// 1. Positive: Create with Idempotency-Key
	createPayload := map[string]any{
		"name":        "Uji Biaya Tambahan API",
		"scope":       "per_size",
		"amount":      22500,
		"description": "Biaya uji coba API",
		"status":      "active",
	}
	k1 := newUUIDv7String(t)
	resp, raw := doReq(t, app, http.MethodPost, "/api/v1/crm/surcharges", createPayload, map[string]string{
		"Idempotency-Key": k1,
	})
	require.Equal(t, http.StatusCreated, resp.StatusCode, string(raw))

	var createdEnv struct {
		Data srgmodel.SurchargeResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &createdEnv))
	require.Equal(t, "Uji Biaya Tambahan API", createdEnv.Data.Name)
	require.Equal(t, int64(22500), createdEnv.Data.Amount)
	require.NotEmpty(t, createdEnv.Data.ID)

	// 2. Positive: Idempotency replay
	respReplay, rawReplay := doReq(t, app, http.MethodPost, "/api/v1/crm/surcharges", createPayload, map[string]string{
		"Idempotency-Key": k1,
	})
	require.Equal(t, http.StatusCreated, respReplay.StatusCode)
	require.Equal(t, "true", respReplay.Header.Get("X-Idempotency-Replayed"))
	require.JSONEq(t, string(raw), string(rawReplay))

	// 3. Positive: Detail view-only
	respDet, rawDet := doReq(t, app, http.MethodGet, "/api/v1/crm/surcharges/"+createdEnv.Data.ID, nil, nil)
	require.Equal(t, http.StatusOK, respDet.StatusCode, string(rawDet))

	// 4. Positive: Update with Idempotency-Key
	updPayload := map[string]any{
		"name":        "Uji Biaya Tambahan Updated",
		"scope":       "per_size",
		"amount":      30000,
		"description": "Updated",
		"status":      "active",
	}
	k2 := newUUIDv7String(t)
	respUpd, rawUpd := doReq(t, app, http.MethodPut, "/api/v1/crm/surcharges/"+createdEnv.Data.ID, updPayload, map[string]string{
		"Idempotency-Key": k2,
	})
	require.Equal(t, http.StatusOK, respUpd.StatusCode, string(rawUpd))

	// 5. Positive: Lookup (limit 20) by name & ID
	respLookup, rawLookup := doReq(t, app, http.MethodGet, "/api/v1/crm/surcharges/search?scope=per_size&q="+createdEnv.Data.ID, nil, nil)
	require.Equal(t, http.StatusOK, respLookup.StatusCode, string(rawLookup))
	var lookupEnv struct {
		Data []srgmodel.SurchargeResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rawLookup, &lookupEnv))
	require.LessOrEqual(t, len(lookupEnv.Data), 20)
	require.NotEmpty(t, lookupEnv.Data)

	// 6. Positive: List with pagination, filters, search, sort_by=amount
	respList, rawList := doReq(t, app, http.MethodGet, "/api/v1/crm/surcharges?page=1&per_page=10&scope=per_size&status=active&sort_by=amount&sort_dir=desc", nil, nil)
	require.Equal(t, http.StatusOK, respList.StatusCode, string(rawList))
	var listEnv sharedmodel.PaginatedResponse[srgmodel.SurchargeResponse]
	require.NoError(t, json.Unmarshal(rawList, &listEnv))
	require.Equal(t, 1000, listEnv.Meta.MaxDeliverable)

	// 7. Negative: 1000-row pagination cap
	respCap, _ := doReq(t, app, http.MethodGet, "/api/v1/crm/surcharges?page=11&per_page=100", nil, nil)
	require.Equal(t, http.StatusUnprocessableEntity, respCap.StatusCode)

	// 8. Negative: Invalid ID & Not Found
	respBadID, _ := doReq(t, app, http.MethodGet, "/api/v1/crm/surcharges/not-a-uuid", nil, nil)
	require.Equal(t, http.StatusUnprocessableEntity, respBadID.StatusCode)

	respNF, _ := doReq(t, app, http.MethodGet, "/api/v1/crm/surcharges/"+newUUIDv7String(t), nil, nil)
	require.Equal(t, http.StatusNotFound, respNF.StatusCode)

	// 9. Positive: Archive & Delete
	respArch, _ := doReq(t, app, http.MethodPatch, "/api/v1/crm/surcharges/"+createdEnv.Data.ID+"/archive", map[string]any{"archived": true}, nil)
	require.Equal(t, http.StatusOK, respArch.StatusCode)

	respDel, _ := doReq(t, app, http.MethodDelete, "/api/v1/crm/surcharges/"+createdEnv.Data.ID, nil, nil)
	require.Equal(t, http.StatusOK, respDel.StatusCode)
}
