package api_test

import (
	"context"
	"os"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/tests/testdb"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/crypto"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/database"
	infrahttp "github.com/hikuga/sewerp/backend/internal/infrastructure/http"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/storages"
	assetctl "github.com/hikuga/sewerp/backend/internal/modules/assets/controller"
	assetmodel "github.com/hikuga/sewerp/backend/internal/modules/assets/model"
	assetrepo "github.com/hikuga/sewerp/backend/internal/modules/assets/repositories"
	assetuc "github.com/hikuga/sewerp/backend/internal/modules/assets/usecases"
	curctl "github.com/hikuga/sewerp/backend/internal/modules/couriers/controller"
	curmodel "github.com/hikuga/sewerp/backend/internal/modules/couriers/model"
	currepo "github.com/hikuga/sewerp/backend/internal/modules/couriers/repositories"
	curuc "github.com/hikuga/sewerp/backend/internal/modules/couriers/usecases"
	"github.com/hikuga/sewerp/backend/internal/modules/customers/controller"
	"github.com/hikuga/sewerp/backend/internal/modules/customers/model"
	"github.com/hikuga/sewerp/backend/internal/modules/customers/repositories"
	"github.com/hikuga/sewerp/backend/internal/modules/customers/usecases"
	plctl "github.com/hikuga/sewerp/backend/internal/modules/pricelists/controller"
	plmodel "github.com/hikuga/sewerp/backend/internal/modules/pricelists/model"
	plrepo "github.com/hikuga/sewerp/backend/internal/modules/pricelists/repositories"
	pluc "github.com/hikuga/sewerp/backend/internal/modules/pricelists/usecases"
	srgctl "github.com/hikuga/sewerp/backend/internal/modules/surcharges/controller"
	srgmodel "github.com/hikuga/sewerp/backend/internal/modules/surcharges/model"
	srgrepo "github.com/hikuga/sewerp/backend/internal/modules/surcharges/repositories"
	srguc "github.com/hikuga/sewerp/backend/internal/modules/surcharges/usecases"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

func setupFullTestApp(t *testing.T) (*fiber.App, *bun.DB, config.Config, func()) {
	t.Helper()
	require.NoError(t, testdb.Configure("api"))
	if os.Getenv("APP_KEK_V1") == "" {
		_ = os.Setenv("APP_KEK_V1", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	}
	if os.Getenv("APP_ACTIVE_KEK_VERSION") == "" {
		_ = os.Setenv("APP_ACTIVE_KEK_VERSION", "1")
	}
	if os.Getenv("APP_BLIND_INDEX_SECRET") == "" {
		_ = os.Setenv("APP_BLIND_INDEX_SECRET", "ZmVkY2JhOTg3NjU0MzIxMGZlZGNiYTk4NzY1NDMyMTA=")
	}
	_ = os.Setenv("STORAGE_DRIVER", "local")
	_ = os.Setenv("STORAGE_LOCAL_ROOT", t.TempDir())

	cfg, err := config.Load()
	require.NoError(t, err)

	db, err := database.NewBunDB(cfg.DatabaseURL, cfg.DBPool())
	require.NoError(t, err)
	require.NoError(t, database.MigrateUp(context.Background(), db))

	envelope, err := crypto.NewEnvelopeCrypto(cfg.KEKs, cfg.ActiveKEKVer)
	require.NoError(t, err)

	storageMgr, err := storages.NewManager(cfg)
	require.NoError(t, err)

	validator := sharedmodel.NewStrictValidator()
	idempRepo := repositories.NewIdempotencyRepository(db)

	custRepo := repositories.NewCustomerRepository(db)
	custUC := usecases.NewCustomerUsecase(custRepo, envelope, cfg.BlindIndexKey)
	custCtl := controller.NewCustomerController(custUC, model.NewCustomerModelConnector(), validator)

	srgRepo := srgrepo.NewSurchargeRepository(db)
	srgUC := srguc.NewSurchargeUsecase(srgRepo, envelope)
	srgCtl := srgctl.NewSurchargeController(srgUC, srgmodel.NewSurchargeModelConnector(), validator)

	plRepo := plrepo.NewPriceListRepository(db)
	plUC := pluc.NewPriceListUsecase(plRepo, custRepo, srgRepo, srgUC, envelope, cfg.BlindIndexKey)
	plCtl := plctl.NewPriceListController(plUC, plmodel.NewPriceListModelConnector(), validator)

	aRepo := assetrepo.NewAssetRepository(db)
	aUC := assetuc.NewAssetUsecase(aRepo, storageMgr, envelope, assetuc.AssetConfig{
		UploadKeyTTLSeconds: cfg.AssetUploadKeyTTLSeconds,
		LinkTTLSeconds:      cfg.AssetLinkTTLSeconds,
		AccessWindowSeconds: cfg.AssetAccessWindowSeconds,
		StreamTimeoutSec:    cfg.AssetStreamTimeoutSec,
		MaxSizeBytes:        cfg.AssetMaxSizeBytes,
	})
	aCtl := assetctl.NewAssetController(aUC, assetmodel.NewAssetModelConnector(), validator, cfg.AssetMaxSizeBytes)

	curRepo := currepo.NewCourierRepository(db)
	curUC := curuc.NewCourierUsecase(curRepo, envelope, cfg.BlindIndexKey)
	curCtl := curctl.NewCourierController(curUC, curmodel.NewCourierModelConnector(), validator)
	shipUC := curuc.NewShippingUsecase(curRepo, cfg.BlindIndexKey, curuc.BiteshipUsecase{}, curuc.KalogUsecase{})
	shipCtl := curctl.NewShippingController(shipUC, validator)

	app := infrahttp.NewFiberApp(cfg)
	infrahttp.RegisterCustomerRoutes(app, custCtl, idempRepo)
	infrahttp.RegisterSurchargeRoutes(app, srgCtl, idempRepo)
	infrahttp.RegisterPriceListRoutes(app, plCtl, idempRepo)
	infrahttp.RegisterAssetRoutes(app, aCtl, idempRepo)
	infrahttp.RegisterCourierRoutes(app, curCtl, idempRepo)
	infrahttp.RegisterShippingRoutes(app, shipCtl)
	return app, db, cfg, func() { _ = db.Close() }
}
