package storages

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type LocalDriver struct {
	root string
}

func NewLocalDriver(rootDir string) (LocalDriver, error) {
	abs, err := filepath.Abs(rootDir)
	if err != nil {
		return LocalDriver{}, fmt.Errorf("resolve local storage root: %w", err)
	}
	if err := os.MkdirAll(abs, 0o750); err != nil {
		return LocalDriver{}, fmt.Errorf("create local storage root: %w", err)
	}
	return LocalDriver{root: abs}, nil
}

func (d LocalDriver) Name() string { return "local" }

func (d LocalDriver) resolvePath(key string) (string, string, error) {
	cleanKey, err := ValidateStorageKey(key)
	if err != nil {
		return "", "", err
	}
	fullPath := filepath.Join(d.root, filepath.FromSlash(cleanKey))
	rel, err := filepath.Rel(d.root, fullPath)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", "", ErrInvalidKey
	}
	return cleanKey, fullPath, nil
}

func (d LocalDriver) Put(ctx context.Context, input PutObjectInput) (ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return ObjectInfo{}, err
	}
	cleanKey, fullPath, err := d.resolvePath(input.Key)
	if err != nil {
		return ObjectInfo{}, err
	}
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return ObjectInfo{}, fmt.Errorf("mkdir local storage dir: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return ObjectInfo{}, fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
		}
	}()

	written, err := io.Copy(tmp, input.Body)
	if err != nil {
		return ObjectInfo{}, fmt.Errorf("write local object: %w", err)
	}
	if err := tmp.Chmod(0o640); err != nil {
		return ObjectInfo{}, fmt.Errorf("chmod local object: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return ObjectInfo{}, fmt.Errorf("close temp object: %w", err)
	}
	if err := os.Rename(tmpName, fullPath); err != nil {
		return ObjectInfo{}, fmt.Errorf("commit local object: %w", err)
	}
	cleanup = false

	return ObjectInfo{
		Key:         cleanKey,
		Size:        written,
		ContentType: input.ContentType,
	}, nil
}

func (d LocalDriver) Get(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, ObjectInfo{}, err
	}
	cleanKey, fullPath, err := d.resolvePath(key)
	if err != nil {
		return nil, ObjectInfo{}, err
	}
	f, err := os.Open(fullPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ObjectInfo{}, ErrObjectNotFound
		}
		return nil, ObjectInfo{}, fmt.Errorf("open local object: %w", err)
	}
	st, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, ObjectInfo{}, fmt.Errorf("stat local object: %w", err)
	}
	return f, ObjectInfo{Key: cleanKey, Size: st.Size()}, nil
}

func (d LocalDriver) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	_, fullPath, err := d.resolvePath(key)
	if err != nil {
		return err
	}
	err = os.Remove(fullPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (d LocalDriver) Stat(ctx context.Context, key string) (ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return ObjectInfo{}, err
	}
	cleanKey, fullPath, err := d.resolvePath(key)
	if err != nil {
		return ObjectInfo{}, err
	}
	st, err := os.Stat(fullPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ObjectInfo{}, ErrObjectNotFound
		}
		return ObjectInfo{}, err
	}
	return ObjectInfo{Key: cleanKey, Size: st.Size()}, nil
}
