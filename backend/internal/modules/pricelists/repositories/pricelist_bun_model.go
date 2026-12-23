package repositories

import (
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type priceListBunModel struct {
	bun.BaseModel `bun:"table:crm.price_lists,alias:pl"`

	ID             uuid.UUID               `bun:"id,pk,type:uuid"`
	Code           string                  `bun:"code,notnull"`
	Name           string                  `bun:"name,notnull"`
	CustomerID     uuid.UUID               `bun:"customer_id,notnull,type:uuid"`
	CustomerName   string                  `bun:"customer_name,scanonly"`
	CustomerCode   string                  `bun:"customer_code,scanonly"`
	Status         string                  `bun:"status,notnull"`
	HasUpcharge    bool                    `bun:"has_upcharge,notnull"`
	ItemCount      int                     `bun:"item_count,notnull"`
	DescriptionEnc *string                 `bun:"description_enc"`
	EncryptedDEK   string                  `bun:"encrypted_dek,notnull"`
	KEKVersion     int16                   `bun:"kek_version,notnull"`
	CreatedAt      time.Time               `bun:"created_at,notnull"`
	UpdatedAt      time.Time               `bun:"updated_at,notnull"`
	DeletedAt      *time.Time              `bun:"deleted_at,soft_delete,nullzero"`
	Items          []priceListItemBunModel `bun:"rel:has-many,join:id=price_list_id"`
}

type priceListItemBunModel struct {
	bun.BaseModel `bun:"table:crm.price_list_items,alias:pli"`

	ID             uuid.UUID                        `bun:"id,pk,type:uuid"`
	PriceListID    uuid.UUID                        `bun:"price_list_id,notnull,type:uuid"`
	SortOrder      int                              `bun:"sort_order,notnull"`
	SKUEnc         string                           `bun:"sku_enc,notnull"`
	SKUBlindIndex  string                           `bun:"sku_blind_index,notnull"`
	ItemNameEnc    string                           `bun:"item_name_enc,notnull"`
	DurationDays   int                              `bun:"duration_days,notnull,default:0"`
	MinQtyEnc      string                           `bun:"min_qty_enc,notnull"`
	UnitPriceEnc   string                           `bun:"unit_price_enc,notnull"`
	DescriptionEnc string                           `bun:"description_enc,notnull"`
	MockupsEnc     string                           `bun:"mockups_enc,notnull"`
	CreatedAt      time.Time                        `bun:"created_at,notnull"`
	UpdatedAt      time.Time                        `bun:"updated_at,notnull"`
	Tiers          []priceListItemTierBunModel      `bun:"rel:has-many,join:id=price_list_item_id"`
	SurchargeLinks []priceListItemSurchargeBunModel `bun:"rel:has-many,join:id=price_list_item_id"`
}

type priceListItemTierBunModel struct {
	bun.BaseModel `bun:"table:crm.price_list_item_tiers,alias:plit"`

	ID              uuid.UUID `bun:"id,pk,type:uuid"`
	PriceListItemID uuid.UUID `bun:"price_list_item_id,notnull,type:uuid"`
	SortOrder       int       `bun:"sort_order,notnull"`
	MinQtyEnc       string    `bun:"min_qty_enc,notnull"`
	UnitPriceEnc    string    `bun:"unit_price_enc,notnull"`
	CreatedAt       time.Time `bun:"created_at,notnull"`
	UpdatedAt       time.Time `bun:"updated_at,notnull"`
}

type priceListItemSurchargeBunModel struct {
	bun.BaseModel `bun:"table:crm.price_list_item_surcharges,alias:plis"`

	PriceListItemID uuid.UUID `bun:"price_list_item_id,pk,type:uuid"`
	SurchargeID     uuid.UUID `bun:"surcharge_id,pk,type:uuid"`
	SortOrder       int       `bun:"sort_order,notnull"`
}
