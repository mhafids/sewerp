package usecases

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	calentities "github.com/hikuga/sewerp/backend/internal/modules/calendar/entities"
	calrepo "github.com/hikuga/sewerp/backend/internal/modules/calendar/repositories"
	sharedentities "github.com/hikuga/sewerp/backend/internal/shared/entities"
)

type HolidayFetcher interface {
	FetchNationalHolidays(ctx context.Context, year int) ([]calentities.HolidayInput, error)
}

type TimelineRecalculator interface {
	RecalcActiveTimelines(ctx context.Context) error
}

type CalendarUsecase struct {
	repo    calrepo.CalendarRepository
	fetcher HolidayFetcher
	recalc  TimelineRecalculator
}

func NewCalendarUsecase(repo calrepo.CalendarRepository, fetcher HolidayFetcher, recalc TimelineRecalculator) CalendarUsecase {
	return CalendarUsecase{repo: repo, fetcher: fetcher, recalc: recalc}
}

func (u CalendarUsecase) ListHolidays(ctx context.Context, year int) ([]calentities.Holiday, error) {
	return u.repo.ListHolidays(ctx, year)
}

func (u CalendarUsecase) ListSyncLogs(ctx context.Context) ([]calentities.HolidaySyncLog, error) {
	return u.repo.ListSyncLogs(ctx, 10)
}

func (u CalendarUsecase) SyncHolidays(ctx context.Context, year int) (calentities.HolidaySyncLog, error) {
	if year < 2020 || year > 2100 {
		return calentities.HolidaySyncLog{}, fmt.Errorf("%w: tahun libur tidak valid", sharedentities.ErrValidation)
	}
	now := time.Now().UTC()
	logID, _ := sharedentities.NewUUIDv7()
	log := calentities.HolidaySyncLog{
		ID:       logID,
		Year:     year,
		Source:   calentities.SourceAPI,
		SyncedAt: now,
	}
	items, err := u.fetcher.FetchNationalHolidays(ctx, year)
	if err != nil {
		log.Status = "failed"
		log.Message = "Gagal mengambil data libur dari sumber eksternal."
		_ = u.repo.InsertSyncLog(ctx, log)
		return calentities.HolidaySyncLog{}, fmt.Errorf("sync holidays: %w", err)
	}
	total, err := u.repo.UpsertNationalHolidays(ctx, year, items, calentities.SourceAPI, now)
	if err != nil {
		log.Status = "failed"
		log.Message = "Gagal menyimpan data libur."
		_ = u.repo.InsertSyncLog(ctx, log)
		return calentities.HolidaySyncLog{}, err
	}
	log.Status = "success"
	log.TotalRows = total
	log.Message = fmt.Sprintf("Berhasil sinkronisasi %d libur nasional tahun %d (cuti bersama tidak dihitung).", total, year)
	if err := u.repo.InsertSyncLog(ctx, log); err != nil {
		return calentities.HolidaySyncLog{}, err
	}
	if u.recalc != nil {
		_ = u.recalc.RecalcActiveTimelines(ctx)
	}
	return log, nil
}

func (u CalendarUsecase) GetWeekendDays(ctx context.Context) ([7]bool, error) {
	return u.repo.GetWeekendDays(ctx)
}

func (u CalendarUsecase) SetWeekendDays(ctx context.Context, days [7]bool, actor *uuid.UUID) error {
	if err := u.repo.SetWeekendDays(ctx, days, actor); err != nil {
		return err
	}
	if u.recalc != nil {
		return u.recalc.RecalcActiveTimelines(ctx)
	}
	return nil
}
