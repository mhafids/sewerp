package controller

import (
	"fmt"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/hikuga/sewerp/backend/internal/modules/reporting/entities"
	"github.com/hikuga/sewerp/backend/internal/modules/reporting/usecases"
	sharedmodel "github.com/hikuga/sewerp/backend/internal/shared/model"
)

type ReportingController struct {
	uc usecases.ReportingUsecase
}

func NewReportingController(uc usecases.ReportingUsecase) ReportingController {
	return ReportingController{uc: uc}
}

func (ctl ReportingController) Dashboard(c *fiber.Ctx) error {
	period := entities.DashboardPeriod(c.Query("period", "monthly"))
	switch period {
	case entities.PeriodDaily, entities.PeriodWeekly, entities.PeriodMonthly, entities.PeriodYearly:
	default:
		period = entities.PeriodMonthly
	}

	anchor := time.Now()
	if dateStr := c.Query("date"); dateStr != "" {
		if parsed, err := time.Parse("2006-01-02", dateStr); err == nil {
			anchor = parsed
		}
	}

	margin := 30.0
	if mStr := c.Query("margin_percent"); mStr != "" {
		if parsed, err := strconv.ParseFloat(mStr, 64); err == nil && parsed > 0 && parsed <= 100 {
			margin = parsed
		}
	}

	res, err := ctl.uc.GetDashboard(c.UserContext(), entities.DashboardQuery{
		Period:        period,
		Date:          anchor,
		MarginPercent: margin,
	})
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type:   "https://sewerp.app/errors/internal_error",
			Title:  "Dashboard Error",
			Status: fiber.StatusInternalServerError,
			Detail: "Gagal memuat data ringkasan dashboard.",
			Code:   "DASHBOARD_ERROR",
		})
	}

	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[entities.DashboardReport]{
		Data: res,
	})
}

func parseReportFilter(c *fiber.Ctx) entities.ReportFilter {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "20"))
	margin, _ := strconv.ParseFloat(c.Query("margin_percent", "30"), 64)
	if margin <= 0 || margin > 100 {
		margin = 30
	}
	return entities.ReportFilter{
		Type:          entities.ReportType(c.Query("type", "orders")),
		DateFrom:      c.Query("date_from"),
		DateTo:        c.Query("date_to"),
		Status:        c.Query("status"),
		PaymentStatus: c.Query("payment_status"),
		Method:        c.Query("method"),
		CustomerID:    c.Query("customer_id"),
		CourierID:     c.Query("courier_id"),
		Archived:      c.Query("archived"),
		Search:        c.Query("search"),
		MarginPercent: margin,
		Page:          page,
		PerPage:       perPage,
	}
}

func (ctl ReportingController) Preview(c *fiber.Ctx) error {
	filter := parseReportFilter(c)
	res, err := ctl.uc.PreviewReport(c.UserContext(), filter)
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type:   "https://sewerp.app/errors/internal_error",
			Title:  "Report Preview Error",
			Status: fiber.StatusInternalServerError,
			Detail: "Gagal memuat preview laporan.",
			Code:   "REPORT_PREVIEW_ERROR",
		})
	}
	return c.Status(fiber.StatusOK).JSON(sharedmodel.APIResponse[entities.ReportPreviewResult]{
		Data: res,
	})
}

func (ctl ReportingController) Export(c *fiber.Ctx) error {
	filter := parseReportFilter(c)
	res, err := ctl.uc.ExportXLSX(c.UserContext(), filter)
	if err != nil {
		return sharedmodel.SendProblem(c, sharedmodel.ProblemDetails{
			Type:   "https://sewerp.app/errors/internal_error",
			Title:  "Report Export Error",
			Status: fiber.StatusInternalServerError,
			Detail: "Gagal mengekspor laporan ke XLSX.",
			Code:   "REPORT_EXPORT_ERROR",
		})
	}

	c.Set(fiber.HeaderContentType, res.ContentType)
	c.Set(fiber.HeaderContentDisposition, fmt.Sprintf(`attachment; filename="%s"`, res.FileName))
	return c.Status(fiber.StatusOK).Send(res.Bytes)
}
