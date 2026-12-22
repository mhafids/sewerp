package usecases

import (
	"context"
	"encoding/json"
	"time"

	infracrypto "github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/modules/auditlogs/entities"
	auditrepo "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/repositories"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type AuditLogUsecase struct {
	repo     auditrepo.AuditLogRepository
	envelope infracrypto.EnvelopeCrypto
}

func NewAuditLogUsecase(repo auditrepo.AuditLogRepository, envelope infracrypto.EnvelopeCrypto) AuditLogUsecase {
	return AuditLogUsecase{repo: repo, envelope: envelope}
}

func (u AuditLogUsecase) RecordAuditLog(ctx context.Context, entry entities.AuditLog) (entities.AuditLog, error) {
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.AuditLog{}, err
	}
	entry.ID = id
	entry.CreatedAt = time.Now().UTC()

	dek, err := u.envelope.GenerateDEK()
	if err != nil {
		return entities.AuditLog{}, err
	}
	defer infracrypto.ZeroBytes(dek)

	wrapped, kekVer, err := u.envelope.WrapDEK(dek, id.String())
	if err != nil {
		return entities.AuditLog{}, err
	}
	entry.EncryptedDEK = wrapped
	entry.KEKVersion = kekVer

	serverPayload, _ := json.Marshal(map[string]any{
		"domain":                    entry.Domain,
		"event":                     entry.Event,
		"order_id":                  entry.OrderID,
		"masked_payment_id":         entry.MaskedPaymentID,
		"masked_link_url":           entry.MaskedLinkURL,
		"client_encrypted_envelope": entry.ClientEncryptedEnvelope,
		"redacted_preview":          entry.RedactedPreview,
		"ip_address":                entry.IPAddress,
	})
	enc, err := u.envelope.EncryptField(dek, string(serverPayload), id.String()+":audit_payload")
	if err != nil {
		return entities.AuditLog{}, err
	}
	entry.ServerPayloadEnc = enc

	if err := u.repo.Create(ctx, entry); err != nil {
		return entities.AuditLog{}, err
	}
	return entry, nil
}

func (u AuditLogUsecase) ListAuditLogs(ctx context.Context, filter entities.AuditLogListFilter) ([]entities.AuditLog, sharedmodel.PaginationMeta, error) {
	return u.repo.List(ctx, filter)
}
