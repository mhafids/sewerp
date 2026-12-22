package api_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	curmodel "github.com/hikuga/sewerp/backend/internal/modules/couriers/model"
)

func TestCouriersStatusAndTrackScenarios(t *testing.T) {
	app, db, cfg, cleanup := setupFullTestApp(t)
	defer cleanup()
	seedCouriersForTest(t, db, cfg)

	const base = "/api/v1/fulfillment/couriers"
	jneID := seedCourierIDByCode(t, db, "JNE")

	// 1. PATCH status: valid toggle
	respToggle, rawToggle := doReq(t, app, http.MethodPatch, base+"/"+jneID+"/status",
		map[string]any{"status": "inactive"}, nil)
	require.Equal(t, http.StatusOK, respToggle.StatusCode, string(rawToggle))
	var updated curmodel.CourierResponse
	require.NoError(t, json.Unmarshal(toggleData(rawToggle), &updated))
	require.Equal(t, "inactive", updated.Status)
	require.NotEqual(t, "0001-01-01T00:00:00Z", updated.UpdatedAt.Format("2006-01-02T15:04:05Z"))

	// restore
	respRestore, _ := doReq(t, app, http.MethodPatch, base+"/"+jneID+"/status",
		map[string]any{"status": "active"}, nil)
	require.Equal(t, http.StatusOK, respRestore.StatusCode)

	// 2. Unknown courier id -> 404
	resp404, _ := doReq(t, app, http.MethodPatch, base+"/019b0000-0000-7000-8000-ffffffffffff/status",
		map[string]any{"status": "active"}, nil)
	require.Equal(t, http.StatusNotFound, resp404.StatusCode)

	// 3. Unknown field -> strict JSON rejection (422)
	respUnknown, rawUnknown := doReq(t, app, http.MethodPatch, base+"/"+jneID+"/status",
		map[string]any{"status": "active", "is_admin": true}, nil)
	require.Equal(t, http.StatusUnprocessableEntity, respUnknown.StatusCode, string(rawUnknown))

	// 4. Invalid status value -> 422
	respBadStatus, _ := doReq(t, app, http.MethodPatch, base+"/"+jneID+"/status",
		map[string]any{"status": "paused"}, nil)
	require.Equal(t, http.StatusUnprocessableEntity, respBadStatus.StatusCode)

	// 5. Invalid UUID -> 422
	respBadID, _ := doReq(t, app, http.MethodPatch, base+"/bukan-uuid/status",
		map[string]any{"status": "active"}, nil)
	require.Equal(t, http.StatusUnprocessableEntity, respBadID.StatusCode)

	// 6. Unknown query param on list -> 422
	respAdmin, _ := doReq(t, app, http.MethodGet, base+"?admin=true", nil, nil)
	require.Equal(t, http.StatusUnprocessableEntity, respAdmin.StatusCode)
}

func toggleData(raw []byte) []byte {
	var env struct {
		Data json.RawMessage `json:"data"`
	}
	_ = json.Unmarshal(raw, &env)
	return env.Data
}
