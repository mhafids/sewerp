package main

import (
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
)

// buildCRM wires the CRM module: customers, surcharges and price lists.
// Price lists depend on the customer and surcharge repositories and usecases,
// so those are built and stored on d first.
func (d *dependencies) buildCRM() {
	custRepo := repositories.NewCustomerRepository(d.db)
	d.customerUC = usecases.NewCustomerUsecase(custRepo, d.envelope, d.cfg.BlindIndexKey)
	d.customers = controller.NewCustomerController(d.customerUC, model.NewCustomerModelConnector(), d.validator)

	srgRepo := srgrepo.NewSurchargeRepository(d.db)
	d.surchargeUC = srguc.NewSurchargeUsecase(srgRepo, d.envelope)
	d.surcharges = srgctl.NewSurchargeController(d.surchargeUC, srgmodel.NewSurchargeModelConnector(), d.validator)

	plRepo := plrepo.NewPriceListRepository(d.db)
	plUC := pluc.NewPriceListUsecase(plRepo, custRepo, srgRepo, d.surchargeUC, d.envelope, d.cfg.BlindIndexKey)
	d.priceLists = plctl.NewPriceListController(plUC, plmodel.NewPriceListModelConnector(), d.validator)
}
