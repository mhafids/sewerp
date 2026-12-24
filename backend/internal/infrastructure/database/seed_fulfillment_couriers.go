package database

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	curentities "github.com/hikuga/sewerp/backend/internal/modules/couriers/entities"
	curuc "github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
)

// courierSeed mirrors frontend/src/shared/APIs/couriers/couriers.constants.ts.
var courierSeed = []curentities.Courier{
	{Code: "JNE", Name: "JNE", Type: curentities.CourierTypeRegular, Status: curentities.CourierStatusActive},
	{Code: "JNT", Name: "J&T Express", Type: curentities.CourierTypeRegular, Status: curentities.CourierStatusActive},
	{Code: "SCP", Name: "SiCepat", Type: curentities.CourierTypeCargo, Status: curentities.CourierStatusActive},
	{Code: "ANA", Name: "AnterAja", Type: curentities.CourierTypeRegular, Status: curentities.CourierStatusActive},
	{Code: "NIN", Name: "Ninja Express", Type: curentities.CourierTypeRegular, Status: curentities.CourierStatusInactive},
	{Code: "KLG", Name: "KALOG", Type: curentities.CourierTypeRail, Status: curentities.CourierStatusActive},
	{Code: "GRB", Name: "Grab Express", Type: curentities.CourierTypeInstant, Status: curentities.CourierStatusActive},
	{Code: "GOS", Name: "GoSend", Type: curentities.CourierTypeInstant, Status: curentities.CourierStatusInactive},
}

var courierUpdatedAtSeed = []string{
	"2026-11-20T09:00:00+07:00",
	"2026-11-20T09:05:00+07:00",
	"2026-11-20T09:10:00+07:00",
	"2026-11-20T09:15:00+07:00",
	"2026-11-18T14:30:00+07:00",
	"2026-11-20T09:20:00+07:00",
	"2026-11-19T08:00:00+07:00",
	"2026-11-15T11:00:00+07:00",
}

// Placeholder enterprise credentials — encrypted at rest via envelope crypto.
var courierIntegrationSeed = []struct{ BaseURL, APIKey, APISecret, PIC, Email, Phone string }{
	{"https://api.jne.co.id/v1", "sk_jne_seed_0001", "ss_jne_seed_0001", "Rina Kartika", "integrasi@jne.example.co.id", "021-29278888"},
	{"https://api.jetexpress.co.id/v1", "sk_jnt_seed_0001", "ss_jnt_seed_0001", "Bagus Prasetyo", "api@jetexpress.example.co.id", "021-50998899"},
	{"https://api.sicepat.com/v1", "sk_scp_seed_0001", "ss_scp_seed_0001", "Dewi Anggraini", "partner@sicepat.example.com", "021-80625588"},
	{"https://api.anteraja.id/v1", "sk_ana_seed_0001", "ss_ana_seed_0001", "Fajar Nugroho", "api@anteraja.example.id", "021-30001999"},
	{"https://api.ninjaexpress.id/v1", "sk_nin_seed_0001", "ss_nin_seed_0001", "Sari Wulandari", "support@ninja.example.id", "021-50917711"},
	{"https://api.kalog.co.id/v1", "sk_klg_seed_0001", "ss_klg_seed_0001", "Hendra Wijaya", "kargo@kalog.example.co.id", "021-87989911"},
	{"https://api.grab.com/express/v1", "sk_grb_seed_0001", "ss_grb_seed_0001", "Maya Lestari", "express@grab.example.com", "0800-1000-001"},
	{"https://api.gosend.gojek.io/v1", "sk_gos_seed_0001", "ss_gos_seed_0001", "Andi Saputra", "gosend@gopartner.example.com", "021-50001100"},
}

func SeedCouriers(ctx context.Context, db *bun.DB, uc curuc.CourierUsecase) error {
	var existing int
	if err := db.NewSelect().TableExpr("fulfillment.couriers").ColumnExpr("COUNT(*)").Where("code <> 'BITESHIP'").Scan(ctx, &existing); err != nil {
		return fmt.Errorf("count seeded couriers: %w", err)
	}
	for i := range courierSeed {
		if existing > 0 {
			break
		}
		seed := courierSeed[i]
		integ := courierIntegrationSeed[i]
		updatedAt, err := time.Parse(time.RFC3339, courierUpdatedAtSeed[i])
		if err != nil {
			return fmt.Errorf("parse courier seed time %d: %w", i, err)
		}
		c := seed
		c.LogoURL = fmt.Sprintf("/logos/couriers/%s.png", seed.Code)
		c.APIBaseURL = integ.BaseURL
		c.APIKey = integ.APIKey
		c.APISecret = integ.APISecret
		c.PICName = integ.PIC
		c.ContactEmail = integ.Email
		c.ContactPhone = integ.Phone
		c.CreatedAt = updatedAt
		c.UpdatedAt = updatedAt

		if _, err := uc.CreateCourier(ctx, c); err != nil {
			return fmt.Errorf("seed courier %s: %w", seed.Code, err)
		}
	}
	if err := ensureBiteshipCourier(ctx, db, uc); err != nil {
		return err
	}
	return SeedCourierServices(ctx, db, uc)
}

func ensureBiteshipCourier(ctx context.Context, db *bun.DB, uc curuc.CourierUsecase) error {
	var count int
	if err := db.NewSelect().TableExpr("fulfillment.couriers").ColumnExpr("COUNT(*)").Where("code = 'BITESHIP'").Scan(ctx, &count); err != nil {
		return fmt.Errorf("check biteship courier: %w", err)
	}
	if count > 0 {
		return nil
	}
	_, err := uc.CreateCourier(ctx, curentities.Courier{
		Code: "BITESHIP", Name: "Biteship", Type: curentities.CourierTypeAggregator,
		Status: curentities.CourierStatusActive, LogoURL: "/logos/couriers/biteship.png",
	})
	if err != nil {
		return fmt.Errorf("seed biteship courier: %w", err)
	}
	return nil
}

type serviceSeed struct {
	CourierCode string
	Code        string
	Name        string
	ServiceType curentities.CourierServiceType
	MinDays     *int16
	MaxDays     *int16
	SLALabel    string
	Status      curentities.CourierStatus
	Description string
}

func int16Ptr(v int16) *int16 { return &v }

var courierServiceSeedData = []serviceSeed{
	// JNE
	{CourierCode: "JNE", Code: "REG", Name: "JNE Reguler", ServiceType: curentities.ServiceTypeRegular, MinDays: int16Ptr(2), MaxDays: int16Ptr(3), SLALabel: "2-3 hari", Status: curentities.CourierStatusActive, Description: "Layanan reguler standar ke seluruh Indonesia."},
	{CourierCode: "JNE", Code: "OKE", Name: "JNE OKE (Ekonomis)", ServiceType: curentities.ServiceTypeEconomy, MinDays: int16Ptr(3), MaxDays: int16Ptr(5), SLALabel: "3-5 hari", Status: curentities.CourierStatusActive, Description: "Ongkos Kirim Ekonomis untuk pengiriman hemat."},
	{CourierCode: "JNE", Code: "YES", Name: "JNE YES (Next Day)", ServiceType: curentities.ServiceTypeNextDay, MinDays: int16Ptr(1), MaxDays: int16Ptr(1), SLALabel: "Besok sampai", Status: curentities.CourierStatusActive, Description: "Yakin Esok Sampai untuk paket prioritas."},
	{CourierCode: "JNE", Code: "JTR", Name: "JNE Trucking (Kargo)", ServiceType: curentities.ServiceTypeCargo, MinDays: int16Ptr(4), MaxDays: int16Ptr(7), SLALabel: "4-7 hari", Status: curentities.CourierStatusActive, Description: "Kargo darat/laut untuk koli besar & partai konveksi."},
	// J&T Express
	{CourierCode: "JNT", Code: "EZ", Name: "J&T EZ (Reguler)", ServiceType: curentities.ServiceTypeRegular, MinDays: int16Ptr(2), MaxDays: int16Ptr(3), SLALabel: "2-3 hari", Status: curentities.CourierStatusActive, Description: "Layanan reguler J&T Express."},
	{CourierCode: "JNT", Code: "JSD", Name: "J&T Super (Next Day)", ServiceType: curentities.ServiceTypeNextDay, MinDays: int16Ptr(1), MaxDays: int16Ptr(1), SLALabel: "1 hari", Status: curentities.CourierStatusActive, Description: "Pengiriman kilat keesokan hari."},
	{CourierCode: "JNT", Code: "CARGO", Name: "J&T Cargo", ServiceType: curentities.ServiceTypeCargo, MinDays: int16Ptr(3), MaxDays: int16Ptr(6), SLALabel: "3-6 hari", Status: curentities.CourierStatusActive, Description: "Layanan kargo berat & dus besar."},
	// SiCepat
	{CourierCode: "SCP", Code: "REG", Name: "SiCepat REG", ServiceType: curentities.ServiceTypeRegular, MinDays: int16Ptr(2), MaxDays: int16Ptr(3), SLALabel: "2-3 hari", Status: curentities.CourierStatusActive, Description: "Pengiriman reguler SiCepat."},
	{CourierCode: "SCP", Code: "HALU", Name: "SiCepat HALU (Ekonomis)", ServiceType: curentities.ServiceTypeEconomy, MinDays: int16Ptr(3), MaxDays: int16Ptr(5), SLALabel: "3-5 hari", Status: curentities.CourierStatusActive, Description: "Harga mulai lima ribuan untuk pengiriman ekonomis."},
	{CourierCode: "SCP", Code: "BEST", Name: "SiCepat BEST (Next Day)", ServiceType: curentities.ServiceTypeNextDay, MinDays: int16Ptr(1), MaxDays: int16Ptr(1), SLALabel: "Besok sampai", Status: curentities.CourierStatusActive, Description: "Besok Sampai Tujuan."},
	{CourierCode: "SCP", Code: "GOKIL", Name: "SiCepat GOKIL (Kargo)", ServiceType: curentities.ServiceTypeCargo, MinDays: int16Ptr(3), MaxDays: int16Ptr(6), SLALabel: "3-6 hari", Status: curentities.CourierStatusActive, Description: "Kargo kilat untuk muatan besar."},
	// AnterAja
	{CourierCode: "ANA", Code: "REG", Name: "AnterAja Reguler", ServiceType: curentities.ServiceTypeRegular, MinDays: int16Ptr(2), MaxDays: int16Ptr(3), SLALabel: "2-3 hari", Status: curentities.CourierStatusActive, Description: "Layanan reguler AnterAja."},
	{CourierCode: "ANA", Code: "NEXT", Name: "AnterAja Next Day", ServiceType: curentities.ServiceTypeNextDay, MinDays: int16Ptr(1), MaxDays: int16Ptr(1), SLALabel: "1 hari", Status: curentities.CourierStatusActive, Description: "Pengiriman keesokan hari."},
	{CourierCode: "ANA", Code: "SD", Name: "AnterAja Same Day", ServiceType: curentities.ServiceTypeSameDay, MinDays: int16Ptr(0), MaxDays: int16Ptr(0), SLALabel: "Hari yang sama", Status: curentities.CourierStatusActive, Description: "Tiba di hari yang sama dalam kota."},
	{CourierCode: "ANA", Code: "CARGO", Name: "AnterAja Kargo", ServiceType: curentities.ServiceTypeCargo, MinDays: int16Ptr(3), MaxDays: int16Ptr(6), SLALabel: "3-6 hari", Status: curentities.CourierStatusActive, Description: "Kargo antar kota & pulau."},
	// Ninja Express
	{CourierCode: "NIN", Code: "REG", Name: "Ninja Standard", ServiceType: curentities.ServiceTypeRegular, MinDays: int16Ptr(2), MaxDays: int16Ptr(4), SLALabel: "2-4 hari", Status: curentities.CourierStatusActive, Description: "Pengiriman reguler Ninja Express."},
	{CourierCode: "NIN", Code: "NEXT", Name: "Ninja Next Day", ServiceType: curentities.ServiceTypeNextDay, MinDays: int16Ptr(1), MaxDays: int16Ptr(1), SLALabel: "1 hari", Status: curentities.CourierStatusActive, Description: "Pengiriman esok hari."},
	{CourierCode: "NIN", Code: "SAME", Name: "Ninja Same Day", ServiceType: curentities.ServiceTypeSameDay, MinDays: int16Ptr(0), MaxDays: int16Ptr(0), SLALabel: "Hari yang sama", Status: curentities.CourierStatusActive, Description: "Pengiriman hari yang sama."},
	// KALOG
	{CourierCode: "KLG", Code: "RAIL", Name: "KALOG Express (Kereta)", ServiceType: curentities.ServiceTypeRail, MinDays: int16Ptr(1), MaxDays: int16Ptr(3), SLALabel: "1-3 hari", Status: curentities.CourierStatusActive, Description: "Kargo kereta api stasiun ke stasiun / door-to-door."},
	// Grab Express
	{CourierCode: "GRB", Code: "INSTANT", Name: "GrabExpress Instant", ServiceType: curentities.ServiceTypeInstant, MinDays: int16Ptr(0), MaxDays: int16Ptr(0), SLALabel: "1-3 jam", Status: curentities.CourierStatusActive, Description: "Pengiriman instan langsung ke penerima."},
	{CourierCode: "GRB", Code: "SAMEDAY", Name: "GrabExpress Same Day", ServiceType: curentities.ServiceTypeSameDay, MinDays: int16Ptr(0), MaxDays: int16Ptr(0), SLALabel: "4-8 jam", Status: curentities.CourierStatusActive, Description: "Pengiriman same-day dalam kota."},
	// GoSend
	{CourierCode: "GOS", Code: "INSTANT", Name: "GoSend Instant", ServiceType: curentities.ServiceTypeInstant, MinDays: int16Ptr(0), MaxDays: int16Ptr(0), SLALabel: "1-3 jam", Status: curentities.CourierStatusActive, Description: "Pengiriman instan GoSend."},
	{CourierCode: "GOS", Code: "SAMEDAY", Name: "GoSend Same Day", ServiceType: curentities.ServiceTypeSameDay, MinDays: int16Ptr(0), MaxDays: int16Ptr(0), SLALabel: "4-8 jam", Status: curentities.CourierStatusActive, Description: "Pengiriman same-day GoSend."},
}

func SeedCourierServices(ctx context.Context, db *bun.DB, uc curuc.CourierUsecase) error {
	var existing int
	if err := db.NewSelect().TableExpr("fulfillment.courier_services").ColumnExpr("COUNT(*)").Scan(ctx, &existing); err == nil && existing > 0 {
		return nil
	}
	courierIDs, err := loadCourierIDsByCode(ctx, db)
	if err != nil {
		return err
	}
	for _, s := range courierServiceSeedData {
		courierID, ok := courierIDs[s.CourierCode]
		if !ok {
			continue
		}
		_, err := uc.CreateService(ctx, curentities.CourierService{
			CourierID:   courierID,
			Code:        s.Code,
			Name:        s.Name,
			ServiceType: s.ServiceType,
			SLAMinDays:  s.MinDays,
			SLAMaxDays:  s.MaxDays,
			SLALabel:    s.SLALabel,
			Status:      s.Status,
			Description: s.Description,
		})
		if err != nil {
			return fmt.Errorf("seed courier service %s/%s: %w", s.CourierCode, s.Code, err)
		}
	}
	return nil
}

// loadCourierIDsByCode resolves courier ids from the database so seed rows link
// to the randomly generated UUIDv7 primary keys assigned on insert.
func loadCourierIDsByCode(ctx context.Context, db *bun.DB) (map[string]uuid.UUID, error) {
	rows := make([]struct {
		ID   uuid.UUID `bun:"id"`
		Code string    `bun:"code"`
	}, 0)
	if err := db.NewSelect().
		TableExpr("fulfillment.couriers").
		Column("id", "code").
		Where("deleted_at IS NULL").
		Scan(ctx, &rows); err != nil {
		return nil, fmt.Errorf("load courier ids by code: %w", err)
	}
	ids := make(map[string]uuid.UUID, len(rows))
	for _, row := range rows {
		ids[row.Code] = row.ID
	}
	return ids, nil
}
