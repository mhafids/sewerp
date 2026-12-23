package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/hikuga/sewerp/backend/internal/modules/sitesettings/entities"
)

type BankAccountRequest struct {
	ID            *string `json:"id"`
	BankName      string  `json:"bank_name" validate:"required,max=100,no_ctrl"`
	AccountNumber string  `json:"account_number" validate:"required,max=60,no_ctrl"`
	AccountHolder string  `json:"account_holder" validate:"required,max=150,no_ctrl"`
	IsActive      *bool   `json:"is_active"`
}

type UpdateSettingsRequest struct {
	CompanyName        string               `json:"company_name" validate:"required,max=150,no_ctrl"`
	LegalName          string               `json:"legal_name" validate:"max=200,no_ctrl"`
	TaxID              string               `json:"tax_id" validate:"max=60,no_ctrl"`
	Phone              string               `json:"phone" validate:"max=40,no_ctrl"`
	WhatsApp           string               `json:"whatsapp" validate:"max=40,no_ctrl"`
	Email              string               `json:"email" validate:"omitempty,email,max=150"`
	Website            string               `json:"website" validate:"max=200,no_ctrl"`
	AddressStreet      string               `json:"address_street" validate:"max=500,no_ctrl"`
	AddressCity        string               `json:"address_city" validate:"max=100,no_ctrl"`
	AddressProvince    string               `json:"address_province" validate:"max=100,no_ctrl"`
	AddressPostalCode  string               `json:"address_postal_code" validate:"max=10,no_ctrl"`
	DocumentFooterNote string               `json:"document_footer_note" validate:"max=1000,no_ctrl"`
	SignerName         string               `json:"signer_name" validate:"max=150,no_ctrl"`
	SignerTitle        string               `json:"signer_title" validate:"max=150,no_ctrl"`
	BankAccounts       []BankAccountRequest `json:"bank_accounts" validate:"max=20,dive"`
}

type BankAccountResponse struct {
	ID            uuid.UUID `json:"id"`
	BankName      string    `json:"bank_name"`
	AccountNumber string    `json:"account_number"`
	AccountHolder string    `json:"account_holder"`
	SortOrder     int       `json:"sort_order"`
	IsActive      bool      `json:"is_active"`
}

type LogoResponse struct {
	Variant   string    `json:"variant"`
	URL       string    `json:"url"`
	FileName  string    `json:"file_name"`
	MimeType  string    `json:"mime_type"`
	SizeBytes int64     `json:"size_bytes"`
	Width     *int      `json:"width,omitempty"`
	Height    *int      `json:"height,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SiteSettingsResponse struct {
	CompanyName        string                  `json:"company_name"`
	LegalName          string                  `json:"legal_name"`
	TaxID              string                  `json:"tax_id"`
	Phone              string                  `json:"phone"`
	WhatsApp           string                  `json:"whatsapp"`
	Email              string                  `json:"email"`
	Website            string                  `json:"website"`
	AddressStreet      string                  `json:"address_street"`
	AddressCity        string                  `json:"address_city"`
	AddressProvince    string                  `json:"address_province"`
	AddressPostalCode  string                  `json:"address_postal_code"`
	DocumentFooterNote string                  `json:"document_footer_note"`
	SignerName         string                  `json:"signer_name"`
	SignerTitle        string                  `json:"signer_title"`
	BankAccounts       []BankAccountResponse   `json:"bank_accounts"`
	Logos              map[string]LogoResponse `json:"logos"`
	UpdatedAt          time.Time               `json:"updated_at"`
}

type PublicSiteSettingsResponse struct {
	CompanyName        string                  `json:"company_name"`
	LegalName          string                  `json:"legal_name"`
	TaxID              string                  `json:"tax_id"`
	Phone              string                  `json:"phone"`
	WhatsApp           string                  `json:"whatsapp"`
	Email              string                  `json:"email"`
	Website            string                  `json:"website"`
	AddressStreet      string                  `json:"address_street"`
	AddressCity        string                  `json:"address_city"`
	AddressProvince    string                  `json:"address_province"`
	AddressPostalCode  string                  `json:"address_postal_code"`
	DocumentFooterNote string                  `json:"document_footer_note"`
	SignerName         string                  `json:"signer_name"`
	SignerTitle        string                  `json:"signer_title"`
	BankAccounts       []BankAccountResponse   `json:"bank_accounts"`
	Logos              map[string]LogoResponse `json:"logos"`
	UpdatedAt          time.Time               `json:"updated_at"`
}

type SiteSettingsModelConnector struct{}

func NewSiteSettingsModelConnector() SiteSettingsModelConnector {
	return SiteSettingsModelConnector{}
}

func logoURL(variant string, updatedAt time.Time) string {
	return "/api/v1/supporting/site-settings/logo/" + variant + "?v=" + updatedAt.UTC().Format("20060102150405")
}

func (c SiteSettingsModelConnector) ToResponse(s entities.SiteSettings, activeOnly bool) SiteSettingsResponse {
	accounts := make([]BankAccountResponse, 0, len(s.BankAccounts))
	for _, a := range s.BankAccounts {
		if activeOnly && !a.IsActive {
			continue
		}
		accounts = append(accounts, BankAccountResponse{
			ID: a.ID, BankName: a.BankName, AccountNumber: a.AccountNumber,
			AccountHolder: a.AccountHolder, SortOrder: a.SortOrder, IsActive: a.IsActive,
		})
	}
	logos := make(map[string]LogoResponse, len(s.Logos))
	for variant, l := range s.Logos {
		logos[variant] = LogoResponse{
			Variant: variant, URL: logoURL(variant, l.UpdatedAt), FileName: l.FileName,
			MimeType: l.MimeType, SizeBytes: l.SizeBytes, Width: l.Width, Height: l.Height,
			UpdatedAt: l.UpdatedAt,
		}
	}
	return SiteSettingsResponse{
		CompanyName: s.CompanyName, LegalName: s.LegalName, TaxID: s.TaxID,
		Phone: s.Phone, WhatsApp: s.WhatsApp, Email: s.Email, Website: s.Website,
		AddressStreet: s.AddressStreet, AddressCity: s.AddressCity,
		AddressProvince: s.AddressProvince, AddressPostalCode: s.AddressPostalCode,
		DocumentFooterNote: s.DocumentFooterNote, SignerName: s.SignerName,
		SignerTitle: s.SignerTitle, BankAccounts: accounts, Logos: logos,
		UpdatedAt: s.UpdatedAt,
	}
}

func (c SiteSettingsModelConnector) ToPublicResponse(s entities.SiteSettings) PublicSiteSettingsResponse {
	full := c.ToResponse(s, true)
	return PublicSiteSettingsResponse{
		CompanyName: full.CompanyName, LegalName: full.LegalName, TaxID: full.TaxID,
		Phone: full.Phone, WhatsApp: full.WhatsApp, Email: full.Email, Website: full.Website,
		AddressStreet: full.AddressStreet, AddressCity: full.AddressCity,
		AddressProvince: full.AddressProvince, AddressPostalCode: full.AddressPostalCode,
		DocumentFooterNote: full.DocumentFooterNote, SignerName: full.SignerName,
		SignerTitle: full.SignerTitle, BankAccounts: full.BankAccounts,
		Logos: full.Logos, UpdatedAt: full.UpdatedAt,
	}
}

func (c SiteSettingsModelConnector) ToEntity(req UpdateSettingsRequest) (entities.SiteSettings, error) {
	out := entities.SiteSettings{
		CompanyName: req.CompanyName, LegalName: req.LegalName, TaxID: req.TaxID,
		Phone: req.Phone, WhatsApp: req.WhatsApp, Email: req.Email, Website: req.Website,
		AddressStreet: req.AddressStreet, AddressCity: req.AddressCity,
		AddressProvince: req.AddressProvince, AddressPostalCode: req.AddressPostalCode,
		DocumentFooterNote: req.DocumentFooterNote, SignerName: req.SignerName,
		SignerTitle: req.SignerTitle,
	}
	for _, a := range req.BankAccounts {
		acc := entities.BankAccount{
			BankName: a.BankName, AccountNumber: a.AccountNumber,
			AccountHolder: a.AccountHolder, IsActive: true,
		}
		if a.IsActive != nil {
			acc.IsActive = *a.IsActive
		}
		if a.ID != nil && *a.ID != "" {
			id, err := uuid.Parse(*a.ID)
			if err != nil {
				return entities.SiteSettings{}, err
			}
			acc.ID = id
		}
		out.BankAccounts = append(out.BankAccounts, acc)
	}
	return out, nil
}
