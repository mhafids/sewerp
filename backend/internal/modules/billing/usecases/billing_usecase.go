package usecases

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/hikuga/sewerp/backend/internal/config"
	infracrypto "github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/logging"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/storages"
	"github.com/hikuga/sewerp/backend/internal/integration/belibayar"
	assetentities "github.com/hikuga/sewerp/backend/internal/modules/assets/entities"
	assetrepo "github.com/hikuga/sewerp/backend/internal/modules/assets/repositories"
	auditentities "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/entities"
	auditrepo "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/repositories"
	"github.com/hikuga/sewerp/backend/internal/modules/billing/entities"
	bilrepo "github.com/hikuga/sewerp/backend/internal/modules/billing/repositories"
	notifuc "github.com/hikuga/sewerp/backend/internal/modules/notifications/usecases"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

var (
	assetURLIDRegex   = regexp.MustCompile(`/api/v1/supporting/assets/([0-9a-fA-F-]{36})(?:/|$)`)
	belibayarRefRegex = regexp.MustCompile(`^[A-Za-z0-9_-]{5,50}$`)
	belibayarChannels = map[string]string{
		"BCA": "virtual_account", "BNI": "virtual_account", "BRI": "virtual_account",
		"MANDIRI": "virtual_account", "PERMATA": "virtual_account", "BSI": "virtual_account",
		"MUAMALAT": "virtual_account", "CIMB": "virtual_account", "SINARMAS": "virtual_account",
		"BNC": "virtual_account", "MAYBANK": "virtual_account", "MANDIRIPC": "virtual_account",
		"BCAPC": "virtual_account", "INDOMARET": "virtual_account", "ALFAMART": "virtual_account",
		"OVO": "ewallet", "DANA": "ewallet", "SPAY": "ewallet", "ASTRA": "ewallet", "SC": "ewallet",
		"QRIS": "qris", "CARD": "card",
	}
	belibayarChannelTypes = map[string]string{
		"VIRTUAL_ACCOUNT": string(entities.ChannelVirtualAccount),
		"EWALLET":         string(entities.ChannelEWallet),
		"QRIS":            string(entities.ChannelQRIS),
		"RETAIL_OUTLET":   string(entities.ChannelRetailOutlet),
		"CREDIT_CARD":     string(entities.ChannelCreditCard),
		"CARD":            string(entities.ChannelCreditCard),
	}
)

type RecordPaymentInput struct {
	OrderID         uuid.UUID
	Amount          int64
	Method          entities.PaymentMethod
	ReferenceNumber string
	PaymentDate     string
	ProofFilePath   string
	ProofAssetID    *uuid.UUID
	RecordedBy      uuid.UUID
}

type BillingOptions struct {
	EnableNotifications bool
	EnableBelibayar     bool
	EnableProofAssets   bool
}

type BillingUsecase struct {
	repo          bilrepo.BillingRepository
	auditRepo     auditrepo.AuditLogRepository
	assetRepo     assetrepo.AssetRepository
	storageMgr    storages.Manager
	envelope      infracrypto.EnvelopeCrypto
	blindIndexKey []byte
	cfg           config.Config
	belibayar     belibayar.Client
	notifier      notifuc.NotificationUsecase
	opts          BillingOptions
}

func NewBillingUsecase(
	repo bilrepo.BillingRepository,
	auditRepo auditrepo.AuditLogRepository,
	assetRepo assetrepo.AssetRepository,
	storageMgr storages.Manager,
	envelope infracrypto.EnvelopeCrypto,
	blindIndexKey []byte,
	cfg config.Config,
	belibayarClient belibayar.Client,
	notifier notifuc.NotificationUsecase,
	opts BillingOptions,
) BillingUsecase {
	return BillingUsecase{
		repo:          repo,
		auditRepo:     auditRepo,
		assetRepo:     assetRepo,
		storageMgr:    storageMgr,
		envelope:      envelope,
		blindIndexKey: blindIndexKey,
		cfg:           cfg,
		belibayar:     belibayarClient,
		notifier:      notifier,
		opts:          opts,
	}
}

func (u BillingUsecase) notify(ctx context.Context, title, message, tone, href string, metadata map[string]any) {
	if !u.opts.EnableNotifications {
		return
	}
	u.notifier.Notify(ctx, notifuc.NotifyInput{
		Title:    title,
		Message:  message,
		Tone:     tone,
		Href:     href,
		Metadata: metadata,
	})
}

func (u BillingUsecase) notifyOrderPaidIfLunas(ctx context.Context, orderID uuid.UUID) {
	summary, err := u.repo.FindBillingOrderByID(ctx, orderID)
	if err != nil {
		return
	}
	if summary.TotalAmount <= 0 || summary.PaidAmount < summary.TotalAmount {
		return
	}
	u.notify(ctx,
		"Pesanan sudah lunas",
		fmt.Sprintf("Order %s (%s) sudah LUNAS. Total: Rp %d.", summary.OrderNumber, summary.CustomerNameSnapshot, summary.TotalAmount),
		"success",
		"/orders/"+orderID.String(),
		map[string]any{"event": "order_fully_paid", "order_id": orderID.String(), "category": "payment"},
	)
	if summary.PaidAmount > summary.TotalAmount {
		u.notify(ctx,
			"Pembayaran lebih dari tagihan",
			fmt.Sprintf("Pesanan %s dibayar Rp %d, lebih Rp %d dari total. Selisihnya perlu ditindaklanjuti manual.", summary.OrderNumber, summary.PaidAmount, summary.TotalAmount),
			"warning",
			"/orders/"+orderID.String(),
			map[string]any{"event": "order_overpaid", "order_id": orderID.String(), "overpaid_amount": summary.PaidAmount - summary.TotalAmount, "category": "payment"},
		)
	}
}

func (u BillingUsecase) notifyPaymentVerified(ctx context.Context, p entities.Payment) {
	u.notify(ctx,
		"Pembayaran sudah dicek",
		fmt.Sprintf("Pembayaran Rp %d (%s) untuk pesanan %s sudah masuk.", p.Amount, methodLabel(p.PaymentMethod), p.OrderNumber),
		"success",
		"/orders/"+p.OrderID.String(),
		map[string]any{"event": "payment_verified", "order_id": p.OrderID.String(), "payment_id": p.ID.String(), "category": "payment"},
	)
	u.notifyOrderPaidIfLunas(ctx, p.OrderID)
}

func methodLabel(m entities.PaymentMethod) string {
	switch m {
	case entities.MethodQRIS:
		return "QRIS"
	case entities.MethodCash:
		return "Tunai"
	case entities.MethodManualTransfer, entities.MethodBankTransfer:
		return "Transfer Manual"
	case entities.MethodVirtualAccount:
		return "Virtual Account"
	case entities.MethodEWallet:
		return "E-Wallet"
	case entities.MethodRetailOutlet:
		return "Retail Outlet"
	case entities.MethodCreditCard:
		return "Kartu Kredit/Debit"
	default:
		return string(m)
	}
}

// recordAudit writes a supporting.audit_logs row best-effort. Billing writes
// must remain available even when the audit sink is degraded.
func (u BillingUsecase) recordAudit(ctx context.Context, event, orderID, status string, amount, fee, net *int64, actor uuid.UUID, preview map[string]any) {
	if u.auditRepo == (auditrepo.AuditLogRepository{}) {
		return
	}
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return
	}
	dek, err := u.envelope.GenerateDEK()
	if err != nil {
		return
	}
	defer infracrypto.ZeroBytes(dek)
	wrapped, kekVer, err := u.envelope.WrapDEK(dek, id.String())
	if err != nil {
		return
	}
	previewJSON, _ := json.Marshal(preview)
	payload := map[string]any{
		"domain":   "billing",
		"event":    event,
		"order_id": orderID,
		"status":   status,
		"actor":    actor.String(),
		"preview":  json.RawMessage(previewJSON),
	}
	payloadJSON, _ := json.Marshal(payload)
	enc, err := u.envelope.EncryptField(dek, string(payloadJSON), id.String()+":audit_payload")
	if err != nil {
		return
	}
	actorStr := ""
	if actor != uuid.Nil {
		actorStr = actor.String()
	}
	entry := auditentities.AuditLog{
		ID:               id,
		Domain:           "billing",
		Event:            event,
		OrderID:          orderID,
		Status:           status,
		Amount:           amount,
		Fee:              fee,
		NetAmount:        net,
		ActorUserID:      actorStr,
		RedactedPreview:  previewJSON,
		ServerPayloadEnc: enc,
		EncryptedDEK:     wrapped,
		KEKVersion:       kekVer,
		CreatedAt:        time.Now().UTC(),
	}
	if err := u.auditRepo.Create(ctx, entry); err != nil {
		logging.Warn(ctx).Err(err).Str("event", "billing_audit_failed").Msg("gagal menulis audit billing")
	}
}

func (u BillingUsecase) RecordPayment(ctx context.Context, in RecordPaymentInput) (entities.Payment, error) {
	if in.Amount <= 0 {
		return entities.Payment{}, fmt.Errorf("%w: nominal pembayaran harus lebih dari 0", sharedentities.ErrValidation)
	}

	if _, err := u.repo.FindPendingGatewayPaymentByOrderID(ctx, in.OrderID); err == nil {
		return entities.Payment{}, fmt.Errorf("%w: masih ada pembayaran gateway pending untuk order ini. Selesaikan, batalkan, atau tunggu kedaluwarsa", sharedentities.ErrPaymentPending)
	} else if !errors.Is(err, sharedentities.ErrNotFound) {
		return entities.Payment{}, err
	}

	channelType := mapMethodToChannelType(in.Method)
	if channelType != "" {
		active, err := u.repo.HasActiveGatewayForChannel(ctx, channelType)
		if err != nil {
			return entities.Payment{}, err
		}
		if !active {
			return entities.Payment{}, fmt.Errorf("%w: metode pembayaran %s sedang dinonaktifkan di Payment Gateway", sharedentities.ErrValidation, in.Method)
		}
	}

	resolvedAssetID, resolvedPath, err := u.validatePaymentProof(ctx, in.Method, in.ProofAssetID, in.ProofFilePath)
	if err != nil {
		return entities.Payment{}, err
	}

	payID, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.Payment{}, err
	}
	now := time.Now().UTC()

	p := entities.Payment{
		ID:               payID,
		OrderID:          in.OrderID,
		Amount:           in.Amount,
		GrossAmount:      in.Amount,
		GatewayFee:       0,
		NetAmount:        in.Amount,
		PaymentMethod:    in.Method,
		Status:           entities.StatusRecorded,
		ReferenceNumber:  strings.TrimSpace(in.ReferenceNumber),
		PaymentDate:      in.PaymentDate,
		ProofFilePath:    resolvedPath,
		ProofAssetID:     resolvedAssetID,
		RecordedByUserID: in.RecordedBy,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := u.encryptPaymentFields(&p); err != nil {
		return entities.Payment{}, err
	}
	if err := u.repo.CreatePaymentWithOrderLock(ctx, &p); err != nil {
		return entities.Payment{}, err
	}

	u.notify(ctx,
		"Pembayaran menunggu dicek",
		fmt.Sprintf("Pembayaran Rp %d (%s) untuk pesanan %s sudah dicatat. Tinggal dicek dan diverifikasi.", p.Amount, methodLabel(p.PaymentMethod), p.OrderNumber),
		"info",
		"/orders/"+p.OrderID.String(),
		map[string]any{"event": "payment_pending", "order_id": p.OrderID.String(), "payment_id": p.ID.String(), "category": "payment"},
	)
	u.recordAudit(ctx, "payment_recorded", p.OrderID.String(), string(p.Status), &p.Amount, nil, nil, in.RecordedBy, map[string]any{"payment_id": p.ID.String(), "method": string(p.PaymentMethod)})
	return p, nil
}

func (u BillingUsecase) ListPayments(ctx context.Context, filter entities.PaymentListFilter) ([]entities.Payment, sharedmodel.PaginationMeta, error) {
	items, meta, err := u.repo.ListPayments(ctx, filter)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, err
	}
	for i := range items {
		if err := u.decryptPaymentFields(&items[i]); err != nil {
			logging.Warn(ctx).
				Err(err).
				Str("event", "payment_decrypt_skipped").
				Str("payment_id", items[i].ID.String()).
				Msg("gagal mendekripsi field payment; baris tetap ditampilkan tanpa data sensitif")
		}
	}
	return items, meta, nil
}

func (u BillingUsecase) GetPaymentDetail(ctx context.Context, id uuid.UUID) (entities.Payment, error) {
	p, err := u.repo.FindPaymentByID(ctx, id)
	if err != nil {
		return entities.Payment{}, err
	}
	if err := u.decryptPaymentFields(&p); err != nil {
		return entities.Payment{}, err
	}
	return p, nil
}

func (u BillingUsecase) VerifyPayment(ctx context.Context, id uuid.UUID, verifiedBy uuid.UUID) (entities.Payment, error) {
	p, err := u.repo.VerifyPaymentTx(ctx, id, verifiedBy, time.Now().UTC())
	if err != nil {
		return entities.Payment{}, err
	}
	_ = u.decryptPaymentFields(&p)
	u.notifyPaymentVerified(ctx, p)
	u.recordAudit(ctx, "payment_verified", p.OrderID.String(), string(entities.StatusVerified), &p.Amount, &p.GatewayFee, &p.NetAmount, verifiedBy, map[string]any{"payment_id": p.ID.String()})
	return p, nil
}

func (u BillingUsecase) VoidPayment(ctx context.Context, id uuid.UUID, voidedBy uuid.UUID, reason string) (entities.Payment, error) {
	trimmed := strings.TrimSpace(reason)
	if len(trimmed) < 5 || len(trimmed) > 300 {
		return entities.Payment{}, fmt.Errorf("%w: alasan pembatalan harus antara 5 hingga 300 karakter", sharedentities.ErrValidation)
	}
	existing, _ := u.repo.FindPaymentByID(ctx, id)
	if existing.GatewayStatus != nil && *existing.GatewayStatus == entities.GatewayStatusPending && existing.GatewayReference != "" && u.belibayar.Configured() {
		if _, err := u.belibayar.CancelPayment(ctx, existing.GatewayReference, trimmed); err != nil && !belibayar.IsCode(err, "NOT_CANCELLABLE") {
			logging.Warn(ctx).Err(err).Str("event", "belibayar_cancel_on_void_failed").Str("payment_id", id.String()).Msg("gagal membatalkan transaksi Belibayar saat void lokal")
		}
	}
	p, err := u.repo.VoidPaymentTx(ctx, id, voidedBy, trimmed, time.Now().UTC())
	if err != nil {
		return entities.Payment{}, err
	}
	_ = u.decryptPaymentFields(&p)
	u.notify(ctx,
		"Pembayaran dibatalkan",
		fmt.Sprintf("Pembayaran Rp %d untuk pesanan %s dibatalkan. Alasan: %s", p.Amount, p.OrderNumber, trimmed),
		"warning",
		"/orders/"+p.OrderID.String(),
		map[string]any{"event": "payment_voided", "order_id": p.OrderID.String(), "payment_id": p.ID.String(), "category": "payment"},
	)
	u.recordAudit(ctx, "payment_voided", p.OrderID.String(), string(entities.StatusVoided), &p.Amount, nil, nil, voidedBy, map[string]any{"payment_id": p.ID.String(), "reason": trimmed})
	return p, nil
}

func (u BillingUsecase) ListPaymentGateways(ctx context.Context, filter entities.PaymentGatewayListFilter) ([]entities.PaymentGateway, sharedmodel.PaginationMeta, error) {
	items, meta, err := u.repo.ListGateways(ctx, filter)
	if err != nil {
		return nil, sharedmodel.PaginationMeta{}, err
	}
	for i := range items {
		u.applyGatewayRuntimeEnv(&items[i])
	}
	return items, meta, nil
}

func (u BillingUsecase) GetPaymentGatewayDetail(ctx context.Context, id uuid.UUID) (entities.PaymentGateway, error) {
	gw, err := u.repo.FindGatewayByID(ctx, id)
	if err != nil {
		return entities.PaymentGateway{}, err
	}
	u.applyGatewayRuntimeEnv(&gw)
	return gw, nil
}

func (u BillingUsecase) UpdatePaymentGatewayStatus(ctx context.Context, id uuid.UUID, status entities.PaymentGatewayStatus) (entities.PaymentGateway, error) {
	gw, err := u.repo.UpdateGatewayStatus(ctx, id, status)
	if err != nil {
		return entities.PaymentGateway{}, err
	}
	u.applyGatewayRuntimeEnv(&gw)
	u.recordAudit(ctx, "gateway_status_updated", "", string(status), nil, nil, nil, uuid.Nil, map[string]any{"gateway_id": id.String(), "status": string(status)})
	return gw, nil
}

func (u BillingUsecase) UpdatePaymentGatewayFee(ctx context.Context, id uuid.UUID, feeType string, feeFlat *int64, feePercent *float64, feeBearer string, actor uuid.UUID) (entities.PaymentGateway, error) {
	feeType = strings.ToLower(strings.TrimSpace(feeType))
	feeBearer = strings.ToLower(strings.TrimSpace(feeBearer))
	if feeBearer != "customer" && feeBearer != "merchant" {
		return entities.PaymentGateway{}, fmt.Errorf("%w: fee_bearer harus customer atau merchant", sharedentities.ErrValidation)
	}
	switch feeType {
	case string(entities.GatewayFeeNone):
		zero := int64(0)
		feeFlat = &zero
		feePercent = nil
	case string(entities.GatewayFeeFlat):
		if feeFlat == nil || *feeFlat < 0 {
			return entities.PaymentGateway{}, fmt.Errorf("%w: fee_flat wajib dan tidak boleh negatif", sharedentities.ErrValidation)
		}
		feePercent = nil
	case string(entities.GatewayFeePercentage):
		if feePercent == nil || *feePercent < 0 || *feePercent > 100 {
			return entities.PaymentGateway{}, fmt.Errorf("%w: fee_percent wajib antara 0 sampai 100", sharedentities.ErrValidation)
		}
		feeFlat = nil
	case string(entities.GatewayFeeMixed):
		if (feeFlat == nil || *feeFlat < 0) || (feePercent == nil || *feePercent < 0 || *feePercent > 100) {
			return entities.PaymentGateway{}, fmt.Errorf("%w: fee mixed membutuhkan fee_flat dan fee_percent yang valid", sharedentities.ErrValidation)
		}
	default:
		return entities.PaymentGateway{}, fmt.Errorf("%w: fee_type tidak valid", sharedentities.ErrValidation)
	}
	gw, err := u.repo.UpdateGatewayFee(ctx, id, feeType, feeFlat, feePercent, feeBearer)
	if err != nil {
		return entities.PaymentGateway{}, err
	}
	u.recordAudit(ctx, "gateway_fee_updated", "", "", nil, feeFlat, nil, actor, map[string]any{
		"gateway_id": id.String(), "fee_type": feeType, "fee_flat": feeFlat, "fee_percent": feePercent, "fee_bearer": feeBearer,
	})
	return gw, nil
}

func isManualTransferBankGateway(gw entities.PaymentGateway) bool {
	return strings.EqualFold(strings.TrimSpace(gw.Provider), "Manual Transfer") && gw.ChannelType == "bank_transfer"
}

func (u BillingUsecase) ListGatewayAccounts(ctx context.Context, gatewayID uuid.UUID) ([]entities.PaymentGatewayAccount, error) {
	gw, err := u.repo.FindGatewayByID(ctx, gatewayID)
	if err != nil {
		return nil, err
	}
	if !isManualTransferBankGateway(gw) {
		return nil, fmt.Errorf("%w: rekening hanya untuk gateway Manual Transfer bank", sharedentities.ErrValidation)
	}
	return u.repo.ListGatewayAccounts(ctx, gatewayID)
}

func (u BillingUsecase) ListActiveManualTransferAccounts(ctx context.Context) ([]entities.PaymentGatewayAccount, error) {
	return u.repo.ListActiveManualTransferAccounts(ctx)
}

func (u BillingUsecase) GetGatewayAccountForUpdate(ctx context.Context, gatewayID, accountID uuid.UUID) (entities.PaymentGatewayAccount, error) {
	gw, err := u.repo.FindGatewayByID(ctx, gatewayID)
	if err != nil {
		return entities.PaymentGatewayAccount{}, err
	}
	if !isManualTransferBankGateway(gw) {
		return entities.PaymentGatewayAccount{}, fmt.Errorf("%w: rekening hanya untuk gateway Manual Transfer bank", sharedentities.ErrValidation)
	}
	return u.repo.FindGatewayAccountByID(ctx, gatewayID, accountID)
}

func (u BillingUsecase) CreateGatewayAccount(ctx context.Context, gatewayID uuid.UUID, accountNumber, accountHolder string, isPrimary, isActive bool, actor uuid.UUID) (entities.PaymentGatewayAccount, error) {
	gw, err := u.repo.FindGatewayByID(ctx, gatewayID)
	if err != nil {
		return entities.PaymentGatewayAccount{}, err
	}
	if !isManualTransferBankGateway(gw) {
		return entities.PaymentGatewayAccount{}, fmt.Errorf("%w: rekening hanya untuk gateway Manual Transfer bank", sharedentities.ErrValidation)
	}
	accountNumber = strings.TrimSpace(accountNumber)
	accountHolder = strings.TrimSpace(accountHolder)
	if accountNumber == "" || len(accountNumber) > 60 || accountHolder == "" || len(accountHolder) > 150 {
		return entities.PaymentGatewayAccount{}, fmt.Errorf("%w: nomor rekening dan atas nama wajib diisi", sharedentities.ErrValidation)
	}
	if isPrimary && !isActive {
		return entities.PaymentGatewayAccount{}, fmt.Errorf("%w: rekening primary harus aktif", sharedentities.ErrValidation)
	}
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.PaymentGatewayAccount{}, err
	}
	acc, err := u.repo.CreateGatewayAccount(ctx, entities.PaymentGatewayAccount{
		ID: id, GatewayID: gatewayID, AccountNumber: accountNumber, AccountHolder: accountHolder,
		IsPrimary: isPrimary, IsActive: isActive,
	})
	if err != nil {
		return entities.PaymentGatewayAccount{}, err
	}
	u.recordAudit(ctx, "gateway_account_created", "", "", nil, nil, nil, actor, map[string]any{
		"gateway_id": gatewayID.String(), "account_id": acc.ID.String(), "is_primary": acc.IsPrimary,
	})
	return acc, nil
}

func (u BillingUsecase) UpdateGatewayAccount(ctx context.Context, gatewayID, accountID uuid.UUID, accountNumber, accountHolder string, isPrimary, isActive bool, actor uuid.UUID) (entities.PaymentGatewayAccount, error) {
	gw, err := u.repo.FindGatewayByID(ctx, gatewayID)
	if err != nil {
		return entities.PaymentGatewayAccount{}, err
	}
	if !isManualTransferBankGateway(gw) {
		return entities.PaymentGatewayAccount{}, fmt.Errorf("%w: rekening hanya untuk gateway Manual Transfer bank", sharedentities.ErrValidation)
	}
	accountNumber = strings.TrimSpace(accountNumber)
	accountHolder = strings.TrimSpace(accountHolder)
	if accountNumber == "" || len(accountNumber) > 60 || accountHolder == "" || len(accountHolder) > 150 {
		return entities.PaymentGatewayAccount{}, fmt.Errorf("%w: nomor rekening dan atas nama wajib diisi", sharedentities.ErrValidation)
	}
	if isPrimary && !isActive {
		return entities.PaymentGatewayAccount{}, fmt.Errorf("%w: rekening primary harus aktif", sharedentities.ErrValidation)
	}
	acc, err := u.repo.UpdateGatewayAccount(ctx, entities.PaymentGatewayAccount{
		ID: accountID, GatewayID: gatewayID, AccountNumber: accountNumber, AccountHolder: accountHolder,
		IsPrimary: isPrimary, IsActive: isActive,
	})
	if err != nil {
		return entities.PaymentGatewayAccount{}, err
	}
	u.recordAudit(ctx, "gateway_account_updated", "", "", nil, nil, nil, actor, map[string]any{
		"gateway_id": gatewayID.String(), "account_id": accountID.String(), "is_primary": acc.IsPrimary, "is_active": acc.IsActive,
	})
	return acc, nil
}

func (u BillingUsecase) DeleteGatewayAccount(ctx context.Context, gatewayID, accountID uuid.UUID, actor uuid.UUID) error {
	gw, err := u.repo.FindGatewayByID(ctx, gatewayID)
	if err != nil {
		return err
	}
	if !isManualTransferBankGateway(gw) {
		return fmt.Errorf("%w: rekening hanya untuk gateway Manual Transfer bank", sharedentities.ErrValidation)
	}
	if err := u.repo.DeleteGatewayAccount(ctx, gatewayID, accountID); err != nil {
		return err
	}
	u.recordAudit(ctx, "gateway_account_deleted", "", "", nil, nil, nil, actor, map[string]any{
		"gateway_id": gatewayID.String(), "account_id": accountID.String(),
	})
	return nil
}

func (u BillingUsecase) applyGatewayRuntimeEnv(gw *entities.PaymentGateway) {
	if gw == nil || !strings.EqualFold(gw.Provider, "Belibayar") {
		return
	}
	switch u.belibayar.Environment() {
	case "live":
		gw.Environment = "production"
		gw.IsProdReady = true
		gw.RequiresAPIRepacement = false
	case "sandbox":
		gw.Environment = "sandbox"
		gw.IsProdReady = false
		gw.RequiresAPIRepacement = false
	default:
		gw.Environment = "sandbox"
		gw.IsProdReady = false
		gw.RequiresAPIRepacement = true
	}
}

func mapMethodToChannelType(method entities.PaymentMethod) string {
	switch method {
	case entities.MethodManualTransfer, entities.MethodBankTransfer:
		return "bank_transfer"
	case entities.MethodCash:
		return "cash"
	case entities.MethodQRIS:
		return "qris"
	case entities.MethodVirtualAccount:
		return "virtual_account"
	case entities.MethodEWallet:
		return "ewallet"
	case entities.MethodRetailOutlet:
		return "retail_outlet"
	case entities.MethodCreditCard:
		return "credit_card"
	default:
		return ""
	}
}

func (u BillingUsecase) ListBillingOrders(ctx context.Context, filter entities.OrderListFilter) ([]entities.OrderBillingSummary, sharedmodel.PaginationMeta, error) {
	return u.repo.ListBillingOrders(ctx, filter)
}

func (u BillingUsecase) GetBillingOrderDetail(ctx context.Context, id uuid.UUID) (entities.OrderBillingSummary, error) {
	return u.repo.FindBillingOrderByID(ctx, id)
}

func (u BillingUsecase) validatePaymentProof(ctx context.Context, method entities.PaymentMethod, proofAssetID *uuid.UUID, proofFilePath string) (*uuid.UUID, string, error) {
	trimmedPath := strings.TrimSpace(proofFilePath)
	if strings.Contains(trimmedPath, "..") || strings.ContainsRune(trimmedPath, '\x00') {
		return nil, "", fmt.Errorf("%w: proof_file_path tidak valid", sharedentities.ErrValidation)
	}

	needsProof := method == entities.MethodManualTransfer || method == entities.MethodBankTransfer
	if !needsProof && proofAssetID == nil && trimmedPath == "" {
		return nil, "", nil
	}
	if needsProof && proofAssetID == nil && trimmedPath == "" {
		return nil, "", fmt.Errorf("%w: bukti transfer wajib berupa tepat 1 foto gambar yang valid", sharedentities.ErrValidation)
	}

	var pathAssetID *uuid.UUID
	if m := assetURLIDRegex.FindStringSubmatch(trimmedPath); len(m) == 2 {
		if parsed, err := sharedentities.ParseUUIDv7(m[1]); err == nil {
			pathAssetID = &parsed
		}
	}
	if proofAssetID != nil && pathAssetID != nil && *proofAssetID != *pathAssetID {
		return nil, "", fmt.Errorf("%w: proof_asset_id dan proof_file_path merujuk ke aset yang berbeda", sharedentities.ErrValidation)
	}
	effectiveAssetID := proofAssetID
	if effectiveAssetID == nil {
		effectiveAssetID = pathAssetID
	}

	if effectiveAssetID != nil {
		assetRec, err := u.assetRepo.FindByID(ctx, *effectiveAssetID)
		if err != nil {
			return nil, "", fmt.Errorf("%w: aset bukti pembayaran tidak ditemukan", sharedentities.ErrValidation)
		}
		if assetRec.Purpose != assetentities.PurposePaymentProof {
			return nil, "", fmt.Errorf("%w: aset bukti pembayaran harus memiliki purpose payment_proof", sharedentities.ErrValidation)
		}
		if !isAllowedImageMime(assetRec.MimeType) {
			return nil, "", fmt.Errorf("%w: format foto bukti harus image/jpeg, image/png, atau image/webp", sharedentities.ErrValidation)
		}
		if u.opts.EnableProofAssets {
			driver := u.storageMgr.Active()
			if driver != nil {
				rc, _, err := driver.Get(ctx, assetRec.StorageKey)
				if err != nil {
					return nil, "", fmt.Errorf("%w: gagal membaca file bukti pembayaran", sharedentities.ErrValidation)
				}
				var buf bytes.Buffer
				_, _ = buf.ReadFrom(rc)
				_ = rc.Close()

				dek, err := u.envelope.UnwrapDEK(assetRec.EncryptedDEK, assetRec.KEKVersion, assetRec.ID.String())
				if err != nil {
					return nil, "", fmt.Errorf("%w: gagal memverifikasi enkripsi bukti pembayaran", sharedentities.ErrValidation)
				}
				plainStr, err := u.envelope.DecryptField(dek, buf.String(), assetRec.ID.String()+":blob:"+assetRec.SHA256Checksum)
				infracrypto.ZeroBytes(dek)
				if err != nil || !hasValidImageMagicBytes([]byte(plainStr)) {
					return nil, "", fmt.Errorf("%w: isi file bukti pembayaran bukan gambar JPEG/PNG/WEBP yang valid", sharedentities.ErrValidation)
				}
			}
		}
		if trimmedPath == "" {
			trimmedPath = fmt.Sprintf("/api/v1/supporting/assets/%s/view", effectiveAssetID.String())
		}
		return effectiveAssetID, trimmedPath, nil
	}
	return nil, "", fmt.Errorf("%w: bukti pembayaran harus merujuk ke asset gambar (JPEG/PNG/WEBP) yang valid", sharedentities.ErrValidation)
}

func isAllowedImageMime(mime string) bool {
	return sharedmodel.IsEnumValue(sharedmodel.EnumMimeImage, strings.ToLower(strings.TrimSpace(mime)))
}

func hasValidImageMagicBytes(raw []byte) bool {
	if len(raw) >= 12 && string(raw[:4]) == "RIFF" && string(raw[8:12]) == "WEBP" {
		return true
	}
	if len(raw) >= 8 && bytes.Equal(raw[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		return true
	}
	if len(raw) >= 3 && raw[0] == 0xFF && raw[1] == 0xD8 && raw[2] == 0xFF {
		return true
	}
	return false
}

// SanitizeReturnURL returns the URL when it is a public http(s) URL, and ""
// when it must be omitted (localhost/private hosts, non-http schemes).
func SanitizeReturnURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	u, err := url.Parse(trimmed)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || host == "127.0.0.1" || host == "::1" || host == "0.0.0.0" || strings.HasSuffix(host, ".local") {
		return ""
	}
	if ip := net.ParseIP(host); ip != nil && (ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() || ip.IsLinkLocalUnicast()) {
		return ""
	}
	return trimmed
}

func (u BillingUsecase) encryptPaymentFields(p *entities.Payment) error {
	dek, err := u.envelope.GenerateDEK()
	if err != nil {
		return err
	}
	defer infracrypto.ZeroBytes(dek)

	idStr := p.ID.String()
	wrapped, kekVer, err := u.envelope.WrapDEK(dek, idStr)
	if err != nil {
		return err
	}
	p.EncryptedDEK = wrapped
	p.KEKVersion = kekVer

	if p.ReferenceNumber != "" {
		enc, err := u.envelope.EncryptField(dek, p.ReferenceNumber, idStr+":reference_number")
		if err != nil {
			return err
		}
		p.ReferenceNumberEnc = enc
		p.ReferenceNumberBlindIdx = infracrypto.ComputeBlindIndex(u.blindIndexKey, strings.ToUpper(strings.TrimSpace(p.ReferenceNumber)))
	}
	if p.ProofFilePath != "" {
		enc, err := u.envelope.EncryptField(dek, p.ProofFilePath, idStr+":proof_file_path")
		if err != nil {
			return err
		}
		p.ProofFilePathEnc = enc
	}
	if p.PaymentLinkURL != "" {
		enc, err := u.envelope.EncryptField(dek, p.PaymentLinkURL, idStr+":payment_link_url")
		if err != nil {
			return err
		}
		p.PaymentLinkURLEnc = enc
	}
	if p.PaymentCode != "" {
		enc, err := u.envelope.EncryptField(dek, p.PaymentCode, idStr+":payment_code")
		if err != nil {
			return err
		}
		p.PaymentCodeEnc = enc
	}
	if p.QRContent != "" {
		enc, err := u.envelope.EncryptField(dek, p.QRContent, idStr+":qr_content")
		if err != nil {
			return err
		}
		p.QRContentEnc = enc
	}
	return nil
}

func (u BillingUsecase) decryptPaymentFields(p *entities.Payment) error {
	if p.EncryptedDEK == "" {
		return nil
	}
	dek, err := u.envelope.UnwrapDEK(p.EncryptedDEK, p.KEKVersion, p.ID.String())
	if err != nil {
		return err
	}
	defer infracrypto.ZeroBytes(dek)

	idStr := p.ID.String()
	if p.ReferenceNumberEnc != "" {
		pt, err := u.envelope.DecryptField(dek, p.ReferenceNumberEnc, idStr+":reference_number")
		if err != nil {
			return err
		}
		p.ReferenceNumber = pt
	}
	if p.ProofFilePathEnc != "" {
		pt, err := u.envelope.DecryptField(dek, p.ProofFilePathEnc, idStr+":proof_file_path")
		if err != nil {
			return err
		}
		p.ProofFilePath = pt
	}
	if p.PaymentLinkURLEnc != "" {
		pt, err := u.envelope.DecryptField(dek, p.PaymentLinkURLEnc, idStr+":payment_link_url")
		if err != nil {
			return err
		}
		p.PaymentLinkURL = pt
	}
	if p.PaymentCodeEnc != "" {
		pt, err := u.envelope.DecryptField(dek, p.PaymentCodeEnc, idStr+":payment_code")
		if err != nil {
			return err
		}
		p.PaymentCode = pt
	}
	if p.QRContentEnc != "" {
		pt, err := u.envelope.DecryptField(dek, p.QRContentEnc, idStr+":qr_content")
		if err != nil {
			return err
		}
		p.QRContent = pt
	}
	return nil
}

func (u BillingUsecase) encryptFieldForPayment(p entities.Payment, plain, aadSuffix string) string {
	if p.EncryptedDEK == "" || strings.TrimSpace(plain) == "" {
		return ""
	}
	dek, err := u.envelope.UnwrapDEK(p.EncryptedDEK, p.KEKVersion, p.ID.String())
	if err != nil {
		return ""
	}
	defer infracrypto.ZeroBytes(dek)
	enc, err := u.envelope.EncryptField(dek, plain, p.ID.String()+aadSuffix)
	if err != nil {
		return ""
	}
	return enc
}

func (u BillingUsecase) encryptRawForPayment(p entities.Payment, raw []byte) string {
	return u.encryptFieldForPayment(p, string(raw), ":webhook_raw_payload")
}

// ---- Belibayar --------------------------------------------------------------

type BelibayarPaymentInput struct {
	OrderID          uuid.UUID
	GatewayID        uuid.UUID
	Amount           int64
	ExpiresInMinutes int
	CallbackURL      string
	SuccessReturnURL string
	CancelReturnURL  string
	RecordedBy       uuid.UUID
}

type BelibayarLinkInput struct {
	Reference       string
	Amount          int64
	ChannelsAllowed []string
	Description     string
	CustomerName    string
	CustomerEmail   string
	CustomerPhone   string
	ExpiryMinutes   int
	SuccessURL      string
	FailureURL      string
	CreatedBy       uuid.UUID
}

type BelibayarStaticQRInput struct {
	Label     string
	Reference string
	CreatedBy uuid.UUID
}

type WithdrawInquiryInput struct {
	DestinationType string
	BankCode        string
	AccountNo       string
	Amount          int64
}

type WithdrawInput struct {
	Reference   string
	Amount      int64
	InquiryID   int64
	AccountName string
	Type        string
	Gratis      *bool
	Remark      string
}

func (u BillingUsecase) BelibayarStatus() map[string]any {
	return map[string]any{
		"configured":         u.belibayar.Configured(),
		"environment":        u.belibayar.Environment(),
		"sandbox":            u.belibayar.Sandbox(),
		"live":               u.belibayar.Live(),
		"webhook_configured": u.belibayar.WebhookConfigured(),
		"base_url":           u.cfg.BelibayarBaseURL,
	}
}

func (u BillingUsecase) requireBelibayar() error {
	if !u.belibayar.Configured() {
		return fmt.Errorf("%w: kredensial Belibayar belum diisi di environment (BELIBAYAR_API_KEY/BELIBAYAR_SECRET_KEY)", sharedentities.ErrPreconditionFailed)
	}
	return nil
}

func (u BillingUsecase) BelibayarChannels(ctx context.Context) ([]belibayar.Channel, error) {
	if err := u.requireBelibayar(); err != nil {
		return nil, err
	}
	channels, err := u.belibayar.Channels(ctx)
	if err != nil {
		return nil, u.mapBelibayarError(err)
	}
	return channels, nil
}

func (u BillingUsecase) BelibayarBalance(ctx context.Context) (belibayar.Balance, error) {
	if err := u.requireBelibayar(); err != nil {
		return belibayar.Balance{}, err
	}
	bal, err := u.belibayar.Balance(ctx)
	if err != nil {
		return belibayar.Balance{}, u.mapBelibayarError(err)
	}
	return bal, nil
}

func (u BillingUsecase) BelibayarBanks(ctx context.Context) (belibayar.Banks, error) {
	if err := u.requireBelibayar(); err != nil {
		return belibayar.Banks{}, err
	}
	banks, err := u.belibayar.Banks(ctx)
	if err != nil {
		return belibayar.Banks{}, u.mapBelibayarError(err)
	}
	return banks, nil
}

func (u BillingUsecase) SyncBelibayarGateways(ctx context.Context, actor uuid.UUID) (map[string]any, error) {
	channels, err := u.BelibayarChannels(ctx)
	if err != nil {
		return nil, err
	}
	env := "sandbox"
	isProd := false
	if u.belibayar.Live() {
		env = "production"
		isProd = true
	}
	created, updated := 0, 0
	for _, ch := range channels {
		code := strings.ToUpper(strings.TrimSpace(ch.Code))
		if code == "" {
			continue
		}
		method := strings.ToLower(strings.TrimSpace(ch.Method))
		channelType := belibayarChannelTypes[strings.ToUpper(method)]
		if channelType == "" {
			switch method {
			case "virtual_account":
				channelType = string(entities.ChannelVirtualAccount)
			case "ewallet":
				channelType = string(entities.ChannelEWallet)
			case "qris":
				channelType = string(entities.ChannelQRIS)
			case "card":
				channelType = string(entities.ChannelCreditCard)
			default:
				continue
			}
		}
		id, _ := sharedentities.NewUUIDv7()
		dek, err := u.envelope.GenerateDEK()
		if err != nil {
			return nil, err
		}
		wrapped, kekVer, err := u.envelope.WrapDEK(dek, id.String())
		infracrypto.ZeroBytes(dek)
		if err != nil {
			return nil, err
		}
		gw := entities.PaymentGateway{
			ID:             id,
			Name:           "Belibayar " + code,
			Provider:       "Belibayar",
			ChannelType:    channelType,
			Status:         entities.GatewayActive,
			Environment:    env,
			IsProdReady:    isProd,
			LogoURL:        ch.LogoURL,
			Description:    "Pembayaran " + firstNonEmpty(ch.Name, code) + " via Belibayar Direct API.",
			FeeType:        string(entities.GatewayFeeNone),
			FeeFlat:        int64Ptr(0),
			FeeBearer:      "customer",
			MethodTypeCode: code,
			EncryptedDEK:   wrapped,
			KEKVersion:     kekVer,
		}
		if code == "CARD" {
			gw.Status = entities.GatewayInactive
		}
		result, err := u.repo.UpsertBelibayarGateway(ctx, gw)
		if err != nil {
			return nil, err
		}
		if result.CreatedAt.Equal(result.UpdatedAt) {
			created++
		} else {
			updated++
		}
	}
	u.recordAudit(ctx, "belibayar_gateways_synced", "", "", nil, nil, nil, actor, map[string]any{"created": created, "updated": updated})
	return map[string]any{"created": created, "updated": updated, "channels": len(channels)}, nil
}

func (u BillingUsecase) CreateBelibayarPayment(ctx context.Context, in BelibayarPaymentInput) (entities.Payment, error) {
	if err := u.requireBelibayar(); err != nil {
		return entities.Payment{}, err
	}
	if in.Amount <= 0 {
		return entities.Payment{}, fmt.Errorf("%w: nominal pembayaran harus lebih dari 0", sharedentities.ErrValidation)
	}
	gateway, err := u.repo.FindGatewayByID(ctx, in.GatewayID)
	if err != nil {
		return entities.Payment{}, err
	}
	if !strings.EqualFold(gateway.Provider, "Belibayar") {
		return entities.Payment{}, fmt.Errorf("%w: gateway bukan Belibayar", sharedentities.ErrValidation)
	}
	if gateway.Status != entities.GatewayActive {
		return entities.Payment{}, fmt.Errorf("%w: channel %s sedang nonaktif", sharedentities.ErrValidation, gateway.Name)
	}
	order, err := u.repo.FindBillingOrderByID(ctx, in.OrderID)
	if err != nil {
		return entities.Payment{}, err
	}

	// Reuse an active pending payment so refreshing the page never creates a
	// duplicate upstream transaction.
	if existing, err := u.repo.FindPendingGatewayPaymentByOrderID(ctx, in.OrderID); err == nil {
		if u.isReusableGatewayPayment(existing) {
			if err := u.decryptPaymentFields(&existing); err != nil {
				return entities.Payment{}, err
			}
			return existing, nil
		}
		healed, ok, err := u.healStaleGatewayPayment(ctx, existing)
		if err != nil {
			return entities.Payment{}, err
		}
		if ok {
			_ = u.decryptPaymentFields(&healed)
			return healed, nil
		}
	} else if !errors.Is(err, sharedentities.ErrNotFound) {
		return entities.Payment{}, err
	}

	fee := CalculateGatewayFee(in.Amount, gateway.FeeType, gateway.FeeFlat, gateway.FeePercent)
	customerFee := int64(0)
	if strings.EqualFold(gateway.FeeBearer, "customer") {
		customerFee = fee
	}
	chargeAmount := in.Amount + customerFee

	channelCode := strings.ToUpper(strings.TrimSpace(gateway.MethodTypeCode))
	method, channel := belibayarPayMethod(channelCode, gateway.ChannelType)
	if method == "" {
		return entities.Payment{}, fmt.Errorf("%w: channel Belibayar tidak dikenali", sharedentities.ErrValidation)
	}
	paymentMethod := paymentMethodForBelibayar(method, channelCode)

	reference := newBelibayarReference("SEW")
	minutes := in.ExpiresInMinutes
	if minutes <= 0 {
		minutes = 1440
	}
	if minutes < 15 {
		minutes = 15
	}
	if minutes > 43200 {
		minutes = 43200
	}
	now := time.Now().UTC()
	expiry := now.Add(time.Duration(minutes) * time.Minute)

	name, email, phone := u.customerContact(ctx, order)
	req := belibayar.ChargeRequest{
		Reference:     reference,
		Amount:        chargeAmount,
		PayMethod:     belibayar.PayMethod{Method: method, Channel: channel},
		CustomerName:  name,
		CustomerEmail: email,
		CustomerPhone: phone,
		ExpiredTime:   expiry.Unix(),
	}
	if public := SanitizeReturnURL(in.CallbackURL); public != "" {
		req.CallbackURL = public
	}
	if public := SanitizeReturnURL(in.SuccessReturnURL); public != "" {
		req.RedirectURL = public
	}

	resp, err := u.belibayar.Charge(ctx, req)
	if err != nil {
		// PAYMENT_CREATION_FAILED / PROVIDER_UNAVAILABLE: the same reference is
		// idempotent, so query it before reporting failure.
		if remote, statusErr := u.belibayar.PaymentStatus(ctx, reference); statusErr == nil && remote.Reference != "" {
			resp = remote
		} else {
			return entities.Payment{}, u.mapBelibayarError(err)
		}
	}

	payID, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.Payment{}, err
	}
	respExpiry := expiry
	if resp.ExpiredAt > 0 {
		respExpiry = time.Unix(int64(resp.ExpiredAt), 0).UTC()
	}
	gatewayStatus := entities.GatewayStatusPending
	if strings.EqualFold(resp.Status, "paid") {
		gatewayStatus = entities.GatewayStatusPaid
	} else if strings.EqualFold(resp.Status, "expired") {
		gatewayStatus = entities.GatewayStatusExpired
	} else if strings.EqualFold(resp.Status, "cancelled") {
		gatewayStatus = entities.GatewayStatusCancelled
	}
	status := entities.StatusRecorded
	var verifiedAt *time.Time
	if gatewayStatus == entities.GatewayStatusPaid {
		status = entities.StatusVerified
		verifiedAt = &now
	}
	gwRef := firstNonEmpty(resp.Reference, reference)
	gwChannel := firstNonEmpty(resp.PaymentChannel, channelCode)
	p := entities.Payment{
		ID:                   payID,
		OrderID:              in.OrderID,
		Amount:               in.Amount,
		GrossAmount:          chargeAmount,
		GatewayFee:           customerFee,
		NetAmount:            in.Amount,
		PaymentMethod:        paymentMethod,
		Status:               status,
		PaymentDate:          now.Format("2006-01-02"),
		VerifiedAt:           verifiedAt,
		RecordedByUserID:     in.RecordedBy,
		GatewayName:          "Belibayar",
		GatewayID:            &gateway.ID,
		GatewayReference:     gwRef,
		GatewayTransactionID: resp.TransactionID,
		GatewayMethodCode:    gwChannel,
		GatewayStatus:        &gatewayStatus,
		PaymentLinkURL:       resp.PaymentURL,
		PaymentCode:          resp.VANumber,
		QRContent:            resp.QRContent,
		QRURL:                resp.DisplayQRURL(),
		ExpiresAt:            &respExpiry,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
	if p.PaymentCode != "" {
		p.PaymentCodeType = "va_number"
		if channelCode == "INDOMARET" || channelCode == "ALFAMART" {
			p.PaymentCodeType = "retail_code"
		}
	}
	if err := u.encryptPaymentFields(&p); err != nil {
		return entities.Payment{}, err
	}
	if err := u.repo.CreatePaymentWithOrderLock(ctx, &p); err != nil {
		if errors.Is(err, sharedentities.ErrPaymentPending) {
			if pending, findErr := u.repo.FindPendingGatewayPaymentByOrderID(ctx, in.OrderID); findErr == nil {
				_ = u.decryptPaymentFields(&pending)
				return pending, nil
			}
		}
		return entities.Payment{}, err
	}

	ledger := belibayarLedgerFromPayment(p, resp, "payment", "")
	if err := u.repo.InsertBelibayarTransaction(ctx, ledger); err != nil {
		logging.Warn(ctx).Err(err).Str("event", "belibayar_ledger_insert_failed").Msg("gagal mencatat log transaksi Belibayar")
	}
	if status == entities.StatusVerified {
		u.notifyPaymentVerified(ctx, p)
	} else {
		u.notify(ctx,
			"Instruksi pembayaran siap",
			fmt.Sprintf("Silakan selesaikan pembayaran %s Rp %d untuk pesanan %s.", methodLabel(p.PaymentMethod), p.GrossAmount, order.OrderNumber),
			"info",
			"/orders/"+p.OrderID.String(),
			map[string]any{"event": "payment_pending", "order_id": p.OrderID.String(), "payment_id": p.ID.String(), "category": "payment"},
		)
	}
	u.recordAudit(ctx, "belibayar_payment_created", p.OrderID.String(), string(gatewayStatus), &p.Amount, &p.GatewayFee, &p.NetAmount, in.RecordedBy, map[string]any{
		"payment_id": p.ID.String(), "reference": gwRef, "gateway_id": gateway.ID.String(), "channel": gwChannel,
	})
	u.decryptPaymentFields(&p)
	return p, nil
}

func (u BillingUsecase) GetBelibayarPaymentStatus(ctx context.Context, id uuid.UUID) (entities.Payment, error) {
	p, err := u.repo.FindPaymentByID(ctx, id)
	if err != nil {
		return entities.Payment{}, err
	}
	if p.GatewayStatus != nil && *p.GatewayStatus == entities.GatewayStatusPending && p.GatewayReference != "" && u.belibayar.Configured() {
		remote, err := u.belibayar.PaymentStatus(ctx, p.GatewayReference)
		if err != nil {
			logging.Warn(ctx).Err(err).Str("event", "belibayar_status_poll_failed").Str("payment_id", id.String()).Msg("gagal cek status Belibayar")
		} else if next := gatewayStatusFromString(remote.Status); next != "" && next != *p.GatewayStatus {
			updated, changed, err := u.repo.ApplyGatewayStatusTx(ctx, entities.GatewayStatusUpdate{
				Reference:       p.GatewayReference,
				Status:          next,
				TransactionID:   remote.TransactionID,
				PaymentChannel:  remote.PaymentChannel,
				PaymentCodeEnc:  u.encryptFieldForPayment(p, remote.VANumber, ":payment_code"),
				PaymentCodeType: paymentCodeTypeForChannel(remote.PaymentChannel),
				QRContentEnc:    u.encryptFieldForPayment(p, remote.QRContent, ":qr_content"),
				QRURL:           remote.DisplayQRURL(),
				PaidAt:          unixTimePtr(remote.PaidAt),
			}, uuid.Nil)
			if err == nil {
				if changed && next == entities.GatewayStatusPaid {
					_ = u.decryptPaymentFields(&updated)
					u.notifyPaymentVerified(ctx, updated)
				}
				_ = u.decryptPaymentFields(&updated)
				return updated, nil
			}
		}
	}
	if err := u.decryptPaymentFields(&p); err != nil {
		return entities.Payment{}, err
	}
	return p, nil
}

func (u BillingUsecase) CancelBelibayarPayment(ctx context.Context, id uuid.UUID, actor uuid.UUID, reason string) (entities.Payment, error) {
	if err := u.requireBelibayar(); err != nil {
		return entities.Payment{}, err
	}
	p, err := u.repo.FindPaymentByID(ctx, id)
	if err != nil {
		return entities.Payment{}, err
	}
	if p.GatewayStatus == nil || *p.GatewayStatus != entities.GatewayStatusPending {
		return entities.Payment{}, fmt.Errorf("%w: transaksi tidak lagi pending", sharedentities.ErrConflict)
	}
	trimmed := strings.TrimSpace(reason)
	if trimmed == "" {
		trimmed = "Dibatalkan oleh merchant"
	}
	if _, err := u.belibayar.CancelPayment(ctx, p.GatewayReference, trimmed); err != nil {
		if belibayar.IsCode(err, "NOT_CANCELLABLE") {
			return entities.Payment{}, fmt.Errorf("%w: transaksi tidak dapat dibatalkan pada status ini", sharedentities.ErrConflict)
		}
		return entities.Payment{}, u.mapBelibayarError(err)
	}
	updated, changed, err := u.repo.ApplyGatewayStatusTx(ctx, entities.GatewayStatusUpdate{Reference: p.GatewayReference, Status: entities.GatewayStatusCancelled}, actor)
	if err != nil {
		return entities.Payment{}, err
	}
	_ = changed
	_ = u.decryptPaymentFields(&updated)
	u.recordAudit(ctx, "belibayar_payment_cancelled", p.OrderID.String(), string(entities.GatewayStatusCancelled), &p.Amount, nil, nil, actor, map[string]any{"payment_id": p.ID.String(), "reason": trimmed})
	return updated, nil
}

func (u BillingUsecase) SimulateBelibayarPayment(ctx context.Context, id uuid.UUID, actor uuid.UUID, action string) (entities.Payment, error) {
	if err := u.requireBelibayar(); err != nil {
		return entities.Payment{}, err
	}
	if !u.belibayar.Sandbox() {
		return entities.Payment{}, fmt.Errorf("%w: simulasi hanya tersedia di sandbox", sharedentities.ErrValidation)
	}
	action = strings.ToLower(strings.TrimSpace(action))
	if action != "success" && action != "expire" {
		return entities.Payment{}, fmt.Errorf("%w: action harus success atau expire", sharedentities.ErrValidation)
	}
	p, err := u.repo.FindPaymentByID(ctx, id)
	if err != nil {
		return entities.Payment{}, err
	}
	transactionID := p.GatewayTransactionID
	if transactionID == "" {
		if remote, err := u.belibayar.PaymentStatus(ctx, p.GatewayReference); err == nil {
			transactionID = remote.TransactionID
		}
	}
	if transactionID == "" {
		return entities.Payment{}, fmt.Errorf("%w: transaksi Belibayar belum punya transaction_id", sharedentities.ErrValidation)
	}
	if err := u.belibayar.SimulatePayment(ctx, transactionID, action); err != nil {
		return entities.Payment{}, u.mapBelibayarError(err)
	}
	next := entities.GatewayStatusPending
	if remote, err := u.belibayar.PaymentStatus(ctx, p.GatewayReference); err == nil {
		if parsed := gatewayStatusFromString(remote.Status); parsed != "" {
			next = parsed
		}
	}
	if next == entities.GatewayStatusPending {
		if action == "success" {
			next = entities.GatewayStatusPaid
		} else {
			next = entities.GatewayStatusExpired
		}
	}
	updated, changed, err := u.repo.ApplyGatewayStatusTx(ctx, entities.GatewayStatusUpdate{Reference: p.GatewayReference, Status: next}, actor)
	if err != nil {
		return entities.Payment{}, err
	}
	if changed && next == entities.GatewayStatusPaid {
		_ = u.decryptPaymentFields(&updated)
		u.notifyPaymentVerified(ctx, updated)
	}
	now := time.Now().UTC()
	_ = u.repo.InsertBelibayarTransaction(ctx, entities.BelibayarTransaction{
		Kind: "sandbox_simulation", Reference: p.GatewayReference, ProviderID: p.GatewayTransactionID,
		PaymentID: &p.ID, OrderID: &p.OrderID, PaymentMethod: string(p.PaymentMethod), PaymentChannel: p.GatewayMethodCode,
		Status: string(next), Amount: p.GrossAmount, BaseAmount: p.Amount, CustomerFee: p.GatewayFee,
		Currency: "IDR", CustomerName: p.CustomerName, ExpiresAt: p.ExpiresAt, UpdatedAt: now, CreatedAt: now,
		Meta: map[string]any{"action": action},
	})
	u.recordAudit(ctx, "belibayar_payment_simulated", p.OrderID.String(), string(next), &p.Amount, nil, nil, actor, map[string]any{"payment_id": p.ID.String(), "action": action})
	_ = u.decryptPaymentFields(&updated)
	return updated, nil
}

func (u BillingUsecase) FindPendingBelibayarPayment(ctx context.Context, orderID uuid.UUID) (entities.Payment, error) {
	p, err := u.repo.FindActiveGatewayPaymentByOrderID(ctx, orderID)
	if err != nil {
		return entities.Payment{}, err
	}
	if err := u.decryptPaymentFields(&p); err != nil {
		return entities.Payment{}, err
	}
	return p, nil
}

func (u BillingUsecase) isReusableGatewayPayment(p entities.Payment) bool {
	if p.IsVoided || p.Status != entities.StatusRecorded {
		return false
	}
	if p.GatewayStatus == nil || *p.GatewayStatus != entities.GatewayStatusPending {
		return false
	}
	if p.ExpiresAt != nil && !p.ExpiresAt.After(time.Now().UTC()) {
		return false
	}
	return true
}

func (u BillingUsecase) healStaleGatewayPayment(ctx context.Context, p entities.Payment) (entities.Payment, bool, error) {
	if u.belibayar.Configured() && p.GatewayReference != "" {
		if remote, err := u.belibayar.PaymentStatus(ctx, p.GatewayReference); err == nil {
			next := gatewayStatusFromString(remote.Status)
			switch next {
			case entities.GatewayStatusPaid:
				updated, _, err := u.repo.ApplyGatewayStatusTx(ctx, entities.GatewayStatusUpdate{
					Reference: p.GatewayReference, Status: next,
					TransactionID: remote.TransactionID, PaymentChannel: remote.PaymentChannel,
					PaymentCodeEnc: u.encryptFieldForPayment(p, remote.VANumber, ":payment_code"),
					QRContentEnc:   u.encryptFieldForPayment(p, remote.QRContent, ":qr_content"),
					QRURL:          remote.DisplayQRURL(), PaidAt: unixTimePtr(remote.PaidAt),
				}, uuid.Nil)
				if err != nil {
					return entities.Payment{}, false, err
				}
				u.notifyPaymentVerified(ctx, updated)
				return updated, true, nil
			case entities.GatewayStatusPending:
				return p, true, nil
			}
		}
	}
	if _, err := u.repo.ExpireStaleGatewayPayment(ctx, p.ID); err != nil {
		return entities.Payment{}, false, err
	}
	return entities.Payment{}, false, nil
}

func (u BillingUsecase) HandleBelibayarWebhook(ctx context.Context, rawBody []byte, signature string, ip string) (map[string]any, error) {
	if !u.belibayar.WebhookConfigured() {
		return nil, fmt.Errorf("%w: BELIBAYAR_WEBHOOK_SECRET belum diisi", sharedentities.ErrPreconditionFailed)
	}
	if !u.belibayar.VerifyWebhookSignature(rawBody, signature) {
		return nil, sharedentities.ErrUnauthorized
	}
	var payload map[string]any
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		return nil, fmt.Errorf("%w: payload webhook bukan JSON valid", sharedentities.ErrValidation)
	}

	event, hasEvent := payload["event"].(string)
	if hasEvent && strings.HasPrefix(event, "withdrawal.") {
		return u.handleWithdrawalWebhook(ctx, payload, ip)
	}
	if hasEvent {
		// Unknown event: acknowledge so Belibayar does not retry forever.
		return map[string]any{"received": true, "ignored": true, "event": event}, nil
	}

	reference := stringValue(payload["reference"])
	txID := stringValue(payload["transaction_id"])
	status := strings.ToLower(stringValue(payload["status"]))
	eventKey := txID + ":" + status
	if txID == "" {
		eventKey = reference + ":" + status
	}
	inserted, err := u.repo.InsertWebhookEvent(ctx, eventKey, "payment", reference, txID, status, payload)
	if err != nil {
		return nil, err
	}
	if !inserted {
		return map[string]any{"received": true, "duplicate": true}, nil
	}

	paidAt := unixTimePtr(int64Value(payload["paid_at"]))
	amount := int64Value(payload["amount"])
	baseAmount := int64Value(payload["base_amount"])
	providerFee := int64Value(payload["merchant_fee"])
	netCredit := int64Value(payload["net_credit"])
	feeBearer := stringValue(payload["fee_bearer"])
	channel := stringValue(payload["payment_channel"])

	staticRef := ""
	staticLabel := ""
	if sq, ok := payload["static_qr"].(map[string]any); ok {
		staticRef = stringValue(sq["reference"])
		staticLabel = stringValue(sq["label"])
	}
	if staticRef != "" || strings.HasPrefix(reference, "byrsqr_") || strings.Contains(reference, "-p") {
		now := time.Now().UTC()
		if err := u.repo.InsertBelibayarTransaction(ctx, entities.BelibayarTransaction{
			Kind: "static_qris_payment", Reference: reference, ProviderID: txID,
			PaymentMethod: string(entities.MethodQRIS), PaymentChannel: "QRIS", Status: status,
			Amount: amount, BaseAmount: baseAmount, ProviderFee: providerFee, NetCredit: netCredit,
			FeeBearer: feeBearer, Currency: "IDR", StaticQRReference: staticRef, StaticQRLabel: staticLabel,
			PaidAt: paidAt, Raw: payload, CreatedAt: now, UpdatedAt: now,
		}); err != nil {
			return nil, err
		}
		return map[string]any{"received": true, "static_qris": true}, nil
	}

	next := gatewayStatusFromString(status)
	if next == "" {
		return map[string]any{"received": true, "ignored_status": status}, nil
	}
	p, err := u.repo.FindPaymentByGatewayReference(ctx, reference)
	if err != nil {
		if errors.Is(err, sharedentities.ErrNotFound) {
			now := time.Now().UTC()
			_ = u.repo.InsertBelibayarTransaction(ctx, entities.BelibayarTransaction{
				Kind: "payment", Reference: reference, ProviderID: txID, Status: status,
				Amount: amount, BaseAmount: baseAmount, ProviderFee: providerFee, NetCredit: netCredit,
				FeeBearer: feeBearer, Currency: "IDR", PaymentChannel: channel, PaidAt: paidAt,
				Raw: payload, Meta: map[string]any{"unmatched": true}, CreatedAt: now, UpdatedAt: now,
			})
			return map[string]any{"received": true, "unmatched": true}, nil
		}
		return nil, err
	}

	rawEnc := u.encryptRawForPayment(p, rawBody)
	update := entities.GatewayStatusUpdate{
		Reference:         reference,
		Status:            next,
		TransactionID:     txID,
		PaymentChannel:    channel,
		WebhookPayloadEnc: rawEnc,
		PaidAt:            paidAt,
		ExpiresAt:         unixTimePtr(int64Value(payload["expired_at"])),
	}
	if va := stringValue(payload["va_number"]); va != "" {
		update.PaymentCodeEnc = u.encryptFieldForPayment(p, va, ":payment_code")
		update.PaymentCodeType = paymentCodeTypeForChannel(channel)
	}
	updated, changed, err := u.repo.ApplyGatewayStatusTx(ctx, update, uuid.Nil)
	if err != nil {
		return nil, err
	}
	_ = u.repo.UpdateBelibayarPaymentLedger(ctx, p.ID, status, providerFee, netCredit, paidAt, payload)
	if changed && next == entities.GatewayStatusPaid && !p.IsVoided {
		_ = u.decryptPaymentFields(&updated)
		u.notifyPaymentVerified(ctx, updated)
	}
	u.recordAudit(ctx, "belibayar_webhook_"+status, p.OrderID.String(), status, &p.Amount, &providerFee, &netCredit, uuid.Nil, map[string]any{
		"payment_id": p.ID.String(), "reference": reference, "transaction_id": txID, "ip": ip,
	})
	return map[string]any{"received": true, "status": status}, nil
}

func (u BillingUsecase) handleWithdrawalWebhook(ctx context.Context, payload map[string]any, ip string) (map[string]any, error) {
	event := stringValue(payload["event"])
	internalRef := stringValue(payload["internal_reference"])
	reference := stringValue(payload["reference"])
	status := stringValue(payload["status"])
	eventKey := event + ":" + internalRef
	if internalRef == "" {
		eventKey = event + ":" + reference
	}
	inserted, err := u.repo.InsertWebhookEvent(ctx, eventKey, event, reference, internalRef, status, payload)
	if err != nil {
		return nil, err
	}
	if !inserted {
		return map[string]any{"received": true, "duplicate": true}, nil
	}
	amount := int64Value(payload["amount"])
	fee := int64Value(payload["fee"])
	net := int64Value(payload["net_received"])
	completedAt := unixTimePtr(int64Value(payload["completed_at"]))
	now := time.Now().UTC()
	t := entities.BelibayarTransaction{
		Kind: "withdrawal", Reference: reference, ProviderID: internalRef, Status: status,
		Amount: amount, ProviderFee: fee, NetCredit: net, Currency: "IDR",
		CustomerName: stringValue(payload["account_holder"]),
		PaidAt:       completedAt, Raw: payload, CreatedAt: now, UpdatedAt: now,
		Meta: map[string]any{
			"bank_code":      stringValue(payload["bank_code"]),
			"bank_account":   stringValue(payload["bank_account"]),
			"failure_reason": stringValue(payload["failure_reason"]),
			"event":          event,
		},
	}
	if err := u.repo.UpsertWithdrawalTransaction(ctx, t); err != nil {
		return nil, err
	}
	u.recordAudit(ctx, "belibayar_"+event, "", status, &amount, &fee, &net, uuid.Nil, map[string]any{
		"reference": reference, "internal_reference": internalRef, "ip": ip,
	})
	return map[string]any{"received": true, "event": event, "status": status}, nil
}

func (u BillingUsecase) ListBelibayarTransactions(ctx context.Context, filter entities.BelibayarTransactionFilter) ([]entities.BelibayarTransaction, sharedmodel.PaginationMeta, error) {
	return u.repo.ListBelibayarTransactions(ctx, filter)
}

func (u BillingUsecase) CreateBelibayarPaymentLink(ctx context.Context, in BelibayarLinkInput) (entities.BelibayarPaymentLink, error) {
	if err := u.requireBelibayar(); err != nil {
		return entities.BelibayarPaymentLink{}, err
	}
	ref := strings.TrimSpace(in.Reference)
	if ref == "" {
		ref = newBelibayarReference("LINK")
	}
	if !belibayarRefRegex.MatchString(ref) {
		return entities.BelibayarPaymentLink{}, fmt.Errorf("%w: reference harus 5-50 karakter A-Z a-z 0-9 _ -", sharedentities.ErrValidation)
	}
	if in.Amount <= 0 {
		return entities.BelibayarPaymentLink{}, fmt.Errorf("%w: amount harus lebih dari 0", sharedentities.ErrValidation)
	}
	if in.ExpiryMinutes == 0 {
		in.ExpiryMinutes = 1440
	}

	customerFee := int64(0)
	baseAmount := in.Amount
	chargeAmount := in.Amount
	if len(in.ChannelsAllowed) == 1 {
		if gw, err := u.repo.FindGatewayByChannelOrType(ctx, in.ChannelsAllowed[0]); err == nil {
			customerFee = CalculateGatewayFee(in.Amount, gw.FeeType, gw.FeeFlat, gw.FeePercent)
			if !strings.EqualFold(gw.FeeBearer, "customer") {
				customerFee = 0
			}
			chargeAmount = in.Amount + customerFee
		}
	}

	resp, err := u.belibayar.CreatePaymentLink(ctx, belibayar.PaymentLinkRequest{
		Reference:       ref,
		Amount:          chargeAmount,
		ExpiryMinutes:   in.ExpiryMinutes,
		ChannelsAllowed: in.ChannelsAllowed,
		Description:     strings.TrimSpace(in.Description),
		CustomerInputBy: "merchant",
		CustomerName:    strings.TrimSpace(in.CustomerName),
		CustomerEmail:   strings.TrimSpace(in.CustomerEmail),
		CustomerPhone:   strings.TrimSpace(in.CustomerPhone),
		SuccessURL:      SanitizeReturnURL(in.SuccessURL),
		FailureURL:      SanitizeReturnURL(in.FailureURL),
	})
	if err != nil {
		return entities.BelibayarPaymentLink{}, u.mapBelibayarError(err)
	}
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.BelibayarPaymentLink{}, err
	}
	now := time.Now().UTC()
	var linkID *uuid.UUID
	if parsed, err := uuid.Parse(resp.Code); err == nil {
		linkID = &parsed
	}
	expiresAt := unixTimePtr(resp.ExpiresAt)
	link := entities.BelibayarPaymentLink{
		ID: id, Reference: firstNonEmpty(resp.Reference, ref), LinkID: linkID,
		PaymentLinkURL: firstNonEmpty(resp.PaymentLinkURL, ""), Amount: firstNonZero(resp.Amount, chargeAmount),
		BaseAmount: baseAmount, CustomerFee: customerFee, Currency: "IDR",
		ChannelsAllowed: in.ChannelsAllowed, Description: strings.TrimSpace(in.Description),
		CustomerName: strings.TrimSpace(in.CustomerName), CustomerEmail: strings.TrimSpace(in.CustomerEmail),
		CustomerPhone: strings.TrimSpace(in.CustomerPhone), ExpiryMinutes: in.ExpiryMinutes,
		Status: firstNonEmpty(resp.Status, "active"), ExpiresAt: expiresAt,
		CreatedByUserID: nilIfNilUUID(in.CreatedBy), CreatedAt: now, UpdatedAt: now,
	}
	if in.CreatedBy != uuid.Nil {
		link.CreatedByUserID = &in.CreatedBy
	}
	if err := u.repo.CreateBelibayarPaymentLink(ctx, &link); err != nil {
		return entities.BelibayarPaymentLink{}, err
	}
	_ = u.repo.InsertBelibayarTransaction(ctx, entities.BelibayarTransaction{
		Kind: "payment_link", Reference: link.Reference, ProviderID: resp.Code, Status: link.Status,
		Amount: link.Amount, BaseAmount: link.BaseAmount, CustomerFee: link.CustomerFee,
		FeeBearer: "customer", Currency: "IDR", PaymentURL: link.PaymentLinkURL,
		CustomerName: link.CustomerName, CustomerEmail: link.CustomerEmail, CustomerPhone: link.CustomerPhone,
		ExpiresAt: link.ExpiresAt, CreatedAt: now, UpdatedAt: now,
	})
	u.recordAudit(ctx, "belibayar_link_created", "", link.Status, &link.Amount, &link.CustomerFee, nil, in.CreatedBy, map[string]any{"reference": link.Reference, "link_id": resp.Code})
	return link, nil
}

func (u BillingUsecase) ListBelibayarPaymentLinks(ctx context.Context, page, perPage int, status, search string) ([]entities.BelibayarPaymentLink, sharedmodel.PaginationMeta, error) {
	return u.repo.ListBelibayarPaymentLinks(ctx, page, perPage, status, search)
}

func (u BillingUsecase) GetBelibayarPaymentLinkStatus(ctx context.Context, id uuid.UUID) (entities.BelibayarPaymentLink, error) {
	if err := u.requireBelibayar(); err != nil {
		return entities.BelibayarPaymentLink{}, err
	}
	link, err := u.repo.FindBelibayarPaymentLinkByID(ctx, id)
	if err != nil {
		return entities.BelibayarPaymentLink{}, err
	}
	req := belibayar.PaymentLinkStatusRequest{ReferenceID: link.Reference}
	if link.LinkID != nil {
		req = belibayar.PaymentLinkStatusRequest{LinkID: link.LinkID.String()}
	}
	resp, err := u.belibayar.PaymentLinkStatus(ctx, req)
	if err != nil {
		return entities.BelibayarPaymentLink{}, u.mapBelibayarError(err)
	}
	return u.applyLinkStatus(ctx, link, resp, nil)
}

func (u BillingUsecase) CancelBelibayarPaymentLink(ctx context.Context, id uuid.UUID, actor uuid.UUID, reason string) (entities.BelibayarPaymentLink, error) {
	if err := u.requireBelibayar(); err != nil {
		return entities.BelibayarPaymentLink{}, err
	}
	link, err := u.repo.FindBelibayarPaymentLinkByID(ctx, id)
	if err != nil {
		return entities.BelibayarPaymentLink{}, err
	}
	req := belibayar.PaymentLinkStatusRequest{ReferenceID: link.Reference, Reason: reason}
	if link.LinkID != nil {
		req = belibayar.PaymentLinkStatusRequest{LinkID: link.LinkID.String(), Reason: reason}
	}
	resp, err := u.belibayar.CancelPaymentLink(ctx, req)
	if err != nil {
		return entities.BelibayarPaymentLink{}, u.mapBelibayarError(err)
	}
	updated, err := u.applyLinkStatus(ctx, link, resp, nil)
	if err != nil {
		return entities.BelibayarPaymentLink{}, err
	}
	u.recordAudit(ctx, "belibayar_link_cancelled", "", updated.Status, &updated.Amount, nil, nil, actor, map[string]any{"reference": updated.Reference, "reason": reason})
	return updated, nil
}

func (u BillingUsecase) applyLinkStatus(ctx context.Context, link entities.BelibayarPaymentLink, resp belibayar.PaymentLinkStatus, actor *uuid.UUID) (entities.BelibayarPaymentLink, error) {
	status := firstNonEmpty(resp.Status, link.Status)
	txID := ""
	var paidAt *time.Time
	payload := map[string]any{}
	if resp.Transaction != nil {
		txID = resp.Transaction.TransactionID
		paidAt = unixTimePtr(resp.Transaction.PaidAt)
		payload = map[string]any{
			"transaction_id":  resp.Transaction.TransactionID,
			"payment_method":  resp.Transaction.PaymentMethod,
			"payment_channel": resp.Transaction.PaymentChannel,
			"amount":          resp.Transaction.Amount,
			"status":          resp.Transaction.Status,
			"paid_at":         resp.Transaction.PaidAt,
		}
	}
	updated, err := u.repo.UpdateBelibayarPaymentLinkStatus(ctx, link.ID, status, resp.PaymentLinkURL, txID, unixTimePtr(resp.ExpiresAt), paidAt, payload)
	if err != nil {
		return entities.BelibayarPaymentLink{}, err
	}
	if status == "paid" {
		now := time.Now().UTC()
		_ = u.repo.InsertBelibayarTransaction(ctx, entities.BelibayarTransaction{
			Kind: "payment_link", Reference: updated.Reference, ProviderID: txID, Status: status,
			Amount: updated.Amount, BaseAmount: updated.BaseAmount, CustomerFee: updated.CustomerFee,
			FeeBearer: "customer", Currency: "IDR", PaymentURL: updated.PaymentLinkURL,
			CustomerName: updated.CustomerName, CustomerEmail: updated.CustomerEmail,
			PaidAt: paidAt, Raw: payload, CreatedAt: now, UpdatedAt: now,
		})
	}
	return updated, nil
}

func (u BillingUsecase) CreateBelibayarStaticQR(ctx context.Context, in BelibayarStaticQRInput) (entities.BelibayarStaticQR, error) {
	if err := u.requireBelibayar(); err != nil {
		return entities.BelibayarStaticQR{}, err
	}
	label := strings.TrimSpace(in.Label)
	if label == "" {
		return entities.BelibayarStaticQR{}, fmt.Errorf("%w: label wajib diisi", sharedentities.ErrValidation)
	}
	resp, err := u.belibayar.CreateStaticQR(ctx, label, strings.TrimSpace(in.Reference))
	if err != nil {
		return entities.BelibayarStaticQR{}, u.mapBelibayarError(err)
	}
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return entities.BelibayarStaticQR{}, err
	}
	now := time.Now().UTC()
	qr := entities.BelibayarStaticQR{
		ID: id, Reference: resp.Reference, MerchantRef: derefString(resp.MerchantReference),
		Label: firstNonEmpty(resp.Label, label), QRContent: resp.QRContent,
		Status: firstNonEmpty(resp.Status, "active"), CreatedAt: now, UpdatedAt: now,
	}
	if in.CreatedBy != uuid.Nil {
		qr.CreatedByUserID = &in.CreatedBy
	}
	if err := u.repo.CreateBelibayarStaticQR(ctx, &qr); err != nil {
		return entities.BelibayarStaticQR{}, err
	}
	u.recordAudit(ctx, "belibayar_static_qr_created", "", qr.Status, nil, nil, nil, in.CreatedBy, map[string]any{"reference": qr.Reference, "label": qr.Label})
	return qr, nil
}

func (u BillingUsecase) ListBelibayarStaticQR(ctx context.Context, page, perPage int, status, search string) ([]entities.BelibayarStaticQR, sharedmodel.PaginationMeta, error) {
	return u.repo.ListBelibayarStaticQR(ctx, page, perPage, status, search)
}

func (u BillingUsecase) GetBelibayarStaticQRDetail(ctx context.Context, id uuid.UUID) (map[string]any, error) {
	qr, err := u.repo.FindBelibayarStaticQRByID(ctx, id)
	if err != nil {
		return nil, err
	}
	out := map[string]any{
		"id": qr.ID, "reference": qr.Reference, "merchant_reference": qr.MerchantRef,
		"label": qr.Label, "qr_content": qr.QRContent, "status": qr.Status,
		"deactivated_at": qr.DeactivatedAt, "created_at": qr.CreatedAt,
	}
	if u.belibayar.Configured() {
		if detail, err := u.belibayar.StaticQRDetail(ctx, qr.Reference); err == nil {
			out["qr_content"] = firstNonEmpty(detail.QRContent, qr.QRContent)
			out["status"] = firstNonEmpty(detail.Status, qr.Status)
			out["payments"] = detail.Payments
		} else {
			logging.Warn(ctx).Err(err).Str("event", "belibayar_static_qr_detail_failed").Msg("gagal memuat detail QRIS statis")
		}
	}
	return out, nil
}

func (u BillingUsecase) DeactivateBelibayarStaticQR(ctx context.Context, id uuid.UUID, actor uuid.UUID) (entities.BelibayarStaticQR, error) {
	if err := u.requireBelibayar(); err != nil {
		return entities.BelibayarStaticQR{}, err
	}
	qr, err := u.repo.FindBelibayarStaticQRByID(ctx, id)
	if err != nil {
		return entities.BelibayarStaticQR{}, err
	}
	if _, err := u.belibayar.DeactivateStaticQR(ctx, qr.Reference); err != nil {
		return entities.BelibayarStaticQR{}, u.mapBelibayarError(err)
	}
	updated, err := u.repo.DeactivateBelibayarStaticQR(ctx, id)
	if err != nil {
		return entities.BelibayarStaticQR{}, err
	}
	u.recordAudit(ctx, "belibayar_static_qr_deactivated", "", updated.Status, nil, nil, nil, actor, map[string]any{"reference": updated.Reference})
	return updated, nil
}

func (u BillingUsecase) SimulateBelibayarStaticQR(ctx context.Context, id uuid.UUID, amount int64, actor uuid.UUID) (belibayar.StaticQRSimulation, error) {
	if err := u.requireBelibayar(); err != nil {
		return belibayar.StaticQRSimulation{}, err
	}
	if !u.belibayar.Sandbox() {
		return belibayar.StaticQRSimulation{}, fmt.Errorf("%w: simulasi hanya tersedia di sandbox", sharedentities.ErrValidation)
	}
	qr, err := u.repo.FindBelibayarStaticQRByID(ctx, id)
	if err != nil {
		return belibayar.StaticQRSimulation{}, err
	}
	res, err := u.belibayar.SimulateStaticQR(ctx, qr.Reference, amount)
	if err != nil {
		return belibayar.StaticQRSimulation{}, u.mapBelibayarError(err)
	}
	now := time.Now().UTC()
	_ = u.repo.InsertBelibayarTransaction(ctx, entities.BelibayarTransaction{
		Kind: "sandbox_simulation", Reference: res.TransactionID, ProviderID: qr.Reference,
		PaymentMethod: string(entities.MethodQRIS), PaymentChannel: "QRIS", Status: "simulated",
		Amount: res.Amount, BaseAmount: res.Amount, ProviderFee: res.Fee, NetCredit: res.NetAmount,
		Currency: "IDR", StaticQRReference: qr.Reference, StaticQRLabel: qr.Label,
		CreatedAt: now, UpdatedAt: now, Meta: map[string]any{"static_qr": true, "transaction_id": res.TransactionID},
	})
	u.recordAudit(ctx, "belibayar_static_qr_simulated", "", "simulated", &res.Amount, &res.Fee, &res.NetAmount, actor, map[string]any{"reference": qr.Reference, "transaction_id": res.TransactionID})
	return res, nil
}

func (u BillingUsecase) WithdrawInquiry(ctx context.Context, in WithdrawInquiryInput, actor uuid.UUID) (belibayar.WithdrawInquiry, error) {
	if err := u.requireBelibayar(); err != nil {
		return belibayar.WithdrawInquiry{}, err
	}
	if !u.belibayar.Live() {
		return belibayar.WithdrawInquiry{}, fmt.Errorf("%w: inquiry rekening hanya tersedia di live", sharedentities.ErrValidation)
	}
	resp, err := u.belibayar.WithdrawInquiry(ctx, belibayar.WithdrawInquiryRequest{
		DestinationType: in.DestinationType, BankCode: in.BankCode, AccountNo: in.AccountNo, Amount: in.Amount,
	})
	if err != nil {
		return belibayar.WithdrawInquiry{}, u.mapBelibayarError(err)
	}
	now := time.Now().UTC()
	_ = u.repo.InsertBelibayarTransaction(ctx, entities.BelibayarTransaction{
		Kind: "withdrawal_inquiry", Reference: "", ProviderID: fmt.Sprintf("%d", resp.InquiryID),
		Status: "pending", Amount: resp.Amount, Currency: "IDR", CustomerName: resp.AccountName,
		ExpiresAt: unixTimePtr(resp.ExpiresAt), CreatedAt: now, UpdatedAt: now,
		Meta: map[string]any{"bank_code": resp.BankCode, "account_no": resp.AccountNo, "destination_type": resp.DestinationType},
	})
	u.recordAudit(ctx, "belibayar_withdraw_inquiry", "", "pending", &resp.Amount, nil, nil, actor, map[string]any{"inquiry_id": resp.InquiryID, "bank_code": resp.BankCode})
	return resp, nil
}

func (u BillingUsecase) Withdraw(ctx context.Context, in WithdrawInput, actor uuid.UUID) (belibayar.Withdraw, error) {
	if err := u.requireBelibayar(); err != nil {
		return belibayar.Withdraw{}, err
	}
	if !u.belibayar.Live() {
		return belibayar.Withdraw{}, fmt.Errorf("%w: penarikan hanya tersedia di live", sharedentities.ErrValidation)
	}
	reference := strings.TrimSpace(in.Reference)
	if reference == "" {
		reference = newBelibayarReference("WD")
	}
	req := belibayar.WithdrawRequest{
		Reference: reference, Amount: in.Amount, InquiryID: in.InquiryID,
		AccountName: in.AccountName, Type: in.Type, Gratis: in.Gratis, Remark: in.Remark,
	}
	resp, err := u.belibayar.Withdraw(ctx, req)
	if err != nil {
		// A timeout may still have accepted the withdrawal: check status before
		// asking the operator to retry.
		if status, statusErr := u.belibayar.WithdrawStatus(ctx, reference); statusErr == nil && status.Reference != "" {
			resp = status
		} else {
			return belibayar.Withdraw{}, u.mapBelibayarError(err)
		}
	}
	now := time.Now().UTC()
	status := firstNonEmpty(resp.Status, "pending")
	t := entities.BelibayarTransaction{
		Kind: "withdrawal", Reference: firstNonEmpty(resp.Reference, reference), ProviderID: resp.InternalReference,
		Status: status, Amount: resp.Amount, ProviderFee: resp.Fee, NetCredit: resp.NetReceived,
		Currency: "IDR", CustomerName: resp.AccountHolder, PaidAt: unixTimePtr(resp.EstimatedAt),
		CreatedAt: now, UpdatedAt: now,
		Meta: map[string]any{"bank_code": resp.BankCode, "bank_account": resp.BankAccount, "remark": resp.Remark, "failure_reason": resp.FailureReason},
	}
	if err := u.repo.UpsertWithdrawalTransaction(ctx, t); err != nil {
		return belibayar.Withdraw{}, err
	}
	u.recordAudit(ctx, "belibayar_withdraw", "", status, &resp.Amount, &resp.Fee, &resp.NetReceived, actor, map[string]any{"reference": t.Reference, "internal_reference": resp.InternalReference})
	return resp, nil
}

func (u BillingUsecase) WithdrawStatus(ctx context.Context, reference string) (belibayar.Withdraw, error) {
	if err := u.requireBelibayar(); err != nil {
		return belibayar.Withdraw{}, err
	}
	if !u.belibayar.Live() {
		return belibayar.Withdraw{}, fmt.Errorf("%w: status penarikan hanya tersedia di live", sharedentities.ErrValidation)
	}
	resp, err := u.belibayar.WithdrawStatus(ctx, strings.TrimSpace(reference))
	if err != nil {
		return belibayar.Withdraw{}, u.mapBelibayarError(err)
	}
	now := time.Now().UTC()
	_ = u.repo.UpsertWithdrawalTransaction(ctx, entities.BelibayarTransaction{
		Kind: "withdrawal", Reference: firstNonEmpty(resp.Reference, reference), ProviderID: resp.InternalReference,
		Status: firstNonEmpty(resp.Status, "pending"), Amount: resp.Amount, ProviderFee: resp.Fee,
		NetCredit: resp.NetReceived, Currency: "IDR", CustomerName: resp.AccountHolder,
		PaidAt: unixTimePtr(resp.EstimatedAt), CreatedAt: now, UpdatedAt: now,
		Meta: map[string]any{"bank_code": resp.BankCode, "bank_account": resp.BankAccount, "failure_reason": resp.FailureReason},
	})
	return resp, nil
}

func (u BillingUsecase) mapBelibayarError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, belibayar.ErrNotConfigured):
		return fmt.Errorf("%w: kredensial Belibayar belum diisi", sharedentities.ErrPreconditionFailed)
	case errors.Is(err, belibayar.ErrSandboxOnly), errors.Is(err, belibayar.ErrLiveOnly):
		return fmt.Errorf("%w: %s", sharedentities.ErrValidation, err.Error())
	case belibayar.IsCode(err, "NOT_CANCELLABLE"):
		return fmt.Errorf("%w: %s", sharedentities.ErrConflict, err.Error())
	case belibayar.IsCode(err, "VALIDATION_ERROR"), belibayar.IsCode(err, "CHANNEL_DISABLED"),
		belibayar.IsCode(err, "AMOUNT_BELOW_MINIMUM"), belibayar.IsCode(err, "ACCOUNT_NAME_REQUIRED"),
		belibayar.IsCode(err, "MISSING_IDENTIFIER"), belibayar.IsCode(err, "SANDBOX_UNAVAILABLE"):
		return fmt.Errorf("%w: %s", sharedentities.ErrValidation, err.Error())
	case belibayar.IsCode(err, "UNAUTHORIZED"), belibayar.IsCode(err, "INVALID_SIGNATURE"), belibayar.IsCode(err, "STALE_TIMESTAMP"):
		return fmt.Errorf("%w: %s", sharedentities.ErrUnauthorized, err.Error())
	default:
		return fmt.Errorf("%w: %v", sharedentities.ErrBadGateway, err)
	}
}

func (u BillingUsecase) customerContact(ctx context.Context, order entities.OrderBillingSummary) (name, email, phone string) {
	name = order.CustomerNameSnapshot
	if strings.TrimSpace(name) == "" {
		name = "Pelanggan"
	}
	contact, err := u.repo.FindCustomerContact(ctx, order.CustomerID)
	if err != nil {
		return name, "noreply@sewerp.app", ""
	}
	if contact.Name != "" {
		name = contact.Name
	}
	if contact.EncryptedDEK == "" {
		return name, "noreply@sewerp.app", ""
	}
	dek, err := u.envelope.UnwrapDEK(contact.EncryptedDEK, contact.KEKVersion, contact.ID.String())
	if err != nil {
		return name, "noreply@sewerp.app", ""
	}
	defer infracrypto.ZeroBytes(dek)
	if contact.PhoneEnc != "" {
		if pt, err := u.envelope.DecryptField(dek, contact.PhoneEnc, contact.ID.String()+":phone"); err == nil {
			phone = pt
		}
	}
	if contact.EmailEnc != "" {
		if pt, err := u.envelope.DecryptField(dek, contact.EmailEnc, contact.ID.String()+":email"); err == nil {
			email = pt
		}
	}
	if strings.TrimSpace(email) == "" {
		email = "noreply@sewerp.app"
	}
	return name, email, phone
}

func belibayarPayMethod(channelCode, channelType string) (string, string) {
	upper := strings.ToUpper(strings.TrimSpace(channelCode))
	if upper == "" || upper == "QRIS" || channelType == string(entities.ChannelQRIS) {
		return "qris", ""
	}
	if method, ok := belibayarChannels[upper]; ok {
		return method, upper
	}
	switch channelType {
	case string(entities.ChannelEWallet):
		return "ewallet", upper
	case string(entities.ChannelCreditCard):
		return "card", "CARD"
	case string(entities.ChannelRetailOutlet), string(entities.ChannelVirtualAccount):
		return "virtual_account", upper
	}
	return "", ""
}

func paymentMethodForBelibayar(method, channel string) entities.PaymentMethod {
	switch method {
	case "qris":
		return entities.MethodQRIS
	case "ewallet":
		return entities.MethodEWallet
	case "card":
		return entities.MethodCreditCard
	case "virtual_account":
		if channel == "INDOMARET" || channel == "ALFAMART" {
			return entities.MethodRetailOutlet
		}
		return entities.MethodVirtualAccount
	default:
		return entities.MethodVirtualAccount
	}
}

func gatewayStatusFromString(raw string) entities.GatewayStatus {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "pending":
		return entities.GatewayStatusPending
	case "paid", "success":
		return entities.GatewayStatusPaid
	case "expired":
		return entities.GatewayStatusExpired
	case "cancelled", "canceled", "failed", "rejected":
		return entities.GatewayStatusCancelled
	default:
		return ""
	}
}

func paymentCodeTypeForChannel(channel string) string {
	switch strings.ToUpper(strings.TrimSpace(channel)) {
	case "INDOMARET", "ALFAMART":
		return "retail_code"
	case "":
		return ""
	default:
		return "va_number"
	}
}

func CalculateGatewayFee(amount int64, feeType string, feeFlat *int64, feePercent *float64) int64 {
	if amount <= 0 {
		return 0
	}
	flat := int64(0)
	if feeFlat != nil {
		flat = *feeFlat
	}
	percent := float64(0)
	if feePercent != nil {
		percent = *feePercent
	}
	percentFee := int64(math.Round(float64(amount) * percent / 100))
	switch feeType {
	case "flat":
		return flat
	case "percentage":
		return percentFee
	case "mixed":
		return flat + percentFee
	default:
		return 0
	}
}

func belibayarLedgerFromPayment(p entities.Payment, resp belibayar.Transaction, kind, staticRef string) entities.BelibayarTransaction {
	now := time.Now().UTC()
	orderID := p.OrderID
	paymentID := p.ID
	t := entities.BelibayarTransaction{
		Kind: kind, Reference: p.GatewayReference, ProviderID: p.GatewayTransactionID,
		PaymentID: &paymentID, OrderID: &orderID, PaymentMethod: resp.PaymentMethod,
		PaymentChannel: firstNonEmpty(resp.PaymentChannel, p.GatewayMethodCode), Status: firstNonEmpty(resp.Status, "pending"),
		Amount: firstNonZero(resp.Amount, p.GrossAmount), BaseAmount: firstNonZero(resp.BaseAmount, p.Amount),
		CustomerFee: p.GatewayFee, ProviderFee: resp.MerchantFee, NetCredit: resp.NetCredit,
		FeeBearer: resp.FeeBearer, Currency: firstNonEmpty(resp.Currency, "IDR"),
		CustomerName: firstNonEmpty(resp.CustomerName, p.CustomerName), CustomerEmail: resp.CustomerEmail,
		CustomerPhone: resp.CustomerPhone, PaymentURL: resp.PaymentURL, QRContent: resp.QRContent,
		QRURL: resp.DisplayQRURL(), VANumber: resp.VANumber, StaticQRReference: staticRef,
		PaidAt: unixTimePtr(resp.PaidAt), CreatedAt: now, UpdatedAt: now,
	}
	if resp.ExpiredAt > 0 {
		t.ExpiresAt = unixTimePtr(int64(resp.ExpiredAt))
	}
	return t
}

func newBelibayarReference(prefix string) string {
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
	}
	return prefix + "-" + strings.ReplaceAll(id.String(), "-", "")
}

func unixTimePtr(v int64) *time.Time {
	if v <= 0 {
		return nil
	}
	t := time.Unix(v, 0).UTC()
	return &t
}

func int64Value(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	case float64:
		return int64(n)
	case json.Number:
		i, _ := n.Int64()
		return i
	default:
		return 0
	}
}

func stringValue(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func firstNonZero(values ...int64) int64 {
	for _, v := range values {
		if v != 0 {
			return v
		}
	}
	return 0
}

func int64Ptr(v int64) *int64 { return &v }

func nilIfNilUUID(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}
	return &id
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func derefString(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
