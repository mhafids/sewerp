package usecases

import (
	"context"
	"fmt"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/hikuga/sewerp/backend/internal/modules/reporting/entities"
	reprepo "github.com/hikuga/sewerp/backend/internal/modules/reporting/repositories"
)

type ReportingUsecase struct {
	repo reprepo.ReportingRepository
}

func NewReportingUsecase(repo reprepo.ReportingRepository) ReportingUsecase {
	return ReportingUsecase{repo: repo}
}

func resolvePeriodRange(period entities.DashboardPeriod, anchor time.Time) (start, end, prevStart, prevEnd time.Time, label string) {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil || loc == nil {
		loc = time.UTC
	}
	a := anchor.In(loc)
	dayStart := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, loc)

	switch period {
	case entities.PeriodDaily:
		start = dayStart
		end = dayStart.AddDate(0, 0, 1)
		prevStart = start.AddDate(0, 0, -1)
		prevEnd = start
		label = fmt.Sprintf("Harian (%s)", start.Format("02 Jan 2006"))
	case entities.PeriodWeekly:
		weekday := int(dayStart.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		start = dayStart.AddDate(0, 0, -(weekday - 1))
		end = start.AddDate(0, 0, 7)
		prevStart = start.AddDate(0, 0, -7)
		prevEnd = start
		label = fmt.Sprintf("Mingguan (%s – %s)", start.Format("02 Jan"), end.AddDate(0, 0, -1).Format("02 Jan 2006"))
	case entities.PeriodYearly:
		start = time.Date(a.Year(), 1, 1, 0, 0, 0, 0, loc)
		end = start.AddDate(1, 0, 0)
		prevStart = start.AddDate(-1, 0, 0)
		prevEnd = start
		label = fmt.Sprintf("Tahunan (%d)", start.Year())
	default: // monthly
		start = time.Date(a.Year(), a.Month(), 1, 0, 0, 0, 0, loc)
		end = start.AddDate(0, 1, 0)
		prevStart = start.AddDate(0, -1, 0)
		prevEnd = start
		label = fmt.Sprintf("Bulanan (%s)", start.Format("January 2006"))
	}
	return start, end, prevStart, prevEnd, label
}

func (u ReportingUsecase) GetDashboard(ctx context.Context, query entities.DashboardQuery) (entities.DashboardReport, error) {
	if query.Date.IsZero() {
		query.Date = time.Now()
	}
	if query.MarginPercent <= 0 || query.MarginPercent > 100 {
		query.MarginPercent = 30
	}
	if query.Period == "" {
		query.Period = entities.PeriodMonthly
	}
	start, end, prevStart, prevEnd, label := resolvePeriodRange(query.Period, query.Date)
	rep, err := u.repo.GetDashboardReport(ctx, start, end, prevStart, prevEnd, query.Period, query.MarginPercent)
	if err != nil {
		return entities.DashboardReport{}, err
	}
	rep.PeriodLabel = label
	return rep, nil
}

func (u ReportingUsecase) PreviewReport(ctx context.Context, filter entities.ReportFilter) (entities.ReportPreviewResult, error) {
	return u.repo.QueryReport(ctx, filter, false)
}

func (u ReportingUsecase) ExportXLSX(ctx context.Context, filter entities.ReportFilter) (entities.ReportExportResult, error) {
	preview, err := u.repo.QueryReport(ctx, filter, true)
	if err != nil {
		return entities.ReportExportResult{}, err
	}

	bytes, err := BuildReportXLSX(preview, filter)
	if err != nil {
		return entities.ReportExportResult{}, err
	}

	fileName := fmt.Sprintf("laporan-%s-%s.xlsx", preview.Type, time.Now().Format("20060102-150405"))
	return entities.ReportExportResult{
		FileName:    fileName,
		ContentType: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		Bytes:       bytes,
	}, nil
}

// BuildReportXLSX builds an Excel workbook from a ReportPreviewResult.
// Uses StreamWriter so a 10k-row export is streamed to the buffer instead of
// holding every styled cell in memory.
func BuildReportXLSX(preview entities.ReportPreviewResult, filter entities.ReportFilter) ([]byte, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	sheet := "Laporan"
	defaultSheet := f.GetSheetName(0)
	if defaultSheet != sheet {
		_ = f.SetSheetName(defaultSheet, sheet)
	}

	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 14, Color: "131B14"},
	})
	metaStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Size: 10, Color: "5F6F62"},
	})
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"15803D"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	currencyStyle, _ := f.NewStyle(&excelize.Style{
		NumFmt: 3, // #,##0
	})

	// Pre-compute column widths (stream writer writes rows once).
	widths := make([]float64, len(preview.Columns))
	for cIdx, col := range preview.Columns {
		maxLen := len(col.Header) + 4
		for _, row := range preview.Rows {
			s := fmt.Sprintf("%v", row[col.Key])
			if len(s)+3 > maxLen {
				maxLen = len(s) + 3
			}
		}
		if maxLen > 40 {
			maxLen = 40
		}
		widths[cIdx] = float64(maxLen)
	}

	sw, err := f.NewStreamWriter(sheet)
	if err != nil {
		return nil, fmt.Errorf("xlsx stream writer: %w", err)
	}

	// Column widths must be set before any SetRow (column numbers, 1-based).
	for cIdx, width := range widths {
		if err := sw.SetColWidth(cIdx+1, cIdx+1, width); err != nil {
			return nil, fmt.Errorf("xlsx col width: %w", err)
		}
	}

	_ = sw.SetRow("A1", []interface{}{excelize.Cell{StyleID: titleStyle, Value: preview.Title}})

	dateInfo := "Semua Tanggal"
	if filter.DateFrom != "" || filter.DateTo != "" {
		dateInfo = fmt.Sprintf("Periode: %s s/d %s", filter.DateFrom, filter.DateTo)
	}
	_ = sw.SetRow("A2", []interface{}{excelize.Cell{StyleID: metaStyle, Value: fmt.Sprintf("%s | Diekspor: %s", dateInfo, time.Now().Format("2006-01-02 15:04"))}})

	headerRow := 4
	headerVals := make([]interface{}, 0, len(preview.Columns))
	for _, col := range preview.Columns {
		headerVals = append(headerVals, excelize.Cell{StyleID: headerStyle, Value: col.Header})
	}
	headerCell, _ := excelize.CoordinatesToCellName(1, headerRow)
	_ = sw.SetRow(headerCell, headerVals, excelize.RowOpts{Height: 24})

	for rIdx, row := range preview.Rows {
		excelRow := headerRow + 1 + rIdx
		vals := make([]interface{}, 0, len(preview.Columns))
		for _, col := range preview.Columns {
			val := row[col.Key]
			if col.Format == "currency" {
				vals = append(vals, excelize.Cell{StyleID: currencyStyle, Value: val})
			} else {
				vals = append(vals, val)
			}
		}
		cell, _ := excelize.CoordinatesToCellName(1, excelRow)
		if err := sw.SetRow(cell, vals); err != nil {
			return nil, fmt.Errorf("xlsx write row %d: %w", excelRow, err)
		}
	}

	// Column widths already set above (must precede SetRow).
	if err := sw.Flush(); err != nil {
		return nil, fmt.Errorf("xlsx flush: %w", err)
	}

	// Summary sheet (small — normal API is fine)
	summarySheet := "Ringkasan"
	_, _ = f.NewSheet(summarySheet)
	_ = f.SetCellValue(summarySheet, "A1", preview.Title+" — Ringkasan")
	_ = f.SetCellStyle(summarySheet, "A1", "A1", titleStyle)
	rowIdx := 3
	for k, v := range preview.Summary {
		cellK, _ := excelize.CoordinatesToCellName(1, rowIdx)
		cellV, _ := excelize.CoordinatesToCellName(2, rowIdx)
		_ = f.SetCellValue(summarySheet, cellK, k)
		_ = f.SetCellValue(summarySheet, cellV, v)
		rowIdx++
	}
	_ = f.SetColWidth(summarySheet, "A", "B", 24)

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("write xlsx buffer: %w", err)
	}
	return buf.Bytes(), nil
}
