package model

import (
	"github.com/hikuga/sewerp/backend/internal/modules/assets/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

// Enum keys used by asset request validation tags.
const (
	EnumAssetPurpose               = "assets.purpose"
	EnumAssetPurposeFilter         = "assets.purpose_filter"
	EnumAssetAccessAction          = "assets.access_action"
	EnumAssetStorageProviderFilter = "assets.storage_provider_filter"
	EnumAssetSort                  = "assets.asset_sort"
)

func init() {
	purposes := []string{
		string(entities.PurposePriceListMockup),
		string(entities.PurposeDesign),
		string(entities.PurposePaymentProof),
		string(entities.PurposeQCDefect),
		string(entities.PurposeShipmentReceipt),
	}
	sharedmodel.RegisterEnum(EnumAssetPurpose, purposes...)
	sharedmodel.RegisterFilterEnum(EnumAssetPurposeFilter, purposes...)

	sharedmodel.RegisterEnum(EnumAssetAccessAction,
		string(entities.ActionView),
		string(entities.ActionDownload),
	)

	sharedmodel.RegisterFilterEnum(EnumAssetStorageProviderFilter,
		string(entities.StorageLocal),
		string(entities.StorageMinIO),
		string(entities.StorageS3),
		string(entities.StorageGDrive),
		string(entities.StorageOneDrive),
	)

	sharedmodel.RegisterEnum(EnumAssetSort, "created_at", "updated_at", "file_name", "id", "size_bytes")
}
