package entities

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const (
	LogoVariantSquare = "square"
	LogoVariantWide   = "wide"
)

func IsLogoVariant(v string) bool {
	return v == LogoVariantSquare || v == LogoVariantWide
}

type SiteSettings struct {
	CompanyName        string
	LegalName          string
	TaxID              string
	Phone              string
	WhatsApp           string
	Email              string
	Website            string
	AddressStreet      string
	AddressCity        string
	AddressProvince    string
	AddressPostalCode  string
	DocumentFooterNote string
	SignerName         string
	SignerTitle        string
	UpdatedByUserID    *uuid.UUID
	CreatedAt          time.Time
	UpdatedAt          time.Time
	BankAccounts       []BankAccount
	Logos              map[string]SiteLogo
}

type BankAccount struct {
	ID            uuid.UUID
	BankName      string
	AccountNumber string
	AccountHolder string
	SortOrder     int
	IsActive      bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type SiteLogo struct {
	Variant         string
	StorageProvider string
	StorageKey      string
	FileName        string
	MimeType        string
	SizeBytes       int64
	Width           *int
	Height          *int
	SHA256Checksum  string
	EncryptedDEK    string
	KEKVersion      int16
	UpdatedAt       time.Time
}

type SiteSettingsRepository interface {
	Get(ctx context.Context) (SiteSettings, error)
	Update(ctx context.Context, settings SiteSettings) (SiteSettings, error)
	GetLogo(ctx context.Context, variant string) (SiteLogo, error)
	UpsertLogo(ctx context.Context, logo SiteLogo) error
	DeleteLogo(ctx context.Context, variant string) error
}
