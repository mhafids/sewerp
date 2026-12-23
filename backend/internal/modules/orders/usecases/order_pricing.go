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
func priceOrderForm(orderID uuid.UUID, req model.OrderFormRequest, srgMap map[uuid.UUID]srgentities.Surcharge) ([]entities.OrderItem, int64, int64, int64, error) {
	items := make([]entities.OrderItem, 0, len(req.Items))
	var subtotalItems int64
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
		perItemSurcharge, err := sumSurcharges(itReq.PerItemSurchargeIDs, srgentities.ScopePerItem, srgMap, fmt.Sprintf("item %q", itReq.ProductName))
		if err != nil {
			return nil, 0, 0, 0, err
		}
		sizes := make([]entities.OrderItemSize, 0, len(itReq.Sizes))
		var totalQty int
		var sizesSubtotal int64
		for _, szReq := range itReq.Sizes {
			szID, _ := sharedentities.NewUUIDv7()
			perSizeUnit, err := sumSurcharges(szReq.PerSizeSurchargeIDs, srgentities.ScopePerSize, srgMap, fmt.Sprintf("ukuran %q item %q", szReq.Size, itReq.ProductName))
			if err != nil {
				return nil, 0, 0, 0, err
			}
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
		items = append(items, entities.OrderItem{
			ID:                  itemID,
			OrderID:             orderID,
			PriceListItemID:     plItemID,
			SKU:                 itReq.SKU,
			ProductName:         itReq.ProductName,
			Description:         itReq.Description,
			Mockups:             mockups,
			PerItemSurchargeIDs: itReq.PerItemSurchargeIDs,
			Sizes:               sizes,
			TotalQty:            totalQty,
			Subtotal:            itemSubtotal,
		})
		subtotalItems += itemSubtotal
	}
	perOrderSurcharge, err := sumSurcharges(req.PerOrderSurchargeIDs, srgentities.ScopePerOrder, srgMap, "order")
	if err != nil {
		return nil, 0, 0, 0, err
	}
	grandTotal := subtotalItems + perOrderSurcharge + req.ShippingFee
	return items, subtotalItems, perOrderSurcharge, grandTotal, nil
}

// sumSurcharges menjumlahkan amount surcharge (flat, tanpa pengali qty) dari
// daftar ID sekaligus memvalidasi format UUID, duplikasi, keberadaan, dan scope.
func sumSurcharges(rawIDs []string, wantScope srgentities.SurchargeScope, srgMap map[uuid.UUID]srgentities.Surcharge, location string) (int64, error) {
	seen := make(map[uuid.UUID]struct{}, len(rawIDs))
	var total int64
	for _, raw := range rawIDs {
		id, err := sharedentities.ParseUUIDv7(raw)
		if err != nil {
			return 0, fmt.Errorf("%w: ID biaya tambahan %q tidak valid di %s", sharedentities.ErrValidation, raw, location)
		}
		if _, dup := seen[id]; dup {
			return 0, fmt.Errorf("%w: biaya tambahan %q duplikat di %s", sharedentities.ErrValidation, raw, location)
		}
		seen[id] = struct{}{}
		s, ok := srgMap[id]
		if !ok {
			return 0, fmt.Errorf("%w: biaya tambahan %q tidak ditemukan atau sudah dihapus di %s", sharedentities.ErrValidation, raw, location)
		}
		if s.Scope != wantScope {
			return 0, fmt.Errorf("%w: biaya tambahan %q harus bertipe %q, tetapi bertipe %q di %s", sharedentities.ErrValidation, s.Name, wantScope, s.Scope, location)
		}
		total += s.Amount
	}
	return total, nil
}
