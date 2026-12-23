package usecases

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	infracrypto "github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/storages"
	auditentities "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/entities"
	audituc "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/usecases"
	"github.com/hikuga/sewerp/backend/internal/modules/sitesettings/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/sitesettings/repositories"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

type SiteSettingsUsecase struct {
	repo     repositories.SiteSettingsRepository
	storage  storages.Manager
	envelope infracrypto.EnvelopeCrypto
	auditUC  *audituc.AuditLogUsecase
}

func NewSiteSettingsUsecase(
	repo repositories.SiteSettingsRepository,
	storage storages.Manager,
	envelope infracrypto.EnvelopeCrypto,
	auditUC *audituc.AuditLogUsecase,
) SiteSettingsUsecase {
	return SiteSettingsUsecase{repo: repo, storage: storage, envelope: envelope, auditUC: auditUC}
}

func (u SiteSettingsUsecase) GetSettings(ctx context.Context) (entities.SiteSettings, error) {
	return u.repo.Get(ctx)
}

func (u SiteSettingsUsecase) UpdateSettings(ctx context.Context, input entities.SiteSettings, actorID *uuid.UUID, ip string) (entities.SiteSettings, error) {
	input.CompanyName = strings.TrimSpace(input.CompanyName)
	if input.CompanyName == "" {
		return entities.SiteSettings{}, fmt.Errorf("%w: nama perusahaan wajib diisi", sharedentities.ErrValidation)
	}
	if len(input.BankAccounts) > 20 {
		return entities.SiteSettings{}, fmt.Errorf("%w: maksimal 20 rekening", sharedentities.ErrValidation)
	}
	now := time.Now().UTC()
	accounts := make([]entities.BankAccount, 0, len(input.BankAccounts))
	for i, a := range input.BankAccounts {
		a.BankName = strings.TrimSpace(a.BankName)
		a.AccountNumber = strings.TrimSpace(a.AccountNumber)
		a.AccountHolder = strings.TrimSpace(a.AccountHolder)
		if a.BankName == "" || a.AccountNumber == "" || a.AccountHolder == "" {
			return entities.SiteSettings{}, fmt.Errorf("%w: nama bank, nomor rekening, dan atas nama wajib diisi", sharedentities.ErrValidation)
		}
		if a.ID == uuid.Nil {
			id, err := sharedentities.NewUUIDv7()
			if err != nil {
				return entities.SiteSettings{}, err
			}
			a.ID = id
		}
		a.SortOrder = i
		a.CreatedAt = now
		a.UpdatedAt = now
		accounts = append(accounts, a)
	}
	input.BankAccounts = accounts
	input.UpdatedByUserID = actorID

	updated, err := u.repo.Update(ctx, input)
	if err != nil {
		return entities.SiteSettings{}, err
	}
	u.recordAudit(ctx, "site_settings.updated", actorID, ip, map[string]any{
		"company_name": updated.CompanyName,
		"bank_count":   len(updated.BankAccounts),
	})
	return updated, nil
}

func (u SiteSettingsUsecase) UploadLogo(ctx context.Context, variant string, fileName string, raw []byte, actorID *uuid.UUID, ip string) (entities.SiteSettings, error) {
	if !entities.IsLogoVariant(variant) {
		return entities.SiteSettings{}, fmt.Errorf("%w: varian logo tidak valid", sharedentities.ErrValidation)
	}
	processed, err := ProcessLogo(raw, fileName)
	if err != nil {
		return entities.SiteSettings{}, err
	}

	oldLogo, oldErr := u.repo.GetLogo(ctx, variant)
	if oldErr != nil && !errors.Is(oldErr, sharedentities.ErrNotFound) {
		return entities.SiteSettings{}, oldErr
	}

	sum := sha256.Sum256(processed.Data)
	checksum := hex.EncodeToString(sum[:])
	aad := "site-logo:" + variant
	dek, err := u.envelope.GenerateDEK()
	if err != nil {
		return entities.SiteSettings{}, err
	}
	defer infracrypto.ZeroBytes(dek)

	wrappedDEK, kekVer, err := u.envelope.WrapDEK(dek, aad)
	if err != nil {
		return entities.SiteSettings{}, err
	}
	encrypted, err := u.envelope.EncryptField(dek, string(processed.Data), aad+":blob:"+checksum)
	if err != nil {
		return entities.SiteSettings{}, err
	}

	driver := u.storage.Active()
	key := fmt.Sprintf("site-settings/logos/%s-%s.enc", variant, uuid.NewString())
	obj, err := driver.Put(ctx, storages.PutObjectInput{
		Key:         key,
		Body:        bytes.NewReader([]byte(encrypted)),
		Size:        int64(len(encrypted)),
		ContentType: "application/octet-stream",
	})
	if err != nil {
		return entities.SiteSettings{}, fmt.Errorf("simpan logo: %w", err)
	}

	logo := entities.SiteLogo{
		Variant:         variant,
		StorageProvider: driver.Name(),
		StorageKey:      obj.Key,
		FileName:        processed.FileName,
		MimeType:        processed.MimeType,
		SizeBytes:       int64(len(processed.Data)),
		Width:           processed.Width,
		Height:          processed.Height,
		SHA256Checksum:  checksum,
		EncryptedDEK:    wrappedDEK,
		KEKVersion:      kekVer,
		UpdatedAt:       time.Now().UTC(),
	}
	if err := u.repo.UpsertLogo(ctx, logo); err != nil {
		_ = driver.Delete(ctx, obj.Key)
		return entities.SiteSettings{}, err
	}
	if oldErr == nil && oldLogo.StorageKey != "" && oldLogo.StorageKey != obj.Key {
		if oldDriver, err := u.storage.Driver(oldLogo.StorageProvider); err == nil {
			_ = oldDriver.Delete(ctx, oldLogo.StorageKey)
		}
	}

	u.recordAudit(ctx, "site_logo.uploaded", actorID, ip, map[string]any{
		"variant": variant, "mime_type": logo.MimeType, "size_bytes": logo.SizeBytes,
	})
	return u.repo.Get(ctx)
}

func (u SiteSettingsUsecase) DeleteLogo(ctx context.Context, variant string, actorID *uuid.UUID, ip string) (entities.SiteSettings, error) {
	if !entities.IsLogoVariant(variant) {
		return entities.SiteSettings{}, fmt.Errorf("%w: varian logo tidak valid", sharedentities.ErrValidation)
	}
	oldLogo, err := u.repo.GetLogo(ctx, variant)
	if err != nil {
		return entities.SiteSettings{}, err
	}
	if err := u.repo.DeleteLogo(ctx, variant); err != nil {
		return entities.SiteSettings{}, err
	}
	if driver, err := u.storage.Driver(oldLogo.StorageProvider); err == nil {
		_ = driver.Delete(ctx, oldLogo.StorageKey)
	}
	u.recordAudit(ctx, "site_logo.deleted", actorID, ip, map[string]any{"variant": variant})
	return u.repo.Get(ctx)
}

func (u SiteSettingsUsecase) OpenLogo(ctx context.Context, variant string) (entities.SiteLogo, []byte, error) {
	if !entities.IsLogoVariant(variant) {
		return entities.SiteLogo{}, nil, sharedentities.ErrNotFound
	}
	logo, err := u.repo.GetLogo(ctx, variant)
	if err != nil {
		return entities.SiteLogo{}, nil, err
	}
	driver, err := u.storage.Driver(logo.StorageProvider)
	if err != nil {
		return entities.SiteLogo{}, nil, err
	}
	rc, _, err := driver.Get(ctx, logo.StorageKey)
	if err != nil {
		return entities.SiteLogo{}, nil, err
	}
	defer rc.Close()
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(rc); err != nil {
		return entities.SiteLogo{}, nil, fmt.Errorf("baca logo: %w", err)
	}
	aad := "site-logo:" + variant
	dek, err := u.envelope.UnwrapDEK(logo.EncryptedDEK, logo.KEKVersion, aad)
	if err != nil {
		return entities.SiteLogo{}, nil, err
	}
	defer infracrypto.ZeroBytes(dek)
	plain, err := u.envelope.DecryptField(dek, buf.String(), aad+":blob:"+logo.SHA256Checksum)
	if err != nil {
		return entities.SiteLogo{}, nil, err
	}
	data := []byte(plain)
	sum := sha256.Sum256(data)
	if subtle.ConstantTimeCompare([]byte(hex.EncodeToString(sum[:])), []byte(logo.SHA256Checksum)) != 1 {
		return entities.SiteLogo{}, nil, fmt.Errorf("checksum logo tidak cocok")
	}
	return logo, data, nil
}

func (u SiteSettingsUsecase) recordAudit(ctx context.Context, event string, actorID *uuid.UUID, ip string, preview map[string]any) {
	if u.auditUC == nil {
		return
	}
	raw, _ := json.Marshal(preview)
	actor := ""
	if actorID != nil {
		actor = actorID.String()
	}
	_, _ = u.auditUC.RecordAuditLog(ctx, auditentities.AuditLog{
		Domain:                  "supporting",
		Event:                   event,
		OrderID:                 "site-settings",
		ActorUserID:             actor,
		RedactedPreview:         raw,
		ClientEncryptedEnvelope: json.RawMessage(`{}`),
		IPAddress:               ip,
	})
}
