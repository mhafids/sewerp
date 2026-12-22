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

type CustomerCategory string

const (
	CategoryB2B       CustomerCategory = "b2b"
	CategoryCommunity CustomerCategory = "community"
	CategoryRetail    CustomerCategory = "retail"
)

type CustomerStatus string

const (
	StatusActive      CustomerStatus = "active"
	StatusArchived    CustomerStatus = "archived"
	StatusBlacklisted CustomerStatus = "blacklisted"
)

type CustomerAddress struct {
	ID             uuid.UUID
	Label          string
	RecipientName  string
	RecipientPhone string
	Street         string
	City           string
	Province       string
	PostalCode     string
	IsDefault      bool
}

type Customer struct {
	ID        uuid.UUID
	Code      string
	Name      string
	Phone     string
	Email     string
	Category  CustomerCategory
	Status    CustomerStatus
	Notes     string
	Addresses []CustomerAddress
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ValidateInvariants enforces domain rules that span multiple fields/aggregates.
func (c Customer) ValidateInvariants() error {
	if len(c.Addresses) == 0 {
		return fmt.Errorf("%w: minimal 1 alamat wajib diisi", sharedentities.ErrValidation)
	}
	defaultCount := 0
	for _, addr := range c.Addresses {
		if addr.IsDefault {
			defaultCount++
		}
	}
	if defaultCount != 1 {
		if len(c.Addresses) > 1 {
			return fmt.Errorf("%w: jika memiliki beberapa alamat, tepat satu alamat harus menjadi alamat utama (default)", sharedentities.ErrValidation)
		}
		return fmt.Errorf("%w: alamat utama (default) wajib dipilih", sharedentities.ErrValidation)
	}
	return nil
}

// GenerateCustomerCode produces a compact base-32 customer code (e.g., C2K9X1P8A).
func GenerateCustomerCode(now time.Time) string {
	yyyymm := now.Format("200601")
	nBig, err := rand.Int(rand.Reader, big.NewInt(1000000))
	rnd := int64(0)
	if err == nil {
		rnd = nBig.Int64()
	}
	numStr := fmt.Sprintf("%s%06d", yyyymm, rnd)
	num, _ := strconv.ParseInt(numStr, 10, 64)
	return "C" + strings.ToUpper(strconv.FormatInt(num, 32))
}
