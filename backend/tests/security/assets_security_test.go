package security_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/hikuga/sewerp/backend/internal/config"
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
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

func TestAssetsSecurityHardening(t *testing.T) {
	_, db, envelope, cleanup := setupSecurityApp(t)
	defer cleanup()

	tmpDir := t.TempDir()
	_ = os.Setenv("STORAGE_DRIVER", "local")
	_ = os.Setenv("STORAGE_LOCAL_ROOT", tmpDir)
	cfg, err := config.Load()
	require.NoError(t, err)

	storageMgr, err := storages.NewManager(cfg)
	require.NoError(t, err)
	validator := sharedmodel.NewStrictValidator()
	idempRepo := repositories.NewIdempotencyRepository(db)
	custRepo := repositories.NewCustomerRepository(db)
	custUC := usecases.NewCustomerUsecase(custRepo, envelope, cfg.BlindIndexKey)
	custCtl := controller.NewCustomerController(custUC, model.NewCustomerModelConnector(), validator)
	aRepo := assetrepo.NewAssetRepository(db)
	aUC := assetuc.NewAssetUsecase(aRepo, storageMgr, envelope, assetuc.AssetConfig{
		UploadKeyTTLSeconds: 300,
		LinkTTLSeconds:      300,
		AccessWindowSeconds: 1, // 1 second window for expiry test
		StreamTimeoutSec:    30,
		MaxSizeBytes:        10 * 1024 * 1024,
	})
	aCtl := assetctl.NewAssetController(aUC, assetmodel.NewAssetModelConnector(), validator, 10*1024*1024)
	app := infrahttp.NewFiberApp(cfg)
	infrahttp.RegisterCustomerRoutes(app, custCtl, idempRepo)
	infrahttp.RegisterAssetRoutes(app, aCtl, idempRepo)

	sendMultipart := func(key, purpose, fname string, data []byte, idemp string) (*http.Response, []byte) {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		_ = mw.WriteField("upload_key", key)
		_ = mw.WriteField("purpose", purpose)
		fw, _ := mw.CreateFormFile("file", fname)
		_, _ = fw.Write(data)
		_ = mw.Close()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/supporting/assets", &body)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		if idemp != "" {
			req.Header.Set("Idempotency-Key", idemp)
		}
		resp, err := app.Test(req, -1)
		require.NoError(t, err)
		b, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		return resp, b
	}

	// 1. Negative: Path traversal filename in upload-keys
	rTrav, _ := sendRaw(t, app, http.MethodPost, "/api/v1/supporting/assets/upload-keys", "application/json", []byte(`{"purpose":"price_list_mockup","file_name":"../../etc/passwd","declared_mime_type":"image/png","declared_size_bytes":100}`), nil)
	require.Equal(t, http.StatusUnprocessableEntity, rTrav.StatusCode)

	// 2. Negative: MIME spoofing (HTML disguised as PNG)
	fakeHTML := []byte("<html><script>alert(1)</script></html>")
	_, ukRaw := sendRaw(t, app, http.MethodPost, "/api/v1/supporting/assets/upload-keys", "application/json", []byte(`{"purpose":"price_list_mockup","file_name":"evil.png","declared_mime_type":"image/png","declared_size_bytes":38}`), nil)
	var ukEnv struct{ Data assetmodel.UploadKeyResponse }
	require.NoError(t, json.Unmarshal(ukRaw, &ukEnv))

	k1, _ := uuid.NewV7()
	rSpoof, _ := sendMultipart(ukEnv.Data.UploadKey, "price_list_mockup", "evil.png", fakeHTML, k1.String())
	require.Equal(t, http.StatusUnprocessableEntity, rSpoof.StatusCode)

	// 3. Negative: Reusing already-claimed upload_key with a new Idempotency-Key
	k2, _ := uuid.NewV7()
	rReuse, _ := sendMultipart(ukEnv.Data.UploadKey, "price_list_mockup", "evil.png", fakeHTML, k2.String())
	require.Equal(t, http.StatusUnauthorized, rReuse.StatusCode)

	// 4. Positive upload -> verify encrypted at rest + action mismatch + post-first-access expiry + checksum mismatch
	var pngBuf bytes.Buffer
	_ = png.Encode(&pngBuf, image.NewNRGBA(image.Rect(0, 0, 8, 8)))
	pngBytes := pngBuf.Bytes()

	ukPayload, _ := json.Marshal(map[string]any{
		"purpose": "price_list_mockup", "file_name": "valid.png", "declared_mime_type": "image/png", "declared_size_bytes": len(pngBytes),
	})
	_, ukRaw2 := sendRaw(t, app, http.MethodPost, "/api/v1/supporting/assets/upload-keys", "application/json", ukPayload, nil)
	var ukEnv2 struct{ Data assetmodel.UploadKeyResponse }
	require.NoError(t, json.Unmarshal(ukRaw2, &ukEnv2))

	k3, _ := uuid.NewV7()
	upResp, upRaw := sendMultipart(ukEnv2.Data.UploadKey, "price_list_mockup", "valid.png", pngBytes, k3.String())
	require.Equal(t, http.StatusCreated, upResp.StatusCode, string(upRaw))
	var aEnv struct{ Data assetmodel.AssetResponse }
	require.NoError(t, json.Unmarshal(upRaw, &aEnv))
	defer func() {
		_, _ = sendRaw(t, app, http.MethodDelete, "/api/v1/supporting/assets/"+aEnv.Data.ID, "", nil, nil)
	}()

	// Verify encrypted on disk (no RIFF/WEBP magic bytes in stored file)
	var storageKey string
	err = db.NewSelect().TableExpr("supporting.assets").Column("storage_key").Where("id = ?", aEnv.Data.ID).Scan(context.Background(), &storageKey)
	require.NoError(t, err)
	diskBytes, err := os.ReadFile(filepath.Join(tmpDir, filepath.FromSlash(storageKey)))
	require.NoError(t, err)
	require.NotContains(t, string(diskBytes), "RIFF")
	require.NotContains(t, string(diskBytes), "WEBP")

	// Action mismatch: view token used on /download -> 403 Forbidden
	dlMismatchURL := "/api/v1/supporting/assets/" + aEnv.Data.ID + "/download?token=" + aEnv.Data.ViewURL[len("/api/v1/supporting/assets/"+aEnv.Data.ID+"/view?token="):]
	rMismatch, _ := sendRaw(t, app, http.MethodGet, dlMismatchURL, "", nil, nil)
	require.Equal(t, http.StatusForbidden, rMismatch.StatusCode)

	// First access succeeds, then after 1s access_window_seconds expires -> 410 Gone
	rView1, _ := sendRaw(t, app, http.MethodGet, aEnv.Data.ViewURL, "", nil, nil)
	require.Equal(t, http.StatusOK, rView1.StatusCode)
	time.Sleep(1100 * time.Millisecond)
	rView2, _ := sendRaw(t, app, http.MethodGet, aEnv.Data.ViewURL, "", nil, nil)
	require.Equal(t, http.StatusGone, rView2.StatusCode)

	// Checksum mismatch detection: corrupt sha256_checksum in DB -> must abort with 500
	_, err = db.NewUpdate().TableExpr("supporting.assets").Set("sha256_checksum = ?", "0000000000000000000000000000000000000000000000000000000000000000").Where("id = ?", aEnv.Data.ID).Exec(context.Background())
	require.NoError(t, err)
	_, linkRaw := sendRaw(t, app, http.MethodPost, "/api/v1/supporting/assets/"+aEnv.Data.ID+"/access-links", "application/json", []byte(`{"action":"view"}`), nil)
	var linkEnv struct {
		Data assetmodel.AssetAccessLinkResponse
	}
	require.NoError(t, json.Unmarshal(linkRaw, &linkEnv))
	rCorrupt, _ := sendRaw(t, app, http.MethodGet, linkEnv.Data.URL, "", nil, nil)
	require.Equal(t, http.StatusInternalServerError, rCorrupt.StatusCode)
}
