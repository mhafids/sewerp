package usecases

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/model"
	srgentities "github.com/hikuga/sewerp/backend/internal/modules/surcharges/entities"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

func newTestSurcharge(t *testing.T, srgMap map[uuid.UUID]srgentities.Surcharge, name string, scope srgentities.SurchargeScope, amount int64) string {
	t.Helper()
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		t.Fatalf("NewUUIDv7: %v", err)
	}
	srgMap[id] = srgentities.Surcharge{ID: id, Name: name, Scope: scope, Amount: amount}
	return id.String()
}

func newTestSizeRow(qty int, unitPrice int64, perSizeIDs ...string) model.OrderSizeRowInput {
	return model.OrderSizeRowInput{
		Size:                "L",
		Qty:                 qty,
		UnitPrice:           unitPrice,
		PerSizeSurchargeIDs: perSizeIDs,
	}
}

// Skenario mengikuti docs/requirements/011-api-testing-plan-task-and-qa-matrix.md UT-ORD-05:
// 10 pcs x (Rp 50.000 dasar + Rp 5.000 surcharge ukuran) = Rp 550.000.
// Surcharge per item flat sekali, surcharge per order flat sekali.
func TestPriceOrderForm_SurchargeMethod(t *testing.T) {
	srgMap := make(map[uuid.UUID]srgentities.Surcharge)
	perSizeID := newTestSurcharge(t, srgMap, "Ukuran XXL", srgentities.ScopePerSize, 5000)
	perItemID := newTestSurcharge(t, srgMap, "Desain Custom", srgentities.ScopePerItem, 2500)
	perOrderID := newTestSurcharge(t, srgMap, "Gift Wrap", srgentities.ScopePerOrder, 7000)

	req := model.OrderFormRequest{
		CustomerID:           mustUUIDv7(t).String(),
		Name:                 "Order Seragam",
		ShippingFee:          20000,
		PerOrderSurchargeIDs: []string{perOrderID},
		Items: []model.OrderDetailItemInput{
			{
				ProductName:         "Kaos Tim",
				Description:         "Kaos lengan pendek",
				PerItemSurchargeIDs: []string{perItemID},
				Sizes: []model.OrderSizeRowInput{
					newTestSizeRow(10, 50000, perSizeID),
				},
			},
		},
	}

	items, subtotal, totalPerOrder, grandTotal, _, err := priceOrderForm(mustUUIDv7(t), req, srgMap, nil)
	if err != nil {
		t.Fatalf("priceOrderForm: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("jumlah item = %d, ingin 1", len(items))
	}
	// Surcharge per size dikalikan per qty: (50.000 + 5.000) x 10 = 550.000.
	if got := items[0].Sizes[0].Subtotal; got != 550000 {
		t.Errorf("subtotal size = %d, ingin 550000", got)
	}
	// Surcharge per item flat sekali: 550.000 + 2.500 = 552.500 (bukan x10).
	if got := items[0].Subtotal; got != 552500 {
		t.Errorf("subtotal item = %d, ingin 552500", got)
	}
	if subtotal != 552500 {
		t.Errorf("subtotal items = %d, ingin 552500", subtotal)
	}
	// Surcharge per order flat sekali.
	if totalPerOrder != 7000 {
		t.Errorf("total per order surcharge = %d, ingin 7000", totalPerOrder)
	}
	// Grand total: 552.500 + 7.000 + 20.000 ongkir = 579.500.
	if grandTotal != 579500 {
		t.Errorf("grand total = %d, ingin 579500", grandTotal)
	}
}

func TestPriceOrderForm_PerSizeAcrossSizeRows(t *testing.T) {
	srgMap := make(map[uuid.UUID]srgentities.Surcharge)
	xxlID := newTestSurcharge(t, srgMap, "Ukuran XXL", srgentities.ScopePerSize, 10000)
	bigID := newTestSurcharge(t, srgMap, "Big Size", srgentities.ScopePerSize, 20000)

	req := model.OrderFormRequest{
		CustomerID:  mustUUIDv7(t).String(),
		Name:        "Order Multi Ukuran",
		Description: "Desc",
		Items: []model.OrderDetailItemInput{
			{
				ProductName: "Kaos",
				Description: "Desc",
				Sizes: []model.OrderSizeRowInput{
					newTestSizeRow(2, 40000, xxlID), // (40.000 + 10.000) x 2 = 100.000
					newTestSizeRow(3, 50000, bigID), // (50.000 + 20.000) x 3 = 210.000
					newTestSizeRow(5, 40000),        // 40.000 x 5 = 200.000
				},
			},
		},
	}

	items, subtotal, totalPerOrder, grandTotal, _, err := priceOrderForm(mustUUIDv7(t), req, srgMap, nil)
	if err != nil {
		t.Fatalf("priceOrderForm: %v", err)
	}
	if got := items[0].Subtotal; got != 510000 {
		t.Errorf("subtotal item = %d, ingin 510000", got)
	}
	if subtotal != 510000 {
		t.Errorf("subtotal items = %d, ingin 510000", subtotal)
	}
	if totalPerOrder != 0 {
		t.Errorf("total per order surcharge = %d, ingin 0", totalPerOrder)
	}
	if grandTotal != 510000 {
		t.Errorf("grand total = %d, ingin 510000", grandTotal)
	}
}

func TestPriceOrderForm_RejectsScopeMismatch(t *testing.T) {
	srgMap := make(map[uuid.UUID]srgentities.Surcharge)
	perOrderID := newTestSurcharge(t, srgMap, "Gift Wrap", srgentities.ScopePerOrder, 7000)

	req := model.OrderFormRequest{
		CustomerID:  mustUUIDv7(t).String(),
		Name:        "Order Scope Salah",
		Description: "Desc",
		Items: []model.OrderDetailItemInput{
			{
				ProductName: "Kaos",
				Description: "Desc",
				Sizes: []model.OrderSizeRowInput{
					newTestSizeRow(1, 10000, perOrderID), // surcharge per_order dipakai di size row
				},
			},
		},
	}

	_, _, _, _, _, err := priceOrderForm(mustUUIDv7(t), req, srgMap, nil)
	if err == nil {
		t.Fatal("ingin error karena scope tidak cocok")
	}
	if !strings.Contains(err.Error(), "harus bertipe") {
		t.Errorf("pesan error tidak menyebut scope: %v", err)
	}
}

func TestPriceOrderForm_RejectsUnknownSurcharge(t *testing.T) {
	srgMap := make(map[uuid.UUID]srgentities.Surcharge)
	ghostID := mustUUIDv7(t).String() // tidak ada di srgMap

	req := model.OrderFormRequest{
		CustomerID:           mustUUIDv7(t).String(),
		Name:                 "Order Surcharge Hilang",
		Description:          "Desc",
		PerOrderSurchargeIDs: []string{ghostID},
		Items: []model.OrderDetailItemInput{
			{
				ProductName: "Kaos",
				Description: "Desc",
				Sizes: []model.OrderSizeRowInput{
					newTestSizeRow(1, 10000),
				},
			},
		},
	}

	_, _, _, _, _, err := priceOrderForm(mustUUIDv7(t), req, srgMap, nil)
	if err == nil {
		t.Fatal("ingin error karena surcharge tidak ditemukan")
	}
	if !strings.Contains(err.Error(), "tidak ditemukan") {
		t.Errorf("pesan error tidak menyebut surcharge hilang: %v", err)
	}
}

func TestPriceOrderForm_RejectsDuplicateSurcharge(t *testing.T) {
	srgMap := make(map[uuid.UUID]srgentities.Surcharge)
	perItemID := newTestSurcharge(t, srgMap, "Desain Custom", srgentities.ScopePerItem, 2500)

	req := model.OrderFormRequest{
		CustomerID:  mustUUIDv7(t).String(),
		Name:        "Order Duplikat",
		Description: "Desc",
		Items: []model.OrderDetailItemInput{
			{
				ProductName:         "Kaos",
				Description:         "Desc",
				PerItemSurchargeIDs: []string{perItemID, perItemID},
				Sizes: []model.OrderSizeRowInput{
					newTestSizeRow(1, 10000),
				},
			},
		},
	}

	_, _, _, _, _, err := priceOrderForm(mustUUIDv7(t), req, srgMap, nil)
	if err == nil {
		t.Fatal("ingin error karena surcharge duplikat")
	}
	if !strings.Contains(err.Error(), "duplikat") {
		t.Errorf("pesan error tidak menyebut duplikat: %v", err)
	}
}

func mustUUIDv7(t *testing.T) uuid.UUID {
	t.Helper()
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		t.Fatalf("NewUUIDv7: %v", err)
	}
	return id
}

func durationPtr(v int) *int { return &v }

func newTestSurchargeWithDuration(t *testing.T, srgMap map[uuid.UUID]srgentities.Surcharge, name string, scope srgentities.SurchargeScope, amount int64, durationDays *int) string {
	t.Helper()
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		t.Fatalf("NewUUIDv7: %v", err)
	}
	srgMap[id] = srgentities.Surcharge{ID: id, Name: name, Scope: scope, Amount: amount, DurationDays: durationDays}
	return id.String()
}

// Durasi dasar item diambil dari price list item bila form tidak override,
// sedangkan surcharge menambah waktu sekali per surcharge terpilih (bukan x qty).
func TestPriceOrderForm_DurationDays(t *testing.T) {
	srgMap := make(map[uuid.UUID]srgentities.Surcharge)
	perSizeID := newTestSurchargeWithDuration(t, srgMap, "Ukuran XXL", srgentities.ScopePerSize, 5000, durationPtr(2))
	perItemID := newTestSurchargeWithDuration(t, srgMap, "Bordir", srgentities.ScopePerItem, 2500, durationPtr(1))
	perOrderID := newTestSurchargeWithDuration(t, srgMap, "Gift Wrap", srgentities.ScopePerOrder, 7000, durationPtr(3))

	priceListItemID := mustUUIDv7(t)
	durations := map[uuid.UUID]int{priceListItemID: 4}

	req := model.OrderFormRequest{
		CustomerID:           mustUUIDv7(t).String(),
		Name:                 "Order Durasi",
		ShippingFee:          0,
		PerOrderSurchargeIDs: []string{perOrderID},
		Items: []model.OrderDetailItemInput{
			{
				PriceListItemID:     priceListItemID.String(),
				ProductName:         "Kaos Durasi",
				Description:         "Kaos uji durasi",
				PerItemSurchargeIDs: []string{perItemID},
				Sizes: []model.OrderSizeRowInput{
					// Qty 10 tidak mengalikan durasi per_size: tetap +2 hari.
					newTestSizeRow(10, 50000, perSizeID),
					// Surcharge per_size sama di baris ukuran lain dihitung sekali lagi
					// karena merupakan pilihan terpisah pada baris ukuran tersebut.
					newTestSizeRow(2, 40000),
				},
			},
		},
	}

	items, _, _, _, estimatedDays, err := priceOrderForm(mustUUIDv7(t), req, srgMap, durations)
	if err != nil {
		t.Fatalf("priceOrderForm: %v", err)
	}
	// Base 4 + per_item 1 + per_size 2 = 7 (qty 10 tidak mengali).
	if got := items[0].BaseDays; got != 4 {
		t.Errorf("base_days = %d, ingin 4", got)
	}
	if got := items[0].SurchargeDays; got != 3 {
		t.Errorf("surcharge_days = %d, ingin 3", got)
	}
	if got := items[0].EstimatedDays; got != 7 {
		t.Errorf("estimated_days item = %d, ingin 7", got)
	}
	// Total order = 7 + per_order 3 = 10.
	if estimatedDays != 10 {
		t.Errorf("estimated_days order = %d, ingin 10", estimatedDays)
	}

	// Override durasi item dari form menggantikan default price list.
	req.Items[0].DurationDays = durationPtr(9)
	items, _, _, _, estimatedDays, err = priceOrderForm(mustUUIDv7(t), req, srgMap, durations)
	if err != nil {
		t.Fatalf("priceOrderForm override: %v", err)
	}
	if items[0].BaseDays != 9 || items[0].EstimatedDays != 12 {
		t.Errorf("override: base=%d total=%d, ingin 9/12", items[0].BaseDays, items[0].EstimatedDays)
	}
	if estimatedDays != 15 {
		t.Errorf("estimated order override = %d, ingin 15", estimatedDays)
	}

	// Tanpa durasi di surcharge / price list -> 0 hari, bukan null.
	emptyMap := make(map[uuid.UUID]srgentities.Surcharge)
	reqNoDur := model.OrderFormRequest{
		CustomerID: mustUUIDv7(t).String(),
		Name:       "Order Tanpa Durasi",
		Items: []model.OrderDetailItemInput{{
			ProductName: "Kaos",
			Description: "Desc",
			Sizes:       []model.OrderSizeRowInput{newTestSizeRow(1, 10000)},
		}},
	}
	items, _, _, _, estimatedDays, err = priceOrderForm(mustUUIDv7(t), reqNoDur, emptyMap, nil)
	if err != nil {
		t.Fatalf("priceOrderForm tanpa durasi: %v", err)
	}
	if estimatedDays != 0 || items[0].EstimatedDays != 0 {
		t.Errorf("tanpa durasi: order=%d item=%d, ingin 0/0", estimatedDays, items[0].EstimatedDays)
	}
}
