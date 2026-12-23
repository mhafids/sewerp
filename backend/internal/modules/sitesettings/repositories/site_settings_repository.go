package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/modules/sitesettings/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

type siteSettingsBunModel struct {
	bun.BaseModel `bun:"table:supporting.site_settings,alias:ss"`

	ID                 int16      `bun:"id,pk"`
	CompanyName        string     `bun:"company_name"`
	LegalName          string     `bun:"legal_name"`
	TaxID              string     `bun:"tax_id"`
	Phone              string     `bun:"phone"`
	WhatsApp           string     `bun:"whatsapp"`
	Email              string     `bun:"email"`
	Website            string     `bun:"website"`
	AddressStreet      string     `bun:"address_street"`
	AddressCity        string     `bun:"address_city"`
	AddressProvince    string     `bun:"address_province"`
	AddressPostalCode  string     `bun:"address_postal_code"`
	DocumentFooterNote string     `bun:"document_footer_note"`
	SignerName         string     `bun:"signer_name"`
	SignerTitle        string     `bun:"signer_title"`
	UpdatedByUserID    *uuid.UUID `bun:"updated_by_user_id,type:uuid"`
	CreatedAt          time.Time  `bun:"created_at"`
	UpdatedAt          time.Time  `bun:"updated_at"`
}

type bankAccountBunModel struct {
	bun.BaseModel `bun:"table:supporting.site_bank_accounts,alias:ba"`

	ID            uuid.UUID `bun:"id,pk,type:uuid"`
	BankName      string    `bun:"bank_name"`
	AccountNumber string    `bun:"account_number"`
	AccountHolder string    `bun:"account_holder"`
	SortOrder     int       `bun:"sort_order"`
	IsActive      bool      `bun:"is_active"`
	CreatedAt     time.Time `bun:"created_at"`
	UpdatedAt     time.Time `bun:"updated_at"`
}

type siteLogoBunModel struct {
	bun.BaseModel `bun:"table:supporting.site_logos,alias:sl"`

	Variant         string    `bun:"variant,pk"`
	StorageProvider string    `bun:"storage_provider"`
	StorageKey      string    `bun:"storage_key"`
	FileName        string    `bun:"file_name"`
	MimeType        string    `bun:"mime_type"`
	SizeBytes       int64     `bun:"size_bytes"`
	Width           *int      `bun:"width"`
	Height          *int      `bun:"height"`
	SHA256Checksum  string    `bun:"sha256_checksum"`
	EncryptedDEK    string    `bun:"encrypted_dek"`
	KEKVersion      int16     `bun:"kek_version"`
	UpdatedAt       time.Time `bun:"updated_at"`
}

type SiteSettingsRepository struct {
	db *bun.DB
}

func NewSiteSettingsRepository(db *bun.DB) SiteSettingsRepository {
	return SiteSettingsRepository{db: db}
}

func (r SiteSettingsRepository) ensureRow(ctx context.Context) error {
	_, err := r.db.NewInsert().
		Model(&siteSettingsBunModel{ID: 1, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}).
		On("CONFLICT (id) DO NOTHING").
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("ensure site settings: %w", err)
	}
	return nil
}

func (r SiteSettingsRepository) Get(ctx context.Context) (entities.SiteSettings, error) {
	if err := r.ensureRow(ctx); err != nil {
		return entities.SiteSettings{}, err
	}
	var row siteSettingsBunModel
	if err := r.db.NewSelect().Model(&row).Where("ss.id = 1").Scan(ctx); err != nil {
		return entities.SiteSettings{}, fmt.Errorf("get site settings: %w", err)
	}

	var accountRows []bankAccountBunModel
	if err := r.db.NewSelect().Model(&accountRows).
		OrderExpr("ba.sort_order ASC, ba.created_at ASC, ba.id ASC").Scan(ctx); err != nil {
		return entities.SiteSettings{}, fmt.Errorf("list site bank accounts: %w", err)
	}
	accounts := make([]entities.BankAccount, 0, len(accountRows))
	for _, a := range accountRows {
		accounts = append(accounts, entities.BankAccount{
			ID: a.ID, BankName: a.BankName, AccountNumber: a.AccountNumber,
			AccountHolder: a.AccountHolder, SortOrder: a.SortOrder, IsActive: a.IsActive,
			CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt,
		})
	}

	var logoRows []siteLogoBunModel
	if err := r.db.NewSelect().Model(&logoRows).Scan(ctx); err != nil {
		return entities.SiteSettings{}, fmt.Errorf("list site logos: %w", err)
	}
	logos := make(map[string]entities.SiteLogo, len(logoRows))
	for _, l := range logoRows {
		logos[l.Variant] = toLogoEntity(l)
	}

	return entities.SiteSettings{
		CompanyName: row.CompanyName, LegalName: row.LegalName, TaxID: row.TaxID,
		Phone: row.Phone, WhatsApp: row.WhatsApp, Email: row.Email, Website: row.Website,
		AddressStreet: row.AddressStreet, AddressCity: row.AddressCity,
		AddressProvince: row.AddressProvince, AddressPostalCode: row.AddressPostalCode,
		DocumentFooterNote: row.DocumentFooterNote, SignerName: row.SignerName,
		SignerTitle: row.SignerTitle, UpdatedByUserID: row.UpdatedByUserID,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		BankAccounts: accounts, Logos: logos,
	}, nil
}

func (r SiteSettingsRepository) Update(ctx context.Context, settings entities.SiteSettings) (entities.SiteSettings, error) {
	if err := r.ensureRow(ctx); err != nil {
		return entities.SiteSettings{}, err
	}
	now := time.Now().UTC()
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		_, err := tx.NewUpdate().
			Model(&siteSettingsBunModel{ID: 1}).
			Set("company_name = ?", settings.CompanyName).
			Set("legal_name = ?", settings.LegalName).
			Set("tax_id = ?", settings.TaxID).
			Set("phone = ?", settings.Phone).
			Set("whatsapp = ?", settings.WhatsApp).
			Set("email = ?", settings.Email).
			Set("website = ?", settings.Website).
			Set("address_street = ?", settings.AddressStreet).
			Set("address_city = ?", settings.AddressCity).
			Set("address_province = ?", settings.AddressProvince).
			Set("address_postal_code = ?", settings.AddressPostalCode).
			Set("document_footer_note = ?", settings.DocumentFooterNote).
			Set("signer_name = ?", settings.SignerName).
			Set("signer_title = ?", settings.SignerTitle).
			Set("updated_by_user_id = ?", settings.UpdatedByUserID).
			Set("updated_at = ?", now).
			Where("id = 1").
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("update site settings: %w", err)
		}

		if _, err := tx.NewDelete().Model((*bankAccountBunModel)(nil)).Where("1 = 1").Exec(ctx); err != nil {
			return fmt.Errorf("clear site bank accounts: %w", err)
		}
		if len(settings.BankAccounts) > 0 {
			rows := make([]bankAccountBunModel, 0, len(settings.BankAccounts))
			for i, a := range settings.BankAccounts {
				rows = append(rows, bankAccountBunModel{
					ID: a.ID, BankName: a.BankName, AccountNumber: a.AccountNumber,
					AccountHolder: a.AccountHolder, SortOrder: i, IsActive: a.IsActive,
					CreatedAt: now, UpdatedAt: now,
				})
			}
			if _, err := tx.NewInsert().Model(&rows).Exec(ctx); err != nil {
				return fmt.Errorf("insert site bank accounts: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return entities.SiteSettings{}, err
	}
	return r.Get(ctx)
}

func (r SiteSettingsRepository) GetLogo(ctx context.Context, variant string) (entities.SiteLogo, error) {
	var row siteLogoBunModel
	if err := r.db.NewSelect().Model(&row).Where("sl.variant = ?", variant).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.SiteLogo{}, sharedentities.ErrNotFound
		}
		return entities.SiteLogo{}, fmt.Errorf("get site logo: %w", err)
	}
	return toLogoEntity(row), nil
}

func (r SiteSettingsRepository) UpsertLogo(ctx context.Context, logo entities.SiteLogo) error {
	row := siteLogoBunModel{
		Variant: logo.Variant, StorageProvider: logo.StorageProvider,
		StorageKey: logo.StorageKey, FileName: logo.FileName, MimeType: logo.MimeType,
		SizeBytes: logo.SizeBytes, Width: logo.Width, Height: logo.Height,
		SHA256Checksum: logo.SHA256Checksum, EncryptedDEK: logo.EncryptedDEK,
		KEKVersion: logo.KEKVersion, UpdatedAt: logo.UpdatedAt,
	}
	_, err := r.db.NewInsert().Model(&row).
		On("CONFLICT (variant) DO UPDATE").
		Set("storage_provider = EXCLUDED.storage_provider").
		Set("storage_key = EXCLUDED.storage_key").
		Set("file_name = EXCLUDED.file_name").
		Set("mime_type = EXCLUDED.mime_type").
		Set("size_bytes = EXCLUDED.size_bytes").
		Set("width = EXCLUDED.width").
		Set("height = EXCLUDED.height").
		Set("sha256_checksum = EXCLUDED.sha256_checksum").
		Set("encrypted_dek = EXCLUDED.encrypted_dek").
		Set("kek_version = EXCLUDED.kek_version").
		Set("updated_at = EXCLUDED.updated_at").
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("upsert site logo: %w", err)
	}
	return nil
}

func (r SiteSettingsRepository) DeleteLogo(ctx context.Context, variant string) error {
	res, err := r.db.NewDelete().Model((*siteLogoBunModel)(nil)).Where("variant = ?", variant).Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete site logo: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return sharedentities.ErrNotFound
	}
	return nil
}

func toLogoEntity(row siteLogoBunModel) entities.SiteLogo {
	return entities.SiteLogo{
		Variant: row.Variant, StorageProvider: row.StorageProvider,
		StorageKey: row.StorageKey, FileName: row.FileName, MimeType: row.MimeType,
		SizeBytes: row.SizeBytes, Width: row.Width, Height: row.Height,
		SHA256Checksum: row.SHA256Checksum, EncryptedDEK: row.EncryptedDEK,
		KEKVersion: row.KEKVersion, UpdatedAt: row.UpdatedAt,
	}
}
