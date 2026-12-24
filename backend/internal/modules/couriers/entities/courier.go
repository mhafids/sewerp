package entities

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

type CourierStatus string

const (
	CourierStatusActive   CourierStatus = "active"
	CourierStatusInactive CourierStatus = "inactive"
)

type CourierType string

const (
	CourierTypeRegular    CourierType = "regular"
	CourierTypeCargo      CourierType = "cargo"
	CourierTypeInstant    CourierType = "instant"
	CourierTypeRail       CourierType = "rail"
	CourierTypeAggregator CourierType = "aggregator"
)

type CourierServiceType string

const (
	ServiceTypeRegular CourierServiceType = "regular"
	ServiceTypeEconomy CourierServiceType = "economy"
	ServiceTypeNextDay CourierServiceType = "next_day"
	ServiceTypeSameDay CourierServiceType = "same_day"
	ServiceTypeInstant CourierServiceType = "instant"
	ServiceTypeCargo   CourierServiceType = "cargo"
	ServiceTypeRail    CourierServiceType = "rail"
)

type DeliveryMethod string

const (
	DeliveryThirdPartyCourier DeliveryMethod = "third_party_courier"
	DeliveryWorkshopDriver    DeliveryMethod = "workshop_driver"
	DeliverySelfPickup        DeliveryMethod = "self_pickup"
)

// ShipmentStatus represents the simplified lifecycle of a shipment.
type ShipmentStatus string

const (
	ShipmentStatusProcessing ShipmentStatus = "processing"
	ShipmentStatusShipped    ShipmentStatus = "shipped"
	ShipmentStatusDelivered  ShipmentStatus = "delivered"
)

var (
	courierCodeRegex       = regexp.MustCompile(`^[A-Z0-9]{2,10}$`)
	serviceCodeRegex       = regexp.MustCompile(`^[A-Z0-9_-]{2,24}$`)
	orderNumberRegex       = regexp.MustCompile(`^(ORD|TR)[0-9A-V]{8,12}$`)
	trackingNumberRegex    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{3,39}$`)
	validShipmentStatusMap = map[ShipmentStatus]struct{}{
		ShipmentStatusProcessing: {},
		ShipmentStatusShipped:    {},
		ShipmentStatusDelivered:  {},
	}
	validServiceTypeMap = map[CourierServiceType]struct{}{
		ServiceTypeRegular: {},
		ServiceTypeEconomy: {},
		ServiceTypeNextDay: {},
		ServiceTypeSameDay: {},
		ServiceTypeInstant: {},
		ServiceTypeCargo:   {},
		ServiceTypeRail:    {},
	}
	validDeliveryMethodMap = map[DeliveryMethod]struct{}{
		DeliveryThirdPartyCourier: {},
		DeliveryWorkshopDriver:    {},
		DeliverySelfPickup:        {},
	}
)

func IsValidShipmentStatus(s string) bool {
	_, ok := validShipmentStatusMap[ShipmentStatus(s)]
	return ok
}

func IsValidServiceType(s string) bool {
	_, ok := validServiceTypeMap[CourierServiceType(s)]
	return ok
}

func IsValidDeliveryMethod(s string) bool {
	_, ok := validDeliveryMethodMap[DeliveryMethod(s)]
	return ok
}

// Courier is the decrypted master courier aggregate (incl. enterprise integration data).
type Courier struct {
	ID                  uuid.UUID
	Code                string
	Name                string
	Type                CourierType
	Status              CourierStatus
	Provider            string
	ExternalCourierCode string
	LogoURL             string
	APIBaseURL          string
	APIKey              string
	APISecret           string
	PICName             string
	ContactEmail        string
	ContactPhone        string
	Services            []CourierService
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// CourierService represents a delivery service tier offered by a courier (e.g. JNE REG, OKE, YES, JTR).
type CourierService struct {
	ID                  uuid.UUID
	CourierID           uuid.UUID
	Code                string
	Name                string
	ServiceType         CourierServiceType
	SLAMinDays          *int16
	SLAMaxDays          *int16
	SLALabel            string
	Status              CourierStatus
	Description         string
	IntegrationProvider string
	ExternalCourierCode string
	ExternalServiceCode string
	ExternalStatus      string
	ExternalVerifiedAt  *time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func (s CourierService) ValidateInvariants() error {
	if s.CourierID == uuid.Nil {
		return fmt.Errorf("%w: kurir wajib dipilih", sharedentities.ErrValidation)
	}
	if !serviceCodeRegex.MatchString(strings.ToUpper(strings.TrimSpace(s.Code))) {
		return fmt.Errorf("%w: kode layanan harus 2-24 karakter huruf besar/angka/garis bawah/strip", sharedentities.ErrValidation)
	}
	if len(strings.TrimSpace(s.Name)) < 2 || len(s.Name) > 120 {
		return fmt.Errorf("%w: nama layanan wajib 2-120 karakter", sharedentities.ErrValidation)
	}
	if !IsValidServiceType(string(s.ServiceType)) {
		return fmt.Errorf("%w: tipe layanan kurir tidak valid", sharedentities.ErrValidation)
	}
	switch s.Status {
	case CourierStatusActive, CourierStatusInactive:
	default:
		return fmt.Errorf("%w: status layanan kurir tidak valid", sharedentities.ErrValidation)
	}
	if s.SLAMinDays != nil && *s.SLAMinDays < 0 {
		return fmt.Errorf("%w: SLA minimal tidak boleh negatif", sharedentities.ErrValidation)
	}
	if s.SLAMaxDays != nil && *s.SLAMaxDays < 0 {
		return fmt.Errorf("%w: SLA maksimal tidak boleh negatif", sharedentities.ErrValidation)
	}
	if s.SLAMinDays != nil && s.SLAMaxDays != nil && *s.SLAMaxDays < *s.SLAMinDays {
		return fmt.Errorf("%w: SLA maksimal tidak boleh lebih kecil dari SLA minimal", sharedentities.ErrValidation)
	}
	if len(s.SLALabel) > 60 {
		return fmt.Errorf("%w: label SLA maksimal 60 karakter", sharedentities.ErrValidation)
	}
	if len(s.Description) > 500 {
		return fmt.Errorf("%w: deskripsi layanan maksimal 500 karakter", sharedentities.ErrValidation)
	}
	return nil
}

func (c Courier) ValidateInvariants() error {
	if !courierCodeRegex.MatchString(strings.TrimSpace(c.Code)) {
		return fmt.Errorf("%w: kode kurir harus 2-10 karakter huruf besar/angka", sharedentities.ErrValidation)
	}
	if len(strings.TrimSpace(c.Name)) < 2 || len(c.Name) > 120 {
		return fmt.Errorf("%w: nama kurir wajib 2-120 karakter", sharedentities.ErrValidation)
	}
	switch c.Type {
	case CourierTypeRegular, CourierTypeCargo, CourierTypeInstant, CourierTypeRail, CourierTypeAggregator:
	default:
		return fmt.Errorf("%w: tipe kurir tidak valid", sharedentities.ErrValidation)
	}
	switch c.Status {
	case CourierStatusActive, CourierStatusInactive:
	default:
		return fmt.Errorf("%w: status kurir tidak valid", sharedentities.ErrValidation)
	}
	if len(c.APIKey) > 500 || len(c.APISecret) > 500 {
		return fmt.Errorf("%w: kredensial API terlalu panjang", sharedentities.ErrValidation)
	}
	if len(c.ContactEmail) > 200 || len(c.ContactPhone) > 20 || len(c.PICName) > 120 {
		return fmt.Errorf("%w: kontak kurir terlalu panjang", sharedentities.ErrValidation)
	}
	return nil
}

// ShipmentReceiptPhoto represents an uploaded receipt proof image (WEBP).
type ShipmentReceiptPhoto struct {
	AssetID   string
	FileName  string
	MimeType  string
	URL       string
	SizeBytes int64
}

func (r ShipmentReceiptPhoto) ValidateInvariants() error {
	if strings.TrimSpace(r.FileName) == "" || len(r.FileName) > 200 {
		return fmt.Errorf("%w: nama file bukti resi wajib 1-200 karakter", sharedentities.ErrValidation)
	}
	if r.MimeType != "image/webp" {
		return fmt.Errorf("%w: foto bukti resi harus berformat WEBP", sharedentities.ErrValidation)
	}
	if strings.TrimSpace(r.URL) == "" || len(r.URL) > 500 {
		return fmt.Errorf("%w: URL foto bukti resi tidak valid", sharedentities.ErrValidation)
	}
	if r.SizeBytes < 0 || r.SizeBytes > 10*1024*1024 {
		return fmt.Errorf("%w: ukuran foto bukti resi maksimal 10 MB", sharedentities.ErrValidation)
	}
	return nil
}

// CourierShipment is the decrypted shipment bound to a courier/service (PII fields decrypted).
type CourierShipment struct {
	ID                  uuid.UUID
	CourierID           *uuid.UUID
	CourierCode         string
	CourierName         string
	CourierProvider     string
	CourierExternalCode string
	TrackingAvailable   bool
	ServiceID           *uuid.UUID
	ServiceCode         string
	ServiceName         string
	ServiceType         CourierServiceType
	DeliveryMethod      DeliveryMethod
	ShippingCost        int64
	OrderNumber         string
	RecipientName       string
	RecipientAddress    string
	RecipientPhone      string
	Destination         string
	TrackingNumber      string
	ReceiptPhotos       []ShipmentReceiptPhoto
	Notes               string
	CurrentStatus       ShipmentStatus
	CurrentStatusAt     time.Time
	ShippedAt           time.Time
	Packages            []CourierShipmentPackage
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// CourierShipmentPackage represents a physical package / koli inside a shipment.
type CourierShipmentPackage struct {
	ID                uuid.UUID
	ShipmentID        uuid.UUID
	PackageNumber     int
	PackageCode       string
	SubTrackingNumber string
	ContentsSummary   string
	Quantity          int
	WeightGrams       int
	DimensionsCm      string
	CurrentStatus     ShipmentStatus
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (p CourierShipmentPackage) ValidateInvariants() error {
	if p.PackageNumber < 1 {
		return fmt.Errorf("%w: nomor paket minimal 1", sharedentities.ErrValidation)
	}
	if len(p.PackageCode) > 32 {
		return fmt.Errorf("%w: kode paket maksimal 32 karakter", sharedentities.ErrValidation)
	}
	if strings.TrimSpace(p.ContentsSummary) == "" || len(p.ContentsSummary) > 300 {
		return fmt.Errorf("%w: ringkasan isi paket wajib 1-300 karakter", sharedentities.ErrValidation)
	}
	if p.Quantity < 1 {
		return fmt.Errorf("%w: kuantitas paket minimal 1", sharedentities.ErrValidation)
	}
	if p.WeightGrams < 0 {
		return fmt.Errorf("%w: berat paket tidak boleh negatif", sharedentities.ErrValidation)
	}
	if len(p.DimensionsCm) > 40 {
		return fmt.Errorf("%w: dimensi paket maksimal 40 karakter", sharedentities.ErrValidation)
	}
	if !IsValidShipmentStatus(string(p.CurrentStatus)) {
		return fmt.Errorf("%w: status paket tidak valid", sharedentities.ErrValidation)
	}
	return nil
}

func (s CourierShipment) ValidateInvariants() (CourierShipment, error) {
	if s.DeliveryMethod == "" {
		s.DeliveryMethod = DeliveryThirdPartyCourier
	}
	if !IsValidDeliveryMethod(string(s.DeliveryMethod)) {
		return CourierShipment{}, fmt.Errorf("%w: metode pengiriman tidak valid", sharedentities.ErrValidation)
	}
	if s.DeliveryMethod == DeliveryThirdPartyCourier {
		if s.CourierID == nil || *s.CourierID == uuid.Nil {
			return CourierShipment{}, fmt.Errorf("%w: kurir wajib dipilih", sharedentities.ErrValidation)
		}
		if !trackingNumberRegex.MatchString(strings.TrimSpace(s.TrackingNumber)) {
			return CourierShipment{}, fmt.Errorf("%w: nomor resi harus 4-40 karakter alfanumerik", sharedentities.ErrValidation)
		}
		if len(s.ReceiptPhotos) < 1 {
			return CourierShipment{}, fmt.Errorf("%w: minimal 1 foto bukti resi wajib diunggah untuk ekspedisi logistik", sharedentities.ErrValidation)
		}
	}
	if len(s.ReceiptPhotos) > 5 {
		return CourierShipment{}, fmt.Errorf("%w: maksimal 5 foto bukti resi per pengiriman", sharedentities.ErrValidation)
	}
	for i := range s.ReceiptPhotos {
		if err := s.ReceiptPhotos[i].ValidateInvariants(); err != nil {
			return CourierShipment{}, err
		}
	}
	if s.ShippingCost < 0 {
		return CourierShipment{}, fmt.Errorf("%w: ongkos kirim tidak boleh negatif", sharedentities.ErrValidation)
	}
	if !orderNumberRegex.MatchString(strings.TrimSpace(s.OrderNumber)) {
		return CourierShipment{}, fmt.Errorf("%w: nomor order harus format TR/ORD + Base32", sharedentities.ErrValidation)
	}
	if strings.TrimSpace(s.RecipientName) == "" || len(s.RecipientName) > 200 {
		return CourierShipment{}, fmt.Errorf("%w: nama penerima wajib 1-200 karakter", sharedentities.ErrValidation)
	}
	if strings.TrimSpace(s.Destination) == "" || len(s.Destination) > 200 {
		return CourierShipment{}, fmt.Errorf("%w: tujuan pengiriman wajib 1-200 karakter", sharedentities.ErrValidation)
	}
	if !IsValidShipmentStatus(string(s.CurrentStatus)) {
		return CourierShipment{}, fmt.Errorf("%w: status pengiriman tidak valid", sharedentities.ErrValidation)
	}
	for i := range s.Packages {
		if err := s.Packages[i].ValidateInvariants(); err != nil {
			return CourierShipment{}, err
		}
	}
	return s, nil
}

type ShipmentTrackingLog struct {
	ID            uuid.UUID
	ShipmentID    uuid.UUID
	Source        string
	Status        string
	Note          string
	Location      string
	OccurredAt    time.Time
	EventKeyBlind string
	CreatedAt     time.Time
}

type ShipmentTrackingLogRecord struct {
	ID            uuid.UUID
	ShipmentID    uuid.UUID
	Source        string
	Status        string
	NoteEnc       string
	LocationEnc   string
	OccurredAt    time.Time
	EventKeyBlind string
	EncryptedDEK  string
	KEKVersion    int16
	CreatedAt     time.Time
}
