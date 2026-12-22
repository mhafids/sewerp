package storages

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type S3Config struct {
	Endpoint       string
	Region         string
	Bucket         string
	AccessKey      string
	SecretKey      string
	ForcePathStyle bool
	HTTPClient     *http.Client
	DriverName     string
}

type S3Driver struct {
	cfg        S3Config
	httpClient *http.Client
	driverName string
}

func NewS3Driver(cfg S3Config) S3Driver {
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	name := cfg.DriverName
	if name == "" {
		name = "s3"
	}
	if cfg.Region == "" {
		cfg.Region = "us-east-1"
	}
	return S3Driver{
		cfg:        cfg,
		httpClient: client,
		driverName: name,
	}
}

func (d S3Driver) Name() string { return d.driverName }

func (d S3Driver) objectURL(key string) (string, error) {
	cleanKey, err := ValidateStorageKey(key)
	if err != nil {
		return "", err
	}
	base := strings.TrimRight(d.cfg.Endpoint, "/")
	if d.cfg.ForcePathStyle {
		return fmt.Sprintf("%s/%s/%s", base, d.cfg.Bucket, cleanKey), nil
	}
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	u.Host = d.cfg.Bucket + "." + u.Host
	u.Path = "/" + cleanKey
	return u.String(), nil
}

func (d S3Driver) signRequest(req *http.Request, payloadHash string) {
	now := time.Now().UTC()
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")

	req.Header.Set("x-amz-date", amzDate)
	req.Header.Set("x-amz-content-sha256", payloadHash)
	if req.Host == "" {
		req.Host = req.URL.Host
	}

	canonicalURI := req.URL.EscapedPath()
	if canonicalURI == "" {
		canonicalURI = "/"
	}
	canonicalHeaders := fmt.Sprintf("host:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n", req.Host, payloadHash, amzDate)
	signedHeaders := "host;x-amz-content-sha256;x-amz-date"
	canonicalRequest := strings.Join([]string{
		req.Method,
		canonicalURI,
		req.URL.RawQuery,
		canonicalHeaders,
		signedHeaders,
		payloadHash,
	}, "\n")

	credentialScope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStamp, d.cfg.Region)
	crHash := sha256.Sum256([]byte(canonicalRequest))
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		credentialScope,
		hex.EncodeToString(crHash[:]),
	}, "\n")

	kDate := hmacSHA256([]byte("AWS4"+d.cfg.SecretKey), dateStamp)
	kRegion := hmacSHA256(kDate, d.cfg.Region)
	kService := hmacSHA256(kRegion, "s3")
	kSigning := hmacSHA256(kService, "aws4_request")
	sig := hex.EncodeToString(hmacSHA256(kSigning, stringToSign))

	auth := fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		d.cfg.AccessKey, credentialScope, signedHeaders, sig)
	req.Header.Set("Authorization", auth)
}

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(data))
	return mac.Sum(nil)
}

func (d S3Driver) Put(ctx context.Context, input PutObjectInput) (ObjectInfo, error) {
	targetURL, err := d.objectURL(input.Key)
	if err != nil {
		return ObjectInfo{}, err
	}
	payload, err := io.ReadAll(input.Body)
	if err != nil {
		return ObjectInfo{}, err
	}
	sum := sha256.Sum256(payload)
	payloadHash := hex.EncodeToString(sum[:])

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, targetURL, bytes.NewReader(payload))
	if err != nil {
		return ObjectInfo{}, err
	}
	if input.ContentType != "" {
		req.Header.Set("Content-Type", input.ContentType)
	} else {
		req.Header.Set("Content-Type", "application/octet-stream")
	}
	d.signRequest(req, payloadHash)

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return ObjectInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ObjectInfo{}, fmt.Errorf("%w: status %d", ErrProviderRejected, resp.StatusCode)
	}
	return ObjectInfo{
		Key:         input.Key,
		Size:        int64(len(payload)),
		ETag:        strings.Trim(resp.Header.Get("ETag"), `"`),
		ContentType: input.ContentType,
	}, nil
}

func (d S3Driver) Get(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error) {
	targetURL, err := d.objectURL(key)
	if err != nil {
		return nil, ObjectInfo{}, err
	}
	emptyHash := "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, ObjectInfo{}, err
	}
	d.signRequest(req, emptyHash)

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
		return nil, ObjectInfo{}, fmt.Errorf("%w: status %d", ErrProviderRejected, resp.StatusCode)
	}
	return resp.Body, ObjectInfo{
		Key:         key,
		Size:        resp.ContentLength,
		ETag:        strings.Trim(resp.Header.Get("ETag"), `"`),
		ContentType: resp.Header.Get("Content-Type"),
	}, nil
}

func (d S3Driver) Delete(ctx context.Context, key string) error {
	targetURL, err := d.objectURL(key)
	if err != nil {
		return err
	}
	emptyHash := "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, targetURL, nil)
	if err != nil {
		return err
	}
	d.signRequest(req, emptyHash)

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%w: status %d", ErrProviderRejected, resp.StatusCode)
	}
	return nil
}

func (d S3Driver) Stat(ctx context.Context, key string) (ObjectInfo, error) {
	targetURL, err := d.objectURL(key)
	if err != nil {
		return ObjectInfo{}, err
	}
	emptyHash := "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, targetURL, nil)
	if err != nil {
		return ObjectInfo{}, err
	}
	d.signRequest(req, emptyHash)

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return ObjectInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return ObjectInfo{}, ErrObjectNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ObjectInfo{}, fmt.Errorf("%w: status %d", ErrProviderRejected, resp.StatusCode)
	}
	return ObjectInfo{
		Key:         key,
		Size:        resp.ContentLength,
		ETag:        strings.Trim(resp.Header.Get("ETag"), `"`),
		ContentType: resp.Header.Get("Content-Type"),
	}, nil
}
