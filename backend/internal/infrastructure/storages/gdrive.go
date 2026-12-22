package storages

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"time"
)

type GDriveConfig struct {
	AccessToken string
	FolderID    string
	BaseURL     string // Optional override for testing; defaults to https://www.googleapis.com
	HTTPClient  *http.Client
}

type GDriveDriver struct {
	cfg        GDriveConfig
	httpClient *http.Client
	baseURL    string
}

func NewGDriveDriver(cfg GDriveConfig) GDriveDriver {
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = "https://www.googleapis.com"
	}
	return GDriveDriver{cfg: cfg, httpClient: client, baseURL: base}
}

func (d GDriveDriver) Name() string { return "gdrive" }

func (d GDriveDriver) Put(ctx context.Context, input PutObjectInput) (ObjectInfo, error) {
	cleanKey, err := ValidateStorageKey(input.Key)
	if err != nil {
		return ObjectInfo{}, err
	}
	payload, err := io.ReadAll(input.Body)
	if err != nil {
		return ObjectInfo{}, err
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)

	metaPart, err := mw.CreatePart(textproto.MIMEHeader{
		"Content-Type": []string{"application/json; charset=UTF-8"},
	})
	if err != nil {
		return ObjectInfo{}, err
	}
	meta := map[string]any{
		"name": cleanKey,
	}
	if d.cfg.FolderID != "" {
		meta["parents"] = []string{d.cfg.FolderID}
	}
	if err := json.NewEncoder(metaPart).Encode(meta); err != nil {
		return ObjectInfo{}, err
	}

	ct := input.ContentType
	if ct == "" {
		ct = "application/octet-stream"
	}
	filePart, err := mw.CreatePart(textproto.MIMEHeader{
		"Content-Type": []string{ct},
	})
	if err != nil {
		return ObjectInfo{}, err
	}
	if _, err := filePart.Write(payload); err != nil {
		return ObjectInfo{}, err
	}
	_ = mw.Close()

	u := fmt.Sprintf("%s/upload/drive/v3/files?uploadType=multipart", d.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, &buf)
	if err != nil {
		return ObjectInfo{}, err
	}
	req.Header.Set("Authorization", "Bearer "+d.cfg.AccessToken)
	req.Header.Set("Content-Type", "multipart/related; boundary="+mw.Boundary())

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return ObjectInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ObjectInfo{}, fmt.Errorf("%w: gdrive status %d", ErrProviderRejected, resp.StatusCode)
	}
	var out struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	storedKey := out.ID
	if storedKey == "" {
		storedKey = cleanKey
	}
	return ObjectInfo{
		Key:         storedKey,
		Size:        int64(len(payload)),
		ContentType: ct,
	}, nil
}

func (d GDriveDriver) Get(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error) {
	cleanKey, err := ValidateStorageKey(key)
	if err != nil {
		return nil, ObjectInfo{}, err
	}
	u := fmt.Sprintf("%s/drive/v3/files/%s?alt=media", d.baseURL, url.PathEscape(cleanKey))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, ObjectInfo{}, err
	}
	req.Header.Set("Authorization", "Bearer "+d.cfg.AccessToken)

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, ObjectInfo{}, err
	}
	if resp.StatusCode == http.StatusNotFound {
		_ = resp.Body.Close()
		return nil, ObjectInfo{}, ErrObjectNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_ = resp.Body.Close()
		return nil, ObjectInfo{}, fmt.Errorf("%w: gdrive status %d", ErrProviderRejected, resp.StatusCode)
	}
	return resp.Body, ObjectInfo{Key: cleanKey, Size: resp.ContentLength, ContentType: resp.Header.Get("Content-Type")}, nil
}

func (d GDriveDriver) Delete(ctx context.Context, key string) error {
	cleanKey, err := ValidateStorageKey(key)
	if err != nil {
		return err
	}
	u := fmt.Sprintf("%s/drive/v3/files/%s", d.baseURL, url.PathEscape(cleanKey))
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+d.cfg.AccessToken)

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%w: gdrive status %d", ErrProviderRejected, resp.StatusCode)
	}
	return nil
}

func (d GDriveDriver) Stat(ctx context.Context, key string) (ObjectInfo, error) {
	cleanKey, err := ValidateStorageKey(key)
	if err != nil {
		return ObjectInfo{}, err
	}
	u := fmt.Sprintf("%s/drive/v3/files/%s?fields=id,size,mimeType", d.baseURL, url.PathEscape(cleanKey))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return ObjectInfo{}, err
	}
	req.Header.Set("Authorization", "Bearer "+d.cfg.AccessToken)

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return ObjectInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return ObjectInfo{}, ErrObjectNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ObjectInfo{}, fmt.Errorf("%w: gdrive status %d", ErrProviderRejected, resp.StatusCode)
	}
	var out struct {
		ID       string `json:"id"`
		Size     int64  `json:"size,string"`
		MimeType string `json:"mimeType"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return ObjectInfo{Key: cleanKey, Size: out.Size, ContentType: out.MimeType}, nil
}
