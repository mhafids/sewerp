package entities

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

type PriceListStatus string

const (
	StatusActive   PriceListStatus = "active"
	StatusArchived PriceListStatus = "archived"
)

type PriceListMockup struct {
	AssetID   *uuid.UUID
	FileName  string
	MimeType  string
	URL       string
	SizeBytes int64
}

type SurchargeSummary struct {
	ID     uuid.UUID
	Name   string
	Scope  string
	Amount int64
	Status string
}

type PriceListItemTier struct {
	ID        uuid.UUID
	MinQty    int
	UnitPrice int64
}

type PriceListItem struct {
	ID           uuid.UUID
	SKU          string
	ItemName     string
	DurationDays int
	Tiers        []PriceListItemTier
	Description  string
	Mockups      []PriceListMockup
	SurchargeIDs []uuid.UUID
	Surcharges   []SurchargeSummary
}

type PriceList struct {
	ID           uuid.UUID
	Code         string
	Name         string
	CustomerID   uuid.UUID
	CustomerName string
	CustomerCode string
	Description  string
	Status       PriceListStatus
	Items        []PriceListItem
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type AvailableCustomer struct {
	ID   uuid.UUID
	Code string
	Name string
}

func (p PriceList) ValidateInvariants() error {
	if len(p.Items) == 0 {
		return fmt.Errorf("%w: minimal 1 detail item wajib diisi", sharedentities.ErrValidation)
	}
	seenSKUs := make(map[string]int, len(p.Items))
	for i, item := range p.Items {
		normSKU := strings.ToLower(strings.TrimSpace(item.SKU))
		if normSKU == "" {
			return fmt.Errorf("%w: SKU item #%d wajib diisi", sharedentities.ErrValidation, i+1)
		}
		if prevIdx, exists := seenSKUs[normSKU]; exists {
			return fmt.Errorf("%w: SKU %q duplikat dengan item #%d", sharedentities.ErrValidation, item.SKU, prevIdx+1)
		}
		seenSKUs[normSKU] = i

		if len(item.Tiers) == 0 {
			return fmt.Errorf("%w: minimal 1 tier harga wajib diisi pada item #%d", sharedentities.ErrValidation, i+1)
		}
		seenMinQty := make(map[int]int, len(item.Tiers))
		hasBaseTier := false
		for j, tier := range item.Tiers {
			if tier.MinQty < 1 {
				return fmt.Errorf("%w: min. qty tier #%d pada item #%d minimal 1", sharedentities.ErrValidation, j+1, i+1)
			}
			if prevTierIdx, exists := seenMinQty[tier.MinQty]; exists {
				return fmt.Errorf("%w: min. qty %d pada item #%d tumpang tindih dengan tier #%d", sharedentities.ErrValidation, tier.MinQty, i+1, prevTierIdx+1)
			}
			seenMinQty[tier.MinQty] = j
			if tier.MinQty == 1 {
				hasBaseTier = true
			}
		}
		if !hasBaseTier {
			return fmt.Errorf("%w: item #%d wajib memiliki tier dengan min. qty 1", sharedentities.ErrValidation, i+1)
		}

		seenSrg := make(map[uuid.UUID]struct{}, len(item.SurchargeIDs))
		for _, sid := range item.SurchargeIDs {
			if _, exists := seenSrg[sid]; exists {
				return fmt.Errorf("%w: tidak boleh ada biaya tambahan yang duplikat dalam satu item", sharedentities.ErrValidation)
			}
			seenSrg[sid] = struct{}{}
		}
	}
	return nil
}

func GeneratePriceListCode(now time.Time) string {
	yyyymm := now.Format("200601")
	nBig, err := rand.Int(rand.Reader, big.NewInt(1000000))
	rnd := int64(0)
	if err == nil {
		rnd = nBig.Int64()
	}
	numStr := fmt.Sprintf("%s%06d", yyyymm, rnd)
	num, _ := strconv.ParseInt(numStr, 10, 64)
	return "PL" + strings.ToUpper(strconv.FormatInt(num, 32))
}
