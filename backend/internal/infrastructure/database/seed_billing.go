package database

import (
	"context"
	"fmt"
	"time"

	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

type gatewaySeedItem struct {
	Name                   string
	Provider               string
	ChannelType            string
	Status                 string
	Environment            string
	IsProdReady            bool
	RequiresAPIReplacement bool
	Description            string
	FeeType                string
	FeeFlat                *int64
	FeePercent             *float64
	FeeBearer              string
	SettlementDays         *int
	SettlementSLA          string
	MinAmount              *int64
	MaxAmount              *int64
	Instructions           *string
	MethodTypeCode         *string
	APIKey                 string
	APISecret              string
	WebhookSecret          string
}

func SeedBilling(ctx context.Context, db *bun.DB, envelope crypto.EnvelopeCrypto) error {
	now := time.Now().UTC()
	gateways := []gatewaySeedItem{}
	// Only channels enabled on the merchant account are seeded. Channels that
	// Belibayar has not activated answer CHANNEL_DISABLED, so they are left out
	// until the merchant enables them. Use the "Sync channel" button on the
	// Belibayar page to pull newly enabled channels from GET /channels.
	belibayarChannels := []struct {
		Code        string
		ChannelType string
		Label       string
	}{
		{Code: "BNI", ChannelType: "virtual_account", Label: "BNI Virtual Account"},
		{Code: "BRI", ChannelType: "virtual_account", Label: "BRI Virtual Account"},
		{Code: "MANDIRI", ChannelType: "virtual_account", Label: "Mandiri Virtual Account"},
		{Code: "PERMATA", ChannelType: "virtual_account", Label: "Permata Virtual Account"},
		{Code: "BSI", ChannelType: "virtual_account", Label: "BSI Virtual Account"},
		{Code: "CIMB", ChannelType: "virtual_account", Label: "CIMB Niaga Virtual Account"},
		{Code: "BNC", ChannelType: "virtual_account", Label: "BNC Virtual Account"},
		{Code: "QRIS", ChannelType: "qris", Label: "QRIS"},
	}
	for _, ch := range belibayarChannels {
		status := "active"
		code := ch.Code
		gateways = append(gateways, gatewaySeedItem{
			Name:                   "Belibayar " + firstNonEmptySeed(ch.Label, ch.Code),
			Provider:               "Belibayar",
			ChannelType:            ch.ChannelType,
			Status:                 status,
			Environment:            "sandbox",
			IsProdReady:            false,
			RequiresAPIReplacement: false,
			Description:            fmt.Sprintf("Pembayaran %s via Belibayar Direct API.", firstNonEmptySeed(ch.Label, ch.Code)),
			FeeType:                "none",
			FeeFlat:                int64Ptr(0),
			FeeBearer:              "customer",
			SettlementDays:         intPtr(1),
			SettlementSLA:          "H+1 (mengikuti kebijakan Belibayar)",
			MinAmount:              int64Ptr(5000),
			MaxAmount:              int64Ptr(50000000),
			MethodTypeCode:         &code,
		})
	}
	gateways = append(gateways, gatewaySeedItem{
		Name:           "Tunai (Cash)",
		Provider:       "Internal Kasir",
		ChannelType:    "cash",
		Status:         "active",
		Environment:    "production",
		IsProdReady:    true,
		Description:    "Pembayaran tunai langsung di kasir / workshop.",
		FeeType:        "none",
		FeeFlat:        int64Ptr(0),
		FeePercent:     float64Ptr(0),
		FeeBearer:      "merchant",
		SettlementDays: intPtr(0),
		SettlementSLA:  "Instan (Tunai di Tempat)",
		Instructions:   strPtr("Terima uang tunai di kasir dan catat nominal pembayaran."),
	})

	bankNames := []string{
		"Bank BCA",
		"Bank Mandiri",
		"Bank BRI",
		"Bank BNI",
		"Bank BSI",
		"Bank BTN",
		"Bank CIMB Niaga",
		"Bank Danamon",
		"Bank Permata",
		"Bank OCBC",
		"Bank Panin",
		"Bank Mega",
		"Bank Maybank Indonesia",
		"Bank Jago",
		"SeaBank Indonesia",
	}
	for _, bName := range bankNames {
		gateways = append(gateways, gatewaySeedItem{
			Name:           bName,
			Provider:       "Manual Transfer",
			ChannelType:    "bank_transfer",
			Status:         "active",
			Environment:    "production",
			IsProdReady:    true,
			Description:    fmt.Sprintf("Transfer manual ke rekening %s dengan unggah 1 foto bukti transfer.", bName),
			FeeType:        "none",
			FeeFlat:        int64Ptr(0),
			FeePercent:     float64Ptr(0),
			FeeBearer:      "merchant",
			SettlementDays: intPtr(0),
			SettlementSLA:  "Verifikasi Manual",
			Instructions:   strPtr(fmt.Sprintf("Transfer ke rekening %s perusahaan, lalu unggah 1 foto bukti transfer.", bName)),
		})
	}

	ewalletNames := []string{
		"GoPay",
		"OVO",
		"DANA",
		"ShopeePay",
		"LinkAja",
	}
	for _, ewName := range ewalletNames {
		gateways = append(gateways, gatewaySeedItem{
			Name:           ewName,
			Provider:       "Manual Transfer",
			ChannelType:    "ewallet",
			Status:         "active",
			Environment:    "production",
			IsProdReady:    true,
			Description:    fmt.Sprintf("Pembayaran via e-wallet %s.", ewName),
			FeeType:        "none",
			FeeFlat:        int64Ptr(0),
			FeePercent:     float64Ptr(0),
			FeeBearer:      "merchant",
			SettlementDays: intPtr(0),
			SettlementSLA:  "Verifikasi Manual",
			Instructions:   strPtr(fmt.Sprintf("Kirim pembayaran ke akun %s perusahaan dan lampirkan bukti transaksi.", ewName)),
		})
	}

	for _, g := range gateways {
		var exists int
		if err := db.NewSelect().TableExpr("billing.payment_gateways").ColumnExpr("COUNT(*)").Where("name = ?", g.Name).Scan(ctx, &exists); err == nil && exists > 0 {
			continue
		}

		id, err := sharedentities.NewUUIDv7()
		if err != nil {
			return err
		}
		dek, err := envelope.GenerateDEK()
		if err != nil {
			return err
		}
		wrappedDEK, kekVer, err := envelope.WrapDEK(dek, id.String())
		if err != nil {
			crypto.ZeroBytes(dek)
			return err
		}
		var apiKeyEnc, apiSecEnc, whSecEnc string
		if g.APIKey != "" {
			apiKeyEnc, _ = envelope.EncryptField(dek, g.APIKey, id.String()+":api_key")
		}
		if g.APISecret != "" {
			apiSecEnc, _ = envelope.EncryptField(dek, g.APISecret, id.String()+":api_secret")
		}
		if g.WebhookSecret != "" {
			whSecEnc, _ = envelope.EncryptField(dek, g.WebhookSecret, id.String()+":webhook_secret")
		}
		crypto.ZeroBytes(dek)

		row := map[string]any{
			"id":                       id,
			"name":                     g.Name,
			"provider":                 g.Provider,
			"channel_type":             g.ChannelType,
			"status":                   g.Status,
			"environment":              g.Environment,
			"is_prod_ready":            g.IsProdReady,
			"requires_api_replacement": g.RequiresAPIReplacement,
			"description":              g.Description,
			"fee_type":                 g.FeeType,
			"fee_flat":                 g.FeeFlat,
			"fee_percent":              g.FeePercent,
			"fee_bearer":               g.FeeBearer,
			"settlement_days":          g.SettlementDays,
			"settlement_sla":           g.SettlementSLA,
			"min_amount":               g.MinAmount,
			"max_amount":               g.MaxAmount,
			"instructions":             g.Instructions,
			"method_type_code":         g.MethodTypeCode,
			"api_key_enc":              apiKeyEnc,
			"api_secret_enc":           apiSecEnc,
			"webhook_secret_enc":       whSecEnc,
			"encrypted_dek":            wrappedDEK,
			"kek_version":              kekVer,
			"created_at":               now,
			"updated_at":               now,
		}
		_, err = db.NewInsert().Model(&row).TableExpr("billing.payment_gateways").Exec(ctx)
		if err != nil {
			return fmt.Errorf("seed payment gateway %s: %w", g.Name, err)
		}
	}

	return nil
}

func int64Ptr(v int64) *int64       { return &v }
func intPtr(v int) *int             { return &v }
func float64Ptr(v float64) *float64 { return &v }
func strPtr(v string) *string       { return &v }

func firstNonEmptySeed(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
