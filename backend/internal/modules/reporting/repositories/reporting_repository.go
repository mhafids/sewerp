package repositories

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/uptrace/bun"

	"github.com/hikuga/sewerp/backend/internal/modules/reporting/entities"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type ReportingRepository struct {
	db *bun.DB
}

func NewReportingRepository(db *bun.DB) ReportingRepository {
	return ReportingRepository{db: db}
}

func computeProfit(omset, shippingFee, gatewayFee int64, marginPercent float64) int64 {
	base := omset - shippingFee
	if base < 0 {
		base = 0
	}
	grossProfit := math.Round(float64(base) * (marginPercent / 100.0))
	return int64(grossProfit) - gatewayFee
}

func (r ReportingRepository) GetDashboardReport(
	ctx context.Context,
	start, end, prevStart, prevEnd time.Time,
	period entities.DashboardPeriod,
	marginPercent float64,
) (entities.DashboardReport, error) {
	report := entities.DashboardReport{
		Period:        period,
		MarginPercent: marginPercent,
		StartDate:     start.Format("2006-01-02"),
		EndDate:       end.Add(-time.Second).Format("2006-01-02"),
	}

	// Date bounds for the reporting matviews (daily grain, Asia/Jakarta).
	jkt := time.FixedZone("WIB", 7*3600)
	statStart := start.In(jkt).Format("2006-01-02")
	statEndEx := end.In(jkt).Format("2006-01-02")
	statPrevStart := prevStart.In(jkt).Format("2006-01-02")
	statPrevEndEx := prevEnd.In(jkt).Format("2006-01-02")

	// 1. Current period order KPIs from the daily matview (draft-aware)
	var curOrders struct {
		TotalOmset       int64 `bun:"total_omset"`
		TotalShippingFee int64 `bun:"total_shipping_fee"`
		TotalOrders      int   `bun:"total_orders"`
		ActiveOrders     int   `bun:"active_orders"`
		CompletedOrders  int   `bun:"completed_orders"`
	}
	err := r.db.NewSelect().
		TableExpr("reporting.daily_order_stats").
		ColumnExpr("COALESCE(SUM(omset) FILTER (WHERE status <> 'draft'), 0) AS total_omset").
		ColumnExpr("COALESCE(SUM(shipping_fee) FILTER (WHERE status <> 'draft'), 0) AS total_shipping_fee").
		ColumnExpr("COALESCE(SUM(order_count), 0) AS total_orders").
		ColumnExpr("COALESCE(SUM(order_count) FILTER (WHERE status IN ('waiting-payment', 'process', 'shipment')), 0) AS active_orders").
		ColumnExpr("COALESCE(SUM(order_count) FILTER (WHERE status = 'completed'), 0) AS completed_orders").
		Where("stat_date >= ?::date AND stat_date < ?::date", statStart, statEndEx).
		Scan(ctx, &curOrders)
	if err != nil {
		return entities.DashboardReport{}, fmt.Errorf("dashboard current orders kpi: %w", err)
	}

	// 2. Previous period omset for growth % (matview)
	var prevOmset int64
	err = r.db.NewSelect().
		TableExpr("reporting.daily_order_stats").
		ColumnExpr("COALESCE(SUM(omset), 0)").
		Where("status <> 'draft' AND stat_date >= ?::date AND stat_date < ?::date", statPrevStart, statPrevEndEx).
		Scan(ctx, &prevOmset)
	if err != nil {
		return entities.DashboardReport{}, fmt.Errorf("dashboard prev orders kpi: %w", err)
	}

	// 3. Global receivables & overdue orders (snapshot of current outstanding)
	var globalSnap struct {
		TotalReceivables int64 `bun:"total_receivables"`
		OverdueOrders    int   `bun:"overdue_orders"`
	}
	err = r.db.NewSelect().
		TableExpr("ordering.orders").
		ColumnExpr("COALESCE(SUM(GREATEST(0, GREATEST(grand_total, total_amount) - paid_amount)) FILTER (WHERE status <> 'draft' AND payment_status IN ('unpaid', 'partial')), 0) AS total_receivables").
		ColumnExpr("COUNT(*) FILTER (WHERE status NOT IN ('completed', 'draft') AND deadline < CURRENT_DATE) AS overdue_orders").
		Where("deleted_at IS NULL").
		Scan(ctx, &globalSnap)
	if err != nil {
		return entities.DashboardReport{}, fmt.Errorf("dashboard global snap: %w", err)
	}

	// 4. Current period verified payments (matview — already verified & non-voided)
	var curPay struct {
		TotalPaid       int64 `bun:"total_paid"`
		TotalGatewayFee int64 `bun:"total_gateway_fee"`
	}
	err = r.db.NewSelect().
		TableExpr("reporting.daily_payment_stats").
		ColumnExpr("COALESCE(SUM(net_amount), 0) AS total_paid").
		ColumnExpr("COALESCE(SUM(gateway_fee), 0) AS total_gateway_fee").
		Where("stat_date >= ?::date AND stat_date < ?::date", statStart, statEndEx).
		Scan(ctx, &curPay)
	if err != nil {
		return entities.DashboardReport{}, fmt.Errorf("dashboard current payments: %w", err)
	}

	growth := 0.0
	if prevOmset > 0 {
		growth = math.Round((float64(curOrders.TotalOmset-prevOmset)/float64(prevOmset))*1000) / 10
	} else if curOrders.TotalOmset > 0 {
		growth = 100.0
	}

	report.KPIs = entities.DashboardKPIs{
		TotalOmset:       curOrders.TotalOmset,
		PrevOmset:        prevOmset,
		OmsetGrowthPct:   growth,
		TotalPaid:        curPay.TotalPaid,
		TotalReceivables: globalSnap.TotalReceivables,
		TotalGatewayFee:  curPay.TotalGatewayFee,
		TotalShippingFee: curOrders.TotalShippingFee,
		EstimatedProfit:  computeProfit(curOrders.TotalOmset, curOrders.TotalShippingFee, curPay.TotalGatewayFee, marginPercent),
		TotalOrders:      curOrders.TotalOrders,
		ActiveOrders:     curOrders.ActiveOrders,
		CompletedOrders:  curOrders.CompletedOrders,
		OverdueOrders:    globalSnap.OverdueOrders,
	}

	// 5. Order Status Counts (matview, all 5 statuses)
	var rawStatuses []struct {
		Status string `bun:"status"`
		Count  int    `bun:"count"`
		Amount int64  `bun:"amount"`
	}
	err = r.db.NewSelect().
		TableExpr("reporting.daily_order_stats").
		Column("status").
		ColumnExpr("SUM(order_count) AS count").
		ColumnExpr("COALESCE(SUM(omset), 0) AS amount").
		Where("stat_date >= ?::date AND stat_date < ?::date", statStart, statEndEx).
		Group("status").
		Scan(ctx, &rawStatuses)
	if err != nil {
		return entities.DashboardReport{}, fmt.Errorf("dashboard order status counts: %w", err)
	}
	statusMap := make(map[string]entities.StatusCount, len(rawStatuses))
	for _, s := range rawStatuses {
		statusMap[s.Status] = entities.StatusCount{Status: s.Status, Count: s.Count, Amount: s.Amount}
	}
	allOrderStatuses := []struct {
		Key   string
		Label string
	}{
		{"draft", "Draft"},
		{"waiting-payment", "Menunggu Bayar"},
		{"process", "Dalam Proses"},
		{"shipment", "Pengiriman"},
		{"completed", "Selesai"},
	}
	for _, st := range allOrderStatuses {
		v := statusMap[st.Key]
		report.OrderStatusCounts = append(report.OrderStatusCounts, entities.StatusCount{
			Status: st.Key,
			Label:  st.Label,
			Count:  v.Count,
			Amount: v.Amount,
		})
	}

	// 6. Payment Status Counts (matview, all 3 statuses)
	var rawPayStatuses []struct {
		Status string `bun:"payment_status"`
		Count  int    `bun:"count"`
		Amount int64  `bun:"amount"`
	}
	err = r.db.NewSelect().
		TableExpr("reporting.daily_order_stats").
		Column("payment_status").
		ColumnExpr("SUM(order_count) AS count").
		ColumnExpr("COALESCE(SUM(omset), 0) AS amount").
		Where("stat_date >= ?::date AND stat_date < ?::date", statStart, statEndEx).
		Group("payment_status").
		Scan(ctx, &rawPayStatuses)
	if err != nil {
		return entities.DashboardReport{}, fmt.Errorf("dashboard payment status counts: %w", err)
	}
	payStatusMap := make(map[string]entities.StatusCount, len(rawPayStatuses))
	for _, s := range rawPayStatuses {
		payStatusMap[s.Status] = entities.StatusCount{Status: s.Status, Count: s.Count, Amount: s.Amount}
	}
	allPayStatuses := []struct {
		Key   string
		Label string
	}{
		{"unpaid", "Belum Bayar"},
		{"partial", "Sebagian (DP)"},
		{"paid", "Lunas"},
	}
	for _, st := range allPayStatuses {
		v := payStatusMap[st.Key]
		report.PaymentStatusCounts = append(report.PaymentStatusCounts, entities.StatusCount{
			Status: st.Key,
			Label:  st.Label,
			Count:  v.Count,
			Amount: v.Amount,
		})
	}

	// 7. Payment Method Breakdown (matview)
	var rawMethods []struct {
		Method string `bun:"payment_method"`
		Count  int    `bun:"count"`
		Amount int64  `bun:"amount"`
		Fee    int64  `bun:"fee"`
	}
	err = r.db.NewSelect().
		TableExpr("reporting.daily_payment_stats").
		Column("payment_method").
		ColumnExpr("SUM(payment_count) AS count").
		ColumnExpr("COALESCE(SUM(amount), 0) AS amount").
		ColumnExpr("COALESCE(SUM(gateway_fee), 0) AS fee").
		Where("stat_date >= ?::date AND stat_date < ?::date", statStart, statEndEx).
		Group("payment_method").
		OrderExpr("amount DESC").
		Scan(ctx, &rawMethods)
	if err != nil {
		return entities.DashboardReport{}, fmt.Errorf("dashboard payment methods: %w", err)
	}
	methodLabels := map[string]string{
		"cash":            "Tunai (Cash)",
		"manual_transfer": "Manual Transfer",
		"bank_transfer":   "Transfer Bank",
		"qris":            "QRIS",
	}
	for _, m := range rawMethods {
		lbl := methodLabels[m.Method]
		if lbl == "" {
			lbl = m.Method
		}
		report.PaymentMethodBreakdown = append(report.PaymentMethodBreakdown, entities.PaymentMethodSummary{
			Method: m.Method,
			Label:  lbl,
			Count:  m.Count,
			Amount: m.Amount,
			Fee:    m.Fee,
		})
	}

	// 8. Time Series Buckets
	ts, err := r.buildTimeSeries(ctx, start, end, period, marginPercent)
	if err != nil {
		return entities.DashboardReport{}, err
	}
	report.TimeSeries = ts

	// 9. Urgent Orders (deadline <= 3 days from today and not completed/draft)
	var rawUrgent []struct {
		ID            string    `bun:"id"`
		OrderNumber   string    `bun:"order_number"`
		CustomerName  string    `bun:"customer_name_snapshot"`
		Status        string    `bun:"status"`
		PaymentStatus string    `bun:"payment_status"`
		GrandTotal    int64     `bun:"grand_total"`
		TotalAmount   int64     `bun:"total_amount"`
		PaidAmount    int64     `bun:"paid_amount"`
		Deadline      time.Time `bun:"deadline"`
	}
	err = r.db.NewSelect().
		TableExpr("ordering.orders").
		Column("id", "order_number", "customer_name_snapshot", "status", "payment_status", "grand_total", "total_amount", "paid_amount", "deadline").
		Where("deleted_at IS NULL AND status NOT IN ('completed', 'draft') AND deadline <= (CURRENT_DATE + INTERVAL '3 days')").
		OrderExpr("deadline ASC").
		Limit(6).
		Scan(ctx, &rawUrgent)
	if err != nil {
		return entities.DashboardReport{}, fmt.Errorf("dashboard urgent orders: %w", err)
	}
	today := time.Now().Truncate(24 * time.Hour)
	for _, u := range rawUrgent {
		total := u.GrandTotal
		if total <= 0 {
			total = u.TotalAmount
		}
		rem := total - u.PaidAmount
		if rem < 0 {
			rem = 0
		}
		daysLeft := int(u.Deadline.Truncate(24*time.Hour).Sub(today).Hours() / 24)
		report.UrgentOrders = append(report.UrgentOrders, entities.UrgentOrderSummary{
			ID:            u.ID,
			OrderNumber:   u.OrderNumber,
			CustomerName:  u.CustomerName,
			Status:        u.Status,
			PaymentStatus: u.PaymentStatus,
			GrandTotal:    total,
			PaidAmount:    u.PaidAmount,
			Remaining:     rem,
			Deadline:      u.Deadline.Format("2006-01-02"),
			DaysLeft:      daysLeft,
		})
	}

	// 10. Top Customers in period (matview — daily_customer_stats excludes drafts)
	var rawTopCust []entities.TopCustomerSummary
	err = r.db.NewSelect().
		TableExpr("reporting.daily_customer_stats").
		ColumnExpr("customer_id::text AS customer_id").
		ColumnExpr("MAX(customer_name) AS customer_name").
		ColumnExpr("COALESCE(SUM(order_count), 0) AS order_count").
		ColumnExpr("COALESCE(SUM(omset), 0) AS total_omset").
		ColumnExpr("COALESCE(SUM(paid_amount), 0) AS total_paid").
		Where("stat_date >= ?::date AND stat_date < ?::date", statStart, statEndEx).
		Group("customer_id").
		OrderExpr("total_omset DESC").
		Limit(5).
		Scan(ctx, &rawTopCust)
	if err != nil {
		return entities.DashboardReport{}, fmt.Errorf("dashboard top customers: %w", err)
	}
	report.TopCustomers = rawTopCust

	// 11. Recent Activities
	var rawAct []struct {
		ID          string    `bun:"id"`
		OrderID     string    `bun:"order_id"`
		OrderNumber string    `bun:"order_number"`
		ActionLabel string    `bun:"action_label"`
		ActorName   string    `bun:"actor_name"`
		ToStatus    string    `bun:"to_status"`
		CreatedAt   time.Time `bun:"created_at"`
	}
	err = r.db.NewSelect().
		TableExpr("ordering.order_blocks AS b").
		Join("JOIN ordering.orders AS o ON o.id = b.order_id").
		ColumnExpr("b.id::text AS id, b.order_id::text AS order_id, o.order_number, b.action_label, b.actor_name, b.to_status, b.created_at").
		Where("o.deleted_at IS NULL").
		OrderExpr("b.created_at DESC").
		Limit(8).
		Scan(ctx, &rawAct)
	if err != nil {
		return entities.DashboardReport{}, fmt.Errorf("dashboard recent activities: %w", err)
	}
	for _, a := range rawAct {
		report.RecentActivities = append(report.RecentActivities, entities.RecentActivity{
			ID:          a.ID,
			OrderID:     a.OrderID,
			OrderNumber: a.OrderNumber,
			ActionLabel: a.ActionLabel,
			ActorName:   a.ActorName,
			ToStatus:    a.ToStatus,
			CreatedAt:   a.CreatedAt.Format(time.RFC3339),
		})
	}

	return report, nil
}

func (r ReportingRepository) buildTimeSeries(
	ctx context.Context,
	start, end time.Time,
	period entities.DashboardPeriod,
	marginPercent float64,
) ([]entities.TimeSeriesPoint, error) {
	truncUnit := "day"
	labelFormat := "02 Jan"
	switch period {
	case entities.PeriodDaily:
		truncUnit = "hour"
		labelFormat = "15:04"
	case entities.PeriodWeekly:
		truncUnit = "day"
		labelFormat = "Mon 02"
	case entities.PeriodMonthly:
		truncUnit = "day"
		labelFormat = "02"
	case entities.PeriodYearly:
		truncUnit = "month"
		labelFormat = "Jan"
	}

	type bucketRow struct {
		Bucket      time.Time `bun:"bucket"`
		Omset       int64     `bun:"omset"`
		ShippingFee int64     `bun:"shipping_fee"`
		OrderCount  int       `bun:"order_count"`
	}
	var orderBuckets []bucketRow
	var err error
	if period == entities.PeriodDaily {
		// Hourly buckets are finer than the daily matview grain — live query.
		err = r.db.NewSelect().
			TableExpr("ordering.orders").
			ColumnExpr(fmt.Sprintf("date_trunc('%s', created_at AT TIME ZONE 'Asia/Jakarta') AS bucket", truncUnit)).
			ColumnExpr("COALESCE(SUM(CASE WHEN status <> 'draft' THEN GREATEST(grand_total, total_amount) ELSE 0 END), 0) AS omset").
			ColumnExpr("COALESCE(SUM(CASE WHEN status <> 'draft' THEN shipping_fee ELSE 0 END), 0) AS shipping_fee").
			ColumnExpr("COUNT(*) AS order_count").
			Where("deleted_at IS NULL AND created_at >= ? AND created_at < ?", start, end).
			Group("bucket").
			OrderExpr("bucket ASC").
			Scan(ctx, &orderBuckets)
	} else {
		// Day/month grain matches the daily matview (Asia/Jakarta dates).
		statStart := start.In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02")
		statEndEx := end.In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02")
		err = r.db.NewSelect().
			TableExpr("reporting.daily_order_stats").
			ColumnExpr(fmt.Sprintf("date_trunc('%s', stat_date::timestamp) AS bucket", truncUnit)).
			ColumnExpr("COALESCE(SUM(omset) FILTER (WHERE status <> 'draft'), 0) AS omset").
			ColumnExpr("COALESCE(SUM(shipping_fee) FILTER (WHERE status <> 'draft'), 0) AS shipping_fee").
			ColumnExpr("COALESCE(SUM(order_count), 0) AS order_count").
			Where("stat_date >= ?::date AND stat_date < ?::date", statStart, statEndEx).
			Group("bucket").
			OrderExpr("bucket ASC").
			Scan(ctx, &orderBuckets)
	}
	if err != nil {
		return nil, fmt.Errorf("dashboard order time series: %w", err)
	}

	type payBucketRow struct {
		Bucket time.Time `bun:"bucket"`
		Paid   int64     `bun:"paid"`
		Fee    int64     `bun:"fee"`
	}
	var payBuckets []payBucketRow
	if period == entities.PeriodDaily {
		err = r.db.NewSelect().
			TableExpr("billing.payments").
			ColumnExpr(fmt.Sprintf("date_trunc('%s', created_at AT TIME ZONE 'Asia/Jakarta') AS bucket", truncUnit)).
			ColumnExpr("COALESCE(SUM(net_amount), 0) AS paid").
			ColumnExpr("COALESCE(SUM(gateway_fee), 0) AS fee").
			Where("is_voided = false AND status = 'verified' AND created_at >= ? AND created_at < ?", start, end).
			Group("bucket").
			OrderExpr("bucket ASC").
			Scan(ctx, &payBuckets)
	} else {
		statStart := start.In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02")
		statEndEx := end.In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02")
		err = r.db.NewSelect().
			TableExpr("reporting.daily_payment_stats").
			ColumnExpr(fmt.Sprintf("date_trunc('%s', stat_date::timestamp) AS bucket", truncUnit)).
			ColumnExpr("COALESCE(SUM(net_amount), 0) AS paid").
			ColumnExpr("COALESCE(SUM(gateway_fee), 0) AS fee").
			Where("stat_date >= ?::date AND stat_date < ?::date", statStart, statEndEx).
			Group("bucket").
			OrderExpr("bucket ASC").
			Scan(ctx, &payBuckets)
	}
	if err != nil {
		return nil, fmt.Errorf("dashboard payment time series: %w", err)
	}

	ordMap := make(map[string]bucketRow, len(orderBuckets))
	for _, b := range orderBuckets {
		ordMap[b.Bucket.Format(time.RFC3339)] = b
	}
	payMap := make(map[string]payBucketRow, len(payBuckets))
	for _, b := range payBuckets {
		payMap[b.Bucket.Format(time.RFC3339)] = b
	}

	loc, _ := time.LoadLocation("Asia/Jakarta")
	if loc == nil {
		loc = time.UTC
	}
	cur := start.In(loc)
	endLocal := end.In(loc)

	var points []entities.TimeSeriesPoint
	for cur.Before(endLocal) {
		key := time.Date(cur.Year(), cur.Month(), cur.Day(), cur.Hour(), 0, 0, 0, time.UTC).Format(time.RFC3339)
		if truncUnit == "day" {
			key = time.Date(cur.Year(), cur.Month(), cur.Day(), 0, 0, 0, 0, time.UTC).Format(time.RFC3339)
		} else if truncUnit == "month" {
			key = time.Date(cur.Year(), cur.Month(), 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339)
		}

		ob := ordMap[key]
		pb := payMap[key]
		points = append(points, entities.TimeSeriesPoint{
			Label:           cur.Format(labelFormat),
			Omset:           ob.Omset,
			Paid:            pb.Paid,
			EstimatedProfit: computeProfit(ob.Omset, ob.ShippingFee, pb.Fee, marginPercent),
			OrderCount:      ob.OrderCount,
		})

		switch truncUnit {
		case "hour":
			cur = cur.Add(time.Hour)
		case "day":
			cur = cur.AddDate(0, 0, 1)
		case "month":
			cur = cur.AddDate(0, 1, 0)
		}
	}
	return points, nil
}

func (r ReportingRepository) QueryReport(ctx context.Context, filter entities.ReportFilter, forExport bool) (entities.ReportPreviewResult, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PerPage <= 0 {
		filter.PerPage = 20
	}
	if forExport {
		filter.Page = 1
		filter.PerPage = 10000
	}
	if filter.MarginPercent <= 0 {
		filter.MarginPercent = 30
	}

	switch filter.Type {
	case entities.ReportFinance:
		return r.queryFinanceReport(ctx, filter)
	case entities.ReportPayments:
		return r.queryPaymentsReport(ctx, filter)
	case entities.ReportCustomers:
		return r.queryCustomersReport(ctx, filter)
	case entities.ReportShipments:
		return r.queryShipmentsReport(ctx, filter)
	default:
		filter.Type = entities.ReportOrders
		return r.queryOrdersReport(ctx, filter)
	}
}

func (r ReportingRepository) queryOrdersReport(ctx context.Context, f entities.ReportFilter) (entities.ReportPreviewResult, error) {
	apply := func(q *bun.SelectQuery) *bun.SelectQuery {
		q = q.Where("o.deleted_at IS NULL")
		if f.DateFrom != "" {
			q = q.Where("o.created_at::date >= ?", f.DateFrom)
		}
		if f.DateTo != "" {
			q = q.Where("o.created_at::date <= ?", f.DateTo)
		}
		if f.Status != "" && f.Status != "all" {
			q = q.Where("o.status = ?", f.Status)
		}
		if f.PaymentStatus != "" && f.PaymentStatus != "all" {
			if f.PaymentStatus == "all_unpaid" {
				q = q.Where("o.payment_status IN ('unpaid', 'partial')")
			} else {
				q = q.Where("o.payment_status = ?", f.PaymentStatus)
			}
		}
		if f.CustomerID != "" {
			q = q.Where("o.customer_id::text = ?", f.CustomerID)
		}
		if strings.TrimSpace(f.Search) != "" {
			like := "%" + strings.TrimSpace(f.Search) + "%"
			q = q.Where("(o.order_number ILIKE ? OR o.customer_name_snapshot ILIKE ?)", like, like)
		}
		return q
	}

	var agg struct {
		TotalCount int   `bun:"total_count"`
		SumTotal   int64 `bun:"sum_total"`
		SumPaid    int64 `bun:"sum_paid"`
	}
	if err := apply(r.db.NewSelect().TableExpr("ordering.orders AS o")).
		ColumnExpr("COUNT(*) AS total_count").
		ColumnExpr("COALESCE(SUM(GREATEST(o.grand_total, o.total_amount)), 0) AS sum_total").
		ColumnExpr("COALESCE(SUM(o.paid_amount), 0) AS sum_paid").
		Scan(ctx, &agg); err != nil {
		return entities.ReportPreviewResult{}, fmt.Errorf("report orders agg: %w", err)
	}

	var rows []struct {
		OrderNumber   string    `bun:"order_number"`
		CustomerName  string    `bun:"customer_name_snapshot"`
		Status        string    `bun:"status"`
		PaymentStatus string    `bun:"payment_status"`
		GrandTotal    int64     `bun:"grand_total"`
		TotalAmount   int64     `bun:"total_amount"`
		ShippingFee   int64     `bun:"shipping_fee"`
		PaidAmount    int64     `bun:"paid_amount"`
		Deadline      time.Time `bun:"deadline"`
		CreatedAt     time.Time `bun:"created_at"`
	}
	offset := (f.Page - 1) * f.PerPage
	if err := apply(r.db.NewSelect().TableExpr("ordering.orders AS o")).
		Column("o.order_number", "o.customer_name_snapshot", "o.status", "o.payment_status", "o.grand_total", "o.total_amount", "o.shipping_fee", "o.paid_amount", "o.deadline", "o.created_at").
		OrderExpr("o.created_at DESC").
		Limit(int64(f.PerPage)).
		Offset(int64(offset)).
		Scan(ctx, &rows); err != nil {
		return entities.ReportPreviewResult{}, fmt.Errorf("report orders list: %w", err)
	}

	outRows := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		total := row.GrandTotal
		if total <= 0 {
			total = row.TotalAmount
		}
		rem := total - row.PaidAmount
		if rem < 0 {
			rem = 0
		}
		outRows = append(outRows, map[string]any{
			"order_number":   row.OrderNumber,
			"customer_name":  row.CustomerName,
			"status":         row.Status,
			"payment_status": row.PaymentStatus,
			"grand_total":    total,
			"shipping_fee":   row.ShippingFee,
			"paid_amount":    row.PaidAmount,
			"remaining":      rem,
			"deadline":       row.Deadline.Format("2006-01-02"),
			"created_at":     row.CreatedAt.Format("2006-01-02 15:04"),
		})
	}

	return entities.ReportPreviewResult{
		Type:  entities.ReportOrders,
		Title: "Laporan Pesanan",
		Columns: []entities.ReportColumn{
			{Key: "order_number", Header: "No. Order", Format: "text"},
			{Key: "customer_name", Header: "Pelanggan", Format: "text"},
			{Key: "status", Header: "Status Order", Format: "text"},
			{Key: "payment_status", Header: "Status Bayar", Format: "text"},
			{Key: "grand_total", Header: "Total Tagihan", Format: "currency"},
			{Key: "shipping_fee", Header: "Ongkir", Format: "currency"},
			{Key: "paid_amount", Header: "Terbayar", Format: "currency"},
			{Key: "remaining", Header: "Sisa Tagihan", Format: "currency"},
			{Key: "deadline", Header: "Deadline", Format: "date"},
			{Key: "created_at", Header: "Tanggal Dibuat", Format: "date"},
		},
		Rows: outRows,
		Summary: map[string]any{
			"total_orders":      agg.TotalCount,
			"total_omset":       agg.SumTotal,
			"total_paid":        agg.SumPaid,
			"total_receivables": agg.SumTotal - agg.SumPaid,
		},
		Meta: sharedmodel.NewPaginationMeta(f.Page, f.PerPage, agg.TotalCount, sharedmodel.MaxDeliverableRows),
	}, nil
}

func (r ReportingRepository) queryFinanceReport(ctx context.Context, f entities.ReportFilter) (entities.ReportPreviewResult, error) {
	apply := func(q *bun.SelectQuery) *bun.SelectQuery {
		q = q.Where("o.deleted_at IS NULL AND o.status <> 'draft'")
		if f.DateFrom != "" {
			q = q.Where("o.created_at::date >= ?", f.DateFrom)
		}
		if f.DateTo != "" {
			q = q.Where("o.created_at::date <= ?", f.DateTo)
		}
		if f.PaymentStatus != "" && f.PaymentStatus != "all" {
			if f.PaymentStatus == "all_unpaid" {
				q = q.Where("o.payment_status IN ('unpaid', 'partial')")
			} else {
				q = q.Where("o.payment_status = ?", f.PaymentStatus)
			}
		}
		if strings.TrimSpace(f.Search) != "" {
			like := "%" + strings.TrimSpace(f.Search) + "%"
			q = q.Where("(o.order_number ILIKE ? OR o.customer_name_snapshot ILIKE ?)", like, like)
		}
		return q
	}

	var agg struct {
		TotalCount  int   `bun:"total_count"`
		SumOmset    int64 `bun:"sum_omset"`
		SumShipping int64 `bun:"sum_shipping"`
		SumPaid     int64 `bun:"sum_paid"`
		SumFees     int64 `bun:"sum_fees"`
	}
	if err := apply(r.db.NewSelect().
		TableExpr("ordering.orders AS o").
		Join("LEFT JOIN (SELECT order_id, COALESCE(SUM(gateway_fee), 0) AS gw_fee FROM billing.payments WHERE is_voided = false AND status = 'verified' GROUP BY order_id) AS p ON p.order_id = o.id")).
		ColumnExpr("COUNT(*) AS total_count").
		ColumnExpr("COALESCE(SUM(GREATEST(o.grand_total, o.total_amount)), 0) AS sum_omset").
		ColumnExpr("COALESCE(SUM(o.shipping_fee), 0) AS sum_shipping").
		ColumnExpr("COALESCE(SUM(o.paid_amount), 0) AS sum_paid").
		ColumnExpr("COALESCE(SUM(COALESCE(p.gw_fee, 0)), 0) AS sum_fees").
		Scan(ctx, &agg); err != nil {
		return entities.ReportPreviewResult{}, fmt.Errorf("report finance agg: %w", err)
	}

	var rows []struct {
		OrderNumber   string    `bun:"order_number"`
		CustomerName  string    `bun:"customer_name_snapshot"`
		PaymentStatus string    `bun:"payment_status"`
		GrandTotal    int64     `bun:"grand_total"`
		TotalAmount   int64     `bun:"total_amount"`
		ShippingFee   int64     `bun:"shipping_fee"`
		PaidAmount    int64     `bun:"paid_amount"`
		GatewayFee    int64     `bun:"gw_fee"`
		CreatedAt     time.Time `bun:"created_at"`
	}
	offset := (f.Page - 1) * f.PerPage
	if err := apply(r.db.NewSelect().
		TableExpr("ordering.orders AS o").
		Join("LEFT JOIN (SELECT order_id, COALESCE(SUM(gateway_fee), 0) AS gw_fee FROM billing.payments WHERE is_voided = false AND status = 'verified' GROUP BY order_id) AS p ON p.order_id = o.id")).
		ColumnExpr("o.order_number, o.customer_name_snapshot, o.payment_status, o.grand_total, o.total_amount, o.shipping_fee, o.paid_amount, COALESCE(p.gw_fee, 0) AS gw_fee, o.created_at").
		OrderExpr("o.created_at DESC").
		Limit(int64(f.PerPage)).
		Offset(int64(offset)).
		Scan(ctx, &rows); err != nil {
		return entities.ReportPreviewResult{}, fmt.Errorf("report finance list: %w", err)
	}

	outRows := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		total := row.GrandTotal
		if total <= 0 {
			total = row.TotalAmount
		}
		profit := computeProfit(total, row.ShippingFee, row.GatewayFee, f.MarginPercent)
		outRows = append(outRows, map[string]any{
			"order_number":     row.OrderNumber,
			"customer_name":    row.CustomerName,
			"payment_status":   row.PaymentStatus,
			"omset":            total,
			"shipping_fee":     row.ShippingFee,
			"gateway_fee":      row.GatewayFee,
			"paid_amount":      row.PaidAmount,
			"estimated_profit": profit,
			"created_at":       row.CreatedAt.Format("2006-01-02"),
		})
	}

	return entities.ReportPreviewResult{
		Type:  entities.ReportFinance,
		Title: "Laporan Keuangan & Estimasi Laba",
		Columns: []entities.ReportColumn{
			{Key: "order_number", Header: "No. Order", Format: "text"},
			{Key: "customer_name", Header: "Pelanggan", Format: "text"},
			{Key: "payment_status", Header: "Status Bayar", Format: "text"},
			{Key: "omset", Header: "Omset", Format: "currency"},
			{Key: "shipping_fee", Header: "Biaya Kirim", Format: "currency"},
			{Key: "gateway_fee", Header: "Biaya Gateway", Format: "currency"},
			{Key: "paid_amount", Header: "Uang Masuk", Format: "currency"},
			{Key: "estimated_profit", Header: "Estimasi Laba", Format: "currency"},
			{Key: "created_at", Header: "Tanggal", Format: "date"},
		},
		Rows: outRows,
		Summary: map[string]any{
			"total_orders":     agg.TotalCount,
			"total_omset":      agg.SumOmset,
			"total_paid":       agg.SumPaid,
			"total_fees":       agg.SumFees,
			"estimated_profit": computeProfit(agg.SumOmset, agg.SumShipping, agg.SumFees, f.MarginPercent),
			"margin_percent":   f.MarginPercent,
		},
		Meta: sharedmodel.NewPaginationMeta(f.Page, f.PerPage, agg.TotalCount, sharedmodel.MaxDeliverableRows),
	}, nil
}

func (r ReportingRepository) queryPaymentsReport(ctx context.Context, f entities.ReportFilter) (entities.ReportPreviewResult, error) {
	apply := func(q *bun.SelectQuery) *bun.SelectQuery {
		q = q.Where("1=1")
		if f.DateFrom != "" {
			q = q.Where("p.payment_date >= ?", f.DateFrom)
		}
		if f.DateTo != "" {
			q = q.Where("p.payment_date <= ?", f.DateTo)
		}
		if f.Status != "" && f.Status != "all" {
			q = q.Where("p.status = ?", f.Status)
		}
		if f.Method != "" && f.Method != "all" {
			q = q.Where("p.payment_method = ?", f.Method)
		}
		if strings.TrimSpace(f.Search) != "" {
			like := "%" + strings.TrimSpace(f.Search) + "%"
			q = q.Where("(o.order_number ILIKE ? OR o.customer_name_snapshot ILIKE ?)", like, like)
		}
		return q
	}

	var agg struct {
		TotalCount int   `bun:"total_count"`
		SumAmount  int64 `bun:"sum_amount"`
		SumFee     int64 `bun:"sum_fee"`
		SumNet     int64 `bun:"sum_net"`
	}
	if err := apply(r.db.NewSelect().
		TableExpr("billing.payments AS p").
		Join("LEFT JOIN ordering.orders AS o ON o.id = p.order_id")).
		ColumnExpr("COUNT(*) AS total_count").
		ColumnExpr("COALESCE(SUM(CASE WHEN p.is_voided = false THEN p.amount ELSE 0 END), 0) AS sum_amount").
		ColumnExpr("COALESCE(SUM(CASE WHEN p.is_voided = false THEN p.gateway_fee ELSE 0 END), 0) AS sum_fee").
		ColumnExpr("COALESCE(SUM(CASE WHEN p.is_voided = false THEN p.net_amount ELSE 0 END), 0) AS sum_net").
		Scan(ctx, &agg); err != nil {
		return entities.ReportPreviewResult{}, fmt.Errorf("report payments agg: %w", err)
	}

	var rows []struct {
		PaymentDate   string    `bun:"payment_date"`
		OrderNumber   string    `bun:"order_number"`
		CustomerName  string    `bun:"customer_name_snapshot"`
		PaymentMethod string    `bun:"payment_method"`
		GatewayName   string    `bun:"gateway_name"`
		Amount        int64     `bun:"amount"`
		GatewayFee    int64     `bun:"gateway_fee"`
		NetAmount     int64     `bun:"net_amount"`
		Status        string    `bun:"status"`
		CreatedAt     time.Time `bun:"created_at"`
	}
	offset := (f.Page - 1) * f.PerPage
	if err := apply(r.db.NewSelect().
		TableExpr("billing.payments AS p").
		Join("LEFT JOIN ordering.orders AS o ON o.id = p.order_id")).
		ColumnExpr("p.payment_date::text AS payment_date, COALESCE(o.order_number, '-') AS order_number, COALESCE(o.customer_name_snapshot, '-') AS customer_name_snapshot, p.payment_method, COALESCE(p.gateway_name, '-') AS gateway_name, p.amount, p.gateway_fee, p.net_amount, p.status, p.created_at").
		OrderExpr("p.created_at DESC").
		Limit(int64(f.PerPage)).
		Offset(int64(offset)).
		Scan(ctx, &rows); err != nil {
		return entities.ReportPreviewResult{}, fmt.Errorf("report payments list: %w", err)
	}

	outRows := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		outRows = append(outRows, map[string]any{
			"payment_date":   row.PaymentDate,
			"order_number":   row.OrderNumber,
			"customer_name":  row.CustomerName,
			"payment_method": row.PaymentMethod,
			"gateway_name":   row.GatewayName,
			"amount":         row.Amount,
			"gateway_fee":    row.GatewayFee,
			"net_amount":     row.NetAmount,
			"status":         row.Status,
		})
	}

	return entities.ReportPreviewResult{
		Type:  entities.ReportPayments,
		Title: "Laporan Transaksi Pembayaran",
		Columns: []entities.ReportColumn{
			{Key: "payment_date", Header: "Tanggal Bayar", Format: "date"},
			{Key: "order_number", Header: "No. Order", Format: "text"},
			{Key: "customer_name", Header: "Pelanggan", Format: "text"},
			{Key: "payment_method", Header: "Metode", Format: "text"},
			{Key: "gateway_name", Header: "Gateway / Channel", Format: "text"},
			{Key: "amount", Header: "Nominal", Format: "currency"},
			{Key: "gateway_fee", Header: "Biaya Gateway", Format: "currency"},
			{Key: "net_amount", Header: "Nett", Format: "currency"},
			{Key: "status", Header: "Status", Format: "text"},
		},
		Rows: outRows,
		Summary: map[string]any{
			"total_transactions": agg.TotalCount,
			"total_amount":       agg.SumAmount,
			"total_fee":          agg.SumFee,
			"total_net":          agg.SumNet,
		},
		Meta: sharedmodel.NewPaginationMeta(f.Page, f.PerPage, agg.TotalCount, sharedmodel.MaxDeliverableRows),
	}, nil
}

func (r ReportingRepository) queryCustomersReport(ctx context.Context, f entities.ReportFilter) (entities.ReportPreviewResult, error) {
	apply := func(q *bun.SelectQuery) *bun.SelectQuery {
		q = q.Where("c.deleted_at IS NULL")
		if f.Status != "" && f.Status != "all" {
			q = q.Where("c.status = ?", f.Status)
		}
		if strings.TrimSpace(f.Search) != "" {
			like := "%" + strings.TrimSpace(f.Search) + "%"
			q = q.Where("(c.name ILIKE ? OR c.code ILIKE ?)", like, like)
		}
		return q
	}

	var totalCount int
	if err := apply(r.db.NewSelect().TableExpr("crm.customers AS c")).ColumnExpr("COUNT(*)").Scan(ctx, &totalCount); err != nil {
		return entities.ReportPreviewResult{}, fmt.Errorf("report customers count: %w", err)
	}

	orderFilterJoin := "LEFT JOIN ordering.orders AS o ON o.customer_id = c.id AND o.deleted_at IS NULL AND o.status <> 'draft'"
	if f.DateFrom != "" {
		orderFilterJoin += fmt.Sprintf(" AND o.created_at::date >= '%s'", strings.ReplaceAll(f.DateFrom, "'", ""))
	}
	if f.DateTo != "" {
		orderFilterJoin += fmt.Sprintf(" AND o.created_at::date <= '%s'", strings.ReplaceAll(f.DateTo, "'", ""))
	}

	var rows []struct {
		Code       string `bun:"code"`
		Name       string `bun:"name"`
		Category   string `bun:"category"`
		Status     string `bun:"status"`
		OrderCount int    `bun:"order_count"`
		TotalSpend int64  `bun:"total_spend"`
		TotalPaid  int64  `bun:"total_paid"`
	}
	offset := (f.Page - 1) * f.PerPage
	if err := apply(r.db.NewSelect().
		TableExpr("crm.customers AS c").
		Join(orderFilterJoin)).
		ColumnExpr("c.code, c.name, c.category, c.status").
		ColumnExpr("COUNT(o.id) AS order_count").
		ColumnExpr("COALESCE(SUM(GREATEST(o.grand_total, o.total_amount)), 0) AS total_spend").
		ColumnExpr("COALESCE(SUM(o.paid_amount), 0) AS total_paid").
		Group("c.id", "c.code", "c.name", "c.category", "c.status").
		OrderExpr("total_spend DESC, c.name ASC").
		Limit(int64(f.PerPage)).
		Offset(int64(offset)).
		Scan(ctx, &rows); err != nil {
		return entities.ReportPreviewResult{}, fmt.Errorf("report customers list: %w", err)
	}

	outRows := make([]map[string]any, 0, len(rows))
	var sumSpend, sumPaid int64
	for _, row := range rows {
		rem := row.TotalSpend - row.TotalPaid
		if rem < 0 {
			rem = 0
		}
		sumSpend += row.TotalSpend
		sumPaid += row.TotalPaid
		outRows = append(outRows, map[string]any{
			"code":        row.Code,
			"name":        row.Name,
			"category":    row.Category,
			"status":      row.Status,
			"order_count": row.OrderCount,
			"total_spend": row.TotalSpend,
			"total_paid":  row.TotalPaid,
			"receivables": rem,
		})
	}

	return entities.ReportPreviewResult{
		Type:  entities.ReportCustomers,
		Title: "Laporan Pelanggan",
		Columns: []entities.ReportColumn{
			{Key: "code", Header: "Kode", Format: "text"},
			{Key: "name", Header: "Nama Pelanggan", Format: "text"},
			{Key: "category", Header: "Kategori", Format: "text"},
			{Key: "status", Header: "Status", Format: "text"},
			{Key: "order_count", Header: "Jumlah Order", Format: "number"},
			{Key: "total_spend", Header: "Total Belanja", Format: "currency"},
			{Key: "total_paid", Header: "Total Terbayar", Format: "currency"},
			{Key: "receivables", Header: "Sisa Piutang", Format: "currency"},
		},
		Rows: outRows,
		Summary: map[string]any{
			"total_customers": totalCount,
			"page_spend":      sumSpend,
			"page_paid":       sumPaid,
		},
		Meta: sharedmodel.NewPaginationMeta(f.Page, f.PerPage, totalCount, sharedmodel.MaxDeliverableRows),
	}, nil
}

func (r ReportingRepository) queryShipmentsReport(ctx context.Context, f entities.ReportFilter) (entities.ReportPreviewResult, error) {
	apply := func(q *bun.SelectQuery) *bun.SelectQuery {
		q = q.Where("1=1")
		if f.DateFrom != "" {
			q = q.Where("s.shipped_at::date >= ?", f.DateFrom)
		}
		if f.DateTo != "" {
			q = q.Where("s.shipped_at::date <= ?", f.DateTo)
		}
		if f.Status != "" && f.Status != "all" {
			q = q.Where("s.current_status = ?", f.Status)
		}
		if f.CourierID != "" {
			q = q.Where("s.courier_id::text = ?", f.CourierID)
		}
		if strings.TrimSpace(f.Search) != "" {
			like := "%" + strings.TrimSpace(f.Search) + "%"
			q = q.Where("(s.order_number ILIKE ? OR c.name ILIKE ?)", like, like)
		}
		return q
	}

	var agg struct {
		TotalCount int   `bun:"total_count"`
		SumCost    int64 `bun:"sum_cost"`
	}
	if err := apply(r.db.NewSelect().
		TableExpr("fulfillment.courier_shipments AS s").
		Join("LEFT JOIN fulfillment.couriers AS c ON c.id = s.courier_id")).
		ColumnExpr("COUNT(*) AS total_count").
		ColumnExpr("COALESCE(SUM(s.shipping_cost), 0) AS sum_cost").
		Scan(ctx, &agg); err != nil {
		return entities.ReportPreviewResult{}, fmt.Errorf("report shipments agg: %w", err)
	}

	var rows []struct {
		OrderNumber   string    `bun:"order_number"`
		CourierName   string    `bun:"courier_name"`
		CurrentStatus string    `bun:"current_status"`
		ShippingCost  int64     `bun:"shipping_cost"`
		ShippedAt     time.Time `bun:"shipped_at"`
	}
	offset := (f.Page - 1) * f.PerPage
	if err := apply(r.db.NewSelect().
		TableExpr("fulfillment.courier_shipments AS s").
		Join("LEFT JOIN fulfillment.couriers AS c ON c.id = s.courier_id")).
		ColumnExpr("s.order_number, COALESCE(c.name, '-') AS courier_name, s.current_status, s.shipping_cost, s.shipped_at").
		OrderExpr("s.shipped_at DESC").
		Limit(int64(f.PerPage)).
		Offset(int64(offset)).
		Scan(ctx, &rows); err != nil {
		return entities.ReportPreviewResult{}, fmt.Errorf("report shipments list: %w", err)
	}

	outRows := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		outRows = append(outRows, map[string]any{
			"order_number":   row.OrderNumber,
			"courier_name":   row.CourierName,
			"current_status": row.CurrentStatus,
			"shipping_cost":  row.ShippingCost,
			"shipped_at":     row.ShippedAt.Format("2006-01-02 15:04"),
		})
	}

	return entities.ReportPreviewResult{
		Type:  entities.ReportShipments,
		Title: "Laporan Pengiriman & Kurir",
		Columns: []entities.ReportColumn{
			{Key: "order_number", Header: "No. Order", Format: "text"},
			{Key: "courier_name", Header: "Kurir", Format: "text"},
			{Key: "current_status", Header: "Status Pengiriman", Format: "text"},
			{Key: "shipping_cost", Header: "Biaya Kirim", Format: "currency"},
			{Key: "shipped_at", Header: "Tanggal Kirim", Format: "date"},
		},
		Rows: outRows,
		Summary: map[string]any{
			"total_shipments": agg.TotalCount,
			"total_cost":      agg.SumCost,
		},
		Meta: sharedmodel.NewPaginationMeta(f.Page, f.PerPage, agg.TotalCount, sharedmodel.MaxDeliverableRows),
	}, nil
}
