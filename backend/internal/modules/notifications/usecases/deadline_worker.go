package usecases

import (
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog"
	"github.com/uptrace/bun"

	notifrepo "github.com/hikuga/sewerp/backend/internal/modules/notifications/repositories"
)

var wib = time.FixedZone("WIB", 7*3600)

type DeadlineWorker struct {
	db   *bun.DB
	repo notifrepo.NotificationRepository
	uc   NotificationUsecase
}

func NewDeadlineWorker(db *bun.DB, repo notifrepo.NotificationRepository, uc NotificationUsecase) DeadlineWorker {
	return DeadlineWorker{db: db, repo: repo, uc: uc}
}

func dayDiffWIB(now, deadline time.Time) int {
	n := now.In(wib)
	nDate := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, wib)
	d := deadline.In(wib)
	dDate := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, wib)
	return int(dDate.Sub(nDate).Hours() / 24)
}

func shortDate(d time.Time) string {
	months := []string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}
	t := d.In(wib)
	return fmt.Sprintf("%d %s %d", t.Day(), months[int(t.Month())-1], t.Year())
}

func (w DeadlineWorker) Run(ctx context.Context, now time.Time) (int, error) {
	if w.db == nil {
		return 0, nil
	}
	// Advisory lock prevents duplicate reminders when more than one API instance is running.
	var locked bool
	if err := w.db.NewRaw("SELECT pg_try_advisory_lock(?)", int64(2026122501)).Scan(ctx, &locked); err != nil {
		return 0, fmt.Errorf("acquire deadline worker lock: %w", err)
	}
	if !locked {
		return 0, nil
	}
	defer func() {
		_, _ = w.db.NewRaw("SELECT pg_advisory_unlock(?)", int64(2026122501)).Exec(ctx)
	}()

	created := 0
	prod, err := w.repo.ListProductionDeadlineCandidates(ctx)
	if err != nil {
		return 0, err
	}
	for _, c := range prod {
		diff := dayDiffWIB(now, c.Deadline)
		dateKey := c.Deadline.In(wib).Format("2006-01-02")
		var stage, title, message, tone string
		switch {
		case diff > 7:
			continue
		case diff == 7:
			stage, title, tone = "h7", "Deadline makin dekat", "warning"
			message = fmt.Sprintf("Pesanan %s untuk %s harus selesai 7 hari lagi (%s).", c.Code, c.CustomerName, shortDate(c.Deadline))
		case diff == 3:
			stage, title, tone = "h3", "Tinggal 3 hari", "warning"
			message = fmt.Sprintf("Pesanan %s untuk %s harus selesai 3 hari lagi (%s).", c.Code, c.CustomerName, shortDate(c.Deadline))
		case diff == 1:
			stage, title, tone = "h1", "Besok batas waktunya", "warning"
			message = fmt.Sprintf("Pesanan %s untuk %s harus selesai besok (%s).", c.Code, c.CustomerName, shortDate(c.Deadline))
		case diff == 0:
			stage, title, tone = "today", "Deadline hari ini", "danger"
			message = fmt.Sprintf("Pesanan %s untuk %s harus selesai hari ini.", c.Code, c.CustomerName)
		case diff < 0:
			stage, title, tone = "overdue", "Sudah lewat deadline", "danger"
			message = fmt.Sprintf("Pesanan %s untuk %s sudah lewat deadline. Segera cek progresnya.", c.Code, c.CustomerName)
		default:
			continue
		}
		key := fmt.Sprintf("deadline_prod:%s:%s:%s", c.OrderID.String(), dateKey, stage)
		w.uc.repoCreateOnce(ctx, NotifyInput{
			Title: title, Message: message, Tone: tone, Category: "deadline",
			Event: "deadline_production_" + stage, DedupeKey: key,
			Href: "/orders/" + c.OrderID.String(), EntityType: "order", EntityID: c.OrderID.String(),
			Metadata: map[string]any{"order_id": c.OrderID.String(), "deadline_date": dateKey, "days_left": diff},
		})
		created++
	}

	pay, err := w.repo.ListPaymentDeadlineCandidates(ctx)
	if err != nil {
		return created, err
	}
	for _, c := range pay {
		diff := dayDiffWIB(now, c.Deadline)
		dateKey := c.Deadline.In(wib).Format("2006-01-02")
		var stage, title, message, tone string
		switch {
		case diff == 3:
			stage, title, tone = "h3", "Tagihan hampir jatuh tempo", "warning"
			message = fmt.Sprintf("Pesanan %s untuk %s belum lunas. Batas pembayaran 3 hari lagi (%s).", c.Code, c.CustomerName, shortDate(c.Deadline))
		case diff == 1:
			stage, title, tone = "h1", "Tagihan jatuh tempo besok", "warning"
			message = fmt.Sprintf("Pesanan %s untuk %s belum lunas. Batas pembayaran besok (%s).", c.Code, c.CustomerName, shortDate(c.Deadline))
		case diff == 0:
			stage, title, tone = "today", "Batas pembayaran hari ini", "danger"
			message = fmt.Sprintf("Pesanan %s untuk %s belum lunas. Batas pembayaran hari ini.", c.Code, c.CustomerName)
		case diff < 0:
			stage, title, tone = "overdue", "Pembayaran lewat batas", "danger"
			message = fmt.Sprintf("Pesanan %s untuk %s belum lunas dan sudah lewat batas pembayaran.", c.Code, c.CustomerName)
		default:
			continue
		}
		key := fmt.Sprintf("deadline_pay:%s:%s:%s", c.OrderID.String(), dateKey, stage)
		w.uc.repoCreateOnce(ctx, NotifyInput{
			Title: title, Message: message, Tone: tone, Category: "deadline",
			Event: "deadline_payment_" + stage, DedupeKey: key,
			Href: "/payments/orders/" + c.OrderID.String(), EntityType: "order", EntityID: c.OrderID.String(),
			Metadata: map[string]any{"order_id": c.OrderID.String(), "deadline_date": dateKey, "days_left": diff},
		})
		created++
	}
	return created, nil
}

// StartDeadlineReminderWorker runs reminders immediately and then every interval.
func StartDeadlineReminderWorker(ctx context.Context, db *bun.DB, uc NotificationUsecase, interval time.Duration, log zerolog.Logger) context.CancelFunc {
	workerCtx, cancel := context.WithCancel(ctx)
	go func() {
		if interval <= 0 {
			interval = 15 * time.Minute
		}
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		run := func() {
			worker := NewDeadlineWorker(db, uc.repo, uc)
			n, err := worker.Run(workerCtx, time.Now())
			if err != nil {
				log.Warn().Err(err).Msg("deadline reminder worker failed")
			} else if n > 0 {
				log.Info().Int("generated", n).Msg("deadline reminders generated")
			}
		}
		run()
		for {
			select {
			case <-workerCtx.Done():
				return
			case <-ticker.C:
				run()
			}
		}
	}()
	return cancel
}
