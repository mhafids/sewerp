package main

import (
	assetctl "github.com/hikuga/sewerp/backend/internal/modules/assets/controller"
	assetmodel "github.com/hikuga/sewerp/backend/internal/modules/assets/model"
	assetrepo "github.com/hikuga/sewerp/backend/internal/modules/assets/repositories"
	assetuc "github.com/hikuga/sewerp/backend/internal/modules/assets/usecases"
	couriersctl "github.com/hikuga/sewerp/backend/internal/modules/couriers/controller"
	couriersmodel "github.com/hikuga/sewerp/backend/internal/modules/couriers/model"
	couriersrepo "github.com/hikuga/sewerp/backend/internal/modules/couriers/repositories"
	couriersuc "github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
)

// buildSupporting wires the supporting module: encrypted assets and courier
// master data. The asset repository is kept on d because billing reuses it.
func (d *dependencies) buildSupporting() {
	d.assetRepo = assetrepo.NewAssetRepository(d.db)
	aUC := assetuc.NewAssetUsecase(d.assetRepo, d.storage, d.envelope, assetuc.AssetConfig{
		UploadKeyTTLSeconds: d.cfg.AssetUploadKeyTTLSeconds,
		LinkTTLSeconds:      d.cfg.AssetLinkTTLSeconds,
		AccessWindowSeconds: d.cfg.AssetAccessWindowSeconds,
		StreamTimeoutSec:    d.cfg.AssetStreamTimeoutSec,
		MaxSizeBytes:        d.cfg.AssetMaxSizeBytes,
	})
	d.assets = assetctl.NewAssetController(aUC, assetmodel.NewAssetModelConnector(), d.validator, d.cfg.AssetMaxSizeBytes)

	curRepo := couriersrepo.NewCourierRepository(d.db)
	d.courierUC = couriersuc.NewCourierUsecase(curRepo, d.envelope, d.cfg.BlindIndexKey)
	d.couriers = couriersctl.NewCourierController(d.courierUC, couriersmodel.NewCourierModelConnector(), d.validator)
}
