package main

import (
	"strings"
	"time"

	"github.com/hikuga/sewerp/backend/internal/integration/belibayar"
	auditrepo "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/repositories"
	bilctl "github.com/hikuga/sewerp/backend/internal/modules/billing/controller"
	bilmodel "github.com/hikuga/sewerp/backend/internal/modules/billing/model"
	bilrepo "github.com/hikuga/sewerp/backend/internal/modules/billing/repositories"
	biluc "github.com/hikuga/sewerp/backend/internal/modules/billing/usecases"
)

// buildBilling wires billing: the Belibayar Direct API client and the billing
// controller. Missing credentials keep the integration in fail-safe mode
// instead of aborting startup.
func (d *dependencies) buildBilling() {
	client, err := belibayar.NewClient(
		d.cfg.BelibayarBaseURL,
		d.cfg.BelibayarAPIKey,
		d.cfg.BelibayarSecretKey,
		d.cfg.BelibayarWebhookSecret,
		time.Duration(d.cfg.BelibayarTimeoutSeconds)*time.Second,
	)
	if err != nil {
		d.boot.Fatal().Err(err).Msg("belibayar client error")
	}
	if !client.Configured() {
		d.boot.Warn().Msg("BELIBAYAR_API_KEY/BELIBAYAR_SECRET_KEY kosong atau format key tidak dikenali - endpoint Belibayar akan menolak permintaan sampai kredensial diisi di backend/.env lalu restart.")
	}
	if strings.TrimSpace(d.cfg.BelibayarWebhookSecret) == "" {
		d.boot.Warn().Msg("BELIBAYAR_WEBHOOK_SECRET kosong - webhook Belibayar akan ditolak sampai secret diisi.")
	}

	auditRepo := auditrepo.NewAuditLogRepository(d.db)
	bilRepo := bilrepo.NewBillingRepository(d.db)
	bilUC := biluc.NewBillingUsecase(
		bilRepo,
		auditRepo,
		d.assetRepo,
		d.storage,
		d.envelope,
		d.cfg.BlindIndexKey,
		*d.cfg,
		client,
		d.notificationUC,
		biluc.BillingOptions{EnableNotifications: true, EnableBelibayar: client.Configured(), EnableProofAssets: true},
	)
	d.billing = bilctl.NewBillingController(bilUC, bilmodel.NewBillingModelConnector(), d.validator)
}
