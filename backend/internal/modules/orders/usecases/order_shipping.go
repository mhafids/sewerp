package usecases

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	couriersuc "github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
	custentities "github.com/hikuga/sewerp/backend/internal/modules/customers/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/model"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

const (
	OrderDefaultFullsetWeightGrams = 700
	OrderMinEstimatedWeightGrams   = 1000
	OrderDefaultLengthCm           = 30
	OrderDefaultWidthCm            = 25
	OrderDefaultHeightCm           = 10
)

func orderRequestTotalQty(req model.OrderFormRequest) int {
	total := 0
	for _, it := range req.Items {
		for _, sz := range it.Sizes {
			total += sz.Qty
		}
	}
	if total < 1 {
		total = 1
	}
	return total
}

func (u OrderUsecase) resolveShippingPlan(ctx context.Context, orderID uuid.UUID, cust custentities.Customer, req model.OrderFormRequest) (*entities.OrderShippingPlan, int64, error) {
	if req.Shipping == nil {
		fee := req.ShippingFee
		if fee < 0 {
			fee = 0
		}
		return nil, fee, nil
	}

	var selectedAddr *custentities.CustomerAddress
	if strings.TrimSpace(req.Shipping.CustomerAddressID) != "" {
		id, err := sharedentities.ParseUUIDv7(req.Shipping.CustomerAddressID)
		if err != nil {
			return nil, 0, fmt.Errorf("%w: alamat pengiriman tidak valid", sharedentities.ErrValidation)
		}
		for i := range cust.Addresses {
			if cust.Addresses[i].ID == id {
				selectedAddr = &cust.Addresses[i]
				break
			}
		}
		if selectedAddr == nil {
			return nil, 0, fmt.Errorf("%w: alamat tidak ditemukan pada customer ini", sharedentities.ErrValidation)
		}
	}

	totalQty := orderRequestTotalQty(req)
	estimated := totalQty * OrderDefaultFullsetWeightGrams
	if estimated < OrderMinEstimatedWeightGrams {
		estimated = OrderMinEstimatedWeightGrams
	}
	weight := estimated
	weightSource := "estimated"
	length, width, height := OrderDefaultLengthCm, OrderDefaultWidthCm, OrderDefaultHeightCm
	if req.Shipping.WeightGrams != nil && *req.Shipping.WeightGrams > 0 {
		weight = *req.Shipping.WeightGrams
		if weight < 100 {
			weight = 100
		}
		weightSource = "actual"
	}
	if req.Shipping.LengthCm != nil && *req.Shipping.LengthCm > 0 {
		length = *req.Shipping.LengthCm
	}
	if req.Shipping.WidthCm != nil && *req.Shipping.WidthCm > 0 {
		width = *req.Shipping.WidthCm
	}
	if req.Shipping.HeightCm != nil && *req.Shipping.HeightCm > 0 {
		height = *req.Shipping.HeightCm
	}

	plan := entities.OrderShippingPlan{
		OrderID:              orderID,
		WeightSource:         weightSource,
		EstimatedWeightGrams: estimated,
		WeightGrams:          weight,
		LengthCm:             length,
		WidthCm:              width,
		HeightCm:             height,
	}
	if selectedAddr != nil {
		plan.CustomerAddressID = &selectedAddr.ID
		plan.AddressLabel = selectedAddr.Label
		plan.RecipientName = selectedAddr.RecipientName
		plan.RecipientPhone = selectedAddr.RecipientPhone
		plan.AddressStreet = selectedAddr.Street
		plan.AddressCity = selectedAddr.City
		plan.AddressProvince = selectedAddr.Province
		plan.AddressPostalCode = selectedAddr.PostalCode
	}
	shippingFee := req.ShippingFee
	plan.DestinationAreaID = strings.TrimSpace(req.Shipping.DestinationAreaID)
	plan.DestinationLatitude = strings.TrimSpace(req.Shipping.DestinationLatitude)
	plan.DestinationLongitude = strings.TrimSpace(req.Shipping.DestinationLongitude)
	if strings.TrimSpace(req.Shipping.BiteshipQuoteID) != "" {
		if u.opts.Biteship == nil {
			return nil, 0, fmt.Errorf("%w: integrasi Biteship belum tersedia", sharedentities.ErrValidation)
		}
		quoteID, err := uuid.Parse(req.Shipping.BiteshipQuoteID)
		if err != nil {
			return nil, 0, fmt.Errorf("%w: quote Biteship tidak valid", sharedentities.ErrValidation)
		}
		if strings.TrimSpace(req.Shipping.ExternalCourierCode) == "" || strings.TrimSpace(req.Shipping.ExternalServiceCode) == "" {
			return nil, 0, fmt.Errorf("%w: pilih layanan kurir dari hasil cek ongkir", sharedentities.ErrValidation)
		}
		opt, err := u.opts.Biteship.ValidateQuoteSelection(ctx, quoteID, req.Shipping.ExternalCourierCode, req.Shipping.ExternalServiceCode)
		if err != nil {
			return nil, 0, err
		}
		courierID, err := uuid.Parse(opt.CourierID)
		if err != nil {
			return nil, 0, fmt.Errorf("%w: ID kurir quote tidak valid", sharedentities.ErrValidation)
		}
		serviceID, err := uuid.Parse(opt.ServiceID)
		if err != nil {
			return nil, 0, fmt.Errorf("%w: ID layanan quote tidak valid", sharedentities.ErrValidation)
		}
		plan.CourierID = &courierID
		plan.ServiceID = &serviceID
		plan.BiteshipQuoteID = &quoteID
		plan.ExternalCourierCode = opt.CourierCode
		plan.ExternalServiceCode = opt.ServiceCode
		plan.CourierName = opt.CourierName
		plan.ServiceName = opt.ServiceName
		shippingFee = opt.Price
	} else if strings.EqualFold(strings.TrimSpace(req.Shipping.ExternalCourierCode), "kalog") {
		if u.opts.Kalog == nil {
			return nil, 0, fmt.Errorf("%w: integrasi KALOG belum tersedia", sharedentities.ErrValidation)
		}
		productCode := strings.TrimSpace(req.Shipping.ExternalServiceCode)
		destinationCode := strings.TrimSpace(req.Shipping.DestinationAreaID)
		if productCode == "" || destinationCode == "" {
			return nil, 0, fmt.Errorf("%w: pilih jenis kiriman dan kota tujuan KALOG", sharedentities.ErrValidation)
		}
		weightKG := (weight + 999) / 1000
		if weightKG < 1 {
			weightKG = 1
		}
		rate, err := u.opts.Kalog.ValidateQuote(ctx, productCode, destinationCode, weightKG)
		if err != nil {
			return nil, 0, err
		}
		courierID, err := uuid.Parse(rate.CourierID)
		if err != nil {
			return nil, 0, fmt.Errorf("%w: ID kurir KALOG tidak valid", sharedentities.ErrValidation)
		}
		serviceID, err := uuid.Parse(rate.ServiceID)
		if err != nil {
			return nil, 0, fmt.Errorf("%w: layanan KALOG belum tersedia di master kurir", sharedentities.ErrValidation)
		}
		plan.CourierID = &courierID
		plan.ServiceID = &serviceID
		plan.ExternalCourierCode = "kalog"
		plan.ExternalServiceCode = rate.ProductCode
		plan.DestinationAreaID = rate.DestinationCode
		plan.CourierName = rate.CourierName
		plan.ServiceName = rate.ServiceName
		shippingFee = rate.Price
	} else {
		if strings.TrimSpace(req.Shipping.CourierID) != "" {
			courierID, err := sharedentities.ParseUUIDv7(req.Shipping.CourierID)
			if err != nil {
				return nil, 0, fmt.Errorf("%w: kurir tidak valid", sharedentities.ErrValidation)
			}
			courier, err := u.curUC.GetCourierDetail(ctx, courierID)
			if err != nil {
				return nil, 0, err
			}
			if courier.Status != "active" {
				return nil, 0, fmt.Errorf("%w: kurir sedang nonaktif", sharedentities.ErrValidation)
			}
			plan.CourierID = &courierID
			plan.CourierName = courier.Name
			plan.ExternalCourierCode = strings.TrimSpace(req.Shipping.ExternalCourierCode)
		}
		if strings.TrimSpace(req.Shipping.ServiceID) != "" {
			serviceID, err := sharedentities.ParseUUIDv7(req.Shipping.ServiceID)
			if err != nil {
				return nil, 0, fmt.Errorf("%w: layanan kurir tidak valid", sharedentities.ErrValidation)
			}
			if plan.CourierID == nil {
				return nil, 0, fmt.Errorf("%w: pilih kurir dulu", sharedentities.ErrValidation)
			}
			services, err := u.curUC.ListServices(ctx, *plan.CourierID)
			if err != nil {
				return nil, 0, err
			}
			found := false
			for _, svc := range services {
				if svc.ID == serviceID {
					if svc.Status != "active" {
						return nil, 0, fmt.Errorf("%w: layanan kurir sedang nonaktif", sharedentities.ErrValidation)
					}
					plan.ServiceID = &serviceID
					plan.ServiceName = svc.Name
					if plan.ExternalServiceCode == "" {
						plan.ExternalServiceCode = strings.TrimSpace(req.Shipping.ExternalServiceCode)
					}
					found = true
					break
				}
			}
			if !found {
				return nil, 0, fmt.Errorf("%w: layanan tidak dimiliki kurir yang dipilih", sharedentities.ErrValidation)
			}
		}
	}
	if shippingFee < 0 {
		shippingFee = 0
	}
	plan.ShippingFee = shippingFee
	return &plan, shippingFee, nil
}

var _ = couriersuc.BiteshipUsecase{}
