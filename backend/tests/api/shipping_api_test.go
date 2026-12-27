package api_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	curmodel "github.com/hikuga/sewerp/backend/internal/modules/couriers/model"
)

func TestShippingRatesReturnsPerProviderErrorsWithoutFailing(t *testing.T) {
	app, _, _, cleanup := setupFullTestApp(t)
	defer cleanup()

	resp, raw := doReq(t, app, http.MethodPost, "/api/v1/fulfillment/shipping/rates",
		map[string]any{"weight_grams": 1000}, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))

	var env struct {
		Data curmodel.ShippingRatesResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(raw, &env))
	require.Empty(t, env.Data.Items)
	require.Len(t, env.Data.ProviderErrors, 2)

	providers := map[string]string{}
	for _, pErr := range env.Data.ProviderErrors {
		providers[pErr.Provider] = pErr.Message
		require.NotEmpty(t, pErr.Message)
		require.NotContains(t, pErr.Message, "validation failed")
	}
	require.Contains(t, providers, "biteship")
	require.Contains(t, providers, "kalog")
	require.Contains(t, providers["biteship"], "kode pos tujuan Biteship")
	require.Contains(t, providers["kalog"], "kota tujuan KALOG")
}

func TestShippingRatesRejectsStrictJSONAndInvalidWeight(t *testing.T) {
	app, _, _, cleanup := setupFullTestApp(t)
	defer cleanup()

	resp, raw := doReq(t, app, http.MethodPost, "/api/v1/fulfillment/shipping/rates",
		map[string]any{"weight_grams": 1000, "is_admin": true}, nil)
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, string(raw))

	resp, raw = doReq(t, app, http.MethodPost, "/api/v1/fulfillment/shipping/rates",
		map[string]any{"weight_grams": 50}, nil)
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, string(raw))
}

func TestShippingTrackingRequiresCourierWhenWaybillNotLocal(t *testing.T) {
	app, _, _, cleanup := setupFullTestApp(t)
	defer cleanup()

	resp, raw := doReq(t, app, http.MethodPost, "/api/v1/fulfillment/shipping/tracking",
		map[string]any{"tracking_number": "ZZZ-TIDAK-ADA-999999"}, nil)
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, string(raw))
	body := string(raw)
	require.Contains(t, body, "Kurir belum terdeteksi, pilih kurir dulu")
	require.NotContains(t, body, "validation failed: Kurir belum terdeteksi")

	resp, raw = doReq(t, app, http.MethodPost, "/api/v1/fulfillment/shipping/tracking",
		map[string]any{"tracking_number": "ZZZ-TIDAK-ADA-999999", "extra": "x"}, nil)
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, string(raw))

	resp, raw = doReq(t, app, http.MethodPost, "/api/v1/fulfillment/shipping/tracking",
		map[string]any{"tracking_number": "ZZZ-TIDAK-ADA-999999", "courier_id": "bukan-uuid"}, nil)
	require.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, string(raw))
	require.True(t, strings.Contains(string(raw), "courier_id") || strings.Contains(string(raw), "ID kurir"))
}
