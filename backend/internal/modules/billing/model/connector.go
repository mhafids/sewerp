package model

import (
	"github.com/hikuga/sewerp/backend/internal/modules/billing/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type BillingModelConnector struct{}

func NewBillingModelConnector() BillingModelConnector {
	return BillingModelConnector{}
}

func (m BillingModelConnector) ToPaymentResponse(p entities.Payment) PaymentResponse {
	resp := PaymentResponse{
		ID:                   p.ID.String(),
		OrderID:              p.OrderID.String(),
		OrderNumber:          p.OrderNumber,
		CustomerName:         p.CustomerName,
		Amount:               p.Amount,
		GrossAmount:          p.GrossAmount,
		GatewayFee:           p.GatewayFee,
		NetAmount:            p.NetAmount,
		PaymentMethod:        string(p.PaymentMethod),
		ReferenceNumber:      p.ReferenceNumber,
		PaymentDate:          p.PaymentDate,
		ProofFilePath:        p.ProofFilePath,
		Status:               string(p.Status),
		RecordedByUserID:     p.RecordedByUserID.String(),
		VerifiedAt:           p.VerifiedAt,
		VoidReason:           p.VoidReason,
		GatewayName:          p.GatewayName,
		GatewayReference:     p.GatewayReference,
		GatewayTransactionID: p.GatewayTransactionID,
		GatewayMethodCode:    p.GatewayMethodCode,
		PaymentLinkURL:       p.PaymentLinkURL,
		PaymentCode:          p.PaymentCode,
		PaymentCodeType:      p.PaymentCodeType,
		QRContent:            p.QRContent,
		QRURL:                p.QRURL,
		ExpiresAt:            p.ExpiresAt,
		CreatedAt:            p.CreatedAt,
	}
	if p.ProofAssetID != nil {
		resp.ProofAssetID = p.ProofAssetID.String()
	}
	if p.VerifiedByUserID != nil {
		resp.VerifiedByUserID = p.VerifiedByUserID.String()
	}
	if p.GatewayID != nil {
		resp.GatewayID = p.GatewayID.String()
	}
	if p.GatewayStatus != nil {
		resp.GatewayStatus = string(*p.GatewayStatus)
	}
	return resp
}

func (m BillingModelConnector) ToPaymentListResponse(items []entities.Payment, meta sharedmodel.PaginationMeta) sharedmodel.PaginatedResponse[PaymentResponse] {
	data := make([]PaymentResponse, 0, len(items))
	for _, item := range items {
		data = append(data, m.ToPaymentResponse(item))
	}
	return sharedmodel.PaginatedResponse[PaymentResponse]{Data: data, Meta: meta}
}

func (m BillingModelConnector) ToGatewayResponse(g entities.PaymentGateway) PaymentGatewayResponse {
	return PaymentGatewayResponse{
		ID:                     g.ID.String(),
		Name:                   g.Name,
		Provider:               g.Provider,
		ChannelType:            g.ChannelType,
		Status:                 string(g.Status),
		Environment:            g.Environment,
		IsProdReady:            g.IsProdReady,
		RequiresAPIReplacement: g.RequiresAPIRepacement,
		LogoURL:                g.LogoURL,
		Description:            g.Description,
		FeeType:                g.FeeType,
		FeeFlat:                g.FeeFlat,
		FeePercent:             g.FeePercent,
		FeeBearer:              g.FeeBearer,
		SettlementDays:         g.SettlementDays,
		SettlementSLA:          g.SettlementSLA,
		MinAmount:              g.MinAmount,
		MaxAmount:              g.MaxAmount,
		Instructions:           g.Instructions,
		MethodTypeCode:         g.MethodTypeCode,
		UpdatedAt:              g.UpdatedAt,
	}
}

func (m BillingModelConnector) ToGatewayListResponse(items []entities.PaymentGateway, meta sharedmodel.PaginationMeta) sharedmodel.PaginatedResponse[PaymentGatewayResponse] {
	data := make([]PaymentGatewayResponse, 0, len(items))
	for _, item := range items {
		data = append(data, m.ToGatewayResponse(item))
	}
	return sharedmodel.PaginatedResponse[PaymentGatewayResponse]{Data: data, Meta: meta}
}

func (m BillingModelConnector) ToBillingOrderResponse(o entities.OrderBillingSummary) BillingOrderSummaryResponse {
	return BillingOrderSummaryResponse{
		ID:                   o.ID.String(),
		OrderNumber:          o.OrderNumber,
		CustomerID:           o.CustomerID.String(),
		CustomerNameSnapshot: o.CustomerNameSnapshot,
		Status:               o.Status,
		PaymentStatus:        o.PaymentStatus,
		TotalAmount:          o.TotalAmount,
		DPTargetAmount:       o.DPTargetAmount,
		PaidAmount:           o.PaidAmount,
		PendingAmount:        o.PendingAmount,
		Deadline:             o.Deadline,
		CreatedAt:            o.CreatedAt,
	}
}

func (m BillingModelConnector) ToBillingOrderListResponse(items []entities.OrderBillingSummary, meta sharedmodel.PaginationMeta) sharedmodel.PaginatedResponse[BillingOrderSummaryResponse] {
	data := make([]BillingOrderSummaryResponse, 0, len(items))
	for _, item := range items {
		data = append(data, m.ToBillingOrderResponse(item))
	}
	return sharedmodel.PaginatedResponse[BillingOrderSummaryResponse]{Data: data, Meta: meta}
}

func (m BillingModelConnector) ToGatewayAccountResponse(a entities.PaymentGatewayAccount) PaymentGatewayAccountResponse {
	return PaymentGatewayAccountResponse{
		ID: a.ID.String(), GatewayID: a.GatewayID.String(), BankName: a.GatewayName,
		AccountNumber: a.AccountNumber, AccountHolder: a.AccountHolder,
		IsPrimary: a.IsPrimary, IsActive: a.IsActive, SortOrder: a.SortOrder,
		CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt,
	}
}

func (m BillingModelConnector) ToGatewayAccountListResponse(items []entities.PaymentGatewayAccount) sharedmodel.APIResponse[[]PaymentGatewayAccountResponse] {
	data := make([]PaymentGatewayAccountResponse, 0, len(items))
	for _, item := range items {
		data = append(data, m.ToGatewayAccountResponse(item))
	}
	return sharedmodel.APIResponse[[]PaymentGatewayAccountResponse]{Data: data}
}
