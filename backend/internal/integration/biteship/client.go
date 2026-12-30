package biteship

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const DefaultBaseURL = "https://api.biteship.com"

type Client struct {
	baseURL string
	apiKey  string
	mode    string
	http    *http.Client
}

type APIError struct {
	HTTPStatus   int            `json:"-"`
	Code         int            `json:"code"`
	ErrorMessage string         `json:"error"`
	Message      string         `json:"message"`
	Details      map[string]any `json:"details"`
}

func (e *APIError) Error() string {
	msg := e.Message
	if msg == "" {
		msg = e.ErrorMessage
	}
	if e.Code != 0 {
		return fmt.Sprintf("biteship error %d: %s", e.Code, msg)
	}
	return fmt.Sprintf("biteship error: %s", msg)
}

func IsCode(err error, code int) bool {
	var ae *APIError
	return errors.As(err, &ae) && ae.Code == code
}

func NewClient(baseURL, apiKey string, timeout time.Duration) *Client {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	mode := "unconfigured"
	key := strings.TrimSpace(apiKey)
	lowerKey := strings.ToLower(key)
	if strings.HasPrefix(lowerKey, "biteship_test_") || strings.HasPrefix(lowerKey, "biteship_test.") {
		mode = "test"
	} else if strings.HasPrefix(lowerKey, "biteship_live_") || strings.HasPrefix(lowerKey, "biteship_live.") {
		mode = "live"
	} else if key != "" {
		mode = "live"
	}
	return &Client{
		baseURL: baseURL,
		apiKey:  key,
		mode:    mode,
		http:    &http.Client{Timeout: timeout},
	}
}

func (c *Client) Configured() bool { return c != nil && c.apiKey != "" }
func (c *Client) Mode() string {
	if c == nil {
		return "unconfigured"
	}
	return c.mode
}
func (c *Client) BaseURL() string {
	if c == nil {
		return ""
	}
	return c.baseURL
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body any, out any) error {
	if !c.Configured() {
		return &APIError{Code: 40101001, Message: "Biteship belum dikonfigurasi. Isi BITESHIP_API_KEY di env."}
	}
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("request biteship: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return fmt.Errorf("read biteship response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var ae APIError
		_ = json.Unmarshal(raw, &ae)
		ae.HTTPStatus = resp.StatusCode
		if ae.Message == "" {
			ae.Message = strings.TrimSpace(string(raw))
		}
		return &ae
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("decode biteship response: %w", err)
	}
	return nil
}

// ---- Maps -----------------------------------------------------------------

type Area struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	PostalCode int    `json:"postal_code"`
}

type areasResponse struct {
	Success bool   `json:"success"`
	Areas   []Area `json:"areas"`
}

func (c *Client) SearchAreas(ctx context.Context, input string) ([]Area, error) {
	q := url.Values{}
	q.Set("countries", "ID")
	q.Set("input", input)
	q.Set("type", "single")
	var out areasResponse
	if err := c.do(ctx, http.MethodGet, "/v1/maps/areas", q, nil, &out); err != nil {
		return nil, err
	}
	return out.Areas, nil
}

// ---- Couriers -------------------------------------------------------------

type CourierService struct {
	CourierName              string `json:"courier_name"`
	CourierCode              string `json:"courier_code"`
	CourierServiceName       string `json:"courier_service_name"`
	CourierServiceCode       string `json:"courier_service_code"`
	Description              string `json:"description"`
	ServiceType              string `json:"service_type"`
	ShippingType             string `json:"shipping_type"`
	ShipmentDurationRange    string `json:"shipment_duration_range"`
	ShipmentDurationUnit     string `json:"shipment_duration_unit"`
	Tier                     string `json:"tier"`
	AvailableCashOnDelivery  bool   `json:"available_for_cash_on_delivery"`
	AvailableProofOfDelivery bool   `json:"available_for_proof_of_delivery"`
}

type couriersResponse struct {
	Success  bool             `json:"success"`
	Couriers []CourierService `json:"couriers"`
}

func (c *Client) GetCouriers(ctx context.Context) ([]CourierService, error) {
	var out couriersResponse
	if err := c.do(ctx, http.MethodGet, "/v1/couriers", nil, nil, &out); err != nil {
		return nil, err
	}
	return out.Couriers, nil
}

// ---- Rates ----------------------------------------------------------------

type Item struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Value       int64  `json:"value"`
	Length      int    `json:"length"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Weight      int    `json:"weight"`
	Quantity    int    `json:"quantity"`
}

type RateRequest struct {
	OriginAreaID          string   `json:"origin_area_id,omitempty"`
	DestinationAreaID     string   `json:"destination_area_id,omitempty"`
	OriginPostalCode      int      `json:"origin_postal_code,omitempty"`
	DestinationPostalCode int      `json:"destination_postal_code,omitempty"`
	OriginLatitude        *float64 `json:"origin_latitude,omitempty"`
	OriginLongitude       *float64 `json:"origin_longitude,omitempty"`
	DestinationLatitude   *float64 `json:"destination_latitude,omitempty"`
	DestinationLongitude  *float64 `json:"destination_longitude,omitempty"`
	Couriers              string   `json:"couriers"`
	Items                 []Item   `json:"items"`
}

type RatePricing struct {
	CourierName                string   `json:"courier_name"`
	CourierCode                string   `json:"courier_code"`
	CourierServiceName         string   `json:"courier_service_name"`
	CourierServiceCode         string   `json:"courier_service_code"`
	Description                string   `json:"description"`
	Duration                   string   `json:"duration"`
	ShipmentDurationRange      string   `json:"shipment_duration_range"`
	ShipmentDurationUnit       string   `json:"shipment_duration_unit"`
	ServiceType                string   `json:"service_type"`
	ShippingType               string   `json:"shipping_type"`
	Price                      int64    `json:"price"`
	ShippingFee                int64    `json:"shipping_fee"`
	InsuranceFee               int64    `json:"insurance_fee"`
	AvailableForInsurance      bool     `json:"available_for_insurance"`
	AvailableForCashOnDelivery bool     `json:"available_for_cash_on_delivery"`
	AvailableCollectionMethod  []string `json:"available_collection_method"`
}

type RateResponse struct {
	Success bool          `json:"success"`
	Pricing []RatePricing `json:"pricing"`
}

func (c *Client) GetRates(ctx context.Context, req RateRequest) (RateResponse, error) {
	var out RateResponse
	err := c.do(ctx, http.MethodPost, "/v1/rates/couriers", nil, req, &out)
	return out, err
}

// ---- Orders ---------------------------------------------------------------

type OrderItem struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Value       int64  `json:"value"`
	Quantity    int    `json:"quantity"`
	Weight      int    `json:"weight"`
	Length      int    `json:"length"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
}

type Coordinate struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type CreateOrderRequest struct {
	ShipperContactName      string         `json:"shipper_contact_name,omitempty"`
	ShipperContactPhone     string         `json:"shipper_contact_phone,omitempty"`
	ShipperContactEmail     string         `json:"shipper_contact_email,omitempty"`
	ShipperOrganization     string         `json:"shipper_organization,omitempty"`
	OriginContactName       string         `json:"origin_contact_name"`
	OriginContactPhone      string         `json:"origin_contact_phone"`
	OriginContactEmail      string         `json:"origin_contact_email,omitempty"`
	OriginAddress           string         `json:"origin_address"`
	OriginNote              string         `json:"origin_note,omitempty"`
	OriginPostalCode        int            `json:"origin_postal_code,omitempty"`
	OriginAreaID            string         `json:"origin_area_id,omitempty"`
	OriginCoordinate        *Coordinate    `json:"origin_coordinate,omitempty"`
	OriginLocationID        string         `json:"origin_location_id,omitempty"`
	DestinationContactName  string         `json:"destination_contact_name"`
	DestinationContactPhone string         `json:"destination_contact_phone"`
	DestinationContactEmail string         `json:"destination_contact_email,omitempty"`
	DestinationAddress      string         `json:"destination_address"`
	DestinationNote         string         `json:"destination_note,omitempty"`
	DestinationPostalCode   int            `json:"destination_postal_code,omitempty"`
	DestinationAreaID       string         `json:"destination_area_id,omitempty"`
	DestinationCoordinate   *Coordinate    `json:"destination_coordinate,omitempty"`
	DestinationLocationID   string         `json:"destination_location_id,omitempty"`
	CourierCompany          string         `json:"courier_company"`
	CourierType             string         `json:"courier_type"`
	DeliveryType            string         `json:"delivery_type"`
	DeliveryDate            string         `json:"delivery_date,omitempty"`
	DeliveryTime            string         `json:"delivery_time,omitempty"`
	OrderNote               string         `json:"order_note,omitempty"`
	Metadata                map[string]any `json:"metadata,omitempty"`
	ReferenceID             string         `json:"reference_id,omitempty"`
	Tags                    []string       `json:"tags,omitempty"`
	Items                   []OrderItem    `json:"items"`
	// optional features
	DestinationCashOnDelivery     int64  `json:"destination_cash_on_delivery,omitempty"`
	DestinationCashOnDeliveryType string `json:"destination_cash_on_delivery_type,omitempty"`
	CourierInsurance              int64  `json:"courier_insurance,omitempty"`
}

type OrderCourier struct {
	TrackingID        string `json:"tracking_id"`
	WaybillID         string `json:"waybill_id"`
	Company           string `json:"company"`
	Type              string `json:"type"`
	DriverName        string `json:"driver_name"`
	DriverPhone       string `json:"driver_phone"`
	DriverPhotoURL    string `json:"driver_photo_url"`
	DriverPlateNumber string `json:"driver_plate_number"`
	Link              string `json:"link"`
	RoutingCode       string `json:"routing_code"`
}

type OrderResponse struct {
	Success     bool           `json:"success"`
	ID          string         `json:"id"`
	ReferenceID string         `json:"reference_id"`
	Status      string         `json:"status"`
	Price       int64          `json:"price"`
	Currency    string         `json:"currency"`
	Courier     OrderCourier   `json:"courier"`
	Message     string         `json:"message"`
	Error       string         `json:"error"`
	Code        int            `json:"code"`
	Details     map[string]any `json:"details"`
}

func (c *Client) CreateOrder(ctx context.Context, req CreateOrderRequest) (OrderResponse, error) {
	var out OrderResponse
	if err := c.do(ctx, http.MethodPost, "/v1/orders", nil, req, &out); err != nil {
		return out, err
	}
	return out, nil
}

func (c *Client) GetOrder(ctx context.Context, id string) (OrderResponse, error) {
	var out OrderResponse
	if err := c.do(ctx, http.MethodGet, "/v1/orders/"+url.PathEscape(id), nil, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

func (c *Client) CancelOrder(ctx context.Context, id, reasonCode, reason string) (OrderResponse, error) {
	body := map[string]any{"cancellation_reason_code": reasonCode}
	if strings.TrimSpace(reason) != "" {
		body["cancellation_reason"] = reason
	}
	var out OrderResponse
	if err := c.do(ctx, http.MethodPost, "/v1/orders/"+url.PathEscape(id)+"/cancel", nil, body, &out); err != nil {
		return out, err
	}
	return out, nil
}

// ---- Tracking -------------------------------------------------------------

type TrackingHistory struct {
	Note        string `json:"note"`
	ServiceType string `json:"service_type"`
	UpdatedAt   string `json:"updated_at"`
	Status      string `json:"status"`
}

type TrackingResponse struct {
	Success     bool              `json:"success"`
	ID          string            `json:"id"`
	WaybillID   string            `json:"waybill_id"`
	Status      string            `json:"status"`
	Link        string            `json:"link"`
	OrderID     string            `json:"order_id"`
	Courier     OrderCourier      `json:"courier"`
	Origin      map[string]any    `json:"origin"`
	Destination map[string]any    `json:"destination"`
	History     []TrackingHistory `json:"history"`
	Message     string            `json:"message"`
	Error       string            `json:"error"`
	Code        int               `json:"code"`
}

func (c *Client) GetTracking(ctx context.Context, trackingID string) (TrackingResponse, error) {
	var out TrackingResponse
	if err := c.do(ctx, http.MethodGet, "/v1/trackings/"+url.PathEscape(trackingID), nil, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

func (c *Client) GetPublicTracking(ctx context.Context, waybillID, courierCode string) (TrackingResponse, error) {
	var out TrackingResponse
	path := "/v1/trackings/" + url.PathEscape(waybillID) + "/couriers/" + url.PathEscape(courierCode)
	if err := c.do(ctx, http.MethodGet, path, nil, nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

func ParseDurationDays(rangeStr, unit string) (min, max *int16) {
	parse := func(v string) *int16 {
		n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 16)
		if err != nil || n < 0 {
			return nil
		}
		if strings.EqualFold(unit, "hours") {
			n = 0
		}
		v16 := int16(n)
		return &v16
	}
	parts := strings.Split(strings.TrimSpace(rangeStr), "-")
	if len(parts) == 0 {
		return nil, nil
	}
	min = parse(parts[0])
	if len(parts) > 1 {
		max = parse(parts[1])
	} else {
		max = min
	}
	return min, max
}
