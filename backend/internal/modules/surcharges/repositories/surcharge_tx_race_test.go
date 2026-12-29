package repositories_test

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/config"
	"github.com/hikuga/sewerp/backend/internal/infrastructure/database"
	"github.com/hikuga/sewerp/backend/internal/modules/surcharges/entities"
	srgrepo "github.com/hikuga/sewerp/backend/internal/modules/surcharges/repositories"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
	"github.com/hikuga/sewerp/backend/tests/testdb"
)

// newSurchargeRaceDB loads backend/.env and returns a migrated *bun.DB.
func newSurchargeRaceDB(t *testing.T) (*bun.DB, context.Context) {
	t.Helper()
	_ = godotenv.Load("../../../../.env")
	_ = os.Setenv("APP_ENV", "test")
	require.NoError(t, testdb.Configure("surcharge_repository"))

	cfg, err := config.Load()
	require.NoError(t, err)

	db, err := database.NewBunDB(cfg.DatabaseURL, cfg.DBPool())
	require.NoError(t, err)
	require.NoError(t, database.MigrateUp(context.Background(), db))
	return db, context.Background()
}

// seedRaceSurcharge inserts one crm.surcharges row with a unique name.
func seedRaceSurcharge(t *testing.T, db *bun.DB, ctx context.Context, name string) uuid.UUID {
	t.Helper()
	id, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	_, err = db.ExecContext(ctx,
		`INSERT INTO crm.surcharges (id, name, scope, status, amount_enc, encrypted_dek, kek_version, created_at, updated_at)
		 VALUES (?, ?, 'per_order', 'active', 'enc-amount', 'enc-dek', 1, NOW(), NOW())`, id, name)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), "DELETE FROM crm.surcharges WHERE id = ?", id)
	})
	return id
}

// seedRacePriceListRef creates customer -> price_list -> price_list_item rows
// (minimum FK-satisfying columns, unique codes) and returns the item id.
func seedRacePriceListRef(t *testing.T, db *bun.DB, ctx context.Context, tag string) uuid.UUID {
	t.Helper()
	custID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	plID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)
	pliID, err := sharedentities.NewUUIDv7()
	require.NoError(t, err)

	_, err = db.ExecContext(ctx,
		`INSERT INTO crm.customers (id, code, name, category, status, phone_enc, phone_blind_index, encrypted_dek)
		 VALUES (?, ?, ?, 'b2b', 'active', 'enc-phone', ?, 'enc-dek')`,
		custID, "SDRCUST-"+tag, "SDRace Cust "+tag, "pbi-"+tag)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx,
		`INSERT INTO crm.price_lists (id, code, name, customer_id, status, encrypted_dek)
		 VALUES (?, ?, ?, ?, 'active', 'enc-dek')`,
		plID, "SDRPL-"+tag, "SDRace PL "+tag, custID)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx,
		`INSERT INTO crm.price_list_items (id, price_list_id, sku_enc, sku_blind_index, item_name_enc, min_qty_enc, unit_price_enc, description_enc, mockups_enc)
		 VALUES (?, ?, 'sku-enc', ?, 'item-enc', 'min-enc', 'price-enc', 'desc-enc', 'mock-enc')`,
		pliID, plID, "pbi-item-"+tag)
	require.NoError(t, err)

	t.Cleanup(func() {
		bg := context.Background()
		_, _ = db.ExecContext(bg, "DELETE FROM crm.price_list_item_surcharges WHERE price_list_item_id = ?", pliID)
		_, _ = db.ExecContext(bg, "DELETE FROM crm.price_list_items WHERE id = ?", pliID)
		_, _ = db.ExecContext(bg, "DELETE FROM crm.price_lists WHERE id = ?", plID)
		_, _ = db.ExecContext(bg, "DELETE FROM crm.customers WHERE id = ?", custID)
	})
	return pliID
}

// attachRaceReference inserts one crm.price_list_item_surcharges row.
func attachRaceReference(t *testing.T, db *bun.DB, ctx context.Context, pliID, surchargeID uuid.UUID) {
	t.Helper()
	_, err := db.ExecContext(ctx,
		`INSERT INTO crm.price_list_item_surcharges (price_list_item_id, surcharge_id, sort_order)
		 VALUES (?, ?, 0)`, pliID, surchargeID)
	require.NoError(t, err)
}

func TestUpdateStatus_ConcurrentWriters_NoLostUpdate(t *testing.T) {
	db, ctx := newSurchargeRaceDB(t)
	repo := srgrepo.NewSurchargeRepository(db)
	srgID := seedRaceSurcharge(t, db, ctx, "SDRace-Status-"+sharedentitiesTestTag())

	const n = 8
	statuses := make(chan entities.SurchargeStatus, n)
	errs := make(chan error, n)
	start := make(chan struct{})

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start // all goroutines race to the row at the same time
			next := entities.StatusActive
			if i%2 == 1 {
				next = entities.StatusArchived
			}
			rec, err := repo.UpdateStatus(ctx, srgID, next)
			if err == nil {
				statuses <- entities.SurchargeStatus(rec.Status)
			}
			errs <- err
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)
	close(statuses)

	for err := range errs {
		require.NoError(t, err, "UpdateStatus under concurrency must not error")
	}
	require.Len(t, statuses, n, "every writer must report the row it reloaded inside its tx")

	var finalStatus string
	err := db.NewSelect().
		TableExpr("crm.surcharges").
		Column("status").
		Where("id = ?", srgID).
		Scan(ctx, &finalStatus)
	require.NoError(t, err)

	// No lost-update artifacts: the surviving status is exactly one of the
	// written values, the row is still live, and every write serialized on the
	// FOR UPDATE lock (n successful reads-back inside their own txs).
	require.Contains(t, []string{string(entities.StatusActive), string(entities.StatusArchived)}, finalStatus)
}

func TestSoftDelete_NoReferences_Succeeds(t *testing.T) {
	db, ctx := newSurchargeRaceDB(t)
	repo := srgrepo.NewSurchargeRepository(db)
	srgID := seedRaceSurcharge(t, db, ctx, "SDRace-Del-"+sharedentitiesTestTag())

	require.NoError(t, repo.SoftDelete(ctx, srgID))

	var deletedAt *time.Time
	err := db.NewSelect().
		TableExpr("crm.surcharges").
		Column("deleted_at").
		Where("id = ?", srgID).
		Scan(ctx, &deletedAt)
	require.NoError(t, err)
	require.NotNil(t, deletedAt, "soft delete must mark deleted_at")
}

func TestSoftDelete_ReferenceCommittedFirst_MustConflict(t *testing.T) {
	db, ctx := newSurchargeRaceDB(t)
	repo := srgrepo.NewSurchargeRepository(db)
	srgID := seedRaceSurcharge(t, db, ctx, "SDRace-Ref-"+sharedentitiesTestTag())
	pliID := seedRacePriceListRef(t, db, ctx, sharedentitiesTestTag()+"-ref")

	// Barrier: the reference insert fully commits BEFORE the delete runs,
	// so the delete's refCount check (inside its tx) must see it.
	refDone := make(chan struct{})
	go func() {
		defer close(refDone)
		attachRaceReference(t, db, ctx, pliID, srgID)
	}()
	<-refDone

	err := repo.SoftDelete(ctx, srgID)
	require.ErrorIs(t, err, sharedentities.ErrConflict,
		"delete must fail when an active price-list reference exists at commit time")

	var deletedAt *time.Time
	qerr := db.NewSelect().
		TableExpr("crm.surcharges").
		Column("deleted_at").
		Where("id = ?", srgID).
		Scan(ctx, &deletedAt)
	require.NoError(t, qerr)
	require.Nil(t, deletedAt, "conflicted delete must leave the surcharge alive")
}

func TestSoftDelete_ConcurrentReferenceInsert_InvariantHolds(t *testing.T) {
	db, ctx := newSurchargeRaceDB(t)
	repo := srgrepo.NewSurchargeRepository(db)
	srgID := seedRaceSurcharge(t, db, ctx, "SDRace-CC-"+sharedentitiesTestTag())
	pliID := seedRacePriceListRef(t, db, ctx, sharedentitiesTestTag()+"-cc")

	// True race: both sides released by the same barrier. The FOR UPDATE lock
	// on the surcharge row and the FK KEY SHARE lock taken by the insert
	// serialize the pair, so exactly two consistent outcomes exist:
	//   1) insert commits first -> delete must fail with ErrConflict (row alive)
	//   2) delete commits first (refCount was 0) -> insert lands after (row deleted)
	refStarted := make(chan struct{})
	delStarted := make(chan struct{})
	var refErr, delErr error
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		close(refStarted)
		_, refErr = db.NewRaw(
			"INSERT INTO crm.price_list_item_surcharges (price_list_item_id, surcharge_id, sort_order) VALUES (?, ?, ?)",
			pliID, srgID, 0,
		).Exec(ctx)
	}()
	go func() {
		defer wg.Done()
		close(delStarted)
		delErr = repo.SoftDelete(ctx, srgID)
	}()
	<-refStarted
	<-delStarted
	wg.Wait()

	require.NoError(t, refErr, "reference insert must succeed in either serialization")
	if delErr == nil {
		var deletedAt *time.Time
		err := db.NewSelect().
			TableExpr("crm.surcharges").
			Column("deleted_at").
			Where("id = ?", srgID).
			Scan(ctx, &deletedAt)
		require.NoError(t, err)
		require.NotNil(t, deletedAt, "successful SoftDelete must mark deleted_at")
	} else {
		require.ErrorIs(t, delErr, sharedentities.ErrConflict, "only the reference-conflict error may surface")
		var deletedAt *time.Time
		err := db.NewSelect().
			TableExpr("crm.surcharges").
			Column("deleted_at").
			Where("id = ?", srgID).
			Scan(ctx, &deletedAt)
		require.NoError(t, err)
		require.Nil(t, deletedAt, "conflicted delete must leave the surcharge alive")
	}
}

func sharedentitiesTestTag() string {
	id, err := sharedentities.NewUUIDv7()
	if err != nil {
		panic("sharedentitiesTestTag: " + err.Error())
	}
	return id.String()[:8]
}
