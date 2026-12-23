package storages

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type OneDriveConfig struct {
	AccessToken string
	FolderPath  string
	BaseURL     string // Optional override for testing; defaults to https://graph.microsoft.com
	HTTPClient  *http.Client
}

type OneDriveDriver struct {
	cfg        OneDriveConfig
	httpClient *http.Client
	baseURL    string
}

func NewOneDriveDriver(cfg OneDriveConfig) OneDriveDriver {
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = "https://graph.microsoft.com"
	}
	return OneDriveDriver{cfg: cfg, httpClient: client, baseURL: base}
}

func (d OneDriveDriver) Name() string { return "onedrive" }

func (d OneDriveDriver) itemPath(key string) (string, error) {
	cleanKey, err := ValidateStorageKey(key)
	if err != nil {
		return "", err
	}
	folder := strings.Trim(d.cfg.FolderPath, "/")
	if folder == "" {
		return cleanKey, nil
	}
	return folder + "/" + cleanKey, nil
}

func (d OneDriveDriver) Put(ctx context.Context, input PutObjectInput) (ObjectInfo, error) {
	fullPath, err := d.itemPath(input.Key)
	if err != nil {
		return ObjectInfo{}, err
	}
	payload, err := io.ReadAll(input.Body)
	if err != nil {
		return ObjectInfo{}, err
	}

	u := fmt.Sprintf("%s/v1.0/me/drive/root:/%s:/content", d.baseURL, fullPath)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, u, bytes.NewReader(payload))
	if err != nil {
		return ObjectInfo{}, err
	}
	req.Header.Set("Authorization", "Bearer "+d.cfg.AccessToken)
	if input.ContentType != "" {
		req.Header.Set("Content-Type", input.ContentType)
	} else {
		req.Header.Set("Content-Type", "application/octet-stream")
	}

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return ObjectInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ObjectInfo{}, fmt.Errorf("%w: onedrive status %d", ErrProviderRejected, resp.StatusCode)
	}
	return ObjectInfo{
		Key:         input.Key,
		Size:        int64(len(payload)),
		ContentType: input.ContentType,
	}, nil
}

func (d OneDriveDriver) Get(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error) {
	fullPath, err := d.itemPath(key)
	if err != nil {
		return nil, ObjectInfo{}, err
	}
	u := fmt.Sprintf("%s/v1.0/me/drive/root:/%s:/content", d.baseURL, fullPath)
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
		return nil, ObjectInfo{}, fmt.Errorf("%w: onedrive status %d", ErrProviderRejected, resp.StatusCode)
	}
	return resp.Body, ObjectInfo{Key: key, Size: resp.ContentLength, ContentType: resp.Header.Get("Content-Type")}, nil
}

func (d OneDriveDriver) Delete(ctx context.Context, key string) error {
	fullPath, err := d.itemPath(key)
	if err != nil {
		return err
	}
	u := fmt.Sprintf("%s/v1.0/me/drive/root:/%s", d.baseURL, fullPath)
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
		return fmt.Errorf("%w: onedrive status %d", ErrProviderRejected, resp.StatusCode)
	}
	return nil
}

func (d OneDriveDriver) Stat(ctx context.Context, key string) (ObjectInfo, error) {
	fullPath, err := d.itemPath(key)
	if err != nil {
		return ObjectInfo{}, err
	}
	u := fmt.Sprintf("%s/v1.0/me/drive/root:/%s", d.baseURL, fullPath)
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
		return ObjectInfo{}, fmt.Errorf("%w: onedrive status %d", ErrProviderRejected, resp.StatusCode)
	}
	var out struct {
		Size int64 `json:"size"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return ObjectInfo{Key: key, Size: out.Size}, nil
}
