package database

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"

	srgentities "github.com/hikuga/sewerp/backend/internal/modules/surcharges/entities"
	srguc "github.com/hikuga/sewerp/backend/internal/modules/surcharges/usecases"
)

// SeedSurcharges menghapus seluruh surcharge lama lalu menanam 200+ kasus
// real-world industri konveksi/garment (per_size per potong, per_item flat
// sekali per baris item, per_order flat sekali per order).
func SeedSurcharges(ctx context.Context, db *bun.DB, uc srguc.SurchargeUsecase) error {
	if err := validateSurchargeSeedData(surchargeSeedData); err != nil {
		return err
	}
	if _, err := db.NewDelete().TableExpr("crm.surcharges").Where("1 = 1").Exec(ctx); err != nil {
		return fmt.Errorf("seed surcharges wipe old rows: %w", err)
	}

	for i := range surchargeSeedData {
		s := srgentities.Surcharge{
			Name:        surchargeSeedData[i].Name,
			Scope:       surchargeSeedData[i].Scope,
			Amount:      surchargeSeedData[i].Amount,
			Description: surchargeSeedData[i].Description,
			Status:      surchargeSeedData[i].Status,
		}
		if _, err := uc.CreateSurcharge(ctx, s); err != nil {
			return fmt.Errorf("seed surcharge %s: %w", s.Name, err)
		}
	}
	return nil
}
