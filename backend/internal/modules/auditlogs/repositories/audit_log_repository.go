package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/modules/auditlogs/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type auditLogBunModel struct {
	bun.BaseModel `bun:"table:supporting.audit_logs,alias:al"`

	ID                      uuid.UUID       `bun:"id,pk,type:uuid"`
	Domain                  string          `bun:"domain"`
	Event                   string          `bun:"event"`
	OrderID                 string          `bun:"order_id"`
	PaymentMethodTypeCode   *string         `bun:"payment_method_type_code"`
	Amount                  *int64          `bun:"amount"`
	Fee                     *int64          `bun:"fee"`
	NetAmount               *int64          `bun:"net_amount"`
	Status                  *string         `bun:"status"`
	MaskedPaymentID         *string         `bun:"masked_payment_id"`
	MaskedLinkURL           *string         `bun:"masked_link_url"`
	ActorUserID             *string         `bun:"actor_user_id"`
	RedactedPreview         json.RawMessage `bun:"redacted_preview,type:jsonb"`
	ClientEncryptedEnvelope json.RawMessage `bun:"client_encrypted_envelope,type:jsonb"`
	ServerPayloadEnc        string          `bun:"server_payload_enc"`
	EncryptedDEK            string          `bun:"encrypted_dek"`
	KEKVersion              int16           `bun:"kek_version"`
	IPAddress               *string         `bun:"ip_address"`
	CreatedAt               time.Time       `bun:"created_at"`
}

type AuditLogRepository struct {
	db *bun.DB
}

func NewAuditLogRepository(db *bun.DB) AuditLogRepository {
	return AuditLogRepository{db: db}
}

func (r AuditLogRepository) Create(ctx context.Context, entry entities.AuditLog) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		row := auditLogBunModel{
			ID:                      entry.ID,
			Domain:                  entry.Domain,
			Event:                   entry.Event,
			OrderID:                 entry.OrderID,
			PaymentMethodTypeCode:   strPtrOrNil(entry.PaymentMethodTypeCode),
			Amount:                  entry.Amount,
			Fee:                     entry.Fee,
			NetAmount:               entry.NetAmount,
			Status:                  strPtrOrNil(entry.Status),
			MaskedPaymentID:         strPtrOrNil(entry.MaskedPaymentID),
			MaskedLinkURL:           strPtrOrNil(entry.MaskedLinkURL),
			ActorUserID:             strPtrOrNil(entry.ActorUserID),
			RedactedPreview:         entry.RedactedPreview,
			ClientEncryptedEnvelope: entry.ClientEncryptedEnvelope,
			ServerPayloadEnc:        entry.ServerPayloadEnc,
			EncryptedDEK:            entry.EncryptedDEK,
			KEKVersion:              entry.KEKVersion,
			IPAddress:               strPtrOrNil(entry.IPAddress),
			CreatedAt:               entry.CreatedAt,
		}
		if _, err := tx.NewInsert().Model(&row).Exec(ctx); err != nil {
			return fmt.Errorf("insert audit log: %w", err)
		}
		return nil
	})
}

func (r AuditLogRepository) List(ctx context.Context, filter entities.AuditLogListFilter) ([]entities.AuditLog, sharedmodel.PaginationMeta, error) {
	applyFilters := func(q *bun.SelectQuery) *bun.SelectQuery {
		if filter.Domain != "" {
			q = q.Where("al.domain = ?", filter.Domain)
		}
		if filter.Event != "" {
			q = q.Where("al.event = ?", filter.Event)
		}
		if filter.OrderID != "" {
			q = q.Where("al.order_id = ?", filter.OrderID)
		}
		return q
	}

	total, err := applyFilters(r.db.NewSelect().TableExpr("supporting.audit_logs AS al")).Count(ctx)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, fmt.Errorf("count audit logs: %w", err)
	}

	var rows []auditLogBunModel
	offset := (filter.Page - 1) * filter.PerPage
	err = applyFilters(r.db.NewSelect().Model(&rows)).
		OrderExpr("al.created_at DESC, al.id DESC").
		Limit(int64(filter.PerPage)).
		Offset(int64(offset)).
		Scan(ctx)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, fmt.Errorf("list audit logs: %w", err)
	}

	items := make([]entities.AuditLog, 0, len(rows))
	for i := range rows {
		r := rows[i]
		items = append(items, entities.AuditLog{
			ID:                      r.ID,
			Domain:                  r.Domain,
			Event:                   r.Event,
			OrderID:                 r.OrderID,
			PaymentMethodTypeCode:   derefStr(r.PaymentMethodTypeCode),
			Amount:                  r.Amount,
			Fee:                     r.Fee,
			NetAmount:               r.NetAmount,
			Status:                  derefStr(r.Status),
			MaskedPaymentID:         derefStr(r.MaskedPaymentID),
			MaskedLinkURL:           derefStr(r.MaskedLinkURL),
			ActorUserID:             derefStr(r.ActorUserID),
			RedactedPreview:         r.RedactedPreview,
			ClientEncryptedEnvelope: r.ClientEncryptedEnvelope,
			ServerPayloadEnc:        r.ServerPayloadEnc,
			EncryptedDEK:            r.EncryptedDEK,
			KEKVersion:              r.KEKVersion,
			IPAddress:               derefStr(r.IPAddress),
			CreatedAt:               r.CreatedAt,
		})
	}
	meta := sharedmodel.NewPaginationMeta(filter.Page, filter.PerPage, int(total), sharedmodel.MaxDeliverableRows)
	return items, meta, nil
}

func strPtrOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
