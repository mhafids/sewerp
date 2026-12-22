package storages

import (
	"context"
	"errors"
	"io"
	"path"
	"strings"
)

var (
	ErrObjectNotFound   = errors.New("storage object not found")
	ErrInvalidKey       = errors.New("invalid storage object key")
	ErrDriverNotFound   = errors.New("storage driver not configured")
	ErrProviderRejected = errors.New("storage provider rejected request")
)

type PutObjectInput struct {
	Key         string
	Body        io.Reader
	Size        int64
	ContentType string
	Metadata    map[string]string
}

type ObjectInfo struct {
	Key         string
	Size        int64
	ETag        string
	ContentType string
}

// StorageDriver defines a unified object storage contract across local and cloud providers.
type StorageDriver interface {
	Name() string
	Put(ctx context.Context, input PutObjectInput) (ObjectInfo, error)
	Get(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error)
	Delete(ctx context.Context, key string) error
	Stat(ctx context.Context, key string) (ObjectInfo, error)
}

// ValidateStorageKey rejects path traversal, null bytes, leading slashes, and empty keys.
func ValidateStorageKey(raw string) (string, error) {
	if raw == "" || strings.ContainsRune(raw, 0) || strings.Contains(raw, "\\") {
		return "", ErrInvalidKey
	}
	if strings.HasPrefix(raw, "/") || strings.Contains(raw, "..") {
		return "", ErrInvalidKey
	}
	cleaned := path.Clean(raw)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", ErrInvalidKey
	}
	return cleaned, nil
}
