package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/HugoSmits86/nativewebp"
	"github.com/stretchr/testify/require"

	"github.com/hikuga/sewerp/backend/internal/infrastructure/storages"
	assetmodel "github.com/hikuga/sewerp/backend/internal/modules/assets/model"
)

func makePNGBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	img.Set(0, 0, color.NRGBA{R: 63, G: 111, B: 52, A: 255})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func makeWebPBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	var buf bytes.Buffer
	require.NoError(t, nativewebp.Encode(&buf, img, nil))
	return buf.Bytes()
}

func doMultipartUpload(t *testing.T, app interface {
	Test(*http.Request, ...int) (*http.Response, error)
}, uploadKey, purpose, fileName string, fileBytes []byte, idempKey string) (*http.Response, []byte) {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("upload_key", uploadKey)
	_ = mw.WriteField("purpose", purpose)
	fw, err := mw.CreateFormFile("file", fileName)
	require.NoError(t, err)
	_, err = fw.Write(fileBytes)
	require.NoError(t, err)
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/supporting/assets", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if idempKey != "" {
		req.Header.Set("Idempotency-Key", idempKey)
	}
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	_ = resp.Body.Close()
	return resp, b
}

func TestAssetsAPIScenarios(t *testing.T) {
	app, _, _, cleanup := setupFullTestApp(t)
	defer cleanup()

	// 1. Positive: PNG -> auto-converted to WebP + Multipart Idempotency Replay
	pngBytes := makePNGBytes(t)
	ukResp, ukRaw := doReq(t, app, http.MethodPost, "/api/v1/supporting/assets/upload-keys", map[string]any{
		"purpose":             "price_list_mockup",
		"file_name":           "desain.png",
		"declared_mime_type":  "image/png",
		"declared_size_bytes": len(pngBytes),
	}, nil)
	require.Equal(t, http.StatusCreated, ukResp.StatusCode, string(ukRaw))
	var ukEnv struct{ Data assetmodel.UploadKeyResponse }
	require.NoError(t, json.Unmarshal(ukRaw, &ukEnv))

	idempKey := newUUIDv7String(t)
	upResp, upRaw := doMultipartUpload(t, app, ukEnv.Data.UploadKey, "price_list_mockup", "desain.png", pngBytes, idempKey)
	require.Equal(t, http.StatusCreated, upResp.StatusCode, string(upRaw))

	var assetEnv struct{ Data assetmodel.AssetResponse }
	require.NoError(t, json.Unmarshal(upRaw, &assetEnv))
	require.Equal(t, "image/webp", assetEnv.Data.MimeType)
	require.True(t, strings.HasSuffix(assetEnv.Data.FileName, ".webp"))
	require.NotEmpty(t, assetEnv.Data.ViewURL)
	require.NotEmpty(t, assetEnv.Data.DownloadURL)

	// Replay with different multipart boundary but same Idempotency-Key & payload
	repResp, repRaw := doMultipartUpload(t, app, ukEnv.Data.UploadKey, "price_list_mockup", "desain.png", pngBytes, idempKey)
	require.Equal(t, http.StatusCreated, repResp.StatusCode)
	require.Equal(t, "true", repResp.Header.Get("X-Idempotency-Replayed"))
	require.JSONEq(t, string(upRaw), string(repRaw))

	// 2. Positive: Already-WebP -> NOT re-converted (exact bytes preserved)
	webpBytes := makeWebPBytes(t)
	ukResp2, ukRaw2 := doReq(t, app, http.MethodPost, "/api/v1/supporting/assets/upload-keys", map[string]any{
		"purpose":             "price_list_mockup",
		"file_name":           "already.webp",
		"declared_mime_type":  "image/webp",
		"declared_size_bytes": len(webpBytes),
	}, nil)
	require.Equal(t, http.StatusCreated, ukResp2.StatusCode)
	var ukEnv2 struct{ Data assetmodel.UploadKeyResponse }
	require.NoError(t, json.Unmarshal(ukRaw2, &ukEnv2))

	upResp2, upRaw2 := doMultipartUpload(t, app, ukEnv2.Data.UploadKey, "price_list_mockup", "already.webp", webpBytes, newUUIDv7String(t))
	require.Equal(t, http.StatusCreated, upResp2.StatusCode, string(upRaw2))
	var assetEnv2 struct{ Data assetmodel.AssetResponse }
	require.NoError(t, json.Unmarshal(upRaw2, &assetEnv2))
	require.Equal(t, int64(len(webpBytes)), assetEnv2.Data.SizeBytes)

	// 3. Positive: View (inline) & Download (attachment) with SHA-256 checksum header
	viewResp, viewBody := doReq(t, app, http.MethodGet, assetEnv2.Data.ViewURL, nil, nil)
	require.Equal(t, http.StatusOK, viewResp.StatusCode)
	require.Contains(t, viewResp.Header.Get("Content-Disposition"), "inline")
	require.Equal(t, assetEnv2.Data.SHA256Checksum, viewResp.Header.Get("X-Asset-Checksum-Sha256"))
	require.Equal(t, webpBytes, viewBody)

	dlResp, dlBody := doReq(t, app, http.MethodGet, assetEnv2.Data.DownloadURL, nil, nil)
	require.Equal(t, http.StatusOK, dlResp.StatusCode)
	require.Contains(t, dlResp.Header.Get("Content-Disposition"), "attachment")
	require.Equal(t, webpBytes, dlBody)

	// 4. Positive: List & Detail
	listResp, _ := doReq(t, app, http.MethodGet, "/api/v1/supporting/assets?search=already", nil, nil)
	require.Equal(t, http.StatusOK, listResp.StatusCode)

	detResp, _ := doReq(t, app, http.MethodGet, "/api/v1/supporting/assets/"+assetEnv2.Data.ID, nil, nil)
	require.Equal(t, http.StatusOK, detResp.StatusCode)

	// 5. Cleanup
	_, _ = doReq(t, app, http.MethodDelete, "/api/v1/supporting/assets/"+assetEnv.Data.ID, nil, nil)
	_, _ = doReq(t, app, http.MethodDelete, "/api/v1/supporting/assets/"+assetEnv2.Data.ID, nil, nil)
}

func TestStoragesMultiProviderDrivers(t *testing.T) {
	ctx := context.Background()
	store := make(map[string][]byte)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPut:
			b, _ := io.ReadAll(r.Body)
			store[r.URL.Path] = b
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/upload/drive/v3/files"):
			b, _ := io.ReadAll(r.Body)
			store["gdrive-id-1"] = b
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":"gdrive-id-1"}`))
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/drive/v3/files/"):
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("gdrive-payload"))
		case r.Method == http.MethodGet:
			if data, ok := store[r.URL.Path]; ok {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(data)
				return
			}
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodDelete:
			delete(store, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer srv.Close()

	drivers := []storages.StorageDriver{
		storages.NewS3Driver(storages.S3Config{Endpoint: srv.URL, Bucket: "b", AccessKey: "ak", SecretKey: "sk", ForcePathStyle: true}),
		storages.NewMinIODriver(storages.MinIOConfig{Endpoint: srv.URL, Bucket: "b", AccessKey: "ak", SecretKey: "sk"}),
		storages.NewGDriveDriver(storages.GDriveConfig{BaseURL: srv.URL, AccessToken: "tok"}),
		storages.NewOneDriveDriver(storages.OneDriveConfig{BaseURL: srv.URL, AccessToken: "tok", FolderPath: "assets"}),
	}

	for _, d := range drivers {
		info, err := d.Put(ctx, storages.PutObjectInput{Key: "test/obj.enc", Body: strings.NewReader("encrypted-bytes"), ContentType: "application/octet-stream"})
		require.NoError(t, err, d.Name())
		rc, _, err := d.Get(ctx, info.Key)
		require.NoError(t, err, d.Name())
		_ = rc.Close()
		require.NoError(t, d.Delete(ctx, info.Key), d.Name())
	}
}
