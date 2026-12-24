package api_test

import (
	"encoding/json"
	"net/http"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	curmodel "github.com/hikuga/sewerp/backend/internal/modules/couriers/model"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

func TestCouriersListAndReadScenarios(t *testing.T) {
	app, db, cfg, cleanup := setupFullTestApp(t)
	defer cleanup()
	seedCouriersForTest(t, db, cfg)

	const base = "/api/v1/fulfillment/couriers"

	// 1. List with pagination meta (max_deliverable = 1000)
	resp, raw := doReq(t, app, http.MethodGet, base+"?per_page=100", nil, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	var listEnv sharedmodel.PaginatedResponse[curmodel.CourierResponse]
	require.NoError(t, json.Unmarshal(raw, &listEnv))
	require.Len(t, listEnv.Data, 9)
	require.Equal(t, 1000, listEnv.Meta.MaxDeliverable)

	// 2. Pagination slice
	resp2, raw2 := doReq(t, app, http.MethodGet, base+"?page=1&per_page=3", nil, nil)
	require.Equal(t, http.StatusOK, resp2.StatusCode, string(raw2))
	var pageEnv sharedmodel.PaginatedResponse[curmodel.CourierResponse]
	require.NoError(t, json.Unmarshal(raw2, &pageEnv))
	require.Len(t, pageEnv.Data, 3)
	require.Equal(t, 9, pageEnv.Meta.Total)
	require.Equal(t, 3, pageEnv.Meta.TotalPages)

	// 3. Negative: pagination beyond the 1000-row cap
	respCap, rawCap := doReq(t, app, http.MethodGet, base+"?page=11&per_page=100", nil, nil)
	require.Equal(t, http.StatusUnprocessableEntity, respCap.StatusCode, string(rawCap))

	// 4. Search by name and by code (case-insensitive)
	byName, rawName := doReq(t, app, http.MethodGet, base+"?search=SiCepat", nil, nil)
	require.Equal(t, http.StatusOK, byName.StatusCode, string(rawName))
	var nameEnv sharedmodel.PaginatedResponse[curmodel.CourierResponse]
	require.NoError(t, json.Unmarshal(rawName, &nameEnv))
	require.Equal(t, []string{"SCP"}, courierCodes(nameEnv.Data))

	byCode, rawCode := doReq(t, app, http.MethodGet, base+"?search=jnt", nil, nil)
	require.Equal(t, http.StatusOK, byCode.StatusCode, string(rawCode))
	var codeEnv sharedmodel.PaginatedResponse[curmodel.CourierResponse]
	require.NoError(t, json.Unmarshal(rawCode, &codeEnv))
	require.Equal(t, []string{"JNT"}, courierCodes(codeEnv.Data))

	// 5. Filter by type and status
	instant, rawInstant := doReq(t, app, http.MethodGet, base+"?type=instant", nil, nil)
	require.Equal(t, http.StatusOK, instant.StatusCode, string(rawInstant))
	var instantEnv sharedmodel.PaginatedResponse[curmodel.CourierResponse]
	require.NoError(t, json.Unmarshal(rawInstant, &instantEnv))
	require.ElementsMatch(t, []string{"GOS", "GRB"}, courierCodes(instantEnv.Data))

	inactive, rawInactive := doReq(t, app, http.MethodGet, base+"?status=inactive", nil, nil)
	require.Equal(t, http.StatusOK, inactive.StatusCode, string(rawInactive))
	var inactiveEnv sharedmodel.PaginatedResponse[curmodel.CourierResponse]
	require.NoError(t, json.Unmarshal(rawInactive, &inactiveEnv))
	require.ElementsMatch(t, []string{"GOS", "NIN"}, courierCodes(inactiveEnv.Data))

	// 6. Sort by id asc/desc
	sorted, rawSorted := doReq(t, app, http.MethodGet, base+"?sort_by=id&sort_dir=asc&per_page=100", nil, nil)
	require.Equal(t, http.StatusOK, sorted.StatusCode, string(rawSorted))
	var sortedEnv sharedmodel.PaginatedResponse[curmodel.CourierResponse]
	require.NoError(t, json.Unmarshal(rawSorted, &sortedEnv))
	ids := courierIDs(sortedEnv.Data)
	require.True(t, sort.StringsAreSorted(ids), "ids must be ascending")

	// 7. Detail view-only: credentials & PIC never leak
	jneID := courierIDByCode(t, sortedEnv.Data, "JNE")
	respDet, rawDet := doReq(t, app, http.MethodGet, base+"/"+jneID, nil, nil)
	require.Equal(t, http.StatusOK, respDet.StatusCode, string(rawDet))
	require.NotContains(t, string(rawDet), "sk_jne_seed_0001")
	require.NotContains(t, string(rawDet), "ss_jne_seed_0001")

	// 8. Detail: unknown id -> 404, invalid id -> 422
	resp404, _ := doReq(t, app, http.MethodGet, base+"/019b0000-0000-7000-8000-ffffffffffff", nil, nil)
	require.Equal(t, http.StatusNotFound, resp404.StatusCode)
	respBadID, _ := doReq(t, app, http.MethodGet, base+"/bukan-uuid", nil, nil)
	require.Equal(t, http.StatusUnprocessableEntity, respBadID.StatusCode)

	// 9. Search endpoint: active couriers only, limit 20
	respSearch, rawSearch := doReq(t, app, http.MethodGet, base+"/search?q=jn", nil, nil)
	require.Equal(t, http.StatusOK, respSearch.StatusCode, string(rawSearch))
	var searchEnv struct {
		Data []curmodel.CourierLookupItem `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rawSearch, &searchEnv))
	require.LessOrEqual(t, len(searchEnv.Data), 20)
	for _, item := range searchEnv.Data {
		require.Equal(t, "active", item.Status, "search must return active couriers only")
	}

	respInactiveSearch, rawInactiveSearch := doReq(t, app, http.MethodGet, base+"/search?q=Ninja", nil, nil)
	require.Equal(t, http.StatusOK, respInactiveSearch.StatusCode)
	var inactiveSearchEnv struct {
		Data []curmodel.CourierLookupItem `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rawInactiveSearch, &inactiveSearchEnv))
	require.Empty(t, inactiveSearchEnv.Data, "inactive couriers must not appear in active search")
}

func TestCouriersShipmentScenarios(t *testing.T) {
	app, db, cfg, cleanup := setupFullTestApp(t)
	defer cleanup()
	seedCouriersForTest(t, db, cfg)

	const base = "/api/v1/fulfillment/couriers"
	jneID := seedCourierIDByCode(t, db, "JNE")
	grbID := seedCourierIDByCode(t, db, "GRB")

	// 1. Ongoing shipments only (default) — endpoint returns a plain,
	// non-paginated APIResponse (see fetchCourierShipments on the frontend).
	respShip, rawShip := doReq(t, app, http.MethodGet, base+"/"+jneID+"/shipments", nil, nil)
	require.Equal(t, http.StatusOK, respShip.StatusCode, string(rawShip))
	var shipEnv sharedmodel.APIResponse[[]curmodel.CourierShipmentResponse]
	require.NoError(t, json.Unmarshal(rawShip, &shipEnv))
	require.Len(t, shipEnv.Data, 3)
	for _, s := range shipEnv.Data {
		require.Equal(t, jneID, s.CourierID)
		require.NotEqual(t, "delivered", s.CurrentStatus)
	}

	// 2. ongoing_only=false includes delivered ones
	respShipAll, rawShipAll := doReq(t, app, http.MethodGet, base+"/"+jneID+"/shipments?ongoing_only=false", nil, nil)
	require.Equal(t, http.StatusOK, respShipAll.StatusCode, string(rawShipAll))
	var shipAllEnv sharedmodel.APIResponse[[]curmodel.CourierShipmentResponse]
	require.NoError(t, json.Unmarshal(rawShipAll, &shipAllEnv))
	require.GreaterOrEqual(t, len(shipAllEnv.Data), 3)

	// 3. Invalid ongoing_only value
	respBadOngoing, _ := doReq(t, app, http.MethodGet, base+"/"+jneID+"/shipments?ongoing_only=mungkin", nil, nil)
	require.Equal(t, http.StatusUnprocessableEntity, respBadOngoing.StatusCode)

	// 4. Update shipment receipt (AWB + receipt photos)
	shipmentID := ""
	for _, s := range shipEnv.Data {
		if s.TrackingNumber == "JNE2606123456" {
			shipmentID = s.ID
			break
		}
	}
	require.NotEmpty(t, shipmentID)
	respReceipt, rawReceipt := doReq(t, app, http.MethodPatch, "/api/v1/fulfillment/shipments/"+shipmentID+"/receipt", map[string]any{
		"tracking_number": "JNE2606123456",
		"receipt_photos": []map[string]any{
			{
				"file_name":  "resi-updated.webp",
				"mime_type":  "image/webp",
				"url":        "/api/v1/supporting/assets/updated/view",
				"size_bytes": 12345,
			},
		},
	}, nil)
	require.Equal(t, http.StatusOK, respReceipt.StatusCode, string(rawReceipt))

	// 6. Ongoing counts map
	respCounts, rawCounts := doReq(t, app, http.MethodGet, base+"/ongoing-counts", nil, nil)
	require.Equal(t, http.StatusOK, respCounts.StatusCode, string(rawCounts))
	var countsEnv struct {
		Data map[string]int `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rawCounts, &countsEnv))
	require.Equal(t, 3, countsEnv.Data[jneID])
	require.Equal(t, 0, countsEnv.Data[grbID], "courier with only delivered shipments has no entry")
}

func TestShipmentsListSearchAndDateFilters(t *testing.T) {
	app, db, cfg, cleanup := setupFullTestApp(t)
	defer cleanup()
	seedCouriersForTest(t, db, cfg)

	const base = "/api/v1/fulfillment/shipments"

	// 1. Search by partial AWB (case-insensitive)
	respAwb, rawAwb := doReq(t, app, http.MethodGet, base+"?search=jne2606123456", nil, nil)
	require.Equal(t, http.StatusOK, respAwb.StatusCode, string(rawAwb))
	var awbEnv sharedmodel.PaginatedResponse[curmodel.CourierShipmentResponse]
	require.NoError(t, json.Unmarshal(rawAwb, &awbEnv))
	require.Len(t, awbEnv.Data, 1)
	require.Equal(t, "ORDIDLMT32II", awbEnv.Data[0].OrderNumber)

	// 2. Search by order number with leading '#'
	respOrd, rawOrd := doReq(t, app, http.MethodGet, base+"?search=%23ORDIDLN07V0F", nil, nil)
	require.Equal(t, http.StatusOK, respOrd.StatusCode, string(rawOrd))
	var ordEnv sharedmodel.PaginatedResponse[curmodel.CourierShipmentResponse]
	require.NoError(t, json.Unmarshal(rawOrd, &ordEnv))
	require.Len(t, ordEnv.Data, 1)
	require.Equal(t, "JNE2606130001", ordEnv.Data[0].TrackingNumber)

	// 3. Search by partial recipient name (case-insensitive)
	respRecip, rawRecip := doReq(t, app, http.MethodGet, base+"?search=ibu%20sari", nil, nil)
	require.Equal(t, http.StatusOK, respRecip.StatusCode, string(rawRecip))
	var recipEnv sharedmodel.PaginatedResponse[curmodel.CourierShipmentResponse]
	require.NoError(t, json.Unmarshal(rawRecip, &recipEnv))
	require.Len(t, recipEnv.Data, 1)
	require.Equal(t, "ORDIDLN07V0F", recipEnv.Data[0].OrderNumber)

	// 4. Filter by date_from & date_to (inclusive WIB day)
	respDate, rawDate := doReq(t, app, http.MethodGet, base+"?date_from=2026-12-03&date_to=2026-12-05", nil, nil)
	require.Equal(t, http.StatusOK, respDate.StatusCode, string(rawDate))
	var dateEnv sharedmodel.PaginatedResponse[curmodel.CourierShipmentResponse]
	require.NoError(t, json.Unmarshal(rawDate, &dateEnv))
	require.Equal(t, 3, dateEnv.Meta.Total)

	// 5. Invalid date_from > date_to -> 422
	respBadRange, _ := doReq(t, app, http.MethodGet, base+"?date_from=2026-12-06&date_to=2026-12-01", nil, nil)
	require.Equal(t, http.StatusUnprocessableEntity, respBadRange.StatusCode)

	// 6. Invalid date format -> 422
	respBadFmt, _ := doReq(t, app, http.MethodGet, base+"?date_from=06-12-2026", nil, nil)
	require.Equal(t, http.StatusUnprocessableEntity, respBadFmt.StatusCode)
}

func courierCodes(items []curmodel.CourierResponse) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Code)
	}
	return out
}

func courierIDs(items []curmodel.CourierResponse) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.ID)
	}
	return out
}

func courierIDByCode(t *testing.T, items []curmodel.CourierResponse, code string) string {
	t.Helper()
	for _, item := range items {
		if item.Code == code {
			return item.ID
		}
	}
	t.Fatalf("courier %s not found in list response", code)
	return ""
}
