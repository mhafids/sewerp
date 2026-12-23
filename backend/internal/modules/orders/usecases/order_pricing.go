package usecases

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/model"
	srgentities "github.com/hikuga/sewerp/backend/internal/modules/surcharges/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

// priceOrderForm membangun item order sekaligus menghitung harganya dari form
// request dengan metode surcharge:
//   - per_size : amount dikalikan qty baris ukuran (dihitung per potong)
//   - per_item : amount dijumlahkan flat sekali per baris item
//   - per_order: amount dijumlahkan flat sekali per order
//
// srgMap harus berisi seluruh surcharge yang dirujuk request (sudah didekripsi).
// Fungsi ini murni (tanpa akses DB) agar kalkulasi mudah di-unit-test.
func priceOrderForm(orderID uuid.UUID, req model.OrderFormRequest, srgMap map[uuid.UUID]srgentities.Surcharge, priceListDurations map[uuid.UUID]int) ([]entities.OrderItem, int64, int64, int64, int, error) {
	items := make([]entities.OrderItem, 0, len(req.Items))
	var subtotalItems int64
	var estimatedDays int
	for _, itReq := range req.Items {
		itemID, _ := sharedentities.NewUUIDv7()
		var plItemID *uuid.UUID
		if itReq.PriceListItemID != "" {
			pid, _ := sharedentities.ParseUUIDv7(itReq.PriceListItemID)
			plItemID = &pid
		}
		mockups := make([]entities.OrderMockup, 0, len(itReq.Mockups))
		for _, m := range itReq.Mockups {
			mockups = append(mockups, entities.OrderMockup{
				AssetID:   m.AssetID,
				FileName:  m.FileName,
				MimeType:  m.MimeType,
				URL:       m.URL,
				SizeBytes: *m.SizeBytes,
			})
		}
		perItemSurcharge, perItemDays, err := sumSurcharges(itReq.PerItemSurchargeIDs, srgentities.ScopePerItem, srgMap, fmt.Sprintf("item %q", itReq.ProductName))
		if err != nil {
			return nil, 0, 0, 0, 0, err
		}
		sizes := make([]entities.OrderItemSize, 0, len(itReq.Sizes))
		var totalQty int
		var sizesSubtotal int64
		var perSizeDays int
		for _, szReq := range itReq.Sizes {
			szID, _ := sharedentities.NewUUIDv7()
			perSizeUnit, szDays, err := sumSurcharges(szReq.PerSizeSurchargeIDs, srgentities.ScopePerSize, srgMap, fmt.Sprintf("ukuran %q item %q", szReq.Size, itReq.ProductName))
			if err != nil {
				return nil, 0, 0, 0, 0, err
			}
			// Waktu tambahan per_size dihitung sekali per surcharge terpilih,
			// tidak dikalikan qty potongan.
			perSizeDays += szDays
			// Surcharge per size dihitung per potong: (harga satuan + surcharge) x qty.
			sub := (szReq.UnitPrice + perSizeUnit) * int64(szReq.Qty)
			sizes = append(sizes, entities.OrderItemSize{
				ID:                  szID,
				OrderItemID:         itemID,
				Size:                szReq.Size,
				Qty:                 szReq.Qty,
				UnitPrice:           szReq.UnitPrice,
				PerSizeSurchargeIDs: szReq.PerSizeSurchargeIDs,
				Subtotal:            sub,
			})
			totalQty += szReq.Qty
			sizesSubtotal += sub
		}
		itemSubtotal := sizesSubtotal + perItemSurcharge
		baseDays := 0
		if itReq.DurationDays != nil {
			baseDays = *itReq.DurationDays
		} else if plItemID != nil && priceListDurations != nil {
			baseDays = priceListDurations[*plItemID]
		}
		surchargeDays := perItemDays + perSizeDays
		itemDays := baseDays + surchargeDays
		items = append(items, entities.OrderItem{
			ID:                  itemID,
			OrderID:             orderID,
			PriceListItemID:     plItemID,
			SKU:                 itReq.SKU,
			ProductName:         itReq.ProductName,
			Description:         itReq.Description,
			Mockups:             mockups,
			PerItemSurchargeIDs: itReq.PerItemSurchargeIDs,
			BaseDays:            baseDays,
			SurchargeDays:       surchargeDays,
			EstimatedDays:       itemDays,
			Sizes:               sizes,
			TotalQty:            totalQty,
			Subtotal:            itemSubtotal,
		})
		subtotalItems += itemSubtotal
		estimatedDays += itemDays
	}
	perOrderSurcharge, perOrderDays, err := sumSurcharges(req.PerOrderSurchargeIDs, srgentities.ScopePerOrder, srgMap, "order")
	if err != nil {
		return nil, 0, 0, 0, 0, err
	}
	estimatedDays += perOrderDays
	grandTotal := subtotalItems + perOrderSurcharge + req.ShippingFee
	return items, subtotalItems, perOrderSurcharge, grandTotal, estimatedDays, nil
}

// sumSurcharges menjumlahkan amount surcharge (flat, tanpa pengali qty) dari
// daftar ID sekaligus memvalidasi format UUID, duplikasi, keberadaan, dan scope.
func sumSurcharges(rawIDs []string, wantScope srgentities.SurchargeScope, srgMap map[uuid.UUID]srgentities.Surcharge, location string) (int64, int, error) {
	seen := make(map[uuid.UUID]struct{}, len(rawIDs))
	var total int64
	var days int
	for _, raw := range rawIDs {
		id, err := sharedentities.ParseUUIDv7(raw)
		if err != nil {
			return 0, 0, fmt.Errorf("%w: ID biaya tambahan %q tidak valid di %s", sharedentities.ErrValidation, raw, location)
		}
		if _, dup := seen[id]; dup {
			return 0, 0, fmt.Errorf("%w: biaya tambahan %q duplikat di %s", sharedentities.ErrValidation, raw, location)
		}
		seen[id] = struct{}{}
		s, ok := srgMap[id]
		if !ok {
			return 0, 0, fmt.Errorf("%w: biaya tambahan %q tidak ditemukan atau sudah dihapus di %s", sharedentities.ErrValidation, raw, location)
		}
		if s.Scope != wantScope {
			return 0, 0, fmt.Errorf("%w: biaya tambahan %q harus bertipe %q, tetapi bertipe %q di %s", sharedentities.ErrValidation, s.Name, wantScope, s.Scope, location)
		}
		total += s.Amount
		if s.DurationDays != nil && *s.DurationDays > 0 {
			days += *s.DurationDays
		}
	}
	return total, days, nil
}
