package main

import (
	"time"

	"github.com/hikuga/sewerp/backend/internal/integration/biteship"
	"github.com/hikuga/sewerp/backend/internal/integration/kalog"
	assetctl "github.com/hikuga/sewerp/backend/internal/modules/assets/controller"
	assetmodel "github.com/hikuga/sewerp/backend/internal/modules/assets/model"
	assetrepo "github.com/hikuga/sewerp/backend/internal/modules/assets/repositories"
	assetuc "github.com/hikuga/sewerp/backend/internal/modules/assets/usecases"
	auditrepo "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/repositories"
	audituc "github.com/hikuga/sewerp/backend/internal/modules/auditlogs/usecases"
	couriersctl "github.com/hikuga/sewerp/backend/internal/modules/couriers/controller"
	couriersmodel "github.com/hikuga/sewerp/backend/internal/modules/couriers/model"
	couriersrepo "github.com/hikuga/sewerp/backend/internal/modules/couriers/repositories"
	couriersuc "github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
	sitesettingsctl "github.com/hikuga/sewerp/backend/internal/modules/sitesettings/controller"
	sitesettingsmodel "github.com/hikuga/sewerp/backend/internal/modules/sitesettings/model"
	sitesettingsrepo "github.com/hikuga/sewerp/backend/internal/modules/sitesettings/repositories"
	sitesettingsuc "github.com/hikuga/sewerp/backend/internal/modules/sitesettings/usecases"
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

	ssRepo := sitesettingsrepo.NewSiteSettingsRepository(d.db)

	curRepo := couriersrepo.NewCourierRepository(d.db)
	d.courierUC = couriersuc.NewCourierUsecase(curRepo, d.envelope, d.cfg.BlindIndexKey)
	d.couriers = couriersctl.NewCourierController(d.courierUC, couriersmodel.NewCourierModelConnector(), d.validator)
	biteshipClient := biteship.NewClient(d.cfg.BiteshipBaseURL, d.cfg.BiteshipAPIKey, time.Duration(d.cfg.BiteshipTimeoutSeconds)*time.Second)
	biteshipUC := couriersuc.NewBiteshipUsecase(
		curRepo, d.envelope, d.cfg.BlindIndexKey, biteshipClient,
		d.cfg.BiteshipWebhookHeaderKey, d.cfg.BiteshipWebhookHeaderValue, d.cfg.BiteshipMaxActiveCouriers,
		ssRepo,
	)
	d.biteshipUC = biteshipUC
	d.biteship = couriersctl.NewBiteshipController(biteshipUC, d.validator, d.cfg.BiteshipWebhookHeaderKey)

	kalogClient := kalog.NewClient(d.cfg.KalogBaseURL, time.Duration(d.cfg.KalogTimeoutSeconds)*time.Second)
	kalogUC := couriersuc.NewKalogUsecase(
		curRepo, d.envelope, d.cfg.BlindIndexKey, kalogClient,
		d.cfg.KalogDefaultOrigin, d.cfg.KalogDefaultProduct,
	)
	d.kalogUC = kalogUC
	d.kalog = couriersctl.NewKalogController(kalogUC, d.validator)
	d.tracking = couriersctl.NewTrackingController(biteshipUC, kalogUC)
	shippingUC := couriersuc.NewShippingUsecase(curRepo, d.cfg.BlindIndexKey, biteshipUC, kalogUC)
	d.shippingUC = shippingUC
	d.shipping = couriersctl.NewShippingController(shippingUC, d.validator)

	ssAuditUC := audituc.NewAuditLogUsecase(auditrepo.NewAuditLogRepository(d.db), d.envelope)
	ssUC := sitesettingsuc.NewSiteSettingsUsecase(ssRepo, d.storage, d.envelope, &ssAuditUC)
	d.siteSettings = sitesettingsctl.NewSiteSettingsController(ssUC, sitesettingsmodel.NewSiteSettingsModelConnector(), d.validator)
}
