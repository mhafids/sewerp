package model

import (
	"strings"

	"github.com/google/uuid"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type OrderMockupInput struct {
	AssetID   string `json:"asset_id,omitempty" validate:"omitempty,uuidv7"`
	FileName  string `json:"file_name" validate:"required,min=1,max=200,safe_filename"`
	MimeType  string `json:"mime_type" validate:"required,enum=mime.mockup"`
	URL       string `json:"url" validate:"required,min=1,max=200000,safe_mockup_url"`
	SizeBytes *int64 `json:"size_bytes" validate:"required,min=0,max=10485760"`
}

type OrderReceiptPhotoInput struct {
	AssetID   string `json:"asset_id,omitempty" validate:"omitempty,uuidv7"`
	FileName  string `json:"file_name" validate:"required,min=1,max=200,safe_filename"`
	MimeType  string `json:"mime_type" validate:"required,enum=mime.webp"`
	URL       string `json:"url" validate:"required,min=1,max=200000"`
	SizeBytes *int64 `json:"size_bytes" validate:"required,min=0,max=10485760"`
}

type OrderSizeRowInput struct {
	ID                  string   `json:"id,omitempty" validate:"omitempty,uuidv7"`
	Size                string   `json:"size" validate:"required,min=1,max=30,no_ctrl"`
	Qty                 int      `json:"qty" validate:"required,min=1,max=100000"`
	UnitPrice           int64    `json:"unit_price" validate:"min=0,max=1000000000"`
	PerSizeSurchargeIDs []string `json:"per_size_surcharge_ids" validate:"required,max=50,dive,uuidv7"`
}

type OrderDetailItemInput struct {
	ID                  string              `json:"id,omitempty" validate:"omitempty,uuidv7"`
	PriceListItemID     string              `json:"price_list_item_id,omitempty" validate:"omitempty,uuidv7"`
	SKU                 string              `json:"sku,omitempty" validate:"omitempty,max=40,no_ctrl"`
	ProductName         string              `json:"product_name" validate:"required,min=2,max=120,no_ctrl"`
	Description         string              `json:"description" validate:"required,min=2,max=500,no_ctrl"`
	Mockups             []OrderMockupInput  `json:"mockups" validate:"required,max=20,dive"`
	PerItemSurchargeIDs []string            `json:"per_item_surcharge_ids" validate:"required,max=50,dive,uuidv7"`
	DurationDays        *int                `json:"duration_days" validate:"omitempty,min=0,max=3650"`
	Sizes               []OrderSizeRowInput `json:"sizes" validate:"required,min=1,max=20,dive"`
}

type OrderShippingRequest struct {
	CustomerAddressID    string `json:"customer_address_id,omitempty" validate:"omitempty,uuidv7"`
	WeightGrams          *int   `json:"weight_grams,omitempty" validate:"omitempty,min=100,max=10000000"`
	LengthCm             *int   `json:"length_cm,omitempty" validate:"omitempty,min=1,max=500"`
	WidthCm              *int   `json:"width_cm,omitempty" validate:"omitempty,min=1,max=500"`
	HeightCm             *int   `json:"height_cm,omitempty" validate:"omitempty,min=1,max=500"`
	CourierID            string `json:"courier_id,omitempty" validate:"omitempty,uuidv7"`
	ServiceID            string `json:"service_id,omitempty" validate:"omitempty,uuidv7"`
	BiteshipQuoteID      string `json:"biteship_quote_id,omitempty" validate:"omitempty,uuidv7"`
	ExternalCourierCode  string `json:"external_courier_code,omitempty" validate:"omitempty,max=60,no_ctrl"`
	ExternalServiceCode  string `json:"external_service_code,omitempty" validate:"omitempty,max=60,no_ctrl"`
	DestinationAreaID    string `json:"destination_area_id,omitempty" validate:"omitempty,max=80,no_ctrl"`
	DestinationLatitude  string `json:"destination_latitude,omitempty" validate:"omitempty,max=40,no_ctrl"`
	DestinationLongitude string `json:"destination_longitude,omitempty" validate:"omitempty,max=40,no_ctrl"`
}

type OrderFormRequest struct {
	CustomerID           string                 `json:"customer_id" validate:"required,uuidv7"`
	Name                 string                 `json:"name" validate:"required,min=2,max=120,no_ctrl"`
	Description          string                 `json:"description,omitempty" validate:"omitempty,max=500,no_ctrl"`
	Deadline             string                 `json:"deadline,omitempty" validate:"omitempty,datetime=2006-01-02"`
	PriceListID          string                 `json:"price_list_id,omitempty" validate:"omitempty,uuidv7"`
	ShippingFee          int64                  `json:"shipping_fee" validate:"min=0,max=1000000000"`
	PerOrderSurchargeIDs []string               `json:"per_order_surcharge_ids" validate:"required,max=50,dive,uuidv7"`
	Items                []OrderDetailItemInput `json:"items" validate:"required,min=1,max=100,dive"`
	Shipping             *OrderShippingRequest  `json:"shipping,omitempty"`
}

type OrderPauseRequest struct {
	Reason string `json:"reason" validate:"required,min=5,max=300,no_ctrl"`
}

type OrderArchiveRequest struct {
	Archived bool `json:"archived"`
}

type OrderQcRequest struct {
	QCReady bool   `json:"qc_ready"`
	Notes   string `json:"notes,omitempty" validate:"omitempty,max=300,no_ctrl"`
}

type OrderShipRequest struct {
	CourierID      string                   `json:"courier_id" validate:"required,uuidv7"`
	ServiceID      string                   `json:"service_id,omitempty" validate:"omitempty,uuidv7"`
	WeightGrams    int                      `json:"weight_grams" validate:"required,min=1,max=1000000"`
	LengthCm       int                      `json:"length_cm" validate:"required,min=1,max=500"`
	WidthCm        int                      `json:"width_cm" validate:"required,min=1,max=500"`
	HeightCm       int                      `json:"height_cm" validate:"required,min=1,max=500"`
	TrackingNumber string                   `json:"tracking_number" validate:"required,min=4,max=60,no_ctrl"`
	ReceiptPhotos  []OrderReceiptPhotoInput `json:"receipt_photos" validate:"required,min=1,max=5,dive"`
}

type OrderPayRequest struct {
	Scheme           string `json:"scheme" validate:"required,enum=orders.payment_scheme"`
	DPPercent        *int   `json:"dp_percent,omitempty" validate:"omitempty,min=1,max=99"`
	PaymentGatewayID string `json:"payment_gateway_id" validate:"required,min=1,max=100,no_ctrl"`
	ReferenceNo      string `json:"reference_no,omitempty" validate:"omitempty,max=100,no_ctrl"`
	GatewayReference string `json:"gateway_reference,omitempty" validate:"omitempty,max=120,no_ctrl"`
}

type OrderListQuery struct {
	sharedmodel.PaginationQuery
	Search        string `query:"search" validate:"omitempty,max=100,no_ctrl"`
	CustomerIDs   string `query:"customer_ids" validate:"omitempty,max=2000,no_ctrl"`
	Status        string `query:"status" validate:"omitempty,enum=orders.workflow_status_filter"`
	Archived      string `query:"archived" validate:"omitempty,enum=archived_filter"`
	HasPriceList  string `query:"has_price_list" validate:"omitempty,enum=yes_no_all"`
	PaymentStatus string `query:"payment_status" validate:"omitempty,enum=orders.payment_status_filter"`
	PageVal       int    `validate:"omitempty,min=1,max=100"`
	PerPageVal    int    `validate:"omitempty,min=1,max=100"`
	SortByVal     string `validate:"omitempty,enum=orders.order_sort"`
	SortDirVal    string `validate:"omitempty,enum=sort_dir"`
}

func (q OrderListQuery) NormalizeAndSync() OrderListQuery {
	q.PaginationQuery = q.PaginationQuery.Normalize("created_at")
	if q.Status == "" {
		q.Status = "all"
	}
	if q.Archived == "" {
		q.Archived = "active"
	}
	if q.HasPriceList == "" {
		q.HasPriceList = "all"
	}
	q.Search = strings.TrimSpace(q.Search)
	q.CustomerIDs = strings.TrimSpace(q.CustomerIDs)
	q.SortBy = strings.ToLower(strings.TrimSpace(q.SortBy))
	q.SortDir = strings.ToLower(strings.TrimSpace(q.SortDir))
	q.PageVal = q.Page
	q.PerPageVal = q.PerPage
	q.SortByVal = q.SortBy
	q.SortDirVal = q.SortDir

	return q
}

func (q OrderListQuery) ParseCustomerIDs() ([]uuid.UUID, error) {
	if q.CustomerIDs == "" {
		return nil, nil
	}
	parts := strings.Split(q.CustomerIDs, ",")
	ids := make([]uuid.UUID, 0, len(parts))
	for _, p := range parts {
		id, err := sharedentities.ParseUUIDv7(strings.TrimSpace(p))
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}
