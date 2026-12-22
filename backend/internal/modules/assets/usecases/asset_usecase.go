package usecases

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
	infracrypto "github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/storages"
	"github.com/hikuga/sewerp/backend/internal/modules/assets/entities"
	assetrepo "github.com/hikuga/sewerp/backend/internal/modules/assets/repositories"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type AssetConfig struct {
	UploadKeyTTLSeconds int
	LinkTTLSeconds      int
	AccessWindowSeconds int
	StreamTimeoutSec    int
	MaxSizeBytes        int64
}

type AssetStreamResult struct {
	Asset    entities.Asset
	Data     []byte
	Deadline time.Time
}

type AssetUsecase struct {
	repo     assetrepo.AssetRepository
	storage  storages.Manager
	envelope infracrypto.EnvelopeCrypto
	cfg      AssetConfig
}

func NewAssetUsecase(
	repo assetrepo.AssetRepository,
	storage storages.Manager,
	envelope infracrypto.EnvelopeCrypto,
	cfg AssetConfig,
) AssetUsecase {
	return AssetUsecase{
		repo:     repo,
		storage:  storage,
		envelope: envelope,
		cfg:      cfg,
	}
}

func (u AssetUsecase) CreateUploadKey(ctx context.Context, purpose entities.AssetPurpose, fileName, mimeType string, sizeBytes int64) (entities.UploadKey, error) {
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.UploadKey{}, err
	}
	rawToken, tokenHash, err := generateRandomTokenAndHash()
	if err != nil {
		return entities.UploadKey{}, err
	}
	now := time.Now().UTC()
	ttl := time.Duration(u.cfg.UploadKeyTTLSeconds) * time.Second
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}

	uk := entities.UploadKey{
		ID:                id,
		KeyHash:           tokenHash,
		RawKey:            rawToken,
		Purpose:           purpose,
		DeclaredFileName:  sanitizeFileName(fileName),
		DeclaredMimeType:  mimeType,
		DeclaredSizeBytes: sizeBytes,
		Status:            "pending",
		ExpiresAt:         now.Add(ttl),
		CreatedAt:         now,
	}
	if err := u.repo.CreateUploadKey(ctx, uk); err != nil {
		return entities.UploadKey{}, err
	}
	return uk, nil
}

func (u AssetUsecase) UploadAsset(ctx context.Context, rawUploadKey string, purpose entities.AssetPurpose, rawFileName string, fileBytes []byte) (entities.Asset, error) {
	if rawUploadKey == "" {
		return entities.Asset{}, entities.ErrUploadKeyInvalid
	}
	if int64(len(fileBytes)) == 0 || int64(len(fileBytes)) > u.cfg.MaxSizeBytes {
		return entities.Asset{}, fmt.Errorf("%w: ukuran file tidak valid", sharedentities.ErrValidation)
	}

	keyHash := hashToken(rawUploadKey)
	uk, err := u.repo.ClaimUploadKey(ctx, keyHash, purpose)
	if err != nil {
		return entities.Asset{}, err
	}

	// Verify actual size matches declared size (reject spoofed size)
	if int64(len(fileBytes)) != uk.DeclaredSizeBytes {
		return entities.Asset{}, fmt.Errorf("%w: ukuran file (%d) tidak cocok dengan metadata (%d)", entities.ErrMetadataSpoofed, len(fileBytes), uk.DeclaredSizeBytes)
	}

	inspected, err := InspectAndNormalizeAsset(fileBytes, uk.DeclaredMimeType, rawFileName)
	if err != nil {
		return entities.Asset{}, err
	}

	sum := sha256.Sum256(inspected.Data)
	checksumHex := hex.EncodeToString(sum[:])

	assetID, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.Asset{}, err
	}
	now := time.Now().UTC()
	assetIDStr := assetID.String()

	dek, err := u.envelope.GenerateDEK()
	if err != nil {
		return entities.Asset{}, err
	}
	defer infracrypto.ZeroBytes(dek)

	wrappedDEK, kekVer, err := u.envelope.WrapDEK(dek, assetIDStr)
	if err != nil {
		return entities.Asset{}, err
	}

	origNameEnc, err := u.envelope.EncryptField(dek, sanitizeFileName(rawFileName), assetIDStr+":original_name")
	if err != nil {
		return entities.Asset{}, err
	}

	// Encrypt binary payload with DEK before writing to storage
	encryptedBlobB64, err := u.envelope.EncryptField(dek, string(inspected.Data), assetIDStr+":blob:"+checksumHex)
	if err != nil {
		return entities.Asset{}, err
	}
	encryptedBlob := []byte(encryptedBlobB64)

	driver := u.storage.Active()
	storageKey := fmt.Sprintf("%s/%s/%s.enc", string(purpose), now.Format("2006/01"), assetIDStr)
	objInfo, err := driver.Put(ctx, storages.PutObjectInput{
		Key:         storageKey,
		Body:        bytes.NewReader(encryptedBlob),
		Size:        int64(len(encryptedBlob)),
		ContentType: "application/octet-stream",
	})
	if err != nil {
		return entities.Asset{}, fmt.Errorf("store encrypted asset: %w", err)
	}

	rec := entities.AssetRecord{
		ID:              assetID,
		Purpose:         purpose,
		StorageProvider: driver.Name(),
		StorageKey:      objInfo.Key,
		FileName:        inspected.FileName,
		OriginalNameEnc: origNameEnc,
		MimeType:        inspected.MimeType,
		SizeBytes:       int64(len(inspected.Data)),
		Width:           inspected.Width,
		Height:          inspected.Height,
		SHA256Checksum:  checksumHex,
		EncryptedDEK:    wrappedDEK,
		KEKVersion:      kekVer,
		UploadKeyID:     uk.ID,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := u.repo.CreateAsset(ctx, rec); err != nil {
		_ = driver.Delete(ctx, objInfo.Key)
		return entities.Asset{}, err
	}

	return entities.Asset{
		ID:              rec.ID,
		Purpose:         rec.Purpose,
		StorageProvider: rec.StorageProvider,
		StorageKey:      rec.StorageKey,
		FileName:        rec.FileName,
		OriginalName:    sanitizeFileName(rawFileName),
		MimeType:        rec.MimeType,
		SizeBytes:       rec.SizeBytes,
		Width:           rec.Width,
		Height:          rec.Height,
		SHA256Checksum:  rec.SHA256Checksum,
		UploadKeyID:     rec.UploadKeyID,
		CreatedAt:       rec.CreatedAt,
		UpdatedAt:       rec.UpdatedAt,
	}, nil
}

func (u AssetUsecase) ListAssets(ctx context.Context, filter entities.AssetListFilter) ([]entities.Asset, sharedmodel.PaginationMeta, error) {
	offset := (filter.Page - 1) * filter.PerPage
	if offset >= sharedmodel.MaxDeliverableRows {
		return nil, sharedmodel.PaginationMeta{}, sharedentities.ErrPaginationCapExceeded
	}
	res, err := u.repo.List(ctx, filter)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, err
	}
	out := make([]entities.Asset, 0, len(res.Records))
	for i := range res.Records {
		a, err := u.decryptMetadata(res.Records[i])
		if err != nil {
			return nil, sharedmodel.PaginationMeta{}, err
		}
		out = append(out, a)
	}
	meta := sharedmodel.NewPaginationMeta(filter.Page, filter.PerPage, res.TotalMatching, sharedmodel.MaxDeliverableRows)
	return out, meta, nil
}

func (u AssetUsecase) GetAssetDetail(ctx context.Context, id uuid.UUID) (entities.Asset, error) {
	rec, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return entities.Asset{}, err
	}
	return u.decryptMetadata(rec)
}

func (u AssetUsecase) CreateAccessLink(ctx context.Context, assetID uuid.UUID, action entities.AccessAction, ttlSeconds, accessWindowSeconds int) (entities.AssetAccessLink, error) {
	if _, err := u.repo.FindByID(ctx, assetID); err != nil {
		return entities.AssetAccessLink{}, err
	}
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.AssetAccessLink{}, err
	}
	rawToken, tokenHash, err := generateRandomTokenAndHash()
	if err != nil {
		return entities.AssetAccessLink{}, err
	}

	if ttlSeconds <= 0 {
		ttlSeconds = u.cfg.LinkTTLSeconds
	}
	if accessWindowSeconds <= 0 {
		accessWindowSeconds = u.cfg.AccessWindowSeconds
	}

	now := time.Now().UTC()
	link := entities.AssetAccessLink{
		ID:                  id,
		AssetID:             assetID,
		TokenHash:           tokenHash,
		RawToken:            rawToken,
		Action:              action,
		ExpiresAt:           now.Add(time.Duration(ttlSeconds) * time.Second),
		AccessWindowSeconds: accessWindowSeconds,
		CreatedAt:           now,
	}
	if err := u.repo.CreateAccessLink(ctx, link); err != nil {
		return entities.AssetAccessLink{}, err
	}
	return link, nil
}

func (u AssetUsecase) OpenAssetWithToken(ctx context.Context, assetID uuid.UUID, rawToken string, action entities.AccessAction) (AssetStreamResult, error) {
	if rawToken == "" {
		return AssetStreamResult{}, entities.ErrAccessLinkExpired
	}
	rec, err := u.repo.FindByID(ctx, assetID)
	if err != nil {
		return AssetStreamResult{}, err
	}

	link, err := u.repo.ConsumeAccessLink(ctx, assetID, hashToken(rawToken), action)
	if err != nil {
		return AssetStreamResult{}, err
	}

	driver, err := u.storage.Driver(rec.StorageProvider)
	if err != nil {
		return AssetStreamResult{}, err
	}

	streamTimeout := time.Duration(u.cfg.StreamTimeoutSec) * time.Second
	if streamTimeout <= 0 {
		streamTimeout = 60 * time.Second
	}
	readCtx, cancel := context.WithTimeout(ctx, streamTimeout)
	defer cancel()

	rc, _, err := driver.Get(readCtx, rec.StorageKey)
	if err != nil {
		return AssetStreamResult{}, err
	}
	defer rc.Close()

	encBytes, err := io.ReadAll(io.LimitReader(rc, u.cfg.MaxSizeBytes*2))
	if err != nil {
		return AssetStreamResult{}, fmt.Errorf("read encrypted asset: %w", err)
	}

	assetIDStr := rec.ID.String()
	dek, err := u.envelope.UnwrapDEK(rec.EncryptedDEK, rec.KEKVersion, assetIDStr)
	if err != nil {
		return AssetStreamResult{}, err
	}
	defer infracrypto.ZeroBytes(dek)

	plaintextStr, err := u.envelope.DecryptField(dek, string(encBytes), assetIDStr+":blob:"+rec.SHA256Checksum)
	if err != nil {
		return AssetStreamResult{}, err
	}
	plaintext := []byte(plaintextStr)

	// Mandatory SHA-256 checksum verification on every view & download
	actualSum := sha256.Sum256(plaintext)
	actualHex := hex.EncodeToString(actualSum[:])
	if subtle.ConstantTimeCompare([]byte(actualHex), []byte(rec.SHA256Checksum)) != 1 {
		return AssetStreamResult{}, entities.ErrChecksumMismatch
	}

	asset, err := u.decryptMetadata(rec)
	if err != nil {
		return AssetStreamResult{}, err
	}

	deadline := time.Now().UTC().Add(streamTimeout)
	if link.EffectiveExpiresAt != nil && link.EffectiveExpiresAt.Before(deadline) {
		deadline = *link.EffectiveExpiresAt
	}

	return AssetStreamResult{
		Asset:    asset,
		Data:     plaintext,
		Deadline: deadline,
	}, nil
}

func (u AssetUsecase) DeleteAsset(ctx context.Context, id uuid.UUID) error {
	rec, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if err := u.repo.SoftDelete(ctx, id); err != nil {
		return err
	}
	if driver, err := u.storage.Driver(rec.StorageProvider); err == nil {
		_ = driver.Delete(ctx, rec.StorageKey)
	}
	return nil
}

func (u AssetUsecase) decryptMetadata(rec entities.AssetRecord) (entities.Asset, error) {
	idStr := rec.ID.String()
	dek, err := u.envelope.UnwrapDEK(rec.EncryptedDEK, rec.KEKVersion, idStr)
	if err != nil {
		return entities.Asset{}, fmt.Errorf("unwrap DEK for asset %s: %w", idStr, err)
	}
	defer infracrypto.ZeroBytes(dek)

	origName, err := u.envelope.DecryptField(dek, rec.OriginalNameEnc, idStr+":original_name")
	if err != nil {
		return entities.Asset{}, err
	}

	return entities.Asset{
		ID:              rec.ID,
		Purpose:         rec.Purpose,
		StorageProvider: rec.StorageProvider,
		StorageKey:      rec.StorageKey,
		FileName:        rec.FileName,
		OriginalName:    origName,
		MimeType:        rec.MimeType,
		SizeBytes:       rec.SizeBytes,
		Width:           rec.Width,
		Height:          rec.Height,
		SHA256Checksum:  rec.SHA256Checksum,
		UploadKeyID:     rec.UploadKeyID,
		CreatedAt:       rec.CreatedAt,
		UpdatedAt:       rec.UpdatedAt,
	}, nil
}

func generateRandomTokenAndHash() (string, string, error) {
	b := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return "", "", err
	}
	raw := base64.RawURLEncoding.EncodeToString(b)
	return raw, hashToken(raw), nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
