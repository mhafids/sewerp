package usecases

import (
	"testing"
	"time"

	sitesettingsentities "github.com/hikuga/sewerp/backend/internal/modules/sitesettings/entities"
)

func TestBuildBiteshipOriginSettings(t *testing.T) {
	updated := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	settings := sitesettingsentities.SiteSettings{
		CompanyName:       "PT Sewerp Jaya",
		Phone:             "08123456789",
		Email:             "halo@sewerp.id",
		AddressStreet:     "Jl. Melati No. 10",
		AddressCity:       "Bandung",
		AddressProvince:   "Jawa Barat",
		AddressPostalCode: "40123",
		UpdatedAt:         updated,
	}

	got := buildBiteshipOriginSettings(settings)
	if !got.Complete {
		t.Fatalf("expected complete origin settings, got %+v", got)
	}
	if got.OriginContactName != "PT Sewerp Jaya" {
		t.Errorf("contact name = %q", got.OriginContactName)
	}
	if got.OriginContactPhone != "08123456789" {
		t.Errorf("contact phone = %q", got.OriginContactPhone)
	}
	if got.OriginContactEmail != "halo@sewerp.id" {
		t.Errorf("contact email = %q", got.OriginContactEmail)
	}
	if got.OriginAddress != "Jl. Melati No. 10, Bandung, Jawa Barat" {
		t.Errorf("address = %q", got.OriginAddress)
	}
	if got.OriginPostalCode != 40123 {
		t.Errorf("postal code = %d", got.OriginPostalCode)
	}
	if got.UpdatedAt == nil || !got.UpdatedAt.Equal(updated) {
		t.Errorf("updated_at = %v", got.UpdatedAt)
	}
}

func TestBuildBiteshipOriginSettingsFallsBackToWhatsApp(t *testing.T) {
	got := buildBiteshipOriginSettings(sitesettingsentities.SiteSettings{
		CompanyName:       "Toko Sewerp",
		WhatsApp:          "08129876543",
		AddressStreet:     "Jl. Kenanga 5",
		AddressPostalCode: "12345",
	})
	if !got.Complete {
		t.Fatalf("expected complete origin settings, got %+v", got)
	}
	if got.OriginContactPhone != "08129876543" {
		t.Errorf("phone fallback = %q", got.OriginContactPhone)
	}
	if got.OriginAddress != "Jl. Kenanga 5" {
		t.Errorf("address = %q", got.OriginAddress)
	}
}

func TestBuildBiteshipOriginSettingsIncomplete(t *testing.T) {
	cases := []struct {
		name     string
		settings sitesettingsentities.SiteSettings
	}{
		{
			name: "missing postal code",
			settings: sitesettingsentities.SiteSettings{
				CompanyName: "Toko Sewerp", Phone: "08123456789",
				AddressStreet: "Jl. Kenanga 5", AddressPostalCode: "",
			},
		},
		{
			name: "invalid postal code",
			settings: sitesettingsentities.SiteSettings{
				CompanyName: "Toko Sewerp", Phone: "08123456789",
				AddressStreet: "Jl. Kenanga 5", AddressPostalCode: "12AB5",
			},
		},
		{
			name: "missing street",
			settings: sitesettingsentities.SiteSettings{
				CompanyName: "Toko Sewerp", Phone: "08123456789",
				AddressCity: "Bandung", AddressPostalCode: "40123",
			},
		},
		{
			name: "missing phone and whatsapp",
			settings: sitesettingsentities.SiteSettings{
				CompanyName:   "Toko Sewerp",
				AddressStreet: "Jl. Kenanga 5", AddressPostalCode: "40123",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := buildBiteshipOriginSettings(tc.settings)
			if got.Complete {
				t.Fatalf("expected incomplete origin settings, got %+v", got)
			}
		})
	}
}
