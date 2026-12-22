package entities

import (
	"time"

	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type DashboardPeriod string

const (
	PeriodDaily   DashboardPeriod = "daily"
	PeriodWeekly  DashboardPeriod = "weekly"
	PeriodMonthly DashboardPeriod = "monthly"
	PeriodYearly  DashboardPeriod = "yearly"
)

type DashboardQuery struct {
	Period        DashboardPeriod
	Date          time.Time
	MarginPercent float64
}

type DashboardKPIs struct {
	TotalOmset       int64   `json:"total_omset"`
	PrevOmset        int64   `json:"prev_omset"`
	OmsetGrowthPct   float64 `json:"omset_growth_pct"`
	TotalPaid        int64   `json:"total_paid"`
	TotalReceivables int64   `json:"total_receivables"`
	TotalGatewayFee  int64   `json:"total_gateway_fee"`
	TotalShippingFee int64   `json:"total_shipping_fee"`
	EstimatedProfit  int64   `json:"estimated_profit"`
	TotalOrders      int     `json:"total_orders"`
	ActiveOrders     int     `json:"active_orders"`
	CompletedOrders  int     `json:"completed_orders"`
	OverdueOrders    int     `json:"overdue_orders"`
}

type TimeSeriesPoint struct {
	Label           string `json:"label"`
	Omset           int64  `json:"omset"`
	Paid            int64  `json:"paid"`
	EstimatedProfit int64  `json:"estimated_profit"`
	OrderCount      int    `json:"order_count"`
}

type StatusCount struct {
	Status string `json:"status"`
	Label  string `json:"label"`
	Count  int    `json:"count"`
	Amount int64  `json:"amount"`
}

type PaymentMethodSummary struct {
	Method string `json:"method"`
	Label  string `json:"label"`
	Count  int    `json:"count"`
	Amount int64  `json:"amount"`
	Fee    int64  `json:"fee"`
}

type UrgentOrderSummary struct {
	ID            string `json:"id"`
	OrderNumber   string `json:"order_number"`
	CustomerName  string `json:"customer_name"`
	Status        string `json:"status"`
	PaymentStatus string `json:"payment_status"`
	GrandTotal    int64  `json:"grand_total"`
	PaidAmount    int64  `json:"paid_amount"`
	Remaining     int64  `json:"remaining"`
	Deadline      string `json:"deadline"`
	DaysLeft      int    `json:"days_left"`
}

type TopCustomerSummary struct {
	CustomerID   string `json:"customer_id"`
	CustomerName string `json:"customer_name"`
	OrderCount   int    `json:"order_count"`
	TotalOmset   int64  `json:"total_omset"`
	TotalPaid    int64  `json:"total_paid"`
}

type RecentActivity struct {
	ID          string `json:"id"`
	OrderID     string `json:"order_id"`
	OrderNumber string `json:"order_number"`
	ActionLabel string `json:"action_label"`
	ActorName   string `json:"actor_name"`
	ToStatus    string `json:"to_status"`
	CreatedAt   string `json:"created_at"`
}

type DashboardReport struct {
	Period                 DashboardPeriod        `json:"period"`
	PeriodLabel            string                 `json:"period_label"`
	MarginPercent          float64                `json:"margin_percent"`
	StartDate              string                 `json:"start_date"`
	EndDate                string                 `json:"end_date"`
	KPIs                   DashboardKPIs          `json:"kpis"`
	TimeSeries             []TimeSeriesPoint      `json:"time_series"`
	OrderStatusCounts      []StatusCount          `json:"order_status_counts"`
	PaymentStatusCounts    []StatusCount          `json:"payment_status_counts"`
	PaymentMethodBreakdown []PaymentMethodSummary `json:"payment_method_breakdown"`
	UrgentOrders           []UrgentOrderSummary   `json:"urgent_orders"`
	TopCustomers           []TopCustomerSummary   `json:"top_customers"`
	RecentActivities       []RecentActivity       `json:"recent_activities"`
}

type ReportType string

const (
	ReportFinance   ReportType = "finance"
	ReportOrders    ReportType = "orders"
	ReportPayments  ReportType = "payments"
	ReportCustomers ReportType = "customers"
	ReportShipments ReportType = "shipments"
)

type ReportFilter struct {
	Type          ReportType
	DateFrom      string
	DateTo        string
	Status        string
	PaymentStatus string
	Method        string
	CustomerID    string
	CourierID     string
	Archived      string
	Search        string
	MarginPercent float64
	Page          int
	PerPage       int
}

type ReportColumn struct {
	Key    string `json:"key"`
	Header string `json:"header"`
	Format string `json:"format,omitempty"` // "currency", "number", "date", "text"
}

type ReportPreviewResult struct {
	Type    ReportType                 `json:"type"`
	Title   string                     `json:"title"`
	Columns []ReportColumn             `json:"columns"`
	Rows    []map[string]any           `json:"rows"`
	Summary map[string]any             `json:"summary"`
	Meta    sharedmodel.PaginationMeta `json:"meta"`
}

type ReportExportResult struct {
	FileName    string
	ContentType string
	Bytes       []byte
}
