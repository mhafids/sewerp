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

var courierSeedCodes = []string{"JNE", "JNT", "SCP", "ANA", "NIN", "KLG", "GRB", "GOS"}

type shipmentSeed struct {
	CourierCode  string
	ServiceCode  string
	OrderNumber  string
	Recipient    string
	Destination  string
	Tracking     string
	ShippingCost int64
	Status       curentities.ShipmentStatus
	ShippedAt    string
	StatusAt     string
	Packages     []curentities.CourierShipmentPackage
}

// shipmentSeedData mirrors INITIAL_COURIER_SHIPMENTS in the frontend constants.
var shipmentSeedData = []shipmentSeed{
	{
		CourierCode: "JNE", ServiceCode: "JTR", OrderNumber: "ORDIDLMT32II",
		Recipient: "Toko Kaos Kita — Bandung", Destination: "Bandung", Tracking: "JNE2606123456",
		ShippingCost: 145000, Status: curentities.ShipmentStatusShipped,
		ShippedAt: "2026-12-03T16:00:00+07:00", StatusAt: "2026-12-05T10:15:00+07:00",
		Packages: []curentities.CourierShipmentPackage{
			{PackageNumber: 1, PackageCode: "KOLI-1", ContentsSummary: "Kaos Combed 30s Hitam (S-L) — 60 pcs", Quantity: 60, WeightGrams: 12000, DimensionsCm: "50x40x35"},
			{PackageNumber: 2, PackageCode: "KOLI-2", ContentsSummary: "Kaos Combed 30s Putih (XL-2XL) — 40 pcs", Quantity: 40, WeightGrams: 8500, DimensionsCm: "45x35x30"},
		},
	},
	{
		CourierCode: "JNE", ServiceCode: "YES", OrderNumber: "ORDIDLMS6635",
		Recipient: "CV Maju Apparel — Surabaya", Destination: "Surabaya", Tracking: "JNE2606123999",
		ShippingCost: 85000, Status: curentities.ShipmentStatusShipped,
		ShippedAt: "2026-12-02T13:30:00+07:00", StatusAt: "2026-12-06T08:40:00+07:00",
		Packages: []curentities.CourierShipmentPackage{
			{PackageNumber: 1, PackageCode: "KOLI-1", ContentsSummary: "Sampel Jaket Varsity Bordir — 5 pcs", Quantity: 5, WeightGrams: 3200, DimensionsCm: "35x30x20"},
		},
	},
	{
		CourierCode: "JNE", ServiceCode: "REG", OrderNumber: "ORDIDLN07V0F",
		Recipient: "Ibu Sari — Yogyakarta", Destination: "Yogyakarta", Tracking: "JNE2606130001",
		ShippingCost: 42000, Status: curentities.ShipmentStatusProcessing,
		ShippedAt: "2026-12-06T07:00:00+07:00", StatusAt: "2026-12-06T07:00:00+07:00",
		Packages: []curentities.CourierShipmentPackage{
			{PackageNumber: 1, PackageCode: "KOLI-1", ContentsSummary: "Seragam Polo Lacoste Navy — 20 pcs", Quantity: 20, WeightGrams: 4800, DimensionsCm: "40x30x25"},
		},
	},
	{
		CourierCode: "SCP", ServiceCode: "GOKIL", OrderNumber: "ORDIDLMRJDT4",
		Recipient: "Gudang Retail Nusantara — Medan", Destination: "Medan", Tracking: "SCP88123400551",
		ShippingCost: 310000, Status: curentities.ShipmentStatusShipped,
		ShippedAt: "2026-12-01T09:00:00+07:00", StatusAt: "2026-12-05T21:10:00+07:00",
		Packages: []curentities.CourierShipmentPackage{
			{PackageNumber: 1, PackageCode: "KOLI-1", ContentsSummary: "Hoodie Fleece 280gsm (Batch A) — 50 pcs", Quantity: 50, WeightGrams: 24000, DimensionsCm: "60x50x45"},
			{PackageNumber: 2, PackageCode: "KOLI-2", ContentsSummary: "Hoodie Fleece 280gsm (Batch B) — 50 pcs", Quantity: 50, WeightGrams: 24000, DimensionsCm: "60x50x45"},
		},
	},
	{
		CourierCode: "KLG", ServiceCode: "RAIL", OrderNumber: "ORDIDLMUM3FJ",
		Recipient: "PT Logistik Kereta Sejahtera — Semarang", Destination: "Semarang", Tracking: "KLG2026120007",
		ShippingCost: 220000, Status: curentities.ShipmentStatusShipped,
		ShippedAt: "2026-12-04T17:20:00+07:00", StatusAt: "2026-12-06T05:45:00+07:00",
		Packages: []curentities.CourierShipmentPackage{
			{PackageNumber: 1, PackageCode: "KOLI-1", ContentsSummary: "Kemeja Kerja Drill — 120 pcs", Quantity: 120, WeightGrams: 32000, DimensionsCm: "70x50x50"},
		},
	},
	{
		CourierCode: "GRB", ServiceCode: "INSTANT", OrderNumber: "ORDIDLMVO1I5",
		Recipient: "Butik Larissa — Jakarta Selatan", Destination: "Jakarta Selatan", Tracking: "GRB-INST-90211",
		ShippingCost: 35000, Status: curentities.ShipmentStatusDelivered,
		ShippedAt: "2026-12-05T11:30:00+07:00", StatusAt: "2026-12-05T15:05:00+07:00",
		Packages: []curentities.CourierShipmentPackage{
			{PackageNumber: 1, PackageCode: "KOLI-1", ContentsSummary: "Tote Bag Kanvas Sablon — 30 pcs", Quantity: 30, WeightGrams: 4500, DimensionsCm: "40x35x20"},
		},
	},
}

func SeedCourierShipments(ctx context.Context, db *bun.DB, uc curuc.CourierUsecase) error {
	const targetTotalShipments = 150

	var existing int
	if err := db.NewSelect().TableExpr("fulfillment.courier_shipments").ColumnExpr("COUNT(*)").Scan(ctx, &existing); err == nil && existing >= targetTotalShipments {
		return nil
	}

	if existing == 0 {
		courierIDs, err := loadCourierIDsByCode(ctx, db)
		if err != nil {
			return err
		}
		for i := range shipmentSeedData {
			s := shipmentSeedData[i]
			courierID, ok := courierIDs[s.CourierCode]
			if !ok {
				return fmt.Errorf("seed shipment %d: courier code %s not found", i, s.CourierCode)
			}
			shippedAt, err := time.Parse(time.RFC3339, s.ShippedAt)
			if err != nil {
				return fmt.Errorf("parse shipment shipped_at %d: %w", i, err)
			}
			statusAt, err := time.Parse(time.RFC3339, s.StatusAt)
			if err != nil {
				return fmt.Errorf("parse shipment status_at %d: %w", i, err)
			}
			var serviceID *uuid.UUID
			if s.ServiceCode != "" {
				services, err := uc.ListServices(ctx, courierID)
				if err == nil {
					for _, srv := range services {
						if srv.Code == s.ServiceCode {
							idCopy := srv.ID
							serviceID = &idCopy
							break
						}
					}
				}
			}
			pkgs := make([]curentities.CourierShipmentPackage, len(s.Packages))
			copy(pkgs, s.Packages)
			for idx := range pkgs {
				pkgs[idx].CurrentStatus = s.Status
			}
			ship := curentities.CourierShipment{
				CourierID:      &courierID,
				ServiceID:      serviceID,
				DeliveryMethod: curentities.DeliveryThirdPartyCourier,
				ShippingCost:   s.ShippingCost,
				OrderNumber:    s.OrderNumber,
				RecipientName:  s.Recipient,
				Destination:    s.Destination,
				TrackingNumber: s.Tracking,
				ReceiptPhotos: []curentities.ShipmentReceiptPhoto{{
					FileName:  fmt.Sprintf("resi-%s.webp", s.Tracking),
					MimeType:  "image/webp",
					URL:       fmt.Sprintf("/api/v1/supporting/assets/seed-%s/view", s.Tracking),
					SizeBytes: 24576,
				}},
				CurrentStatus:   s.Status,
				CurrentStatusAt: statusAt,
				ShippedAt:       shippedAt,
				Packages:        pkgs,
			}
			_, err = uc.CreateShipment(ctx, ship)
			if err != nil {
				return fmt.Errorf("seed shipment %s: %w", s.Tracking, err)
			}
		}
		existing = len(shipmentSeedData)
	}

	// Top up deterministically until targetTotalShipments (150) rows exist.
	type extraCourier struct {
		code   string
		prefix string
		status curentities.ShipmentStatus
	}
	courierPool := []extraCourier{
		{code: "JNT", prefix: "JNT", status: curentities.ShipmentStatusShipped},
		{code: "SCP", prefix: "SCP", status: curentities.ShipmentStatusShipped},
		{code: "ANA", prefix: "ANA", status: curentities.ShipmentStatusProcessing},
		{code: "KLG", prefix: "KLG", status: curentities.ShipmentStatusShipped},
		{code: "JNE", prefix: "JNE", status: curentities.ShipmentStatusDelivered},
		{code: "GRB", prefix: "GRB", status: curentities.ShipmentStatusDelivered},
	}
	recipients := []string{
		"Toko Busana Mandiri", "CV Karya Apparel", "Distro Bandung Barat", "Butik Anggun",
		"PT Sandang Nusantara", "Konveksi Jaya Abadi", "Gerai Kaos Nusantara", "Outlet Fashion Kita",
		"Koperasi Pegawai Sejahtera", "Komunitas Lari Merdeka",
	}
	cities := []string{
		"Bandung", "Jakarta Selatan", "Surabaya", "Yogyakarta", "Semarang",
		"Medan", "Makassar", "Denpasar", "Malang", "Bekasi",
	}
	wib := time.FixedZone("WIB", 7*3600)
	baseTime := time.Date(2026, 11, 1, 9, 0, 0, 0, wib)
	courierIDs, err := loadCourierIDsByCode(ctx, db)
	if err != nil {
		return err
	}

	for idx := existing; idx < targetTotalShipments; idx++ {
		c := courierPool[idx%len(courierPool)]
		courierID, ok := courierIDs[c.code]
		if !ok {
			continue
		}
		shippedAt := baseTime.Add(time.Duration(idx*5) * time.Hour)
		statusAt := shippedAt.Add(4 * time.Hour)
		city := cities[idx%len(cities)]
		recipient := fmt.Sprintf("%s #%03d — %s", recipients[idx%len(recipients)], idx+1, city)
		orderNo := fmt.Sprintf("ORDSEED%05d", idx+1)
		trackingNo := fmt.Sprintf("%s2612%06d", c.prefix, idx+1)

		ship := curentities.CourierShipment{
			CourierID:      &courierID,
			DeliveryMethod: curentities.DeliveryThirdPartyCourier,
			ShippingCost:   int64(25000 + (idx%8)*15000),
			OrderNumber:    orderNo,
			RecipientName:  recipient,
			Destination:    city,
			TrackingNumber: trackingNo,
			ReceiptPhotos: []curentities.ShipmentReceiptPhoto{{
				FileName:  fmt.Sprintf("resi-%s.webp", trackingNo),
				MimeType:  "image/webp",
				URL:       fmt.Sprintf("/api/v1/supporting/assets/seed-%s/view", trackingNo),
				SizeBytes: 24576,
			}},
			CurrentStatus:   c.status,
			CurrentStatusAt: statusAt,
			ShippedAt:       shippedAt,
			Packages: []curentities.CourierShipmentPackage{
				{
					PackageNumber:   1,
					PackageCode:     "KOLI-1",
					ContentsSummary: fmt.Sprintf("Paket Pesanan #%s — %d pcs", orderNo, 10+(idx%5)*10),
					Quantity:        10 + (idx%5)*10,
					WeightGrams:     2000 + (idx%6)*1500,
					DimensionsCm:    "40x30x25",
					CurrentStatus:   c.status,
				},
			},
		}
		if _, err := uc.CreateShipment(ctx, ship); err != nil {
			return fmt.Errorf("seed extra shipment %s: %w", trackingNo, err)
		}
	}

	return nil
}
