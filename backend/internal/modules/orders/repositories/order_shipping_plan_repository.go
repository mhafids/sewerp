package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	infracrypto "github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/modules/orders/entities"
)

type orderShippingPlanBunModel struct {
	bun.BaseModel `bun:"table:ordering.order_shipping_plans,alias:osp"`

	OrderID                 uuid.UUID  `bun:"order_id,pk,type:uuid"`
	CustomerAddressID       *uuid.UUID `bun:"customer_address_id,type:uuid"`
	AddressLabelEnc         string     `bun:"address_label_enc"`
	RecipientNameEnc        string     `bun:"recipient_name_enc"`
	RecipientPhoneEnc       string     `bun:"recipient_phone_enc"`
	AddressStreetEnc        string     `bun:"address_street_enc"`
	AddressCityEnc          string     `bun:"address_city_enc"`
	AddressProvinceEnc      string     `bun:"address_province_enc"`
	AddressPostalCodeEnc    string     `bun:"address_postal_code_enc"`
	DestinationAreaIDEnc    string     `bun:"destination_area_id_enc"`
	DestinationLatitudeEnc  string     `bun:"destination_latitude_enc"`
	DestinationLongitudeEnc string     `bun:"destination_longitude_enc"`
	WeightSource            string     `bun:"weight_source"`
	EstimatedWeightGrams    int        `bun:"estimated_weight_grams"`
	WeightGrams             int        `bun:"weight_grams"`
	LengthCm                int        `bun:"length_cm"`
	WidthCm                 int        `bun:"width_cm"`
	HeightCm                int        `bun:"height_cm"`
	CourierID               *uuid.UUID `bun:"courier_id,type:uuid"`
	ServiceID               *uuid.UUID `bun:"service_id,type:uuid"`
	BiteshipQuoteID         *uuid.UUID `bun:"biteship_quote_id,type:uuid"`
	ExternalCourierCode     string     `bun:"external_courier_code"`
	ExternalServiceCode     string     `bun:"external_service_code"`
	CourierName             string     `bun:"courier_name"`
	ServiceName             string     `bun:"service_name"`
	ShippingFee             int64      `bun:"shipping_fee"`
	EncryptedDEK            string     `bun:"encrypted_dek"`
	KEKVersion              int16      `bun:"kek_version"`
	CreatedAt               time.Time  `bun:"created_at"`
	UpdatedAt               time.Time  `bun:"updated_at"`
}

func (r OrderRepository) UpsertOrderShippingPlan(ctx context.Context, orderID uuid.UUID, plan entities.OrderShippingPlan) error {
	now := time.Now().UTC()
	dek, err := r.envelope.GenerateDEK()
	if err != nil {
		return err
	}
	defer infracrypto.ZeroBytes(dek)
	wrapped, ver, err := r.envelope.WrapDEK(dek, orderID.String())
	if err != nil {
		return err
	}
	enc := func(v, suffix string) (string, error) {
		if v == "" {
			return "", nil
		}
		return r.envelope.EncryptField(dek, v, orderID.String()+":shipping:"+suffix)
	}
	label, err := enc(plan.AddressLabel, "label")
	if err != nil {
		return err
	}
	recipient, err := enc(plan.RecipientName, "recipient")
	if err != nil {
		return err
	}
	phone, err := enc(plan.RecipientPhone, "phone")
	if err != nil {
		return err
	}
	street, err := enc(plan.AddressStreet, "street")
	if err != nil {
		return err
	}
	city, err := enc(plan.AddressCity, "city")
	if err != nil {
		return err
	}
	province, err := enc(plan.AddressProvince, "province")
	if err != nil {
		return err
	}
	postal, err := enc(plan.AddressPostalCode, "postal")
	if err != nil {
		return err
	}
	area, err := enc(plan.DestinationAreaID, "area")
	if err != nil {
		return err
	}
	lat, err := enc(plan.DestinationLatitude, "lat")
	if err != nil {
		return err
	}
	lng, err := enc(plan.DestinationLongitude, "lng")
	if err != nil {
		return err
	}
	row := orderShippingPlanBunModel{
		OrderID: orderID, CustomerAddressID: plan.CustomerAddressID,
		AddressLabelEnc: label, RecipientNameEnc: recipient, RecipientPhoneEnc: phone,
		AddressStreetEnc: street, AddressCityEnc: city, AddressProvinceEnc: province, AddressPostalCodeEnc: postal,
		DestinationAreaIDEnc: area, DestinationLatitudeEnc: lat, DestinationLongitudeEnc: lng,
		WeightSource: plan.WeightSource, EstimatedWeightGrams: plan.EstimatedWeightGrams,
		WeightGrams: plan.WeightGrams, LengthCm: plan.LengthCm, WidthCm: plan.WidthCm, HeightCm: plan.HeightCm,
		CourierID: plan.CourierID, ServiceID: plan.ServiceID, BiteshipQuoteID: plan.BiteshipQuoteID,
		ExternalCourierCode: plan.ExternalCourierCode, ExternalServiceCode: plan.ExternalServiceCode,
		CourierName: plan.CourierName, ServiceName: plan.ServiceName, ShippingFee: plan.ShippingFee,
		EncryptedDEK: wrapped, KEKVersion: ver, CreatedAt: now, UpdatedAt: now,
	}
	if _, err := r.db.NewInsert().Model(&row).
		On("CONFLICT (order_id) DO UPDATE").
		Set("customer_address_id = EXCLUDED.customer_address_id").
		Set("address_label_enc = EXCLUDED.address_label_enc").
		Set("recipient_name_enc = EXCLUDED.recipient_name_enc").
		Set("recipient_phone_enc = EXCLUDED.recipient_phone_enc").
		Set("address_street_enc = EXCLUDED.address_street_enc").
		Set("address_city_enc = EXCLUDED.address_city_enc").
		Set("address_province_enc = EXCLUDED.address_province_enc").
		Set("address_postal_code_enc = EXCLUDED.address_postal_code_enc").
		Set("destination_area_id_enc = EXCLUDED.destination_area_id_enc").
		Set("destination_latitude_enc = EXCLUDED.destination_latitude_enc").
		Set("destination_longitude_enc = EXCLUDED.destination_longitude_enc").
		Set("weight_source = EXCLUDED.weight_source").
		Set("estimated_weight_grams = EXCLUDED.estimated_weight_grams").
		Set("weight_grams = EXCLUDED.weight_grams").
		Set("length_cm = EXCLUDED.length_cm").
		Set("width_cm = EXCLUDED.width_cm").
		Set("height_cm = EXCLUDED.height_cm").
		Set("courier_id = EXCLUDED.courier_id").
		Set("service_id = EXCLUDED.service_id").
		Set("biteship_quote_id = EXCLUDED.biteship_quote_id").
		Set("external_courier_code = EXCLUDED.external_courier_code").
		Set("external_service_code = EXCLUDED.external_service_code").
		Set("courier_name = EXCLUDED.courier_name").
		Set("service_name = EXCLUDED.service_name").
		Set("shipping_fee = EXCLUDED.shipping_fee").
		Set("encrypted_dek = EXCLUDED.encrypted_dek").
		Set("kek_version = EXCLUDED.kek_version").
		Set("updated_at = EXCLUDED.updated_at").
		Exec(ctx); err != nil {
		return fmt.Errorf("upsert order shipping plan: %w", err)
	}
	return nil
}

func (r OrderRepository) DeleteOrderShippingPlan(ctx context.Context, orderID uuid.UUID) error {
	if _, err := r.db.NewDelete().
		Model((*orderShippingPlanBunModel)(nil)).
		Where("order_id = ?", orderID).
		Exec(ctx); err != nil {
		return fmt.Errorf("delete order shipping plan: %w", err)
	}
	return nil
}

func (r OrderRepository) loadShippingPlan(ctx context.Context, orderID uuid.UUID) (entities.OrderShippingPlan, bool, error) {
	var row orderShippingPlanBunModel
	err := r.db.NewSelect().Model(&row).Where("osp.order_id = ?", orderID).Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.OrderShippingPlan{}, false, nil
		}
		return entities.OrderShippingPlan{}, false, fmt.Errorf("load order shipping plan: %w", err)
	}
	plan := entities.OrderShippingPlan{
		OrderID: orderID, CustomerAddressID: row.CustomerAddressID,
		WeightSource: row.WeightSource, EstimatedWeightGrams: row.EstimatedWeightGrams,
		WeightGrams: row.WeightGrams, LengthCm: row.LengthCm, WidthCm: row.WidthCm, HeightCm: row.HeightCm,
		CourierID: row.CourierID, ServiceID: row.ServiceID, BiteshipQuoteID: row.BiteshipQuoteID,
		ExternalCourierCode: row.ExternalCourierCode, ExternalServiceCode: row.ExternalServiceCode,
		CourierName: row.CourierName, ServiceName: row.ServiceName, ShippingFee: row.ShippingFee,
		UpdatedAt: row.UpdatedAt,
	}
	if row.EncryptedDEK == "" {
		return plan, true, nil
	}
	dek, err := r.envelope.UnwrapDEK(row.EncryptedDEK, row.KEKVersion, orderID.String())
	if err != nil {
		// Corrupt plan is still returned as metadata without PII so detail page doesn't crash.
		return plan, true, nil
	}
	defer infracrypto.ZeroBytes(dek)
	dec := func(enc, suffix string) string {
		if enc == "" {
			return ""
		}
		v, err := r.envelope.DecryptField(dek, enc, orderID.String()+":shipping:"+suffix)
		if err != nil {
			return ""
		}
		return v
	}
	plan.AddressLabel = dec(row.AddressLabelEnc, "label")
	plan.RecipientName = dec(row.RecipientNameEnc, "recipient")
	plan.RecipientPhone = dec(row.RecipientPhoneEnc, "phone")
	plan.AddressStreet = dec(row.AddressStreetEnc, "street")
	plan.AddressCity = dec(row.AddressCityEnc, "city")
	plan.AddressProvince = dec(row.AddressProvinceEnc, "province")
	plan.AddressPostalCode = dec(row.AddressPostalCodeEnc, "postal")
	plan.DestinationAreaID = dec(row.DestinationAreaIDEnc, "area")
	plan.DestinationLatitude = dec(row.DestinationLatitudeEnc, "lat")
	plan.DestinationLongitude = dec(row.DestinationLongitudeEnc, "lng")
	return plan, true, nil
}
