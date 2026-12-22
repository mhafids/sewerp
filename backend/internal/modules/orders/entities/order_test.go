package entities_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/entities"
)

func TestGenerateTrOrderCode(t *testing.T) {
	code := entities.GenerateTrOrderCode(time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC), 3)
	if !strings.HasPrefix(code, "TR") {
		t.Fatalf("expected TR prefix, got %s", code)
	}
	if len(code) < 6 {
		t.Fatalf("expected encoded code length >= 6, got %s", code)
	}
}

func TestVerifyOrderBlocks_GenesisNilUUIDAndTamperDetection(t *testing.T) {
	orderID := uuid.New()
	now := time.Now().UTC()
	b0ID := uuid.New()
	b0 := entities.OrderBlock{
		ID:          b0ID,
		OrderID:     orderID,
		BlockIndex:  0,
		PrevBlockID: uuid.Nil, // 00000000-0000-0000-0000-000000000000
		PrevHash:    entities.GenesisPrevHash,
		EventType:   "ORDER_CREATED",
		ToStatus:    "draft",
		ActionLabel: "Order Created",
		PayloadJSON: `{"code":"TRTEST"}`,
		ActorName:   "Admin",
		CreatedAt:   now,
	}
	b0.BlockHash = entities.ComputeBlockHash(b0.ID, b0.OrderID, b0.BlockIndex, b0.PrevBlockID, b0.PrevHash, b0.EventType, b0.ToStatus, b0.PayloadJSON, b0.CreatedAt)

	b1ID := uuid.New()
	b1 := entities.OrderBlock{
		ID:          b1ID,
		OrderID:     orderID,
		BlockIndex:  1,
		PrevBlockID: b0.ID,
		PrevHash:    b0.BlockHash,
		EventType:   "PROCESS_PAYMENT",
		FromStatus:  "draft",
		ToStatus:    "waiting-payment",
		ActionLabel: "Processed to Payment",
		PayloadJSON: `{}`,
		ActorName:   "Admin",
		CreatedAt:   now.Add(time.Minute),
	}
	b1.BlockHash = entities.ComputeBlockHash(b1.ID, b1.OrderID, b1.BlockIndex, b1.PrevBlockID, b1.PrevHash, b1.EventType, b1.ToStatus, b1.PayloadJSON, b1.CreatedAt)

	if !entities.VerifyOrderBlocks([]entities.OrderBlock{b0, b1}) {
		t.Fatal("expected valid block chain to pass verification")
	}

	// Tamper with payload
	b1.PayloadJSON = `{"tampered":true}`
	if entities.VerifyOrderBlocks([]entities.OrderBlock{b0, b1}) {
		t.Fatal("expected tampered block chain to fail verification")
	}
}
